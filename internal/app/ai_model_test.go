package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tharabyte/bava/internal/model"
	"github.com/tharabyte/bava/internal/testutil"
)

func TestModelServiceConnectsAndReads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{"id": "qwen3:8b"}}})
		case "/api/ps":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []any{map[string]any{"name": "qwen3:8b", "context_length": 8192}}})
		case "/api/show":
			_ = json.NewEncoder(w).Encode(map[string]any{"capabilities": []any{"vision"}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	s := NewModelService(nil)
	got := s.Connect(model.Ollama, srv.URL)
	if got.Problem != "" || len(got.Models) != 1 || got.Models[0] != "qwen3:8b" {
		t.Fatalf("connect: %+v", got)
	}
	r := s.Read(model.Ollama, srv.URL, "qwen3:8b")
	if r.Room != 8192 || !r.RoomTold || r.Sees != model.SeesYes {
		t.Fatalf("read: %+v", r)
	}
	if s.UsualAddress(model.LMStudio) != "http://localhost:1234" {
		t.Fatal("usual address")
	}
}

func TestModelServiceSaysWhatWentWrong(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	address := srv.URL
	srv.Close()
	if got := NewModelService(nil).Connect(model.Ollama, address); got.Problem == "" || got.Models != nil {
		t.Fatalf("connect to nothing: %+v", got)
	}
}

func TestModelAnswersKeepTheirJSONKeys(t *testing.T) {
	testutil.AssertJSONKeys(t, ConnectResult{}, "models", "problem")
	testutil.AssertJSONKeys(t, model.Report{}, "room", "roomTold", "sees")
}
