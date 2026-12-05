package app

import (
	"log/slog"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// QuitEvent asks the page to settle unsaved work before bava quits: save it
// or ask about it, then call QuitService.Quit, or stay open if the user
// cancels.
const QuitEvent = "app:quit"

// QuitGuard keeps quitting and closing the window from losing unsaved work.
//
// It never waits on the page: ShouldQuit runs on the main thread on macOS,
// where blocking would hang the app. With work unsaved it refuses, and asks
// the page off that thread; the page settles the work and says quit, or
// stays open. Quitting again while the page is asked goes ahead, so a page
// that cannot answer never keeps bava open.
type QuitGuard struct {
	unsaved atomic.Bool
	allowed atomic.Bool
	asking  atomic.Bool
	logger  *slog.Logger
	emit    func(AppError)
	ask     func()
	quit    func()
}

// NewQuitGuard returns a guard that calls ask to send QuitEvent, and quit to
// end the application once the page has settled. Both run on goroutines
// started with Go, which logs a panic to logger and reports it through emit.
func NewQuitGuard(logger *slog.Logger, emit func(AppError), ask, quit func()) *QuitGuard {
	if logger == nil {
		logger = slog.Default()
	}
	return &QuitGuard{logger: logger, emit: emit, ask: ask, quit: quit}
}

// ShouldQuit is the application's quit gate (⌘Q, the menu, the Dock, logging
// out): it lets quitting go ahead when nothing is unsaved, the page has
// settled, or the page is already asked; and otherwise asks the page.
func (g *QuitGuard) ShouldQuit() bool {
	if g.allowed.Load() || !g.unsaved.Load() {
		return true
	}
	// Asked once already and quitting again: the user means it.
	if g.asking.Swap(true) {
		return true
	}
	Go(g.logger, g.emit, g.ask)
	return false
}

// Closing is the window's close gate, a hook that runs before Wails' own
// listeners. On Windows closing the last window ends the app without asking
// ShouldQuit, so this is the only gate there.
func (g *QuitGuard) Closing(event *application.WindowEvent) {
	if !g.ShouldQuit() {
		event.Cancel()
	}
}

// SetUnsaved records whether the page holds work not yet on disk. The page
// calls it whenever that changes.
func (g *QuitGuard) SetUnsaved(unsaved bool) {
	g.unsaved.Store(unsaved)
}

// Stay records that the page settled and bava stays open (the user
// cancelled, or a save failed): the next quit asks again.
func (g *QuitGuard) Stay() {
	g.asking.Store(false)
}

// Quit ends the application once the page has settled its work, or when the
// user quits a second time while the page is asking. Both gates let
// everything through from here on.
func (g *QuitGuard) Quit() {
	g.allowed.Store(true)
	Go(g.logger, g.emit, g.quit)
}

// QuitService is the page's side of the guard.
type QuitService struct {
	guard *QuitGuard
}

// NewQuitService binds the guard for the page.
func NewQuitService(guard *QuitGuard) *QuitService {
	return &QuitService{guard: guard}
}

// SetUnsaved tells bava whether the open page holds work not yet on disk.
func (s *QuitService) SetUnsaved(unsaved bool) {
	s.guard.SetUnsaved(unsaved)
}

// Stay tells bava the page settled QuitEvent by staying open: the user
// cancelled, or the save failed. The next quit asks again.
func (s *QuitService) Stay() {
	s.guard.Stay()
}

// Quit ends bava. The page calls it after settling unsaved work, in answer to
// QuitEvent.
func (s *QuitService) Quit() {
	s.guard.Quit()
}
