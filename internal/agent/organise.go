package agent

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/tharabyte/bava/internal/space"
)

// askOrganise: a folder made, a page or folder renamed, moved or moved to
// Trash. The window does it with the Files tree's own code, link repair
// included, and answers what it did; it refuses a locked page, or a folder
// holding one.
const askOrganise = "organise"

// The organise operations.
const (
	opFolder = "folder"
	opRename = "rename"
	opMove   = "move"
	opTrash  = "trash"
	// opSkipped tells the window of a page Go refused, for the summary;
	// nothing is done. Name says why: skipHeld or skipStopped.
	opSkipped = "skipped"
)

// Why a page was skipped.
const (
	skipHeld    = "held"
	skipStopped = "stopped"
)

type organiseArgs struct {
	Op     string `json:"op"`
	Path   string `json:"path"`
	Name   string `json:"name"`
	Folder string `json:"folder"`
	// Holder is who asked, so the change lands in their summary.
	Holder string `json:"holder"`
}

type organiseAnswer struct {
	// Path is where the page or folder is now (in Trash, where it was).
	Path string `json:"path"`
	// Repaired is how many links to it were repaired.
	Repaired int `json:"repaired"`
	// Skipped is pages whose links could not be repaired, with why.
	Skipped []string `json:"skipped"`
	// Missing is pages with a link to it that now leads nowhere.
	Missing []string `json:"missing"`
	Locked  bool     `json:"locked"`
}

type renameIn struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

type moveIn struct {
	Path   string `json:"path"`
	Folder string `json:"folder"`
}

// OrganiseTools make folders and rename, move and move to Trash pages and
// folders; with the change tools, on the menu only while editing is
// allowed. None empties Trash or deletes anything for good.
func OrganiseTools(page asking, claims *Claims) []Tool {
	o := edit{look: look{page: page}, claims: claims}
	pathProp := stringProperty("The page's or folder's path in the Space, as list_pages gives it.")
	return []Tool{
		textTool("create_folder", "Makes a folder in the Space (in another folder, or at the top when none is named). A name already taken is numbered, as bava numbers the user's.",
			object(map[string]any{
				"folder": stringProperty("The folder to make it in; empty for the top."),
				"name":   stringProperty("The new folder's name."),
			}, "name"),
			o.createFolder),
		textTool("rename", "Renames a page or folder. Every link to it is repaired, as when the user renames it. A locked page, or one another AI is editing, is refused.",
			object(map[string]any{"path": pathProp, "name": stringProperty("The new name, without .md.")}, "path", "name"),
			o.rename),
		textTool("move", "Moves a page or folder into another folder (empty for the top). Every link to it is repaired. A locked page, or one another AI is editing, is refused.",
			object(map[string]any{"path": pathProp, "folder": stringProperty("The folder to move it into; empty for the top.")}, "path", "folder"),
			o.move),
		textTool("move_to_trash", "Moves a page or folder to the Space's Trash, where the user can restore it. Nothing is deleted for good. A locked page, or one another AI is editing, is refused.",
			object(map[string]any{"path": pathProp}, "path"),
			o.trash),
	}
}

// entry is a page or folder of the Space, as the Space allows it.
func (o edit) entry(ctx context.Context, p string) (space.Space, string, error) {
	s, _, err := o.space(ctx)
	if err != nil {
		return space.Space{}, "", err
	}
	clean := path.Clean(strings.ReplaceAll(strings.TrimSpace(p), `\`, "/"))
	if clean == "." || clean == "" || strings.HasPrefix(clean, "..") || strings.HasPrefix(clean, "/") {
		return s, "", refuse("%s is outside the Space.", p)
	}
	for _, part := range strings.Split(clean, "/") {
		if strings.HasPrefix(part, ".") {
			return s, "", refuse("%s is not a page or folder of the Space.", p)
		}
	}
	abs, err := s.Abs(clean)
	if err != nil {
		return s, "", refuse("%s is outside the Space.", p)
	}
	for _, part := range space.LongNames(s.Root, clean) {
		if strings.HasPrefix(part, ".") {
			return s, "", refuse("%s is not a page or folder of the Space.", p)
		}
	}
	if _, err := os.Stat(abs); err != nil {
		return s, "", refuse("There is no page or folder %s.", p)
	}
	return s, spelt(s, clean), nil
}

// folderOf checks a folder to move into: the top, or one that exists.
func (o edit) folderOf(s space.Space, folder string) (string, error) {
	f := strings.Trim(path.Clean("/"+strings.ReplaceAll(folder, `\`, "/")), "/")
	if strings.HasPrefix(path.Clean(folder), "..") {
		return "", refuse("%s is outside the Space.", folder)
	}
	if f != "" {
		if _, err := s.List(f); err != nil {
			return "", refuse("There is no folder %s.", folder)
		}
		f = spelt(s, f)
	}
	return f, nil
}

// free refuses a page, or a folder holding one, that another holder edits
// or the user stopped.
func (o edit) free(ctx context.Context, p string) error {
	if page := o.claims.StoppedUnder(p); page != "" {
		o.skipped(ctx, page, skipStopped)
		return refuse("The user stopped the AI on %s. Leave it.", page)
	}
	holder := HolderOf(ctx)
	for _, c := range o.claims.List() {
		if c.Holder != holder && (c.Page == p || strings.HasPrefix(c.Page, p+"/")) {
			o.skipped(ctx, c.Page, skipHeld)
			return refuse("%s is being edited by %s. Leave it until it is released.", c.Page, heldBy(c.Holder))
		}
	}
	return nil
}

// skipped tells the window a page was refused, so the summary lists it;
// the refusal stands whether or not the window hears.
// The refusal does not wait on it: a window busy moving pages would hold it.
func (o edit) skipped(ctx context.Context, page, why string) {
	args := organiseArgs{Op: opSkipped, Path: page, Name: why, Holder: HolderOf(ctx)}
	if t, ok := o.page.(telling); ok {
		t.Tell(askOrganise, args)
		return
	}
	_, _ = o.page.Ask(ctx, askOrganise, args)
}

// telling is a page that takes a notice without waiting for its answer.
type telling interface {
	Tell(kind string, args any)
}

func (o edit) organise(ctx context.Context, args organiseArgs) (organiseAnswer, error) {
	args.Holder = HolderOf(ctx)
	answer, err := ask[organiseAnswer](ctx, o.page, askOrganise, args)
	if err != nil {
		return answer, err
	}
	if answer.Locked {
		return answer, refuse("%s is locked, or holds a locked page. Ask the user to unlock it if they want it changed.", args.Path)
	}
	return answer, nil
}

func (o edit) rename(ctx context.Context, in renameIn) (string, error) {
	_, p, err := o.entry(ctx, in.Path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(strings.TrimSpace(in.Name), space.PageExt)
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", refuse("Give a new name, without a folder.")
	}
	if err := o.free(ctx, p); err != nil {
		return "", err
	}
	answer, err := o.organise(ctx, organiseArgs{Op: opRename, Path: p, Name: name})
	if err != nil {
		return "", err
	}
	o.claims.Follow(p, answer.Path)
	return fmt.Sprintf("Renamed %s to %s.%s", p, answer.Path, aftermath(answer)), nil
}

func (o edit) move(ctx context.Context, in moveIn) (string, error) {
	s, p, err := o.entry(ctx, in.Path)
	if err != nil {
		return "", err
	}
	folder, err := o.folderOf(s, in.Folder)
	if err != nil {
		return "", err
	}
	if folder == p || strings.HasPrefix(folder, p+"/") {
		return "", refuse("A folder cannot move into itself.")
	}
	if err := o.free(ctx, p); err != nil {
		return "", err
	}
	answer, err := o.organise(ctx, organiseArgs{Op: opMove, Path: p, Folder: folder})
	if err != nil {
		return "", err
	}
	o.claims.Follow(p, answer.Path)
	return fmt.Sprintf("Moved %s to %s.%s", p, answer.Path, aftermath(answer)), nil
}

func (o edit) trash(ctx context.Context, in pathIn) (string, error) {
	_, p, err := o.entry(ctx, in.Path)
	if err != nil {
		return "", err
	}
	if err := o.free(ctx, p); err != nil {
		return "", err
	}
	answer, err := o.organise(ctx, organiseArgs{Op: opTrash, Path: p})
	if err != nil {
		return "", err
	}
	o.claims.ReleaseUnder(HolderOf(ctx), p)
	return fmt.Sprintf("Moved %s to Trash; the user can restore it from there.%s", p, aftermath(answer)), nil
}

func (o edit) createFolder(ctx context.Context, in createIn) (string, error) {
	s, _, err := o.space(ctx)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return "", refuse("Give the folder a name.")
	}
	folder, err := o.folderOf(s, in.Folder)
	if err != nil {
		return "", err
	}
	answer, err := o.organise(ctx, organiseArgs{Op: opFolder, Folder: folder, Name: name})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Made the folder %s.", answer.Path), nil
}

// aftermath is what a rename or move did to other pages, in words.
func aftermath(a organiseAnswer) string {
	var b strings.Builder
	switch a.Repaired {
	case 0:
	case 1:
		b.WriteString(" 1 link repaired.")
	default:
		fmt.Fprintf(&b, " %d links repaired.", a.Repaired)
	}
	if len(a.Skipped) > 0 {
		fmt.Fprintf(&b, " Links not repaired in: %s.", strings.Join(a.Skipped, "; "))
	}
	if len(a.Missing) > 0 {
		fmt.Fprintf(&b, " A link now leads nowhere in: %s.", strings.Join(a.Missing, ", "))
	}
	return b.String()
}
