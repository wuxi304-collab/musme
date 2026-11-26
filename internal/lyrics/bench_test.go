package lyrics

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Parsing a whole song's lines is what happens when a track changes, so it is
// measured on a full set rather than one line.
func BenchmarkParseTimed(b *testing.B) {
	song := timedSong(80)
	b.ReportAllocs()
	for range b.N {
		if _, ok := ParseTimed(song); !ok {
			b.Fatal("the song stopped parsing")
		}
	}
}

// Building the lines the player scrolls includes folding a translation into
// the original, which is the costly half of a bilingual song.
func BenchmarkBuildBilingual(b *testing.B) {
	song := plainSong(80)
	translation := plainSong(80)
	b.ReportAllocs()
	for range b.N {
		if lines := Build(song, translation); len(lines) == 0 {
			b.Fatal("no lines")
		}
	}
}

// Finding the current line happens on every tick of a playing song's clock.
func BenchmarkIndexOfPlayingLine(b *testing.B) {
	lines := Build(plainSong(80), "")
	b.ReportAllocs()
	for i := range b.N {
		at := time.Duration(i%80) * 2500 * time.Millisecond
		Index(lines, at)
	}
}

// An explicit line-end timestamp is the format the enhanced parser takes;
// start-only LRC is left to the app's older parser.
func timedSong(n int) string {
	var out strings.Builder
	for i := range n {
		at, end := i*2500, (i+1)*2500
		fmt.Fprintf(&out, "[%02d:%02d.%02d]a line of words to sing %d[%02d:%02d.%02d]\n",
			at/60000, at/1000%60, at%1000/10, i, end/60000, end/1000%60, end%1000/10)
	}
	return out.String()
}

func plainSong(n int) string {
	var out strings.Builder
	for i := range n {
		at := i * 2500
		fmt.Fprintf(&out, "[%02d:%02d.%02d]a line of words to sing %d\n", at/60000, at/1000%60, at%1000/10, i)
	}
	return out.String()
}
