package space_test

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/tharabyte/bava/internal/space"
)

// The short 8.3 name Windows may give .bava is no way into it.
func TestAShortNameCannotReachTheBavaFolder(t *testing.T) {
	s := newSpace(t, "a.md")
	long := filepath.Join(s.Root, ".bava")
	from, err := syscall.UTF16PtrFromString(long)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]uint16, syscall.MAX_PATH)
	n, err := syscall.GetShortPathName(from, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 {
		t.Skipf("no short name: %v", err)
	}
	short := filepath.Base(syscall.UTF16ToString(buf[:n]))
	if short == ".bava" {
		t.Skip("short names are off on this volume")
	}
	if _, err := s.CreatePage(short, "x"); !errors.Is(err, space.ErrOutside) {
		t.Errorf("CreatePage(%q): %v, want ErrOutside", short, err)
	}
	if _, err := s.Trash(short); !errors.Is(err, space.ErrOutside) {
		t.Errorf("Trash(%q): %v, want ErrOutside", short, err)
	}
	if _, err := s.List(short); !errors.Is(err, space.ErrOutside) {
		t.Errorf("List(%q): %v, want ErrOutside", short, err)
	}
}
