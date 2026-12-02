package chat

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, tools []agent.Tool, name string, args map[string]any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	for _, tool := range ModelTools(tools, nil, false, "chat:1") {
		if tool.Name == name {
			return tool.Execute(context.Background(), raw)
		}
	}
	t.Fatalf("no tool %s", name)
	return "", nil
}

func TestAttachedFolderToolsSeeOnlyIt(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "orders-service")
	write(t, filepath.Join(folder, "src", "refund.go"), "package orders // reverses the charge")
	write(t, filepath.Join(root, "secret.txt"), "not yours")
	_ = os.Symlink(filepath.Join(root, "secret.txt"), filepath.Join(folder, "link.txt"))

	picked := NewPicked()
	picked.Add(folder)
	tools := AttachedTools([]Attachment{{Kind: "folder", Name: "orders-service", Path: folder}}, picked)

	list, err := run(t, tools, "list_attached_folder", map[string]any{"path": "orders-service"})
	if err != nil || !strings.Contains(list, "src/") {
		t.Fatalf("list %q %v", list, err)
	}
	got, err := run(t, tools, "read_attached_file", map[string]any{"path": "orders-service/src/refund.go"})
	if err != nil || !strings.Contains(got, "reverses the charge") {
		t.Fatalf("read %q %v", got, err)
	}
	for _, p := range []string{"orders-service/../secret.txt", "secret.txt", "orders-service/link.txt", "/etc/hosts", "other/x"} {
		if out, err := run(t, tools, "read_attached_file", map[string]any{"path": p}); err == nil {
			t.Errorf("read %q: %q", p, out)
		}
	}
}

func TestFolderToolsOnlyWhileAttached(t *testing.T) {
	if tools := AttachedTools(nil, NewPicked()); len(tools) != 0 {
		t.Fatalf("tools with nothing attached: %d", len(tools))
	}
	// Attached in an earlier run of bava and not picked again: not reachable.
	if tools := AttachedTools([]Attachment{{Kind: "folder", Name: "x", Path: t.TempDir()}}, NewPicked()); len(tools) != 0 {
		t.Fatalf("tools for a folder not picked this run: %d", len(tools))
	}
}

func TestAfterRestartAttachmentNeedsPicking(t *testing.T) {
	dir := t.TempDir()
	recs := []Record{{Kind: KindUser, Attach: []Attachment{
		{Kind: "folder", Name: "a", Path: dir},
		{Kind: "page", Name: "Notes", Path: "Notes.md"},
	}}}
	picked := NewPicked()
	if got := NeedsPicking(recs, picked); len(got) != 1 || got[0] != dir {
		t.Fatalf("needs picking %v", got)
	}
	picked.Add(dir)
	if got := NeedsPicking(recs, picked); len(got) != 0 {
		t.Fatalf("after picking again %v", got)
	}
}

// pages answers read_page and read_selection as the window would.
func pages() []agent.Tool {
	return []agent.Tool{echo("read_page", false), echo("read_selection", false)}
}

func TestOpenPageAttachedWhenSent(t *testing.T) {
	p, err := Prepare(context.Background(), pages(), Draft{Text: "Summarise this", Open: "Designs/Payments.md"}, nil, NewPicked(), "unknown", "m")
	if err != nil {
		t.Fatal(err)
	}
	if p.Outgoing.Page != "Designs/Payments.md" {
		t.Fatalf("page %q", p.Outgoing.Page)
	}
	if len(p.Outgoing.Parts) != 1 || !strings.Contains(p.Outgoing.Parts[0].Text, `read_page {"path":"Designs/Payments.md"}`) {
		t.Fatalf("parts %+v", p.Outgoing.Parts)
	}
	if len(p.Outgoing.Attach) != 1 || p.Outgoing.Attach[0].Kind != "page" || p.Outgoing.Attach[0].Name != "Payments" {
		t.Fatalf("attach %+v", p.Outgoing.Attach)
	}
}

func TestNoPageOpenAttachesNothing(t *testing.T) {
	p, _ := Prepare(context.Background(), pages(), Draft{Text: "Hello"}, nil, NewPicked(), "unknown", "m")
	if len(p.Outgoing.Parts) != 0 || len(p.Outgoing.Attach) != 0 {
		t.Fatalf("%+v", p.Outgoing)
	}
}

func TestSelectionGoesWithTheMessage(t *testing.T) {
	d := Draft{Text: "Explain", Attach: []Attachment{{Kind: "selection", Name: "3 shapes"}}}
	p, _ := Prepare(context.Background(), pages(), d, nil, NewPicked(), "unknown", "m")
	if len(p.Outgoing.Parts) != 1 || !strings.Contains(p.Outgoing.Parts[0].Text, "read_selection") {
		t.Fatalf("parts %+v", p.Outgoing.Parts)
	}
	if p.Outgoing.Attach[0].Text == "" {
		t.Fatal("the selection as sent is not kept")
	}
}

func picture(t *testing.T) string {
	path := filepath.Join(t.TempDir(), "whiteboard.png")
	write(t, path, "\x89PNG\r\n\x1a\nfake")
	return path
}

func TestPictureLeftOutWhenTheModelCantSee(t *testing.T) {
	path := picture(t)
	picked := NewPicked()
	picked.Add(path)
	d := Draft{Text: "Draw this", Attach: []Attachment{{Kind: "picture", Name: "whiteboard.png", Path: path}}}
	p, err := Prepare(context.Background(), pages(), d, nil, picked, "no", "qwen3:8b")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range p.Outgoing.Parts {
		if part.Type == provider.PartImage {
			t.Fatal("a picture went to a model that can't see")
		}
	}
	if len(p.Notes) != 1 || p.Notes[0].Note != NotePictureLeftOut || p.Notes[0].Args[0] != "whiteboard.png" || p.Notes[0].Args[1] != "qwen3:8b" {
		t.Fatalf("notes %+v", p.Notes)
	}
}

func TestPictureSentWhenSightUnknown(t *testing.T) {
	path := picture(t)
	picked := NewPicked()
	picked.Add(path)
	d := Draft{Text: "Draw this", Attach: []Attachment{{Kind: "picture", Name: "whiteboard.png", Path: path}}}
	for _, sees := range []string{"unknown", "yes"} {
		p, err := Prepare(context.Background(), pages(), d, nil, picked, sees, "m")
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Outgoing.Parts) != 1 || p.Outgoing.Parts[0].Type != provider.PartImage ||
			!strings.HasPrefix(p.Outgoing.Parts[0].URL, "data:image/png;base64,") || len(p.Notes) != 0 {
			t.Fatalf("%s: %+v %+v", sees, p.Outgoing.Parts, p.Notes)
		}
	}
}

func TestFileAndFolderGiveTheirTools(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.txt")
	write(t, file, "a note")
	picked := NewPicked()
	picked.Add(dir)
	picked.Add(file)
	d := Draft{Text: "Look", Attach: []Attachment{{Kind: "folder", Name: "repo", Path: dir}, {Kind: "file", Name: "notes.txt", Path: file}}}
	p, err := Prepare(context.Background(), pages(), d, nil, picked, "unknown", "m")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Extra) != 2 {
		t.Fatalf("extra tools %d", len(p.Extra))
	}
	if got, err := run(t, p.Extra, "read_attached_file", map[string]any{"path": "notes.txt"}); err != nil || got != "a note" {
		t.Fatalf("attached file %q %v", got, err)
	}
}
