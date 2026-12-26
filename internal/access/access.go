// Package access remembers which folders and files the user chose since bava
// started, through the system's dialog or by dropping them on the window, so
// file cards and imports read nothing else outside the opened folders.
// Nothing is written: a new launch starts with nothing chosen.
package access

import (
	"path/filepath"
	"strings"
	"sync"
)

// Store is what the user chose since bava started.
type Store struct {
	mu     sync.Mutex
	chosen map[string]bool
}

// New is an empty store: nothing is granted until chosen.
func New() *Store { return &Store{chosen: map[string]bool{}} }

// Allow adds a folder or file the user just chose through the system's
// dialog, or dropped.
func (s *Store) Allow(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chosen[filepath.Clean(path)] = true
}

// Forget takes a choice back, as when a Space is removed from the recent list.
func (s *Store) Forget(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.chosen, filepath.Clean(path))
}

// Granted reports whether the user chose path, or a folder holding it. A file
// merely existing is not enough.
func (s *Store) Granted(path string) bool {
	path = filepath.Clean(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	for chosen := range s.chosen {
		if path == chosen || strings.HasPrefix(path, chosen+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
