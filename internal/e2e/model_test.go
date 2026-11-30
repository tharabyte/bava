package e2e_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/e2e"
)

// A walk's model step starts a stand-in model app on this computer: it
// offers one model, runs list_pages first, then answers in words.
func TestModelStepStartsAStandInModelApp(t *testing.T) {
	s := e2e.NewService(e2e.Options{Quit: func(int) {}})
	t.Cleanup(s.StopModel)
	address := s.Model()
	if !strings.HasPrefix(address, "http://127.0.0.1:") {
		t.Fatalf("address %q", address)
	}
	if again := s.Model(); again != address {
		t.Fatalf("a second step started another app: %q", again)
	}
	resp, err := http.Get(address + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Data []struct{ ID string } `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if len(list.Data) != 1 || list.Data[0].ID != e2e.WalkModel {
		t.Fatalf("models %+v", list)
	}

	ask := func(messages string) string {
		body := `{"model":"walk-model","stream":true,"messages":` + messages + `}`
		resp, err := http.Post(address+"/v1/chat/completions", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var all strings.Builder
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			all.WriteString(sc.Text())
		}
		return all.String()
	}
	if first := ask(`[{"role":"user","content":"What is in this Space?"}]`); !strings.Contains(first, `"list_pages"`) {
		t.Fatalf("first answer %s", first)
	}
	// The words stream one by one: the last of them closes the answer.
	if then := ask(`[{"role":"user","content":"x"},{"role":"tool","content":"Space: Smoke\nFirst page.md","tool_call_id":"c"}]`); !strings.Contains(then, `"content":"page.md."`) || strings.Contains(then, "tool_calls") {
		t.Fatalf("answer after the tool %s", then)
	}
}
