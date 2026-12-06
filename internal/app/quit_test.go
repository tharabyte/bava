package app_test

import (
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/tharabyte/bava/internal/app"
)

// guard returns a quit guard whose asks and quits are counted.
func guard() (*app.QuitGuard, *atomic.Int32, *atomic.Int32) {
	var asked, quit atomic.Int32
	g := app.NewQuitGuard(slog.New(slog.DiscardHandler), func(app.AppError) {}, func() { asked.Add(1) }, func() { quit.Add(1) })
	return g, &asked, &quit
}

// eventually waits briefly for a count the guard changes off the caller's thread.
func eventually(t *testing.T, n *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for n.Load() != want && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := n.Load(); got != want {
		t.Fatalf("count = %d, want %d", got, want)
	}
}

// With nothing unsaved, quitting and closing go ahead, and the page is not asked.
func TestQuitGoesAheadWithNothingUnsaved(t *testing.T) {
	g, asked, _ := guard()
	if !g.ShouldQuit() {
		t.Error("quit refused with nothing unsaved")
	}
	closing := application.NewWindowEvent()
	g.Closing(closing)
	if closing.IsCancelled() {
		t.Error("close refused with nothing unsaved")
	}
	// Any ask would run on a goroutine the app tracks: once all have
	// returned, none can come late.
	app.WaitForWork()
	if asked.Load() != 0 {
		t.Errorf("the page was asked %d times", asked.Load())
	}
}

// With unsaved work, quit is refused and the page asked to settle it. The
// refusal never waits on the page: on macOS it runs on the main thread.
func TestQuitRefusesAndAsksThePageWhenUnsaved(t *testing.T) {
	g, asked, _ := guard()
	g.SetUnsaved(true)
	if g.ShouldQuit() {
		t.Error("quit went ahead with unsaved work")
	}
	eventually(t, asked, 1)
}

// Closing the window is the only gate on Windows, where closing the last
// window ends the app without asking ShouldQuit.
func TestCloseIsCancelledWhenUnsaved(t *testing.T) {
	g, asked, _ := guard()
	g.SetUnsaved(true)
	closing := application.NewWindowEvent()
	g.Closing(closing)
	if !closing.IsCancelled() {
		t.Error("close went ahead with unsaved work")
	}
	eventually(t, asked, 1)
}

// Once the page has settled and says quit, both gates let everything through,
// Wails' own closing of the window on the way out included.
func TestQuitFromThePagePassesBothGates(t *testing.T) {
	g, asked, quit := guard()
	g.SetUnsaved(true)
	g.Quit()
	eventually(t, quit, 1)
	if !g.ShouldQuit() {
		t.Error("quit refused after the page said quit")
	}
	closing := application.NewWindowEvent()
	g.Closing(closing)
	if closing.IsCancelled() {
		t.Error("close refused after the page said quit")
	}
	if asked.Load() != 0 {
		t.Errorf("the page was asked %d times after it said quit", asked.Load())
	}
}

// Work saved again clears the gate.
func TestSavedWorkClearsTheGate(t *testing.T) {
	g, _, _ := guard()
	g.SetUnsaved(true)
	g.SetUnsaved(false)
	if !g.ShouldQuit() {
		t.Error("quit refused once the work was saved")
	}
}

// A page that cannot answer (hung, or its webview gone) must never keep bava
// open: quitting or closing again while it is asked goes ahead.
func TestASecondQuitWhileThePageIsAskedGoesAhead(t *testing.T) {
	g, asked, _ := guard()
	g.SetUnsaved(true)
	if g.ShouldQuit() {
		t.Fatal("the first quit went ahead with unsaved work")
	}
	eventually(t, asked, 1)
	closing := application.NewWindowEvent()
	g.Closing(closing)
	if closing.IsCancelled() {
		t.Error("closing again while the page was asked was refused")
	}
}

// Once the page has settled and stays open (Cancel, or a save that failed),
// the next quit asks again.
func TestStayingOpenAsksAgainNextTime(t *testing.T) {
	g, asked, _ := guard()
	g.SetUnsaved(true)
	g.ShouldQuit()
	g.Stay()
	if g.ShouldQuit() {
		t.Error("quit went ahead after the page stayed open")
	}
	eventually(t, asked, 2)
}
