package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
)

// claimTool claims Chat.md for whoever runs it.
func claimTool(claims *agent.Claims) agent.Tool {
	return agent.Tool{
		Def: &mcp.Tool{Name: "claim_page", InputSchema: map[string]any{"type": "object"}},
		Handle: func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			_ = claims.TakeFor(agent.HolderOf(ctx), "Chat.md")
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Claimed Chat.md."}}}, nil
		},
	}
}

func TestStepLimitKeepsTheClaims(t *testing.T) {
	claims := agent.NewClaims(nil)
	s := &standIn{turns: []turn{{calls: []call{{"claim_page", `{}`}}}}}
	ev := &events{}
	req := request(serveStandIn(t, s))
	req.Editing = true
	res := replier(ev, nil, []agent.Tool{claimTool(claims)}, claims).Reply(context.Background(), req)
	if !res.Done.StepLimit || !res.Done.Paused || len(res.Done.Released) != 0 {
		t.Fatalf("done %+v", res.Done)
	}
	if !slices.Equal(claims.Held(), []string{"Chat.md"}) {
		t.Fatalf("held %v", claims.Held())
	}
}

func TestContinueCarriesOnFromTheLastStep(t *testing.T) {
	claims := agent.NewClaims(nil)
	turns := make([]turn, 0, MaxSteps+1)
	for i := 0; i < MaxSteps; i++ {
		turns = append(turns, turn{calls: []call{{"claim_page", `{}`}}})
	}
	turns = append(turns, turn{words: []string{"All done."}})
	s := &standIn{turns: turns}
	ev := &events{}
	store := Store{Dir: t.TempDir()}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0)), Replier: replier(ev, nil, []agent.Tool{claimTool(claims)}, claims)}
	set := Settings{Address: serveStandIn(t, s), Model: "m", Room: 1 << 20, Editing: true}
	first, err := c.Send(context.Background(), Outgoing{Text: "Tidy the Space"}, set)
	if err != nil || !first.Done.Paused {
		t.Fatalf("first %+v %v", first.Done, err)
	}
	asked := len(s.sent())
	res, err := c.Continue(context.Background(), set)
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "All done." || res.Done.Paused || !slices.Equal(res.Done.Released, []string{"Chat.md"}) {
		t.Fatalf("continued %+v", res)
	}
	next := fmt.Sprint(s.sent()[asked]["messages"])
	if strings.Count(next, "Tidy the Space") != 1 || !strings.Contains(next, "Claimed Chat.md.") {
		t.Fatalf("continued with %s", next)
	}
}

func TestContinueNeedsAPausedReply(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Done."}}}}
	store := Store{Dir: t.TempDir()}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0)), Replier: replier(&events{}, nil, nil, agent.NewClaims(nil))}
	set := Settings{Address: serveStandIn(t, s), Model: "m", Room: 1 << 20}
	if _, err := c.Send(context.Background(), Outgoing{Text: "Hi"}, set); err != nil {
		t.Fatal(err)
	}
	asked := len(s.sent())
	if _, err := c.Continue(context.Background(), set); !errors.Is(err, ErrNotPaused) {
		t.Fatalf("continued a finished reply: %v", err)
	}
	if len(s.sent()) != asked {
		t.Fatal("the model was asked")
	}
}

func TestNewMessageEndsAPausedReply(t *testing.T) {
	claims := agent.NewClaims(nil)
	_ = claims.TakeFor("chat:c1", "Chat.md")
	s := &standIn{turns: []turn{{words: []string{"Ok."}}}}
	c := &Conversation{Store: Store{Dir: t.TempDir()}, Space: "/S", ID: "c1", Replier: replier(&events{}, nil, nil, claims)}
	held := -1
	s.onRequest = func() { held = len(claims.Held()) }
	if _, err := c.Send(context.Background(), Outgoing{Text: "Never mind"}, Settings{Address: serveStandIn(t, s), Model: "m", Room: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	if held != 0 {
		t.Fatalf("the paused reply's page was still held when the new message went: %d", held)
	}
}

func TestContinueSummarisesALongJobFirst(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Made Orders and Payments; Shipping is next."}}, {words: []string{"Carried on."}}}}
	store := Store{Dir: t.TempDir()}
	id := store.New(at(0))
	// One message and a job that has filled most of the room.
	steps, _ := json.Marshal([]provider.Message{{Role: provider.RoleAssistant, Content: []provider.Part{{Type: provider.PartText, Text: "Working through the pages."}}}})
	_ = store.Append("/S", id, Record{Kind: KindUser, At: at(1), Text: "Document the shop project"})
	_ = store.Append("/S", id, Record{Kind: KindReply, At: at(2), Done: &Done{Paused: true, StepLimit: true, Prompt: 3500, Received: 200}, Messages: steps})
	ev := &events{}
	c := &Conversation{Store: store, Space: "/S", ID: id, Replier: replier(ev, nil, nil, agent.NewClaims(nil))}
	res, err := c.Continue(context.Background(), Settings{Address: serveStandIn(t, s), Model: "m", Room: 4096})
	if err != nil || res.Text != "Carried on." {
		t.Fatalf("continued %+v %v", res, err)
	}
	sent := s.sent()
	if len(sent) != 2 {
		t.Fatalf("%d requests", len(sent))
	}
	next := fmt.Sprint(sent[1]["messages"])
	if !strings.Contains(next, "Shipping is next.") || !strings.Contains(next, "Carry on") || strings.Contains(next, "Working through the pages.") {
		t.Fatalf("continued with %s", next)
	}
	if !slices.ContainsFunc(ev.of("note"), func(e Event) bool { return e.Note == NoteSummarised }) {
		t.Fatal("no note that older messages were summarised")
	}
}
