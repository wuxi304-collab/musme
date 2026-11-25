package player

import (
	"math"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/audio"

	"musme/internal/music"
)

// counters counts what the playback chain did, from the goroutines that do
// it. The player reads them for Metrics; the tests read them to tell a song
// that played from one that only said it did.
//
// Decoded frames are the one number that says the decoder ran. They are also
// the frames handed to the mixer, which passes them straight to the output
// device, so a device that keeps up consumes them as fast as they are made.
type counters struct {
	decoded   atomic.Int64 // frames the stream gave the mixer
	underruns atomic.Int64 // reads that waited starvedAfter or more
	// peak is the loudest sample read since the track loaded, as float64
	// bits. A decoder that gives silence, or a stream of zeroes, shows here
	// while the position still advances.
	peak atomic.Uint64
}

// notePeak records the loudest of the samples read.
func (c *counters) notePeak(dst []float32) {
	var loud float32
	for _, s := range dst {
		if a := float32(math.Abs(float64(s))); a > loud {
			loud = a
		}
	}
	if loud == 0 {
		return
	}
	for {
		old := c.peak.Load()
		if float32(math.Float64frombits(old)) >= loud {
			return
		}
		if c.peak.CompareAndSwap(old, math.Float64bits(float64(loud))) {
			return
		}
	}
}

// reset starts the counters over for a new track.
func (c *counters) reset() {
	c.decoded.Store(0)
	c.underruns.Store(0)
	c.peak.Store(0)
}

// Metrics is a snapshot of the playback chain, for telling a song that is
// heard from one that is not, and for saying why when it is not.
//
// Position alone proves nothing: a failed output device falls back to one
// that plays nothing, on time, so the position advances over silence. Device
// is the field that tells them apart, and Peak the one that says the decoder
// gave sound rather than zeroes.
type Metrics struct {
	Track      string
	Format     string
	SampleRate int
	Channels   int

	DecodedFrames int64
	Underruns     int64
	Peak          float64

	Position time.Duration
	Duration time.Duration

	Playing bool
	Loading bool
	Seeking bool

	// DeviceOpen says the mixer opened the system's output. It is false
	// until the first frame has been mixed, so that a device that is still
	// opening is not mistaken for one that failed.
	DeviceOpen bool
	// DeviceErr says why it opened none: the sound has nowhere to go, and
	// what plays is not heard.
	DeviceErr string

	// DeviceName is what the system calls the output, and DeviceFormat what
	// it renders at, both as the endpoint reports them rather than as the
	// song holds them.
	DeviceName   string
	DeviceFormat AudioFormat
	// DevicePinned says the output is the device asked for, not the
	// system's default.
	DevicePinned bool
}

// Metrics returns what the playback chain is doing now.
func (p *Player) Metrics() Metrics {
	m := Metrics{
		DecodedFrames: p.counters.decoded.Load(),
		Underruns:     p.counters.underruns.Load(),
		Peak:          math.Float64frombits(p.counters.peak.Load()),
		Position:      p.Position(),
		Duration:      p.Duration(),
		Playing:       p.playing,
		Loading:       p.loading,
		Seeking:       p.seeking,
	}
	if p.track != nil {
		m.Track = p.track.Name
	}
	if p.info != nil {
		m.Format = p.info.Type
	}
	if p.stream != nil {
		m.SampleRate = p.stream.SampleRate()
		m.Channels = p.stream.Channels()
	}
	if m.Format == "" {
		m.Format = formatOf(p.info)
	}
	// The mixer sets the error as it opens the device, which happens on its
	// own goroutine once the first frame is asked for. Before that, a nil
	// error says nothing.
	if p.out != nil && m.DecodedFrames > 0 {
		if err := audio.Err(); err != nil {
			m.DeviceErr = err.Error()
		} else {
			m.DeviceOpen = true
		}
		// What the backend says it opened, which names the device and gives
		// the format the endpoint renders at. A device asked for that had
		// gone falls back to the default, and says so here.
		if o := CurrentAudioOutput(); o.Device.ID != "" {
			m.DeviceName = o.Device.Name
			m.DeviceFormat = o.Format
			m.DevicePinned = o.Pinned
			if o.Err != "" && m.DeviceOpen {
				m.DeviceErr = o.Err
			}
		}
	}
	return m
}

// OutputErr returns why what plays is not heard, or "" while it is.
//
// It is not the track's error: a song that will not open says so through
// Err, and one that opens onto no device says so here. A view shows both.
func (p *Player) OutputErr() string { return p.Metrics().DeviceErr }

// formatOf names what a stream decodes, from what its source said, or else
// from the file it plays.
func formatOf(info *music.Stream) string {
	if info == nil {
		return ""
	}
	if ext := strings.ToLower(path.Ext(info.URL)); ext != "" {
		return strings.TrimPrefix(ext, ".")
	}
	return ""
}
