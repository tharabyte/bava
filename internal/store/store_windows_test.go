package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/store"
)

// An alternate data stream (where Windows records a download's zone, and
// other programs their notes) is the file's: a save keeps it.
func TestSaveKeepsAnAlternateDataStream(t *testing.T) {
	path := filepath.Join(t.TempDir(), "real.md")
	if err := os.WriteFile(path, []byte("before"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+":bava", []byte("kept"), 0o644); err != nil {
		t.Skipf("no alternate data streams here: %v", err)
	}

	if err := store.Save(path, "after"); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := os.ReadFile(path + ":bava")
	if err != nil {
		t.Fatalf("the stream was lost: %v", err)
	}
	if string(got) != "kept" {
		t.Errorf("stream = %q, want %q", got, "kept")
	}
	if content, _ := os.ReadFile(path); string(content) != "after" {
		t.Errorf("content = %q, want %q", content, "after")
	}
}
