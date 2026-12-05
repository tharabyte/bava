//go:build darwin || linux

package store

import (
	"strings"

	"golang.org/x/sys/unix"
)

// copyAttributes copies the extended attributes keepAttribute accepts from
// one file onto another, before the second replaces the first. Best effort:
// a file system without them, or one refusing an attribute, still saves.
func copyAttributes(from, to string) {
	size, err := unix.Llistxattr(from, nil)
	if err != nil || size <= 0 {
		return
	}
	list := make([]byte, size)
	size, err = unix.Llistxattr(from, list)
	if err != nil {
		return
	}
	for _, name := range strings.Split(string(list[:size]), "\x00") {
		if name == "" || !keepAttribute(name) {
			continue
		}
		size, err := unix.Lgetxattr(from, name, nil)
		if err != nil {
			continue
		}
		value := make([]byte, size)
		size, err = unix.Lgetxattr(from, name, value)
		if err != nil {
			continue
		}
		_ = unix.Lsetxattr(to, name, value[:size], 0)
	}
}
