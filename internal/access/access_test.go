package access_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/access"
	"github.com/tharabyte/bava/internal/testutil"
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

// link makes a link at from leading to to, or skips where links cannot be made.
func link(t *testing.T, to, from string) {
	t.Helper()
	if err := os.Symlink(to, from); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
}

// real is where a path really is: a temporary folder can be behind a link.
func real(t *testing.T, path string) string {
	t.Helper()
	got, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// A file may be copied in when the user chose it, or a folder it is in.
func TestAChosenFileMayBeCopied(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTree(t, dir, map[string]string{"Notes/img/a.png": "a", "logo.png": "logo", "other.png": "other"})
	s := access.New()
	s.Allow(filepath.Join(dir, "Notes"))
	s.Allow(filepath.Join(dir, "logo.png"))
	for path, want := range map[string]bool{"Notes/img/a.png": true, "logo.png": true, "other.png": false, "Notes/gone.png": false, "Notes/../other.png": false} {
		if got := s.Copyable(filepath.Join(dir, filepath.FromSlash(path))); got != want {
			t.Errorf("Copyable(%s) = %v, want %v", path, got, want)
		}
	}
}

// Agreeing to a file grants copying that file: nothing beside it, and not
// reading it as something chosen.
func TestAgreeingToAFileGrantsOnlyCopyingIt(t *testing.T) {
	dir := real(t, t.TempDir())
	testutil.WriteTree(t, dir, map[string]string{"a.png": "a", "b.png": "b"})
	s := access.New()
	s.Agree(filepath.Join(dir, "a.png"))
	if !s.Copyable(filepath.Join(dir, "a.png")) {
		t.Error("the file agreed to may not be copied")
	}
	if s.Copyable(filepath.Join(dir, "b.png")) {
		t.Error("a file beside the one agreed to may be copied")
	}
	if s.Granted(filepath.Join(dir, "a.png")) {
		t.Error("a file agreed to counts as chosen")
	}
}

// A link in a chosen folder is not a way out of it: what it leads to is
// copied only when agreed to, by where it really is.
func TestALinkOutOfAChosenFolderIsNotChosen(t *testing.T) {
	dir := real(t, t.TempDir())
	testutil.WriteTree(t, dir, map[string]string{"Notes/a.png": "a", "Elsewhere/secret.png": "secret"})
	notes, secret := filepath.Join(dir, "Notes"), filepath.Join(dir, "Elsewhere", "secret.png")
	link(t, secret, filepath.Join(notes, "out.png"))
	link(t, filepath.Join(dir, "Elsewhere"), filepath.Join(notes, "folder"))
	link(t, filepath.Join(notes, "a.png"), filepath.Join(notes, "in.png"))
	s := access.New()
	s.Allow(notes)
	for name, want := range map[string]bool{"out.png": false, "folder/secret.png": false, "in.png": true} {
		if got := s.Copyable(filepath.Join(notes, filepath.FromSlash(name))); got != want {
			t.Errorf("Copyable(%s) = %v, want %v", name, got, want)
		}
	}
	s.Agree(secret)
	if !s.Copyable(secret) {
		t.Error("the file agreed to may not be copied")
	}
}

// A link the user picks is a choice of what it leads to: a file, or a folder.
func TestALinkTheUserPicksIsChosen(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteTree(t, dir, map[string]string{"Real/a.png": "a"})
	link(t, filepath.Join(dir, "Real", "a.png"), filepath.Join(dir, "picked.png"))
	link(t, filepath.Join(dir, "Real"), filepath.Join(dir, "Picked"))
	s := access.New()
	s.Allow(filepath.Join(dir, "picked.png"))
	if !s.Copyable(filepath.Join(dir, "picked.png")) {
		t.Error("a link that was picked may not be copied")
	}
	s.Allow(filepath.Join(dir, "Picked"))
	if !s.Copyable(filepath.Join(dir, "Picked", "a.png")) {
		t.Error("a file in a linked folder that was picked may not be copied")
	}
}
