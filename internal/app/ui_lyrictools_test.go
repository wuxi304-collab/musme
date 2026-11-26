package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/lyrics"
)

// Draft preview changes only the displayed copy; apply and discard stay in memory.
func TestLyricDraftPreviewApplyDiscard(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]original words\n", "[00:04.00]original translation\n"))
	a.pl.Hold(5 * time.Second)
	a.openLyricDraft()
	d := &a.lyricDraft
	d.text = "edited words"
	a.editLyricDraft(&d.text, &d.translation)
	d.preview = true
	shown := a.lyricsForDisplay(a.lyricDraft.base)
	playing, _ := a.pl.Lyrics()
	if shown[0].Text != "edited words" || playing[0].Text != "original words" {
		t.Fatalf("preview changed the wrong copy: shown=%q playing=%q base=%q text=%q key=%q draft=%q preview=%v selected=%d edits=%+v", shown[0].Text, playing[0].Text, d.base[0].Text, d.text, a.currentLyricTrackKey(), d.track, d.preview, d.selected, d.edits)
	}
	a.applyLyricDraft()
	playing, _ = a.pl.Lyrics()
	if playing[0].Text != "edited words" {
		t.Fatal("apply did not update the in-memory lyrics")
	}
	a.discardLyricDraft()
	playing, _ = a.pl.Lyrics()
	if playing[0].Text != "original words" {
		t.Fatal("discard did not restore the source lyrics")
	}
}

// Typing in the real draft field reaches the edit model and preview projection.
func TestLyricDraftTextInputReachesPreview(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]original words\n", ""))
	a.pl.Hold(5 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	if err := tt.Click("Lyrics Tools"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Edit Current Line"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	clickSettingRole(t, tt, ui.RoleTextField, "Original")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("edited words")
	tt.Frame()
	if got := a.lyricDraft.edits[a.lyricDraft.selected].text; got != "edited words" {
		t.Fatalf("typing produced draft text %q", got)
	}
	if err := tt.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.lyricsForDisplay(a.lyricDraft.base)[0].Text; got != "edited words" {
		t.Fatalf("preview shows %q", got)
	}
	if playing, _ := a.pl.Lyrics(); playing[0].Text != "original words" {
		t.Fatal("typing changed the player before apply")
	}
}

// Undo after apply rolls both the draft and the in-memory playback copy back.
func TestLyricDraftUndoRestoresAppliedPlayback(t *testing.T) {
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]original words\n", ""))
	a.pl.Hold(5 * time.Second)
	a.openLyricDraft()
	d := &a.lyricDraft
	d.text = "first edit"
	a.editLyricDraft(&d.text, &d.translation)
	a.applyLyricDraft()
	d.text = "second edit"
	a.editLyricDraft(&d.text, &d.translation)
	a.undoLyricDraft()
	if got := d.edits[d.selected].text; got != "first edit" {
		t.Fatalf("undo restored draft text %q", got)
	}
	if playing, _ := a.pl.Lyrics(); playing[0].Text != "first edit" {
		t.Fatalf("undo left applied playback at %q", playing[0].Text)
	}
	a.undoLyricDraft()
	if playing, _ := a.pl.Lyrics(); playing[0].Text != "original words" {
		t.Fatalf("second undo left applied playback at %q", playing[0].Text)
	}
}

// An applied edit can be returned to the original and applied again.
func TestLyricDraftCanApplyOriginalAfterEdit(t *testing.T) {
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]original words\n", ""))
	a.pl.Hold(5 * time.Second)
	a.openLyricDraft()
	d := &a.lyricDraft
	d.text = "edited words"
	a.editLyricDraft(&d.text, &d.translation)
	a.applyLyricDraft()
	d.text = "original words"
	a.editLyricDraft(&d.text, &d.translation)
	if !d.applied {
		t.Fatal("returning to the original lost the applied playback state")
	}
	a.applyLyricDraft()
	if playing, _ := a.pl.Lyrics(); playing[0].Text != "original words" {
		t.Fatalf("reapplying the original left playback at %q", playing[0].Text)
	}
}

// Discarding and reopening the same track leaves a usable edit map.
func TestLyricDraftCanEditAfterDiscard(t *testing.T) {
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]original words\n", ""))
	a.pl.Hold(5 * time.Second)
	a.openLyricDraft()
	a.lyricDraft.text = "discarded edit"
	a.editLyricDraft(&a.lyricDraft.text, &a.lyricDraft.translation)
	a.discardLyricDraft()
	a.openLyricDraft()
	a.lyricDraft.text = "new edit"
	a.editLyricDraft(&a.lyricDraft.text, &a.lyricDraft.translation)
	if got := a.lyricDraft.edits[a.lyricDraft.selected].text; got != "new edit" {
		t.Fatalf("reopened draft produced %q", got)
	}
}

// A draft left open cannot apply or discard over another track's lyrics.
func TestLyricDraftDoesNotCrossTracks(t *testing.T) {
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]first song\n", ""))
	a.pl.Hold(5 * time.Second)
	a.openLyricDraft()
	a.lyricDraft.text = "edited first song"
	a.editLyricDraft(&a.lyricDraft.text, &a.lyricDraft.translation)
	a.pl.Next()
	a.pl.SetLyrics(lyrics.Build("[00:04.00]second song\n", ""))
	a.applyLyricDraft()
	a.discardLyricDraft()
	if playing, _ := a.pl.Lyrics(); playing[0].Text != "second song" {
		t.Fatalf("stale draft replaced the new track's lyrics with %q", playing[0].Text)
	}
}

// Edited lyrics fall back to line timing instead of retaining invented word timing.
func TestLyricDraftClearsWordTiming(t *testing.T) {
	a := newTestApp()
	line := lyrics.Line{At: time.Second, Text: "old", Words: []lyrics.Word{{Start: time.Second, End: 2 * time.Second, Text: "old"}}}
	a.lyricDraft = lyricDraftState{base: []lyrics.Line{line}, edits: map[int]lyricLineEdit{0: {text: "new"}}}
	got := a.lyricDraft.lines()
	if len(got[0].Words) != 0 {
		t.Fatal("edited line kept word timings that no longer match its text")
	}
	if len(a.lyricDraft.base[0].Words) != 1 {
		t.Fatal("editing mutated the source copy")
	}
}

// Reading size changes the real lyric row, and alignment follows the saved choice.
func TestLyricReadingStyleChangesRendering(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]reading words\n", ""))
	a.pl.Hold(5 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.settings.LyricsSize = 24
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	small, ok := tt.Find("reading words")
	if !ok || small.H <= 0 {
		t.Fatal("the lyric row is not visible")
	}
	a.settings.LyricsSize = 38
	tt.Frame()
	large, ok := tt.Find("reading words")
	if !ok || large.H <= small.H {
		t.Fatalf("large lyrics did not grow: small=%v large=%v", small, large)
	}
	a.settings.LyricsAlign = "center"
	if got := a.lyricsLineStyle(false).align; got != ui.Center {
		t.Fatalf("center alignment produced %v", got)
	}
}

// Lyrics tools open from the real pane and audition seeks to the selected line.
func TestLyricToolsOpenAndAudition(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]words\n[00:09.00]next\n", ""))
	a.pl.Hold(5 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	if err := tt.Click("Lyrics Tools"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.lyricTools {
		t.Fatal("lyrics tools did not open")
	}
	if err := tt.Click("Edit Current Line"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.lyricDraft.open {
		t.Fatal("draft did not open")
	}
	if err := tt.Click("Audition"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.pl.Position(); got < 4*time.Second || got > 5*time.Second {
		t.Fatalf("audition sought to %v", got)
	}
}
