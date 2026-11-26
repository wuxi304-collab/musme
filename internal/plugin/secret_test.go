package plugin

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"musme/internal/secret"
)

// What a plugin keeps is not left where anyone can read it: the stored token
// is sealed on disk, and a plugin loaded again still reads it.
func TestStorageSealedAtRest(t *testing.T) {
	dir, data := write(t, plain, `
export function put() { host.storage.set("token", "music-token-abc123"); return {}; }
export function read() { return { token: host.storage.get("token") }; }
`)
	p, err := Load(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.callWithin(5*time.Second, "put", nil, nil); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(data, "x", "storage.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("music-token-abc123")) {
		t.Fatalf("the token is in the file: %s", b)
	}
	var env struct {
		V     int    `json:"v"`
		Store string `json:"store"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		t.Fatal(err)
	}
	if env.V != 1 || env.Store != secret.Current().Name() {
		t.Errorf("envelope is %d/%q, want 1/%q", env.V, env.Store, secret.Current().Name())
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no mode bits to check: the file is in the listener's own
	// profile, whose access is governed by ACLs, and Go reports 0666 there.
	if runtime.GOOS != "windows" {
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("storage.json can be read by others: %v", info.Mode())
		}
	}

	again, err := Load(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	var got struct {
		Token string `json:"token"`
	}
	if err := again.callWithin(5*time.Second, "read", nil, &got); err != nil {
		t.Fatal(err)
	}
	if got.Token != "music-token-abc123" {
		t.Errorf("read %q back after sealing", got.Token)
	}
}

// A token left in the clear by the release before this one is sealed on load,
// and is still there for the plugin afterwards.
func TestPlainStorageMigratedOnLoad(t *testing.T) {
	dir, data := write(t, plain, `export function read() { return { token: host.storage.get("token") }; }`)
	if err := os.MkdirAll(filepath.Join(data, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(data, "x", "storage.json")
	if err := os.WriteFile(path, []byte(`{"token":"music-token-from-before"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("music-token-from-before")) {
		t.Fatalf("the old token was left in the clear: %s", b)
	}
	var got struct {
		Token string `json:"token"`
	}
	if err := p.callWithin(5*time.Second, "read", nil, &got); err != nil {
		t.Fatal(err)
	}
	if got.Token != "music-token-from-before" {
		t.Errorf("the old token was lost: %q", got.Token)
	}
}

// A token a plugin prints while working something out is taken out of the log.
func TestConsoleLogRedactsStoredSecrets(t *testing.T) {
	p := load(t, plain, `export function say() { console.log("token is " + host.setting("key")); return {}; }`)
	if err := p.SetSetting("key", "music-token-in-log"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	was := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(was)
	if err := p.callWithin(5*time.Second, "say", nil, nil); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "music-token-in-log") {
		t.Errorf("the token is in the log: %s", out)
	}
	if !strings.Contains(out, "***") {
		t.Errorf("nothing was redacted: %s", out)
	}
}

// Even the broadest network permission cannot make fetch read a local file: a
// source has no way to upload the listener's music from disk.
func TestFetchCannotReadLocalFiles(t *testing.T) {
	p := load(t, `{"id":"x","permissions":{"network":["*"]}}`, `
export async function suggest() { await fetch("file:///etc/passwd"); return []; }
`)
	if _, err := p.Suggest("a"); err == nil {
		t.Error("fetch read a file address")
	}
}
