package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

var (
	// ErrNotClaimed: a change to a page the AI has not claimed.
	ErrNotClaimed = errors.New("the page is not claimed")
	// ErrStopped: the user pressed Stop on the page this round.
	ErrStopped = errors.New("the user stopped the AI on the page")
)

// Agent is the holder of claims made by the user's own agent. A chat's
// reply holds its claims as "chat:<id>".
const Agent = "agent"

// HeldError: the page is held by another holder, named.
type HeldError struct{ Holder string }

func (e *HeldError) Error() string {
	return fmt.Sprintf("the page is being edited by %s", e.Holder)
}

type holderKey struct{}

// WithHolder makes the tools run under ctx claim and change pages as
// holder.
func WithHolder(ctx context.Context, holder string) context.Context {
	return context.WithValue(ctx, holderKey{}, holder)
}

// HolderOf is the holder tools run for: the agent unless a chat said.
func HolderOf(ctx context.Context) string {
	if h, ok := ctx.Value(holderKey{}).(string); ok && h != "" {
		return h
	}
	return Agent
}

// heldBy says who holds a page in words the AI can pass on.
func heldBy(holder string) string {
	if holder == Agent {
		return "the user's agent"
	}
	if strings.HasPrefix(holder, "chat:") {
		return "a chat in bava"
	}
	return holder
}

// Claim is one page held, and by whom.
type Claim struct {
	Page   string `json:"page"`
	Holder string `json:"holder"`
}

// Claims are the pages the AI holds, read-only for the user until each is
// released or stopped. They live in memory: quitting bava releases them
// all. A round ends when its last claim ends; until then a page the user
// stopped refuses every change and a new claim. Each page has one holder:
// the agent or one chat's reply, and the other may not claim or change it.
type Claims struct {
	mu sync.Mutex
	// telling puts the lists the window hears in turn, each read as it is
	// sent, so the last it hears is the list as it stands.
	telling sync.Mutex
	held    map[string]string
	stopped map[string]bool
	changed func(pages []string)
}

// NewClaims holds nothing; changed hears the pages held after each change.
func NewClaims(changed func(pages []string)) *Claims {
	return &Claims{held: map[string]string{}, stopped: map[string]bool{}, changed: changed}
}

// Take claims page for the agent.
func (c *Claims) Take(page string) error { return c.TakeFor(Agent, page) }

// Release ends the agent's claim on page.
func (c *Claims) Release(page string) bool { return c.ReleaseFor(Agent, page) }

// Check says whether the agent may change page now.
func (c *Claims) Check(page string) error { return c.CheckFor(Agent, page) }

// TakeFor claims page for holder. A page stopped this round is refused, and
// so is one another holder has.
func (c *Claims) TakeFor(holder, page string) error {
	c.mu.Lock()
	if c.stopped[page] {
		c.mu.Unlock()
		return ErrStopped
	}
	if other, ok := c.held[page]; ok && other != holder {
		c.mu.Unlock()
		return &HeldError{Holder: other}
	}
	c.held[page] = holder
	c.mu.Unlock()
	c.tell()
	return nil
}

// ReleaseFor ends holder's claim, reporting whether holder held the page.
func (c *Claims) ReleaseFor(holder, page string) bool {
	c.mu.Lock()
	had := c.held[page] == holder
	if had {
		delete(c.held, page)
		c.endRoundIfEmpty()
	}
	c.mu.Unlock()
	if had {
		c.tell()
	}
	return had
}

// HeldBy answers the pages holder holds now, sorted.
func (c *Claims) HeldBy(holder string) []string {
	c.mu.Lock()
	var pages []string
	for page, h := range c.held {
		if h == holder {
			pages = append(pages, page)
		}
	}
	c.mu.Unlock()
	slices.Sort(pages)
	return pages
}

// ReleaseHolder ends every claim holder has, as when a reply ends, and
// answers the pages it gave back, sorted.
func (c *Claims) ReleaseHolder(holder string) []string {
	c.mu.Lock()
	var pages []string
	for page, h := range c.held {
		if h == holder {
			pages = append(pages, page)
			delete(c.held, page)
		}
	}
	c.endRoundIfEmpty()
	c.mu.Unlock()
	slices.Sort(pages)
	if len(pages) > 0 {
		c.tell()
	}
	return pages
}

// Follow moves the claims on a page, or on the pages in a folder, renamed
// or moved from old to now: they are held at their new paths.
func (c *Claims) Follow(old, now string) {
	if old == now || now == "" {
		return
	}
	c.mu.Lock()
	moved := false
	for page, holder := range c.held {
		switch {
		case page == old:
			delete(c.held, page)
			c.held[now] = holder
			moved = true
		case strings.HasPrefix(page, old+"/"):
			delete(c.held, page)
			c.held[now+strings.TrimPrefix(page, old)] = holder
			moved = true
		}
	}
	// What the user stopped stays stopped under its new name.
	for page := range c.stopped {
		switch {
		case page == old:
			delete(c.stopped, page)
			c.stopped[now] = true
		case strings.HasPrefix(page, old+"/"):
			delete(c.stopped, page)
			c.stopped[now+strings.TrimPrefix(page, old)] = true
		}
	}
	c.mu.Unlock()
	if moved {
		c.tell()
	}
}

// ReleaseUnder ends holder's claims on a page, or on the pages in a folder,
// that went to Trash.
func (c *Claims) ReleaseUnder(holder, p string) {
	c.mu.Lock()
	had := false
	for page, h := range c.held {
		if h == holder && (page == p || strings.HasPrefix(page, p+"/")) {
			delete(c.held, page)
			had = true
		}
	}
	c.endRoundIfEmpty()
	c.mu.Unlock()
	if had {
		c.tell()
	}
}

// Stop is the user's Stop on the page: the claim ends, whoever holds it,
// and any later claim or change to the page is refused until the AI
// finishes other work (a round ending by release), agents go, or the AI
// settings turn off. A Stop never ends its own round, or the AI could take
// the page straight back.
func (c *Claims) Stop(page string) {
	c.mu.Lock()
	delete(c.held, page)
	c.stopped[page] = true
	c.mu.Unlock()
	c.tell()
}

// StoppedUnder reports a page the user stopped this round: p itself, or one
// in the folder p; empty when there is none.
func (c *Claims) StoppedUnder(p string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for page := range c.stopped {
		if page == p || strings.HasPrefix(page, p+"/") {
			return page
		}
	}
	return ""
}

// ReleaseAll ends every claim and the round.
func (c *Claims) ReleaseAll() {
	c.mu.Lock()
	had := len(c.held) > 0
	c.held = map[string]string{}
	c.stopped = map[string]bool{}
	c.mu.Unlock()
	if had {
		c.tell()
	}
}

// CheckFor says whether holder may change page now.
func (c *Claims) CheckFor(holder, page string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped[page] {
		return ErrStopped
	}
	other, ok := c.held[page]
	if !ok {
		return ErrNotClaimed
	}
	if other != holder {
		return &HeldError{Holder: other}
	}
	return nil
}

// Held is the pages claimed now, by anyone, sorted.
func (c *Claims) Held() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.heldLocked()
}

// List is every claim now, by page.
func (c *Claims) List() []Claim {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Claim, 0, len(c.held))
	for _, page := range c.heldLocked() {
		out = append(out, Claim{Page: page, Holder: c.held[page]})
	}
	return out
}

func (c *Claims) heldLocked() []string {
	pages := make([]string, 0, len(c.held))
	for page := range c.held {
		pages = append(pages, page)
	}
	slices.Sort(pages)
	return pages
}

// endRoundIfEmpty: with no claim left the round is over, and what the user
// stopped in it no longer bars a new claim. Called with mu held.
func (c *Claims) endRoundIfEmpty() {
	if len(c.held) == 0 {
		c.stopped = map[string]bool{}
	}
}

func (c *Claims) tell() {
	if c.changed == nil {
		return
	}
	c.telling.Lock()
	defer c.telling.Unlock()
	c.changed(c.Held())
}
