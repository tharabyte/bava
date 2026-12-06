package access

import "path/filepath"

// Lost is the grants kept but not reachable this launch, for the tests.
func (s *Store) Lost() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, g := range s.grants {
		if !s.reachable[filepath.Clean(g.Path)] {
			out = append(out, g.Path)
		}
	}
	return out
}
