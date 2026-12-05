package local

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// An M3U import resolves paths beside the file, keeps catalog order and IDs,
// skips remote/missing/repeated entries, and persists the new playlist.
func TestImportPlaylistFileMatchesLocalTracks(t *testing.T) {
	dir := t.TempDir()
	musicDir := filepath.Join(dir, "Music")
	listDir := filepath.Join(dir, "Lists")
	if err := os.MkdirAll(filepath.Join(musicDir, "子目录"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	aPath := write(t, filepath.Join(musicDir, "A.mp3"), []byte("a"))
	bPath := write(t, filepath.Join(musicDir, "子目录", "宝船.mp3"), []byte("b"))
	missing := filepath.Join(musicDir, "missing.mp3")

	s := New(t.TempDir())
	s.cat.Store(buildCatalog([]entry{
		{identity: identity{ID: "a"}, Path: aPath, Title: "A", Artist: "Artist"},
		{identity: identity{ID: "b"}, Path: bPath, Title: "宝船", Artist: "DOUDOU"},
	}))
	listPath := filepath.Join(listDir, "通勤.m3u8")
	content := "#EXTM3U\n" +
		"#EXTINF:180,A - Artist\n" +
		"../Music/A.mp3\n" +
		"https://example.com/remote.mp3\n" +
		"../Music/missing.mp3\n" +
		"../Music/子目录/宝船.mp3\n" +
		"../Music/A.mp3\n"
	if err := os.WriteFile(listPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := s.ImportPlaylistFile(listPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.Added != 2 || got.Entries != 5 || got.Skipped != 3 {
		t.Fatalf("result: %+v", got)
	}
	if got.Playlist.Name != "通勤" || !slices.Equal(ids(got.Playlist.Tracks), []string{"a", "b"}) {
		t.Errorf("playlist: %+v", got.Playlist)
	}
	lists, _ := s.Playlists()
	if len(lists) != 1 || lists[0].TrackCount != 2 {
		t.Fatalf("stored playlists: %+v", lists)
	}
	if _, err := New(s.dir).Playlist(got.Playlist.ID); err != nil {
		t.Fatalf("the imported playlist was not saved: %v", err)
	}

	emptyPath := filepath.Join(listDir, "empty.m3u")
	if err := os.WriteFile(emptyPath, []byte("#EXTM3U\nhttps://example.com/x.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportPlaylistFile(emptyPath); err != ErrNoMatchingTracks {
		t.Fatalf("empty import error = %v, want ErrNoMatchingTracks", err)
	}
	if lists, _ := s.Playlists(); len(lists) != 1 {
		t.Error("a failed empty import created another playlist")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("the test missing file unexpectedly exists: %v", err)
	}
}

// Legacy Chinese M3U files and file:// URIs still find the same indexed path.
func TestImportPlaylistFileDecodesGB18030AndFileURL(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("file:// drive form is Windows-specific here")
	}
	dir := t.TempDir()
	aPath := write(t, filepath.Join(dir, "晴天.mp3"), []byte("a"))
	s := New(t.TempDir())
	s.cat.Store(buildCatalog([]entry{{identity: identity{ID: "a"}, Path: aPath, Title: "晴天"}}))

	encoded, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(aPath + "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(dir, "gbk.m3u")
	if err := os.WriteFile(listPath, append([]byte("#EXTM3U\r\n"), encoded...), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := s.ImportPlaylistFile(listPath)
	if err != nil || got.Added != 1 {
		t.Fatalf("GB18030 import: %+v, %v", got, err)
	}

	urlPath := "/" + filepath.ToSlash(aPath)
	urlList := filepath.Join(dir, "url.m3u8")
	if err := os.WriteFile(urlList, []byte("#EXTM3U\nfile://"+urlPath+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = s.ImportPlaylistFile(urlList)
	if err != nil || got.Added != 1 {
		t.Fatalf("file URL import: %+v, %v", got, err)
	}
}

// Export writes UTF-8 relative paths in order, omits unavailable IDs without
// inventing replacements, and can be imported again.
func TestExportPlaylistFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	musicDir := filepath.Join(dir, "Music")
	listDir := filepath.Join(dir, "Lists")
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	aPath := write(t, filepath.Join(musicDir, "A.mp3"), []byte("a"))
	bPath := write(t, filepath.Join(musicDir, "B.mp3"), []byte("b"))
	s := New(t.TempDir())
	s.cat.Store(buildCatalog([]entry{
		{identity: identity{ID: "a"}, Path: aPath, Title: "A", Artist: "Artist", Duration: 181000},
		{identity: identity{ID: "b"}, Path: bPath, Title: "B", Artist: "Artist", Duration: 202000},
	}))
	pl, err := s.CreatePlaylist("Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddToPlaylist(pl.ID, []string{"b", "gone", "a"}); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(listDir, "road.m3u8")
	result, err := s.ExportPlaylistFile(pl.ID, outPath)
	if err != nil {
		t.Fatal(err)
	}
	if result.Tracks != 2 || result.Skipped != 1 {
		t.Fatalf("export result: %+v", result)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "#EXTM3U\n#PLAYLIST:Road Trip\n") {
		t.Errorf("header: %q", text)
	}
	if !strings.Contains(text, "#EXTINF:202,Artist - B\n../Music/B.mp3\n") || !strings.Contains(text, "#EXTINF:181,Artist - A\n../Music/A.mp3\n") {
		t.Errorf("tracks or order are wrong: %q", text)
	}
	if strings.Contains(text, "gone") {
		t.Error("an unavailable ID was written as a path")
	}

	// Import into a fresh source with the same catalog. The exported order is
	// B, A, and the missing ID was not turned into a third entry.
	other := New(t.TempDir())
	other.cat.Store(s.cat.Load())
	imported, err := other.ImportPlaylistFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(imported.Playlist.Tracks), []string{"b", "a"}) {
		t.Errorf("round-trip order: %v", ids(imported.Playlist.Tracks))
	}
}

func TestPlaylistResourcePathRejectsRemoteAndKeepsWindowsDrive(t *testing.T) {
	base := t.TempDir()
	for _, remote := range []string{"https://example.com/a.mp3", "http://x/y", "radio:stream"} {
		if _, ok := playlistResourcePath(remote, base); ok {
			t.Errorf("accepted remote resource %q", remote)
		}
	}
	if runtime.GOOS == "windows" {
		got, ok := playlistResourcePath(`C:\Music\A.mp3`, base)
		if !ok || got != `C:\Music\A.mp3` {
			t.Errorf("absolute Windows path = %q, %v", got, ok)
		}
	}
}
