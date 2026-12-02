package e2e

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// WalkModel is the one model the walk's stand-in model app offers.
const WalkModel = "walk-model"

// WalkAnswer is what the stand-in says once it has listed the pages.
const WalkAnswer = "The Space holds First page.md."

// WalkKey is the made-up key a walk adds an online model with; the
// stand-in refuses any other, and asked with none answers as a local app.
const WalkKey = "walk-key-not-a-real-key-7733"

// Model starts the stand-in model app the walk connects AI settings to,
// once, and answers its address. Walks never call a real model.
func (s *Service) Model() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.model != nil {
		return "http://" + s.model.Addr().String()
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return ""
	}
	s.model = ln
	go func() { _ = http.Serve(ln, http.HandlerFunc(standInModel)) }()
	return "http://" + ln.Addr().String()
}

// StopModel closes the stand-in model app.
func (s *Service) StopModel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.model != nil {
		_ = s.model.Close()
		s.model = nil
	}
}

// standInModel answers the common format: a model list, and chats that run
// list_pages first and then answer in words, streamed or whole.
func standInModel(w http.ResponseWriter, r *http.Request) {
	if auth := r.Header.Get("Authorization"); auth != "" && auth != "Bearer "+WalkKey {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"invalid key"}}`)
		return
	}
	switch r.URL.Path {
	case "/v1/models":
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []any{map[string]any{"id": WalkModel, "object": "model"}}})
		return
	case "/v1/chat/completions":
	default:
		http.NotFound(w, r)
		return
	}
	var body struct {
		Stream   bool `json:"stream"`
		Messages []struct {
			Role string `json:"role"`
		} `json:"messages"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	lastRole := ""
	if n := len(body.Messages); n > 0 {
		lastRole = body.Messages[n-1].Role
	}
	if !body.Stream {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "walk", "object": "chat.completion", "model": WalkModel,
			"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": WalkAnswer}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 20, "completion_tokens": 8}})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(v any) {
		raw, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", raw)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	chunk := func(delta map[string]any, finish any) map[string]any {
		return map[string]any{"id": "walk", "object": "chat.completion.chunk", "model": WalkModel,
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}}
	}
	finish := "stop"
	if lastRole == "tool" {
		for _, word := range strings.SplitAfter(WalkAnswer, " ") {
			send(chunk(map[string]any{"role": "assistant", "content": word}, nil))
		}
	} else {
		finish = "tool_calls"
		send(chunk(map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "walk-call", "type": "function",
			"function": map[string]any{"name": "list_pages", "arguments": "{}"}}}}, nil))
	}
	send(chunk(map[string]any{}, finish))
	send(map[string]any{"id": "walk", "object": "chat.completion.chunk", "model": WalkModel, "choices": []any{},
		"usage": map[string]any{"prompt_tokens": 120, "completion_tokens": 9}})
	fmt.Fprint(w, "data: [DONE]\n\n")
}

// NoKey searches bava's settings and chats for key: "" when no file holds
// it, else the first that does.
func (s *Service) NoKey(key string) string {
	if key == "" {
		return "no key to look for"
	}
	dirs := s.options.StateDirs
	if dirs == nil {
		return "no folders to search"
	}
	found := ""
	for _, dir := range dirs() {
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || found != "" {
				return nil
			}
			if raw, err := os.ReadFile(p); err == nil && strings.Contains(string(raw), key) {
				found = p
			}
			return nil
		})
	}
	if found != "" {
		return found + " holds the key"
	}
	return ""
}
