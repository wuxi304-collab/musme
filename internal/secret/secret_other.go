//go:build !windows

package secret

// A system without a store of its own keeps the plain one: the envelope, and
// the bytes in it as they are. A keychain or a Secret Service would go here,
// and nothing above this file would change.
func init() { setStore(plainStore{}) }
