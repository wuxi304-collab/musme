package secret

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"
)

// Windows has DPAPI, so the value really is sealed by the user and machine,
// rather than by the plain store that a system without one keeps.
func TestWindowsUsesDPAPI(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows has DPAPI")
	}
	if got := Current().Name(); got != "dpapi" {
		t.Errorf("store %q, want dpapi", got)
	}
}

// What is sealed opens again as it was, and the file does not hold it in the
// clear.
func TestSealRoundTrip(t *testing.T) {
	const token = "music-token-9f2c1d7b4a"
	b, err := Seal([]byte(`{"token":"` + token + `"}`))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), token) {
		t.Fatalf("the sealed file holds the token: %s", b)
	}
	plain, sealed, err := Unseal(b)
	if err != nil {
		t.Fatal(err)
	}
	if !sealed {
		t.Error("sealed says the file was not sealed")
	}
	if want := `{"token":"` + token + `"}`; string(plain) != want {
		t.Errorf("opened %q, want %q", plain, want)
	}
}

// A file written before there was sealing is read as it is, so that what the
// release before this one wrote is not lost.
func TestUnsealPlainJSON(t *testing.T) {
	const plain = `{"token":"old"}`
	got, sealed, err := Unseal([]byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	if sealed {
		t.Error("plain JSON was taken for a sealed file")
	}
	if string(got) != plain {
		t.Errorf("got %q, want it as it was", got)
	}
}

// A file sealed by another store says so rather than answering rubbish: it was
// sealed for somewhere else.
func TestUnsealFromAnotherStore(t *testing.T) {
	other := "plain"
	if Current().Name() == other {
		other = "dpapi"
	}
	b, err := json.Marshal(envelope{V: version, Store: other, Data: base64.StdEncoding.EncodeToString([]byte("x"))})
	if err != nil {
		t.Fatal(err)
	}
	if _, sealed, err := Unseal(b); !sealed || !errors.Is(err, ErrStore) {
		t.Errorf("sealed %v, err %v; want it refused as sealed elsewhere", sealed, err)
	}
}

// A file from a newer envelope is refused by version rather than guessed at.
func TestUnsealNewerEnvelope(t *testing.T) {
	b, err := json.Marshal(envelope{V: version + 1, Store: Current().Name(), Data: "AAAA"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Unseal(b); err == nil || !strings.Contains(err.Error(), "newer") {
		t.Errorf("err %v, want it refused as newer", err)
	}
}

// A token in a log line is hidden, and a short value that is only a word is
// left alone.
func TestRedactorHidesSecrets(t *testing.T) {
	r := NewRedactor("music-token-abc123", "abc", "")
	got := r.String("signing in with music-token-abc123 for abc")
	want := "signing in with *** for abc"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if !NewRedactor("abc", "").Empty() {
		t.Error("a redactor of short values should have nothing to hide")
	}
}
