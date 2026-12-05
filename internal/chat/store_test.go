package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tharabyte/bava/internal/agent"
)

func at(min int) time.Time { return time.Date(2026, 11, 30, 9, min, 0, 0, time.UTC) }

func TestTranscriptRoundTripKeepsUnknownKeys(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	space := "/Users/me/Shop"
	id := s.New(at(0))
	recs := []Record{
		{Kind: KindUser, At: at(0), Text: "How do retries work?", Page: "Designs/Payments.md",
			Attach: []Attachment{{Kind: "folder", Name: "orders-service", Path: "/src/orders-service"}}},
		{Kind: KindStep, At: at(1), Step: &agent.Step{ID: "s1", Tool: "read_page", State: "done", Subject: "Payments"}},
		{Kind: KindNote, At: at(1), Note: NoteChecking},
		{Kind: KindReply, At: at(2), Text: "Twice, a minute apart.", Done: &Done{Sent: 120, Received: 9}},
	}
	for _, r := range recs {
		if err := s.Append(space, id, r); err != nil {
			t.Fatal(err)
		}
	}
	// A newer bava's key on a line of its own.
	path := s.path(space, id)
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"v":1,"kind":"note","at":"2026-11-30T09:03:00Z","note":"later","colour":"teal"}` + "\n")
	_ = f.Close()

	got, err := s.Read(space, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[0].Text != "How do retries work?" || got[0].Attach[0].Name != "orders-service" ||
		got[1].Step.Subject != "Payments" || got[3].Done.Sent != 120 || got[4].Note != "later" {
		t.Fatalf("read back %+v", got)
	}
	if err := s.Append(space, id, Record{Kind: KindNote, At: at(4), Note: NoteSummarised}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), `"colour":"teal"`) {
		t.Fatal("an unknown key was lost")
	}
}

func TestLinesAreOnlyAdded(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	id := s.New(at(0))
	_ = s.Append("/S", id, Record{Kind: KindUser, At: at(0), Text: "one"})
	before, _ := os.ReadFile(s.path("/S", id))
	_ = s.Append("/S", id, Record{Kind: KindReply, At: at(1), Text: "two"})
	after, _ := os.ReadFile(s.path("/S", id))
	if !strings.HasPrefix(string(after), string(before)) || strings.Count(string(after), "\n") != 2 {
		t.Fatalf("before %q after %q", before, after)
	}
}

func TestChatsNewestFirstNamedFromFirstMessage(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	old := s.New(at(0))
	_ = s.Append("/S", old, Record{Kind: KindUser, At: at(0), Text: "Draw how an order flows\nwith the warehouse", Page: "Architecture.md"})
	_ = s.Append("/S", old, Record{Kind: KindReply, At: at(1), Text: "Done."})
	recent := s.New(at(5))
	_ = s.Append("/S", recent, Record{Kind: KindUser, At: at(5), Text: strings.Repeat("long ", 30)})
	_ = s.Append("/Other", s.New(at(9)), Record{Kind: KindUser, At: at(9), Text: "elsewhere"})

	list, err := s.List("/S")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != recent || list[1].ID != old {
		t.Fatalf("list %+v", list)
	}
	if list[1].Name != "Draw how an order flows" || list[1].Page != "Architecture.md" || !list[1].At.Equal(at(1)) {
		t.Fatalf("old chat %+v", list[1])
	}
	if len([]rune(list[0].Name)) > 61 || !strings.HasSuffix(list[0].Name, "…") {
		t.Fatalf("long name %q", list[0].Name)
	}
}

func TestSpacePathEscaped(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for _, space := range []string{`C:\Users\me\Shop`, "/Users/me/My Shop", "/Users/me/Ünïcode/Café", "/" + strings.Repeat("deep/", 80)} {
		folder := s.folder(space)
		name := filepath.Base(folder)
		if filepath.Dir(folder) != s.Dir {
			t.Fatalf("%q: folder %q outside the chats", space, folder)
		}
		if len(name) > 200 || strings.ContainsAny(name, `/\:*?"<>| `) {
			t.Fatalf("%q: name %q", space, name)
		}
	}
	if s.folder("/a/b") == s.folder("/a-b") || s.folder("/A") == s.folder("/a") {
		t.Fatal("two Spaces share a folder")
	}
	long := "/" + strings.Repeat("deep/", 80)
	if s.folder(long) == s.folder(long+"x") {
		t.Fatal("two long Spaces share a folder")
	}
}

func TestDetachedChatsAreKept(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	id := s.New(at(0))
	_ = s.Append("/Old/Shop", id, Record{Kind: KindUser, At: at(0), Text: "hi"})
	// The Space moved outside bava: its new path has no chats, the old keep theirs.
	if list, _ := s.List("/New/Shop"); len(list) != 0 {
		t.Fatalf("new path %+v", list)
	}
	if _, err := os.Stat(s.path("/Old/Shop", id)); err != nil {
		t.Fatalf("old chat gone: %v", err)
	}
}

func TestCrashCostsOnlyTheLastLine(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	id := s.New(at(0))
	_ = s.Append("/S", id, Record{Kind: KindUser, At: at(0), Text: "kept"})
	f, _ := os.OpenFile(s.path("/S", id), os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"v":1,"kind":"reply","text":"cut sho`)
	_ = f.Close()
	got, err := s.Read("/S", id)
	if err != nil || len(got) != 1 || got[0].Text != "kept" {
		t.Fatalf("read %+v %v", got, err)
	}
	// The next line still starts on a line of its own.
	_ = s.Append("/S", id, Record{Kind: KindUser, At: at(1), Text: "after"})
	got, _ = s.Read("/S", id)
	if len(got) != 2 || got[1].Text != "after" {
		t.Fatalf("after a cut line %+v", got)
	}
}

func TestChatIDsAreSafeAndSorted(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	a, b := s.New(at(0)), s.New(at(1))
	if a >= b || strings.ContainsAny(a, `/\. `) {
		t.Fatalf("ids %q %q", a, b)
	}
	if _, err := s.Read("/S", "../escape"); err == nil {
		t.Fatal("read a chat id with a path in it")
	}
}

func TestDeleteRemovesTheChatFile(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	id := s.New(at(0))
	_ = s.Append("/S", id, Record{Kind: KindUser, At: at(0), Text: "Draw it"})
	keep := s.New(at(1))
	_ = s.Append("/S", keep, Record{Kind: KindUser, At: at(1), Text: "Keep me"})
	if err := s.Delete("/S", id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path("/S", id)); !os.IsNotExist(err) {
		t.Fatalf("the file is still there: %v", err)
	}
	if list, _ := s.List("/S"); len(list) != 1 || list[0].ID != keep {
		t.Fatalf("list %+v", list)
	}
}

func TestDeleteOfAMissingChatIsNotAnError(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := s.Delete("/S", s.New(at(0))); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteRefusesAnIDThatIsNotAChat(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := s.Delete("/S", "../../settings"); err == nil {
		t.Fatal("an id that is not a chat's was taken")
	}
}

func TestDeleteRefusesASpaceThatNamesNoFolderOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: filepath.Join(dir, "chats")}
	id := s.New(at(0))
	// A file shaped like a chat, beside the chats folder and in it.
	for _, p := range []string{filepath.Join(dir, id+".jsonl"), filepath.Join(s.Dir, id+".jsonl")} {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("{}\n"), 0o644)
	}
	for _, space := range []string{"", ".", ".."} {
		if err := s.Delete(space, id); err == nil {
			t.Errorf("Space %q was taken", space)
		}
	}
	if err := (Store{}).Delete("/S", id); err == nil {
		t.Error("a store with no folder deleted")
	}
	for _, p := range []string{filepath.Join(dir, id+".jsonl"), filepath.Join(s.Dir, id+".jsonl")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s went: %v", p, err)
		}
	}
}
