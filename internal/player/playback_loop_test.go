package player

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"musme/internal/music"
)

// diskSource plays the file of a track's ID, as the local source does.
type diskSource struct {
	nothing
	root string
	// plays counts the calls to Stream, to tell a real load from a reuse.
	plays int
}

func (s *diskSource) Stream(id, _ string) (*music.Stream, error) {
	s.plays++
	path := filepath.Join(s.root, id)
	return &music.Stream{URL: music.FileURL(path), Type: strings.TrimPrefix(filepath.Ext(id), ".")}, nil
}

// filesQueue is a player over the testdata files named, at volume 0 so the
// machine stays quiet while the real decoders and the real mixer run.
func filesQueue(t *testing.T, names ...string) (*Player, chan func(), []music.Track) {
	t.Helper()
	src := &diskSource{root: "testdata"}
	ch := make(chan func(), 64)
	p := New(func(fn func()) { ch <- fn })
	p.SetVolume(0)
	p.Source = func(string) music.Source { return src }
	t.Cleanup(p.stop)
	var q []music.Track
	for _, n := range names {
		q = append(q, music.Track{ID: n, Source: "files", Duration: 0})
	}
	return p, ch, q
}

// pump runs what the player posted, without waiting for anything.
func pump(ch chan func()) {
	for {
		select {
		case fn := <-ch:
			fn()
		default:
			return
		}
	}
}

// run plays the player for d, running what it posts meanwhile.
func run(t *testing.T, ch chan func(), d time.Duration) {
	t.Helper()
	for deadline := time.Now().Add(d); time.Now().Before(deadline); {
		pump(ch)
		time.Sleep(2 * time.Millisecond)
	}
	pump(ch)
}

// Each format the library holds decodes into sound the mixer takes: MP3,
// FLAC and M4A each give frames, and frames that are not silence. This is
// the decoder and mixer end of the chain; whether the device that took them
// was heard is Device's business, and cannot be settled here.
func TestPlaybackDecodesEachFormat(t *testing.T) {
	for _, tc := range []struct {
		file   string
		format string
	}{
		{"seek.mp3", "mp3"},
		{"seek.flac", "flac"},
		{"seek.m4a", "m4a"},
		{"seek.ogg", "ogg"},
		{"seek.aac", "aac"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			p, ch, q := filesQueue(t, tc.file)
			p.PlayQueue(q, 0)
			settle(t, ch, p)
			if p.Err() != "" {
				t.Fatalf("did not load: %s", p.Err())
			}
			if !p.Ready() {
				t.Fatal("not ready after loading")
			}
			// The output mixes 250 ms ahead, so a position only leaves
			// zero once that much has gone into it.
			run(t, ch, 700*time.Millisecond)

			m := p.Metrics()
			if m.Format != tc.format {
				t.Errorf("format %q, want %q", m.Format, tc.format)
			}
			if m.SampleRate == 0 || m.Channels == 0 {
				t.Errorf("no stream shape: %d Hz, %d channels", m.SampleRate, m.Channels)
			}
			if m.DecodedFrames == 0 {
				t.Fatal("the mixer took no frames: the decoder never ran")
			}
			if m.Peak == 0 {
				t.Error("every sample decoded was silence")
			}
			if m.Position <= 0 {
				t.Errorf("position stayed at %v", m.Position)
			}
			// Once frames have gone in, the output has either opened the
			// system's device or said why not. Saying neither is what let a
			// failed device pass for a playing one.
			if !m.DeviceOpen && m.DeviceErr == "" {
				t.Error("the device neither opened nor said why")
			}
			t.Logf("%s: %d Hz, %d ch, %d frames, peak %.3f, at %v of %v, device open %v %q",
				m.Format, m.SampleRate, m.Channels, m.DecodedFrames, m.Peak,
				m.Position.Round(time.Millisecond), m.Duration.Round(time.Millisecond), m.DeviceOpen, m.DeviceErr)
		})
	}
}

// The position moves with the wall clock while playing, so that the lyric
// timeline follows what is heard.
func TestPlaybackClockKeepsTime(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	run(t, ch, 200*time.Millisecond) // let the mixer fill
	start, began := p.Position(), time.Now()
	run(t, ch, 500*time.Millisecond)
	elapsed := time.Since(began)
	moved := p.Position() - start

	// The output mixes 250 ms ahead, so the position may lead the wall
	// clock by that much; it must not run away, nor fall behind.
	if moved < elapsed-350*time.Millisecond || moved > elapsed+350*time.Millisecond {
		t.Errorf("moved %v in %v", moved.Round(time.Millisecond), elapsed.Round(time.Millisecond))
	}
}

// Pausing stops the clock, and playing again goes on from there: the mixer
// stops taking frames while it is paused.
func TestPlaybackPauseResume(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	run(t, ch, 300*time.Millisecond)
	p.TogglePlay()
	// The fade out runs 180 ms, and the output goes on for up to the
	// 250 ms it had mixed ahead, so wait both out before reading where
	// the song stopped.
	run(t, ch, 600*time.Millisecond)
	if p.Playing() {
		t.Fatal("still playing")
	}
	at, frames := p.Position(), p.Metrics().DecodedFrames
	run(t, ch, 400*time.Millisecond)
	if now := p.Position(); now != at {
		t.Errorf("paused, and the position went from %v to %v", at, now)
	}
	if now := p.Metrics().DecodedFrames; now != frames {
		t.Errorf("paused, and the mixer took %d more frames", now-frames)
	}

	p.TogglePlay()
	run(t, ch, 300*time.Millisecond)
	if !p.Playing() {
		t.Fatal("did not play again")
	}
	if now := p.Position(); now <= at {
		t.Errorf("played again, and the position stayed at %v", now)
	}
	if now := p.Metrics().DecodedFrames; now <= frames {
		t.Error("played again, and the mixer took no frames")
	}
}

// A seek lands where it was asked, and plays on from there.
func TestPlaybackSeek(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	run(t, ch, 200*time.Millisecond)
	target := p.Duration() / 2
	p.Seek(target)
	run(t, ch, 200*time.Millisecond)
	got := p.Position()
	if d := got - target; d < -time.Second || d > time.Second {
		t.Errorf("seeked to %v, landed at %v", target.Round(time.Millisecond), got.Round(time.Millisecond))
	}
	// And it plays on from there rather than staying put.
	before := got
	run(t, ch, 300*time.Millisecond)
	if p.Position() <= before {
		t.Errorf("after the seek the position stayed at %v", before)
	}
}

// The end of a song goes on to the next one by itself, which is what a
// library played through depends on.
func TestPlaybackGoesOnToTheNext(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3", "seek.flac")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	// Jump near the end rather than waiting out the song.
	if d := p.Duration(); d > 0 {
		p.Seek(d - 400*time.Millisecond)
	}
	eventually(t, "did not go on to the next song", func() bool {
		pump(ch)
		return p.Current() != nil && p.Current().ID == "seek.flac"
	})
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatalf("the next song did not load: %s", p.Err())
	}
	if !p.Playing() {
		t.Error("on the next song, and not playing")
	}
}

// Going back and forward moves between songs, each loading its own audio.
func TestPlaybackPrevNext(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3", "seek.flac", "seek.m4a")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	p.Next()
	settle(t, ch, p)
	if p.Current().ID != "seek.flac" {
		t.Fatalf("next went to %q", p.Current().ID)
	}
	p.Prev()
	settle(t, ch, p)
	if p.Current().ID != "seek.mp3" {
		t.Fatalf("prev went to %q", p.Current().ID)
	}
	// Back from the first wraps to the last.
	p.Prev()
	settle(t, ch, p)
	if p.Current().ID != "seek.m4a" {
		t.Fatalf("prev from the first went to %q", p.Current().ID)
	}
}

// A session picked up again loads its song, paused, at where it was left,
// and plays from there when asked.
func TestPlaybackSessionRestore(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3", "seek.flac")
	p.PlayQueue(q, 1)
	settle(t, ch, p)
	if p.Err() != "" {
		t.Fatal(p.Err())
	}
	at := 3 * time.Second
	p.Seek(at)
	run(t, ch, 100*time.Millisecond)
	s, ok := p.Session()
	if !ok {
		t.Fatal("no session")
	}
	if s.At != 1 || len(s.Queue) != 2 {
		t.Fatalf("session at %d of %d", s.At, len(s.Queue))
	}

	p2, ch2, _ := filesQueue(t, "seek.mp3", "seek.flac")
	p2.Restore(s)
	settle(t, ch2, p2)
	if p2.Err() != "" {
		t.Fatalf("restore did not load: %s", p2.Err())
	}
	if p2.Playing() {
		t.Error("restored playing, want paused")
	}
	if got := p2.Position(); got < at-time.Second || got > at+time.Second {
		t.Errorf("restored at %v, want %v", got.Round(time.Millisecond), at)
	}
	// Asked to play, it goes on from there.
	p2.TogglePlay()
	run(t, ch2, 300*time.Millisecond)
	if !p2.Playing() || p2.Position() <= at {
		t.Errorf("playing %v at %v", p2.Playing(), p2.Position())
	}
}

// Lyrics load alongside the audio, timed against the same clock the
// position comes from.
func TestPlaybackLyricsLoad(t *testing.T) {
	p, ch, q := filesQueue(t, "seek.mp3")
	p.PlayQueue(q, 0)
	settle(t, ch, p)
	eventually(t, "lyrics never settled", func() bool {
		pump(ch)
		_, loaded := p.Lyrics()
		return loaded
	})
	// The test files carry none: loaded, and empty, rather than never
	// answering.
	lines, loaded := p.Lyrics()
	if !loaded {
		t.Fatal("lyrics not loaded")
	}
	if len(lines) != 0 {
		t.Errorf("%d lines from a file with no lyrics", len(lines))
	}
}
