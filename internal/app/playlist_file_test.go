package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"musme/internal/music"
)

// The local playlist header's import action reads the chosen file, opens the
// new playlist and reports skipped entries instead of claiming a full import.
func TestImportLocalPlaylistFromHeader(t *testing.T) {
	a := localApp(t)
	ch := posts(a)
	dir := t.TempDir()
	path := filepath.Join(dir, "list.m3u8")
	if err := os.WriteFile(path, []byte("#EXTM3U\nmissing.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	chosen := make(chan string, 1)
	realPick := pickPlaylistFile
	pickPlaylistFile = func(_ *app, got func(string)) { got(<-chosen) }
	defer func() { pickPlaylistFile = realPick }()

	chosen <- path
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Import M3U/M3U8 Playlist"); err != nil {
		t.Fatal(err)
	}
	runPost(t, ch) // the import result
	if a.toast != T("No songs in that playlist match this local library. Nothing was imported.") {
		t.Errorf("toast = %q", a.toast)
	}
	if len(a.mine) != 0 {
		t.Fatalf("a failed import appeared in the sidebar: %+v", a.mine)
	}
}

// Export writes through the destination chosen in the save dialog and says
// which file it wrote.
func TestExportLocalPlaylistFromMenu(t *testing.T) {
	a := localApp(t)
	ch := posts(a)
	pl, err := a.local.CreatePlaylist("Road Trip")
	if err != nil {
		t.Fatal(err)
	}
	a.mine = []music.Playlist{*pl}
	a.playlists[pl.ID] = pl
	path := filepath.Join(t.TempDir(), "exported.m3u8")
	chosen := make(chan string, 1)
	realSave := savePlaylistFile
	savePlaylistFile = func(_ *app, _ string, got func(string)) { got(<-chosen) }
	defer func() { savePlaylistFile = realSave }()

	chosen <- path
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("Road Trip"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Export as M3U8…"); err != nil {
		t.Fatalf("%v; menu: %q", err, tt.Menu())
	}
	runPost(t, ch)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("exported file: %v", err)
	}
	if a.toast != Tf("Exported %d songs to %s", 0, "exported.m3u8") {
		t.Errorf("toast = %q", a.toast)
	}
}

// Other sources keep their own playlist operations; no local-file menu is
// shown for them.
func TestNoM3UExportForPluginPlaylist(t *testing.T) {
	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("睡前"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Export as M3U8…"); err == nil {
		t.Fatal("a plugin playlist offered local M3U export")
	}
}
