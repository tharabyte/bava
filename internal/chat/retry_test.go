package chat

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestRetrySendsTheLastMessageAgainOnce(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Answer."}}}}
	ev := &events{}
	store := Store{Dir: t.TempDir()}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0)), Replier: replier(ev, nil, nil, nil)}
	set := Settings{Address: serveStandIn(t, s), Model: "m", Room: 4096}
	_ = store.Append("/S", c.ID, Record{Kind: KindUser, At: at(0), Text: "Why?"})
	_ = store.Append("/S", c.ID, Record{Kind: KindReply, At: at(0), Done: &Done{Failed: "nothing answered"}})
	if _, err := c.Retry(context.Background(), set, nil); err != nil {
		t.Fatal(err)
	}
	recs, _ := store.Read("/S", c.ID)
	var kinds []string
	for _, r := range recs {
		kinds = append(kinds, r.Kind)
	}
	if fmt.Sprint(kinds) != "[user reply reply]" || recs[2].Text != "Answer." {
		t.Fatalf("lines %v", kinds)
	}
	sent := fmt.Sprint(s.sent()[0]["messages"])
	if strings.Count(sent, "Why?") != 1 {
		t.Fatalf("sent %s", sent)
	}
}

func TestRetryWithNothingSentIsRefused(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	c := &Conversation{Store: store, Space: "/S", ID: store.New(at(0)), Replier: replier(&events{}, nil, nil, nil)}
	if _, err := c.Retry(context.Background(), Settings{}, nil); err == nil {
		t.Fatal("retried an empty chat")
	}
}
