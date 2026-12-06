// Package render is the one path from D2 source to a rendered diagram.
//
// It owns parse, layout, render and text measurement. There is deliberately a
// single entry point: a second render path (for previews, exports or
// thumbnails) would drift from this one and produce output that differs from
// what the user saw.
package render

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"

	"github.com/d2lang/d2/d2lib"
	"github.com/d2lang/d2/d2parser"
	"github.com/d2lang/d2/d2renderers/d2svg"
	d2log "github.com/d2lang/d2/lib/log"
	"github.com/d2lang/d2/lib/textmeasure"

	"github.com/tharabyte/bava/internal/layout"
)

// Options selects how a diagram is rendered. It is an options struct rather
// than a widening parameter list because every field here crosses the IPC
// boundary, and adding one must not change the binding's signature.
type Options struct {
	// Engine names the layout algorithm. Empty selects layout.DefaultEngine.
	Engine string `json:"engine"`
	// Direction is the diagram's top-level direction: "down", "right", "up"
	// or "left", or empty for none. It applies only when the source sets no
	// direction of its own: the code the user wrote wins. TALA ignores it.
	Direction string `json:"direction,omitempty"`
	// Theme carries the diagram colours. Nil renders D2's own defaults, which
	// is what every golden committed before theming was added expects.
	Theme *Theme `json:"theme,omitempty"`
}

// Diagnostic is one compiler complaint about the source.
type Diagnostic struct {
	Message string `json:"message"`
	From    int    `json:"from"`
	To      int    `json:"to"`
	Line    int    `json:"line"`
}

// Result is the whole response to a render request.
type Result struct {
	// SVG is the rendered diagram, with no XML declaration so it can be
	// injected directly into the DOM node the canvas owns. Empty when the
	// source did not compile.
	SVG string `json:"svg"`
	// Errors carries compile diagnostics. A failed compile is an expected
	// state, not a failed call: the caller keeps the last good diagram on
	// screen and shows these.
	Errors []Diagnostic `json:"errors"`
	// Layout is the geometry the canvas builds shapes from. Empty when the
	// source did not compile.
	Layout Layout `json:"layout"`
}

// ErrCancelled: the render was stopped by its caller before it finished.
var ErrCancelled = errors.New("render cancelled")

// Render compiles, lays out and renders source.
//
// A returned error means the request itself was malformed: an unknown engine,
// a ruler that would not initialise. Problems with the diagram text come back
// in Result.Errors with the call succeeding.
func Render(ctx context.Context, source string, opts Options) (Result, error) {
	engine, err := layout.Resolve(opts.Engine)
	if err != nil {
		return Result{}, err
	}

	ruler, err := textmeasure.NewRuler()
	if err != nil {
		return Result{}, fmt.Errorf("create text ruler: %w", err)
	}

	// d2lib.Compile pulls a logger from the context and dumps a full stack
	// trace to stderr when there is not one. Library code does not write to
	// stderr, so the default discards.
	ctx = d2log.With(ctx, discardLogger())

	renderOpts := &d2svg.RenderOpts{
		NoXMLTag:    boolPtr(true),
		OmitVersion: boolPtr(true),
	}

	if opts.Theme != nil {
		if err := opts.Theme.validate(); err != nil {
			return Result{}, err
		}
		renderOpts.ThemeOverrides = opts.Theme.overrides()
	}

	source, err = withDirection(source, opts.Direction)
	if err != nil {
		return Result{}, err
	}

	engineName := engine.Name
	diagram, graph, err := d2lib.Compile(ctx, source, &d2lib.CompileOptions{
		// Positions must be counted the way the consumer counts.
		// D2 reports UTF-8 byte offsets by default; JavaScript (and so
		// CodeMirror) indexes strings in UTF-16 code units. Without this, a
		// single non-ASCII label shifts every diagnostic and every jump-to-
		// source by the number of extra bytes ahead of it.
		UTF16Pos:       true,
		Ruler:          ruler,
		Layout:         &engineName,
		LayoutResolver: layout.Resolver(),
		// FS stays nil, which refuses every import with a diagnostic: the
		// source comes from typing or an agent, and an unrooted FS over its
		// paths would let a diagram read anywhere on disk.
	}, renderOpts)
	if ctx.Err() != nil {
		// Whatever came back was cut short: never a diagnostic to show.
		return Result{}, ErrCancelled
	}
	if err != nil {
		if diags := diagnostics(err); len(diags) > 0 {
			// The diagram did not compile. That is an expected state, not a
			// failed call: the caller keeps the last good SVG on screen.
			return Result{Errors: diags, Layout: layoutOf(nil, nil)}, nil
		}
		return Result{}, fmt.Errorf("compile: %w", err)
	}

	svg, err := d2svg.Render(diagram, renderOpts)
	if err != nil {
		return Result{}, fmt.Errorf("render svg: %w", err)
	}

	return Result{SVG: string(svg), Layout: layoutOf(diagram, graph)}, nil
}

// positionPrefix matches the "3:9: " that D2 prepends to its messages. The
// position is carried structurally in Diagnostic, so repeating it in the text
// is noise next to a marked line.
var positionPrefix = regexp.MustCompile(`^\d+:\d+: `)

// diagnostics flattens a D2 compile failure into displayable diagnostics.
// Returns nil if err is not a compile failure, which means the caller should
// treat it as a real error.
func diagnostics(err error) []Diagnostic {
	var parseErr *d2parser.ParseError
	if !errors.As(err, &parseErr) {
		return nil
	}
	diags := make([]Diagnostic, 0, len(parseErr.Errors))
	for _, e := range parseErr.Errors {
		from, to := e.Range.Start.Byte, e.Range.End.Byte
		if to < from {
			to = from
		}
		diags = append(diags, Diagnostic{
			Message: positionPrefix.ReplaceAllString(e.Message, ""),
			// UTF-16 code units, because UTF16Pos is set on the compile.
			From: from,
			To:   to,
			// D2 counts lines from zero; editors count from one. Convert here,
			// once, so nothing downstream repeats or doubles it.
			Line: e.Range.Start.Line + 1,
		})
	}
	return diags
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func boolPtr(b bool) *bool { return &b }

// directions are the values Options.Direction accepts, as D2 spells them.
var directions = map[string]bool{"down": true, "right": true, "up": true, "left": true}

// withDirection returns source with a top-level `direction` appended when one
// is asked for and the source sets none. Appended, never prepended: every
// line the user wrote keeps its number, so diagnostics still point at it. A
// source that does not parse is returned unchanged; its compile reports why.
// The source is parsed here and again by the compile: a cost paid once per
// debounced render, not per keystroke.
func withDirection(source, direction string) (string, error) {
	if direction == "" {
		return source, nil
	}
	if !directions[direction] {
		return "", fmt.Errorf("unknown direction %q", direction)
	}
	root, err := d2parser.Parse("", strings.NewReader(source), nil)
	if err != nil || root == nil {
		return source, nil
	}
	for _, node := range root.Nodes {
		key := node.MapKey
		if key == nil || key.Key == nil || len(key.Edges) > 0 || len(key.Key.Path) != 1 {
			continue
		}
		// Only the unquoted word is the keyword: quoted, "direction" is the
		// name of a shape, and the option still applies.
		if name := key.Key.Path[0]; name.UnquotedString != nil && name.ScalarString() == "direction" {
			return source, nil
		}
	}
	if !strings.HasSuffix(source, "\n") && source != "" {
		source += "\n"
	}
	return source + "direction: " + direction + "\n", nil
}
