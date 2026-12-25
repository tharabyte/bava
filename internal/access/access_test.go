package access_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/access"
)

// Only what the user chose is granted, and a folder grants what is inside it:
// a file merely being there is not enough.
func TestWhatTheUserChoseIsGranted(t *testing.T) {
	space := t.TempDir()
	file := filepath.Join(space, "Contracts", "deal.pdf")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := access.New()
	if s.Granted(file) {
		t.Error("granted before it was chosen")
	}
	s.Allow(filepath.Dir(file))
	if !s.Granted(file) || s.Granted(filepath.Join(space, "other.pdf")) {
		t.Error("a chosen folder does not grant exactly what is inside it")
	}
}

func TestForgettingTakesBackTheGrant(t *testing.T) {
	space, kept := t.TempDir(), t.TempDir()
	s := access.New()
	s.Allow(space)
	s.Allow(kept)
	s.Forget(space)
	if s.Granted(space) || s.Granted(filepath.Join(space, "Plan.md")) {
		t.Error("a forgotten folder is still granted")
	}
	if !s.Granted(kept) {
		t.Error("forgetting one folder took back another")
	}
}
