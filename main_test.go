package main

// In package main to reach appOptions, the options the app runs with.

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/app"
	"github.com/tharabyte/bava/internal/logs"
	"github.com/tharabyte/bava/internal/testutil"
)

// On macOS [NSApp terminate:] exits the process once Wails' cleanup has run,
// so wailsApp.Run never returns and nothing after it runs. The session must
// close from PostShutdown, the last step of that cleanup, or every quit is
// reported as a crash at the next launch.
func TestPostShutdownClosesTheSession(t *testing.T) {
	dir := t.TempDir()
	session, err := logs.Start(logs.Options{Dir: dir, Now: time.Date(2026, 9, 17, 10, 0, 0, 0, time.UTC), PID: 42})
	if err != nil {
		t.Fatal(err)
	}
	// PostShutdown closes it; this closes it if the test stops first, as
	// Windows cannot delete an open file. Close is idempotent.
	t.Cleanup(func() { _ = session.Close() })

	options := appOptions(session, nil, func(app.AppError) {}, app.NewOpenedFolders(), app.NewQuitGuard(nil, func(app.AppError) {}, func() {}, func() {}))
	if options.PostShutdown == nil {
		t.Fatal("PostShutdown is not set")
	}
	options.PostShutdown()

	markers, _ := filepath.Glob(filepath.Join(dir, "*.running"))
	if len(markers) != 0 {
		t.Errorf("session marker left after shutdown: %v", markers)
	}
	body, err := os.ReadFile(session.Path())
	if err != nil {
		t.Fatalf("session log missing: %v", err)
	}
	if n := strings.Count(string(body), "session end"); n != 1 {
		t.Errorf("session end logged %d times, want 1", n)
	}

	// What the user sees: the next launch does not report a crash.
	next, err := logs.Start(logs.Options{Dir: dir, Now: time.Date(2026, 9, 17, 10, 1, 0, 0, time.UTC), PID: 43})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = next.Close() })
	if next.Previous.Unexpected {
		t.Error("a quit through PostShutdown was reported as unexpected at the next launch")
	}
}

// The page is shown images and videos through the app's own asset server:
// the file route must sit in front of it.
func TestTheFileRouteIsInstalled(t *testing.T) {
	root := t.TempDir()
	testutil.WriteTree(t, root, map[string]string{"a.png": "png"})
	folders := app.NewOpenedFolders()
	folders.Allow(root)
	session, err := logs.Start(logs.Options{Dir: t.TempDir(), Now: time.Date(2026, 9, 29, 10, 0, 0, 0, time.UTC), PID: 42})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	options := appOptions(session, nil, func(app.AppError) {}, folders, app.NewQuitGuard(nil, func(app.AppError) {}, func() {}, func() {}))
	if options.Assets.Middleware == nil {
		t.Fatal("no file route")
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	rec := httptest.NewRecorder()
	query := url.Values{"root": {root}, "path": {"a.png"}}
	options.Assets.Middleware(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/bava-file/?"+query.Encode(), nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "png" {
		t.Errorf("served %d %q", rec.Code, rec.Body.String())
	}
}

// Quit and closing the window both pass through the guard, so unsaved work is
// never lost to them.
func TestAppOptionsGuardQuit(t *testing.T) {
	session, err := logs.Start(logs.Options{Dir: t.TempDir(), Now: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), PID: 42})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	options := appOptions(session, nil, func(app.AppError) {}, app.NewOpenedFolders(), app.NewQuitGuard(nil, func(app.AppError) {}, func() {}, func() {}))
	if options.ShouldQuit == nil {
		t.Fatal("ShouldQuit is not set")
	}
}
