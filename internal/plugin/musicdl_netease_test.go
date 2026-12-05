package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const musicDLBridgeEnv = "MUSME_TEST_MUSICDL_BRIDGE"

// The shipped NetEase manifest and bridge load with the app's real plugin
// compiler and expose only the vertical-slice capabilities they implement.
func TestMusicDLNeteaseManifest(t *testing.T) {
	root := filepath.Join("..", "..", "plugins", "musicdl-netease")
	p, err := Load(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, what := range []string{"search", "home", "album", "playlist", "lyrics", "stream"} {
		if !p.Can(what) {
			t.Errorf("Can(%q) = false", what)
		}
	}
	for _, what := range []string{"artist", "playlists", "browse", "like", "signIn", "suggest"} {
		if p.Can(what) {
			t.Errorf("Can(%q) = true for an unimplemented export", what)
		}
	}
	if p.manifest.ID != "musicdl-netease" || p.manifest.Playback != "stream" {
		t.Fatalf("manifest = %#v", p.manifest)
	}
}

// The real JS bridge and host.spawn exchange one JSON request/response. The
// test binary stands in for the compiled music-lib helper, keeping this test
// offline while exercising the process boundary and encrypted setting read.
func TestMusicDLNeteaseBridge(t *testing.T) {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		t.Skip("test manifest names the windows/amd64 helper")
	}
	t.Setenv(musicDLBridgeEnv, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	helper := filepath.Join(dir, "bin", "musicdl-netease-windows-amd64.exe")
	helperBytes, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, helperBytes, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := map[string]any{
		"id": "musicdl-netease", "name": "NetEase test", "main": "index.js",
		"playback": "stream", "permissions": map[string]any{"process": []string{"bin/musicdl-netease-*"}},
	}
	raw, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join("..", "..", "plugins", "musicdl-netease", "index.js"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.js"), index, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.SetSetting("cookie", "secret-cookie"); err != nil {
		t.Fatal(err)
	}
	if err := p.Grant(true); err != nil {
		t.Fatal(err)
	}
	result, err := p.Search("hello", "tracks", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Tracks) != 1 || result.Tracks[0].Name != "Bridge Song" {
		t.Fatalf("result = %#v", result)
	}
	if result.Tracks[0].Source != "musicdl-netease" || result.Tracks[0].Duration != 201000 {
		t.Fatalf("stamped track = %#v", result.Tracks[0])
	}
}
