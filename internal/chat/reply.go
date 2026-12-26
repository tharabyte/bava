package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/model"
)

// MaxSteps is how many tool steps one reply may run.
const MaxSteps = 20

// drawRetries is how many times a broken diagram goes back to the model.
const drawRetries = 2

// Notes a reply leaves in the chat, by code; the window words them.
const (
	// NoteChecking: a diagram did not compile and went back to the model.
	NoteChecking = "checking"
	// NoteDiagramBroken: still broken after the retries; Args[0] is the error.
	NoteDiagramBroken = "diagramBroken"
	// NoteSummarised: older messages were summarised to fit the room.
	NoteSummarised = "summarised"
	// NotePictureLeftOut: Args[0] is the picture, Args[1] the model.
	NotePictureLeftOut = "pictureLeftOut"
)

// Event is what a reply tells the window, as chat:event.
type Event struct {
	Chat string      `json:"chat"`
	Kind string      `json:"kind"`
	Text string      `json:"text,omitempty"`
	Step *agent.Step `json:"step,omitempty"`
	Note string      `json:"note,omitempty"`
	Args []string    `json:"args,omitempty"`
	Done *Done       `json:"done,omitempty"`
}

// Done is how a reply ended.
type Done struct {
	// Sent and Received are the tokens the app reported, over every step.
	Sent     int `json:"sent"`
	Received int `json:"received"`
	// Prompt is the last step's sent tokens: how full the room was.
	Prompt    int  `json:"prompt"`
	Stopped   bool `json:"stopped"`
	StepLimit bool `json:"stepLimit"`
	// Paused: the reply reached its step limit and waits for Continue,
	// keeping the pages it holds until it ends.
	Paused bool `json:"paused,omitempty"`
	// Failed says why the reply could not be had; empty when it was.
	Failed string `json:"failed,omitempty"`
	// Released is the pages the reply held, given back at its end.
	Released []string `json:"released,omitempty"`
	// Model is the model that wrote the reply.
	Model string `json:"model,omitempty"`
	// Code is what kind of failure Failed is, for the window to word.
	Code string `json:"code,omitempty"`
}

// Request is one message to answer.
type Request struct {
	Chat    string
	Address string
	Model   string
	// Online, Service and Key are set for an online model; the key is used
	// for this request only and never kept.
	Online  bool
	Service string
	Key     string
	Editing bool
	// Editable says whether editing is still allowed, asked at each change.
	Editable func() bool
	System   string
	History  []provider.Message
	// Message is the user's message; none when a paused reply continues.
	Message provider.Message
	// Extra tools on the menu for this reply, such as the attached
	// folder's.
	Extra []agent.Tool
}

// Result is a reply as it ended: its words, and the messages to keep for
// the next turn.
type Result struct {
	Text     string
	Messages []provider.Message
	Done     Done
}

// Replier answers messages with the user's model and bava's tools.
type Replier struct {
	Look, Edit []agent.Tool
	Claims     *agent.Claims
	// Client talks to the model app; nil is Go's default.
	Client *http.Client
	Emit   func(Event)
	// keep writes a finished reply down before the window is told "done", so
	// whatever reads the chat then finds it; nil keeps nothing.
	keep func(Result)
}

func (r *Replier) emit(e Event) {
	if r.Emit != nil {
		r.Emit(e)
	}
}

// Reply answers req, streaming to the window as it goes. Cancelling ctx is
// the user's Stop. However it ends, the pages it claimed are given back.
func (r *Replier) Reply(ctx context.Context, req Request) Result {
	holder := "chat:" + req.Chat
	look := append(append([]agent.Tool(nil), r.Look...), req.Extra...)
	edits := r.Edit
	if req.Editable != nil {
		edits = StillEditing(edits, req.Editable)
	}
	tools := ModelTools(look, edits, req.Editing, holder)
	known := map[string]bool{}
	for _, t := range tools {
		known[t.Name] = true
	}
	tools = r.guardDrawing(tools, req.Chat)

	var mu sync.Mutex
	subjects := map[string]string{}
	step := func(id, tool, state, subject string) {
		r.emit(Event{Chat: req.Chat, Kind: "step", Step: &agent.Step{ID: req.Chat + "-" + id, Tool: tool, State: state, Subject: subject}})
	}

	messages := append([]provider.Message(nil), req.History...)
	if req.Message.Role != "" {
		messages = append(messages, req.Message)
	}
	stream, err := goai.StreamText(ctx, languageModel(r.Client, req.Online, req.Service, req.Address, req.Model, req.Key),
		goai.WithSystem(req.System),
		goai.WithMessages(messages...),
		goai.WithTools(tools...),
		goai.WithMaxSteps(MaxSteps),
		goai.WithMaxRetries(0),
		goai.WithSequentialToolExecution(),
		goai.WithOnToolCallStart(func(info goai.ToolCallStartInfo) {
			if !known[info.ToolName] {
				return
			}
			subject := agent.SubjectOf(info.Input)
			mu.Lock()
			subjects[info.ToolCallID] = subject
			mu.Unlock()
			step(info.ToolCallID, info.ToolName, agent.StepRunning, subject)
		}),
		goai.WithOnToolCall(func(info goai.ToolCallInfo) {
			if errors.Is(info.Error, goai.ErrUnknownTool) {
				step(info.ToolCallID, info.ToolName, agent.StepUnavailable, "")
				return
			}
			mu.Lock()
			subject := subjects[info.ToolCallID]
			mu.Unlock()
			state := agent.StepDone
			if info.Error != nil {
				state = agent.StepFailed
			}
			step(info.ToolCallID, info.ToolName, state, subject)
		}),
	)
	res := Result{Done: Done{Model: req.Model}}
	if err != nil {
		res.Done.Code, res.Done.Failed = failure(err, req.Key)
		return r.finish(ctx, req, holder, res)
	}
	var text strings.Builder
	var counted tally
	for chunk := range stream.Stream() {
		if chunk.Type == provider.ChunkText && chunk.Text != "" {
			text.WriteString(chunk.Text)
			r.emit(Event{Chat: req.Chat, Kind: "text", Text: chunk.Text})
		}
		counted.add(chunk)
	}
	res.Text = text.String()
	if ctx.Err() != nil {
		// Stopped: the stream ends before the library's own loop has, and
		// its result is still being written, so it is never read.
		res.Done.Sent, res.Done.Received, res.Done.Prompt = counted.used.InputTokens, counted.used.OutputTokens, counted.prompt
		return r.finish(ctx, req, holder, res)
	}
	out := stream.Result()
	res.Done.Sent, res.Done.Received = out.TotalUsage.InputTokens, out.TotalUsage.OutputTokens
	if n := len(out.Steps); n > 0 {
		res.Done.Prompt = out.Steps[n-1].Usage.InputTokens
	}
	res.Done.StepLimit = out.StepsExhausted
	if err := stream.Err(); err != nil {
		res.Done.Code, res.Done.Failed = failure(err, req.Key)
	}
	if res.Done.Failed == "" {
		res.Messages = out.ResponseMessages
	}
	return r.finish(ctx, req, holder, res)
}

// finish ends the reply: Stop noted, claims given back, the reply kept, then
// the window told. A reply that reached its step limit pauses instead, keeping
// its claims.
func (r *Replier) finish(ctx context.Context, req Request, holder string, res Result) Result {
	if ctx.Err() != nil {
		// The library does not report a Stop: the reply's context says it.
		res.Done.Stopped = true
		res.Done.Failed, res.Done.Code = "", ""
	}
	res.Done.Paused = res.Done.StepLimit && !res.Done.Stopped && res.Done.Failed == ""
	if r.Claims != nil && !res.Done.Paused {
		res.Done.Released = r.Claims.ReleaseHolder(holder)
	}
	if r.keep != nil {
		r.keep(res)
	}
	done := res.Done
	r.emit(Event{Chat: req.Chat, Kind: "done", Done: &done})
	return res
}

// guardDrawing lets a broken diagram go back to the model at most twice in
// one reply: each failure shows the checking line, and after the last the
// chat shows the error and further drawing is refused without compiling.
func (r *Replier) guardDrawing(tools []goai.Tool, chat string) []goai.Tool {
	failures := 0
	var mu sync.Mutex
	for i, t := range tools {
		if t.Name != "draw_diagram" {
			continue
		}
		run := t.Execute
		tools[i].Execute = func(ctx context.Context, input json.RawMessage) (string, error) {
			mu.Lock()
			gaveUp := failures > drawRetries
			mu.Unlock()
			if gaveUp {
				return "", errors.New("The diagram still did not compile after two retries, so nothing was placed. Stop drawing and tell the user what is wrong.")
			}
			out, err := run(ctx, input)
			if err == nil {
				mu.Lock()
				failures = 0
				mu.Unlock()
				return out, nil
			}
			mu.Lock()
			failures++
			n := failures
			mu.Unlock()
			if n <= drawRetries {
				r.emit(Event{Chat: chat, Kind: "note", Note: NoteChecking})
			} else {
				r.emit(Event{Chat: chat, Kind: "note", Note: NoteDiagramBroken, Args: []string{err.Error()}})
			}
			return out, err
		}
	}
	return tools
}

// failure is why the model could not answer: a code the window words, and
// the cause as the service or the system gave it, with the key taken out.
func failure(err error, key string) (string, string) {
	var api *goai.APIError
	if errors.As(err, &api) {
		code := model.Classify(api.StatusCode, api.Message+" "+api.ResponseBody)
		if code == "" {
			code = model.ErrUnreachable
		}
		return code, model.Scrub(api.Message, key)
	}
	return model.ErrUnreachable, model.Scrub(err.Error(), key)
}

// languageModel is the model a request goes to: online with its key, or
// on this computer.
func languageModel(client *http.Client, online bool, service, address, name, key string) provider.LanguageModel {
	if online {
		return model.OnlineChat(client, service, address, name, key)
	}
	return model.Chat(client, address, name)
}

// tally counts a reply's tokens as its chunks tell them: each step's, then
// the whole reply's at its end. prompt is the size of the last request whose
// size is known: a step stopped part way can be reported finished with none.
type tally struct {
	used   provider.Usage
	prompt int
}

func (c *tally) add(chunk provider.StreamChunk) {
	switch chunk.Type {
	case provider.ChunkStepFinish:
		if source, _ := chunk.Metadata["stepSource"].(string); source == "goai" {
			c.used.InputTokens += chunk.Usage.InputTokens
			c.used.OutputTokens += chunk.Usage.OutputTokens
			if chunk.Usage.InputTokens > 0 {
				c.prompt = chunk.Usage.InputTokens
			}
		}
	case provider.ChunkFinish:
		c.used = chunk.Usage
	}
}
