package local

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"musme/internal/lyrics"
)

// A sidecar's words say which file they came from and what shape they were in,
// so the view can say it without guessing from the extension.
func TestLyricsSourceAndFormat(t *testing.T) {
	dir := t.TempDir()
	path := write(t, filepath.Join(dir, "song.mp3"), fixture(t, "seek.mp3"))
	if err := os.WriteFile(strings.TrimSuffix(path, ".mp3")+".lrc", []byte("[00:01.00]words\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(t.TempDir())
	s.AddFolders(dir)
	wait(t, s)
	id := s.cat.Load().items[0].ID

	l, err := s.Lyrics(id)
	if err != nil {
		t.Fatal(err)
	}
	if l.Source != "song.lrc" {
		t.Errorf("source %q, want the sidecar's name", l.Source)
	}
	lines, meta := lyrics.FromSourceInfo(l)
	if len(lines) == 0 || lines[0].Text != "words" {
		t.Errorf("lines %+v", lines)
	}
	if meta.Source != "song.lrc" || meta.Format != "LRC" {
		t.Errorf("meta %+v", meta)
	}
}

// A sidecar that cannot be read says why in the log instead of looking like a
// song that simply has no words.
func TestMalformedLyricsAreReported(t *testing.T) {
	dir := t.TempDir()
	path := write(t, filepath.Join(dir, "song.mp3"), fixture(t, "seek.mp3"))
	if err := os.WriteFile(strings.TrimSuffix(path, ".mp3")+".ttml", []byte("<tt><body><p>"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(t.TempDir())
	s.AddFolders(dir)
	wait(t, s)
	id := s.cat.Load().items[0].ID

	var buf bytes.Buffer
	was := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(was)
	if _, err := s.Lyrics(id); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "song.ttml") {
		t.Errorf("the bad sidecar was not named: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "XML") {
		t.Errorf("the parser's reason was lost: %s", buf.String())
	}
}
