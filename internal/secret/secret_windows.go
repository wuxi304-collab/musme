//go:build windows

package secret

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// dpapiStore is the store Windows has: CryptProtectData, whose blob only the
// user who sealed it can open, and only on the machine it was sealed on.
//
// No cgo: crypt32 is called through syscall, as the audio backend calls
// WASAPI. The optional entropy is a string of the app's own, so that another
// program's blobs, sealed by the same user on the same machine, are not opened
// here by mistake — and musme's are not opened there.
type dpapiStore struct{}

func (dpapiStore) Name() string { return "dpapi" }

// entropy separates musme's blobs from every other program's.
var entropy = []byte("musme/secrets/v1")

// CRYPTPROTECT_UI_FORBIDDEN: never put a dialog up, from a program that has no
// one to put it up in. A secret that needs asking for is one musme does without.
const uiForbidden = 0x1

var (
	crypt32  = syscall.NewLazyDLL("crypt32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procProtect   = crypt32.NewProc("CryptProtectData")
	procUnprotect = crypt32.NewProc("CryptUnprotectData")
	procLocalFree = kernel32.NewProc("LocalFree")
)

// dataBlob is DATA_BLOB: a length and a pointer to that many bytes.
type dataBlob struct {
	size uint32
	data *byte
}

func (b *dataBlob) bytes() []byte {
	if b.data == nil || b.size == 0 {
		return nil
	}
	return unsafe.Slice(b.data, b.size)
}

func (dpapiStore) Seal(plain []byte) ([]byte, error) {
	in := dataBlob{size: uint32(len(plain))}
	if len(plain) > 0 {
		in.data = &plain[0]
	}
	ent := dataBlob{size: uint32(len(entropy)), data: &entropy[0]}
	var out dataBlob
	ok, _, err := procProtect.Call(
		uintptr(unsafe.Pointer(&in)),
		0, // no description
		uintptr(unsafe.Pointer(&ent)),
		0, // reserved
		0, // no prompt
		uiForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if ok == 0 {
		return nil, fmt.Errorf("secret: sealing: %w", err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.data)))
	sealed := make([]byte, out.size)
	copy(sealed, out.bytes())
	return sealed, nil
}

func (dpapiStore) Open(sealed []byte) ([]byte, error) {
	if len(sealed) == 0 {
		return nil, errors.New("secret: nothing sealed")
	}
	in := dataBlob{size: uint32(len(sealed)), data: &sealed[0]}
	ent := dataBlob{size: uint32(len(entropy)), data: &entropy[0]}
	var out dataBlob
	ok, _, err := procUnprotect.Call(
		uintptr(unsafe.Pointer(&in)),
		0, // no description
		uintptr(unsafe.Pointer(&ent)),
		0, // reserved
		0, // no prompt
		uiForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if ok == 0 {
		return nil, fmt.Errorf("%w: %v", ErrStore, err)
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.data)))
	plain := make([]byte, out.size)
	copy(plain, out.bytes())
	return plain, nil
}

func init() { setStore(dpapiStore{}) }
