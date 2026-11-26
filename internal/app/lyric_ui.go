package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"musme/internal/lyrics"
)

// lyricCaption says where a song's words came from and in what shape, or why
// there are none. It is drawn above the lines, never used to decide what plays.
func (a *app) lyricCaption(c *ui.Context, meta lyrics.Meta) {
	parts := make([]string, 0, 3)
	if meta.Source != "" {
		parts = append(parts, meta.Source)
	}
	if meta.Format != "" {
		parts = append(parts, meta.Format)
	}
	if meta.Reason != "" {
		parts = append(parts, lyricReason(meta.Reason))
	}
	if len(parts) == 0 {
		return
	}
	ui.Row(c.Key("lyric-caption")).Padding(0, 12, 8, 12).Children(func() {
		ui.Text(c, strings.Join(parts, " · ")).FontSize(11).TextColor(white.Alpha(0.42))
	})
}

// lyricReason puts a source's short reason in the listener's language. What a
// parser said in its own words is kept as it was, for it is more useful than
// a general phrase.
func lyricReason(reason string) string {
	switch reason {
	case "source has no lyrics", "the source answered no lyrics",
		"no lyrics beside the file or in its tags", "the file could not be read":
		return T("No words from this source")
	case "the source could not read them":
		return T("The source could not read the words")
	case "no timed lines":
		return T("No timed lines")
	}
	return Tf("No lyrics: %s", reason)
}

// lyricToggle switches between the original words and their translation. It
// only appears for a song that has one.
func (a *app) lyricToggle(c *ui.Context, hasTranslation bool) {
	if !hasTranslation && !a.settings.LyricsTranslationOnly {
		return
	}
	on := a.settings.LyricsTranslationOnly
	label, tip := T("Original"), T("Show only the translation")
	if on {
		label, tip = T("Translation"), T("Show the original and translation")
	}
	b := ui.ButtonBase(c.Key("lyric-language")).Gap(4).Padding(4, 10).Radius(999).
		AlignItems(ui.Center).FocusRing(false).Label(label).Tooltip(tip)
	fg := white.Alpha(0.55)
	if b.Hovered() {
		fg = white.Alpha(0.85)
	}
	b.TextColor(fg)
	b.Children(func() {
		ui.Text(c, label).FontSize(10.5).FontWeight(700).TextColor(fg)
	})
	if b.Clicked() {
		a.settings.LyricsTranslationOnly = !on
		a.settings.save()
	}
}

// shiftedLyricTime applies the listener's global offset to the player's
// clock, so a file whose stamps run early or late follows the music without
// being changed.
func (a *app) shiftedLyricTime(pos time.Duration) time.Duration {
	return pos - time.Duration(a.settings.LyricOffset)*time.Millisecond
}

// lyricOffsetText is the offset as a signed number of milliseconds, the unit
// the setting is kept in.
func lyricOffsetText(ms int64) string { return Tf("%+d ms", ms) }
