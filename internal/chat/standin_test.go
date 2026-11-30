package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// turn is one answer the stand-in model app gives: words, or tool calls.
type turn struct {
	words []string
	calls []call
	// hold keeps the answer open after its first word until the request
	// ends, for Stop.
	hold bool
}

type call struct {
	name string
	args string
}

// standIn answers the common format's chat in turns, streaming each, and
// keeps every request it was sent. Past its turns it repeats the last.
type standIn struct {
	mu       sync.Mutex
	turns    []turn
	requests []map[string]any
	ended    chan struct{}
	// onRequest runs as each request arrives.
	onRequest func()
}

func (s *standIn) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v1/chat/completions" {
		http.NotFound(w, r)
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if s.onRequest != nil {
		s.onRequest()
	}
	s.mu.Lock()
	n := len(s.requests)
	s.requests = append(s.requests, body)
	t := s.turns[min(n, len(s.turns)-1)]
	s.mu.Unlock()

	if stream, _ := body["stream"].(bool); !stream {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "r", "object": "chat.completion", "model": "m",
			"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": strings.Join(t.words, "")}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 50, "completion_tokens": 20}})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	flush := w.(http.Flusher)
	send := func(v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flush.Flush()
	}
	chunk := func(delta map[string]any, finish any) map[string]any {
		return map[string]any{"id": "r", "object": "chat.completion.chunk", "model": "m",
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}}
	}
	for i, word := range t.words {
		send(chunk(map[string]any{"role": "assistant", "content": word}, nil))
		if t.hold && i == 0 {
			<-r.Context().Done()
			if s.ended != nil {
				close(s.ended)
			}
			return
		}
	}
	finish := "stop"
	if len(t.calls) > 0 {
		finish = "tool_calls"
		var calls []any
		for i, c := range t.calls {
			calls = append(calls, map[string]any{"index": i, "id": fmt.Sprintf("call_%d_%d", n, i), "type": "function",
				"function": map[string]any{"name": c.name, "arguments": c.args}})
		}
		send(chunk(map[string]any{"role": "assistant", "tool_calls": calls}, nil))
	}
	send(chunk(map[string]any{}, finish))
	send(map[string]any{"id": "r", "object": "chat.completion.chunk", "model": "m", "choices": []any{},
		"usage": map[string]any{"prompt_tokens": 100 + n, "completion_tokens": 10}})
	fmt.Fprint(w, "data: [DONE]\n\n")
	flush.Flush()
}

func (s *standIn) sent() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.requests...)
}

func serveStandIn(t *testing.T, s *standIn) string {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return srv.URL
}

// events collects what a reply tells the window.
type events struct {
	mu   sync.Mutex
	list []Event
}

func (e *events) emit(ev Event) {
	e.mu.Lock()
	e.list = append(e.list, ev)
	e.mu.Unlock()
}

func (e *events) of(kind string) []Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []Event
	for _, ev := range e.list {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

func (e *events) wait(t *testing.T, kind string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(e.of(kind)) == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("no %s event", kind)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
