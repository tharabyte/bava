package app

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/secrets"
)

// The page's answer, through the bound method, reaches the tool that asked.
func TestAgentServiceAnswerReachesTheAsk(t *testing.T) {
	asked := make(chan agent.Ask, 1)
	asker := agent.NewAsker(func(a agent.Ask) bool { asked <- a; return true }, time.Second)
	service := NewAgentService(AgentServiceOptions{Asker: asker})
	go func() {
		a := <-asked
		service.Answer(a.ID, `{"path":"Notes.md"}`, "")
	}()
	raw, err := asker.Ask(context.Background(), "openPage", nil)
	if err != nil || string(raw) != `{"path":"Notes.md"}` {
		t.Fatalf("Ask: %s, %v", raw, err)
	}
}

// Settings reach the plug through the service, and the plug's state comes back.
func TestAgentServiceConfiguresThePlug(t *testing.T) {
	plug := agent.NewPlug(agent.PlugOptions{Safe: secrets.NewMemory()})
	service := NewAgentService(AgentServiceOptions{Plug: plug})
	t.Cleanup(func() { service.Configure(false, 0, false, 0) })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	status := service.Configure(true, port, true, 0)
	if !status.On || !status.Editing || status.Code == "" {
		t.Fatalf("Configure: %+v", status)
	}
	if fresh := service.NewCode(); fresh.Code == status.Code {
		t.Fatal("NewCode kept the old code")
	}
	if off := service.Configure(false, port, false, 0); off.On {
		t.Fatalf("still on: %+v", off)
	}
}

func TestTurningAgentsOffKeepsAChatsPages(t *testing.T) {
	claims := agent.NewClaims(nil)
	plug := agent.NewPlug(agent.PlugOptions{Safe: secrets.NewMemory()})
	service := NewAgentService(AgentServiceOptions{Plug: plug, Claims: claims})
	_ = claims.Take("Agent.md")
	_ = claims.TakeFor("chat:1", "Chat.md")
	service.Configure(false, 0, true, 0)
	if got := claims.Held(); len(got) != 1 || got[0] != "Chat.md" {
		t.Fatalf("held after agents off: %v", got)
	}
	// Edits off gives every page back.
	service.Configure(false, 0, false, 0)
	if got := claims.Held(); len(got) != 0 {
		t.Fatalf("held after edits off: %v", got)
	}
}

// The user's Stop on a held page, through the bound method: the page is no
// longer held, and the AI may neither change it nor take it again.
func TestStopClaimRefusesTheAIThatPage(t *testing.T) {
	claims := agent.NewClaims(nil)
	service := NewAgentService(AgentServiceOptions{Claims: claims})
	if err := claims.Take("Plan.md"); err != nil {
		t.Fatal(err)
	}
	if got := claims.List(); len(got) != 1 || got[0] != (agent.Claim{Page: "Plan.md", Holder: agent.Agent}) {
		t.Fatalf("claims before Stop: %+v", got)
	}
	service.StopClaim("Plan.md")
	if got := claims.List(); len(got) != 0 {
		t.Errorf("claims after Stop: %+v", got)
	}
	if err := claims.Check("Plan.md"); !errors.Is(err, agent.ErrStopped) {
		t.Errorf("a change after Stop: %v, want ErrStopped", err)
	}
	if err := claims.Take("Plan.md"); !errors.Is(err, agent.ErrStopped) {
		t.Errorf("a new claim after Stop: %v, want ErrStopped", err)
	}
}
