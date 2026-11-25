package local

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Scan the real library with an isolated data directory and leave every file
// as it was. This is a manual evidence test, gated by MUSME_REAL_LIBRARY.
func TestRealLibraryScanEvidence(t *testing.T) {
	root := os.Getenv("MUSME_REAL_LIBRARY")
	if root == "" {
		t.Skip("MUSME_REAL_LIBRARY is not set")
	}
	// Snapshot size and modification time so the scan can be shown to have
	// changed nothing on disk.
	type stamp struct {
		size  int64
		mtime time.Time
	}
	before := map[string]stamp{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		before[path] = stamp{info.Size(), info.ModTime()}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	s := New(t.TempDir())
	s.AddFolders(root)
	wait(t, s)

	count := s.TrackCount()
	if count == 0 {
		t.Fatal("scanned no tracks")
	}
	formats := map[string]int{}
	for _, it := range s.cat.Load().items {
		formats[strings.ToLower(filepath.Ext(it.Path))]++
	}
	t.Logf("scanned %d tracks in %s", count, root)
	for _, ext := range []string{".mp3", ".flac", ".m4a", ".ogg", ".wav", ".aac"} {
		if n := formats[ext]; n > 0 {
			t.Logf("  %-6s %d", ext, n)
		}
	}
	for ext, n := range formats {
		switch ext {
		case ".mp3", ".flac", ".m4a", ".ogg", ".wav", ".aac":
		default:
			t.Logf("  %-6s %d (unexpected)", ext, n)
		}
	}

	// The scan must not have written to, moved or re-timed anything.
	var changed []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		was, ok := before[path]
		if !ok || was.size != info.Size() || !was.mtime.Equal(info.ModTime()) {
			changed = append(changed, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) > 0 {
		t.Fatalf("%d files changed during the scan: %v", len(changed), changed)
	}
	t.Logf("verified %d files unchanged", len(before))
}
