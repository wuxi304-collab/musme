// Package secret keeps what must not be read off the disk: the values a
// plugin stores, which are usually a service's token, and the plugin settings
// that carry one.
//
// What is written is an envelope that says which store sealed it, so a file
// that was sealed by one and is opened by another can say so rather than
// answer rubbish:
//
//	{"v":1,"store":"dpapi","data":"<base64 of the sealed bytes>"}
//
// The store is the platform's own where it has one: DPAPI on Windows, which
// only the user who sealed a value, on the machine it was sealed on, can open.
// Where it has none the envelope is still written, with the store named
// plain, so that the file's shape does not change with the platform and a
// store can be added without a migration.
//
// Nothing here is a substitute for the file being the listener's own: a
// secret sealed with DPAPI is readable by anything running as that user, and
// what it keeps is a token from being read out of a file that was copied
// somewhere, or synced to a backup, or read by another account.
package secret

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Store seals and opens the bytes of a file. Sealed bytes are only useful to
// the store that made them, on the machine and user it made them for.
type Store interface {
	// Name says what keeps them, as the envelope records it: dpapi, plain.
	Name() string
	// Seal encrypts plain for this machine and user.
	Seal(plain []byte) ([]byte, error)
	// Open decrypts what Seal made, or says why it cannot.
	Open(sealed []byte) ([]byte, error)
}

// version is the envelope's, which changes if its shape does.
const version = 1

// ErrStore is what a file sealed by another store, or by another user or
// machine, answers: it is not for this one to open.
var ErrStore = errors.New("secret: sealed for somewhere else")

var (
	mu    sync.RWMutex
	store Store = plainStore{}
)

// plainStore is what a system without a store of its own has: the envelope,
// and the bytes in it as they are. The file is still the listener's alone,
// which is what the platform gives a file in their own directory, but nothing
// keeps a copy of it from being read elsewhere. It is also what is in place
// before the platform's own file has run.
type plainStore struct{}

func (plainStore) Name() string { return "plain" }

func (plainStore) Seal(plain []byte) ([]byte, error) { return plain, nil }

func (plainStore) Open(sealed []byte) ([]byte, error) { return sealed, nil }

// Current is the store this build has.
func Current() Store {
	mu.RLock()
	defer mu.RUnlock()
	return store
}

// setStore is for the platform's own file, and for a test.
func setStore(s Store) {
	mu.Lock()
	store = s
	mu.Unlock()
}

// envelope is what a sealed file holds.
type envelope struct {
	V     int    `json:"v"`
	Store string `json:"store"`
	Data  string `json:"data"`
}

// Seal makes the bytes of a file that holds b: an envelope of b, sealed by the
// store this build has.
func Seal(b []byte) ([]byte, error) {
	s := Current()
	sealed, err := s.Seal(b)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(envelope{
		V:     version,
		Store: s.Name(),
		Data:  base64.StdEncoding.EncodeToString(sealed),
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Unseal answers what a file holds, and whether it was sealed at all: a file
// written before there was sealing is plain JSON, and is answered as it is, so
// that what the release before this one wrote is still there to be read.
func Unseal(b []byte) (plain []byte, sealed bool, err error) {
	var e envelope
	if json.Unmarshal(b, &e) != nil || e.V == 0 || e.Data == "" || e.Store == "" {
		return b, false, nil // plain JSON, or not JSON at all: the caller decides
	}
	if e.V > version {
		return nil, true, fmt.Errorf("secret: written by a newer musme (envelope %d)", e.V)
	}
	if want := Current().Name(); e.Store != want {
		return nil, true, fmt.Errorf("%w: sealed with %s, this is %s", ErrStore, e.Store, want)
	}
	raw, err := base64.StdEncoding.DecodeString(e.Data)
	if err != nil {
		return nil, true, fmt.Errorf("secret: %w", err)
	}
	plain, err = Current().Open(raw)
	if err != nil {
		return nil, true, err
	}
	return plain, true, nil
}

// minSecret is the shortest value worth hiding in a log: anything shorter is
// likelier to be a word than a token, and hiding it would redact the message
// rather than the secret.
const minSecret = 6

// Redactor hides the values it was given in text, for a log a plugin's output
// goes to: a token printed while working something out does not stay in the
// log for good.
type Redactor struct {
	values []string
}

// NewRedactor makes a redactor of the values to hide. Empty and short ones are
// left out.
func NewRedactor(values ...string) *Redactor {
	kept := make([]string, 0, len(values))
	for _, v := range values {
		if len(v) >= minSecret {
			kept = append(kept, v)
		}
	}
	return &Redactor{values: kept}
}

// Empty reports whether it has nothing to hide, so that a caller can skip it.
func (r *Redactor) Empty() bool { return r == nil || len(r.values) == 0 }

// String answers s with every value it knows replaced by stars.
func (r *Redactor) String(s string) string {
	if r.Empty() {
		return s
	}
	for _, v := range r.values {
		s = strings.ReplaceAll(s, v, "***")
	}
	return s
}
