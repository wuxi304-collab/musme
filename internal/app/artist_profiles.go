package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"sync"

	"golang.org/x/text/width"

	enrich "musme/internal/enrichment"
)

// artistProfile is what the data side knows about an artist, from its file.
// Empty fields are unknown; an ambiguous name is not a profile to show.
type artistProfile struct {
	Name           string   `json:"name"`
	Aliases        []string `json:"aliases,omitempty"`
	Ambiguous      bool     `json:"ambiguous"`
	Biography      string   `json:"biography"`
	Description    string   `json:"description,omitempty"`
	Born           string   `json:"born"`
	Died           string   `json:"died,omitempty"`
	Country        string   `json:"country"`
	Genres         []string `json:"genres,omitempty"`
	Occupations    []string `json:"occupations,omitempty"`
	Instruments    []string `json:"instruments,omitempty"`
	ActiveFrom     string   `json:"activeFrom,omitempty"`
	ActiveTo       string   `json:"activeTo,omitempty"`
	Website        string   `json:"website,omitempty"`
	QID            string   `json:"qid,omitempty"`
	MusicBrainzURL string   `json:"musicbrainzUrl,omitempty"`
	SourceURL      string   `json:"sourceUrl"`
	FetchedAt      string   `json:"fetchedAt"`
}

type artistProfileFile struct {
	Version  int             `json:"version"`
	Profiles []artistProfile `json:"profiles"`
}

var artistProfileWriteMu sync.Mutex

type artistProfileCache struct {
	loaded  bool
	mod     time.Time
	checked time.Time
	byName  map[string]artistProfile
}

// artistProfilesFile is where the data side writes what it found.
func artistProfilesFile() string {
	return filepath.Join(userDataDir(""), "artist-profiles.json")
}

// profileFor returns the profile of the artist with this name, if the data
// side found one that is not ambiguous. The file is reread when it changes,
// at most every few seconds, so a profile written while the app runs shows.
func (a *app) profileFor(name string) (artistProfile, bool) {
	a.loadArtistProfiles()
	p, ok := a.profiles.byName[artistProfileKey(name)]
	if (!ok || p.Ambiguous) && len(p.Aliases) > 0 {
		for _, alias := range p.Aliases {
			if candidate, exists := a.profiles.byName[artistProfileKey(alias)]; exists && !candidate.Ambiguous {
				return candidate, true
			}
		}
	}
	if !ok || p.Ambiguous {
		return p, false
	}
	return p, true
}

// artistSuggestionDetail is the one line under an artist in the search
// field's drop-down: what they are known for, if the data side knows.
func artistSuggestionDetail(a *app, name string) string {
	p, ok := a.profileFor(name)
	if !ok {
		return ""
	}
	if bio := strings.TrimSpace(p.Biography); bio != "" {
		return bio
	}
	var bits []string
	if p.Country != "" {
		bits = append(bits, p.Country)
	}
	if p.Born != "" {
		bits = append(bits, p.Born)
	}
	return strings.Join(bits, " · ")
}

func (a *app) loadArtistProfiles() {
	cache := &a.profiles
	if cache.loaded && !cache.checked.IsZero() && time.Since(cache.checked) < 5*time.Second {
		return
	}
	cache.checked = time.Now()
	path := artistProfilesFile()
	info, err := os.Stat(path)
	if err != nil {
		cache.loaded = true
		return
	}
	if cache.loaded && info.ModTime().Equal(cache.mod) {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var file artistProfileFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return
	}
	byName := make(map[string]artistProfile, len(file.Profiles)*2)
	for _, p := range file.Profiles {
		// Version 1 stored the QID only as the Wikidata source URL.
		if p.QID == "" {
			p.QID = artistQIDFromURL(p.SourceURL)
		}
		if p.MusicBrainzURL == "" {
			p.MusicBrainzURL = artistMusicBrainzURLFromSource(p.SourceURL)
		}
		key := artistProfileKey(p.Name)
		if key != "" {
			byName[key] = p
		}
		for _, alias := range p.Aliases {
			if aliasKey := artistProfileKey(alias); aliasKey != "" {
				byName[aliasKey] = p
			}
		}
	}
	cache.loaded, cache.mod, cache.byName = true, info.ModTime(), byName
}

func (p artistProfile) request(req enrich.Request) enrich.Request {
	if p.QID != "" && req.Identity.ArtistQID == "" {
		req.Identity.ArtistQID = p.QID
	}
	if p.MusicBrainzURL != "" && req.Identity.ArtistMBID == "" {
		if id := artistMBIDFromURL(p.MusicBrainzURL); id != "" {
			req.Identity.ArtistMBID = id
		}
	}
	req.Aliases = append([]string(nil), p.Aliases...)
	if p.Name != "" && !sameArtistProfileName(p.Name, req.Artist) {
		req.Aliases = append(req.Aliases, p.Name)
	}
	if p.QID != "" {
		req.Aliases = append(req.Aliases, p.Name)
	}
	return req
}

func artistQIDFromURL(raw string) string {
	const prefix = "https://www.wikidata.org/wiki/"
	id := strings.TrimSpace(raw)
	if !strings.HasPrefix(id, prefix) {
		return ""
	}
	id = strings.TrimPrefix(id, prefix)
	if i := strings.IndexAny(id, "/?#"); i >= 0 {
		id = id[:i]
	}
	if len(id) < 2 || id[0] != 'Q' {
		return ""
	}
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return id
}

func artistMusicBrainzURLFromSource(raw string) string {
	if artistMBIDFromURL(raw) != "" {
		return raw
	}
	return ""
}

func artistMBIDFromURL(raw string) string {
	const prefix = "https://musicbrainz.org/artist/"
	id := strings.TrimSpace(strings.TrimSuffix(raw, "/"))
	if strings.HasPrefix(id, prefix) {
		id = strings.TrimPrefix(id, prefix)
		if i := strings.IndexAny(id, "/?#"); i >= 0 {
			id = id[:i]
		}
	}
	if len(id) != 36 {
		return ""
	}
	for i, r := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return ""
			}
		} else if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return ""
		}
	}
	return id
}

func sameArtistProfileName(a, b string) bool {
	return artistProfileKey(a) != "" && artistProfileKey(a) == artistProfileKey(b)
}

// mergeArtistProfile keeps an existing unresolved name available for matching
// while replacing facts with a newly verified answer.
func mergeArtistProfile(previous artistProfile, data enrich.ArtistProfile, sourceURL string, now time.Time) artistProfile {
	merged := previous
	merged.Name = firstNonEmpty(data.Name, previous.Name)
	merged.Ambiguous = false
	merged.QID = firstNonEmpty(data.QID, previous.QID)
	merged.SourceURL = firstNonEmpty(sourceURL, previous.SourceURL)
	merged.FetchedAt = now.UTC().Format(time.RFC3339)
	merged.Biography = firstNonEmpty(data.Biography, previous.Biography)
	merged.Description = firstNonEmpty(data.Description, previous.Description)
	merged.Born = firstNonEmpty(data.Born, previous.Born)
	merged.Died = firstNonEmpty(data.Died, previous.Died)
	merged.Country = firstNonEmpty(data.Country, previous.Country)
	merged.Genres = firstStrings(data.Genres, previous.Genres)
	merged.Occupations = firstStrings(data.Occupations, previous.Occupations)
	merged.Instruments = firstStrings(data.Instruments, previous.Instruments)
	merged.ActiveFrom = firstNonEmpty(data.ActiveFrom, previous.ActiveFrom)
	merged.ActiveTo = firstNonEmpty(data.ActiveTo, previous.ActiveTo)
	merged.Website = firstNonEmpty(data.Website, previous.Website)
	return merged
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstStrings(values, fallback []string) []string {
	if len(values) > 0 {
		return append([]string(nil), values...)
	}
	return append([]string(nil), fallback...)
}

func mergeArtistProfileFile(file artistProfileFile, profile artistProfile) artistProfileFile {
	out := artistProfileFile{Version: 1, Profiles: make([]artistProfile, 0, len(file.Profiles)+1)}
	merged := false
	for _, existing := range file.Profiles {
		sameName := sameArtistProfileName(existing.Name, profile.Name) || len(profile.Aliases) > 0 && artistProfileKeyIn(profile.Aliases, existing.Name)
		sameQID := profile.QID != "" && strings.EqualFold(existing.QID, profile.QID)
		sameMBID := profile.MusicBrainzURL != "" && existing.MusicBrainzURL == profile.MusicBrainzURL
		if merged && (sameName || sameQID || sameMBID) {
			continue
		}
		if !merged && (sameName || sameQID || sameMBID) {
			profile.Aliases = appendUniqueStrings(profile.Aliases, existing.Aliases, []string{existing.Name})
			profile.MusicBrainzURL = firstNonEmpty(profile.MusicBrainzURL, existing.MusicBrainzURL)
			profile.SourceURL = firstNonEmpty(profile.SourceURL, existing.SourceURL)
			profile.Biography = firstNonEmpty(profile.Biography, existing.Biography)
			profile.Description = firstNonEmpty(profile.Description, existing.Description)
			profile.Born = firstNonEmpty(profile.Born, existing.Born)
			profile.Died = firstNonEmpty(profile.Died, existing.Died)
			profile.Country = firstNonEmpty(profile.Country, existing.Country)
			profile.Genres = firstStrings(profile.Genres, existing.Genres)
			profile.Occupations = firstStrings(profile.Occupations, existing.Occupations)
			profile.Instruments = firstStrings(profile.Instruments, existing.Instruments)
			profile.ActiveFrom = firstNonEmpty(profile.ActiveFrom, existing.ActiveFrom)
			profile.ActiveTo = firstNonEmpty(profile.ActiveTo, existing.ActiveTo)
			profile.Website = firstNonEmpty(profile.Website, existing.Website)
			profile.QID = firstNonEmpty(profile.QID, existing.QID)
			profile.Name = firstNonEmpty(profile.Name, existing.Name)
			profile.Ambiguous = false
			merged = true
			out.Profiles = append(out.Profiles, profile)
			continue
		}
		out.Profiles = append(out.Profiles, existing)
	}
	if !merged {
		out.Profiles = append(out.Profiles, profile)
	}
	sort.Slice(out.Profiles, func(i, j int) bool { return out.Profiles[i].Name < out.Profiles[j].Name })
	return out
}

func artistProfileKeyIn(aliases []string, name string) bool {
	key := artistProfileKey(name)
	for _, alias := range aliases {
		if artistProfileKey(alias) == key && key != "" {
			return true
		}
	}
	return false
}

func saveArtistProfile(profile artistProfile) error {
	path := artistProfilesFile()
	artistProfileWriteMu.Lock()
	defer artistProfileWriteMu.Unlock()
	var file artistProfileFile
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &file); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	file = mergeArtistProfileFile(file, profile)
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".artist-profiles-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return nil
}

// artistProfileKey is the same name key the data-side writer uses to merge
// profiles: width-folded, whitespace-collapsed and case-folded. It only finds
// a saved profile; the artist's display name is never rewritten.
func artistProfileKey(name string) string {
	name = width.Fold.String(name)
	name = strings.ReplaceAll(name, "\u2019", "'")
	name = strings.ReplaceAll(name, "\u2018", "'")
	name = strings.ReplaceAll(name, "\u201c", `"`)
	name = strings.ReplaceAll(name, "\u201d", `"`)
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.Join(strings.Fields(name), " ")
}
