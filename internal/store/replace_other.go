//go:build !windows

package store

import "os"

// replace renames the written file onto the target.
func replace(temp, target string, _ bool) error {
	return os.Rename(temp, target)
}
