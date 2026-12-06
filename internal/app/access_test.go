package app_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/access"
	"github.com/tharabyte/bava/internal/app"
)

// sandbox stands in for a sandbox: a path is the token.
type sandbox struct{}

func (sandbox) Sandboxed() bool                        { return true }
func (sandbox) Keep(path string) ([]byte, error)       { return []byte(path), nil }
func (sandbox) Restore(t []byte) (string, bool, error) { return string(t), false, nil }

func sandboxed(t *testing.T) *access.Store {
	t.Helper()
	s, err := access.Open(filepath.Join(t.TempDir(), "access.json"), sandbox{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Whatever the user picks through a dialog is kept, so a later launch may
// reach it inside a sandbox.
func TestWhatTheUserPicksIsKept(t *testing.T) {
	grants := sandboxed(t)
	folder, file, saved := t.TempDir(), filepath.Join(t.TempDir(), "logo.png"), filepath.Join(t.TempDir(), "Plan.pdf")
	spaces := app.NewSpaceService(app.SpaceServiceOptions{Access: grants, ChooseFolder: func(string) (string, error) { return folder, nil }})
	files := app.NewFileService(app.FileServiceOptions{
		Access:      grants,
		ChooseFiles: func(string) ([]string, error) { return []string{file}, nil },
		ChooseSave:  func(string) (string, error) { return saved, nil },
	})
	spaces.ChooseFolder("Open Space", "")
	files.ChooseMedia("image")
	files.ChooseFileToSave("Plan.pdf")
	for _, p := range []string{folder, file, saved} {
		if !grants.Reachable(p) {
			t.Errorf("%s was not kept", p)
		}
	}
}

// The frontend asks which recent Spaces can be opened.
func TestWhichPathsAreReachable(t *testing.T) {
	grants := sandboxed(t)
	open := t.TempDir()
	if err := grants.Allow(open); err != nil {
		t.Fatal(err)
	}
	got := app.NewSpaceService(app.SpaceServiceOptions{Access: grants}).Reachable([]string{open, t.TempDir()})
	if len(got) != 2 || !got[0] || got[1] {
		t.Errorf("reachable = %v; want [true false]", got)
	}
	// Without a store, whatever exists is reachable.
	if got := app.NewSpaceService(app.SpaceServiceOptions{}).Reachable([]string{open, "/no/such/folder"}); !got[0] || got[1] {
		t.Errorf("without a store: %v", got)
	}
}

// "Find it again" opens the folder dialog where the Space last was, or the
// nearest folder above it that is still there.
func TestAFolderDialogStartsAtTheNearestPlaceStillThere(t *testing.T) {
	root := t.TempDir()
	gone := filepath.Join(root, "Moved", "Acme Product")
	if got := app.StartFolder(gone); got != root {
		t.Errorf("start = %q; want %q", got, root)
	}
	if got := app.StartFolder(root); got != root {
		t.Errorf("start = %q; want the folder itself", got)
	}
	if got := app.StartFolder(""); got != "" {
		t.Errorf("start = %q; want none", got)
	}
}

// Removing a Space from the recent list forgets the folder grant kept for
// it: a later launch cannot reach it until the user picks it again.
func TestRemovingASpaceForgetsItsGrant(t *testing.T) {
	state := filepath.Join(t.TempDir(), "access.json")
	grants, err := access.Open(state, sandbox{})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := grants.Allow(dir); err != nil {
		t.Fatal(err)
	}
	app.NewSpaceService(app.SpaceServiceOptions{Access: grants}).Forget(dir)
	again, err := access.Open(state, sandbox{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Reachable(dir) {
		t.Error("the grant of a removed Space was kept")
	}
	// Without a store there is nothing to forget, and nothing fails.
	app.NewSpaceService(app.SpaceServiceOptions{}).Forget(dir)
}

// The file the user picks to open is answered and kept, so a later launch
// may reach it inside a sandbox; a failed dialog says why and keeps nothing.
func TestTheFileChosenToOpenIsKept(t *testing.T) {
	grants := sandboxed(t)
	picked := filepath.Join(t.TempDir(), "Plan.md")
	files := app.NewFileService(app.FileServiceOptions{Access: grants, ChooseOpen: func() (string, error) { return picked, nil }})
	if got := files.ChooseFileToOpen(); got.Error != "" || got.Path != picked {
		t.Fatalf("ChooseFileToOpen = %+v", got)
	}
	if !grants.Reachable(picked) {
		t.Errorf("%s was not kept", picked)
	}
	failed := app.NewFileService(app.FileServiceOptions{Access: grants, ChooseOpen: func() (string, error) { return "", errors.New("no dialog") }})
	if got := failed.ChooseFileToOpen(); got.Error != "no dialog" || got.Path != "" {
		t.Errorf("a failed dialog: %+v", got)
	}
}
