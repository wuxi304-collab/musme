package local

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

type testFolderWatcher struct {
	events chan []mygo.FileEvent
	closed chan struct{}
	once   sync.Once
}

func newTestFolderWatcher() *testFolderWatcher {
	return &testFolderWatcher{events: make(chan []mygo.FileEvent, 16), closed: make(chan struct{})}
}

func (w *testFolderWatcher) Next(ctx context.Context) ([]mygo.FileEvent, error) {
	select {
	case events := <-w.events:
		return events, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (w *testFolderWatcher) Close() error {
	w.once.Do(func() { close(w.closed) })
	return nil
}

// A file added to a watched folder is scanned and reported without a manual rescan.
func TestWatchedFolderFindsNewTrack(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "one.mp3"), mp3With(t, [2]string{"TIT2", "One"}))
	s := New(t.TempDir())
	s.AddFolders(folder)
	wait(t, s)
	defer s.Close()
	s.TakeNewTracks()

	oldStart, oldRescan := startFolderWatch, rescanForWatch
	defer func() { startFolderWatch, rescanForWatch = oldStart, oldRescan }()
	ready := make(chan *testFolderWatcher, 1)
	watcher := newTestFolderWatcher()
	startFolderWatch = func(context.Context, string) (folderWatcher, error) {
		ready <- watcher
		return watcher, nil
	}
	var scans atomic.Int32
	rescanForWatch = func(s *Source) {
		scans.Add(1)
		s.Rescan()
	}
	s.WatchFolders([]string{folder})
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("folder watch did not start")
	}

	path := write(t, filepath.Join(folder, "two.mp3"), mp3With(t, [2]string{"TIT2", "Two"}))
	watcher.events <- []mygo.FileEvent{{Op: mygo.FileCreate, Path: filepath.Base(path)}}

	deadline := time.Now().Add(10 * time.Second)
	for len(songs(t, s)) != 2 || scans.Load() == 0 || s.Scanning() {
		if time.Now().After(deadline) {
			t.Fatalf("watched addition was not indexed: tracks=%d scans=%d scanning=%v", len(songs(t, s)), scans.Load(), s.Scanning())
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := scans.Load(); got != 1 {
		t.Fatalf("one change batch caused %d rescans", got)
	}
	ids := s.TakeNewTracks()
	if len(ids) != 1 {
		t.Fatalf("new track ids = %v, want one", ids)
	}
	for _, tr := range songs(t, s) {
		if tr.Name == "Two" && tr.ID != ids[0] {
			t.Fatalf("reported id %q does not match indexed track %q", ids[0], tr.ID)
		}
	}

	s.RemoveFolder(folder)
	select {
	case <-watcher.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("removing a folder did not close its watch")
	}
}

func TestCloseStopsWatchedFolder(t *testing.T) {
	folder := t.TempDir()
	s := New(t.TempDir())
	s.AddFolders(folder)
	wait(t, s)
	defer s.Close()

	oldStart := startFolderWatch
	defer func() { startFolderWatch = oldStart }()
	ready := make(chan *testFolderWatcher, 1)
	watcher := newTestFolderWatcher()
	startFolderWatch = func(context.Context, string) (folderWatcher, error) {
		ready <- watcher
		return watcher, nil
	}
	s.WatchFolders([]string{folder})
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("folder watch did not start")
	}
	if err := os.Mkdir(filepath.Join(folder, "unused"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.Close()
	select {
	case <-watcher.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("closing the source did not close its watch")
	}
}
