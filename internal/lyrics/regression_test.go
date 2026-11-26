package lyrics

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"musme/internal/music"
)

// Every lyric shape the previous release read still reads, and now says what
// it was. The point is the words and their times, not just the label.
func TestEveryOldShapeStillReads(t *testing.T) {
	for _, tc := range []struct {
		name, text, format, first string
	}{
		{"QRC", "[24880,2040](24880,280,0)朝(25160,280,0)九", "QRC", "朝九"},
		{"Folia", "<00:24.880>朝<00:25.160>九", "Enhanced LRC", "朝九"},
		{"Enhanced LRC", "[00:24.880]<00:24.880>朝<00:25.160>九", "Enhanced LRC", "朝九"},
		{"bracketed words", "[00:08.778]You [00:08.922]love [00:09.218]minor[00:10.058]", "Enhanced LRC", "You love minor"},
		{"explicit line end", "[00:01.00]words[00:03.00]", "LRC with line ends", "words"},
		{"TTML", `<tt><body><p begin="00:00:01.000" end="00:00:03.500">words</p></body></tt>`, "TTML", "words"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var lines []Line
			var meta Meta
			if tc.name == "TTML" {
				l, m, ok := ParseTTMLInfo(tc.text)
				if !ok {
					t.Fatalf("TTML was not read: %+v", m)
				}
				meta = m
				lines = FromSource(l)
			} else {
				l, m, ok := ParseTimedInfo(tc.text)
				if !ok {
					t.Fatalf("%s was not read: %+v", tc.name, m)
				}
				meta = m
				lines = FromSource(l)
			}
			if meta.Format != tc.format {
				t.Errorf("format %q, want %q", meta.Format, tc.format)
			}
			if len(lines) == 0 || !strings.Contains(lines[0].Text, tc.first) {
				t.Errorf("lines %+v, want one starting with %q", lines, tc.first)
			}
			if lines[0].At <= 0 {
				t.Error("the line has no start time")
			}
		})
	}
}

// A plain bilingual LRC keeps its two rows joined, and says that it had a
// translation: the old parser was not changed to make room for the new one.
func TestPlainBilingualInfo(t *testing.T) {
	lrc := "[00:01.00]words\n[00:03.00]later\n"
	tr := "[00:01.00]词\n[00:03.00]之后\n"
	lines, meta := Info(lrc, tr)
	if meta.Format != "LRC with translation" {
		t.Errorf("format %q", meta.Format)
	}
	if len(lines) != 2 || lines[0].Translation != "词" {
		t.Fatalf("lines %+v", lines)
	}
	if got := Build(lrc, tr); len(got) != len(lines) || got[0].At != lines[0].At || got[0].Translation != lines[0].Translation {
		t.Errorf("the old Build wrapper changed: %+v", got)
	}
}

// The entry points the previous release used give exactly the lines the new
// ones do: the new information is elsewhere, not in the words.
func TestInfoWrappersKeepTheOldLines(t *testing.T) {
	const lrc = "[00:01.00]first\n[00:02.00]second\n"
	src := &music.Lyrics{LRC: lrc, Translation: "[00:01.00]第一句\n"}
	if got, want := FromSource(src), fromInfo(src); !reflect.DeepEqual(got, want) {
		t.Fatalf("the old FromSource changed: %+v, want %+v", got, want)
	}
}

func fromInfo(l *music.Lyrics) []Line {
	lines, _ := FromSourceInfo(l)
	return lines
}

// A sidecar that is not lyrics says what went wrong, rather than looking like
// a song with no words.
func TestParseFailureHasAReason(t *testing.T) {
	if l, meta, ok := ParseTimedInfo("nothing timed here"); ok || l != nil || meta.Reason == "" {
		t.Errorf("plain text: %v, %+v", ok, meta)
	}
	if l, meta, ok := ParseTTMLInfo("<tt><body><p>"); ok || l != nil || meta.Reason == "" {
		t.Errorf("broken XML: %v, %+v", ok, meta)
	}
}

// The offset is applied to the clock, leaving the parsed lines alone.
func TestIndexFollowsAnOffset(t *testing.T) {
	lines := Build("[00:01.00]first\n[00:03.00]second\n", "")
	if got := Index(lines, 1500*time.Millisecond); got != 0 {
		t.Errorf("at 1.5 s, line %d", got)
	}
	if got := Index(lines, 500*time.Millisecond); got != -1 {
		t.Errorf("at 0.5 s, line %d, want none before the first", got)
	}
}
