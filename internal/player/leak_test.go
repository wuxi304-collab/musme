package player

import (
	"runtime"
	"testing"
	"time"
)

// Starting and stopping songs over and over leaves no goroutine behind: a
// session lasting hours does not accumulate one per track.
func TestPlayerDoesNotLeakGoroutines(t *testing.T) {
	cycle := func() {
		p, ch, q := filesQueue(t, "seek.mp3", "seek.flac")
		p.PlayQueue(q, 0)
		settle(t, ch, p)
		run(t, ch, 60*time.Millisecond)
		p.TogglePlay()
		run(t, ch, 60*time.Millisecond)
		p.stop()
	}
	// Compare two batches rather than a count before anything ran: the
	// output keeps a device open a few seconds after the last note, which
	// is a constant background goroutine, not a leak.
	count := func() int {
		var n int
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
			n = runtime.NumGoroutine()
			time.Sleep(20 * time.Millisecond)
		}
		return n
	}
	for range 6 {
		cycle()
	}
	first := count()
	for range 6 {
		cycle()
	}
	second := count()
	if second > first+2 {
		t.Errorf("goroutines went from %d to %d after six more songs", first, second)
	}
	t.Logf("%d goroutines after six songs, %d after twelve", first, second)
}
