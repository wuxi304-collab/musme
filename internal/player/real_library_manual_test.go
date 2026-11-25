package player

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Decode representative files from the real library without touching them.
// This is a manual evidence test, gated by MUSME_REAL_LIBRARY.
func TestRealLibraryDecodeEvidence(t *testing.T) {
	root := os.Getenv("MUSME_REAL_LIBRARY")
	if root == "" {
		t.Skip("MUSME_REAL_LIBRARY is not set")
	}
	for _, tc := range []struct {
		name string
		ms   int64
	}{
		{"Raney Shockne, Elizaveta, Nick Stoubis - Sera.mp3", 105287},
		{"DOUDOU - 嗵嗵.flac", 263934},
		{"Beyond - 海阔天空.m4a", 326565},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(root, tc.name)
			if _, err := os.Stat(path); err != nil {
				t.Fatal(err)
			}
			dl, err := openFile(path)
			if err != nil {
				t.Fatal(err)
			}
			defer dl.Close()
			s, err := openStream(dl, tc.ms)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			buf := make([]float32, 4096)
			n, err := s.Read(buf)
			if err != nil && err != io.EOF {
				t.Fatal(err)
			}
			if n <= 0 {
				t.Fatalf("decoded %d samples", n)
			}
			t.Logf("decoded %d samples at %d Hz, %d channels", n, s.SampleRate(), s.Channels())
		})
	}
}
