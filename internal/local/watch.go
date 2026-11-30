package local

import (
	"context"
	"errors"
	"io"
	"log"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

const watchRescanDelay = 750 * time.Millisecond

type folderWatcher interface {
	Next(context.Context) ([]mygo.FileEvent, error)
	Close() error
}

type watchedFolder struct {
	cancel  context.CancelFunc
	watcher folderWatcher
}

type folderWatchState struct {
	mu       sync.Mutex
	watching bool
	ctx      context.Context
	cancel   context.CancelFunc
	folders  map[string]*watchedFolder
	timer    *time.Timer
}

var startFolderWatch = func(ctx context.Context, path string) (folderWatcher, error) {
	return mygo.WatchFiles(ctx, path, mygo.FileWatchOptions{Recursive: true})
}

var rescanForWatch = func(s *Source) { s.rescan() }

// WatchFolders keeps the configured folders watched until Close. It is safe to
// call again after folders change; only the new and removed folders are touched.
func (s *Source) WatchFolders(paths []string) {
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		if path != "" {
			wanted[cleanPath(path)] = true
		}
	}

	s.watch.mu.Lock()
	if !s.watch.watching {
		s.watch.ctx, s.watch.cancel = context.WithCancel(context.Background())
		s.watch.watching = true
		s.watch.folders = make(map[string]*watchedFolder)
	}
	var removed []folderWatcher
	for path, folder := range s.watch.folders {
		if !wanted[path] {
			delete(s.watch.folders, path)
			folder.cancel()
			if folder.watcher != nil {
				removed = append(removed, folder.watcher)
			}
		}
	}
	for path := range wanted {
		if _, ok := s.watch.folders[path]; ok {
			continue
		}
		ctx, cancel := context.WithCancel(s.watch.ctx)
		folder := &watchedFolder{cancel: cancel}
		s.watch.folders[path] = folder
		go s.runFolderWatch(ctx, path, folder)
	}
	s.watch.mu.Unlock()
	for _, watcher := range removed {
		watcher.Close()
	}
}

func (s *Source) runFolderWatch(ctx context.Context, path string, folder *watchedFolder) {
	watcher, err := startFolderWatch(ctx, path)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("local: watching %s: %v", path, err)
		}
		s.removeFolderWatch(path, folder)
		return
	}
	s.watch.mu.Lock()
	if s.watch.folders[path] != folder || ctx.Err() != nil {
		s.watch.mu.Unlock()
		watcher.Close()
		return
	}
	folder.watcher = watcher
	s.watch.mu.Unlock()

	for {
		events, err := watcher.Next(ctx)
		if err != nil {
			if ctx.Err() == nil && !errors.Is(err, io.EOF) {
				log.Printf("local: watching %s: %v", path, err)
			}
			break
		}
		if len(events) > 0 {
			s.folderChanged()
		}
	}
	s.removeFolderWatch(path, folder)
	watcher.Close()
}

func (s *Source) removeFolderWatch(path string, folder *watchedFolder) {
	s.watch.mu.Lock()
	if s.watch.folders[path] == folder {
		delete(s.watch.folders, path)
	}
	s.watch.mu.Unlock()
}

func (s *Source) folderChanged() {
	s.watch.mu.Lock()
	defer s.watch.mu.Unlock()
	if !s.watch.watching || s.watch.timer != nil {
		return
	}
	s.watch.timer = time.AfterFunc(watchRescanDelay, func() {
		s.watch.mu.Lock()
		s.watch.timer = nil
		watching := s.watch.watching
		s.watch.mu.Unlock()
		if !watching {
			return
		}
		if s.Scanning() {
			s.folderChanged()
			return
		}
		rescanForWatch(s)
	})
}

func (s *Source) refreshFolderWatches() {
	s.watch.mu.Lock()
	watching := s.watch.watching
	s.watch.mu.Unlock()
	if watching {
		s.WatchFolders(s.Folders())
	}
}

// Close stops folder watches and cancels an unfinished scan.
func (s *Source) Close() {
	s.mu.Lock()
	if s.cancelScan != nil {
		s.cancelScan()
	}
	s.mu.Unlock()

	s.watch.mu.Lock()
	s.watch.watching = false
	if s.watch.cancel != nil {
		s.watch.cancel()
	}
	if s.watch.timer != nil {
		s.watch.timer.Stop()
		s.watch.timer = nil
	}
	folders := s.watch.folders
	s.watch.folders = nil
	s.watch.mu.Unlock()
	for _, folder := range folders {
		if folder.watcher != nil {
			folder.cancel()
			folder.watcher.Close()
		}
	}
}
