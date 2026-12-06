package app_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/app"
	"github.com/tharabyte/bava/internal/render"
)

// Compile failures must reach the frontend as data on a successful call.
func TestServiceReturnsDiagnosticsWithoutError(t *testing.T) {
	svc := app.NewRenderService()
	res, err := svc.Render(context.Background(), "broken: {", render.Options{})
	if err != nil {
		t.Fatalf("service returned a transport error for a compile failure: %v", err)
	}
	if len(res.Errors) == 0 {
		t.Error("service returned no diagnostics for source that does not compile")
	}
}

func TestServiceRendersValidSource(t *testing.T) {
	svc := app.NewRenderService()
	res, err := svc.Render(context.Background(), "a -> b", render.Options{})
	if err != nil {
		t.Fatalf("service returned error: %v", err)
	}
	if res.SVG == "" {
		t.Error("service returned empty SVG for valid source")
	}
}

// A render the page no longer wants stops when its call is cancelled, rather
// than running on to the end, and ends without an error: the runtime reports
// an error that comes back after a cancel as an unhandled one, which shows the
// user the unexpected-error dialog.
func TestRenderStopsWhenCancelled(t *testing.T) {
	var source strings.Builder
	for i := range 300 {
		fmt.Fprintf(&source, "n%d -> n%d\n", i%150, (i*7+3)%150)
	}
	ctx, cancel := context.WithCancel(context.Background())
	type ended struct {
		result render.Result
		err    error
	}
	done := make(chan ended, 1)
	go func() {
		result, err := app.NewRenderService().Render(ctx, source.String(), render.Options{})
		done <- ended{result, err}
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatalf("a cancelled render returned %v, want no error", got.err)
		}
		if got.result.SVG != "" || len(got.result.Errors) != 0 {
			t.Fatalf("a cancelled render returned a diagram or diagnostics: %d bytes, %d errors", len(got.result.SVG), len(got.result.Errors))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the render ran on for 5 s after it was cancelled")
	}
}
