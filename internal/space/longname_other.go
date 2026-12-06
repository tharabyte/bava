//go:build !windows

package space

import "path/filepath"

// longBase is the last name of abs as the disk holds it; only Windows has
// short names standing for long ones.
func longBase(abs string) string { return filepath.Base(abs) }
