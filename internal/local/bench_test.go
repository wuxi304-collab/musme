package local

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Building the catalog from an index is what a start or a scan finishes with;
// a listener with a big folder should not wait on it. The entries here are
// made up and never touch the library on disk.
func BenchmarkBuildCatalog(b *testing.B) {
	for _, n := range []int{300, 3000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			entries := make([]entry, n)
			for i := range entries {
				entries[i] = entry{
					Path:   fmt.Sprintf("C:\\Library\\artist %03d\\track %06d.mp3", i%40, i),
					ID:     fmt.Sprintf("%032x", i+1),
					Title:  fmt.Sprintf("Track %d", i),
					Artist: fmt.Sprintf("Artist %d", i%40),
					Album:  fmt.Sprintf("Album %d", i/12),
					Year:   2000 + i%25,
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				buildCatalog(entries)
			}
		})
	}
}

// Opening a library is reading its index and building the catalog before any
// scan. The entries here are made up, so a big library costs no disk files.
func BenchmarkOpenLargeIndex(b *testing.B) {
	for _, n := range []int{300, 3000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			data := b.TempDir()
			entries := make([]entry, n)
			for i := range entries {
				entries[i] = entry{
					Path:  fmt.Sprintf("C://Library//artist %03d//track %06d.mp3", i%40, i),
					ID:    fmt.Sprintf("%032x", i+1),
					Title: fmt.Sprintf("Track %d", i), Artist: fmt.Sprintf("Artist %d", i%40),
				}
			}
			buf, err := json.Marshal(indexFile{Version: indexVersion, Tracks: entries})
			if err != nil {
				b.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(data, "index.json"), buf, 0o600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if got := New(data); got.TrackCount() != n {
					b.Fatalf("%d tracks, want %d", got.TrackCount(), n)
				}
			}
		})
	}
}
