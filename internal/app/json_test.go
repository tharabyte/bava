package app_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/app"
	"github.com/tharabyte/bava/internal/chat"
	"github.com/tharabyte/bava/internal/export"
	"github.com/tharabyte/bava/internal/icons"
	"github.com/tharabyte/bava/internal/model"
	"github.com/tharabyte/bava/internal/pdfprint"
	"github.com/tharabyte/bava/internal/space"
	"github.com/tharabyte/bava/internal/testutil"
)

// The frontend reads these names, and sends some back. A Go field renamed
// without its json tag would compile, pass every other test, and break the
// frontend silently.
func TestServiceTypesKeepTheirJSONKeys(t *testing.T) {
	cases := []struct {
		name  string
		value any
		keys  []string
	}{
		{"OpenResult", app.OpenResult{}, []string{"canvasError", "error", "path", "scene", "source", "stamp"}},
		{"SaveResult", app.SaveResult{}, []string{"error", "path", "stamp"}},
		{"DialogResult", app.DialogResult{}, []string{"error", "path"}},
		{"PathsResult", app.PathsResult{}, []string{"error", "paths"}},
		{"FileDetailsResult", app.FileDetailsResult{}, []string{"error", "exists", "modified", "outside", "size"}},
		{"FilesDropped", app.FilesDropped{}, []string{"paths", "x", "y"}},
		{"Build", app.Build{}, []string{"os", "version"}},
		{"LogEntry", app.LogEntry{}, []string{"kind", "level", "source", "stack"}},
		{"Notice", app.Notice{}, []string{"kind", "session"}},
		{"AppError", app.AppError{}, []string{"id"}},
		{"SpaceInfo", app.SpaceInfo{}, []string{"code", "error", "name", "pageWidth", "root"}},
		{"SpaceList", app.SpaceList{}, []string{"code", "entries", "error"}},
		{"OpResult", app.OpResult{}, []string{"code", "error", "id", "missed", "name", "path", "root"}},
		{"SpaceIndex", app.SpaceIndex{}, []string{"code", "error", "folders", "pages"}},
		{"IndexPage", app.IndexPage{}, []string{"name", "path", "text", "unreadable"}},
		{"PageEdit", app.PageEdit{}, []string{"after", "before", "path"}},
		{"TrashList", app.TrashList{}, []string{"code", "error", "items", "size"}},
		{"Operation", app.Operation{}, []string{"attachment", "data", "edits", "folder", "id", "index", "kind", "name", "path", "replace", "source", "width"}},
		{"Problem", app.Problem{}, []string{"code", "error"}},
		{"CardDetails", app.CardDetails{}, []string{"description", "error", "icon", "image", "title"}},
		{"AttachmentList", app.AttachmentList{}, []string{"attachments", "error"}},
		{"TemplateList", app.TemplateList{}, []string{"code", "error", "templates"}},
		{"SpaceSearch", app.SpaceSearch{}, []string{"code", "error", "hits", "more"}},
		{"ZipPlanResult", app.ZipPlanResult{}, []string{"code", "error", "files"}},
		{"ImportPlanResult", app.ImportPlanResult{}, []string{"code", "error", "plan"}},
		{"ImportResult", app.ImportResult{}, []string{"code", "error", "result"}},
		{"OutsideFile", app.OutsideFile{}, []string{"file", "path", "picked"}},
		{"Progress", app.Progress{}, []string{"done", "task", "total"}},
		{"SpaceFileSetAside", app.SpaceFileSetAside{}, []string{"name", "root"}},
		{"space.ImportPlan", space.ImportPlan{}, []string{"bytes", "entries", "files", "into", "origins", "pages", "renames", "skipped", "templates"}},
		{"space.ImportEntry", space.ImportEntry{}, []string{"entry", "from", "kind", "origin", "size", "to"}},
		{"space.ImportOrigin", space.ImportOrigin{}, []string{"path", "root"}},
		{"space.ImportRename", space.ImportRename{}, []string{"from", "to"}},
		{"space.ImportResult", space.ImportResult{}, []string{"attached", "pages", "plan"}},
		{"space.ImportedPage", space.ImportedPage{}, []string{"from", "origin", "path"}},
		{"export.Request", export.Request{}, []string{"canvas", "dark", "document", "ink", "numbers", "paper", "setup"}},
		{"export.Page", export.Page{}, []string{"css", "html", "widthPx"}},
		{"export.Canvas", export.Canvas{}, []string{"height", "svg", "width"}},
		{"export.SpaceRequest", export.SpaceRequest{}, []string{"css", "dark", "entries", "ink", "numbers", "paper", "setup", "text", "title"}},
		{"export.SpaceEntry", export.SpaceEntry{}, []string{"canvas", "depth", "document", "folder", "path", "title"}},
		{"SpacePDFResult", app.SpacePDFResult{}, []string{"code", "error", "page"}},
		{"pdfprint.PageSetup", pdfprint.PageSetup{}, []string{"background", "heightMM", "landscape", "margins", "paper", "widthMM"}},
		{"pdfprint.Margins", pdfprint.Margins{}, []string{"bottom", "left", "right", "top"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.AssertJSONKeys(t, tc.value, tc.keys...)
		})
	}
}

// Filled, so a key left out when empty is pinned too: the window reads
// each of these.
func TestAIAndIconTypesKeepTheirJSONKeys(t *testing.T) {
	step := &agent.Step{ID: "s1", Tool: "read_page", State: "done", Subject: "Plan.md"}
	done := &chat.Done{Sent: 1, Received: 2, Prompt: 3, Stopped: true, StepLimit: true, Paused: true, Failed: "x", Released: []string{"a"}, Model: "m", Code: "c"}
	cases := []struct {
		name  string
		value any
		keys  []string
	}{
		{"CheckResult", app.CheckResult{Models: []string{"m"}, Rooms: map[string]int{"m": 1}, Problem: "p", Cause: "c"}, []string{"cause", "models", "problem", "rooms"}},
		{"OnlineAdded", app.OnlineAdded{ID: "m1", Kept: true, Problem: "p"}, []string{"id", "kept", "problem"}},
		{"IconsResult", app.IconsResult{Icons: []icons.Icon{{Name: "n"}}, Error: "e"}, []string{"error", "icons"}},
		{"AddResult", app.AddResult{Added: []string{"a"}, Problems: []string{"p"}, Error: "e"}, []string{"added", "error", "problems"}},
		{"icons.Icon", icons.Icon{Name: "n", SVG: "<svg/>", DarkSVG: "<svg/>"}, []string{"darkSvg", "name", "svg"}},
		{"agent.Status", agent.Status{On: true, Address: "a", Code: "c", CodeKept: true, OldCodeStays: true, Connected: 1, Editing: true, Problem: "p"}, []string{"address", "code", "codeKept", "connected", "editing", "oldCodeStays", "on", "problem"}},
		{"agent.Step", *step, []string{"id", "state", "subject", "tool"}},
		{"agent.Claim", agent.Claim{Page: "Plan.md", Holder: "agent"}, []string{"holder", "page"}},
		{"model.Service", model.Service{ID: "openai", Name: "OpenAI", Address: "a", Format: "f"}, []string{"address", "format", "id", "name"}},
		{"chat.Record", chat.Record{
			V: 1, Kind: "reply", At: time.Unix(0, 0).UTC(), Text: "t", Page: "Plan.md",
			Attach: []chat.Attachment{{Kind: "page", Name: "Plan"}}, Step: step, Note: "n",
			Args: []string{"a"}, Done: done, Messages: json.RawMessage(`[]`), Upto: 1,
		}, []string{"args", "at", "attach", "done", "kind", "messages", "note", "page", "step", "text", "upto", "v"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testutil.AssertJSONKeys(t, tc.value, tc.keys...)
		})
	}
}
