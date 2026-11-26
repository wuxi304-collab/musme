package app

import (
	"log"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"time"
)

// With MUSME_PPROF set to a directory, a run writes a CPU profile there for
// MUSME_PPROF_SECONDS seconds (a minute by default), then a heap profile and
// a goroutine dump. Profiles are files, not a port: nothing extra is exposed
// to the network, and an ordinary release has the code but does nothing.
//
// The hook starts at init rather than in a window, so startup itself is in
// the profile as well as playback. Nothing is written unless the variable is
// set, and no GC is forced to make a number look better.
func init() {
	dir := os.Getenv("MUSME_PPROF")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Printf("profiling: %v", err)
		return
	}
	seconds, _ := strconv.Atoi(os.Getenv("MUSME_PPROF_SECONDS"))
	if seconds <= 0 {
		seconds = 60
	}
	cpu, err := os.Create(filepath.Join(dir, "cpu.pprof"))
	if err != nil {
		log.Printf("profiling: %v", err)
		return
	}
	if err := pprof.StartCPUProfile(cpu); err != nil {
		cpu.Close()
		log.Printf("profiling: %v", err)
		return
	}
	go func() {
		time.Sleep(time.Duration(seconds) * time.Second)
		pprof.StopCPUProfile()
		cpu.Close()
		writeProfile(dir, "heap.pprof", func(f *os.File) error {
			return pprof.WriteHeapProfile(f)
		})
		writeProfile(dir, "goroutine.txt", func(f *os.File) error {
			return pprof.Lookup("goroutine").WriteTo(f, 1)
		})
	}()
}

func writeProfile(dir, name string, write func(*os.File) error) {
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		log.Printf("profiling: %v", err)
		return
	}
	if err := write(f); err != nil {
		log.Printf("profiling: %v", err)
	}
	f.Close()
}
