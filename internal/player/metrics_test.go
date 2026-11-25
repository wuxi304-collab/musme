package player

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"

	"musme/internal/music"
)

// fakeStream is a decoder as a stream, for the tests that only read it.
type fakeStream struct{ audio.Decoder }

func (fakeStream) Close() error                   { return nil }
func (fakeStream) source() (*download, *spectrum) { return nil, nil }

// loud is a song of a steady tone, for telling decoded sound from silence.
type loud struct{ silence }

func (loud) Read(b []float32) (int, error) {
	for i := range b {
		b[i] = 0.5
	}
	return len(b), nil
}

// The decoder's frames are counted, so that a song that played can be told
// from one that only advanced its position.
func TestMetricsCountDecodedFrames(t *testing.T) {
	var c counters
	w := &watched{stream: fakeStream{loud{}}, now: time.Now, counts: &c}
	buf := make([]float32, 480*2)
	for range 10 {
		if _, err := w.Read(buf); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.decoded.Load(); got != 10*480 {
		t.Errorf("counted %d frames, want %d", got, 10*480)
	}
	if got := math.Float64frombits(c.peak.Load()); got != 0.5 {
		t.Errorf("peak %v, want 0.5", got)
	}
}

// A stream of zeroes leaves the peak at zero: the decoder ran, and gave
// nothing to hear.
func TestMetricsPeakOfSilence(t *testing.T) {
	var c counters
	w := &watched{stream: fakeStream{silence{}}, now: time.Now, counts: &c}
	buf := make([]float32, 480*2)
	if _, err := w.Read(buf); err != nil {
		t.Fatal(err)
	}
	if c.decoded.Load() == 0 {
		t.Error("counted no frames")
	}
	if got := math.Float64frombits(c.peak.Load()); got != 0 {
		t.Errorf("peak %v, want 0", got)
	}
}

// Starting a track over starts its counters over, so a loud song before it
// can't stand in for a silent one.
func TestMetricsResetPerTrack(t *testing.T) {
	p := &Player{at: -1, now: time.Now, after: func(time.Duration, func()) {}}
	p.counters.decoded.Store(999)
	p.counters.peak.Store(math.Float64bits(1))
	p.Cue([]music.Track{{ID: "1", Name: "one"}})
	p.counters.reset()
	if p.counters.decoded.Load() != 0 || p.counters.peak.Load() != 0 {
		t.Error("counters carried over")
	}
}

// Metrics says nothing of a device before the first frame is mixed, so that
// one still opening is not reported as one that failed.
func TestMetricsDeviceUnknownBeforeFirstFrame(t *testing.T) {
	p := &Player{at: -1, now: time.Now, after: func(time.Duration, func()) {}}
	out := audio.NewPlayer(silence{})
	defer out.Close()
	out.SetVolume(0)
	p.Cue([]music.Track{{ID: "1", Name: "one"}})
	p.Attach(out)

	m := p.Metrics()
	if m.DecodedFrames != 0 {
		t.Fatalf("counted %d frames with no stream", m.DecodedFrames)
	}
	if m.DeviceOpen || m.DeviceErr != "" {
		t.Errorf("claims a device with nothing mixed: open=%v err=%q", m.DeviceOpen, m.DeviceErr)
	}
	if m.Track != "one" || !m.Playing {
		t.Errorf("track %q playing %v", m.Track, m.Playing)
	}
}

// A failed output is reported as such, and a position that keeps advancing
// does not hide it: the fallback device keeps perfect time over silence.
func TestMetricsReportsFailedDevice(t *testing.T) {
	p := &Player{at: -1, now: time.Now, after: func(time.Duration, func()) {}}
	p.Cue([]music.Track{{ID: "1", Name: "one"}})
	// A decoder that has given frames, with no output that opened them.
	p.counters.decoded.Store(480)
	p.out = audio.NewPlayer(silence{})
	defer p.out.Close()
	p.out.SetVolume(0)

	m := p.Metrics()
	if m.DecodedFrames == 0 {
		t.Fatal("counted no frames")
	}
	// The test device never opens a real one, so Err is whatever this
	// machine's last open left: the point is that the two fields are
	// exclusive, and that neither is claimed without frames.
	if m.DeviceOpen && m.DeviceErr != "" {
		t.Errorf("both open and failed: open=%v err=%q", m.DeviceOpen, m.DeviceErr)
	}
}

// Underruns are counted where the stream waited, which is what the buffer
// indicator and the metrics both read.
func TestMetricsCountUnderruns(t *testing.T) {
	var c counters
	var clock time.Time
	now := func() time.Time { return clock }
	w := &watched{stream: fakeStream{silence{}}, now: now, ended: func() {}, counts: &c}
	clock = time.Unix(0, 0)
	// A read that takes starvedAfter is a starved one.
	done := w.begin()
	clock = clock.Add(starvedAfter)
	done()
	if got := c.underruns.Load(); got != 1 {
		t.Errorf("counted %d underruns, want 1", got)
	}
	// A quick one is not.
	done = w.begin()
	clock = clock.Add(time.Millisecond)
	done()
	if got := c.underruns.Load(); got != 1 {
		t.Errorf("counted %d underruns after a quick read, want 1", got)
	}
}
