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

// Set keeps id's key, answering whether it outlasts this run of bava.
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

// Get is id's key.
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

// Lost reports a safe whose keys no longer open on this system: every key
// must be entered again once it is forgotten.
func (k *Keys) Lost() bool {
	if k.safe == nil {
		return false
	}
	_, err := k.safe.Get(keyName(""))
	return errors.Is(err, secrets.ErrUnopenable)
}

// ForgetSaved starts a safe that no longer opens over, keeping its file
// aside, and drops the keys held in memory with it. A safe that cannot start
// over, or none, is left as it is.
func (k *Keys) ForgetSaved() error {
	k.mu.Lock()
	k.memory = map[string]string{}
	k.mu.Unlock()
	if resetter, ok := k.safe.(secrets.Resetter); ok {
		return resetter.Reset()
	}
	return nil
}

// Delete forgets id's key, wherever it is kept, and says if the safe kept
// it all the same.
func (k *Keys) Delete(id string) error {
	k.mu.Lock()
	delete(k.memory, id)
	k.mu.Unlock()
	if k.safe == nil {
		return nil
	}
	if err := k.safe.Delete(keyName(id)); err != nil && !errors.Is(err, secrets.ErrNoSafe) {
		return err
	}
	return nil
}
