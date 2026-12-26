package app

import (
	"errors"
	"sync"

	"github.com/tharabyte/bava/internal/secrets"
)

// Keys are the online models' keys, by model id: in the system's password
// safe, or, on a system with none, in memory until bava quits. Never in a
// file, a log or a chat.
type Keys struct {
	safe   secrets.Safe
	mu     sync.Mutex
	memory map[string]string
}

// NewKeys keeps keys in safe.
func NewKeys(safe secrets.Safe) *Keys {
	return &Keys{safe: safe, memory: map[string]string{}}
}

func keyName(id string) string { return "online:" + id }

// Set keeps id's key, answering whether it outlasts this run of bava: not
// where there is no safe, or the user would not unlock it.
func (k *Keys) Set(id, key string) (kept bool, err error) {
	if k.safe != nil {
		err := k.safe.Set(keyName(id), key)
		if err == nil {
			// A copy kept while the safe was away would win over this one.
			k.mu.Lock()
			delete(k.memory, id)
			k.mu.Unlock()
			return true, nil
		}
		if !errors.Is(err, secrets.ErrNoSafe) {
			return false, err
		}
	}
	k.mu.Lock()
	k.memory[id] = key
	k.mu.Unlock()
	return false, nil
}

// Get is id's key. secrets.ErrLocked: the safe holds one, and stayed locked.
func (k *Keys) Get(id string) (string, error) {
	k.mu.Lock()
	key, ok := k.memory[id]
	k.mu.Unlock()
	if ok {
		return key, nil
	}
	if k.safe == nil {
		return "", secrets.ErrNotFound
	}
	return k.safe.Get(keyName(id))
}

// errKeyMayStay: the keys are forgotten here, but the safe could not be
// reached, and one kept there earlier is still in it.
var errKeyMayStay = errors.New("a key may still be in the password safe")

// Delete forgets the keys of ids. It stops at the first the safe would not
// let go, with why: it failed, or stayed locked, which is asked of the user
// once. Then none kept in memory is forgotten, as their models stay.
func (k *Keys) Delete(ids ...string) error {
	var mayStay error
	for _, id := range ids {
		if k.safe == nil {
			break
		}
		err := k.safe.Delete(keyName(id))
		switch {
		case err == nil:
		case errors.Is(err, secrets.ErrNoSafe) && !errors.Is(err, secrets.ErrLocked):
			// A key kept in memory never reached the safe.
			k.mu.Lock()
			if _, ok := k.memory[id]; !ok {
				mayStay = errKeyMayStay
			}
			k.mu.Unlock()
		default:
			return err
		}
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, id := range ids {
		delete(k.memory, id)
	}
	return mayStay
}
