package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An installer request goes to GitHub over https, or to the API this build
// was given (tests give it a local server), and nowhere else.
func TestTrustedUpdateSources(t *testing.T) {
	was := githubAPI
	githubAPI = "https://api.github.com"
	defer func() { githubAPI = was }()

	for _, addr := range []string{
		"http://github.com/owner/repo/archive.zip",
		"https://example.com/plugin.zip",
		"https://github.com.evil.test/x.zip",
		"https://127.0.0.1/x.zip",
	} {
		if err := trustedSource(addr); err == nil {
			t.Errorf("%s was trusted", addr)
		}
	}
	for _, addr := range []string{
		"https://github.com/owner/repo/archive.zip",
		"https://api.github.com/repos/o/r/releases/assets/1",
		"https://codeload.github.com/o/r/zip/main",
		"https://objects.githubusercontent.com/asset",
	} {
		if err := trustedSource(addr); err != nil {
			t.Errorf("%s was refused: %v", addr, err)
		}
	}

	githubAPI = "https://localhost:1234"
	if err := trustedSource("https://localhost:1234/asset"); err != nil {
		t.Errorf("the API this build uses was refused: %v", err)
	}
}

// What GitHub said the asset's checksum was is checked against what was
// downloaded, and a different archive is refused.
func TestDownloadChecksPublishedDigest(t *testing.T) {
	const body = "what GitHub published"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	was := githubAPI
	githubAPI = srv.URL
	defer func() { githubAPI = was }()

	sum := sha256.Sum256([]byte(body))
	good := "sha256:" + hex.EncodeToString(sum[:])
	dir := t.TempDir()
	path := filepath.Join(dir, "good.zip")
	if err := download(srv.URL+"/asset", path, good); err != nil {
		t.Fatalf("the right checksum was refused: %v", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != body {
		t.Errorf("the archive was not kept: %q, %v", b, err)
	}
	bad := filepath.Join(dir, "bad.zip")
	if err := download(srv.URL+"/asset", bad, "sha256:"+strings.Repeat("0", 64)); err == nil {
		t.Error("a different archive was accepted")
	}
}
