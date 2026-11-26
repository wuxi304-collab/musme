package player

import (
	"errors"
	"testing"

	"musme/internal/music"
)

// A source with words says where they came from and in what shape, and the
// player passes that on without changing the words.
type lyricSource struct {
	diskSource
	lyrics *music.Lyrics
	err    error
}

func (s *lyricSource) Can(what string) bool { return what == "lyrics" }

func (s *lyricSource) Lyrics(string) (*music.Lyrics, error) { return s.lyrics, s.err }

// The player keeps the source and format of its words for the view to show.
func TestPlayerLyricsInfo(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	src := &lyricSource{
		diskSource: diskSource{root: "testdata"},
		lyrics: &music.Lyrics{
			LRC: "[00:01.00]words\n", Source: "song.lrc", Format: "LRC",
		},
	}
	p.Source = func(string) music.Source { return src }
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	eventually(t, "lyrics never settled", func() bool {
		pump(ch)
		_, loaded := p.Lyrics()
		return loaded
	})
	info := p.LyricsInfo()
	if info.Source != "song.lrc" || info.Format != "LRC" {
		t.Errorf("info %+v, want song.lrc / LRC", info)
	}
	if lines, _ := p.Lyrics(); len(lines) != 1 || lines[0].Text != "words" {
		t.Errorf("lines %+v", lines)
	}
}

// When a source refuses, the reason and the detail are kept: a blank pane is
// no longer all the app has to say.
func TestPlayerLyricsFailureReason(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	p.Source = func(string) music.Source {
		return &lyricSource{
			diskSource: diskSource{root: "testdata"},
			err:        errors.New("the service said 403"),
		}
	}
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	eventually(t, "lyrics never settled", func() bool {
		pump(ch)
		_, loaded := p.Lyrics()
		return loaded
	})
	info := p.LyricsInfo()
	if info.Reason != "the source could not read them" {
		t.Errorf("reason %q", info.Reason)
	}
	if info.Detail != "the service said 403" {
		t.Errorf("detail %q", info.Detail)
	}
	// Failing lyrics must not keep the player from playing.
	eventually(t, "the track never loaded", func() bool {
		pump(ch)
		return p.Metrics().DecodedFrames > 0
	})
}
