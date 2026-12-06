// Package chat is a conversation with a model the user runs: each reply,
// the tools it runs, and the chats kept per Space.
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zendev-sh/goai"

	"github.com/tharabyte/bava/internal/agent"
)

// StillEditing makes each tool refuse once on says editing is no longer
// allowed: turned off in AI settings while a reply runs, its next change is
// refused rather than made.
func StillEditing(tools []agent.Tool, on func() bool) []agent.Tool {
	out := make([]agent.Tool, len(tools))
	for i, t := range tools {
		handle := t.Handle
		t.Handle = func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if !on() {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{
					Text: "Editing pages was turned off in AI settings. Answer without changing pages.",
				}}}, nil
			}
			return handle(ctx, req)
		}
		out[i] = t
	}
	return out
}

// ModelTools is the menu a model gets: the same tools, descriptions,
// schemas and refusals as the user's agent, run as holder so claims and
// changes are the reply's own. The tools that change pages are on it only
// while editing is allowed.
func ModelTools(look, edit []agent.Tool, editing bool, holder string) []goai.Tool {
	menu := append([]agent.Tool(nil), look...)
	if editing {
		menu = append(menu, edit...)
	}
	out := make([]goai.Tool, 0, len(menu))
	for _, t := range menu {
		schema, err := json.Marshal(t.Def.InputSchema)
		if err != nil {
			continue
		}
		handle := t.Handle
		name := t.Def.Name
		out = append(out, goai.Tool{
			Name:        name,
			Description: t.Def.Description,
			InputSchema: schema,
			Execute: func(ctx context.Context, input json.RawMessage) (string, error) {
				req := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: name, Arguments: input}}
				result, err := handle(agent.WithHolder(ctx, holder), req)
				if err != nil {
					return "", err
				}
				text := textOf(result)
				if result.IsError {
					return "", errors.New(text)
				}
				return text, nil
			},
		})
	}
	return out
}

func textOf(result *mcp.CallToolResult) string {
	var parts []string
	for _, c := range result.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, t.Text)
		}
	}
	return strings.Join(parts, "\n")
}
