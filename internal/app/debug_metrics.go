package app

import (
	"encoding/json"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/egoist/mygo"

	"musme/internal/music"
	"musme/internal/player"
)

// metricsHook, when set, records what the playback chain did.
var metricsHook func(a *app)

// With MM_METRICS set to a file, the app writes what the playback chain did
// there, a line a second: the frames the decoder gave, how loud they were,
// where the clock is, and whether the output device opened or said why not.
// That last pair is what tells a song that was heard from one that only
// advanced its position over a device that plays nothing.
//
// MM_PLAY, a number, plays that many songs from the library first, so that a
// run needs no clicks. Together they make a build that can be checked from a
// script, which a simulated click cannot be relied on for.
func init() {
	path := os.Getenv("MM_METRICS")
	if path == "" {
		return
	}
	count, _ := strconv.Atoi(os.Getenv("MM_PLAY"))
	metricsHook = func(a *app) {
		f, err := os.Create(path)
		if err != nil {
			return
		}
		go func() {
			defer f.Close()
			enc := json.NewEncoder(f)
			if count > 0 {
				start(a, count)
			}
			line := func(m player.Metrics, at time.Time) {
				var ms runtime.MemStats
				runtime.ReadMemStats(&ms)
				enc.Encode(struct {
					At string `json:"at"`
					player.Metrics
					Goroutines int    `json:"goroutines"`
					HeapBytes  uint64 `json:"heapBytes"`
				}{at.Format(time.RFC3339Nano), m, runtime.NumGoroutine(), ms.HeapAlloc})
			}
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for range tick.C {
				// The player's state is the main thread's, so it is read
				// there, and brought back here to write down.
				got := make(chan player.Metrics, 1)
				mygo.RunOnMain(func() { got <- a.pl.Metrics() })
				select {
				case m := <-got:
					line(m, time.Now())
				case <-time.After(3 * time.Second):
					// The window is gone: nothing left to record.
					return
				}
			}
		}()
	}
}

// start plays count songs from the library, once it has scanned.
func start(a *app, count int) {
	if a.local == nil {
		return
	}
	for a.local.Scanning() {
		time.Sleep(100 * time.Millisecond)
	}
	var tracks []music.Track
	for offset := 0; len(tracks) < count; {
		res, err := a.local.Search("", music.SearchTracks, offset)
		if err != nil || res == nil || len(res.Tracks) == 0 {
			break
		}
		tracks = append(tracks, res.Tracks...)
		if !res.More {
			break
		}
		offset += len(res.Tracks)
	}
	if len(tracks) > count {
		tracks = tracks[:count]
	}
	if len(tracks) == 0 {
		return
	}
	mygo.RunOnMain(func() { a.pl.PlayQueue(tracks, 0) })
}
