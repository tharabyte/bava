package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/chat"
	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/secrets"
	"github.com/tharabyte/bava/internal/testutil"
)

// wordsApp answers every chat with the same words, streamed; held, it
// waits after the first word until the request ends.
func wordsApp(t *testing.T, held bool, words ...string) (string, *[]map[string]any) {
	var mu sync.Mutex
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		for i, word := range words {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": word}}}})
			fmt.Fprintf(w, "data: %s\n\n", b)
			w.(http.Flusher).Flush()
			if held && i == 0 {
				<-r.Context().Done()
				return
			}
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &bodies
}

type heard struct {
	mu   sync.Mutex
	list []chat.Event
}

func (h *heard) emit(e chat.Event) {
	h.mu.Lock()
	h.list = append(h.list, e)
	h.mu.Unlock()
}

func (h *heard) kind(k string) []chat.Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []chat.Event
	for _, e := range h.list {
		if e.Kind == k {
			out = append(out, e)
		}
	}
	return out
}

func (h *heard) wait(t *testing.T, k string) chat.Event {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if got := h.kind(k); len(got) > 0 {
			return got[0]
		}
		if time.Now().After(deadline) {
			t.Fatalf("never heard %s", k)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func textTool(name, text string) agent.Tool {
	return agent.Tool{
		Def: &mcp.Tool{Name: name, InputSchema: map[string]any{"type": "object"}},
		Handle: func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil
		},
	}
}

func chatService(t *testing.T, address string, h *heard) *ChatService {
	settings := config.Defaults()
	settings.LocalApp, settings.LocalAddress, settings.LocalModel = "ollama", address, "m"
	return NewChatService(ChatServiceOptions{
		Look:     []agent.Tool{textTool("list_pages", "Space: Shop\nNotes.md\n"), textTool("read_page", "v1\nb1 Notes")},
		Claims:   agent.NewClaims(nil),
		Store:    chat.Store{Dir: t.TempDir()},
		Settings: func() config.Settings { return settings },
		Emit:     h.emit,
		Choose:   func(kind string) (string, error) { return "/picked/" + kind, nil },
	})
}

func TestChatServiceAnswersAndKeepsTheChat(t *testing.T) {
	address, bodies := wordsApp(t, false, "Payments ", "are weekly.")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "How often?", Open: "Notes.md"}); problem != "" {
		t.Fatal(problem)
	}
	done := h.wait(t, "done")
	if done.Chat != id || done.Done.Failed != "" {
		t.Fatalf("done %+v", done)
	}
	list := s.Chats("/S")
	if len(list) != 1 || list[0].Name != "How often?" || list[0].Page != "Notes.md" {
		t.Fatalf("chats %+v", list)
	}
	open := s.Open("/S", id)
	if len(open.Records) != 2 || open.Records[1].Text != "Payments are weekly." {
		t.Fatalf("open %+v", open)
	}
	// The model read the outline first, and the open page went with the message.
	sent := fmt.Sprint((*bodies)[0]["messages"])
	if !strings.Contains(sent, "Notes.md") || !strings.Contains(sent, "Attached page Notes.md") {
		t.Fatalf("sent %s", sent)
	}
}

func TestChatServiceStops(t *testing.T) {
	address, _ := wordsApp(t, true, "I'll ", "add")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	_ = s.Send("/S", id, chat.Draft{Text: "Add it"})
	h.wait(t, "text")
	problem := s.Send("/S", id, chat.Draft{Text: "again"})
	// Stopped first: the stand-in holds the reply open until it ends.
	s.Stop(id)
	if problem != ProblemBusy {
		t.Fatalf("a second message while answering: %q", problem)
	}
	if done := h.wait(t, "done"); !done.Done.Stopped {
		t.Fatalf("done %+v", done)
	}
	// Its last write lands before the test's folder is removed.
	waitIdle(t, s, id)
}

func TestChatServiceNeedsAModel(t *testing.T) {
	h := &heard{}
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: config.Defaults, Emit: h.emit})
	if problem := s.Send("/S", s.New(), chat.Draft{Text: "hi"}); problem != ProblemNotSetUp {
		t.Fatalf("problem %q", problem)
	}
}

func TestChatServicePickedIsReadable(t *testing.T) {
	s := chatService(t, "http://localhost:1", &heard{})
	got, err := s.Pick("folder")
	if err != nil || got.Kind != "folder" || got.Name != "folder" || got.Path != "/picked/folder" {
		t.Fatalf("picked %+v %v", got, err)
	}
	if !s.opts.Picked.Has("/picked/folder") {
		t.Fatal("not readable after picking")
	}
}

func TestChatServiceRefusesWithoutAChatsFolder(t *testing.T) {
	s := chatService(t, "http://localhost:1", &heard{})
	s.opts.Store = chat.Store{}
	if problem := s.Send("/S", s.New(), chat.Draft{Text: "hi"}); problem != ProblemNoChatsFolder {
		t.Fatalf("problem %q", problem)
	}
}

func TestChatServiceAsksToPickAgain(t *testing.T) {
	s := chatService(t, "http://localhost:1", &heard{})
	draft := chat.Draft{Text: "look", Attach: []chat.Attachment{{Kind: "folder", Name: "orders-service", Path: "/old/orders-service"}}}
	if problem := s.Send("/S", s.New(), draft); problem != ProblemPickAgain+"orders-service" {
		t.Fatalf("problem %q", problem)
	}
}

func TestChatAnswersKeepTheirJSONKeys(t *testing.T) {
	testutil.AssertJSONKeys(t, OpenChat{}, "needsPicking", "records")
	testutil.AssertJSONKeys(t, chat.Info{}, "at", "busy", "id", "name", "page")
	// Filled, since keys left out when empty are not seen by the check.
	testutil.AssertJSONKeys(t, chat.Attachment{Kind: "selection", Name: "n", Path: "p", Text: "t"}, "kind", "name", "path", "text")
	testutil.AssertJSONKeys(t, chat.Draft{}, "attach", "open", "text")
	done := chat.Done{Sent: 1, Received: 2, Prompt: 3, Stopped: true, StepLimit: true, Paused: true, Failed: "x", Released: []string{"a"}, Model: "m", Code: "c"}
	testutil.AssertJSONKeys(t, chat.Event{Chat: "c1", Kind: "done", Text: "t", Step: &agent.Step{ID: "s1"}, Note: "n", Args: []string{"a"}, Done: &done},
		"args", "chat", "done", "kind", "note", "step", "text")
	testutil.AssertJSONKeys(t, done, "code", "failed", "model", "paused", "prompt", "received", "released", "sent", "stepLimit", "stopped")
}

func TestOnlineNeedsConsentAndKey(t *testing.T) {
	address, _ := wordsApp(t, false, "Hi.")
	settings := config.Defaults()
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Name: "Work", Service: "openai", Address: address, Model: "gpt-x", Room: 128000}}
	settings.ActiveModel = "m1"
	keys := NewKeys(secrets.NewMemory())
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: func() config.Settings { return settings }, Keys: keys, Emit: (&heard{}).emit})
	if problem := s.Send("/S", s.New(), chat.Draft{Text: "hi"}); problem != ProblemNoConsent {
		t.Fatalf("without consent: %q", problem)
	}
	settings.AIConsent = true
	if problem := s.Send("/S", s.New(), chat.Draft{Text: "hi"}); problem != ProblemNoKey {
		t.Fatalf("without a key: %q", problem)
	}
}

func TestActiveModelAnswers(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"content":"From the service."}}]}`+"\n\n"+`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	settings := config.Defaults()
	settings.AIConsent = true
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Name: "Work", Service: "openai", Address: srv.URL, Model: "gpt-x", Room: 128000}}
	settings.ActiveModel = "m1"
	keys := NewKeys(secrets.NewMemory())
	_, _ = keys.Set("m1", "sk-live")
	h := &heard{}
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: func() config.Settings { return settings }, Keys: keys, Emit: h.emit,
		Look: []agent.Tool{textTool("list_pages", "Space: S\n")}})
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "hi"}); problem != "" {
		t.Fatal(problem)
	}
	done := h.wait(t, "done")
	if done.Done.Model != "gpt-x" || done.Done.Failed != "" || gotAuth != "Bearer sk-live" {
		t.Fatalf("done %+v auth %q", done.Done, gotAuth)
	}
	recs := s.Open("/S", id).Records
	if raw, _ := json.Marshal(recs); strings.Contains(string(raw), "sk-live") {
		t.Fatal("the key reached the chat's file")
	}
}

func TestStopEndsAPausedReply(t *testing.T) {
	h := &heard{}
	s := chatService(t, "http://127.0.0.1:1", h)
	id := s.New()
	// A reply paused at its step limit still holds what it claimed.
	_ = s.opts.Claims.TakeFor("chat:"+id, "Notes.md")
	s.Stop(id)
	done := h.wait(t, "done")
	if !done.Done.Stopped || len(done.Done.Released) != 1 || done.Done.Released[0] != "Notes.md" {
		t.Fatalf("done %+v", done.Done)
	}
	if len(s.opts.Claims.Held()) != 0 {
		t.Fatalf("still held %v", s.opts.Claims.Held())
	}
}

func TestStopEndsAPausedReplyHoldingNothing(t *testing.T) {
	h := &heard{}
	s := chatService(t, "http://127.0.0.1:1", h)
	id := s.New()
	s.Stop(id)
	if done := h.wait(t, "done"); !done.Done.Stopped || done.Chat != id {
		t.Fatalf("done %+v", done)
	}
}

func TestContinueNeedsAChat(t *testing.T) {
	s := chatService(t, "http://127.0.0.1:1", &heard{})
	if problem := s.Continue("", s.New()); problem != ProblemNoSpace {
		t.Fatalf("problem %q", problem)
	}
}

func TestAReplyThatPanicsIsReportedAndEnds(t *testing.T) {
	address, _ := wordsApp(t, false, "never")
	h := &heard{}
	s := chatService(t, address, h)
	var mu sync.Mutex
	var reported []AppError
	s.opts.EmitError = func(e AppError) { mu.Lock(); reported = append(reported, e); mu.Unlock() }
	id := s.New()
	broken := func(ctx context.Context, c *chat.Conversation, set chat.Settings, p chat.Prepared) error {
		_ = s.opts.Claims.TakeFor("chat:"+id, "Notes.md")
		panic("a reply broke")
	}
	if problem := s.start("/S", id, broken, chat.Draft{Text: "Tidy"}); problem != "" {
		t.Fatal(problem)
	}
	done := h.wait(t, "done")
	if done.Done.Code != ProblemBroke || len(done.Done.Released) != 1 || done.Done.Released[0] != "Notes.md" {
		t.Fatalf("done %+v", done.Done)
	}
	if held := s.opts.Claims.Held(); len(held) != 0 {
		t.Fatalf("still held %v", held)
	}
	WaitForWork()
	mu.Lock()
	defer mu.Unlock()
	if len(reported) != 1 {
		t.Fatalf("reported %+v", reported)
	}
}

func TestDeleteRemovesAnIdleChat(t *testing.T) {
	address, _ := wordsApp(t, false, "Done.")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	_ = s.Send("/S", id, chat.Draft{Text: "Hi"})
	h.wait(t, "done")
	waitIdle(t, s, id)
	if problem := s.Delete("/S", id); problem != "" {
		t.Fatalf("problem %q", problem)
	}
	if list := s.Chats("/S"); len(list) != 0 {
		t.Fatalf("chats %+v", list)
	}
}

func TestDeleteRefusesAChatThatIsReplying(t *testing.T) {
	address, _ := wordsApp(t, true, "I'll ", "add")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	_ = s.Send("/S", id, chat.Draft{Text: "Add it"})
	h.wait(t, "text")
	problem := s.Delete("/S", id)
	busy := s.Chats("/S")
	s.Stop(id)
	// The reply writes the chat once more as it stops; the test's folder is
	// removed only after that.
	waitIdle(t, s, id)
	if problem != ProblemBusy {
		t.Fatalf("problem %q", problem)
	}
	if len(busy) != 1 || !busy[0].Busy {
		t.Fatalf("chats while replying %+v", busy)
	}
}

func TestDeleteRefusesAChatHoldingPages(t *testing.T) {
	address, _ := wordsApp(t, false, "Done.")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	_ = s.Send("/S", id, chat.Draft{Text: "Hi"})
	h.wait(t, "done")
	waitIdle(t, s, id)
	// A reply paused at its step limit still holds what it claimed.
	_ = s.opts.Claims.TakeFor("chat:"+id, "Notes.md")
	if problem := s.Delete("/S", id); problem != ProblemBusy {
		t.Fatalf("problem %q", problem)
	}
	if list := s.Chats("/S"); len(list) != 1 || !list[0].Busy {
		t.Fatalf("chats %+v", list)
	}
	s.Stop(id)
	if problem := s.Delete("/S", id); problem != "" {
		t.Fatalf("after Stop: %q", problem)
	}
}

// waitIdle waits for a reply's goroutine to let go of its chat.
func waitIdle(t *testing.T, s *ChatService, id string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		running := s.running[id] != nil
		s.mu.Unlock()
		if !running {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the reply never ended")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestDeleteNeedsASpaceAndAChatsFolder(t *testing.T) {
	s := chatService(t, "http://127.0.0.1:1", &heard{})
	if problem := s.Delete("", s.New()); problem != ProblemNoSpace {
		t.Fatalf("no Space: %q", problem)
	}
	bare := NewChatService(ChatServiceOptions{Settings: config.Defaults})
	if problem := bare.Delete("/S", bare.New()); problem != ProblemNoChatsFolder {
		t.Fatalf("no chats folder: %q", problem)
	}
}

func TestDeleteThatFailsAnswersACode(t *testing.T) {
	s := chatService(t, "http://127.0.0.1:1", &heard{})
	// A chat id the store refuses: what Go answers is a code, never a path.
	if problem := s.Delete("/S", "not-a-chat-id!"); problem != ProblemNotDeleted {
		t.Fatalf("problem %q", problem)
	}
}

func TestAChatBeingDeletedCannotStart(t *testing.T) {
	address, _ := wordsApp(t, false, "Done.")
	s := chatService(t, address, &heard{})
	id := s.New()
	s.mu.Lock()
	s.deleting[id] = true
	s.mu.Unlock()
	if problem := s.Send("/S", id, chat.Draft{Text: "Hi"}); problem != ProblemBusy {
		t.Fatalf("a chat being deleted started: %q", problem)
	}
}

// Editing turned off while a chat holds pages: they are given back at once.
func TestEditingTurnedOffGivesTheChatsPagesBack(t *testing.T) {
	h := &heard{}
	s := chatService(t, "http://127.0.0.1:1", h)
	claims := s.opts.Claims
	_ = claims.TakeFor("chat:a", "Notes.md")
	_ = claims.TakeFor(agent.Agent, "Plan.md")
	settings := config.Defaults()
	settings.AllowAIEdits = false
	s.settingsChanged(settings)
	if held := claims.Held(); len(held) != 1 || held[0] != "Plan.md" {
		t.Fatalf("held after editing was turned off: %v", held)
	}
}

// Consent withdrawn while an online model replies: the reply stops at once
// and says why; nothing more is sent.
func TestConsentWithdrawnStopsAnOnlineReply(t *testing.T) {
	address, bodies := wordsApp(t, true, "Thinking ", "more")
	settings := config.Defaults()
	settings.AIConsent = true
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Name: "Work", Service: "openai", Address: address, Model: "gpt-x", Room: 128000}}
	settings.ActiveModel = "m1"
	keys := NewKeys(secrets.NewMemory())
	_, _ = keys.Set("m1", "sk-live")
	h := &heard{}
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: func() config.Settings { return settings }, Keys: keys, Emit: h.emit,
		Look: []agent.Tool{textTool("list_pages", "Space: S\n")}})
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "hi"}); problem != "" {
		t.Fatal(problem)
	}
	// Ended before the stand-in closes, even when this test fails.
	t.Cleanup(func() { s.Stop(id); waitIdle(t, s, id) })
	h.wait(t, "text")
	withdrawn := settings
	withdrawn.AIConsent = false
	s.settingsChanged(withdrawn)
	if done := h.wait(t, "done"); !done.Done.Stopped {
		t.Fatalf("done %+v", done.Done)
	}
	notes := h.kind("note")
	if len(notes) == 0 || notes[len(notes)-1].Note != "onlineWithdrawn" {
		t.Fatalf("notes %+v", notes)
	}
	waitIdle(t, s, id)
	if len(*bodies) != 1 {
		t.Fatalf("sent %d requests", len(*bodies))
	}
}

// Consent left as it was, or a model on this computer: nothing stops.
func TestSettingsChangedLeavesALocalReply(t *testing.T) {
	address, _ := wordsApp(t, true, "Thinking ", "more")
	h := &heard{}
	s := chatService(t, address, h)
	id := s.New()
	_ = s.Send("/S", id, chat.Draft{Text: "hi"})
	h.wait(t, "text")
	settings := config.Defaults()
	s.settingsChanged(settings)
	// A reply a settings change stops is noted and cancelled before the
	// change returns: neither has happened.
	s.mu.Lock()
	running := s.running[id] != nil
	s.mu.Unlock()
	if !running || len(h.kind("note")) != 0 || len(h.kind("done")) != 0 {
		t.Fatal("a reply from this computer was stopped by a settings change")
	}
	s.Stop(id)
	h.wait(t, "done")
	waitIdle(t, s, id)
}

// onlineChats is a chat service answering with online model m1.
func onlineChats(t *testing.T, address string, h *heard, settings func() config.Settings) *ChatService {
	t.Helper()
	keys := NewKeys(secrets.NewMemory())
	_, _ = keys.Set("m1", "sk-live")
	return NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: settings, Keys: keys, Emit: h.emit, Claims: agent.NewClaims(nil),
		Look: []agent.Tool{textTool("list_pages", "Space: S\n")}})
}

func onlineSettings(address string) config.Settings {
	settings := config.Defaults()
	settings.AIConsent = true
	settings.OnlineModels = []config.OnlineModel{{ID: "m1", Name: "Work", Service: "openai", Address: address, Model: "gpt-x", Room: 128000}}
	settings.ActiveModel = "m1"
	return settings
}

// The online model removed, consent kept: its reply stops too.
func TestRemovingAnOnlineModelStopsItsReply(t *testing.T) {
	address, _ := wordsApp(t, true, "Thinking ", "more")
	settings := onlineSettings(address)
	h := &heard{}
	s := onlineChats(t, address, h, func() config.Settings { return settings })
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "hi"}); problem != "" {
		t.Fatal(problem)
	}
	t.Cleanup(func() { s.Stop(id); waitIdle(t, s, id) })
	h.wait(t, "text")
	removed := settings
	removed.OnlineModels = nil
	s.settingsChanged(removed)
	if done := h.wait(t, "done"); !done.Done.Stopped {
		t.Fatalf("done %+v", done.Done)
	}
}

// An online reply paused at its step limit holds its pages: consent
// withdrawn gives them back and ends it.
func TestConsentWithdrawnEndsAPausedOnlineReply(t *testing.T) {
	h := &heard{}
	settings := onlineSettings("http://127.0.0.1:1")
	s := onlineChats(t, "http://127.0.0.1:1", h, func() config.Settings { return settings })
	_ = s.opts.Claims.TakeFor("chat:p", "Notes.md")
	s.mu.Lock()
	s.online["p"] = onlineRun{model: "m1", space: t.TempDir()}
	s.mu.Unlock()
	withdrawn := settings
	withdrawn.AIConsent = false
	s.settingsChanged(withdrawn)
	if held := s.opts.Claims.Held(); len(held) != 0 {
		t.Fatalf("still held %v", held)
	}
	if done := h.kind("done"); len(done) != 1 || !done[0].Done.Stopped {
		t.Fatalf("done %+v", done)
	}
}

// Consent withdrawn while a message was starting, before the reply was
// counted as online: it is caught, and nothing is sent.
func TestConsentWithdrawnAsAReplyStartsSendsNothing(t *testing.T) {
	address, bodies := wordsApp(t, false, "Hello")
	settings := onlineSettings(address)
	reads := 0
	h := &heard{}
	s := onlineChats(t, address, h, func() config.Settings {
		reads++
		if reads == 1 {
			return settings
		}
		withdrawn := settings
		withdrawn.AIConsent = false
		return withdrawn
	})
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "hi"}); problem != ProblemNoConsent {
		t.Fatalf("problem %q", problem)
	}
	waitIdle(t, s, id)
	if len(*bodies) != 0 {
		t.Fatalf("sent %d requests", len(*bodies))
	}
}

// A chat with an online model whose key is in a safe that stayed locked says
// so, and sends nothing.
func TestAChatWithALockedKeySaysSo(t *testing.T) {
	address, _ := wordsApp(t, true, "never")
	settings := onlineSettings(address)
	safe := lockedSafe{Memory: secrets.NewMemory()}
	_ = safe.Memory.Set(keyName(settings.ActiveModel), "sk")
	h := &heard{}
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: func() config.Settings { return settings },
		Keys: NewKeys(safe), Emit: h.emit, Claims: agent.NewClaims(nil)})
	if problem := s.Send("/S", s.New(), chat.Draft{Text: "hi"}); problem != ProblemKeysLocked {
		t.Fatalf("Send = %q, want %q", problem, ProblemKeysLocked)
	}
}

// askingSafe asks the user before giving a key, and waits for the answer.
type askingSafe struct {
	*secrets.Memory
	asking, answer chan struct{}
}

func (s askingSafe) Get(name string) (string, error) {
	close(s.asking)
	<-s.answer
	return s.Memory.Get(name)
}

// Stop while the system asks the user to unlock the safe ends the message
// there: unlocked after all, nothing goes to the service.
func TestStopWhileTheSafeAsksSendsNothing(t *testing.T) {
	address, bodies := wordsApp(t, false, "Hello")
	settings := onlineSettings(address)
	safe := askingSafe{Memory: secrets.NewMemory(), asking: make(chan struct{}), answer: make(chan struct{})}
	_ = safe.Set(keyName(settings.ActiveModel), "sk")
	h := &heard{}
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Settings: func() config.Settings { return settings },
		Keys: NewKeys(safe), Emit: h.emit, Claims: agent.NewClaims(nil)})
	id := s.New()
	sent := make(chan string)
	go func() { sent <- s.Send("/S", id, chat.Draft{Text: "hi"}) }()
	<-safe.asking
	s.Stop(id)
	// Stopped at once, not when the question is answered.
	problem := <-sent
	close(safe.answer)
	if problem != "" {
		t.Errorf("Send = %q, want nothing: the user stopped it", problem)
	}
	waitIdle(t, s, id)
	if len(*bodies) != 0 {
		t.Errorf("sent %d requests", len(*bodies))
	}
	if done := h.kind("done"); len(done) != 1 || !done[0].Done.Stopped {
		t.Errorf("done %+v, want one, stopped", done)
	}
}

// While the system asks the user, whoever else needs the key waits for the
// same answer: two readings would ask twice. Afterwards it is read anew.
func TestAKeyIsAskedForOnce(t *testing.T) {
	safe := askingSafe{Memory: secrets.NewMemory(), asking: make(chan struct{}), answer: make(chan struct{})}
	_ = safe.Set(keyName("m1"), "sk")
	s := NewChatService(ChatServiceOptions{Store: chat.Store{Dir: t.TempDir()}, Keys: NewKeys(safe)})
	first := s.readKey("m1")
	<-safe.asking
	if s.readKey("m1") != first {
		t.Error("a second reading began while the first waits for the user")
	}
	close(safe.answer)
	<-first.done
	if first.key != "sk" || first.problem != "" {
		t.Errorf("read %q, %q", first.key, first.problem)
	}
	s.mu.Lock()
	left := len(s.reading)
	s.mu.Unlock()
	if left != 0 {
		t.Errorf("%d readings left behind", left)
	}
}

// A picture that cannot go with the message is refused by a code the window
// words, with the picture's name: too large, or gone or unreadable.
func TestAnAttachmentTooLargeIsACode(t *testing.T) {
	address, _ := wordsApp(t, true, "never")
	settings := onlineSettings(address)
	h := &heard{}
	s := onlineChats(t, address, h, func() config.Settings { return settings })
	dir := t.TempDir()
	big := filepath.Join(dir, "big.png")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, 11<<20); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "gone.png")
	s.opts.Picked.Add(big)
	s.opts.Picked.Add(gone)
	for _, c := range []struct{ path, want string }{
		{big, ProblemTooLarge + "big.png"},
		{gone, ProblemUnreadable + "gone.png"},
	} {
		draft := chat.Draft{Text: "look", Attach: []chat.Attachment{{Kind: "picture", Name: filepath.Base(c.path), Path: c.path}}}
		if problem := s.Send("/S", s.New(), draft); problem != c.want {
			t.Errorf("Send = %q, want %q", problem, c.want)
		}
	}
}

// Retry after a reply that failed answers the same message again: a second
// reply, with the message kept once.
func TestRetryAfterAFailedReplyGivesASecondReply(t *testing.T) {
	var mu sync.Mutex
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked++
		first := asked == 1
		mu.Unlock()
		if first {
			http.Error(w, "busy", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Weekly.\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	h := &heard{}
	s := chatService(t, srv.URL, h)
	id := s.New()
	if problem := s.Send("/S", id, chat.Draft{Text: "How often?"}); problem != "" {
		t.Fatal(problem)
	}
	if failed := h.wait(t, "done"); failed.Done.Failed == "" {
		t.Fatalf("the first reply did not fail: %+v", failed.Done)
	}
	waitIdle(t, s, id)
	if problem := s.Retry("/S", id, chat.Draft{}); problem != "" {
		t.Fatalf("Retry = %q", problem)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(h.kind("done")) < 2 {
		if time.Now().After(deadline) {
			t.Fatal("never heard the second reply end")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if again := h.kind("done")[1]; again.Done.Failed != "" {
		t.Fatalf("the retried reply failed: %+v", again.Done)
	}
	waitIdle(t, s, id)
	records := s.Open("/S", id).Records
	asks := 0
	for _, r := range records {
		if r.Kind == chat.KindUser {
			asks++
		}
	}
	if last := records[len(records)-1]; asks != 1 || last.Kind != chat.KindReply || last.Text != "Weekly." {
		t.Fatalf("records %+v", records)
	}
}
