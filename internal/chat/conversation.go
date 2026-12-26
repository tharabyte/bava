package chat

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/agent"
)

// Conversation is one chat of a Space: what is sent, how the reply goes,
// and every line of it kept.
type Conversation struct {
	Store   Store
	Space   string
	ID      string
	Replier *Replier
	Now     func() time.Time
}

// Outgoing is the user's message: its words, the page open when it was
// sent, what went with it by name, and the content sent with it (page
// text, a selection, a picture).
type Outgoing struct {
	Text   string
	Page   string
	Attach []Attachment
	Parts  []provider.Part
}

// Settings are the model and room a message is sent with.
type Settings struct {
	Address string
	Model   string
	Online  bool
	Service string
	Key     string
	Room    int
	Editing bool
	// Editable says whether editing is still allowed, asked at each change;
	// nil leaves Editing as it was when the reply began.
	Editable func() bool
	System   string
	Extra    []agent.Tool
}

func (c *Conversation) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// Send keeps the message, summarises older lines when the chat would
// outgrow the room, answers, and keeps the reply.
func (c *Conversation) Send(ctx context.Context, out Outgoing, set Settings) (Result, error) {
	recs, err := c.Store.Read(c.Space, c.ID)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Result{}, err
	}
	r := c.replier()
	chars := len(out.Text)
	for _, p := range out.Parts {
		chars += len(p.Text)
	}
	if NeedsCompact(recs, set.Room, chars) {
		if keep := Split(recs, set.Room); Summarisable(recs, keep) {
			recs = c.compact(ctx, r, recs, set, keep)
		}
	}

	// A new message ends a reply paused at its step limit.
	c.EndPaused()
	user := Record{Kind: KindUser, At: c.now(), Text: out.Text, Page: out.Page, Attach: out.Attach}
	if err := c.Store.Append(c.Space, c.ID, user); err != nil {
		return Result{}, err
	}
	message := provider.Message{Role: provider.RoleUser, Content: append([]provider.Part{{Type: provider.PartText, Text: userText(user)}}, out.Parts...)}
	return c.answer(ctx, r, Request{
		Chat: c.ID, Address: set.Address, Model: set.Model, Online: set.Online, Service: set.Service, Key: set.Key, Editing: set.Editing, Editable: set.Editable, System: set.System,
		History: History(recs), Message: message, Extra: set.Extra,
	})
}

// replier is the chat's replier, keeping each finished step and each note
// as a line as it tells the window.
func (c *Conversation) replier() *Replier {
	r := *c.Replier
	emit := r.Emit
	r.Emit = func(e Event) {
		switch {
		case e.Kind == "step" && e.Step != nil && e.Step.State != agent.StepRunning:
			_ = c.Store.Append(c.Space, c.ID, Record{Kind: KindStep, At: c.now(), Step: e.Step})
		case e.Kind == "note":
			_ = c.Store.Append(c.Space, c.ID, Record{Kind: KindNote, At: c.now(), Note: e.Note, Args: e.Args})
		}
		if emit != nil {
			emit(e)
		}
	}
	return &r
}

// answer is req's reply, kept in the chat's file before the window is told it
// is done. An answer that could not be kept is still told as done; the error
// says why it was not kept.
func (c *Conversation) answer(ctx context.Context, r *Replier, req Request) (Result, error) {
	var unkept error
	r.keep = func(res Result) { unkept = c.keepReply(res) }
	res := r.Reply(ctx, req)
	return res, unkept
}

func (c *Conversation) keepReply(res Result) error {
	reply := Record{Kind: KindReply, At: c.now(), Text: res.Text, Done: &res.Done}
	if len(res.Messages) > 0 {
		if raw, err := json.Marshal(res.Messages); err == nil {
			reply.Messages = raw
		}
	}
	return c.Store.Append(c.Space, c.ID, reply)
}

// Retry answers the chat's last message again, as after an error: the
// message is not kept twice, and parts are what goes with it this time.
func (c *Conversation) Retry(ctx context.Context, set Settings, parts []provider.Part) (Result, error) {
	recs, err := c.Store.Read(c.Space, c.ID)
	if err != nil {
		return Result{}, err
	}
	last := -1
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Kind == KindUser {
			last = i
			break
		}
	}
	if last < 0 {
		return Result{}, errors.New("nothing was asked in this chat yet")
	}
	c.EndPaused()
	r := c.replier()
	message := provider.Message{Role: provider.RoleUser, Content: append([]provider.Part{{Type: provider.PartText, Text: userText(recs[last])}}, parts...)}
	return c.answer(ctx, r, Request{
		Chat: c.ID, Address: set.Address, Model: set.Model, Online: set.Online, Service: set.Service, Key: set.Key, Editing: set.Editing, Editable: set.Editable, System: set.System,
		History: historyBefore(recs, last), Message: message, Extra: set.Extra,
	})
}

// Continue carries on a reply paused at its step limit for as many steps
// again, from the conversation as it stands: no new message is sent.
func (c *Conversation) Continue(ctx context.Context, set Settings) (Result, error) {
	recs, err := c.Store.Read(c.Space, c.ID)
	if err != nil {
		return Result{}, err
	}
	if !lastPaused(recs) {
		return Result{}, ErrNotPaused
	}
	r := c.replier()
	// A long job is one message and its replies, so the turns kept whole
	// may be none: then the whole job is summarised and the model is told
	// to carry on from the summary.
	var message provider.Message
	if NeedsCompact(recs, set.Room, 0) {
		keep := Split(recs, set.Room)
		if !Summarisable(recs, keep) {
			keep = len(recs)
		}
		recs = c.compact(ctx, r, recs, set, keep)
		if _, lines := sent(recs); len(lines) == 0 {
			message = text(provider.RoleUser, carryOn)
		}
	}
	return c.answer(ctx, r, Request{
		Chat: c.ID, Address: set.Address, Model: set.Model, Online: set.Online, Service: set.Service, Key: set.Key, Editing: set.Editing, Editable: set.Editable, System: set.System,
		History: History(recs), Message: message, Extra: set.Extra,
	})
}

// EndPaused gives back the pages a reply paused at its step limit still
// holds; it answers them.
func (c *Conversation) EndPaused() []string {
	if c.Replier == nil || c.Replier.Claims == nil {
		return nil
	}
	return c.Replier.Claims.ReleaseHolder("chat:" + c.ID)
}

// ErrNotPaused: Continue on a chat whose last reply did not stop at its
// step limit.
var ErrNotPaused = errors.New("there is no reply waiting to continue in this chat")

// lastPaused says whether the chat's last reply stopped at its step limit
// and waits, with nothing asked after it.
func lastPaused(recs []Record) bool {
	for i := len(recs) - 1; i >= 0; i-- {
		switch recs[i].Kind {
		case KindReply:
			return recs[i].Done != nil && recs[i].Done.Paused
		case KindUser:
			return false
		}
	}
	return false
}

// carryOn is sent after a summary of the job so far, when nothing of it is
// left to continue from but the summary.
const carryOn = "Carry on with the task from where you stopped, as the summary above says. Do not redo what is done."

// compact summarises the lines before keep and keeps the summary as a line;
// if the model cannot summarise, the chat goes as it was.
func (c *Conversation) compact(ctx context.Context, r *Replier, recs []Record, set Settings, keep int) []Record {
	summary, err := summarise(ctx, r.Client, set, historyBefore(recs, keep))
	if err != nil || summary == "" {
		return recs
	}
	line := Record{Kind: KindCompact, At: c.now(), Text: summary, Upto: keep}
	if err := c.Store.Append(c.Space, c.ID, line); err != nil {
		return recs
	}
	r.Emit(Event{Chat: c.ID, Kind: "note", Note: NoteSummarised})
	return append(recs, line)
}
