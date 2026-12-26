package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tharabyte/bava/internal/space"
)

// SpaceFileSetAsideEvent carries a SpaceFileSetAside: a space.json that could
// not be read was kept aside and a fresh one started.
const SpaceFileSetAsideEvent = "space:fileSetAside"

// SpaceFileSetAside names the Space and the kept copy, in its .bava folder.
type SpaceFileSetAside struct {
	Root string `json:"root"`
	Name string `json:"name"`
}

// ProgressEvent carries how far a long task has got (an import, a zip being
// written), as a Progress.
const ProgressEvent = "progress"

// Progress is one step of a long task: Task names it ("import", "zip").
type Progress struct {
	Task  string `json:"task"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// CodeCancelled is the code of a task the user cancelled: nothing it began
// is left behind, and there is nothing to report.
const CodeCancelled = "cancelled"

// ImportPlanResult is what an import would bring, before anything is written.
type ImportPlanResult struct {
	Plan  space.ImportPlan `json:"plan"`
	Error string           `json:"error"`
	Code  string           `json:"code"`
}

// ImportResult is what an import brought.
type ImportResult struct {
	Result space.ImportResult `json:"result"`
	Error  string             `json:"error"`
	Code   string             `json:"code"`
}

// ImportPlan lists what importing sources (pages, folders or zips the user
// picked) into the folder into would bring, as space.Space.ImportPlan does.
// Only what the user picked is read.
func (s *SpaceService) ImportPlan(root string, sources []string, into string) ImportPlanResult {
	sp, err := s.importable(root, sources)
	if err != nil {
		return ImportPlanResult{Plan: emptyPlan(), Error: err.Error(), Code: space.Code(err)}
	}
	plan, err := sp.ImportPlan(sources, into)
	if err != nil {
		return ImportPlanResult{Plan: emptyPlan(), Error: err.Error(), Code: space.Code(err)}
	}
	return ImportPlanResult{Plan: plan}
}

// Import brings sources into the folder into, planned afresh, telling the
// page how far it has got. Cancel(run) stops it and removes what it made:
// the result's Code is then CodeCancelled.
func (s *SpaceService) Import(ctx context.Context, root, run string, sources []string, into string) ImportResult {
	ctx, done := s.options.Runs.start(ctx, run)
	defer done()
	sp, err := s.importable(root, sources)
	if err != nil {
		return ImportResult{Result: emptyResult(), Error: err.Error(), Code: space.Code(err)}
	}
	res, err := sp.Import(ctx, sources, into, func(done, total int) {
		if s.options.Progress != nil {
			s.options.Progress(Progress{Task: "import", Done: done, Total: total})
		}
	})
	if errors.Is(err, context.Canceled) {
		return ImportResult{Result: emptyResult(), Error: err.Error(), Code: CodeCancelled}
	}
	if err != nil {
		return ImportResult{Result: emptyResult(), Error: err.Error(), Code: space.Code(err)}
	}
	return ImportResult{Result: res}
}

// importable is the Space, once every source is one the user picked: a page
// cannot have bava read a file it was never shown.
func (s *SpaceService) importable(root string, sources []string) (space.Space, error) {
	sp, err := space.Load(root)
	if err != nil {
		return space.Space{}, err
	}
	for _, source := range sources {
		if s.options.Access != nil && !s.options.Access.Granted(source) {
			return space.Space{}, fmt.Errorf("%s was not chosen: %w", source, space.ErrOutside)
		}
	}
	return sp, nil
}

// OutsideFile is a picture or video an imported page shows that the import
// did not bring.
type OutsideFile struct {
	// Path is where the page's address leads, as it was asked.
	Path string `json:"path"`
	// File is where the file really is, links followed: what the user is
	// shown, and what attach is then given.
	File string `json:"file"`
	// Picked: it is in what the user picked, so there is nothing to ask.
	Picked bool `json:"picked"`
}

// ImportOutside finds which of paths, the pictures and videos imported pages
// show that importing sources did not bring, are there, so the user can be
// asked about those outside what was picked. Nothing is copied. A link counts
// as what it leads to, and the import's limits hold there: only pictures and
// videos, and never from a hidden folder.
func (s *SpaceService) ImportOutside(sources, paths []string) []OutsideFile {
	var picks []string
	for _, source := range sources {
		if pick, err := filepath.EvalSymlinks(source); err == nil {
			picks = append(picks, pick)
		}
	}
	found := []OutsideFile{}
	for _, p := range paths {
		file, ok := mediaAt(p)
		if !ok {
			continue
		}
		// In a pick, only what is hidden inside it stays behind.
		shown, picked := file, false
		for _, pick := range picks {
			if rel, err := filepath.Rel(pick, file); err == nil && filepath.IsLocal(rel) {
				shown, picked = rel, true
				break
			}
		}
		if !hiddenPath(shown) {
			found = append(found, OutsideFile{Path: p, File: file, Picked: picked})
		}
	}
	return found
}

// AgreeOutside notes files the user agreed to have copied in, as
// ImportOutside named them: attach then takes these, and nothing beside them.
func (s *SpaceService) AgreeOutside(files []string) {
	if s.options.Access == nil {
		return
	}
	for _, f := range files {
		// A file that is a link by now is no longer the one named.
		if file, ok := mediaAt(f); ok && file == filepath.Clean(f) && !hiddenPath(file) {
			s.options.Access.Agree(file)
		}
	}
}

// mediaAt is the picture or video at an absolute path, where it really is;
// false for anything else, or nothing there.
func mediaAt(p string) (string, bool) {
	if !filepath.IsAbs(p) {
		return "", false
	}
	file, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	_, ok := mediaTypes[strings.ToLower(filepath.Ext(file))]
	return file, ok
}

// hiddenPath reports whether a file, or a folder on the way to it, is hidden.
func hiddenPath(p string) bool {
	return slices.ContainsFunc(strings.Split(filepath.ToSlash(p), "/"), func(part string) bool { return strings.HasPrefix(part, ".") })
}

func emptyPlan() space.ImportPlan {
	return space.ImportPlan{Origins: []space.ImportOrigin{}, Entries: []space.ImportEntry{}, Renames: []space.ImportRename{}, Skipped: []string{}}
}

func emptyResult() space.ImportResult {
	return space.ImportResult{Plan: emptyPlan(), Pages: []space.ImportedPage{}, Attached: map[string]string{}}
}
