package app_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/access"
	"github.com/tharabyte/bava/internal/app"
)

// Whatever the user picks through a dialog, or drops, is granted: bava may
// read it until it quits.
func TestWhatTheUserPicksIsGranted(t *testing.T) {
	grants := access.New()
	folder, file, saved := t.TempDir(), filepath.Join(t.TempDir(), "logo.png"), filepath.Join(t.TempDir(), "Plan.pdf")
	dropped := filepath.Join(t.TempDir(), "Notes.md")
	spaces := app.NewSpaceService(app.SpaceServiceOptions{Access: grants, ChooseFolder: func(string) (string, error) { return folder, nil }})
	files := app.NewFileService(app.FileServiceOptions{
		Access:      grants,
		ChooseFiles: func(string) ([]string, error) { return []string{file}, nil },
		ChooseSave:  func(string) (string, error) { return saved, nil },
	})
	spaces.ChooseFolder("Open Space", "")
	files.ChooseMedia("image")
	files.ChooseFileToSave("Plan.pdf")
	app.AllowDropped(grants, []string{dropped})
	for _, p := range []string{folder, file, saved, dropped} {
		if !grants.Granted(p) {
			t.Errorf("%s was not granted", p)
		}
	}
}

// The frontend asks which recent Spaces can be opened: those still there.
// Asking grants nothing.
func TestWhichPathsAreReachable(t *testing.T) {
	grants := access.New()
	there := t.TempDir()
	got := app.NewSpaceService(app.SpaceServiceOptions{Access: grants}).Reachable([]string{there, filepath.Join(there, "gone")})
	if len(got) != 2 || !got[0] || got[1] {
		t.Errorf("reachable = %v; want [true false]", got)
	}
	if grants.Granted(there) {
		t.Error("asking whether a folder is there granted it")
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

// Removing a Space from the recent list takes back its folder's grant: bava
// cannot read files in it until the user picks it again.
func TestRemovingASpaceForgetsItsGrant(t *testing.T) {
	grants := access.New()
	dir := t.TempDir()
	grants.Allow(dir)
	app.NewSpaceService(app.SpaceServiceOptions{Access: grants}).Forget(dir)
	if grants.Granted(dir) {
		t.Error("the grant of a removed Space was kept")
	}
	// Without a store there is nothing to forget, and nothing fails.
	app.NewSpaceService(app.SpaceServiceOptions{}).Forget(dir)
}

// The file the user picks to open is answered and granted; a failed dialog
// says why and grants nothing.
func TestTheFileChosenToOpenIsGranted(t *testing.T) {
	grants := access.New()
	picked := filepath.Join(t.TempDir(), "Plan.md")
	files := app.NewFileService(app.FileServiceOptions{Access: grants, ChooseOpen: func() (string, error) { return picked, nil }})
	if got := files.ChooseFileToOpen(); got.Error != "" || got.Path != picked {
		t.Fatalf("ChooseFileToOpen = %+v", got)
	}
	if !grants.Granted(picked) {
		t.Errorf("%s was not granted", picked)
	}
	failed := app.NewFileService(app.FileServiceOptions{Access: grants, ChooseOpen: func() (string, error) { return "", errors.New("no dialog") }})
	if got := failed.ChooseFileToOpen(); got.Error != "no dialog" || got.Path != "" {
		t.Errorf("a failed dialog: %+v", got)
	}
}
