// Package app is the native surface the frontend can call.
//
// It stays deliberately thin: file I/O, window management, and the D2
// pipeline. Everything else lives in the frontend. Every bound method is API
// that must survive a Wails upgrade, so the surface is kept small on
// purpose.
package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/tharabyte/bava/internal/render"
)

// RenderService is the one render surface. Resist adding a second: a preview,
// export or thumbnail renderer would drift from this one and produce output
// that differs from what the user saw.
type RenderService struct{}

// NewRenderService constructs the service registered with the application.
func NewRenderService() *RenderService { return &RenderService{} }

// Render compiles D2 source and returns the SVG, any diagnostics, and the
// layout the canvas builds shapes and arrows from.
//
// A returned error means the request was malformed. Source that does not
// compile is not an error: it comes back in Result.Errors, and the frontend
// keeps the last good diagram on screen.
//
// ctx is the call's own: the page cancels a render it no longer wants (a
// newer edit, the editor closed, the page left), and the render stops. It
// then ends with an empty result and no error: nobody reads it, and the
// runtime reports an error arriving after a cancel as an unhandled one.
func (s *RenderService) Render(ctx context.Context, source string, opts render.Options) (render.Result, error) {
	started := time.Now()
	result, err := render.Render(ctx, source, opts)
	// Sizes and timings only: never the source, the SVG or a diagnostic's
	// message, which quotes the source.
	slog.Debug("render",
		"engine", opts.Engine,
		"sourceBytes", len(source),
		"diagnostics", len(result.Errors),
		"shapes", len(result.Layout.Shapes),
		"failed", err != nil,
		"duration", time.Since(started),
	)
	if errors.Is(err, render.ErrCancelled) {
		return render.Result{}, nil
	}
	return result, err
}
