package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/i18n"
	"musme/internal/lyrics"
)

// The global offset moves the clock used for lyrics, not the music's clock.
func TestLyricOffsetShiftsWords(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := &app{settings: settings{LyricOffset: 500}}
	if got := a.shiftedLyricTime(2 * time.Second); got != 1500*time.Millisecond {
		t.Errorf("offset +500 ms: %v", got)
	}
	a.settings.LyricOffset = -300
	if got := a.shiftedLyricTime(2 * time.Second); got != 2300*time.Millisecond {
		t.Errorf("offset -300 ms: %v", got)
	}
	if got := lyricOffsetText(100); !strings.Contains(got, "100") {
		t.Errorf("offset text %q", got)
	}
}

// A source's short reason is shown in the listener's language, and one the
// app does not know is kept rather than replaced with a blank.
func TestLyricReasonShown(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	if got := lyricReason("no timed lines"); got != "No timed lines" {
		t.Errorf("reason %q", got)
	}
	if got := lyricReason("something new"); !strings.Contains(got, "something new") {
		t.Errorf("unknown reason became %q", got)
	}
}

// The lyrics pane's button switches between the original and the translation,
// and the choice is kept for the next song.
func TestLyricToggleSwitchesView(t *testing.T) {
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:01.00]words\n", "[00:01.00]translated words\n"))
	a.pl.Hold(10 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)

	if a.settings.LyricsTranslationOnly {
		t.Fatal("the toggle starts on for this test")
	}
	if err := tt.Click("Original"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.LyricsTranslationOnly {
		t.Error("clicking the original did not switch to the translation")
	}
	if err := tt.Click("Translation"); err != nil {
		t.Fatal(err)
	}
	if a.settings.LyricsTranslationOnly {
		t.Error("clicking the translation did not switch back")
	}
}

// With MM_FRAMES set, saves the lyrics pane with where the words came from,
// their format and the translation toggle, to look at in the native styling.
func TestLyricInfoFrame(t *testing.T) {
	dir := framesDir(t)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build(
		"[00:04.00]The sky goes green at the edges\n[00:09.00]And everyone stops to look\n[00:14.00]Nobody says a word",
		"[00:04.00]天边泛起绿光\n[00:09.00]所有人都停下来看\n[00:14.00]没有人说话",
	))
	a.pl.SetLyricsInfo(lyrics.Meta{Source: "song.lrc", Format: "LRC with translation"})
	a.pl.Hold(9 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1180, 780)
	tt.Advance(2 * time.Second)
	tt.Frame()
	saveFrame(t, dir, "lyrics-info.png", tt.Image())
}
