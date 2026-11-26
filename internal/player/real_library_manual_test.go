package player

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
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

// Read every real audio file through musme's own decoders, to confirm the
// current bytes after ReplayGain tagging still decode from start to end.
// This is another manual evidence test, gated by MUSME_REAL_LIBRARY.
func TestRealLibraryAllTracksDecode(t *testing.T) {
	root := os.Getenv("MUSME_REAL_LIBRARY")
	if root == "" {
		t.Skip("MUSME_REAL_LIBRARY is not set")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".mp3", ".flac", ".m4a", ".ogg", ".wav", ".aac":
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) != 300 {
		t.Fatalf("found %d audio files, want 300", len(names))
	}
	buf := make([]float32, 65536)
	total := int64(0)
	for i, name := range names {
		dl, err := openFile(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		s, err := openStream(dl, 0)
		if err != nil {
			dl.Close()
			t.Fatalf("%s: %v", name, err)
		}
		read := int64(0)
		for {
			n, err := s.Read(buf)
			read += int64(n)
			if err == io.EOF {
				break
			}
			if err != nil {
				s.Close()
				dl.Close()
				t.Fatalf("%s: %v", name, err)
			}
		}
		if read == 0 {
			s.Close()
			dl.Close()
			t.Fatalf("%s decoded no samples", name)
		}
		total += read
		s.Close()
		dl.Close()
		if (i+1)%50 == 0 {
			t.Logf("decoded %d/%d files", i+1, len(names))
		}
	}
	t.Logf("decoded %d files, %d samples, through musme's decoders", len(names), total)
}
