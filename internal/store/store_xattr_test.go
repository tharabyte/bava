//go:build darwin || linux

package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/tharabyte/bava/internal/store"
)

// Extended attributes (Finder tags and comments, a user's own labels) are the
// file's, not its content's: a save keeps them.
func TestSaveKeepsExtendedAttributes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.md")
	if err := os.WriteFile(path, []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unix.Setxattr(path, "user.bava.test", []byte("kept"), 0); err != nil {
		if errors.Is(err, unix.ENOTSUP) {
			t.Skip("this file system keeps no extended attributes")
		}
		t.Fatal(err)
	}

	if err := store.Save(path, "after"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	buf := make([]byte, 64)
	n, err := unix.Getxattr(path, "user.bava.test", buf)
	if err != nil {
		t.Fatalf("the attribute was lost: %v", err)
	}
	if got := string(buf[:n]); got != "kept" {
		t.Errorf("attribute = %q, want %q", got, "kept")
	}
}
