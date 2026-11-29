package local

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"musme/internal/music"
)

// VaultMetricKey names one read-only library metric.
type VaultMetricKey string

const (
	VaultTotal      VaultMetricKey = "total"
	VaultAvailable  VaultMetricKey = "available"
	VaultLyrics     VaultMetricKey = "lyrics"
	VaultCovers     VaultMetricKey = "covers"
	VaultMetadata   VaultMetricKey = "metadata"
	VaultDuplicates VaultMetricKey = "duplicates"
	VaultAudio      VaultMetricKey = "audio"
	VaultReplayGain VaultMetricKey = "replayGain"
)

// VaultState says whether the index holds enough evidence for a metric.
type VaultState string

const (
	VaultKnown      VaultState = "known"
	VaultNotScanned VaultState = "notScanned"
)

// VaultMetric is a measured count, or an explicitly unscanned one. A nil Value
// always accompanies VaultNotScanned; a measured zero has its own pointer.
type VaultMetric struct {
	Key    VaultMetricKey `json:"key"`
	Value  *int64         `json:"value"`
	State  VaultState     `json:"state"`
	Detail string         `json:"detail,omitempty"`
}

// VaultIssue names one condition found in an indexed track.
type VaultIssue string

const (
	VaultMissingFile        VaultIssue = "missingFile"
	VaultStatError          VaultIssue = "statError"
	VaultMissingLyrics      VaultIssue = "missingLyrics"
	VaultInstrumental       VaultIssue = "instrumental"
	VaultMissingCover       VaultIssue = "missingCover"
	VaultMissingArtist      VaultIssue = "missingArtist"
	VaultMissingAlbum       VaultIssue = "missingAlbum"
	VaultMissingDuration    VaultIssue = "missingDuration"
	VaultDuplicateRecording VaultIssue = "duplicateRecording"
	VaultDuplicateFile      VaultIssue = "duplicateFile"
)

// VaultTrack keeps the public track beside the index and live-read evidence.
// Available is present, missing or error. Lyrics is timed, untimed,
// instrumental, missing, error or unknown.
type VaultTrack struct {
	Track       music.Track `json:"track"`
	Path        string      `json:"path"`
	Size        int64       `json:"size"`
	RecordingID string      `json:"recordingId,omitempty"`
	FileID      string      `json:"fileId,omitempty"`
	Available   string      `json:"available"`
	Lyrics      string      `json:"lyrics"`
	Cover       bool        `json:"cover"`
	// CoverSource explains a missing cover: embedded, sidecar, none or
	// unreadable. Empty means an older index did not record it.
	CoverSource        string       `json:"coverSource,omitempty"`
	Gain               float64      `json:"gain"`
	Peak               float64      `json:"peak"`
	HasReplayGain      bool         `json:"hasReplayGain"`
	DuplicateRecording bool         `json:"duplicateRecording"`
	DuplicateFile      bool         `json:"duplicateFile"`
	Issues             []VaultIssue `json:"issues,omitempty"`
}

// VaultProgress reports work done against the atomically copied index total.
type VaultProgress struct {
	Stage string `json:"stage"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// VaultSnapshot is a point-in-time, read-only view of the local index and the
// files it names. Tracks includes ghosts.
type VaultSnapshot struct {
	Tracks  []VaultTrack                   `json:"tracks"`
	Metrics map[VaultMetricKey]VaultMetric `json:"metrics"`
	Total   int                            `json:"total"`
	AsOf    time.Time                      `json:"asOf"`
}

type vaultIndexEntry struct {
	entry
	track music.Track
}

// VaultSnapshot reads the current immutable catalog once, then checks its
// files and lyrics without scanning folders or changing the source or disk.
func (s *Source) VaultSnapshot(ctx context.Context, progress func(VaultProgress)) (VaultSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return VaultSnapshot{}, err
	}

	cat := s.cat.Load()
	total := 0
	if cat != nil {
		total = len(cat.byPath)
	}
	var lastStage string
	lastDone, lastAt := -1, time.Now()
	send := func(stage string, done int) error {
		if progress != nil {
			progress(VaultProgress{Stage: stage, Done: done, Total: total})
		}
		lastStage, lastDone, lastAt = stage, done, time.Now()
		return ctx.Err()
	}
	if err := send("indexing", 0); err != nil {
		return VaultSnapshot{}, err
	}

	entries := make([]vaultIndexEntry, 0, total)
	if cat != nil {
		for _, it := range cat.byPath {
			if err := ctx.Err(); err != nil {
				return VaultSnapshot{}, err
			}
			entries = append(entries, vaultIndexEntry{entry: it.entry, track: cloneVaultTrack(it)})
		}
	}
	slices.SortFunc(entries, func(a, b vaultIndexEntry) int { return strings.Compare(a.Path, b.Path) })
	if err := send("indexing", total); err != nil {
		return VaultSnapshot{}, err
	}

	recordings, files := map[string]int{}, map[string]int{}
	completeIdentities, recordingIDs, fileIDs := 0, 0, 0
	hasAudio, hasReplayGain := false, false
	for i := range entries {
		if err := ctx.Err(); err != nil {
			return VaultSnapshot{}, err
		}
		e := &entries[i]
		if e.RecordingID != "" {
			recordings[e.RecordingID]++
			recordingIDs++
		}
		if e.FileID != "" {
			files[e.FileID]++
			fileIDs++
		}
		if e.RecordingID != "" && e.FileID != "" {
			completeIdentities++
		}
		if e.Duration > 0 && e.Size > 0 {
			hasAudio = true
		}
		if e.Gain != 0 || e.Peak != 0 {
			hasReplayGain = true
		}
	}
	completeIdentity := recordingIDs == total && fileIDs == total
	if err := send("checking", 0); err != nil {
		return VaultSnapshot{}, err
	}

	// Lyrics has no context and may block on disk. Keep calls serial, and point
	// a short-lived reader at this same immutable catalog so a concurrent scan
	// cannot change which entry is classified halfway through the snapshot.
	reader := &Source{dir: s.dir}
	reader.cat.Store(cat)
	tracks := make([]VaultTrack, total)
	var available, lyricCount, covers, metadata, duplicates, audio, replayGain int64
	var timed, untimed, instrumental, missingLyrics, lyricErrors, unknownLyrics int64
	var missingArtist, missingAlbum, missingDuration int64
	var coverEmbedded, coverSidecar, coverNone, coverUnreadable, coverUnknown int64
	for i := range entries {
		if err := ctx.Err(); err != nil {
			return VaultSnapshot{}, err
		}
		e := &entries[i]
		track := VaultTrack{
			Track: e.track, Path: e.Path, Size: e.Size,
			RecordingID: e.RecordingID, FileID: e.FileID,
			Gain: e.Gain, Peak: e.Peak,
			HasReplayGain: e.Gain != 0 || e.Peak != 0,
			Cover:         e.Cover != "" || e.Sidecar != "",
			CoverSource:   e.CoverSource,
		}

		_, err := os.Stat(e.Path)
		switch {
		case err == nil:
			track.Available = "present"
			available++
		case os.IsNotExist(err):
			track.Available = "missing"
			track.Issues = append(track.Issues, VaultMissingFile)
		default:
			track.Available = "error"
			track.Issues = append(track.Issues, VaultStatError)
		}

		l, err := reader.readLyrics(e.ID, true)
		track.Lyrics = vaultLyricsState(l, err)
		switch track.Lyrics {
		case "timed":
			timed++
			lyricCount++
		case "untimed":
			untimed++
			lyricCount++
		case "instrumental":
			instrumental++
			track.Issues = append(track.Issues, VaultInstrumental)
		case "missing":
			missingLyrics++
			track.Issues = append(track.Issues, VaultMissingLyrics)
		case "error":
			lyricErrors++
		default:
			unknownLyrics++
		}

		if track.Cover {
			covers++
		} else {
			track.Issues = append(track.Issues, VaultMissingCover)
		}
		switch e.CoverSource {
		case "embedded":
			coverEmbedded++
		case "sidecar":
			coverSidecar++
		case "none":
			coverNone++
		case "unreadable":
			coverUnreadable++
		default:
			coverUnknown++
		}
		missingMetadata := false
		if e.Artist == "" {
			missingArtist++
			missingMetadata = true
			track.Issues = append(track.Issues, VaultMissingArtist)
		}
		if e.Album == "" {
			missingAlbum++
			missingMetadata = true
			track.Issues = append(track.Issues, VaultMissingAlbum)
		}
		if e.Duration == 0 {
			missingDuration++
			missingMetadata = true
			track.Issues = append(track.Issues, VaultMissingDuration)
		}
		if missingMetadata {
			metadata++
		}

		if e.RecordingID != "" && recordings[e.RecordingID] > 1 {
			track.DuplicateRecording = true
			track.Issues = append(track.Issues, VaultDuplicateRecording)
		}
		if e.FileID != "" && files[e.FileID] > 1 {
			track.DuplicateFile = true
			track.Issues = append(track.Issues, VaultDuplicateFile)
		}
		if track.DuplicateRecording || track.DuplicateFile {
			duplicates++
		}
		if e.Duration > 0 && e.Size > 0 {
			audio++
		}
		if track.HasReplayGain {
			replayGain++
		}
		tracks[i] = track

		done := i + 1
		if done%25 == 0 || time.Since(lastAt) >= 100*time.Millisecond {
			if err := send("checking", done); err != nil {
				return VaultSnapshot{}, err
			}
		}
	}
	if lastStage != "checking" || lastDone != total {
		if err := send("checking", total); err != nil {
			return VaultSnapshot{}, err
		}
	}

	recordingGroups, fileGroups := 0, 0
	for _, n := range recordings {
		if n > 1 {
			recordingGroups++
		}
	}
	for _, n := range files {
		if n > 1 {
			fileGroups++
		}
	}
	duplicateDetail := fmt.Sprintf("Suspected only: %d recording groups · %d file groups", recordingGroups, fileGroups)
	if !completeIdentity {
		duplicateDetail += fmt.Sprintf(" · complete identity coverage %d/%d, count may be incomplete", completeIdentities, total)
	}
	metrics := map[VaultMetricKey]VaultMetric{
		VaultTotal:     vaultKnownMetric(VaultTotal, int64(total), "All indexed tracks, including ghosts"),
		VaultAvailable: vaultKnownMetric(VaultAvailable, available, "Files found by os.Stat"),
		VaultLyrics:    vaultKnownMetric(VaultLyrics, lyricCount, fmt.Sprintf("%d timed · %d untimed · %d instrumental · %d missing · %d unreadable · %d unknown", timed, untimed, instrumental, missingLyrics, lyricErrors, unknownLyrics)),
		VaultCovers: vaultKnownMetric(VaultCovers, covers,
			fmt.Sprintf("Embedded %d · Sidecar %d · No artwork in the file %d · Tags unreadable %d · Not recorded %d", coverEmbedded, coverSidecar, coverNone, coverUnreadable, coverUnknown)),
		VaultMetadata:   vaultKnownMetric(VaultMetadata, metadata, fmt.Sprintf("Tracks missing artist %d · album %d · duration %d", missingArtist, missingAlbum, missingDuration)),
		VaultDuplicates: vaultKnownMetric(VaultDuplicates, duplicates, duplicateDetail),
		VaultAudio:      vaultKnownMetric(VaultAudio, audio, "Duration + size only; codec, sample rate and channels not scanned"),
		VaultReplayGain: vaultKnownMetric(VaultReplayGain, replayGain, "Tracks with non-zero indexed gain or peak"),
	}
	if total > 0 && !completeIdentity && duplicates == 0 {
		metrics[VaultDuplicates] = vaultUnknownMetric(VaultDuplicates, fmt.Sprintf("Complete RecordingID + FileID coverage %d/%d; zero is not conclusive", completeIdentities, total))
	}
	if total > 0 && !hasAudio {
		metrics[VaultAudio] = vaultUnknownMetric(VaultAudio, "No complete duration and size in the index")
	}
	if total > 0 && !hasReplayGain {
		// The index has no presence bit: zero may mean an absent tag or a real
		// zero measurement, so it must not be reported as a measured zero.
		metrics[VaultReplayGain] = vaultUnknownMetric(VaultReplayGain, "Index cannot distinguish absent tags from zero")
	}

	return VaultSnapshot{Tracks: tracks, Metrics: metrics, Total: total, AsOf: time.Now()}, nil
}

func cloneVaultTrack(it *item) music.Track {
	track := it.public()
	track.Artists = slices.Clone(track.Artists)
	track.Album.Artists = slices.Clone(track.Album.Artists)
	return track
}

func vaultLyricsState(l *music.Lyrics, err error) string {
	if err != nil || l == nil {
		return "error"
	}
	if len(l.Lines) > 0 || lrcTime.MatchString(l.LRC) || lrcTime.MatchString(l.Translation) {
		return "timed"
	}
	if strings.TrimSpace(l.LRC) != "" || strings.TrimSpace(l.Translation) != "" {
		return "untimed"
	}
	reason := strings.ToLower(l.Reason)
	switch {
	case l.Instrumental || strings.Contains(reason, "instrumental"):
		return "instrumental"
	case strings.Contains(reason, "could not be read"):
		return "error"
	case strings.Contains(reason, "no lyrics"):
		return "missing"
	default:
		return "unknown"
	}
}

func vaultKnownMetric(key VaultMetricKey, value int64, detail string) VaultMetric {
	return VaultMetric{Key: key, Value: &value, State: VaultKnown, Detail: detail}
}

func vaultUnknownMetric(key VaultMetricKey, detail string) VaultMetric {
	return VaultMetric{Key: key, State: VaultNotScanned, Detail: detail}
}
