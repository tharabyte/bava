// Package access remembers which folders and files the user chose since bava
// started, through the system's dialog or by dropping them on the window, so
// file cards and imports read nothing else outside the opened folders, and
// nothing else is copied into a Space but the files the user agreed to.
// Nothing is written: a new launch starts with nothing chosen.
package access

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Store is what the user chose since bava started.
type Store struct {
	mu     sync.Mutex
	chosen map[string]bool
	// agreed are single files the user agreed to have copied in, by where
	// they really are.
	agreed map[string]bool
}

// New is an empty store: nothing is granted until chosen.
func New() *Store { return &Store{chosen: map[string]bool{}, agreed: map[string]bool{}} }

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

// Agree adds a file the user agreed to have copied into a Space, named to
// them by where it really is, links followed. It may then be copied, and
// nothing else: not a file beside it, and it does not count as chosen.
func (s *Store) Agree(file string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.agreed[filepath.Clean(file)] = true
}

// Copyable reports whether the file at path may be copied into a Space: the
// user chose it, a folder it is in, or agreed to it. Choosing a link chooses
// what it leads to; a link inside a chosen folder does not, so a file counts
// as in that folder only where it really is.
func (s *Store) Copyable(path string) bool {
	path = filepath.Clean(path)
	s.mu.Lock()
	picked, chosen := s.chosen[path], slices.Collect(maps.Keys(s.chosen))
	s.mu.Unlock()
	if picked {
		return true
	}
	file, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	for _, c := range chosen {
		real, err := filepath.EvalSymlinks(c)
		if err != nil {
			continue
		}
		if rel, err := filepath.Rel(real, file); err == nil && filepath.IsLocal(rel) {
			return true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.agreed[file]
}
