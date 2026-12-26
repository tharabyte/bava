// Package secrets keeps bava's credentials in the system's password safe:
// the Keychain on macOS, Credential Manager on Windows, and on Linux the
// desktop's password store. A value never reaches a file of bava's; with no
// safe, nothing is kept.
package secrets

import (
	"errors"
	"fmt"
)

// Service names bava's entries in the safe.
const Service = "com.tharabyte.bava"

var (
	// ErrNoSafe means no password safe bava can use is there now, so a value
	// given now is not kept. One kept earlier may still be in it.
	ErrNoSafe = errors.New("no password safe on this system")
	// ErrNotFound means the safe holds no value under that name.
	ErrNotFound = errors.New("not in the password safe")
	// ErrLocked means the safe is there but stayed locked: the user said no
	// when the system asked, or nobody answered. To whoever wants to keep a
	// value it is an ErrNoSafe.
	ErrLocked = fmt.Errorf("%w: it is locked", ErrNoSafe)
	// ErrNoAnswer means the safe is there and did not answer in time: what it
	// holds is not known.
	ErrNoAnswer = errors.New("the password safe did not answer")
)

// Safe keeps values by name. Deleting a name the safe does not hold is not
// an error.
type Safe interface {
	Get(name string) (string, error)
	Set(name, value string) error
	Delete(name string) error
}
