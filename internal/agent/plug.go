package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tharabyte/bava/internal/secrets"
)

// Step states, one per tool call as the agent view shows it.
const (
	StepRunning = "running"
	StepDone    = "done"
	StepFailed  = "failed"
	// StepUnavailable: the agent named a tool not on bava's menu.
	StepUnavailable = "unavailable"
)

// What can keep the plug from opening, as the settings say it.
const (
	// ProblemPortInUse: another program holds the port the settings name.
	ProblemPortInUse = "portInUse"
	// ProblemStart: the port could not be opened for another reason.
	ProblemStart = "start"
)

// editingOff answers a call to a tool that changes pages while editing is off.
const editingOff = "Editing pages is turned off in bava. Ask the user to turn on Allow the AI to edit pages in AI settings."

// Step is one tool call, as the agent view lists it. Subject is the page
// or words the call was about.
type Step struct {
	ID      string `json:"id"`
	Tool    string `json:"tool"`
	State   string `json:"state"`
	Subject string `json:"subject"`
}

// Status is the plug as AI settings and the agent view show it.
type Status struct {
	On      bool   `json:"on"`
	Address string `json:"address"`
	Code    string `json:"code"`
	// CodeKept is false when the password safe does not hold the code, as
	// there is none or it stayed locked: the code then lasts until bava quits.
	CodeKept bool `json:"codeKept"`
	// OldCodeStays: a new code was made, and the password safe did not take it
	// in place of the one it holds, which works again after a restart.
	OldCodeStays bool   `json:"oldCodeStays"`
	Connected    int    `json:"connected"`
	Editing      bool   `json:"editing"`
	Problem      string `json:"problem"`
}

// PlugOptions are the plug's tools and who hears from it.
type PlugOptions struct {
	Safe secrets.Safe
	// Look reads; Edit changes pages and is on the menu only while editing
	// is allowed.
	Look, Edit []Tool
	// Step hears each tool call start and end; nil hears nothing.
	Step func(Step)
	// Changed hears the status change (an agent connecting or going).
	Changed func(Status)
	// Claims are given back the agent's pages once no agent is connected:
	// nothing else would end them.
	Claims *Claims
}

// Plug runs the server as AI settings say: on or off, on which port, with
// or without the tools that change pages.
type Plug struct {
	opts   PlugOptions
	server *Server
	// configuring puts each Configure in turn: two at once each started a
	// listener, and only one was ever closed.
	configuring sync.Mutex

	mu       sync.Mutex
	on       bool
	port     int
	idle     time.Duration
	editing  bool
	code     string
	kept     bool
	oldStays bool
	// unread: the safe may hold a code, and did not give it. Read again the
	// next time the plug is turned on.
	unread   bool
	problem  string
	edits    map[string]bool
	nextCall uint64
}

// NewPlug is a plug, off until Configure turns it on.
func NewPlug(opts PlugOptions) *Plug {
	p := &Plug{opts: opts, server: NewServer(), edits: map[string]bool{}}
	for _, t := range opts.Edit {
		p.edits[t.Def.Name] = true
	}
	p.server.Guard(p.guard)
	p.server.OnSessions(func() {
		if p.opts.Claims != nil && p.server.Connected() == 0 {
			p.opts.Claims.ReleaseHolder(Agent)
		}
		if p.opts.Changed != nil {
			p.opts.Changed(p.Status())
		}
	})
	return p
}

// Configure turns the plug on or off, on port, offering the tools that
// change pages only when editing, and letting an agent go after idle without
// a call (zero: never). A new port or idle time re-opens the plug, dropping
// the agents connected; they connect again on their next call.
func (p *Plug) Configure(allow bool, port int, editing bool, idle time.Duration) Status {
	p.configuring.Lock()
	defer p.configuring.Unlock()
	p.mu.Lock()
	wasOn, oldPort, oldIdle := p.on, p.port, p.idle
	had, code, kept, unread := p.code, p.code, p.kept, p.unread
	p.editing = editing
	p.mu.Unlock()
	p.server.SetTools(p.menu(editing))

	if !allow {
		_ = p.server.Stop()
		p.mu.Lock()
		p.on, p.problem = false, ""
		if p.kept || p.unread {
			p.code = ""
		}
		p.mu.Unlock()
		return p.Status()
	}
	if wasOn && oldPort == port && oldIdle == idle {
		return p.Status()
	}
	// On another port the code stays the one agents have: read again, a safe
	// that stayed locked would ask the user again, and give another.
	if code == "" {
		var err error
		code, err = LoadCode(p.opts.Safe)
		kept, unread = err == nil, code == "" || errors.Is(err, secrets.ErrLocked)
		if code == "" {
			// The safe could not be read: a code for this run only, rather than
			// no plug at all.
			if code, err = randomCode(); err != nil {
				p.mu.Lock()
				p.on, p.problem = false, ProblemStart
				p.mu.Unlock()
				return p.Status()
			}
		}
	}
	startErr := p.server.Start(port, code, idle)
	p.mu.Lock()
	p.port, p.idle = port, idle
	// A new code made while the old port was closing stands.
	made := p.code != had
	if !made {
		p.code, p.kept, p.unread = code, kept, unread
	}
	latest := p.code
	p.on, p.problem = startErr == nil, ""
	if errors.Is(startErr, ErrPortInUse) {
		p.problem = ProblemPortInUse
	} else if startErr != nil {
		p.problem = ProblemStart
	}
	p.mu.Unlock()
	if made {
		p.server.SetCode(latest)
	}
	return p.Status()
}

// NewCode makes a fresh connection code; agents using the old one are
// dropped and must connect again with the new one, also when the safe does
// not take it.
func (p *Plug) NewCode() Status {
	code, err := NewCode(p.opts.Safe)
	if code == "" {
		return p.Status()
	}
	p.mu.Lock()
	on := p.on
	// The safe did not take it, and holds the one before: it was kept there,
	// or was said to stay already, or the safe is there and may hold one.
	p.oldStays = err != nil && (p.kept || p.oldStays || errors.Is(err, secrets.ErrLocked) || !errors.Is(err, secrets.ErrNoSafe))
	p.code, p.kept, p.unread = code, err == nil, false
	p.mu.Unlock()
	if on {
		p.server.SetCode(code)
	}
	return p.Status()
}

// Status is the plug now.
func (p *Plug) Status() Status {
	p.mu.Lock()
	s := Status{On: p.on, CodeKept: p.kept, OldCodeStays: p.oldStays, Editing: p.editing, Problem: p.problem}
	if p.on {
		s.Code = p.code
	}
	port := p.port
	p.mu.Unlock()
	if s.On {
		s.Address = fmt.Sprintf("http://127.0.0.1:%d%s", port, Path)
		s.Connected = p.server.Connected()
	}
	return s
}

// Sessions describes the agents' sessions held now, for a failure to name.
func (p *Plug) Sessions() []string {
	return p.server.Sessions()
}

func (p *Plug) menu(editing bool) []Tool {
	tools := append([]Tool(nil), p.opts.Look...)
	if editing {
		tools = append(tools, p.opts.Edit...)
	}
	return tools
}

// guard tells the agent view of every tool call, and answers a call to a
// tool that changes pages while editing is off with why.
func (p *Plug) guard(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if method != "tools/call" || !ok || call.Params == nil {
			return next(ctx, method, req)
		}
		p.mu.Lock()
		p.nextCall++
		id := "call-" + strconv.FormatUint(p.nextCall, 10)
		editing := p.editing
		p.mu.Unlock()
		name := call.Params.Name
		subject := subjectOf(call.Params.Arguments)
		if p.edits[name] && !editing {
			p.step(Step{ID: id, Tool: name, State: StepFailed, Subject: subject})
			return failed(editingOff), nil
		}
		if !p.known(name) {
			p.step(Step{ID: id, Tool: name, State: StepUnavailable})
			return next(ctx, method, req)
		}
		p.step(Step{ID: id, Tool: name, State: StepRunning, Subject: subject})
		result, err := next(ctx, method, req)
		state := StepDone
		if r, isTool := result.(*mcp.CallToolResult); err != nil || (isTool && r.IsError) {
			state = StepFailed
		}
		p.step(Step{ID: id, Tool: name, State: state, Subject: subject})
		return result, err
	}
}

func (p *Plug) known(name string) bool {
	for _, t := range p.opts.Look {
		if t.Def.Name == name {
			return true
		}
	}
	return p.edits[name]
}

func (p *Plug) step(s Step) {
	if p.opts.Step != nil {
		p.opts.Step(s)
	}
}

// SubjectOf is what a call is about, for its step line: a page's name, or
// the words searched for.
func SubjectOf(raw json.RawMessage) string { return subjectOf(raw) }

func subjectOf(raw json.RawMessage) string {
	var args struct {
		Path  string `json:"path"`
		Query string `json:"query"`
		Name  string `json:"name"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &args) != nil {
		return ""
	}
	if args.Path != "" {
		base := path.Base(strings.ReplaceAll(args.Path, `\`, "/"))
		return strings.TrimSuffix(base, path.Ext(base))
	}
	if args.Name != "" {
		return args.Name
	}
	return args.Query
}
