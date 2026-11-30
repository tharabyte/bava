package e2e_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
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

// A walk's online model: the stand-in refuses any key but the walk's.
func TestStandInRefusesAWrongKey(t *testing.T) {
	s := e2e.NewService(e2e.Options{Quit: func(int) {}})
	t.Cleanup(s.StopModel)
	address := s.Model()
	ask := func(key string) int {
		req, _ := http.NewRequest(http.MethodGet, address+"/v1/models", nil)
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := ask(e2e.WalkKey); got != http.StatusOK {
		t.Fatalf("the walk's key: %d", got)
	}
	if got := ask("wrong"); got != http.StatusUnauthorized {
		t.Fatalf("a wrong key: %d", got)
	}
	if got := ask(""); got != http.StatusOK {
		t.Fatalf("no key, as a local app is asked: %d", got)
	}
}

// A walk's nokey step: no file in Bava's settings or chats holds the text.
func TestNoKeyStepSearchesBavasFolders(t *testing.T) {
	dir := t.TempDir()
	s := e2e.NewService(e2e.Options{Quit: func(int) {}, StateDirs: func() []string { return []string{dir} }})
	if failure := s.NoKey(e2e.WalkKey); failure != "" {
		t.Fatalf("an empty folder: %s", failure)
	}
	_ = os.MkdirAll(filepath.Join(dir, "bava"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "bava", "settings.json"), []byte(`{"x":"`+e2e.WalkKey+`"}`), 0o644)
	if failure := s.NoKey(e2e.WalkKey); !strings.Contains(failure, "settings.json") {
		t.Fatalf("a file holding the key: %q", failure)
	}
}
