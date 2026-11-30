package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/zendev-sh/goai"
	"github.com/zendev-sh/goai/provider"

	"github.com/tharabyte/bava/internal/model"
)

// charsPerToken is the cautious estimate of a token's length in text,
// used only where the app has not counted.
const charsPerToken = 4

func tokens(chars int) int { return (chars + charsPerToken - 1) / charsPerToken }

// size is a line's estimated tokens as it goes to the model.
func size(r Record) int {
	return tokens(len(r.Text) + len(r.Messages))
}

// sent is the chat as it goes to the model: the latest summary, and the
// indices of the lines from the first one it kept, summaries left out.
func sent(recs []Record) (summary string, lines []int) {
	from := 0
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Kind == KindCompact {
			summary, from = recs[i].Text, recs[i].Upto
			break
		}
	}
	for i := max(from, 0); i < len(recs); i++ {
		if recs[i].Kind != KindCompact {
			lines = append(lines, i)
		}
	}
	return summary, lines
}

// NeedsCompact says whether sending next would fill more than three
// quarters of the room: the app's count of the last reply's prompt and
// answer, plus what came after it and the new message, estimated.
func NeedsCompact(recs []Record, room, nextChars int) bool {
	summary, lines := sent(recs)
	estimate := tokens(nextChars)
	counted := false
	for j := len(lines) - 1; j >= 0; j-- {
		r := recs[lines[j]]
		if r.Kind == KindReply && r.Done != nil && r.Done.Prompt > 0 {
			estimate += r.Done.Prompt + r.Done.Received
			for _, later := range lines[j+1:] {
				estimate += size(recs[later])
			}
			counted = true
			break
		}
	}
	if !counted {
		estimate += tokens(len(summary))
		for _, i := range lines {
			estimate += size(recs[i])
		}
	}
	return estimate > room*3/4
}

// Split is the line where the newest turns that fit in half the room
// begin; the lines before it are summarised. A turn begins with the
// user's message. None fitting, everything is summarised.
func Split(recs []Record, room int) int {
	_, lines := sent(recs)
	keep, total := len(recs), 0
	for j := len(lines) - 1; j >= 0; j-- {
		r := recs[lines[j]]
		total += size(r)
		if total > room/2 {
			break
		}
		if r.Kind == KindUser {
			keep = lines[j]
		}
	}
	return keep
}

// Summarisable says whether lines before keep are still sent in full.
func Summarisable(recs []Record, keep int) bool {
	_, lines := sent(recs)
	return len(lines) > 0 && lines[0] < keep
}

// History is the chat as the model is sent it: the latest summary, then
// every message since, with each reply's tool calls and answers.
func History(recs []Record) []provider.Message {
	return historyBefore(recs, len(recs))
}

// historyBefore is History up to line until.
func historyBefore(recs []Record, until int) []provider.Message {
	summary, lines := sent(recs)
	var out []provider.Message
	if summary != "" {
		out = append(out, text(provider.RoleUser, "Earlier in this chat, summarised:\n"+summary),
			text(provider.RoleAssistant, "Understood."))
	}
	for _, i := range lines {
		if i >= until {
			break
		}
		r := recs[i]
		switch r.Kind {
		case KindUser:
			out = append(out, text(provider.RoleUser, userText(r)))
		case KindReply:
			var msgs []provider.Message
			if len(r.Messages) > 0 && json.Unmarshal(r.Messages, &msgs) == nil && len(msgs) > 0 {
				out = append(out, msgs...)
			} else if r.Text != "" {
				out = append(out, text(provider.RoleAssistant, r.Text))
			}
		}
	}
	return out
}

func text(role provider.Role, s string) provider.Message {
	return provider.Message{Role: role, Content: []provider.Part{{Type: provider.PartText, Text: s}}}
}

// userText is a message as sent later in the chat: its words and what went
// with it, by name.
func userText(r Record) string {
	var b strings.Builder
	b.WriteString(r.Text)
	for _, a := range r.Attach {
		fmt.Fprintf(&b, "\n[attached %s: %s]", a.Kind, a.Name)
	}
	return b.String()
}

// summarise asks the model for a short account of msgs.
func summarise(ctx context.Context, client *http.Client, address, name string, msgs []provider.Message) (string, error) {
	ask := text(provider.RoleUser, "Summarise the conversation above for yourself, to carry on from it: what was asked, what was found, what was changed on which pages, and what is still open. Plain text, at most 300 words.")
	res, err := goai.GenerateText(ctx, model.Chat(client, address, name),
		goai.WithMessages(append(append([]provider.Message(nil), msgs...), ask)...),
		goai.WithMaxRetries(0))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Text), nil
}
