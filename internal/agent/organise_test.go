package agent

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// organisePage answers an organise question as the window would: it moves
// what it is asked to, or refuses a locked page.
type organisePage struct {
	*standIn
	locked map[string]bool
	asked  []organiseArgs
}

func (p *organisePage) Ask(ctx context.Context, kind string, args any) (json.RawMessage, error) {
	if kind != askOrganise {
		return p.standIn.Ask(ctx, kind, args)
	}
	a := args.(organiseArgs)
	p.asked = append(p.asked, a)
	if p.locked[a.Path] {
		return json.Marshal(organiseAnswer{Locked: true})
	}
	switch a.Op {
	case opRename:
		dir := ""
		if i := strings.LastIndex(a.Path, "/"); i >= 0 {
			dir = a.Path[:i+1]
		}
		return json.Marshal(organiseAnswer{Path: dir + a.Name + ".md", Repaired: 2})
	case opMove:
		name := a.Path[strings.LastIndex(a.Path, "/")+1:]
		return json.Marshal(organiseAnswer{Path: strings.Trim(a.Folder+"/"+name, "/"), Repaired: 1, Missing: []string{"Old.md"}})
	case opTrash:
		return json.Marshal(organiseAnswer{Path: a.Path})
	case opFolder:
		return json.Marshal(organiseAnswer{Path: strings.Trim(a.Folder+"/"+a.Name, "/")})
	}
	return json.Marshal(organiseAnswer{})
}

func organiser(t *testing.T) (*organisePage, *Claims, func(name string, args map[string]any) (string, error)) {
	t.Helper()
	page := &organisePage{standIn: &standIn{root: lookSpace(t)}, locked: map[string]bool{}}
	claims := NewClaims(nil)
	tools := OrganiseTools(page, claims)
	run := func(name string, args map[string]any) (string, error) {
		for _, tool := range tools {
			if tool.Def.Name != name {
				continue
			}
			raw, _ := json.Marshal(args)
			res, err := tool.Handle(context.Background(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name, Arguments: raw}})
			if err != nil {
				return "", err
			}
			out := res.Content[0].(*mcp.TextContent).Text
			if res.IsError {
				return "", refusal{out}
			}
			return out, nil
		}
		t.Fatalf("no tool %s", name)
		return "", nil
	}
	return page, claims, run
}

func TestOrganiseToolsOnlyWhileEditing(t *testing.T) {
	names := map[string]bool{}
	for _, tool := range EditTools(&standIn{}, NewClaims(nil)) {
		names[tool.Def.Name] = true
	}
	for _, want := range []string{"create_folder", "rename", "move", "move_to_trash"} {
		if !names[want] {
			t.Errorf("%s is not on the edit menu", want)
		}
	}
	for _, tool := range LookTools(&standIn{}) {
		if strings.Contains(tool.Def.Name, "move") || strings.Contains(tool.Def.Name, "rename") {
			t.Errorf("%s is on the reading menu", tool.Def.Name)
		}
	}
}

func TestNoToolEmptiesTrash(t *testing.T) {
	for _, tool := range append(LookTools(&standIn{}), EditTools(&standIn{}, NewClaims(nil))...) {
		if strings.Contains(tool.Def.Name, "empty") || strings.Contains(tool.Def.Name, "delete") {
			t.Fatalf("%s is on the menu", tool.Def.Name)
		}
	}
}

func TestRenameAsksTheWindowAndAnswersWhatItDid(t *testing.T) {
	page, _, run := organiser(t)
	got, err := run("rename", map[string]any{"path": "Designs/Ingest.md", "name": "Intake"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.asked) != 1 || page.asked[0].Op != opRename || page.asked[0].Path != "Designs/Ingest.md" || page.asked[0].Name != "Intake" {
		t.Fatalf("asked %+v", page.asked)
	}
	if !strings.Contains(got, "Designs/Intake.md") || !strings.Contains(got, "2 links repaired") {
		t.Fatalf("answer %q", got)
	}
	got, _ = run("move", map[string]any{"path": "Notes.md", "folder": "Designs"})
	if !strings.Contains(got, "Designs/Notes.md") || !strings.Contains(got, "Old.md") {
		t.Fatalf("move answer %q", got)
	}
	got, _ = run("move_to_trash", map[string]any{"path": "Notes.md"})
	if !strings.Contains(got, "Trash") || !strings.Contains(got, "restore") {
		t.Fatalf("trash answer %q", got)
	}
	got, _ = run("create_folder", map[string]any{"folder": "", "name": "Archive"})
	if !strings.Contains(got, "Archive") {
		t.Fatalf("folder answer %q", got)
	}
}

func TestOrganiseRefusesWhatTheSpaceRefuses(t *testing.T) {
	page, _, run := organiser(t)
	for _, p := range []string{"../outside.md", ".hidden.md", "Missing.md"} {
		if _, err := run("rename", map[string]any{"path": p, "name": "x"}); err == nil {
			t.Errorf("renamed %q", p)
		}
	}
	if _, err := run("move", map[string]any{"path": "Notes.md", "folder": "Nowhere"}); err == nil {
		t.Error("moved into a folder that does not exist")
	}
	if len(page.asked) != 0 {
		t.Fatalf("the window was asked: %+v", page.asked)
	}
}

func TestOrganiseRefusesAPageAnotherHolds(t *testing.T) {
	page, claims, run := organiser(t)
	_ = claims.TakeFor("chat:1", "Notes.md")
	_, err := run("rename", map[string]any{"path": "Notes.md", "name": "x"})
	if err == nil || !strings.Contains(err.Error(), "being edited") {
		t.Fatalf("renamed a page a chat holds: %v", err)
	}
	_ = claims.TakeFor("chat:1", "Designs/Ingest.md")
	if _, err := run("move_to_trash", map[string]any{"path": "Designs"}); err == nil {
		t.Fatal("trashed a folder holding a page a chat holds")
	}
	if !onlySkipped(page.asked) {
		t.Fatalf("the window was asked to act: %+v", page.asked)
	}
}

func TestARefusalIsToldToTheSummary(t *testing.T) {
	page, claims, run := organiser(t)
	_ = claims.TakeFor("chat:1", "Notes.md")
	_ = claims.Take("Designs/Ingest.md")
	claims.Stop("Designs/Ingest.md")
	_, _ = run("rename", map[string]any{"path": "Notes.md", "name": "x"})
	_, _ = run("move", map[string]any{"path": "Designs", "folder": ""})
	want := []organiseArgs{
		{Op: opSkipped, Path: "Notes.md", Name: skipHeld, Holder: Agent},
		{Op: opSkipped, Path: "Designs/Ingest.md", Name: skipStopped, Holder: Agent},
	}
	if len(page.asked) != 2 || page.asked[0] != want[0] || page.asked[1] != want[1] {
		t.Fatalf("told %+v", page.asked)
	}
}

func TestLockedIsRefusedByTheWindow(t *testing.T) {
	page, _, run := organiser(t)
	page.locked["Notes.md"] = true
	if _, err := run("rename", map[string]any{"path": "Notes.md", "name": "x"}); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("renamed a locked page: %v", err)
	}
}

func TestClaimFollowsARename(t *testing.T) {
	_, claims, run := organiser(t)
	_ = claims.Take("Designs/Ingest.md")
	if _, err := run("rename", map[string]any{"path": "Designs/Ingest.md", "name": "Intake"}); err != nil {
		t.Fatal(err)
	}
	if err := claims.Check("Designs/Intake.md"); err != nil {
		t.Fatalf("the claim did not follow: %v %v", err, claims.Held())
	}
	if err := claims.Check("Designs/Ingest.md"); err == nil {
		t.Fatal("the old path is still held")
	}
}

func TestOrganiseRefusesAStoppedPage(t *testing.T) {
	page, claims, run := organiser(t)
	_ = claims.Take("Notes.md")
	claims.Stop("Notes.md")
	_ = claims.Take("Designs/Ingest.md") // the round goes on
	if _, err := run("rename", map[string]any{"path": "Notes.md", "name": "x"}); err == nil {
		t.Fatal("renamed a page the user stopped")
	}
	if _, err := run("move_to_trash", map[string]any{"path": "Notes.md"}); err == nil {
		t.Fatal("trashed a page the user stopped")
	}
	if !onlySkipped(page.asked) {
		t.Fatalf("the window was asked to act: %+v", page.asked)
	}
}

func TestAStopFollowsARename(t *testing.T) {
	claims := NewClaims(nil)
	_ = claims.Take("Other.md")
	claims.Stop("Plan.md")
	claims.Follow("Plan.md", "Plan 2.md")
	if err := claims.Take("Plan 2.md"); err == nil {
		t.Fatal("claimed a stopped page under its new name")
	}
}

func TestOrganiseWaitsLongerThanAQuestion(t *testing.T) {
	a := NewAsker(func(Ask) bool { return true }, time.Millisecond)
	if got := a.wait(askOrganise); got < time.Minute {
		t.Fatalf("organise waits %v", got)
	}
	if got := a.wait(askSpace); got != time.Millisecond {
		t.Fatalf("a question waits %v", got)
	}
}

func onlySkipped(asked []organiseArgs) bool {
	for _, a := range asked {
		if a.Op != opSkipped {
			return false
		}
	}
	return true
}

// A refusal waited for the window to answer its notice, up to two minutes
// when the window was busy moving pages. The notice needs no answer.
func TestARefusalAnswersAtOnceWhileTheWindowIsBusy(t *testing.T) {
	// The window answers where the Space is, and nothing else.
	root := lookSpace(t)
	var told []Ask
	var mu sync.Mutex
	var asker *Asker
	asker = NewAsker(func(a Ask) bool {
		if a.Kind == askSpace {
			go func() { raw, _ := json.Marshal(spaceAnswer{Root: root}); asker.Answer(a.ID, string(raw), "") }()
			return true
		}
		mu.Lock()
		told = append(told, a)
		mu.Unlock()
		return true
	}, time.Minute)
	claims := NewClaims(nil)
	_ = claims.TakeFor("chat:1", "Notes.md")
	var rename Tool
	for _, tool := range OrganiseTools(asker, claims) {
		if tool.Def.Name == "rename" {
			rename = tool
		}
	}
	raw, _ := json.Marshal(map[string]any{"path": "Notes.md", "name": "x"})
	done := make(chan struct{})
	go func() {
		_, _ = rename.Handle(context.Background(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "rename", Arguments: raw}})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the refusal waited for the window")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(told) != 1 || told[0].Args.(organiseArgs).Op != opSkipped {
		t.Fatalf("told %+v", told)
	}
	if asker.waitingCount() != 0 {
		t.Fatal("the notice is still waiting for an answer")
	}
}
