package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/tharabyte/bava/internal/agent"
	"github.com/tharabyte/bava/internal/chat"
	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/model"
)

// ChatEvent carries a chat.Event as a reply goes: its words, steps, notes
// and end.
const ChatEvent = "chat:event"

// Why a message could not start, as codes the window words.
const (
	ProblemNotSetUp      = "notSetUp"
	ProblemNoSpace       = "noSpace"
	ProblemNoChatsFolder = "noChatsFolder"
	// ProblemNotDeleted: the chat's file could not be removed; the log says why.
	ProblemNotDeleted = "notDeleted"
	ProblemBusy       = "busy"
	// ProblemNoKey: the active online model's key is not in the safe.
	ProblemNoKey = "noKey"
	// ProblemPickAgain is followed by the name of what must be picked again.
	ProblemPickAgain = "pickAgain:"
	// ProblemTooLarge is followed by the name of a picture too large to send.
	ProblemTooLarge = "tooLarge:"
	// ProblemUnreadable is followed by the name of a picture that is gone or
	// cannot be read.
	ProblemUnreadable = "unreadable:"
	// ProblemBroke: the reply ended on an internal error, logged with its id.
	ProblemBroke = "broke"
)

// ChatServiceOptions wire the chat to bava's tools, made in main.
type ChatServiceOptions struct {
	// Look and Edit are the agent's menu, which a chat's model gets too.
	Look, Edit []agent.Tool
	Claims     *agent.Claims
	// Keys are the online models' keys.
	Keys   *Keys
	Store  chat.Store
	Picked *chat.Picked
	// Settings reads AI settings as they are when a message is sent.
	Settings func() config.Settings
	Emit     func(chat.Event)
	// Logger and EmitError report a reply that panics, as every goroutine
	// of the app is reported.
	Logger    *slog.Logger
	EmitError func(AppError)
	// Choose shows the system picker for a folder, file or picture; an
	// empty path means the user cancelled.
	Choose func(kind string) (string, error)
	Now    func() time.Time
}

// ChatService is the AI pane's side of a chat with a model on this
// computer.
type ChatService struct {
	opts    ChatServiceOptions
	replier *chat.Replier

	mu      sync.Mutex
	running map[string]context.CancelFunc
	// online is each running reply from an online model: its model and Space,
	// so withdrawing consent or removing the model stops it.
	online map[string]onlineRun
	// deleting holds a chat while its file is removed, so no reply starts on it.
	deleting map[string]bool
	// reading is each online model's key being read now, by the model's id.
	reading map[string]*keyRead
}

// NewChatService constructs the service registered with the application.
func NewChatService(opts ChatServiceOptions) *ChatService {
	if opts.Picked == nil {
		opts.Picked = chat.NewPicked()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.Settings == nil {
		opts.Settings = func() config.Settings { s, _ := config.Load(); return s }
	}
	return &ChatService{
		opts:     opts,
		replier:  &chat.Replier{Look: opts.Look, Edit: opts.Edit, Claims: opts.Claims, Emit: opts.Emit},
		running:  map[string]context.CancelFunc{},
		online:   map[string]onlineRun{},
		deleting: map[string]bool{},
		reading:  map[string]*keyRead{},
	}
}

type onlineRun struct{ model, space string }

// ChatSettingsHook is what a settings save tells the chat service; a plain
// function, so the window cannot call it as a bound method.
func ChatSettingsHook(s *ChatService) func(config.Settings) { return s.settingsChanged }

// settingsChanged acts on settings saved while replies run or hold pages.
// Editing turned off gives back every page a chat holds (the replies' next
// changes are refused as they come). Consent withdrawn, or the online model
// a reply uses removed, stops that reply at once: nothing more is sent.
func (s *ChatService) settingsChanged(settings config.Settings) {
	if !settings.AllowAIEdits && s.opts.Claims != nil {
		for _, c := range s.opts.Claims.List() {
			if strings.HasPrefix(c.Holder, "chat:") {
				s.opts.Claims.ReleaseHolder(c.Holder)
			}
		}
	}
	// Each reply to stop, read with whether it runs in one look: one that
	// ends meanwhile is cancelled for nothing, never ended twice.
	type ending struct {
		space  string
		cancel context.CancelFunc
	}
	s.mu.Lock()
	stop := map[string]ending{}
	for id, run := range s.online {
		if !allowedOnline(settings, run.model) {
			stop[id] = ending{space: run.space, cancel: s.running[id]}
		}
	}
	s.mu.Unlock()
	for id, end := range stop {
		note := chat.Event{Chat: id, Kind: "note", Note: noteOnlineWithdrawn}
		_ = s.opts.Store.Append(end.space, id, chat.Record{Kind: chat.KindNote, At: s.opts.Now(), Note: note.Note})
		s.emit(note)
		if end.cancel != nil {
			end.cancel()
		} else {
			// Paused at its step limit: Stop gives its pages back.
			s.Stop(id)
		}
	}
}

// allowedOnline is whether online model id may still answer: consent given
// and the model still set up.
func allowedOnline(settings config.Settings, id string) bool {
	return settings.AIConsent && slices.ContainsFunc(settings.OnlineModels, func(m config.OnlineModel) bool { return m.ID == id })
}

// noteOnlineWithdrawn: a reply stopped because consent was withdrawn or its
// online model removed.
const noteOnlineWithdrawn = "onlineWithdrawn"

// Chats is the Space's chats, the most recently used first, each marked
// busy while it replies or holds pages.
func (s *ChatService) Chats(space string) []chat.Info {
	list, _ := s.opts.Store.List(space)
	for i := range list {
		list[i].Busy = s.busy(list[i].ID)
	}
	return list
}

// Delete removes a chat for good. A chat that is replying, or still holds
// pages (a reply paused at its step limit), answers ProblemBusy: Stop it
// first, which gives the pages back.
func (s *ChatService) Delete(space, id string) string {
	if space == "" {
		return ProblemNoSpace
	}
	if s.opts.Store.Dir == "" {
		return ProblemNoChatsFolder
	}
	// Checked and held under one lock: a reply cannot start in between.
	s.mu.Lock()
	if s.busyLocked(id) {
		s.mu.Unlock()
		return ProblemBusy
	}
	s.deleting[id] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.deleting, id)
		s.mu.Unlock()
	}()
	if err := s.opts.Store.Delete(space, id); err != nil {
		// The kind of failure, never the path: a folder's name can be content.
		s.opts.Logger.Warn("chat not deleted", "notExist", errors.Is(err, os.ErrNotExist), "permission", errors.Is(err, os.ErrPermission))
		return ProblemNotDeleted
	}
	return ""
}

// busy says whether a chat is replying, being deleted, or holds pages.
func (s *ChatService) busy(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.busyLocked(id)
}

func (s *ChatService) busyLocked(id string) bool {
	return s.running[id] != nil || s.deleting[id] || (s.opts.Claims != nil && len(s.opts.Claims.HeldBy("chat:"+id)) > 0)
}

// New is a fresh chat's id; nothing is written until its first message.
func (s *ChatService) New() string {
	return s.opts.Store.New(s.opts.Now())
}

// OpenChat is a chat's lines, and the folders and files it attached that
// must be picked again before they can be read.
type OpenChat struct {
	Records      []chat.Record `json:"records"`
	NeedsPicking []string      `json:"needsPicking"`
}

// Open reads a chat of the Space.
func (s *ChatService) Open(space, id string) OpenChat {
	recs, _ := s.opts.Store.Read(space, id)
	return OpenChat{Records: recs, NeedsPicking: chat.NeedsPicking(recs, s.opts.Picked)}
}

// Pick shows the system picker for a folder, file or picture to attach;
// bava may read what is picked until it quits. An empty attachment means
// the user cancelled.
func (s *ChatService) Pick(kind string) (chat.Attachment, error) {
	if s.opts.Choose == nil {
		return chat.Attachment{}, errors.New("no picker")
	}
	path, err := s.opts.Choose(kind)
	if err != nil || path == "" {
		return chat.Attachment{}, err
	}
	s.opts.Picked.Add(path)
	return chat.Attachment{Kind: kind, Name: filepath.Base(path), Path: path}, nil
}

// Send keeps the message and answers it in the background, telling the
// window as it goes (chat:event). It answers why it could not start, or
// nothing.
func (s *ChatService) Send(space, id string, draft chat.Draft) string {
	return s.start(space, id, func(ctx context.Context, c *chat.Conversation, set chat.Settings, p chat.Prepared) error {
		_, err := c.Send(ctx, p.Outgoing, set)
		return err
	}, draft)
}

// Retry answers the chat's last message again.
func (s *ChatService) Retry(space, id string, draft chat.Draft) string {
	return s.start(space, id, func(ctx context.Context, c *chat.Conversation, set chat.Settings, p chat.Prepared) error {
		_, err := c.Retry(ctx, set, p.Outgoing.Parts)
		return err
	}, draft)
}

// Continue carries on the chat's reply paused at its step limit, for as
// many steps again.
func (s *ChatService) Continue(space, id string) string {
	return s.start(space, id, func(ctx context.Context, c *chat.Conversation, set chat.Settings, _ chat.Prepared) error {
		_, err := c.Continue(ctx, set)
		return err
	}, chat.Draft{})
}

// Stop ends the chat's reply; what it already did stays. A reply paused at
// its step limit ends here: its pages are given back.
func (s *ChatService) Stop(id string) {
	s.mu.Lock()
	cancel := s.running[id]
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		return
	}
	s.stopped(id)
}

// stopped tells the window a chat with no reply under way was stopped, and
// gives back the pages it held.
func (s *ChatService) stopped(id string) {
	s.mu.Lock()
	delete(s.online, id)
	s.mu.Unlock()
	if s.opts.Claims == nil {
		s.emit(chat.Event{Chat: id, Kind: "done", Done: &chat.Done{Stopped: true}})
		return
	}
	// The window waits for this end, held pages or none.
	released := s.opts.Claims.ReleaseHolder("chat:" + id)
	s.emit(chat.Event{Chat: id, Kind: "done", Done: &chat.Done{Stopped: true, Released: released}})
}

// keyRead is one reading of a model's key, whole once done is closed.
type keyRead struct {
	done         chan struct{}
	key, problem string
}

// readKey reads the key of an online model, which may ask the user to unlock
// the safe. A reading under way is shared: a message stopped and sent again
// meanwhile does not ask twice.
func (s *ChatService) readKey(model string) *keyRead {
	s.mu.Lock()
	defer s.mu.Unlock()
	if read := s.reading[model]; read != nil {
		return read
	}
	read := &keyRead{done: make(chan struct{}), problem: ProblemKeysAway}
	s.reading[model] = read
	Go(s.opts.Logger, s.opts.EmitError, func() {
		defer func() {
			s.mu.Lock()
			delete(s.reading, model)
			s.mu.Unlock()
			close(read.done)
		}()
		read.key, read.problem = savedKey(s.opts.Keys, model)
	})
	return read
}

type answer func(ctx context.Context, c *chat.Conversation, set chat.Settings, p chat.Prepared) error

func (s *ChatService) start(space, id string, run answer, draft chat.Draft) string {
	settings := s.opts.Settings()
	target, problem := s.target(settings)
	if problem != "" {
		return problem
	}
	if space == "" {
		return ProblemNoSpace
	}
	if s.opts.Store.Dir == "" {
		return ProblemNoChatsFolder
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.running[id] != nil || s.deleting[id] {
		s.mu.Unlock()
		cancel()
		return ProblemBusy
	}
	s.running[id] = cancel
	s.mu.Unlock()
	finish := func() {
		// A reply paused at its step limit keeps its pages, and stays online:
		// consent withdrawn still ends it.
		paused := s.opts.Claims != nil && len(s.opts.Claims.HeldBy("chat:"+id)) > 0
		s.mu.Lock()
		delete(s.running, id)
		if !paused {
			delete(s.online, id)
		}
		s.mu.Unlock()
		cancel()
	}
	// The system may ask the user to unlock the safe and wait for the answer,
	// so the reply counts as running by now: Stop ends it, and nothing goes out.
	if target.set.Online {
		read := s.readKey(target.model)
		select {
		case <-read.done:
			target.set.Key, problem = read.key, read.problem
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			finish()
			s.stopped(id)
			return ""
		}
		if problem != "" {
			finish()
			return problem
		}
	}
	s.mu.Lock()
	delete(s.online, id)
	if target.set.Online {
		s.online[id] = onlineRun{model: target.model, space: space}
	}
	s.mu.Unlock()
	// Consent withdrawn while this reply was being counted as online.
	if target.set.Online && !allowedOnline(s.opts.Settings(), target.model) {
		finish()
		return ProblemNoConsent
	}

	recs, _ := s.opts.Store.Read(space, id)
	var earlier []chat.Attachment
	for _, r := range recs {
		earlier = append(earlier, r.Attach...)
	}
	prepared, err := chat.Prepare(ctx, s.opts.Look, draft, earlier, s.opts.Picked, target.sees, target.set.Model)
	var again *chat.PickAgainError
	if errors.As(err, &again) {
		finish()
		return ProblemPickAgain + again.Name
	}
	var unsent *chat.UnsentError
	if errors.As(err, &unsent) {
		finish()
		if unsent.TooLarge {
			return ProblemTooLarge + unsent.Name
		}
		return ProblemUnreadable + unsent.Name
	}
	if err != nil {
		finish()
		return err.Error()
	}
	c := &chat.Conversation{Store: s.opts.Store, Space: space, ID: id, Replier: s.replier, Now: s.opts.Now}
	for _, note := range prepared.Notes {
		note.Chat = id
		_ = s.opts.Store.Append(space, id, chat.Record{Kind: chat.KindNote, At: s.opts.Now(), Note: note.Note, Args: note.Args})
		s.emit(note)
	}
	set := target.set
	set.Editing = settings.AllowAIEdits
	set.Editable = func() bool { return s.opts.Settings().AllowAIEdits }
	set.System = s.system(ctx)
	set.Extra = prepared.Extra
	Go(s.opts.Logger, s.opts.EmitError, func() {
		ended := false
		defer func() {
			finish()
			if !ended {
				s.broke(id)
			}
		}()
		err := run(ctx, c, set, prepared)
		ended = true
		if err != nil {
			s.emit(chat.Event{Chat: id, Kind: "error", Text: err.Error()})
		}
	})
	return ""
}

// broke ends a reply that panicked: Go has logged it and told the window;
// the chat shows the reply failed, and its pages are given back.
func (s *ChatService) broke(id string) {
	var released []string
	if s.opts.Claims != nil {
		released = s.opts.Claims.ReleaseHolder("chat:" + id)
	}
	s.emit(chat.Event{Chat: id, Kind: "done", Done: &chat.Done{Failed: "internal error", Code: ProblemBroke, Released: released}})
}

// answering is the model a message goes to, and whether it sees pictures.
type answering struct {
	set  chat.Settings
	sees string
	// model is the online model's id; empty for the one on this computer.
	model string
}

// target is the active model: the one on this computer, or an online one,
// which needs the user's consent, and whose key start reads.
func (s *ChatService) target(settings config.Settings) (answering, string) {
	if settings.ActiveModel != "" && settings.ActiveModel != config.LocalModelID {
		for _, m := range settings.OnlineModels {
			if m.ID != settings.ActiveModel {
				continue
			}
			if !settings.AIConsent {
				return answering{}, ProblemNoConsent
			}
			return answering{
				set:   chat.Settings{Online: true, Service: m.Service, Address: m.Address, Model: m.Model, Room: m.Room},
				sees:  model.SeesUnknown,
				model: m.ID,
			}, ""
		}
	}
	if settings.LocalAddress == "" || settings.LocalModel == "" {
		return answering{}, ProblemNotSetUp
	}
	return answering{
		set:  chat.Settings{Address: settings.LocalAddress, Model: settings.LocalModel, Room: settings.LocalRoom},
		sees: settings.LocalSees,
	}, ""
}

func (s *ChatService) emit(e chat.Event) {
	if s.opts.Emit != nil {
		s.opts.Emit(e)
	}
}

// rulesPage is the page of house rules the model reads first, when the
// Space has one at its top.
const rulesPage = "AI rules.md"

// system is what the model reads first: bava's own words, today, the
// Space's outline and its AI rules page.
func (s *ChatService) system(ctx context.Context) string {
	outline := chat.LookText(ctx, s.opts.Look, "list_pages", map[string]any{})
	rules := chat.LookText(ctx, s.opts.Look, "read_page", map[string]any{"path": rulesPage})
	return chat.System(s.opts.Now(), outline, rules)
}

// ChooseForChat shows the system picker for something to attach to a
// message: a folder, a file, or a picture.
func ChooseForChat(kind string) (string, error) {
	dialog := application.Get().Dialog.OpenFile()
	switch kind {
	case "folder":
		dialog.SetTitle("Attach a Folder")
		dialog.CanChooseDirectories(true)
		dialog.CanChooseFiles(false)
	case "picture":
		dialog.SetTitle("Attach a Picture")
		dialog.CanChooseDirectories(false)
		dialog.CanChooseFiles(true)
		dialog.AddFilter("Pictures", "*.png;*.jpg;*.jpeg;*.gif;*.webp")
	default:
		dialog.SetTitle("Attach a File")
		dialog.CanChooseDirectories(false)
		dialog.CanChooseFiles(true)
	}
	return dialog.PromptForSingleSelection()
}
