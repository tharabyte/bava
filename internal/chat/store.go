package chat

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/tharabyte/bava/internal/agent"
)

// The kinds of line in a transcript.
const (
	KindUser    = "user"
	KindReply   = "reply"
	KindStep    = "step"
	KindNote    = "note"
	KindCompact = "compact"
)

// Attachment is something that went with a message.
type Attachment struct {
	// Kind is page, selection, folder, file or picture.
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Path is a page's path in the Space, or a folder's or file's on disk.
	Path string `json:"path,omitempty"`
	// Text is the selection as sent.
	Text string `json:"text,omitempty"`
}

// Record is one line of a transcript. Lines are only ever added; a newer
// bava's keys stay in the file because no line is written twice.
type Record struct {
	V      int          `json:"v"`
	Kind   string       `json:"kind"`
	At     time.Time    `json:"at"`
	Text   string       `json:"text,omitempty"`
	Page   string       `json:"page,omitempty"`
	Attach []Attachment `json:"attach,omitempty"`
	Step   *agent.Step  `json:"step,omitempty"`
	Note   string       `json:"note,omitempty"`
	Args   []string     `json:"args,omitempty"`
	Done   *Done        `json:"done,omitempty"`
	// Messages are a reply's messages to the model and back (its tool
	// calls and their answers), for the next turn.
	Messages json.RawMessage `json:"messages,omitempty"`
	// Upto is how many lines a compact record's Text summarises.
	Upto int `json:"upto,omitempty"`
}

// Info is a chat as the list shows it.
type Info struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Page string    `json:"page"`
	At   time.Time `json:"at"`
	// Busy: the chat is replying, or still holds pages, so it cannot be
	// deleted yet. The store never sets it; the chat service does.
	Busy bool `json:"busy"`
}

// Store keeps chats under Dir, a folder per Space.
type Store struct{ Dir string }

// DataDir is the platform's folder for an app's data: Application Support
// on macOS, %APPDATA% on Windows, $XDG_DATA_HOME (else ~/.local/share) on
// Linux, the sandbox's own inside Flatpak.
func DataDir() (string, error) {
	if runtime.GOOS == "linux" {
		if d := os.Getenv("XDG_DATA_HOME"); d != "" {
			return d, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share"), nil
	}
	return os.UserConfigDir()
}

// ChatsDir is where bava keeps chats.
func ChatsDir() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "bava", "chats"), nil
}

// maxFolderName keeps a Space's folder name inside every system's limit.
const maxFolderName = 160

// folder is the Space's folder of chats: its path with every byte but
// letters, digits, '.', '_' and '-' written %XX. A path too long for a
// file name keeps its start and gains a hash of the whole.
func (s Store) folder(space string) string {
	return filepath.Join(s.Dir, folderName(space))
}

// folderName is a Space's folder name inside Dir, as folder describes.
func folderName(space string) string {
	var b strings.Builder
	for _, c := range []byte(space) {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	name := b.String()
	if len(name) > maxFolderName {
		sum := sha256.Sum256([]byte(space))
		name = name[:maxFolderName-17] + "~" + hex.EncodeToString(sum[:8])
	}
	return name
}

// validID: what New makes, so a chat id never names another file.
func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c == '-') {
			return false
		}
	}
	return true
}

func (s Store) path(space, id string) string {
	return filepath.Join(s.folder(space), id+".jsonl")
}

// New is a fresh chat's id: its start time, then random, so ids sort by
// when they began.
func (s Store) New(now time.Time) string {
	var r [4]byte
	_, _ = rand.Read(r[:])
	return now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(r[:])
}

// Append adds one line to the chat, creating its file and folder.
func (s Store) Append(space, id string, r Record) error {
	if !validID(id) {
		return fmt.Errorf("%q is not a chat", id)
	}
	r.V = 1
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	path := s.path(space, id)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	// A line cut by a crash is left as it is; the next starts on its own.
	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err == nil && last[0] != '\n' {
			line = append([]byte("\n"), line...)
		}
	}
	_, err = f.Write(append(line, '\n'))
	return err
}

// Read is every line of the chat that can be read; a line cut short is
// skipped.
func (s Store) Read(space, id string) ([]Record, error) {
	if !validID(id) {
		return nil, fmt.Errorf("%q is not a chat", id)
	}
	raw, err := os.ReadFile(s.path(space, id))
	if err != nil {
		return nil, err
	}
	var out []Record
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 64<<20)
	for sc.Scan() {
		var r Record
		if json.Unmarshal(sc.Bytes(), &r) == nil && r.Kind != "" {
			out = append(out, r)
		}
	}
	return out, sc.Err()
}

// Delete removes a chat's file. A chat with no file yet is not an error;
// an id that is not a chat's is.
func (s Store) Delete(space, id string) error {
	if !validID(id) {
		return fmt.Errorf("not a chat: %q", id)
	}
	// A Space names a folder of its own inside Dir, never Dir or above it.
	if name := folderName(space); s.Dir == "" || name == "" || name == "." || name == ".." {
		return fmt.Errorf("no chats folder for %q", space)
	}
	err := os.Remove(s.path(space, id))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// nameLength is how much of the first message names a chat.
const nameLength = 60

// List is the Space's chats, the most recently used first, each named
// from its first message.
func (s Store) List(space string) ([]Info, error) {
	entries, err := os.ReadDir(s.folder(space))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Info
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".jsonl")
		if !ok || !validID(id) {
			continue
		}
		recs, err := s.Read(space, id)
		if err != nil || len(recs) == 0 {
			continue
		}
		info := Info{ID: id, At: recs[len(recs)-1].At}
		for _, r := range recs {
			if r.Kind == KindUser {
				info.Name, info.Page = name(r.Text), r.Page
				break
			}
		}
		out = append(out, info)
	}
	slices.SortFunc(out, func(a, b Info) int {
		if c := b.At.Compare(a.At); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return out, nil
}

func name(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	first = strings.TrimSpace(first)
	if r := []rune(first); len(r) > nameLength {
		return strings.TrimSpace(string(r[:nameLength])) + "…"
	}
	return first
}
