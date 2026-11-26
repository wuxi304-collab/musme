package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"musme/internal/local"
	"musme/internal/music"
)

type vaultState struct {
	snapshot     *local.VaultSnapshot
	loading      bool
	failed       string
	query        string
	filter       local.VaultMetricKey
	availability string
	selected     string
	list         ui.ListState
	progress     local.VaultProgress
	gen          uint64
	cancel       func()
}

var saveVaultReport = func(a *app, name string) string {
	dir, _ := mygo.App.Path(mygo.PathDownloads)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:            a.win,
		Title:             T("Export Vault Report"),
		DefaultPath:       filepath.Join(dir, name),
		ButtonLabel:       T("Export"),
		CreateDirectories: true,
	})
	if err != nil {
		return ""
	}
	return path
}

func (a *app) loadVault() {
	if a.vault.snapshot == nil && !a.vault.loading && a.vault.failed == "" {
		a.startVault()
	}
}

func (a *app) startVault() {
	if a.local == nil {
		a.vault.failed = T("The local library is unavailable.")
		return
	}
	a.cancelVault()
	ctx, cancel := context.WithCancel(context.Background())
	a.vault.cancel = cancel
	a.vault.gen++
	gen := a.vault.gen
	a.vault.loading, a.vault.failed = true, ""
	a.vault.progress = local.VaultProgress{}
	go func() {
		snapshot, err := a.local.VaultSnapshot(ctx, func(progress local.VaultProgress) {
			a.post(func() {
				if a.vault.gen == gen && a.vault.loading {
					a.vault.progress = progress
				}
			})
		})
		a.post(func() {
			a.finishVault(gen, snapshot, err)
		})
	}()
}

func (a *app) finishVault(gen uint64, snapshot local.VaultSnapshot, err error) {
	if a.vault.gen != gen {
		return
	}
	a.vault.cancel, a.vault.loading = nil, false
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			a.vault.failed = T("The library audit failed. Try again.")
		}
		return
	}
	a.vault.snapshot = &snapshot
	if len(snapshot.Tracks) > 0 && !a.vaultHasTrack(a.vault.selected) {
		a.vault.selected = snapshot.Tracks[0].Track.ID
	}
}

func (a *app) cancelVault() {
	if a.vault.cancel != nil {
		a.vault.cancel()
	}
	a.vault.cancel, a.vault.loading = nil, false
	a.vault.gen++
}

func (a *app) vaultHasTrack(id string) bool {
	if a.vault.snapshot == nil {
		return false
	}
	for _, track := range a.vault.snapshot.Tracks {
		if track.Track.ID == id {
			return true
		}
	}
	return false
}

func (a *app) vaultPage(c *ui.Context) {
	p := a.pal
	w, _ := c.Size()
	a.scrollPage(c, func() {
		a.heading(c, T("Vault"), T("Read-only library workspace"))
		ui.Text(c, T("Vault reads the existing local index. It does not rescan, modify, merge, or upload music files.")).
			FontSize(13).TextColor(p.muted).MaxWidth(720).Margin(0, 0, 18, 0)
		a.vaultActions(c)
		if a.vault.failed != "" {
			ui.Text(c, a.vault.failed).FontSize(13).TextColor(p.danger).Margin(0, 0, 14, 0)
		}
		if a.vault.snapshot == nil {
			if a.vault.loading {
				a.vaultProgress(c)
				a.empty(c, T("Auditing the local index…"))
			} else {
				a.empty(c, T("Not scanned"))
			}
			return
		}
		a.vaultMetrics(c)
		a.vaultBatchPreview(c)
		ui.Row(c).Gap(10).Margin(24, 0, 12, 0).Children(func() {
			in := ui.TextInputBase(c.Key("vault-search"), &a.vault.query).Grow(1).MinWidth(0).
				Placeholder(T("Search title, artist, album, or path")).Label(T("Search Vault")).FontSize(13.5)
			in.OnChange(func() { a.vault.selected = "" })
			in.OnSubmit(func() {})
		})
		ui.Row(c).Gap(8).Wrap().Margin(0, 0, 12, 0).Children(func() {
			if pillButton(c.Key("vault-all"), iconAlbum, T("All Tracks"), p.hover, p.text).Clicked() {
				a.vault.filter, a.vault.availability = "", ""
				a.vault.selected = ""
				a.vault.list.ScrollTo(0, ui.Start)
			}
			if pillButton(c.Key("vault-present"), iconCheck, T("Present"), p.hover, p.text).Clicked() {
				a.vault.filter, a.vault.availability = "", "present"
				a.vault.selected = ""
				a.vault.list.ScrollTo(0, ui.Start)
			}
			if pillButton(c.Key("vault-missing"), iconX, T("Missing"), p.hover, p.text).Clicked() {
				a.vault.filter, a.vault.availability = "", "missing"
				a.vault.selected = ""
				a.vault.list.ScrollTo(0, ui.Start)
			}
			if pillButton(c.Key("vault-stat-error"), iconX, T("Stat error"), p.hover, p.text).Clicked() {
				a.vault.filter, a.vault.availability = "", "error"
				a.vault.selected = ""
				a.vault.list.ScrollTo(0, ui.Start)
			}
		})
		tracks := a.vaultTracks()
		ui.Text(c, Tf("%d tracks", len(tracks))).FontSize(12).TextColor(p.muted).Margin(0, 0, 10, 0)
		wide := w-navWidth(c) >= 1050
		list := func() {
			a.vaultTrackList(c, tracks)
		}
		inspector := func() {
			a.vaultInspector(c)
		}
		if wide {
			ui.Row(c).Gap(14).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(list)
				ui.Column(c).Width(330).Shrink(0).Children(inspector)
			})
		} else {
			ui.Column(c).Gap(14).Children(func() {
				list()
				inspector()
			})
		}
	})
}

func (a *app) vaultActions(c *ui.Context) {
	p := a.pal
	ui.Row(c).Gap(10).Wrap().Children(func() {
		if a.vault.loading {
			if pillButton(c.Key("cancel-vault"), iconX, T("Cancel"), p.hover, p.text).Clicked() {
				a.cancelVault()
			}
		} else {
			label, icon := T("Run Audit"), iconRefresh
			if a.vault.snapshot != nil {
				label = T("Audit Again")
			}
			if pillButton(c.Key("run-vault"), icon, label, p.hover, p.text).Clicked() {
				a.startVault()
			}
		}
		export := pillButton(c.Key("export-vault"), iconDown, T("Export Report"), p.hover, p.text)
		if a.vault.snapshot == nil {
			export.Disabled(true).Opacity(0.45)
		}
		if export.Clicked() {
			a.exportVault()
		}
	})
	if a.vault.snapshot != nil {
		ui.Text(c, Tf("Snapshot: %s", a.vault.snapshot.AsOf.Local().Format("2006-01-02 15:04:05"))).
			FontSize(11.5).TextColor(p.faint).Margin(8, 0, 0, 0)
	}
}

func (a *app) vaultProgress(c *ui.Context) {
	progress := a.vault.progress
	ui.Row(c).Gap(10).AlignItems(ui.Center).Margin(0, 0, 14, 0).Children(func() {
		ui.Text(c, progress.Stage).FontSize(12).TextColor(a.pal.muted).Grow(1)
		ui.Text(c, fmt.Sprintf("%d / %d", progress.Done, progress.Total)).FontSize(12).TextColor(a.pal.muted)
	})
	if progress.Total > 0 {
		ui.Box(c).Height(4).Radius(2).Background(a.pal.press).Children(func() {
			ui.Box(c).WidthPercent(float32(progress.Done) / float32(progress.Total) * 100).Height(4).Radius(2).Background(a.pal.accent)
		})
	}
}

func (a *app) vaultMetrics(c *ui.Context) {
	metrics := []struct {
		key   local.VaultMetricKey
		title string
	}{
		{local.VaultTotal, T("Total Tracks")},
		{local.VaultAvailable, T("Available Files")},
		{local.VaultLyrics, T("Lyrics")},
		{local.VaultCovers, T("Covers")},
		{local.VaultMetadata, T("Metadata Issues")},
		{local.VaultDuplicates, T("Suspected Duplicates")},
		{local.VaultAudio, T("Indexed Audio Data")},
		{local.VaultReplayGain, T("ReplayGain Values")},
	}
	w, _ := c.Size()
	columns := 2
	if w-navWidth(c) >= 1050 {
		columns = 4
	}
	for start := 0; start < len(metrics); start += columns {
		end := min(start+columns, len(metrics))
		ui.Row(c.Key(fmt.Sprintf("vault-metrics-%d", start))).Gap(10).Margin(0, 0, 10, 0).Children(func() {
			for _, metric := range metrics[start:end] {
				value, present := a.vault.snapshot.Metrics[metric.key]
				clickable := present && value.State == local.VaultKnown && value.Value != nil
				card := ui.ButtonBase(c.Key(metric.key)).Column().Gap(6).Grow(1).Basis(0).MinWidth(0).Height(104).Padding(13).
					Radius(12).Border(1, a.pal.hairline).AlignItems(ui.Stretch).Justify(ui.Start).Label(metric.title).Disabled(!clickable)
				card.Background(a.pal.surface)
				if a.vault.filter == metric.key {
					card.Border(1.5, a.pal.accent).Background(a.pal.accent.Alpha(0.08))
				} else if clickable && card.Hovered() {
					card.Background(a.pal.hover)
				}
				card.Children(func() {
					ui.Text(c, metric.title).FontSize(11.5).FontWeight(600).TextColor(a.pal.muted).SingleLine()
					if clickable {
						ui.Text(c, fmt.Sprintf("%d", *value.Value)).FontSize(25).FontWeight(750).TextColor(a.pal.text)
					} else {
						ui.Text(c, T("Not scanned")).FontSize(17).FontWeight(650).TextColor(a.pal.faint)
					}
					if present && value.Detail != "" {
						ui.Text(c, value.Detail).FontSize(10.5).TextColor(a.pal.faint).SingleLine()
					}
				})
				if card.Clicked() && clickable {
					a.vault.filter = metric.key
					a.vault.availability = ""
					a.vault.selected = ""
					a.vault.list.ScrollTo(0, ui.Start)
				}
			}
		})
	}
}

func (a *app) vaultBatchPreview(c *ui.Context) {
	metrics := a.vault.snapshot.Metrics
	var missingCovers *int64
	if metric := metrics[local.VaultCovers]; metric.Value != nil {
		value := max(int64(0), int64(a.vault.snapshot.Total)-*metric.Value)
		missingCovers = &value
	}
	rows := []struct {
		label string
		value *int64
	}{
		{T("Metadata issues"), metrics[local.VaultMetadata].Value},
		{T("Cover lookup"), missingCovers},
		{T("Duplicate review"), metrics[local.VaultDuplicates].Value},
	}
	panel := ui.Column(c).Padding(14).Gap(8).Radius(12).Background(a.pal.surface).Border(1, a.pal.hairline).Margin(0, 0, 12, 0)
	panel.Children(func() {
		ui.Text(c, T("Batch Change Preview")).FontSize(13).FontWeight(700)
		ui.Text(c, T("Read-only impact estimate. No changes are applied.")).FontSize(11.5).TextColor(a.pal.muted)
		for _, row := range rows {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, row.label).FontSize(12).Grow(1)
				if row.value != nil {
					ui.Text(c, Tf("%d tracks", *row.value)).FontSize(12).FontWeight(650).TextColor(a.pal.accent)
				} else {
					ui.Text(c, T("Not scanned")).FontSize(12).TextColor(a.pal.faint)
				}
			})
		}
	})
}

func (a *app) vaultTracks() []local.VaultTrack {
	if a.vault.snapshot == nil {
		return nil
	}
	query := strings.ToLower(strings.TrimSpace(a.vault.query))
	var tracks []local.VaultTrack
	for _, track := range a.vault.snapshot.Tracks {
		if a.vault.availability != "" && track.Available != a.vault.availability {
			continue
		}
		if !a.vaultMatches(track) {
			continue
		}
		if query != "" {
			text := strings.ToLower(track.Track.Name + "\n" + track.Track.ArtistNames() + "\n" + track.Track.Album.Name + "\n" + track.Path)
			if !strings.Contains(text, query) {
				continue
			}
		}
		tracks = append(tracks, track)
	}
	return tracks
}

func (a *app) vaultMatches(track local.VaultTrack) bool {
	switch a.vault.filter {
	case "", local.VaultTotal:
		return true
	case local.VaultAvailable:
		return track.Available == "present"
	case local.VaultLyrics:
		return track.Lyrics == "timed" || track.Lyrics == "untimed"
	case local.VaultCovers:
		return track.Cover
	case local.VaultMetadata:
		return len(track.Track.Artists) == 0 || track.Track.Album.Name == "" || track.Track.Duration <= 0
	case local.VaultDuplicates:
		return track.DuplicateRecording || track.DuplicateFile
	case local.VaultAudio:
		return track.Size > 0 && track.Track.Duration > 0
	case local.VaultReplayGain:
		return track.HasReplayGain
	default:
		return true
	}
}

func (a *app) vaultTrackList(c *ui.Context, tracks []local.VaultTrack) {
	a.vault.list.Key = func(row int) any { return tracks[row].Track.ID }
	ui.List(c.Key("vault-tracks"), &a.vault.list, len(tracks), func(row int) {
		track := &tracks[row]
		item := ui.ButtonBase(c.Key(track.Track.ID)).Height(62).Padding(8, 10).Gap(10).Radius(10).
			AlignItems(ui.Center).FocusRing(false).Label(track.Track.Name).ContextMenu(a.songItems(&track.Track, ""))
		if a.vault.selected == track.Track.ID {
			item.Background(a.pal.accent.Alpha(0.12))
		} else if item.Hovered() {
			item.Background(a.pal.hover)
		}
		item.Children(func() {
			a.cover(c, track.Track.Album.ImageURL, 84, 40, 6)
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, track.Track.Name).FontSize(13).FontWeight(600).SingleLine()
				ui.Text(c, track.Track.ArtistNames()).FontSize(11.5).TextColor(a.pal.muted).SingleLine()
			})
			ui.Text(c, a.vaultAvailability(track)).FontSize(10.5).TextColor(a.vaultIssueColor(track)).SingleLine()
		})
		if item.Clicked() {
			a.vault.selected = track.Track.ID
		}
	}).Height(340).Gap(3)
	if len(tracks) == 0 {
		a.empty(c, T("No tracks match this view"))
	}
}

func (a *app) vaultInspector(c *ui.Context) {
	p := a.pal
	panel := ui.Column(c.Key("vault-inspector")).Padding(16).Gap(12).Radius(14).Background(p.surface).Border(1, p.hairline)
	panel.Children(func() {
		ui.Text(c, T("Evidence")).FontSize(15).FontWeight(700)
		if a.vault.selected == "" || a.vault.snapshot == nil {
			ui.Text(c, T("Select a track to inspect its indexed evidence.")).FontSize(12.5).TextColor(p.muted)
			return
		}
		var selected *local.VaultTrack
		for i := range a.vault.snapshot.Tracks {
			if a.vault.snapshot.Tracks[i].Track.ID == a.vault.selected {
				selected = &a.vault.snapshot.Tracks[i]
				break
			}
		}
		if selected == nil {
			ui.Text(c, T("Select a track to inspect its indexed evidence.")).FontSize(12.5).TextColor(p.muted)
			return
		}
		track := &selected.Track
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, track.Name).FontSize(16).FontWeight(700).MaxLines(2)
			ui.Text(c, track.ArtistNames()).FontSize(12).TextColor(p.muted)
		})
		if !track.Unavailable && selected.Available == "present" {
			if pillButton(c.Key("vault-play"), iconPlay, T("Play"), p.accent, p.onAccent).Clicked() {
				a.pl.PlayTrack([]music.Track{*track}, 0)
			}
		}
		a.vaultField(c, T("Stable Track ID"), track.ID)
		a.vaultField(c, T("File"), selected.Path)
		a.vaultField(c, T("Availability"), a.vaultAvailability(selected))
		a.vaultField(c, T("Lyrics"), a.vaultLyrics(selected))
		a.vaultField(c, T("Cover"), Tf("%t", selected.Cover))
		a.vaultField(c, T("Duration"), vaultDuration(track.Duration))
		a.vaultField(c, T("Indexed Size"), vaultSize(selected.Size))
		a.vaultField(c, T("Technical Parameters"), T("Not scanned"))
		if selected.HasReplayGain {
			a.vaultField(c, T("ReplayGain"), fmt.Sprintf("%.2f dB / %.2f dB", selected.Gain, selected.Peak))
		}
		if selected.DuplicateRecording {
			ui.Text(c, T("Suspected duplicate recording; tracks are never merged automatically.")).FontSize(11.5).TextColor(p.danger)
		}
		if selected.DuplicateFile {
			ui.Text(c, T("Suspected duplicate file identity; tracks are never merged automatically.")).FontSize(11.5).TextColor(p.danger)
		}
		for _, issue := range selected.Issues {
			ui.Text(c, a.vaultIssue(issue)).FontSize(11.5).TextColor(p.danger)
		}
	})
}

func (a *app) vaultField(c *ui.Context, label, value string) {
	ui.Column(c).Gap(3).Children(func() {
		ui.Text(c, label).FontSize(10.5).FontWeight(650).TextColor(a.pal.faint)
		ui.Text(c, value).FontSize(11.5).TextColor(a.pal.text).MaxLines(4)
	})
}

func (a *app) vaultAvailability(track *local.VaultTrack) string {
	switch track.Available {
	case "present":
		return T("Present")
	case "missing":
		return T("Missing")
	case "error":
		return T("Stat error")
	default:
		return T("Unknown")
	}
}

func (a *app) vaultLyrics(track *local.VaultTrack) string {
	switch track.Lyrics {
	case "timed":
		return T("Timed")
	case "untimed":
		return T("Untimed")
	case "instrumental":
		return T("Instrumental")
	case "missing":
		return T("Missing")
	case "error":
		return T("Read error")
	default:
		return T("Unknown")
	}
}

func (a *app) vaultIssueColor(track *local.VaultTrack) ui.Color {
	if track.Available == "present" {
		return a.pal.muted
	}
	return a.pal.danger
}

func (a *app) vaultIssue(issue local.VaultIssue) string {
	switch issue {
	case local.VaultMissingFile:
		return T("The indexed file is missing")
	case local.VaultStatError:
		return T("The file could not be checked")
	case local.VaultMissingLyrics:
		return T("No lyrics were found")
	case local.VaultInstrumental:
		return T("Instrumental")
	case local.VaultMissingCover:
		return T("No indexed cover was found")
	case local.VaultMissingArtist:
		return T("Artist metadata is missing")
	case local.VaultMissingAlbum:
		return T("Album metadata is missing")
	case local.VaultMissingDuration:
		return T("Duration metadata is missing")
	case local.VaultDuplicateRecording:
		return T("Suspected duplicate recording")
	case local.VaultDuplicateFile:
		return T("Suspected duplicate file")
	default:
		return string(issue)
	}
}

func vaultDuration(ms int64) string {
	if ms <= 0 {
		return T("Unknown")
	}
	d := time.Duration(ms) * time.Millisecond
	return fmt.Sprintf("%d:%02d", int(d/time.Minute), int(d/time.Second)%60)
}

func vaultSize(size int64) string {
	if size <= 0 {
		return T("Unknown")
	}
	if size < 1<<20 {
		return fmt.Sprintf("%.1f KiB", float64(size)/(1<<10))
	}
	return fmt.Sprintf("%.1f MiB", float64(size)/(1<<20))
}

func (a *app) exportVault() {
	if a.vault.snapshot == nil {
		return
	}
	data, err := json.MarshalIndent(a.vault.snapshot, "", "  ")
	if err != nil {
		a.vault.failed = T("The report could not be prepared.")
		return
	}
	name := "musme-vault-" + a.vault.snapshot.AsOf.Local().Format("2006-01-02") + ".json"
	go func() {
		path := saveVaultReport(a, name)
		if path == "" {
			return
		}
		err := os.WriteFile(path, data, 0o600)
		a.post(func() {
			if err != nil {
				a.vault.failed = T("The report could not be saved.")
				return
			}
			a.toast = T("Vault report exported")
		})
	}()
}
