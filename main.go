// Command bava is the bava desktop app: a local-only canvas and document
// editor. It opens the session log, binds the Go services the window calls,
// builds the native menu and serves the embedded frontend in one window.
package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/tharabyte/bava/internal/access"
	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/app"
	"github.com/tharabyte/bava/internal/chat"
	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/logs"
	"github.com/tharabyte/bava/internal/pdfprint"
	"github.com/tharabyte/bava/internal/secrets"
	"github.com/tharabyte/bava/internal/space"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main creates the application, registers its services, and opens the window.
// The native surface stays thin on purpose: the render pipeline, file I/O and
// logging live in internal/, everything else in the frontend.
// recentLogLines is how many of the log's last lines a failed walk reports.
const recentLogLines = 40

func main() {
	// Inside the Mac sandbox, temporary files belong in its container,
	// whatever the launcher passed down. Before anything makes one.
	tempErr := access.UseContainerTemp()
	// Logging starts first, so everything after it (including Wails' own
	// errors, which a release build would otherwise discard) is kept.
	// It never fails: without a usable folder the session simply records nothing.
	session := app.StartLogging()
	// bava's own packages log through slog's default logger, so it must be
	// the session's too.
	slog.SetDefault(session.Logger)
	if tempErr != nil {
		slog.Warn("the sandbox's temporary folder could not be used")
	}

	// Set once the application exists. Wails may call these closures from its
	// own goroutines during New, so the pointer is atomic and checked.
	var current atomic.Pointer[application.App]
	emit := func(e app.AppError) {
		if a := current.Load(); a != nil {
			a.Event.Emit(app.AppErrorEvent, e)
		}
	}
	space.OnSetAside(func(root, name string) {
		if a := current.Load(); a != nil {
			a.Event.Emit(app.SpaceFileSetAsideEvent, app.SpaceFileSetAside{Root: root, Name: name})
		}
	})

	logService := app.NewLogService(app.LogServiceOptions{
		Session:   session,
		OSVersion: func() string { return osVersion(current.Load()) },
		OpenFolder: func(path string) error {
			a := current.Load()
			if a == nil {
				return errors.New("the application is not running yet")
			}
			return a.Env.OpenFileManager(path, false)
		},
		SaveVerbose: app.SaveVerbosePreference,
	})

	// The folders the user opened this session: the page is shown images and
	// videos from these alone.
	folders := app.NewOpenedFolders()
	// The import, zip or PDF under way that the page can stop.
	runs := app.NewRuns()
	// What the user allowed bava to reach, kept for a sandbox.
	grants := openGrants()
	menus := app.NewMenuService()
	// The agent plug's questions to the page: what only the page knows.
	asker := agent.NewAsker(func(a agent.Ask) bool {
		w := current.Load()
		if w == nil || len(w.Window.GetAll()) == 0 {
			return false
		}
		w.Event.Emit(agent.AskEvent, a)
		return true
	}, agent.AskTimeout)
	// The pages the AI holds, read-only for the user; the window shows them.
	var claims *agent.Claims
	claims = agent.NewClaims(func([]string) {
		if w := current.Load(); w != nil {
			w.Event.Emit(app.AgentClaimsEvent, claims.List())
		}
	})
	// The plug a user's own agent connects to, off until AI settings turn it on.
	plug := agent.NewPlug(agent.PlugOptions{
		Safe:   secrets.System(),
		Look:   agent.LookTools(asker),
		Edit:   agent.EditTools(asker, claims),
		Claims: claims,
		Step: func(step agent.Step) {
			if w := current.Load(); w != nil {
				w.Event.Emit(app.AgentStepEvent, step)
			}
		},
		Changed: func(status agent.Status) {
			// With no agent left, every page it held is the user's again.
			if status.Connected == 0 {
				claims.ReleaseHolder(agent.Agent)
			}
			if w := current.Load(); w != nil {
				w.Event.Emit(app.AgentStatusEvent, status)
			}
		},
	})
	// A chat with a model on this computer: the agent's menu, its own claims.
	chatsDir, err := chat.ChatsDir()
	if err != nil {
		chatsDir = ""
	}
	// Online models' keys: the password safe, never a file.
	keys := app.NewKeys(secrets.System())
	chats := app.NewChatService(app.ChatServiceOptions{
		Keys:   keys,
		Look:   agent.LookTools(asker),
		Edit:   agent.EditTools(asker, claims),
		Claims: claims,
		Store:  chat.Store{Dir: chatsDir},
		Emit: func(e chat.Event) {
			if w := current.Load(); w != nil {
				w.Event.Emit(app.ChatEvent, e)
			}
		},
		Choose:    app.ChooseForChat,
		Logger:    session.Logger,
		EmitError: emit,
	})
	// Only a -tags e2e build has a driver and answers pickers itself.
	driver, answers := smokeRun(current.Load, func() { _ = session.Close() }, func() []string {
		lines, _ := session.Tail(recentLogLines)
		return lines
	}, func() (string, string) {
		status := plug.Status()
		return status.Address, status.Code
	})
	// Quitting or closing with work unsaved asks the page first.
	quitGuard := app.NewQuitGuard(session.Logger, emit, func() {
		if a := current.Load(); a != nil {
			a.Event.Emit(app.QuitEvent, nil)
		}
	}, func() {
		if a := current.Load(); a != nil {
			a.Quit()
		}
	})
	services := []application.Service{
		application.NewService(app.NewRenderService()),
		application.NewService(app.NewQuitService(quitGuard)),
		application.NewService(app.NewFileService(app.FileServiceOptions{
			Folders:        folders,
			ClipboardImage: app.ReadClipboardImage,
			ChooseFiles:    answers.chooseFiles,
			ChooseSave:     answers.chooseSave,
			Access:         grants,
			SettingsSaved:  app.ChatSettingsHook(chats),
		})),
		application.NewService(app.NewSpaceService(app.SpaceServiceOptions{
			Reveal: func(path string, selectFile bool) error {
				a := current.Load()
				if a == nil {
					return errors.New("the application is not running yet")
				}
				return a.Env.OpenFileManager(path, selectFile)
			},
			ChooseFolder: answers.chooseFolder,
			Folders:      folders,
			Access:       grants,
			Progress: func(p app.Progress) {
				if a := current.Load(); a != nil {
					a.Event.Emit(app.ProgressEvent, p)
				}
			},
			Runs: runs,
		})),
		application.NewService(app.NewExportService(app.ExportServiceOptions{
			Folders: folders,
			Fonts:   appFiles(),
			Print: func(html string, setup pdfprint.PageSetup, out string) error {
				return pdfprint.Print(html, setup, out, application.InvokeSync)
			},
			Failed: answers.pdfFailed,
			Runs:   runs,
		})),
		application.NewService(app.NewIconService(app.IconServiceOptions{
			Dir:         config.IconsDir,
			ChooseFiles: answers.chooseFiles,
			Reveal: func(path string) error {
				a := current.Load()
				if a == nil {
					return errors.New("the application is not running yet")
				}
				return a.Env.OpenFileManager(path, false)
			},
			Access: grants,
		})),
		application.NewService(menus),
		application.NewService(logService),
		application.NewService(app.NewAgentService(app.AgentServiceOptions{Asker: asker, Plug: plug, Claims: claims})),
		application.NewService(app.NewModelServiceWith(app.ModelServiceOptions{Keys: keys})),
		application.NewService(chats),
	}
	if answers.chooseFolder != nil {
		services = append(services, driver)
	}
	wailsApp := application.New(appOptions(session, services, emit, folders, quitGuard))
	current.Store(wailsApp)

	// After application.New: native role items need the application.
	if err := app.InstallMenu(wailsApp, menus, runtime.GOOS); err != nil {
		fail(session, "install menu", err)
	}

	window := wailsApp.Window.NewWithOptions(app.MainWindowOptions())
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		ctx := event.Context()
		app.AllowDropped(grants, ctx.DroppedFiles())
		wailsApp.Event.Emit(app.FilesDroppedEvent, app.DroppedFiles(ctx.DroppedFiles(), ctx.DropTargetDetails()))
	})
	// A hook, so a refused close stops before Wails' own listeners, which
	// would destroy the window, and before the one below.
	window.RegisterHook(events.Common.WindowClosing, quitGuard.Closing)
	// A question in flight is answered at once: no page is left to answer.
	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		asker.WindowClosed()
	})
	// macOS only: Wails does not surface the equivalent on Windows or Linux. See ContentProcessDied.
	window.OnWindowEvent(events.Mac.WebViewWebContentProcessDidTerminate, func(*application.WindowEvent) {
		app.ContentProcessDied(logService, window.Reload)
	})

	// Blocks until the application exits, where it returns at all. Required,
	// not a backstop: on Windows, closing the last window posts WM_QUIT and
	// skips Wails' cleanup, so PostShutdown never runs and this is the only
	// close. Where PostShutdown already closed the session, it is a no-op.
	if err := wailsApp.Run(); err != nil {
		fail(session, "run", err)
	}
	session.Close()
}

// pickers answer the folder and media pickers in a smoke run; nil fields
// show the native ones.
type pickers struct {
	chooseFolder func(title string) (string, error)
	chooseFiles  func(kind string) ([]string, error)
	chooseSave   func(suggestedName string) (string, error)
	// pdfFailed shows the end-to-end run why a PDF failed.
	pdfFailed func(error)
}

// openGrants opens the grants kept beside the settings. One that cannot be
// read starts empty: the user is asked for folders again, nothing worse.
func openGrants() *access.Store {
	path := ""
	if settings, err := config.Path(); err == nil {
		path = filepath.Join(filepath.Dir(settings), "access.json")
	}
	grants, err := access.Open(path, access.ForSystem())
	if err != nil {
		slog.Warn("access grants unreadable; starting empty")
	}
	return grants
}

// appFiles are the frontend's built files, as the app serves them: the
// fonts are at fonts/.
func appFiles() fs.FS {
	files, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		return nil
	}
	return files
}

// appOptions is the application's configuration.
//
// The session closes in PostShutdown as well as after Run returns: on macOS
// [NSApp terminate:] exits the process once Wails' cleanup finishes, so Run
// never returns there. PostShutdown is the last step of that cleanup, after
// services shut down, so their last log lines are kept. OnShutdown would be
// too early: it runs before services stop. (On Windows the last-window
// close skips cleanup; see main.)
func appOptions(session *logs.Session, services []application.Service, emit func(app.AppError), folders *app.OpenedFolders, quit *app.QuitGuard) application.Options {
	return application.Options{
		// Wails builds the native role labels from this: "Hide bava", "Quit bava".
		Name:        "bava",
		Description: "Local-only diagrams and docs",
		// Not the session logger itself: Wails logs every bound call's
		// arguments at debug level, which is document content. This one stays
		// at warn and keeps attribute names without values.
		Logger: session.WailsLogger(),
		// Wails' default exits the process on a panic; bava logs and carries on
		// wherever that is safe (see PanicHandlerWithExit).
		PanicHandler: app.PanicHandler(session.Logger, emit),
		Services:     services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			// Images and videos from the folders the user opened.
			Middleware: app.FileRoute(folders),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		PostShutdown: func() { session.Close() },
		// Unsaved work is settled by the page before bava quits.
		ShouldQuit: quit.ShouldQuit,
	}
}

// fail records a fatal startup error where the user can find it, then exits.
// The session is deliberately not closed: the next launch should report that
// this one ended unexpectedly.
func fail(session *logs.Session, stage string, err error) {
	session.Logger.Error("fatal", "stage", stage, "err", err)
	fmt.Fprintf(os.Stderr, "bava: %s: %v\n", stage, err)
	os.Exit(1)
}

func osVersion(wailsApp *application.App) string {
	if wailsApp == nil {
		return "unknown"
	}
	if info := wailsApp.Env.Info().OSInfo; info != nil {
		return info.Name + " " + info.Version
	}
	return "unknown"
}
