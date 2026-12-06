package space_test

import (
	"os"
	"path/filepath"
	"testing"
)

// caseBlind says whether the disk under dir opens a name in any case, as the
// Mac's and Windows' usually do.
func caseBlind(t *testing.T, dir string) bool {
	t.Helper()
	probe := filepath.Join(dir, "Probe")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(probe)
	_, err := os.Lstat(filepath.Join(dir, "PROBE"))
	return err == nil
}

// A path spelt another way names the same page on a disk that ignores case:
// what the AI holds and what is on screen must agree on its name.
func TestSpeltGivesTheNameAsTheFolderHoldsIt(t *testing.T) {
	s := newSpace(t, "Notes/Plan.md", "Notes/other.md")
	for _, c := range []struct{ in, want string }{
		{"Notes/Plan.md", "Notes/Plan.md"},
		{"./Notes//other.md", "Notes/other.md"},
		{"Notes/missing.md", "Notes/missing.md"},
	} {
		if got, err := s.Spelt(c.in); err != nil || got != c.want {
			t.Errorf("Spelt(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	if !caseBlind(t, s.Root) {
		t.Skip("this disk tells case apart; the folder's spelling is the only one")
	}
	for _, in := range []string{"notes/plan.md", "NOTES/PLAN.MD", "notes/Plan.md"} {
		if got, err := s.Spelt(in); err != nil || got != "Notes/Plan.md" {
			t.Errorf("Spelt(%q) = %q, %v; want Notes/Plan.md", in, got, err)
		}
	}
}

func TestSpeltRefusesAPathOutsideTheSpace(t *testing.T) {
	s := newSpace(t, "a.md")
	if _, err := s.Spelt("../a.md"); err == nil {
		t.Error("a path outside the Space was spelt")
	}
}

// An accented name typed in its other Unicode form opens the same file on a
// disk that ignores the difference: it is the same page, spelt as the folder
// holds it.
func TestSpeltGivesTheAccentAsTheFolderHoldsIt(t *testing.T) {
	composed, decomposed := "Café.md", "Café.md"
	s := newSpace(t, composed)
	if _, err := os.Lstat(filepath.Join(s.Root, decomposed)); err != nil {
		t.Skip("this disk tells the two forms apart")
	}
	for _, in := range []string{decomposed, "café.md"} {
		if got, err := s.Spelt(in); err != nil || got != composed {
			t.Errorf("Spelt(%q) = %q, %v; want %q", in, got, err, composed)
		}
	}
}
