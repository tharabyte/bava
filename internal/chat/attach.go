package chat

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
)

// Limits on what an attachment sends.
const (
	maxFileBytes    = 256 << 10
	maxPictureBytes = 10 << 20
	maxListed       = 500
)

// Picked is what the user chose through the system picker in this run of
// bava. Files and folders on disk are read only when they are in it; an
// attachment from an earlier run must be picked again.
type Picked struct {
	mu    sync.Mutex
	paths map[string]bool
}

// NewPicked holds nothing.
func NewPicked() *Picked { return &Picked{paths: map[string]bool{}} }

// Add notes a path the user picked.
func (p *Picked) Add(path string) {
	p.mu.Lock()
	p.paths[filepath.Clean(path)] = true
	p.mu.Unlock()
}

// Has says whether the user picked path in this run.
func (p *Picked) Has(path string) bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paths[filepath.Clean(path)]
}

// onDisk says whether an attachment is a folder, file or picture on disk.
func onDisk(a Attachment) bool {
	return a.Kind == "folder" || a.Kind == "file" || a.Kind == "picture"
}

// NeedsPicking is the folders and files a chat attached that this run of
// bava may not read until they are picked again.
func NeedsPicking(recs []Record, picked *Picked) []string {
	var out []string
	for _, r := range recs {
		for _, a := range r.Attach {
			if onDisk(a) && !picked.Has(a.Path) && !slices.Contains(out, a.Path) {
				out = append(out, a.Path)
			}
		}
	}
	return out
}

// PickAgainError: something attached was picked in an earlier run of bava
// and must be picked again before it can be read.
type PickAgainError struct{ Name string }

func (e *PickAgainError) Error() string { return "pick " + e.Name + " again" }

// UnsentError: an attached picture cannot go with the message, being too
// large to send or gone or unreadable.
type UnsentError struct {
	Name     string
	TooLarge bool
}

func (e *UnsentError) Error() string {
	if e.TooLarge {
		return e.Name + " is too large to send"
	}
	return e.Name + " cannot be read"
}

// errTooLarge: a picture over the size a message carries.
var errTooLarge = errors.New("too large")

// Draft is the message as the window sends it.
type Draft struct {
	Text string `json:"text"`
	// Open is the page on screen, which goes with the message; empty when
	// none is.
	Open   string       `json:"open"`
	Attach []Attachment `json:"attach"`
}

// Prepared is a message ready to send: what goes with it, the tools its
// folders and files need, and notes for the chat.
type Prepared struct {
	Outgoing Outgoing
	Extra    []agent.Tool
	Notes    []Event
}

// Prepare reads what goes with d: the open page and any other page through
// the Look tools, the selection, a picture unless the model can't see, and
// the attached folders and files, this message's and earlier ones', as
// tools.
func Prepare(ctx context.Context, look []agent.Tool, d Draft, earlier []Attachment, picked *Picked, sees, modelName string) (Prepared, error) {
	p := Prepared{Outgoing: Outgoing{Text: d.Text, Page: d.Open}}
	attach := d.Attach
	if d.Open != "" && !slices.ContainsFunc(attach, func(a Attachment) bool { return a.Kind == "page" && a.Path == d.Open }) {
		attach = append([]Attachment{{Kind: "page", Path: d.Open}}, attach...)
	}
	for _, a := range attach {
		switch a.Kind {
		case "page":
			if a.Name == "" {
				a.Name = strings.TrimSuffix(path.Base(filepath.ToSlash(a.Path)), ".md")
			}
			text, err := callLook(ctx, look, "read_page", map[string]any{"path": a.Path})
			if err != nil {
				text = err.Error()
			}
			p.Outgoing.Parts = append(p.Outgoing.Parts, provider.Part{Type: provider.PartText, Text: fmt.Sprintf("Attached page %s:\n%s", a.Path, text)})
		case "selection":
			text, err := callLook(ctx, look, "read_selection", map[string]any{})
			if err != nil {
				text = err.Error()
			}
			a.Text = text
			p.Outgoing.Parts = append(p.Outgoing.Parts, provider.Part{Type: provider.PartText, Text: "The user's selection:\n" + text})
		case "picture":
			if sees == "no" {
				p.Notes = append(p.Notes, Event{Kind: "note", Note: NotePictureLeftOut, Args: []string{a.Name, modelName}})
				break
			}
			if !picked.Has(a.Path) {
				return p, &PickAgainError{Name: a.Name}
			}
			url, err := dataURL(a.Path)
			if err != nil {
				return p, &UnsentError{Name: a.Name, TooLarge: errors.Is(err, errTooLarge)}
			}
			p.Outgoing.Parts = append(p.Outgoing.Parts, provider.Part{Type: provider.PartImage, URL: url, MediaType: mediaType(a.Path)})
		case "folder", "file":
			if !picked.Has(a.Path) {
				return p, &PickAgainError{Name: a.Name}
			}
		}
		p.Outgoing.Attach = append(p.Outgoing.Attach, a)
	}
	p.Extra = AttachedTools(append(append([]Attachment(nil), earlier...), p.Outgoing.Attach...), picked)
	return p, nil
}

func callLook(ctx context.Context, look []agent.Tool, name string, args map[string]any) (string, error) {
	raw, _ := json.Marshal(args)
	for _, t := range look {
		if t.Def.Name != name {
			continue
		}
		res, err := t.Handle(ctx, &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name, Arguments: raw}})
		if err != nil {
			return "", err
		}
		if res.IsError {
			return "", errors.New(textOf(res))
		}
		return textOf(res), nil
	}
	return "", fmt.Errorf("%s is not available", name)
}

func mediaType(p string) string {
	if t := mime.TypeByExtension(strings.ToLower(filepath.Ext(p))); strings.HasPrefix(t, "image/") {
		return t
	}
	return "image/png"
}

func dataURL(p string) (string, error) {
	info, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	if info.Size() > maxPictureBytes {
		return "", fmt.Errorf("%s is over 10 MB: %w", filepath.Base(p), errTooLarge)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return "data:" + mediaType(p) + ";base64," + base64.StdEncoding.EncodeToString(raw), nil
}

// reach is an attached folder or file, by the name the model uses for it.
type reach struct {
	name, path string
	folder     bool
}

// AttachedTools are the two Look tools for the folders and files attached
// to a chat and picked in this run: nothing attached, none.
func AttachedTools(attach []Attachment, picked *Picked) []agent.Tool {
	var reaches []reach
	names := map[string]bool{}
	for _, a := range attach {
		if (a.Kind != "folder" && a.Kind != "file") || !picked.Has(a.Path) {
			continue
		}
		name := filepath.Base(a.Path)
		for n := 2; names[name]; n++ {
			name = fmt.Sprintf("%s-%d", filepath.Base(a.Path), n)
		}
		if slices.ContainsFunc(reaches, func(r reach) bool { return r.path == filepath.Clean(a.Path) }) {
			continue
		}
		names[name] = true
		reaches = append(reaches, reach{name: name, path: filepath.Clean(a.Path), folder: a.Kind == "folder"})
	}
	if len(reaches) == 0 {
		return nil
	}
	var listing strings.Builder
	for _, r := range reaches {
		kind := "file"
		if r.folder {
			kind = "folder"
		}
		fmt.Fprintf(&listing, " %s (%s)", r.name, kind)
	}
	pathSchema := map[string]any{"type": "object", "properties": map[string]any{
		"path": map[string]any{"type": "string", "description": "A path starting with an attached folder's or file's name, such as orders-service/src."},
	}, "required": []string{"path"}}
	return []agent.Tool{
		tool("list_attached_folder", "Lists a folder the user attached to this chat, or a folder inside it. Attached:"+listing.String(), pathSchema,
			func(p string) (string, error) { return list(reaches, p) }),
		tool("read_attached_file", "Reads a text file the user attached to this chat, or one inside a folder they attached. Attached:"+listing.String(), pathSchema,
			func(p string) (string, error) { return read(reaches, p) }),
	}
}

func tool(name, description string, schema map[string]any, run func(string) (string, error)) agent.Tool {
	return agent.Tool{
		Def: &mcp.Tool{Name: name, Description: description, InputSchema: schema},
		Handle: func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var in struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(req.Params.Arguments, &in)
			text, err := run(in.Path)
			if err != nil {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil
		},
	}
}

// resolve finds p inside an attached folder or file: never outside it, by
// .. or by a link.
func resolve(reaches []reach, p string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(p, `\`, "/"))
	if clean == "." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "../") || clean == ".." {
		return "", fmt.Errorf("%s is not inside anything attached to this chat", p)
	}
	head, rest, _ := strings.Cut(clean, "/")
	for _, r := range reaches {
		if r.name != head {
			continue
		}
		if !r.folder && rest != "" {
			break
		}
		full := filepath.Join(r.path, filepath.FromSlash(rest))
		real, err := filepath.EvalSymlinks(full)
		if err != nil {
			return "", fmt.Errorf("%s cannot be read", p)
		}
		base, err := filepath.EvalSymlinks(r.path)
		if err != nil {
			return "", fmt.Errorf("%s cannot be read", p)
		}
		if real != base && !strings.HasPrefix(real, base+string(filepath.Separator)) {
			return "", fmt.Errorf("%s leads outside what was attached", p)
		}
		return real, nil
	}
	return "", fmt.Errorf("%s is not inside anything attached to this chat", p)
}

func list(reaches []reach, p string) (string, error) {
	dir, err := resolve(reaches, p)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("%s is not a folder", p)
	}
	var b strings.Builder
	for i, e := range entries {
		if i == maxListed {
			fmt.Fprintf(&b, "... and %d more\n", len(entries)-maxListed)
			break
		}
		if e.IsDir() {
			fmt.Fprintf(&b, "%s/\n", e.Name())
		} else {
			fmt.Fprintf(&b, "%s\n", e.Name())
		}
	}
	return b.String(), nil
}

func read(reaches []reach, p string) (string, error) {
	file, err := resolve(reaches, p)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(file)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("%s is not a file", p)
	}
	if info.Size() > maxFileBytes {
		return "", fmt.Errorf("%s is over 256 KB; read something smaller", p)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("%s cannot be read", p)
	}
	if bytes.IndexByte(raw, 0) >= 0 {
		return "", fmt.Errorf("%s is not a text file", p)
	}
	return string(raw), nil
}

// LookText runs a Look tool for bava's own use, such as the outline the
// model reads first; a refusal reads as nothing.
func LookText(ctx context.Context, look []agent.Tool, name string, args map[string]any) string {
	text, err := callLook(ctx, look, name, args)
	if err != nil {
		return ""
	}
	return text
}
