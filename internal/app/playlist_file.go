package app

import (
	"errors"
	"log"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"musme/internal/local"
	"musme/internal/music"
)

// pickPlaylistFile asks for one M3U/M3U8 file. Tests replace it.
var pickPlaylistFile = func(a *app, got func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       T("Import Playlist"),
			ButtonLabel: T("Import"),
			Multiple:    false,
			Filters: []mygo.FileFilter{{
				Name:       T("Playlists"),
				Extensions: []string{"m3u", "m3u8"},
			}},
		})
		if err != nil {
			log.Printf("playlist import: choosing a file: %v", err)
			return
		}
		if len(paths) > 0 && paths[0] != "" {
			a.post(func() { got(paths[0]) })
		}
	}()
}

// savePlaylistFile asks where to export one playlist. Tests replace it.
var savePlaylistFile = func(a *app, suggested string, got func(string)) {
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       T("Export Playlist"),
			ButtonLabel: T("Export"),
			DefaultPath: suggested,
			Filters: []mygo.FileFilter{{
				Name:       T("M3U8 Playlist"),
				Extensions: []string{"m3u8"},
			}},
		})
		if err != nil {
			log.Printf("playlist export: choosing a destination: %v", err)
			return
		}
		if path != "" {
			a.post(func() { got(path) })
		}
	}()
}

func (a *app) canExportLocalPlaylist() bool {
	return a.local != nil && a.library.id == local.ID
}

func (a *app) importLocalPlaylist() {
	if !a.canExportLocalPlaylist() {
		return
	}
	lib := a.library
	src := a.local
	pickPlaylistFile(a, func(path string) {
		go func() {
			result, err := src.ImportPlaylistFile(path)
			a.post(func() {
				switch {
				case errors.Is(err, local.ErrNoMatchingTracks):
					a.toast = T("No songs in that playlist match this local library. Nothing was imported.")
					return
				case err != nil:
					log.Printf("playlist import: %v", err)
					a.toast = T("Couldn't import the playlist. Check the file and try again.")
					return
				}
				a.loadMine(lib)
				a.toast = playlistImportMessage(result)
				a.open(route{page: pagePlaylist, src: lib.id, id: result.Playlist.ID})
			})
		}()
	})
}

func playlistImportMessage(result local.ImportPlaylistResult) string {
	if result.Skipped == 0 {
		return Tf("Imported %d songs", result.Added)
	}
	return Tf("Imported %d songs; skipped %d entries not in this library or repeated", result.Added, result.Skipped)
}

func (a *app) exportLocalPlaylist(pl *music.Playlist) {
	if pl == nil || !a.canExportLocalPlaylist() {
		return
	}
	name := strings.TrimSpace(pl.Name)
	name = strings.NewReplacer(`\`, "_", "/", "_", ":", "_", "*", "_", "?", "_", `"`, "_", "<", "_", ">", "_", "|", "_").Replace(name)
	name = strings.Trim(name, " .")
	if name == "" {
		name = "playlist"
	}
	suggested := name + ".m3u8"
	savePlaylistFile(a, suggested, func(path string) {
		go func() {
			result, err := a.local.ExportPlaylistFile(pl.ID, path)
			a.post(func() {
				if err != nil {
					log.Printf("playlist export: %v", err)
					a.toast = T("Couldn't export the playlist. Choose another location and try again.")
					return
				}
				if result.Skipped == 0 {
					a.toast = Tf("Exported %d songs to %s", result.Tracks, filepath.Base(path))
				} else {
					a.toast = Tf("Exported %d songs to %s; %d unavailable tracks were skipped", result.Tracks, filepath.Base(path), result.Skipped)
				}
			})
		}()
	})
}
