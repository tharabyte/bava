package app

import (
	"os"
	"path/filepath"

	"github.com/tharabyte/bava/internal/access"
)

// allow notes paths the user just picked or dropped as chosen; the empty path
// of a cancelled dialog is not one.
func allow(grants *access.Store, paths ...string) {
	if grants == nil {
		return
	}
	for _, p := range paths {
		if p != "" {
			grants.Allow(p)
		}
	}
}

// AllowDropped notes files dropped onto the window as chosen.
func AllowDropped(grants *access.Store, paths []string) { allow(grants, paths...) }

// StartFolder is where a folder dialog opens to find near again: near
// itself, or the nearest folder above it that is still there; "" for none.
func StartFolder(near string) string {
	if near == "" {
		return ""
	}
	for dir := filepath.Clean(near); ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}
