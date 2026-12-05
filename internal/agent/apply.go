package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/tharabyte/bava/internal/format"
	"github.com/tharabyte/bava/internal/space"
)

// askApply: the AI's changes to a page it holds. The open page applies them
// in its editor and scene; a page not on screen is changed by the page
// worker from the file sent with it, and its new file comes back for Go to
// save.
const askApply = "apply"

type applyArgs struct {
	Path string          `json:"path"`
	Edit json.RawMessage `json:"edit"`
	File *pageFile       `json:"file"`
	// Holder is whose change it is, so the window counts it in the right
	// summary.
	Holder string `json:"holder"`
}

type applyReport struct {
	Applied []string `json:"applied"`
	Refused []string `json:"refused"`
}

type applyAnswer struct {
	Text   string      `json:"text"`
	Report applyReport `json:"report"`
	Stale  bool        `json:"stale"`
	Locked bool        `json:"locked"`
	// Unheld: the window had not heard the page is held, so applied nothing.
	Unheld bool      `json:"unheld"`
	File   *pageFile `json:"file"`
}

// apply sends one tool call's changes to a page the AI holds and answers
// what was applied, what was refused and why, and the page as it now reads.
func (e edit) apply(ctx context.Context, p string, change json.RawMessage) (string, error) {
	at, err := e.pagePath(ctx, p)
	if err != nil {
		return "", err
	}
	holder := HolderOf(ctx)
	if err := claimRefusal(e.claims.CheckFor(holder, at.path), at.path); err != nil {
		return "", err
	}
	answer, err := ask[applyAnswer](ctx, e.page, askApply, applyArgs{Path: at.path, Edit: change, File: at.file, Holder: holder})
	if err != nil {
		return "", err
	}
	if answer.Unheld {
		// The window decides from the list it last heard; Go knows whether
		// the user stopped the AI or the list had not reached it yet.
		if err := claimRefusal(e.claims.CheckFor(holder, at.path), at.path); err != nil {
			return "", err
		}
		e.claims.tell()
		return "", refuse("bava's window had not yet heard that you hold %s, so nothing was applied. Send the change again.", at.path)
	}
	if answer.Locked {
		return "", refuse("%s is locked. Ask the user to unlock it if they want it changed.", at.path)
	}
	if answer.Stale {
		return "", refuse("%s changed since you read it, so nothing was applied. It reads now:\n\n%s", at.path, answer.Text)
	}
	if at.file != nil {
		// The user may have pressed Stop while the worker worked.
		if err := e.claims.CheckFor(holder, at.path); err != nil {
			return "", stoppedRefusal(at.path)
		}
		if answer.File == nil {
			return "", refuse("%s could not be changed.", at.path)
		}
		saved, err := save(at.space, at.path, at.source, *answer.File)
		if err != nil {
			return "", err
		}
		// The page as the next read gives it: Go writes the scene in its own
		// order, so the worker's reading from before the save has another
		// version.
		text, err := e.closedPageText(ctx, at.path, saved)
		if err != nil {
			// Saved all the same: say what was applied, never that it failed.
			text = fmt.Sprintf("%s was saved but could not be read back; read it with read_page before the next change.\n", at.path)
		}
		answer.Text = text
	}
	return reportText(answer), nil
}

// claimRefusal says why a page's claim does not let this holder change it,
// or nil when it does.
func claimRefusal(err error, path string) error {
	var held *HeldError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrStopped):
		return stoppedRefusal(path)
	case errors.As(err, &held):
		return heldRefusal(path, held)
	default:
		return refuse("Claim %s with claim_page before changing it.", path)
	}
}

// save writes a page not on screen as bava writes a page, only if it still
// reads as it did when the change began, and answers the text it wrote.
func save(s space.Space, path, before string, file pageFile) (string, error) {
	after, err := format.Write(format.File{Source: file.Source, Scene: file.Scene})
	if err != nil {
		return "", refuse("%s could not be written.", path)
	}
	if err := s.WriteIfUnchanged(path, before, after); err != nil {
		if errors.Is(err, space.ErrChanged) {
			return "", refuse("%s changed on disk while it was being changed, so nothing was saved. Read it again.", path)
		}
		return "", refuse("%s could not be saved.", path)
	}
	return after, nil
}

func reportText(answer applyAnswer) string {
	var b strings.Builder
	if len(answer.Report.Applied) > 0 {
		fmt.Fprintf(&b, "Applied: %s.\n", strings.Join(answer.Report.Applied, "; "))
	}
	if len(answer.Report.Refused) > 0 {
		fmt.Fprintf(&b, "Refused: %s.\n", strings.Join(answer.Report.Refused, "; "))
	}
	if b.Len() == 0 {
		b.WriteString("Nothing changed.\n")
	}
	b.WriteString("\n")
	b.WriteString(answer.Text)
	return b.String()
}
