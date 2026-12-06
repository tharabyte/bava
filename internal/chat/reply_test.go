package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
)

func userSays(text string) provider.Message {
	return provider.Message{Role: provider.RoleUser, Content: []provider.Part{{Type: provider.PartText, Text: text}}}
}

func replier(ev *events, look, edit []agent.Tool, claims *agent.Claims) *Replier {
	if claims == nil {
		claims = agent.NewClaims(nil)
	}
	return &Replier{Look: look, Edit: edit, Claims: claims, Emit: ev.emit}
}

func request(address string) Request {
	return Request{Chat: "c1", Address: address, Model: "m", System: "You are in bava.", Message: userSays("Hello")}
}

func TestReplyStreamsInPieces(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Payments ", "are ", "weekly."}}}}
	ev := &events{}
	res := replier(ev, nil, nil, nil).Reply(context.Background(), request(serveStandIn(t, s)))
	var pieces []string
	for _, e := range ev.of("text") {
		pieces = append(pieces, e.Text)
	}
	if !slices.Equal(pieces, []string{"Payments ", "are ", "weekly."}) {
		t.Fatalf("pieces %q", pieces)
	}
	if res.Text != "Payments are weekly." || res.Done.Failed != "" {
		t.Fatalf("result %+v", res)
	}
	if done := ev.of("done"); len(done) != 1 || done[0].Chat != "c1" {
		t.Fatalf("done events %+v", done)
	}
}

func TestStepsReachTheWindow(t *testing.T) {
	s := &standIn{turns: []turn{
		{calls: []call{{"read_page", `{"path":"Designs/Payments.md"}`}}},
		{calls: []call{{"send_email", `{}`}}},
		{words: []string{"Done."}},
	}}
	ev := &events{}
	replier(ev, []agent.Tool{echo("read_page", false)}, nil, nil).Reply(context.Background(), request(serveStandIn(t, s)))
	var lines []string
	for _, e := range ev.of("step") {
		lines = append(lines, e.Step.Tool+" "+e.Step.State+" "+e.Step.Subject)
	}
	want := []string{
		"read_page running Payments", "read_page done Payments",
		"send_email unavailable ",
	}
	if !slices.Equal(lines, want) {
		t.Fatalf("steps %q", lines)
	}
}

func TestStopEndsTheRequestAndSaysStopped(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"I'll ", "add"}, hold: true}}, ended: make(chan struct{})}
	ev := &events{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		ev.wait(t, "text")
		cancel()
	}()
	res := replier(ev, nil, nil, nil).Reply(ctx, request(serveStandIn(t, s)))
	select {
	case <-s.ended:
	case <-time.After(2 * time.Second):
		t.Fatal("the app never saw the request end")
	}
	if !res.Done.Stopped || res.Done.Failed != "" {
		t.Fatalf("done %+v", res.Done)
	}
	if res.Text != "I'll " {
		t.Fatalf("kept %q", res.Text)
	}
}

func TestStepLimitStopsAtTwenty(t *testing.T) {
	s := &standIn{turns: []turn{{calls: []call{{"read_page", `{"path":"Notes.md"}`}}}}}
	ev := &events{}
	res := replier(ev, []agent.Tool{echo("read_page", false)}, nil, nil).Reply(context.Background(), request(serveStandIn(t, s)))
	if got := len(s.sent()); got != MaxSteps {
		t.Fatalf("%d requests, want %d", got, MaxSteps)
	}
	if !res.Done.StepLimit {
		t.Fatalf("done %+v", res.Done)
	}
}

// drawing fails with a compile error the first n times.
func drawing(fails int) (agent.Tool, *int) {
	calls := 0
	return agent.Tool{
		Def: &mcp.Tool{Name: "draw_diagram", InputSchema: map[string]any{"type": "object"}},
		Handle: func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			calls++
			if calls <= fails {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("line 1: bad %d", calls)}}}, nil
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Drew 2 shapes."}}}, nil
		},
	}, &calls
}

func TestDrawingGivesUpAfterTwoRetries(t *testing.T) {
	draw := call{"draw_diagram", `{"path":"Notes.md","d2":"a ->"}`}
	s := &standIn{turns: []turn{{calls: []call{draw}}, {calls: []call{draw}}, {calls: []call{draw}}, {calls: []call{draw}}, {words: []string{"Sorry."}}}}
	tool, calls := drawing(10)
	ev := &events{}
	replier(ev, nil, []agent.Tool{tool}, nil).Reply(context.Background(), Request{Chat: "c1", Address: serveStandIn(t, s), Model: "m", Editing: true, Message: userSays("draw")})
	if *calls != 3 {
		t.Fatalf("compiled %d times, want 3", *calls)
	}
	var notes []string
	for _, e := range ev.of("note") {
		notes = append(notes, e.Note)
	}
	if !slices.Equal(notes, []string{NoteChecking, NoteChecking, NoteDiagramBroken}) {
		t.Fatalf("notes %v", notes)
	}
	broken := ev.of("note")[2]
	if len(broken.Args) != 1 || broken.Args[0] != "line 1: bad 3" {
		t.Fatalf("broken note %+v", broken)
	}
}

func TestDrawingThatHealsNeedsNoMore(t *testing.T) {
	draw := call{"draw_diagram", `{"path":"Notes.md","d2":"a -> b"}`}
	s := &standIn{turns: []turn{{calls: []call{draw}}, {calls: []call{draw}}, {words: []string{"Drawn."}}}}
	tool, calls := drawing(1)
	ev := &events{}
	replier(ev, nil, []agent.Tool{tool}, nil).Reply(context.Background(), Request{Chat: "c1", Address: serveStandIn(t, s), Model: "m", Editing: true, Message: userSays("draw")})
	if *calls != 2 || len(ev.of("note")) != 1 {
		t.Fatalf("calls %d notes %+v", *calls, ev.of("note"))
	}
}

func TestReplyEndReleasesItsClaims(t *testing.T) {
	claims := agent.NewClaims(nil)
	_ = claims.Take("Agent.md")
	claim := agent.Tool{
		Def: &mcp.Tool{Name: "claim_page", InputSchema: map[string]any{"type": "object"}},
		Handle: func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			err := claims.TakeFor(agent.HolderOf(ctx), "Chat.md")
			text := "Claimed Chat.md."
			if err != nil {
				text = err.Error()
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil
		},
	}
	s := &standIn{turns: []turn{{calls: []call{{"claim_page", `{"path":"Chat.md"}`}}}, {words: []string{"Done."}}}}
	ev := &events{}
	req := request(serveStandIn(t, s))
	req.Editing = true
	replier(ev, nil, []agent.Tool{claim}, claims).Reply(context.Background(), req)
	if !slices.Equal(claims.Held(), []string{"Agent.md"}) {
		t.Fatalf("held after the reply: %v", claims.Held())
	}
	if done := ev.of("done"); len(done) != 1 || !slices.Equal(done[0].Done.Released, []string{"Chat.md"}) {
		t.Fatalf("done %+v", done)
	}
}

func TestTokensAsTheAppReports(t *testing.T) {
	s := &standIn{turns: []turn{{calls: []call{{"read_page", `{"path":"Notes.md"}`}}}, {words: []string{"Hi."}}}}
	ev := &events{}
	res := replier(ev, []agent.Tool{echo("read_page", false)}, nil, nil).Reply(context.Background(), request(serveStandIn(t, s)))
	// Two requests: 100 and 101 sent, 10 received each.
	if res.Done.Sent != 201 || res.Done.Received != 20 || res.Done.Prompt != 101 {
		t.Fatalf("tokens %+v", res.Done)
	}
}

// Stopped after a step has finished: that step's tokens still count.
func TestAStoppedReplyKeepsTheTokensOfItsFinishedSteps(t *testing.T) {
	s := &standIn{turns: []turn{{calls: []call{{"read_page", `{"path":"Notes.md"}`}}}, {words: []string{"I'll ", "add"}, hold: true}}, ended: make(chan struct{})}
	ev := &events{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		ev.wait(t, "text")
		cancel()
	}()
	res := replier(ev, []agent.Tool{echo("read_page", false)}, nil, nil).Reply(ctx, request(serveStandIn(t, s)))
	if !res.Done.Stopped {
		t.Fatalf("done %+v", res.Done)
	}
	// The first request: 100 sent, 10 received.
	if res.Done.Sent != 100 || res.Done.Received != 10 || res.Done.Prompt != 100 {
		t.Fatalf("tokens %+v", res.Done)
	}
}

// A stopped step can still be reported finished, with no tokens: it leaves
// the last request's size as the step before it gave it.
func TestAStepCutShortLeavesThePromptAsItWas(t *testing.T) {
	var counted tally
	step := func(in, out int) provider.StreamChunk {
		return provider.StreamChunk{
			Type:     provider.ChunkStepFinish,
			Usage:    provider.Usage{InputTokens: in, OutputTokens: out},
			Metadata: map[string]any{"stepSource": "goai"},
		}
	}
	counted.add(step(100, 10))
	counted.add(step(0, 0))
	if counted.used.InputTokens != 100 || counted.used.OutputTokens != 10 || counted.prompt != 100 {
		t.Fatalf("counted %+v", counted)
	}
}

func TestUnreachableAppIsAnError(t *testing.T) {
	srv := httptest.NewServer(nil)
	address := srv.URL
	srv.Close()
	ev := &events{}
	res := replier(ev, nil, nil, nil).Reply(context.Background(), request(address))
	if res.Done.Failed == "" {
		t.Fatalf("no failure: %+v", res.Done)
	}
	if !strings.Contains(res.Done.Failed, strings.TrimPrefix(address, "http://")) {
		t.Fatalf("failure does not name the address: %q", res.Done.Failed)
	}
}

func TestEditToolsOnlyWhileEditing(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Hi."}}}}
	ev := &events{}
	r := replier(ev, []agent.Tool{echo("read_page", false)}, []agent.Tool{echo("claim_page", false)}, nil)
	r.Reply(context.Background(), request(serveStandIn(t, s)))
	tools := fmt.Sprint(s.sent()[0]["tools"])
	if !strings.Contains(tools, "read_page") || strings.Contains(tools, "claim_page") {
		t.Fatalf("menu while editing is off: %s", tools)
	}
}

func TestSystemTextHasOutlineDateAndRules(t *testing.T) {
	day := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	got := System(day, "Space: Shop\nDesigns/\nDesigns/Payments.md\n", "Always use British spelling.")
	for _, want := range []string{"bava", "2026-11-30", "Monday", "Designs/Payments.md", "Always use British spelling.", "claim_page"} {
		if !strings.Contains(got, want) {
			t.Errorf("system text lacks %q", want)
		}
	}
	if strings.Contains(System(day, "Space: Shop\n", ""), "house rules") {
		t.Error("an empty rules page still named")
	}
}

var _ = errors.New

// Editing turned off while a reply runs: its next edit is refused, as the
// reply asks the settings at each change rather than once.
func TestAReplysEditsStopOnceEditingIsOff(t *testing.T) {
	s := &standIn{turns: []turn{
		{calls: []call{{"change_document", `{"path":"Notes.md"}`}}},
		{calls: []call{{"change_document", `{"path":"Notes.md"}`}}},
		{words: []string{"Done."}},
	}}
	ran := 0
	edit := agent.Tool{
		Def: &mcp.Tool{Name: "change_document", InputSchema: map[string]any{"type": "object"}},
		Handle: func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ran++
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "changed"}}}, nil
		},
	}
	req := request(serveStandIn(t, s))
	req.Editing = true
	req.Editable = func() bool { return ran == 0 }
	replier(&events{}, nil, []agent.Tool{edit}, nil).Reply(context.Background(), req)
	if ran != 1 {
		t.Fatalf("the edit ran %d times, want once", ran)
	}
}
