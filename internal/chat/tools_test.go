package chat

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tharabyte/bava/internal/agent"
)

// echo is a tool that answers what it was asked, and as whom.
func echo(name string, fail bool) agent.Tool {
	return agent.Tool{
		Def: &mcp.Tool{Name: name, Description: "Echoes " + name, InputSchema: map[string]any{
			"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}, "required": []string{"path"},
		}},
		Handle: func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			text := name + " " + string(req.Params.Arguments) + " as " + agent.HolderOf(ctx)
			return &mcp.CallToolResult{IsError: fail, Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil
		},
	}
}

func TestModelToolsMatchTheAgentMenu(t *testing.T) {
	look := []agent.Tool{echo("read_page", false)}
	edit := []agent.Tool{echo("claim_page", false)}
	for _, editing := range []bool{false, true} {
		tools := ModelTools(look, edit, editing, "chat:1")
		var names []string
		for _, tool := range tools {
			names = append(names, tool.Name)
			var schema map[string]any
			if err := json.Unmarshal(tool.InputSchema, &schema); err != nil || schema["type"] != "object" {
				t.Fatalf("%s schema %s", tool.Name, tool.InputSchema)
			}
			if !strings.HasPrefix(tool.Description, "Echoes") {
				t.Fatalf("%s description %q", tool.Name, tool.Description)
			}
		}
		want := "read_page"
		if editing {
			want = "read_page,claim_page"
		}
		if strings.Join(names, ",") != want {
			t.Fatalf("editing %v: menu %v", editing, names)
		}
	}
}

func TestToolsRunAsTheChat(t *testing.T) {
	tools := ModelTools([]agent.Tool{echo("read_page", false)}, nil, false, "chat:9")
	got, err := tools[0].Execute(context.Background(), json.RawMessage(`{"path":"Notes.md"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got != `read_page {"path":"Notes.md"} as chat:9` {
		t.Fatalf("answer %q", got)
	}
}

func TestToolErrorReachesTheModelAsText(t *testing.T) {
	tools := ModelTools([]agent.Tool{echo("read_page", true)}, nil, false, "chat:1")
	_, err := tools[0].Execute(context.Background(), json.RawMessage(`{"path":"Missing.md"}`))
	if err == nil || !strings.Contains(err.Error(), "Missing.md") {
		t.Fatalf("error %v", err)
	}
}

// Editing turned off in AI settings while a reply runs: its next change is
// refused, not made.
func TestEditToolsRefuseOnceEditingIsOff(t *testing.T) {
	on := true
	edit := StillEditing([]agent.Tool{echo("claim_page", false)}, func() bool { return on })
	tools := ModelTools(nil, edit, true, "chat:1")
	if _, err := tools[0].Execute(context.Background(), json.RawMessage(`{"path":"Notes.md"}`)); err != nil {
		t.Fatalf("while editing is on: %v", err)
	}
	on = false
	_, err := tools[0].Execute(context.Background(), json.RawMessage(`{"path":"Notes.md"}`))
	if err == nil || !strings.Contains(err.Error(), "turned off") {
		t.Fatalf("after editing was turned off: %v", err)
	}
}
