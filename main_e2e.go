//go:build e2e

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/tharabyte/bava/internal/chat"
	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/e2e"
	"github.com/tharabyte/bava/internal/logs"
)

// smokeRun is the smoke test build's extra wiring: the driver's service, and
// folder pickers answered from the scenario. BAVA_E2E_SCENARIO names the
// scenario, BAVA_E2E_OUT where screenshots go, BAVA_E2E_SCRATCH the folder
// the scenario may make Spaces in, and the only folder a "file" step may read.
func smokeRun(_ func() *application.App, closeSession func(), recentLog func() []string, agentPlug func() (string, string)) (application.Service, pickers) {
	// The run starts in the repository, whose test files a scenario may pick.
	// An AppImage runs from its own folder, so the step that starts one names
	// the repository.
	repo := os.Getenv("BAVA_E2E_REPO")
	if repo == "" {
		repo, _ = os.Getwd()
	}
	out, scratch := os.Getenv("BAVA_E2E_OUT"), os.Getenv("BAVA_E2E_SCRATCH")
	path := os.Getenv("BAVA_E2E_SCENARIO")
	if path == "" {
		stop("no walk named", errors.New("BAVA_E2E_SCENARIO is not set"))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		stop("scenario", err)
	}
	vars := map[string]string{"SCRATCH": scratch, "REPO": repo}
	scenario, err := e2e.Parse(data, vars)
	if err != nil {
		stop("scenario", err)
	}
	folders := e2e.NewFolderQueue(scenario.Folders)
	files := e2e.NewFileQueue(scenario.Files)
	saves := e2e.NewSaveQueue(scenario.Saves)
	service := e2e.NewService(e2e.Options{
		Scenario: scenario,
		Out:      out,
		Scratch:  scratch,
		Capture:  e2e.Capture,
		// Straight to exit with the run's code, the session closed first:
		// asking the app to quit ends the process with 0 on some platforms, so
		// a failed run would pass.
		Quit: e2e.QuitAfter(closeSession, os.Exit),
		// A "pdf" step prints through the system's webview, on the main thread.
		RunOnMain: application.InvokeSync,
		// An "agent" step connects to the plug as the user's agent would.
		Agent: agentPlug,
		// A "nokey" step searches bava's settings and chats for a key.
		StateDirs: func() []string {
			var dirs []string
			if d, err := config.Dir(); err == nil {
				dirs = append(dirs, d)
			}
			if d, err := chat.ChatsDir(); err == nil {
				dirs = append(dirs, d)
			}
			if d, err := logs.Dir(runtime.GOOS, logs.EnvFromOS()); err == nil {
				dirs = append(dirs, d)
			}
			return dirs
		},
		// What led up to a failure, for a run that keeps nothing else.
		RecentLog: recentLog,
	})
	pdfFailed := func(err error) {
		fmt.Fprintln(os.Stderr, "PDF failed:", err)
		slog.Error("e2e: PDF failed", "err", err)
	}
	return application.NewService(service), pickers{chooseFolder: folders.Next, chooseFiles: files.Next, chooseSave: saves.Next, pdfFailed: pdfFailed}
}

// stop ends a run that could not begin. The reason goes to the log as well
// as stderr.
func stop(stage string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", stage, err)
	slog.Error("e2e: run could not begin", "stage", stage, "err", err)
	os.Exit(2)
}
