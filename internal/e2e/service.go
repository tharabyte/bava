package e2e

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Options are what the service needs from its host: the scenario, where
// screenshots and the result go, the scratch folder a scenario may read back,
// how to take a screenshot, and how to quit.
type Options struct {
	Scenario Scenario
	Out      string
	Scratch  string
	Capture  func(path string) error
	Quit     func(code int)
	// RunOnMain runs a function on the app's main thread, for a "pdf" step's
	// printing.
	RunOnMain func(func())
	// RecentLog is the app's last log lines, written under a failed result
	// so a run that kept nothing else still says what led up to it.
	RecentLog func() []string
	// Agent is where the agent plug listens and its code, both empty while
	// agents are not allowed: an agent step connects as the user's agent.
	Agent func() (address, code string)
	// StateDirs are where Bava keeps its own state (settings, chats), for a
	// walk to check no key reached them.
	StateDirs func() []string
}

// Service is bound to the page in a -tags e2e build: the page's driver asks
// it for the scenario, for screenshots, and reports how the run ended.
type Service struct {
	options Options
	mu      sync.Mutex
	shots   int
	// version is the last page version an agent step was answered with.
	version string
	// agent is the walk's one connection to the plug, kept between steps as
	// the user's agent keeps it; agentAt is the address and code it used.
	agent   *mcp.ClientSession
	agentAt string
	// model is the stand-in model app a walk connects AI settings to.
	model net.Listener
}

// NewService is the service a -tags e2e build registers.
func NewService(options Options) *Service {
	return &Service{options: options}
}

// Scenario is the walk the page runs.
func (s *Service) Scenario() Scenario {
	return s.options.Scenario
}

var unsafeName = regexp.MustCompile(`[^a-z0-9]+`)

// Shot saves a screenshot of the screen, numbered in the order taken.
// Returns an error message, or "".
func (s *Service) Shot(name string) string {
	s.mu.Lock()
	s.shots++
	n := s.shots
	s.mu.Unlock()
	slug := unsafeName.ReplaceAllString(strings.ToLower(name), "-")
	path := filepath.Join(s.options.Out, fmt.Sprintf("%s-%02d-%s.png", s.options.Scenario.Name, n, slug))
	if err := s.options.Capture(path); err != nil {
		return fmt.Sprintf("shot %q: %v", name, err)
	}
	return ""
}

// FileText is a file's text as a "file" step reads it, or why it could not be.
type FileText struct {
	Text  string `json:"text"`
	Error string `json:"error"`
}

// ReadFile reads a file in the scratch folder, by its path there: what the
// app saved, for a scenario to check. Nothing outside the folder is read,
// through a link or otherwise.
func (s *Service) ReadFile(path string) FileText {
	if s.options.Scratch == "" {
		return FileText{Error: "read " + path + ": no scratch folder"}
	}
	root, err := os.OpenRoot(s.options.Scratch)
	if err != nil {
		return FileText{Error: fmt.Sprintf("read %s: %v", path, err)}
	}
	defer root.Close()
	data, err := root.ReadFile(filepath.FromSlash(path))
	if err != nil {
		return FileText{Error: fmt.Sprintf("read %s: %v", path, err)}
	}
	return FileText{Text: string(data)}
}

// Done records how the run ended, PASS or FAIL with the reason, and quits
// with a matching exit code. An empty failure means it passed.
func (s *Service) Done(failure string) {
	result, code := "PASS\n", 0
	if failure != "" {
		result, code = "FAIL "+failure+"\n", 1
		// Under the first line, which a runner reads PASS or FAIL from.
		if s.options.RecentLog != nil {
			if lines := s.options.RecentLog(); len(lines) > 0 {
				result += "the log before it:\n  " + strings.Join(lines, "\n  ") + "\n"
			}
		}
	}
	path := filepath.Join(s.options.Out, s.options.Scenario.Name+"-result.txt")
	if err := os.WriteFile(path, []byte(result), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: %v\n", err)
		code = 1
	}
	fmt.Print(result)
	s.options.Quit(code)
}

// QuitAfter is how a walk ends: the log session closed, then the process
// exits with the walk's code. A session left open reads as a crash to the
// next walk's launch, whose notice would cover the window, depending only on
// whether the old process had gone by then.
func QuitAfter(closeSession func(), exit func(code int)) func(code int) {
	return func(code int) {
		closeSession()
		exit(code)
	}
}
