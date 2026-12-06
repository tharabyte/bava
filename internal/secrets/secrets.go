// Package secrets keeps bava's credentials in the system's password safe:
// the Keychain on macOS, Credential Manager on Windows, and inside Flatpak a
// small file sealed with the Secret portal's per-app lock. A value never
// reaches a plain file; with no safe, nothing is kept.
package secrets

import "errors"

// Service names bava's entries in the safe.
const Service = "com.tharabyte.bava"

var (
	// ErrNoSafe means this system offers no password safe bava can use, so
	// nothing was kept.
	ErrNoSafe = errors.New("no password safe on this system")
	// ErrNotFound means the safe holds no value under that name.
	ErrNotFound = errors.New("not in the password safe")
	// ErrUnopenable means the safe's file is there but no longer opens on
	// this system (its secret changed, or the file was damaged): nothing in
	// it can be read or changed until it is reset.
	ErrUnopenable = errors.New("the saved keys no longer open on this system")
)

// Resetter is a safe that can start over when it no longer opens, keeping
// what it held aside rather than deleting it.
type Resetter interface {
	Reset() error
}

// Safe keeps values by name. Deleting a name the safe does not hold is not
// an error.
type Safe interface {
	Get(name string) (string, error)
	Set(name, value string) error
	Delete(name string) error
}

// noSafe is the safe of a system that has none.
type noSafe struct{}

func (noSafe) Get(string) (string, error) { return "", ErrNoSafe }
func (noSafe) Set(string, string) error   { return ErrNoSafe }
func (noSafe) Delete(string) error        { return ErrNoSafe }
