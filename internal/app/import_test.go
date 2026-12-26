package app_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tharabyte/bava/internal/access"
	"github.com/tharabyte/bava/internal/app"
	"github.com/tharabyte/bava/internal/space"
	"github.com/tharabyte/bava/internal/testutil"
)

// importing is a Space, a service that keeps what the user picks, and a
// folder of notes on disk the user picked.
func importing(t *testing.T, progress func(app.Progress)) (*app.SpaceService, space.Space, string) {
	t.Helper()
	s, err := space.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	grants := access.New()
	src := t.TempDir()
	testutil.WriteTree(t, src, map[string]string{"Notes/A.md": "# A\n", "Notes/B.md": "# B\n"})
	notes := filepath.Join(src, "Notes")
	grants.Allow(notes)
	return app.NewSpaceService(app.SpaceServiceOptions{Access: grants, Progress: progress}), s, notes
}

func TestImportPlanListsWhatAnImportBrings(t *testing.T) {
	svc, s, notes := importing(t, nil)
	res := svc.ImportPlan(s.Root, []string{notes}, "")
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	if res.Plan.Pages != 2 || len(res.Plan.Entries) != 3 {
		t.Errorf("plan = %+v, want the folder and its two pages", res.Plan)
	}
}

func TestAnImportReadsOnlyWhatTheUserPicked(t *testing.T) {
	svc, s, _ := importing(t, nil)
	other := t.TempDir()
	testutil.WriteTree(t, other, map[string]string{"Secret.md": "# Secret\n"})
	res := svc.ImportPlan(s.Root, []string{filepath.Join(other, "Secret.md")}, "")
	if res.Code != "outside" {
		t.Errorf("code = %q, want outside for a file never picked", res.Code)
	}
	done := svc.Import(context.Background(), s.Root, "run-1", []string{filepath.Join(other, "Secret.md")}, "")
	if done.Code != "outside" {
		t.Errorf("import code = %q, want outside", done.Code)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "Secret.md")); err == nil {
		t.Error("a file never picked was imported")
	}
}

func TestAnImportSaysHowFarItHasGot(t *testing.T) {
	var seen []app.Progress
	svc, s, notes := importing(t, func(p app.Progress) { seen = append(seen, p) })
	res := svc.Import(context.Background(), s.Root, "run-1", []string{notes}, "")
	if res.Error != "" {
		t.Fatal(res.Error)
	}
	if len(seen) != 3 || seen[2] != (app.Progress{Task: "import", Done: 3, Total: 3}) {
		t.Errorf("progress = %+v, want three steps ending 3 of 3", seen)
	}
	if len(res.Result.Pages) != 2 {
		t.Errorf("pages = %+v", res.Result.Pages)
	}
}

// Cancel stops the run it names, and the call answers once what it made is gone.
func TestACancelledImportSaysSoOnceUndone(t *testing.T) {
	var svc *app.SpaceService
	svc, s, notes := importing(t, func(p app.Progress) {
		if p.Done == 1 {
			svc.Cancel("run-1")
		}
	})
	res := svc.Import(context.Background(), s.Root, "run-1", []string{notes}, "")
	if res.Code != "cancelled" {
		t.Errorf("code = %q, want cancelled", res.Code)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "Notes")); err == nil {
		t.Error("a cancelled import left its folder")
	}
}

// realPath is where a path really is: a temporary folder can be behind a link.
func realPath(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// What imported pages show that the import did not bring is named by where it
// is, when it is there; what is in the pick needs no asking.
func TestPicturesFromOutsideAnImportAreNamed(t *testing.T) {
	svc, _, notes := importing(t, nil)
	notes = realPath(t, notes)
	disk := filepath.Dir(notes)
	testutil.WriteTree(t, disk, map[string]string{"Notes/ in.png": "in", "Pictures/x.png": "x", "Pictures/clip.MP4": "clip"})
	at := func(rel string) string { return filepath.Join(disk, filepath.FromSlash(rel)) }
	got := svc.ImportOutside([]string{notes}, []string{at("Notes/ in.png"), at("Pictures/x.png"), at("Pictures/clip.MP4"), at("Pictures/gone.png")})
	want := []app.OutsideFile{
		{Path: at("Notes/ in.png"), File: at("Notes/ in.png"), Picked: true},
		{Path: at("Pictures/x.png"), File: at("Pictures/x.png")},
		{Path: at("Pictures/clip.MP4"), File: at("Pictures/clip.MP4")},
	}
	if !slices.Equal(got, want) {
		t.Errorf("ImportOutside = %+v\nwant %+v", got, want)
	}
	if none := svc.ImportOutside([]string{notes}, nil); none == nil || len(none) != 0 {
		t.Errorf("ImportOutside of nothing = %#v, want an empty list", none)
	}
}

// Only a picture or a video is ever named, and never one in a hidden folder:
// a folder, another kind of file and a relative path are left out too.
func TestOnlyPicturesAndVideosOutsideAnImportAreNamed(t *testing.T) {
	svc, _, notes := importing(t, nil)
	disk := filepath.Dir(realPath(t, notes))
	testutil.WriteTree(t, disk, map[string]string{"notes.txt": "x", ".hidden/x.png": "x", "Pictures/.x.png": "x", "Folder.png/y.txt": "y"})
	paths := []string{"notes.txt", ".hidden/x.png", "Pictures/.x.png", "Folder.png"}
	for i, rel := range paths {
		paths[i] = filepath.Join(disk, filepath.FromSlash(rel))
	}
	if got := svc.ImportOutside([]string{notes}, append(paths, "Pictures/x.png")); len(got) != 0 {
		t.Errorf("ImportOutside = %+v, want none", got)
	}
}

// A file outside an import is copied in once the user agreed to it, and only
// that file: never one beside it, and never one of another kind.
func TestAFileOutsideAnImportIsCopiedOnlyOnceAgreed(t *testing.T) {
	svc, s, notes := importing(t, nil)
	disk := filepath.Dir(realPath(t, notes))
	testutil.WriteTree(t, disk, map[string]string{"Pictures/x.png": "x", "Pictures/y.png": "y", "Pictures/key.txt": "key", ".ssh/z.png": "z"})
	at := func(rel string) string { return filepath.Join(disk, filepath.FromSlash(rel)) }
	attach := func(rel string) app.OpResult {
		return svc.Apply(s.Root, app.Operation{Kind: "attach", Source: at(rel)})
	}
	if got := attach("Pictures/x.png"); got.Code != "outside" {
		t.Fatalf("before the user agreed: %+v, want it refused as outside", got)
	}
	svc.AgreeOutside([]string{at("Pictures/x.png"), at("Pictures/key.txt"), at(".ssh/z.png"), at("Pictures")})
	if got := attach("Pictures/x.png"); got.Error != "" || got.Name != "x.png" {
		t.Errorf("a file agreed to: %+v", got)
	}
	for _, rel := range []string{"Pictures/y.png", "Pictures/key.txt", ".ssh/z.png"} {
		if got := attach(rel); got.Code != "outside" {
			t.Errorf("%s: %+v, want it refused as outside", rel, got)
		}
	}
	// Without a store nothing is kept, and nothing fails.
	app.NewSpaceService(app.SpaceServiceOptions{}).AgreeOutside([]string{at("Pictures/x.png")})
}

// A link in the picked folder that leads out of it counts as outside: named
// by where it leads, and copied only once agreed to.
func TestALinkOutOfAnImportIsOutsideIt(t *testing.T) {
	svc, s, notes := importing(t, nil)
	notes = realPath(t, notes)
	disk := filepath.Dir(notes)
	testutil.WriteTree(t, disk, map[string]string{"Pictures/x.png": "x", "Pictures/key.txt": "key", ".hidden/z.png": "z", "Notes/.git/g.png": "g", "Notes/a.png": "a"})
	at := func(rel string) string { return filepath.Join(disk, filepath.FromSlash(rel)) }
	for from, to := range map[string]string{"out.png": "Pictures/x.png", "key.png": "Pictures/key.txt", "hidden.png": ".hidden/z.png", "git.png": "Notes/.git/g.png", "in.png": "Notes/a.png"} {
		if err := os.Symlink(at(to), filepath.Join(notes, from)); err != nil {
			t.Skipf("no symlinks here: %v", err)
		}
	}
	link := filepath.Join(notes, "out.png")
	if got := svc.Apply(s.Root, app.Operation{Kind: "attach", Source: link}); got.Code != "outside" {
		t.Fatalf("a link out of the picked folder: %+v, want it refused as outside", got)
	}
	// The import's limits hold for where a link leads, not only for its name.
	got := svc.ImportOutside([]string{notes}, []string{link, filepath.Join(notes, "key.png"), filepath.Join(notes, "hidden.png"), filepath.Join(notes, "git.png"), filepath.Join(notes, "in.png")})
	want := []app.OutsideFile{{Path: link, File: at("Pictures/x.png")}, {Path: filepath.Join(notes, "in.png"), File: at("Notes/a.png"), Picked: true}}
	if !slices.Equal(got, want) {
		t.Fatalf("ImportOutside = %+v\nwant %+v", got, want)
	}
	// Agreeing is to the file named, never to a link that could lead elsewhere later.
	svc.AgreeOutside([]string{link})
	if got := svc.Apply(s.Root, app.Operation{Kind: "attach", Source: link}); got.Code != "outside" {
		t.Errorf("a link agreed to by its own path: %+v, want it refused", got)
	}
	svc.AgreeOutside([]string{at("Pictures/x.png")})
	if got := svc.Apply(s.Root, app.Operation{Kind: "attach", Source: at("Pictures/x.png")}); got.Error != "" || got.Name != "x.png" {
		t.Errorf("the file agreed to: %+v", got)
	}
}

func TestTheImportPickerOffersPagesAndZipsAndKeepsThePick(t *testing.T) {
	grants := access.New()
	picked := filepath.Join(t.TempDir(), "Export.zip")
	var asked string
	svc := app.NewFileService(app.FileServiceOptions{Access: grants, ChooseFiles: func(kind string) ([]string, error) {
		asked = kind
		return []string{picked}, nil
	}})
	res := svc.ChooseMedia("import")
	if res.Error != "" || len(res.Paths) != 1 || asked != "import" {
		t.Fatalf("ChooseMedia(import) = %+v, asked %q", res, asked)
	}
	if !grants.Granted(picked) {
		t.Error("the pick was not kept")
	}
}

func TestAZipExportSaysHowFarItHasGotAndCanBeCancelled(t *testing.T) {
	var seen []app.Progress
	svc, s, _ := importing(t, func(p app.Progress) { seen = append(seen, p) })
	if _, err := s.CreatePageWith("", "A", []byte("# A\n")); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "Space.zip")
	if p := svc.ExportZip(context.Background(), s.Root, "run-1", space.ZipScope{Kind: space.ZipSpace}, out); p.Error != "" {
		t.Fatal(p.Error)
	}
	if len(seen) == 0 || seen[len(seen)-1].Task != "zip" || seen[len(seen)-1].Done != seen[len(seen)-1].Total {
		t.Errorf("progress = %+v, want zip steps ending at the total", seen)
	}
	svc.Cancel("run-2")
	again := filepath.Join(t.TempDir(), "Again.zip")
	if p := svc.ExportZip(context.Background(), s.Root, "run-2", space.ZipScope{Kind: space.ZipSpace}, again); p.Code != "cancelled" {
		t.Errorf("code = %q, want cancelled", p.Code)
	}
	if _, err := os.Stat(again); err == nil {
		t.Error("a cancelled zip was written")
	}
}
