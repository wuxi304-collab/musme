package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/lyrics"
)

// D3 frames show the real lyrics, stage, Lab and in-memory draft in light and dark themes.
func TestD3Frames(t *testing.T) {
	dir := framesDir(t)
	defer i18n.SetLanguage(i18n.English)
	lines := lyrics.Build(
		"[00:04.00]The sky goes green at the edges\n[00:09.00]And everyone stops to look\n[00:14.00]Nobody says a word\n[00:20.00]We stay until the morning",
		"[00:04.00]天边泛起绿光\n[00:09.00]所有人都停下来看\n[00:14.00]没有人说话\n[00:20.00]我们一直留到清晨",
	)
	for _, dark := range []bool{false, true} {
		for _, pane := range []struct {
			name string
			id   int
		}{{"lyrics", paneLyrics}, {"stage", paneStage}} {
			a := newTestApp()
			a.pl.Cue(framesTracks(a))
			a.pl.SetLyrics(lines)
			a.pl.SetLyricsInfo(lyrics.Meta{Source: "song.lrc", Format: "LRC with translation"})
			a.pl.Hold(9 * time.Second)
			a.nowPlaying, a.npPane = true, pane.id
			a.settings.StageSparks = true
			tt := ui.NewTester(a.view, 1180, 780)
			tt.SetDark(dark)
			tt.Advance(2 * time.Second)
			tt.Frame()
			name := "d3-" + pane.name + "-light.png"
			if dark {
				name = "d3-" + pane.name + "-dark.png"
			}
			saveFrame(t, dir, name, tt.Image())
			if !dark {
				tt = ui.NewTester(a.view, 900, 700)
				tt.Advance(2 * time.Second)
				tt.Frame()
				saveFrame(t, dir, "d3-"+pane.name+"-narrow.png", tt.Image())
			}
		}
		for _, narrow := range []bool{false, true} {
			a := newTestApp()
			a.settingsPage = "experiments"
			a.settings.Smoke, a.settings.Fog, a.settings.GrowFromCover = true, true, true
			w, h := 1000, 800
			name := "d3-lab-light.png"
			if dark {
				name = "d3-lab-dark.png"
			}
			if narrow {
				w, h = 640, 800
				name = "d3-lab-narrow-light.png"
				if dark {
					name = "d3-lab-narrow-dark.png"
				}
			}
			tt := ui.NewTester(a.settingsView, w, h)
			tt.SetDark(dark)
			settled(tt)
			saveFrame(t, dir, name, tt.Image())
		}
	}
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lines)
	a.pl.Hold(9 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.openLyricDraft()
	a.lyricDraft.text = "The sky turns green at the edge"
	a.editLyricDraft(&a.lyricDraft.text, &a.lyricDraft.translation)
	a.lyricDraft.preview = true
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	saveFrame(t, dir, "d3-lyric-draft.png", tt.Image())
}
