package model

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/zendev-sh/goai"
)

const testKey = "sk-test-0123456789abcdef"

// service is a stand-in online service: it lists models for the right key
// and answers chats, in the common format or Anthropic's.
type service struct {
	mu       sync.Mutex
	format   string
	models   []map[string]any
	headers  []http.Header
	paths    []string
	statuses map[string]int
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.headers = append(s.headers, r.Header.Clone())
	s.paths = append(s.paths, r.URL.Path)
	s.mu.Unlock()
	key := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.format == FormatAnthropic {
		key = r.Header.Get("x-api-key")
	}
	if key != testKey {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"invalid key"}}`)
		return
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/models"):
		_ = json.NewEncoder(w).Encode(map[string]any{"data": s.models})
	case strings.HasSuffix(r.URL.Path, "/chat/completions"):
		var body struct {
			Stream bool `json:"stream"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if !body.Stream {
			fmt.Fprint(w, `{"id":"r","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"Hello."},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"content":"Hello."}}]}`+"\n\n")
		fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	case strings.HasSuffix(r.URL.Path, "/messages"):
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range []string{
			`{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","content":[],"model":"claude-x","usage":{"input_tokens":12,"output_tokens":0}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello from Claude."}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}`,
			`{"type":"message_stop"}`,
		} {
			var v map[string]any
			_ = json.Unmarshal([]byte(ev), &v)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", v["type"], ev)
		}
	default:
		http.NotFound(w, r)
	}
}

func (s *service) seen() ([]http.Header, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]http.Header(nil), s.headers...), append([]string(nil), s.paths...)
}

func serveService(t *testing.T, s *service) string {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestServicesAndTheirAddresses(t *testing.T) {
	want := map[string]string{
		OpenAI: "https://api.openai.com/v1", Anthropic: "https://api.anthropic.com", Google: "https://generativelanguage.googleapis.com/v1beta/openai",
		OpenRouter: "https://openrouter.ai/api/v1", Mistral: "https://api.mistral.ai/v1", XAI: "https://api.x.ai/v1", DeepSeek: "https://api.deepseek.com/v1", Other: "",
	}
	var ids []string
	for _, s := range Services() {
		ids = append(ids, s.ID)
		if s.Address != want[s.ID] {
			t.Errorf("%s: %q, want %q", s.ID, s.Address, want[s.ID])
		}
		if (s.Format == FormatAnthropic) != (s.ID == Anthropic) {
			t.Errorf("%s: format %s", s.ID, s.Format)
		}
	}
	if strings.Join(ids, ",") != "openai,anthropic,google,openrouter,mistral,xai,deepseek,other" {
		t.Fatalf("order %v", ids)
	}
}

func TestCheckKeyListsModelsInEachFormat(t *testing.T) {
	common := &service{format: FormatCommon, models: []map[string]any{{"id": "gpt-x"}, {"id": "gpt-y"}}}
	anth := &service{format: FormatAnthropic, models: []map[string]any{{"id": "claude-x", "type": "model"}}}
	got, err := CheckKey(context.Background(), nil, OpenAI, serveService(t, common), testKey)
	if err != nil || len(got.Models) != 2 || got.Models[0] != "gpt-x" {
		t.Fatalf("common: %+v %v", got, err)
	}
	got, err = CheckKey(context.Background(), nil, Anthropic, serveService(t, anth), testKey)
	if err != nil || len(got.Models) != 1 || got.Models[0] != "claude-x" {
		t.Fatalf("anthropic: %+v %v", got, err)
	}
	h, paths := anth.seen()
	if h[0].Get("x-api-key") != testKey || h[0].Get("anthropic-version") == "" || paths[0] != "/v1/models" {
		t.Fatalf("anthropic asked %v %v", h[0], paths)
	}
	if _, err := CheckKey(context.Background(), nil, OpenAI, serveService(t, common), "wrong"); !IsCode(err, ErrBadKey) {
		t.Fatalf("a wrong key: %v", err)
	}
}

func TestRoomFromOpenRouterElse128k(t *testing.T) {
	router := &service{format: FormatCommon, models: []map[string]any{{"id": "a/b", "context_length": 200000}, {"id": "c/d"}}}
	got, err := CheckKey(context.Background(), nil, OpenRouter, serveService(t, router), testKey)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rooms["a/b"] != 200000 || got.Rooms["c/d"] != 0 {
		t.Fatalf("rooms %v", got.Rooms)
	}
	if RoomOf(got, "c/d") != OnlineRoom || RoomOf(got, "a/b") != 200000 {
		t.Fatal("room fallback")
	}
}

type hosts struct {
	mu   sync.Mutex
	seen []string
}

func (h *hosts) RoundTrip(r *http.Request) (*http.Response, error) {
	h.mu.Lock()
	h.seen = append(h.seen, r.URL.Host)
	h.mu.Unlock()
	return http.DefaultTransport.RoundTrip(r)
}

func TestOnlineChatSendsTheKeyOnlyToItsAddress(t *testing.T) {
	s := &service{format: FormatCommon}
	address := serveService(t, s)
	rec := &hosts{}
	m := OnlineChat(&http.Client{Transport: rec}, OpenAI, address, "gpt-x", testKey)
	res, err := goai.GenerateText(context.Background(), m, goai.WithPrompt("hi"), goai.WithMaxRetries(0))
	if err != nil || res.Text != "Hello." {
		t.Fatalf("%v %+v", err, res)
	}
	for _, host := range rec.seen {
		if host != strings.TrimPrefix(address, "http://") {
			t.Fatalf("called %s", host)
		}
	}
	h, _ := s.seen()
	if h[0].Get("Authorization") != "Bearer "+testKey {
		t.Fatalf("auth %q", h[0].Get("Authorization"))
	}
}

func TestAnthropicChatStreams(t *testing.T) {
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	t.Setenv("ANTHROPIC_API_KEY", "from-the-environment")
	s := &service{format: FormatAnthropic}
	m := OnlineChat(nil, Anthropic, serveService(t, s), "claude-x", testKey)
	stream, err := goai.StreamText(context.Background(), m, goai.WithPrompt("hi"), goai.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for piece := range stream.TextStream() {
		text.WriteString(piece)
	}
	if err := stream.Err(); err != nil || text.String() != "Hello from Claude." {
		t.Fatalf("%q %v", text.String(), err)
	}
	if h, _ := s.seen(); h[0].Get("x-api-key") != testKey {
		t.Fatal("the environment's key was sent")
	}
}

func TestNoRedirectWithAKey(t *testing.T) {
	elsewhere := &service{format: FormatCommon}
	other := serveService(t, elsewhere)
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirecting.Close)
	if _, err := CheckKey(context.Background(), nil, OpenAI, redirecting.URL, testKey); err == nil {
		t.Fatal("checked a key through a redirect")
	}
	if h, _ := elsewhere.seen(); len(h) != 0 {
		t.Fatal("the key followed a redirect")
	}
}
