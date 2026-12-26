package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/secrets"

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

func onlineService(t *testing.T, safe secrets.Safe, consent bool) (*ModelService, *config.Settings) {
	settings := config.Defaults()
	settings.AIConsent = consent
	s := NewModelServiceWith(ModelServiceOptions{Keys: NewKeys(safe), Settings: func() config.Settings { return settings }})
	return s, &settings
}

func TestAddOnlineNeedsConsent(t *testing.T) {
	s, _ := onlineService(t, secrets.NewMemory(), false)
	got := s.AddOnline(config.OnlineModel{Name: "Work", Service: "openai", Address: "https://api.openai.com/v1", Model: "gpt-x"}, "sk-secret")
	if got.Problem != ProblemNoConsent || got.ID != "" {
		t.Fatalf("added without consent: %+v", got)
	}
}

// Nothing reaches an online service before the user agrees: not even a key
// to check.
func TestCheckKeyNeedsConsent(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer srv.Close()
	s, settings := onlineService(t, secrets.NewMemory(), false)
	if got := s.CheckKey("openai", srv.URL, "sk-x", false); got.Problem != ProblemNoConsent || called {
		t.Fatalf("checked without consent: %+v, called %v", got, called)
	}
	// The box ticked in the form, or consent already given: the check goes.
	if s.CheckKey("openai", srv.URL, "sk-x", true); !called {
		t.Fatal("the box was ticked, and nothing was checked")
	}
	called = false
	settings.AIConsent = true
	if s.CheckKey("openai", srv.URL, "sk-x", false); !called {
		t.Fatal("consent was given, and nothing was checked")
	}
}

func TestKeyGoesToTheSafeOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("APPDATA", filepath.Join(home, "appdata"))
	safe := secrets.NewMemory()
	s, settings := onlineService(t, safe, true)
	const key = "sk-very-secret-key-0042"
	added := s.AddOnline(config.OnlineModel{Name: "Work", Service: "openai", Address: "https://api.openai.com/v1", Model: "gpt-x"}, key)
	if added.Problem != "" || added.ID == "" || !added.Kept {
		t.Fatalf("add %+v", added)
	}
	if got, _ := safe.Get("online:" + added.ID); got != key {
		t.Fatalf("the safe holds %q", got)
	}
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: added.ID, Name: "Work", Service: "openai", Address: "https://api.openai.com/v1", Model: "gpt-x"})
	path, _ := config.Path()
	if err := config.SaveTo(path, *settings); err != nil {
		t.Fatal(err)
	}
	_ = filepath.WalkDir(home, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if raw, _ := os.ReadFile(p); strings.Contains(string(raw), key) {
				t.Errorf("%s holds the key", p)
			}
		}
		return nil
	})
}

func TestRemoveDeletesItsKey(t *testing.T) {
	safe := secrets.NewMemory()
	s, _ := onlineService(t, safe, true)
	a := s.AddOnline(config.OnlineModel{Name: "A", Service: "openai", Model: "x"}, "key-a")
	b := s.AddOnline(config.OnlineModel{Name: "B", Service: "openai", Model: "y"}, "key-b")
	s.RemoveOnline(a.ID)
	if _, err := safe.Get("online:" + a.ID); err == nil {
		t.Fatal("the removed model's key stayed")
	}
	if got, _ := safe.Get("online:" + b.ID); got != "key-b" {
		t.Fatal("another model's key went")
	}
}

func TestWithdrawDeletesEveryKey(t *testing.T) {
	safe := secrets.NewMemory()
	s, settings := onlineService(t, safe, true)
	for _, name := range []string{"A", "B"} {
		added := s.AddOnline(config.OnlineModel{Name: name, Service: "openai", Model: "x"}, "key-"+name)
		settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: added.ID, Name: name})
	}
	s.Withdraw()
	for _, m := range settings.OnlineModels {
		if _, err := safe.Get("online:" + m.ID); err == nil {
			t.Fatalf("%s's key stayed", m.Name)
		}
	}
}

// noSafe is a system with no password safe.
type noSafe struct{}

func (noSafe) Get(string) (string, error) { return "", secrets.ErrNoSafe }
func (noSafe) Set(string, string) error   { return secrets.ErrNoSafe }
func (noSafe) Delete(string) error        { return secrets.ErrNoSafe }

func TestNoSafeKeepsTheKeyUntilQuit(t *testing.T) {
	keys := NewKeys(noSafe{})
	kept, err := keys.Set("m1", "key-1")
	if err != nil || kept {
		t.Fatalf("kept %v err %v", kept, err)
	}
	if got, err := keys.Get("m1"); err != nil || got != "key-1" {
		t.Fatalf("got %q %v", got, err)
	}
	keys.Delete("m1")
	if _, err := keys.Get("m1"); err == nil {
		t.Fatal("still there after Delete")
	}
}

func TestCheckKeyAnswersACode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	s, _ := onlineService(t, secrets.NewMemory(), true)
	got := s.CheckKey("openai", srv.URL, "wrong", true)
	if got.Problem != "badKey" || len(got.Models) != 0 {
		t.Fatalf("check %+v", got)
	}
}

// stuckSafe keeps a key it cannot delete.
type stuckSafe struct{ *secrets.Memory }

func (stuckSafe) Delete(string) error { return errors.New("the Keychain refused") }

func TestFailedDeleteIsReported(t *testing.T) {
	safe := stuckSafe{secrets.NewMemory()}
	s, settings := onlineService(t, safe, true)
	added := s.AddOnline(config.OnlineModel{Name: "A", Service: "openai", Model: "x"}, "key-a")
	settings.OnlineModels = []config.OnlineModel{{ID: added.ID}}
	if problem := s.RemoveOnline(added.ID); !strings.Contains(problem, "Keychain refused") {
		t.Fatalf("remove: %q", problem)
	}
	if problem := s.Withdraw(); !strings.Contains(problem, "Keychain refused") {
		t.Fatalf("withdraw: %q", problem)
	}
}

func TestCheckSavedKeyUsesTheKeyInTheSafe(t *testing.T) {
	var heard string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heard = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"gemini-flash"},{"id":"gemini-pro"}]}`))
	}))
	defer srv.Close()
	s, settings := onlineService(t, secrets.NewMemory(), true)
	added := s.AddOnline(config.OnlineModel{Name: "Gemini", Service: "google", Address: srv.URL, Model: "gemini-pro"}, "saved-key-7")
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: added.ID, Name: "Gemini", Service: "google", Address: srv.URL, Model: "gemini-pro"})
	got := s.CheckSavedKey(added.ID)
	if got.Problem != "" || len(got.Models) != 2 || got.Models[0] != "gemini-flash" {
		t.Fatalf("check %+v", got)
	}
	if heard != "Bearer saved-key-7" {
		t.Fatalf("the service heard %q", heard)
	}
}

func TestCheckSavedKeyWithoutAKey(t *testing.T) {
	s, settings := onlineService(t, secrets.NewMemory(), true)
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: "gone", Name: "Gemini", Service: "google", Address: "http://127.0.0.1:1", Model: "m"})
	if got := s.CheckSavedKey("gone"); got.Problem != ProblemNoKey {
		t.Fatalf("no key in the safe: %+v", got)
	}
	if got := s.CheckSavedKey("not-a-model"); got.Problem != ProblemNoKey {
		t.Fatalf("no such model: %+v", got)
	}
}

func TestCheckSavedKeyNeedsConsent(t *testing.T) {
	safe := secrets.NewMemory()
	s, settings := onlineService(t, safe, true)
	added := s.AddOnline(config.OnlineModel{Name: "Gemini", Service: "google", Address: "http://127.0.0.1:1", Model: "m"}, "k")
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: added.ID, Name: "Gemini", Service: "google", Address: "http://127.0.0.1:1", Model: "m"})
	settings.AIConsent = false
	if got := s.CheckSavedKey(added.ID); got.Problem != ProblemNoConsent {
		t.Fatalf("checked without consent: %+v", got)
	}
}

// flakySafe is a password safe that can be away (ErrNoSafe) and come back.
type flakySafe struct {
	*secrets.Memory
	away bool
}

func (f *flakySafe) Set(name, value string) error {
	if f.away {
		return secrets.ErrNoSafe
	}
	return f.Memory.Set(name, value)
}

// A key kept in memory while the safe was away went stale once the safe came
// back: a new key went to the safe and the old one went on being used.
func TestKeyChangedOnceTheSafeIsBackIsTheOneUsed(t *testing.T) {
	safe := &flakySafe{Memory: secrets.NewMemory(), away: true}
	keys := NewKeys(safe)
	if kept, _ := keys.Set("m1", "sk-old"); kept {
		t.Fatal("kept in a safe that is away")
	}
	safe.away = false
	if kept, err := keys.Set("m1", "sk-new"); !kept || err != nil {
		t.Fatalf("kept %v, err %v", kept, err)
	}
	if got, _ := keys.Get("m1"); got != "sk-new" {
		t.Fatalf("key used %q", got)
	}
}

// Connect waits as long as AI settings say, no longer and no shorter.
func TestModelWaitFollowsTheSetting(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(1500 * time.Millisecond):
		case <-r.Context().Done():
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]any{"id": "slow"}}})
	}))
	defer srv.Close()
	withWait := func(seconds int) *ModelService {
		return NewModelServiceWith(ModelServiceOptions{Settings: func() config.Settings {
			s := config.Defaults()
			s.ModelWaitSeconds = seconds
			return s
		}})
	}
	if got := withWait(1).Connect(model.Ollama, srv.URL); got.Problem == "" {
		t.Fatalf("a 1.5 s answer with a 1 s wait: %+v, want a problem", got)
	}
	if got := withWait(3).Connect(model.Ollama, srv.URL); got.Problem != "" || len(got.Models) != 1 {
		t.Fatalf("a 1.5 s answer with a 3 s wait: %+v, want the model", got)
	}
}

// lockedSafe is a safe the user will not unlock: what it holds stays there,
// and nothing goes in.
type lockedSafe struct {
	*secrets.Memory
	// asked counts the times the user was asked to unlock it; nil counts none.
	asked *int
}

func (s lockedSafe) Get(name string) (string, error) {
	if _, err := s.Memory.Get(name); err != nil {
		return "", err
	}
	return "", secrets.ErrLocked
}

func (s lockedSafe) Set(string, string) error { return secrets.ErrLocked }

func (s lockedSafe) Delete(name string) error {
	if _, err := s.Memory.Get(name); err != nil {
		return nil
	}
	if s.asked != nil {
		*s.asked++
	}
	return secrets.ErrLocked
}

// The user leaves the safe locked: a key it holds is said to be locked, not
// gone, and is not reported deleted; a new key lasts until bava quits.
func TestAKeyInALockedSafe(t *testing.T) {
	safe := lockedSafe{Memory: secrets.NewMemory()}
	_ = safe.Memory.Set(keyName("m1"), "sk-1")
	s, settings := onlineService(t, safe, true)
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Service: "anthropic", Address: "https://example.invalid", Model: "x"}}
	if got := s.CheckSavedKey("m1"); got.Problem != ProblemKeysLocked {
		t.Errorf("CheckSavedKey = %+v, want keysLocked", got)
	}
	if got := s.RemoveOnline("m1"); got != ProblemKeysLocked {
		t.Errorf("RemoveOnline = %q, want keysLocked: the key is still there", got)
	}
	if got := s.Withdraw(); got != ProblemKeysLocked {
		t.Errorf("Withdraw = %q, want keysLocked: the key is still there", got)
	}
	added := s.AddOnline(config.OnlineModel{Name: "n"}, "sk-2")
	if added.Problem != "" || added.Kept {
		t.Fatalf("AddOnline = %+v, want it added, not kept", added)
	}
	if got, err := s.keys.Get(added.ID); err != nil || got != "sk-2" {
		t.Errorf("the new key: %q, %v", got, err)
	}
	if got := s.RemoveOnline(added.ID); got != "" {
		t.Errorf("RemoveOnline of a key held in memory = %q", got)
	}
}

// AI settings list the services in this order, Other last with no address
// for the user to fill in; every named one comes with its own address.
func TestModelServiceListsTheServicesInOrder(t *testing.T) {
	got := NewModelService(nil).Services()
	want := []string{"openai", "anthropic", "google", "openrouter", "mistral", "xai", "deepseek", "other"}
	ids := make([]string, 0, len(got))
	for _, s := range got {
		ids = append(ids, s.ID)
	}
	if strings.Join(ids, " ") != strings.Join(want, " ") {
		t.Fatalf("services %v, want %v", ids, want)
	}
	for _, s := range got {
		if s.Name == "" || (s.Format != model.FormatCommon && s.Format != model.FormatAnthropic) {
			t.Errorf("service %+v has no name or an unknown format", s)
		}
		if named := s.ID != model.Other; named != strings.HasPrefix(s.Address, "https://") {
			t.Errorf("service %s address %q", s.ID, s.Address)
		}
	}
}

// Withdraw with the safe locked asks once, not for every model, and a key
// that was never in the safe stays with its model, which stays too.
func TestWithdrawWithTheSafeLockedAsksOnce(t *testing.T) {
	asked := 0
	safe := lockedSafe{Memory: secrets.NewMemory(), asked: &asked}
	s, settings := onlineService(t, safe, true)
	added := s.AddOnline(config.OnlineModel{Name: "n"}, "sk-new")
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: added.ID})
	for _, id := range []string{"a", "b", "c"} {
		_ = safe.Memory.Set(keyName(id), "sk-"+id)
		settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: id})
	}
	if got := s.Withdraw(); got != ProblemKeysLocked {
		t.Errorf("Withdraw = %q, want keysLocked", got)
	}
	if asked != 1 {
		t.Errorf("the user was asked %d times, want once", asked)
	}
	if key, err := s.keys.Get(added.ID); err != nil || key != "sk-new" {
		t.Errorf("the key of a model that stays: %q, %v", key, err)
	}
}

// goneSafe held keys once, and cannot be reached now.
type goneSafe struct{ noSafe }

// The safe cannot be reached: the model goes, and the user is told that a
// key kept there earlier stays. Not for a key that never was in it.
func TestRemovingAModelWhoseSafeIsGoneSaysItsKeyMayStay(t *testing.T) {
	s, settings := onlineService(t, goneSafe{}, true)
	settings.OnlineModels = []config.OnlineModel{{ID: "old"}}
	if got := s.RemoveOnline("old"); got != ProblemKeyMayStay {
		t.Errorf("RemoveOnline = %q, want keyMayStay", got)
	}
	if got := s.Withdraw(); got != ProblemKeyMayStay {
		t.Errorf("Withdraw = %q, want keyMayStay", got)
	}
	added := s.AddOnline(config.OnlineModel{Name: "n"}, "sk-new")
	if got := s.RemoveOnline(added.ID); got != "" {
		t.Errorf("RemoveOnline of a key kept in memory = %q, want nothing to say", got)
	}
	if _, err := s.keys.Get(added.ID); err == nil {
		t.Error("its key stayed")
	}
}

// awaySafe is there, and does not answer.
type awaySafe struct{ noSafe }

func (awaySafe) Get(string) (string, error) { return "", secrets.ErrNoAnswer }
func (awaySafe) Set(string, string) error   { return secrets.ErrNoAnswer }
func (awaySafe) Delete(string) error        { return secrets.ErrNoAnswer }

// A safe that did not answer is not a key that is gone: adding the model
// again would leave a second key in it.
func TestASafeThatDoesNotAnswerIsNotAMissingKey(t *testing.T) {
	s, settings := onlineService(t, awaySafe{}, true)
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Service: "anthropic", Address: "https://example.invalid", Model: "x"}}
	if got := s.CheckSavedKey("m1"); got.Problem != ProblemKeysAway {
		t.Errorf("CheckSavedKey = %+v, want keysAway", got)
	}
	if got := s.AddOnline(config.OnlineModel{Name: "n"}, "sk"); got.Problem != ProblemKeysAway {
		t.Errorf("AddOnline = %+v, want keysAway", got)
	}
	if got := s.RemoveOnline("m1"); got != ProblemKeysAway {
		t.Errorf("RemoveOnline = %q, want keysAway: the key may be there", got)
	}
}
