package chat

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tharabyte/bava/internal/agent"
)

// atDone is a conversation whose window looks at the chat's file the moment
// it is told "done": look gets the chat's last line then.
func atDone(t *testing.T, s *standIn, look func(last Record, done Done)) (*Conversation, Settings) {
	t.Helper()
	store := Store{Dir: t.TempDir()}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0))}
	c.Replier = &Replier{Look: []agent.Tool{echo("read_page", false)}, Claims: agent.NewClaims(nil), Emit: func(e Event) {
		if e.Kind != "done" {
			return
		}
		recs, err := store.Read("/S", c.ID)
		if err != nil || len(recs) == 0 {
			t.Errorf("the chat at done: %d lines, %v", len(recs), err)
			return
		}
		look(recs[len(recs)-1], *e.Done)
	}}
	return c, Settings{Address: serveStandIn(t, s), Model: "m", Room: 1 << 20}
}

func TestTheAnswerIsInTheFileBeforeDone(t *testing.T) {
	paused := Record{Kind: KindReply, At: at(1), Done: &Done{Paused: true, StepLimit: true}}
	asked := Record{Kind: KindUser, At: at(0), Text: "Why?"}
	for name, run := range map[string]struct {
		before []Record
		answer func(*Conversation, Settings) (Result, error)
	}{
		"Send": {nil, func(c *Conversation, set Settings) (Result, error) {
			return c.Send(context.Background(), Outgoing{Text: "Why?"}, set)
		}},
		"Retry": {[]Record{asked}, func(c *Conversation, set Settings) (Result, error) {
			return c.Retry(context.Background(), set, nil)
		}},
		"Continue": {[]Record{asked, paused}, func(c *Conversation, set Settings) (Result, error) {
			return c.Continue(context.Background(), set)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			told := 0
			c, set := atDone(t, &standIn{turns: []turn{{words: []string{"Because."}}}}, func(last Record, _ Done) {
				told++
				if last.Kind != KindReply || last.Text != "Because." || len(last.Messages) == 0 {
					t.Errorf("the last line at done: %+v", last)
				}
			})
			for _, r := range run.before {
				if err := c.Store.Append("/S", c.ID, r); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := run.answer(c, set); err != nil {
				t.Fatal(err)
			}
			if told != 1 {
				t.Fatalf("done was told %d times", told)
			}
			recs, _ := c.Store.Read("/S", c.ID)
			if want := max(len(run.before), 1) + 1; len(recs) != want {
				t.Fatalf("%d lines, not %d: the answer is kept once", len(recs), want)
			}
		})
	}
}

// However a reply ends, its line is there before the window hears of it.
func TestAReplyCutShortIsInTheFileBeforeDone(t *testing.T) {
	for name, run := range map[string]struct {
		turn  turn
		ended func(Done) bool
	}{
		"stopped":             {turn{words: []string{"I'll ", "add"}, hold: true}, func(d Done) bool { return d.Stopped }},
		"failed":              {turn{}, func(d Done) bool { return d.Failed != "" }},
		"paused at its limit": {turn{calls: []call{{"read_page", `{"path":"Notes.md"}`}}}, func(d Done) bool { return d.Paused }},
	} {
		t.Run(name, func(t *testing.T) {
			told := 0
			c, set := atDone(t, &standIn{turns: []turn{run.turn}}, func(last Record, done Done) {
				told++
				if !run.ended(done) {
					t.Errorf("done %+v", done)
				}
				if last.Kind != KindReply || last.Done == nil || !run.ended(*last.Done) {
					t.Errorf("the last line at done: %+v", last)
				}
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch name {
			case "stopped":
				emit := c.Replier.Emit
				c.Replier.Emit = func(e Event) {
					if e.Kind == "text" {
						cancel()
					}
					emit(e)
				}
			case "failed":
				// Nothing answers there.
				set.Address = "http://127.0.0.1:1"
			}
			if _, err := c.Send(ctx, Outgoing{Text: "Hi"}, set); err != nil {
				t.Fatal(err)
			}
			if told != 1 {
				t.Fatalf("done was told %d times", told)
			}
		})
	}
}

// An answer that cannot be written still ends: the window is told "done"
// and the failure is the caller's to tell after it.
func TestDoneIsToldWhenTheAnswerCannotBeWritten(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	ev := &events{}
	s := &standIn{turns: []turn{{words: []string{"Because."}}}}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0)), Replier: replier(ev, nil, nil, nil)}
	path := filepath.Join(store.folder("/S"), c.ID+".jsonl")
	// The question is kept; then a folder takes the file's place.
	s.onRequest = func() {
		if err := os.Remove(path); err != nil {
			t.Error(err)
		}
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Error(err)
		}
	}
	res, err := c.Send(context.Background(), Outgoing{Text: "Why?"}, Settings{Address: serveStandIn(t, s), Model: "m", Room: 1 << 20})
	if err == nil {
		t.Fatal("no error for an answer that was not written")
	}
	if res.Text != "Because." {
		t.Fatalf("answered %+v", res)
	}
	if done := ev.of("done"); len(done) != 1 {
		t.Fatalf("done was told %d times", len(done))
	}
}
