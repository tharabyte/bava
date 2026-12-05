package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/tharabyte/bava/internal/store"
)

// A downloaded file's quarantine mark is not carried onto what bava wrote.
func TestSaveDropsTheQuarantineMark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.md")
	if err := os.WriteFile(path, []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := unix.Setxattr(path, "com.apple.quarantine", []byte("0081;00000000;bava;"), 0); err != nil {
		t.Fatal(err)
	}

	if err := store.Save(path, "after"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if _, err := unix.Getxattr(path, "com.apple.quarantine", nil); !errors.Is(err, unix.ENOATTR) {
		t.Errorf("quarantine = %v, want it gone", err)
	}
}
