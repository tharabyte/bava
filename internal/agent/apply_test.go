package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/format"
	"github.com/tharabyte/bava/internal/space"
)

// applyPage answers an apply question as the window does, through the
// worker for a closed page: here, by appending a line to the prose.
type applyPage struct {
	*standIn
	answer func(a applyArgs) applyAnswer
	asked  []applyArgs
}

func (p *applyPage) Ask(ctx context.Context, kind string, args any) (json.RawMessage, error) {
	if kind == askApply {
		a := args.(applyArgs)
		p.asked = append(p.asked, a)
		return json.Marshal(p.answer(a))
	}
	return p.standIn.Ask(ctx, kind, args)
}

func appended(a applyArgs) applyAnswer {
	answer := applyAnswer{Text: "Page: " + a.Path, Report: applyReport{Applied: []string{"inserted a block after b2"}}}
	if a.File != nil {
		answer.File = &pageFile{Source: a.File.Source + "\nAdded by the AI.\n", Scene: a.File.Scene}
	}
	return answer
}

func applyEdit(t *testing.T, page *applyPage, claims *Claims) edit {
	t.Helper()
	return edit{look: look{page: page}, claims: claims}
}

func TestApplyRefusesAnUnclaimedPage(t *testing.T) {
	page := &applyPage{standIn: &standIn{root: lookSpace(t)}, answer: appended}
	_, err := applyEdit(t, page, NewClaims(nil)).apply(context.Background(), "Notes.md", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "Claim Notes.md") {
		t.Fatalf("an unclaimed page: %v", err)
	}
	if len(page.asked) != 0 {
		t.Fatal("the page was asked to change an unclaimed page")
	}
}

func TestApplyToAClosedPageSavesItsNewFile(t *testing.T) {
	root := lookSpace(t)
	page := &applyPage{standIn: &standIn{root: root}, answer: appended}
	claims := NewClaims(nil)
	_ = claims.Take("Designs/Ingest.md")
	got, err := applyEdit(t, page, claims).apply(context.Background(), "Designs/Ingest.md", json.RawMessage(`{"version":"x"}`))
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !strings.Contains(got, "Applied: inserted a block after b2.") || !strings.Contains(got, "Page: Designs/Ingest.md") {
		t.Fatalf("answer: %q", got)
	}
	data, _ := os.ReadFile(filepath.Join(root, "Designs", "Ingest.md"))
	parsed, err := format.Read(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(format.Prose(parsed.Source), "Added by the AI.") || len(parsed.Scene.Elements) != 1 {
		t.Fatalf("saved file:\n%s", data)
	}
	if string(page.asked[0].Edit) != `{"version":"x"}` {
		t.Fatalf("the change reached the page as %s", page.asked[0].Edit)
	}
}

// The page reads as the file Go saved, not as the worker held it before
// saving: Go writes the scene in its own key order, so the worker's text
// carries a version the next read_page would not give.
func TestApplyToAClosedPageAnswersThePageAsSaved(t *testing.T) {
	root := lookSpace(t)
	var reread []pageTextArgs
	page := &applyPage{standIn: &standIn{root: root, pageText: func(a pageTextArgs) string {
		reread = append(reread, a)
		return "Page: " + a.Path + "\nVersion: as-saved"
	}}, answer: appended}
	claims := NewClaims(nil)
	_ = claims.Take("Designs/Ingest.md")
	got, err := applyEdit(t, page, claims).apply(context.Background(), "Designs/Ingest.md", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(reread) != 1 || reread[0].File == nil || !strings.Contains(reread[0].File.Source, "Added by the AI.") || len(reread[0].File.Scene.Elements) != 1 {
		t.Fatalf("the saved file was not read back: %+v", reread)
	}
	if !strings.Contains(got, "Applied: inserted a block after b2.") || !strings.Contains(got, "Version: as-saved") {
		t.Fatalf("answer: %q", got)
	}
}

func TestApplyToTheOpenPageSavesNothingItself(t *testing.T) {
	root := lookSpace(t)
	page := &applyPage{standIn: &standIn{root: root, open: &space.OpenPage{Path: "Notes.md"}}, answer: appended}
	claims := NewClaims(nil)
	_ = claims.Take("Notes.md")
	before, _ := os.ReadFile(filepath.Join(root, "Notes.md"))
	if _, err := applyEdit(t, page, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(root, "Notes.md"))
	if string(before) != string(after) || page.asked[0].File != nil {
		t.Fatal("the open page was written by Go, or sent its file")
	}
}

func TestApplyStaleOrLockedIsRefusedWithWhy(t *testing.T) {
	root := lookSpace(t)
	claims := NewClaims(nil)
	_ = claims.Take("Notes.md")
	stale := &applyPage{standIn: &standIn{root: root}, answer: func(a applyArgs) applyAnswer {
		return applyAnswer{Stale: true, Text: "Page: Notes.md\nVersion: 1234abcd"}
	}}
	_, err := applyEdit(t, stale, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "changed since you read it") || !strings.Contains(err.Error(), "1234abcd") {
		t.Fatalf("stale: %v", err)
	}
	locked := &applyPage{standIn: &standIn{root: root}, answer: func(applyArgs) applyAnswer { return applyAnswer{Locked: true} }}
	if _, err := applyEdit(t, locked, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`)); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("locked: %v", err)
	}
}

func TestApplyLeavesAFileChangedOnDiskMeanwhile(t *testing.T) {
	root := lookSpace(t)
	claims := NewClaims(nil)
	_ = claims.Take("Notes.md")
	path := filepath.Join(root, "Notes.md")
	page := &applyPage{standIn: &standIn{root: root}, answer: func(a applyArgs) applyAnswer {
		// Another program writes the file while the worker works.
		_ = os.WriteFile(path, []byte("# Rewritten elsewhere\n"), 0o644)
		return appended(a)
	}}
	_, err := applyEdit(t, page, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Fatalf("a file changed meanwhile: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "# Rewritten elsewhere\n" {
		t.Fatalf("the other program's file was overwritten: %q", data)
	}
}

// rereadFails is the window answering the change but not the read after it.
type rereadFails struct{ *applyPage }

func (p rereadFails) Ask(ctx context.Context, kind string, args any) (json.RawMessage, error) {
	if kind == askPageText {
		return nil, errors.New("the worker stopped")
	}
	return p.applyPage.Ask(ctx, kind, args)
}

// The change is saved even when reading it back fails: the answer says what
// was applied, and to read the page again for its version.
func TestApplySavedButNotReadBackSaysSo(t *testing.T) {
	root := lookSpace(t)
	page := &applyPage{standIn: &standIn{root: root}, answer: appended}
	claims := NewClaims(nil)
	_ = claims.Take("Designs/Ingest.md")
	e := edit{look: look{page: rereadFails{page}}, claims: claims}
	got, err := e.apply(context.Background(), "Designs/Ingest.md", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("a saved change answered an error: %v", err)
	}
	if !strings.Contains(got, "Applied: inserted a block after b2.") || !strings.Contains(got, "read_page") {
		t.Fatalf("answer: %q", got)
	}
	data, _ := os.ReadFile(filepath.Join(root, "Designs", "Ingest.md"))
	if !strings.Contains(string(data), "Added by the AI.") {
		t.Fatal("the change was not saved")
	}
}

// The window answers that it has not heard the page is held. Go holds the
// truth: still held, the window is told the list again and the AI is asked to
// send the change again; stopped meanwhile, the refusal says the user stopped.
func TestApplyTheWindowNotHearingTheClaimIsToldAgain(t *testing.T) {
	root := lookSpace(t)
	told := 0
	claims := NewClaims(func([]string) { told++ })
	_ = claims.Take("Notes.md")
	before := told
	unheard := &applyPage{standIn: &standIn{root: root}, answer: func(applyArgs) applyAnswer { return applyAnswer{Unheld: true} }}
	_, err := applyEdit(t, unheard, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "Send the change again") || strings.Contains(err.Error(), "stopped") {
		t.Fatalf("still held: %v", err)
	}
	if told != before+1 {
		t.Fatalf("the window was told the list %d more times, want 1", told-before)
	}

	stopped := &applyPage{standIn: &standIn{root: root}, answer: func(applyArgs) applyAnswer {
		claims.Stop("Notes.md")
		return applyAnswer{Unheld: true}
	}}
	_, err = applyEdit(t, stopped, claims).apply(context.Background(), "Notes.md", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "The user stopped the AI on Notes.md") {
		t.Fatalf("stopped meanwhile: %v", err)
	}
}
