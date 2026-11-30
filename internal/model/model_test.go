package model

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// app is a stand-in model app: it answers the common format's model list
// and, when given, one app's own report.
type app struct {
	mu     sync.Mutex
	paths  []string
	models []string
	extra  map[string]any
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.paths = append(a.paths, r.Method+" "+r.URL.Path)
	a.mu.Unlock()
	if r.URL.Path == "/v1/models" {
		var data []map[string]any
		for _, m := range a.models {
			data = append(data, map[string]any{"id": m, "object": "model"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
		return
	}
	if answer, ok := a.extra[r.URL.Path]; ok {
		_ = json.NewEncoder(w).Encode(answer)
		return
	}
	http.NotFound(w, r)
}

func (a *app) called() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.paths...)
}

func serve(t *testing.T, a *app) string {
	t.Helper()
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestUsualAddresses(t *testing.T) {
	cases := map[string]string{Ollama: "http://localhost:11434", LMStudio: "http://localhost:1234", Other: ""}
	for kind, want := range cases {
		if got := UsualAddress(kind); got != want {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
}

func TestConnectListsTheModels(t *testing.T) {
	a := &app{models: []string{"qwen3:8b", "llama3.2:3b"}}
	address := serve(t, a)
	for _, typed := range []string{address, address + "/", address + "/v1", address + "/v1/"} {
		models, err := Connect(context.Background(), nil, typed)
		if err != nil {
			t.Fatalf("%s: %v", typed, err)
		}
		if strings.Join(models, ",") != "qwen3:8b,llama3.2:3b" {
			t.Fatalf("%s: models %v", typed, models)
		}
	}
}

func TestConnectSaysWhenNothingAnswers(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	address := srv.URL
	srv.Close()
	if _, err := Connect(context.Background(), nil, address); err == nil {
		t.Fatal("no error from a closed address")
	}
	if _, err := Connect(context.Background(), nil, "ftp://localhost:1"); err == nil {
		t.Fatal("no error for an address that is not http")
	}
	if _, err := Connect(context.Background(), nil, ""); err == nil {
		t.Fatal("no error for an empty address")
	}
}

func TestRoomFromEachApp(t *testing.T) {
	cases := []struct {
		name  string
		kind  string
		extra map[string]any
		room  int
		told  bool
	}{
		{"ollama loaded", Ollama, map[string]any{
			"/api/ps":   map[string]any{"models": []any{map[string]any{"name": "qwen3:8b", "model": "qwen3:8b", "context_length": 32768}}},
			"/api/show": map[string]any{"capabilities": []any{"completion", "tools"}},
		}, 32768, true},
		{"ollama not loaded", Ollama, map[string]any{
			"/api/ps":   map[string]any{"models": []any{}},
			"/api/show": map[string]any{"capabilities": []any{"completion"}},
		}, DefaultRoom, false},
		{"lm studio", LMStudio, map[string]any{
			"/api/v0/models": map[string]any{"data": []any{
				map[string]any{"id": "other", "loaded_context_length": 2048},
				map[string]any{"id": "qwen3:8b", "type": "llm", "max_context_length": 131072, "loaded_context_length": 16384},
			}},
		}, 16384, true},
		{"llama.cpp as other", Other, map[string]any{
			"/props": map[string]any{"default_generation_settings": map[string]any{"n_ctx": 8192}, "modalities": map[string]any{"vision": false}},
		}, 8192, true},
		{"says nothing", Other, nil, DefaultRoom, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			address := serve(t, &app{extra: c.extra})
			got := Read(context.Background(), nil, c.kind, address, "qwen3:8b")
			if got.Room != c.room || got.RoomTold != c.told {
				t.Fatalf("room %d told %v, want %d %v", got.Room, got.RoomTold, c.room, c.told)
			}
		})
	}
}

func TestSightFromEachApp(t *testing.T) {
	cases := []struct {
		name  string
		kind  string
		extra map[string]any
		sees  string
	}{
		{"ollama sees", Ollama, map[string]any{"/api/show": map[string]any{"capabilities": []any{"completion", "vision"}}}, SeesYes},
		{"ollama blind", Ollama, map[string]any{"/api/show": map[string]any{"capabilities": []any{"completion"}}}, SeesNo},
		{"lm studio sees", LMStudio, map[string]any{"/api/v0/models": map[string]any{"data": []any{map[string]any{"id": "qwen3:8b", "type": "vlm"}}}}, SeesYes},
		{"lm studio blind", LMStudio, map[string]any{"/api/v0/models": map[string]any{"data": []any{map[string]any{"id": "qwen3:8b", "type": "llm"}}}}, SeesNo},
		{"llama.cpp sees", Other, map[string]any{"/props": map[string]any{"modalities": map[string]any{"vision": true}}}, SeesYes},
		{"says nothing", Other, nil, SeesUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			address := serve(t, &app{extra: c.extra})
			if got := Read(context.Background(), nil, c.kind, address, "qwen3:8b").Sees; got != c.sees {
				t.Fatalf("sees %q, want %q", got, c.sees)
			}
		})
	}
}

// recorder notes every host a request goes to.
type recorder struct {
	mu    sync.Mutex
	hosts []string
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.hosts = append(r.hosts, req.URL.Host)
	r.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

func TestOnlyTheConnectedAddressIsCalled(t *testing.T) {
	a := &app{models: []string{"qwen3:8b"}, extra: map[string]any{
		"/api/ps":   map[string]any{"models": []any{}},
		"/api/show": map[string]any{"capabilities": []any{"vision"}},
	}}
	address := serve(t, a)
	rec := &recorder{}
	client := &http.Client{Transport: rec}
	if _, err := Connect(context.Background(), client, address); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{Ollama, LMStudio, Other} {
		Read(context.Background(), client, kind, address, "qwen3:8b")
	}
	host := strings.TrimPrefix(address, "http://")
	for _, h := range rec.hosts {
		if h != host {
			t.Fatalf("called %s, only %s was connected", h, host)
		}
	}
	if len(rec.hosts) == 0 {
		t.Fatal("nothing was called")
	}
}

func TestNothingIsCalledBeforeConnect(t *testing.T) {
	a := &app{models: []string{"qwen3:8b"}}
	address := serve(t, a)
	_ = UsualAddress(Ollama)
	_ = Chat(nil, address, "qwen3:8b")
	if got := a.called(); len(got) != 0 {
		t.Fatalf("called before Connect: %v", got)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	elsewhere := &app{models: []string{"elsewhere"}}
	other := serve(t, elsewhere)
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(redirecting.Close)
	if _, err := Connect(context.Background(), nil, redirecting.URL); err == nil {
		t.Fatal("connected through a redirect")
	}
	if got := elsewhere.called(); len(got) != 0 {
		t.Fatalf("followed a redirect to another address: %v", got)
	}
}
