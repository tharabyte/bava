package chat

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func turnOf(question, answer string, prompt int) []Record {
	return []Record{
		{Kind: KindUser, At: at(0), Text: question},
		{Kind: KindReply, At: at(0), Text: answer, Done: &Done{Prompt: prompt, Received: 10}},
	}
}

func TestSummarisesPastThreeQuarters(t *testing.T) {
	recs := turnOf("q", "a", 3000)
	// 3000 + 10 + 100 chars (25 tokens) = 3035, under 3072.
	if NeedsCompact(recs, 4096, 100) {
		t.Fatal("summarised under three quarters")
	}
	// 3000 + 10 + 400 chars (100 tokens) = 3110, past it.
	if !NeedsCompact(recs, 4096, 400) {
		t.Fatal("not summarised past three quarters")
	}
}

func TestNothingSummarisedUnderTheRoom(t *testing.T) {
	var recs []Record
	for i := 0; i < 5; i++ {
		recs = append(recs, turnOf("short question", "short answer", 200+i)...)
	}
	if NeedsCompact(recs, 4096, 50) {
		t.Fatal("a small chat was summarised")
	}
	// No reply counted yet: the lines themselves are estimated.
	if NeedsCompact([]Record{{Kind: KindUser, Text: "hi"}}, 4096, 10) {
		t.Fatal("a first message was summarised")
	}
	if !NeedsCompact([]Record{{Kind: KindUser, Text: strings.Repeat("x", 13000)}}, 4096, 10) {
		t.Fatal("an uncounted long chat was not")
	}
}

func TestKeepsTheNewestThatFitHalf(t *testing.T) {
	var recs []Record
	for i := 0; i < 4; i++ {
		// 1,000 tokens a turn: 400 characters asked, 3,600 answered.
		recs = append(recs, turnOf(strings.Repeat("q", 400), strings.Repeat("a", 3600), 0)...)
	}
	// Half of 4,096 holds two turns.
	if got := Split(recs, 4096); got != 4 {
		t.Fatalf("kept from line %d, want 4", got)
	}
	// Half of 1,024 holds none: everything is summarised.
	if got := Split(recs, 1024); got != len(recs) {
		t.Fatalf("kept from line %d, want %d", got, len(recs))
	}
}

func TestHistoryStartsFromTheSummary(t *testing.T) {
	recs := append(turnOf("old", "old answer", 0), turnOf("kept", "kept answer", 0)...)
	recs = append(recs, Record{Kind: KindCompact, Text: "We talked about old things.", Upto: 2})
	recs = append(recs, turnOf("new", "new answer", 0)...)
	var said []string
	for _, m := range History(recs) {
		said = append(said, m.Content[0].Text)
	}
	got := strings.Join(said, "|")
	want := "Earlier in this chat, summarised:\nWe talked about old things.|Understood.|kept|kept answer|new|new answer"
	if got != want {
		t.Fatalf("history %q", got)
	}
}

func TestCompactRecordWrittenAndNoted(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"First answer."}}, {words: []string{"A short summary."}}, {words: []string{"Second answer."}}}}
	ev := &events{}
	c := &Conversation{Store: Store{Dir: t.TempDir()}, Space: "/S", ID: Store{}.New(at(0)), Replier: replier(ev, nil, nil, nil), Now: func() time.Time { return at(0) }}
	set := Settings{Address: serveStandIn(t, s), Model: "m", Room: 4096}
	if _, err := c.Send(context.Background(), Outgoing{Text: strings.Repeat("long ", 600)}, set); err != nil {
		t.Fatal(err)
	}
	if len(ev.of("note")) != 0 {
		t.Fatal("summarised the first message")
	}
	// The stand-in counted 100 sent: with a room of 140, the next message is past three quarters.
	set.Room = 140
	if _, err := c.Send(context.Background(), Outgoing{Text: "And now?"}, set); err != nil {
		t.Fatal(err)
	}
	notes := ev.of("note")
	if len(notes) != 1 || notes[0].Note != NoteSummarised {
		t.Fatalf("notes %+v", notes)
	}
	recs, _ := c.Store.Read("/S", c.ID)
	var kinds []string
	for _, r := range recs {
		kinds = append(kinds, r.Kind)
	}
	if fmt.Sprint(kinds) != "[user reply compact note user reply]" {
		t.Fatalf("lines %v", kinds)
	}
	if recs[2].Text != "A short summary." || recs[2].Upto != 2 {
		t.Fatalf("compact %+v", recs[2])
	}
	// The last request sent the summary, not the long first message.
	last := s.sent()[2]
	if sent := fmt.Sprint(last["messages"]); !strings.Contains(sent, "A short summary.") || strings.Contains(sent, "long long") {
		t.Fatalf("sent %s", sent)
	}
}

func TestScreenKeepsEveryMessage(t *testing.T) {
	recs := append(turnOf("old", "old answer", 0), Record{Kind: KindCompact, Text: "sum", Upto: 2})
	recs = append(recs, turnOf("new", "new answer", 0)...)
	s := Store{Dir: t.TempDir()}
	id := s.New(at(0))
	for _, r := range recs {
		_ = s.Append("/S", id, r)
	}
	back, _ := s.Read("/S", id)
	if len(back) != 5 || back[0].Text != "old" || back[1].Text != "old answer" {
		t.Fatalf("read back %+v", back)
	}
}
