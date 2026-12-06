package space

import (
	"os"
	"path/filepath"
	"strings"
)

// LongNames is each name of rel (relative to root, "/" between names) as
// the disk holds it: on Windows a short name (`BAVA~1`) reads as the long one
// it stands for (`.bava`), so a hidden folder cannot be reached by another
// name. A name not on disk stays as given.
func LongNames(root, rel string) []string {
	parts := strings.Split(rel, "/")
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = part
		abs := filepath.Join(root, filepath.FromSlash(strings.Join(parts[:i+1], "/")))
		if _, err := os.Lstat(abs); err == nil {
			out[i] = longBase(abs)
		}
	}
	return out
}
