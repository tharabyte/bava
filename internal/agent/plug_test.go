package agent

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tharabyte/bava/internal/secrets"
)

type steps struct {
	mu  sync.Mutex
	got []Step
}

func (s *steps) add(step Step) {
	s.mu.Lock()
	s.got = append(s.got, step)
	s.mu.Unlock()
}

func (s *steps) all() []Step {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Step(nil), s.got...)
}

func namedTool(name string, fail bool) Tool {
	return Tool{
		Def: &mcp.Tool{Name: name, Description: name, InputSchema: map[string]any{"type": "object"}},
		Handle: func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{IsError: fail, Content: []mcp.Content{&mcp.TextContent{Text: name}}}, nil
		},
	}
}

func newPlug(t *testing.T, recorded *steps, changed chan Status) *Plug {
	t.Helper()
	p := NewPlug(PlugOptions{
		Safe: secrets.NewMemory(),
		Look: []Tool{namedTool("read_page", false), namedTool("search", true)},
		Edit: []Tool{namedTool("claim_page", false)},
		Step: func(s Step) {
			if recorded != nil {
				recorded.add(s)
			}
		},
		Changed: func(s Status) {
			if changed != nil {
				select {
				case changed <- s:
				default:
				}
			}
		},
	})
	t.Cleanup(func() { p.Configure(false, 0, false, 0) })
	return p
}

func plugSession(t *testing.T, status Status, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, opts)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   status.Address,
		HTTPClient: &http.Client{Transport: bearer{status.Code}},
		MaxRetries: -1,
	}, nil)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func toolNames(t *testing.T, session *mcp.ClientSession) []string {
	t.Helper()
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestPlugOnGivesTheAddressAndAKeptCode(t *testing.T) {
	p := newPlug(t, nil, nil)
	port := freePort(t)
	status := p.Configure(true, port, false, 0)
	if !status.On || status.Problem != "" {
		t.Fatalf("status: %+v", status)
	}
	if status.Address != fmt.Sprintf("http://127.0.0.1:%d/bava", port) {
		t.Fatalf("address: %q", status.Address)
	}
	if !codeShape.MatchString(status.Code) || !status.CodeKept {
		t.Fatalf("code: %q kept %v", status.Code, status.CodeKept)
	}
	off := p.Configure(false, port, false, 0)
	if off.On || off.Code != "" {
		t.Fatalf("off: %+v", off)
	}
	if _, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second); err == nil {
		t.Fatal("still listening when off")
	}
}

func TestPlugBusyPortIsAProblemTheSettingsShow(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	status := newPlug(t, nil, nil).Configure(true, ln.Addr().(*net.TCPAddr).Port, false, 0)
	if status.On || status.Problem != ProblemPortInUse {
		t.Fatalf("status on a busy port: %+v", status)
	}
}

func TestPlugEditingOffLeavesOnlyLook(t *testing.T) {
	p := newPlug(t, nil, nil)
	port := freePort(t)
	status := p.Configure(true, port, false, 0)
	changed := make(chan struct{}, 4)
	session := plugSession(t, status, &mcp.ClientOptions{ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) {
		changed <- struct{}{}
	}})
	if got := fmt.Sprint(toolNames(t, session)); got != "[read_page search]" {
		t.Fatalf("editing off: %s", got)
	}
	p.Configure(true, port, true, 0)
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("no tool-list-changed notice when editing turned on")
	}
	if got := fmt.Sprint(toolNames(t, session)); got != "[claim_page read_page search]" {
		t.Fatalf("editing on: %s", got)
	}
	p.Configure(true, port, false, 0)
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("no tool-list-changed notice when editing turned off")
	}
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "claim_page"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !result.IsError || result.Content[0].(*mcp.TextContent).Text != editingOff {
		t.Fatalf("a removed edit tool answered: %+v", result.Content[0])
	}
}

func TestPlugStepsFollowEachToolCall(t *testing.T) {
	recorded := &steps{}
	p := newPlug(t, recorded, nil)
	status := p.Configure(true, freePort(t), false, 0)
	session := plugSession(t, status, nil)
	ctx := context.Background()
	_, _ = session.CallTool(ctx, &mcp.CallToolParams{Name: "read_page", Arguments: map[string]any{"path": "Designs/Ingest.md"}})
	_, _ = session.CallTool(ctx, &mcp.CallToolParams{Name: "search", Arguments: map[string]any{"query": "billing"}})
	_, _ = session.CallTool(ctx, &mcp.CallToolParams{Name: "send_email"})
	got := recorded.all()
	want := []Step{
		{Tool: "read_page", State: StepRunning, Subject: "Ingest"},
		{Tool: "read_page", State: StepDone, Subject: "Ingest"},
		{Tool: "search", State: StepRunning, Subject: "billing"},
		{Tool: "search", State: StepFailed, Subject: "billing"},
		{Tool: "send_email", State: StepUnavailable},
	}
	if len(got) != len(want) {
		t.Fatalf("steps: %+v", got)
	}
	for i := range want {
		g := got[i]
		if g.Tool != want[i].Tool || g.State != want[i].State || g.Subject != want[i].Subject || g.ID == "" {
			t.Errorf("step %d: got %+v, want %+v", i, g, want[i])
		}
	}
	if got[0].ID != got[1].ID || got[0].ID == got[2].ID {
		t.Errorf("a call's steps share one id, another call has its own: %+v", got)
	}
}

func TestPlugNewCodeDropsAgentsAndIsKept(t *testing.T) {
	p := newPlug(t, nil, nil)
	status := p.Configure(true, freePort(t), false, 0)
	session := plugSession(t, status, nil)
	fresh := p.NewCode()
	if fresh.Code == status.Code || !codeShape.MatchString(fresh.Code) {
		t.Fatalf("new code: %q after %q", fresh.Code, status.Code)
	}
	if _, err := session.ListTools(context.Background(), nil); err == nil {
		t.Fatal("an agent with the old code kept working")
	}
	again := p.Configure(true, freePort(t), false, 0)
	if again.Code != fresh.Code {
		t.Fatalf("the new code was not kept: %q, want %q", again.Code, fresh.Code)
	}
}

func TestPlugTellsWhenAgentsComeAndGo(t *testing.T) {
	changed := make(chan Status, 8)
	p := newPlug(t, nil, changed)
	status := p.Configure(true, freePort(t), false, 0)
	session := plugSession(t, status, nil)
	waitFor := func(n int) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case s := <-changed:
				if s.Connected == n {
					return
				}
			case <-deadline:
				t.Fatalf("never told %d connected (now %d: %q)", n, p.Status().Connected, p.Sessions())
			}
		}
	}
	waitFor(1)
	_ = session.Close()
	waitFor(0)
}

func TestPlugWithNoSafeStillRuns(t *testing.T) {
	p := NewPlug(PlugOptions{Safe: noSafeForTest{}})
	defer p.Configure(false, 0, false, 0)
	status := p.Configure(true, freePort(t), false, 0)
	if !status.On || status.CodeKept || !codeShape.MatchString(status.Code) {
		t.Fatalf("no safe: %+v", status)
	}
}

// halfOpen starts a session that never finishes introducing itself: an
// initialize request, and no initialized notice after it.
func halfOpen(t *testing.T, status Status) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"half-open","version":"1"}}}`
	req, _ := http.NewRequest(http.MethodPost, status.Address, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, err := (&http.Client{Transport: bearer{status.Code}}).Do(req)
	if err != nil {
		t.Fatalf("initialize: %v", err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Mcp-Session-Id") == "" {
		t.Fatalf("initialize answered %d with no session", res.StatusCode)
	}
}

// Only an agent that has introduced itself counts as connected: a session
// still half open is never told coming or going, so counting it would leave
// the count wrong with nothing said.
func TestPlugCountsOnlyAgentsThatIntroducedThemselves(t *testing.T) {
	changed := make(chan Status, 8)
	p := newPlug(t, nil, changed)
	status := p.Configure(true, freePort(t), false, 0)
	halfOpen(t, status)
	if n := p.Status().Connected; n != 0 {
		t.Fatalf("a half-open session counted: %d connected (%q)", n, p.Sessions())
	}
	_ = plugSession(t, status, nil)
	deadline := time.After(5 * time.Second)
	for {
		select {
		case s := <-changed:
			if s.Connected == 1 {
				return
			}
			t.Fatalf("told %d connected with one agent introduced (%q)", s.Connected, p.Sessions())
		case <-deadline:
			t.Fatalf("never told 1 connected (now %d: %q)", p.Status().Connected, p.Sessions())
		}
	}
}

// With no agent left, the pages the agent claimed are given back: nothing
// else would end them.
func TestPlugGivesBackTheAgentsPagesWhenNoAgentIsLeft(t *testing.T) {
	claims := NewClaims(nil)
	changed := make(chan Status, 8)
	p := NewPlug(PlugOptions{Safe: secrets.NewMemory(), Claims: claims, Changed: func(s Status) {
		select {
		case changed <- s:
		default:
		}
	}})
	t.Cleanup(func() { p.Configure(false, 0, false, 0) })
	status := p.Configure(true, freePort(t), true, 0)
	session := plugSession(t, status, nil)
	_ = claims.Take("Notes.md")
	_ = claims.TakeFor("chat:a", "Plan.md")
	deadline := time.Now().Add(5 * time.Second)
	for p.Status().Connected != 1 {
		if time.Now().After(deadline) {
			t.Fatal("never connected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if held := claims.Held(); len(held) != 2 {
		t.Fatalf("held while connected: %v", held)
	}
	_ = session.Close()
	for !slices.Equal(claims.Held(), []string{"Plan.md"}) {
		if time.Now().After(deadline) {
			t.Fatalf("held with no agent left: %v", claims.Held())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Two port changes at once left a listener nobody would close.
func TestPlugPortChangesAtOnceLeaveOneListener(t *testing.T) {
	p := newPlug(t, nil, nil)
	held := func(port int) bool {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return true
		}
		_ = ln.Close()
		return false
	}
	for range 20 {
		a, b := freePort(t), freePort(t)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); p.Configure(true, a, false, 0) }()
		go func() { defer wg.Done(); p.Configure(true, b, false, 0) }()
		wg.Wait()
		on := p.Status()
		other := a
		if strings.HasSuffix(on.Address, fmt.Sprintf(":%d/bava", a)) {
			other = b
		}
		if held(other) {
			t.Fatalf("both ports held; the plug says %s", on.Address)
		}
	}
}

// The idle time is fixed when the plug opens: a new one re-opens it, and an
// agent that then stops calling is let go.
func TestPlugReopensWhenTheIdleTimeChanges(t *testing.T) {
	p := newPlug(t, nil, nil)
	port := freePort(t)
	status := p.Configure(true, port, false, 0)
	if !status.On {
		t.Fatalf("plug did not open: %+v", status)
	}
	status = p.Configure(true, port, false, 300*time.Millisecond)
	plugSession(t, status, nil)
	deadline := time.Now().Add(5 * time.Second)
	for p.Status().Connected != 1 {
		if time.Now().After(deadline) {
			t.Fatalf("the agent never connected")
		}
		time.Sleep(20 * time.Millisecond)
	}
	for p.Status().Connected != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("an idle agent was kept with an idle time of 300ms")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
