package agent

import (
	"errors"
	"regexp"
	"testing"

	"github.com/tharabyte/bava/internal/secrets"
)

var codeShape = regexp.MustCompile(`^[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}$`)

func TestNewCodeShape(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		code, err := randomCode()
		if err != nil {
			t.Fatalf("randomCode: %v", err)
		}
		if !codeShape.MatchString(code) {
			t.Fatalf("code %q is not four groups of four", code)
		}
		if seen[code] {
			t.Fatalf("code %q came twice", code)
		}
		seen[code] = true
	}
}

func TestLoadCodeKeepsTheCode(t *testing.T) {
	safe := secrets.NewMemory()
	first, err := LoadCode(safe)
	if err != nil {
		t.Fatalf("LoadCode: %v", err)
	}
	again, _ := LoadCode(safe)
	if again != first {
		t.Fatalf("code changed between loads: %q then %q", first, again)
	}
	fresh, err := NewCode(safe)
	if err != nil || fresh == first {
		t.Fatalf("NewCode: %q, %v", fresh, err)
	}
	if kept, _ := LoadCode(safe); kept != fresh {
		t.Fatalf("new code not kept: got %q, want %q", kept, fresh)
	}
}

func TestLoadCodeWithNoSafeStillGivesACode(t *testing.T) {
	code, err := LoadCode(noSafeForTest{})
	if !errors.Is(err, secrets.ErrNoSafe) {
		t.Fatalf("err: got %v, want ErrNoSafe", err)
	}
	if !codeShape.MatchString(code) {
		t.Fatalf("no code for the session: %q", code)
	}
}

// A safe that stayed locked keeps the code it holds: another for this run
// only, and the user is asked once.
func TestLoadCodeLeavesALockedSafeAlone(t *testing.T) {
	safe := &lockedForTest{}
	code, err := LoadCode(safe)
	if !errors.Is(err, secrets.ErrLocked) || !codeShape.MatchString(code) {
		t.Fatalf("LoadCode: %q, %v; want a code and ErrLocked", code, err)
	}
	if safe.asked != 1 {
		t.Fatalf("the user was asked %d times, want once", safe.asked)
	}
}

// lockedForTest asks the user at every use, who says no.
type lockedForTest struct{ asked int }

func (s *lockedForTest) Get(string) (string, error) { s.asked++; return "", secrets.ErrLocked }
func (s *lockedForTest) Set(string, string) error   { s.asked++; return secrets.ErrLocked }
func (s *lockedForTest) Delete(string) error        { s.asked++; return secrets.ErrLocked }

type noSafeForTest struct{}

func (noSafeForTest) Get(string) (string, error) { return "", secrets.ErrNoSafe }
func (noSafeForTest) Set(string, string) error   { return secrets.ErrNoSafe }
func (noSafeForTest) Delete(string) error        { return secrets.ErrNoSafe }

// changingSafe is locked, and left so, while locked is set.
type changingSafe struct {
	*secrets.Memory
	locked bool
	refuse error
	reads  int
}

func (s *changingSafe) Get(name string) (string, error) {
	s.reads++
	if s.locked {
		return "", secrets.ErrLocked
	}
	return s.Memory.Get(name)
}

func (s *changingSafe) Set(name, value string) error {
	if s.refuse != nil {
		return s.refuse
	}
	if s.locked {
		return secrets.ErrLocked
	}
	return s.Memory.Set(name, value)
}

// A new code the safe did not take is in force at once, and the user is told
// that the one it holds comes back; until the safe takes one.
func TestPlugSaysWhenTheOldCodeStaysInTheSafe(t *testing.T) {
	safe := &changingSafe{Memory: secrets.NewMemory()}
	p := NewPlug(PlugOptions{Safe: safe})
	defer p.Configure(false, 0, false, 0)
	first := p.Configure(true, freePort(t), false, 0)
	if first.OldCodeStays {
		t.Fatalf("before any new code: %+v", first)
	}
	safe.locked = true
	locked := p.NewCode()
	if locked.Code == first.Code || locked.CodeKept || !locked.OldCodeStays {
		t.Fatalf("a new code with the safe locked: %+v, first %q", locked, first.Code)
	}
	safe.locked = false
	if taken := p.NewCode(); !taken.CodeKept || taken.OldCodeStays {
		t.Fatalf("a new code the safe took: %+v", taken)
	}
	if noSafe := NewPlug(PlugOptions{Safe: noSafeForTest{}}).NewCode(); noSafe.OldCodeStays {
		t.Fatalf("with no safe there is no old code: %+v", noSafe)
	}
}

// Another port keeps the code the agents have, and does not read the safe
// again: a locked one would ask the user, and a no would give another code.
func TestPlugKeepsItsCodeOnAnotherPort(t *testing.T) {
	safe := &changingSafe{Memory: secrets.NewMemory(), locked: true}
	p := NewPlug(PlugOptions{Safe: safe})
	defer p.Configure(false, 0, false, 0)
	first := p.Configure(true, freePort(t), false, 0)
	second := p.Configure(true, freePort(t), false, 0)
	if !second.On || second.Code != first.Code || safe.reads != 1 {
		t.Fatalf("on another port: %+v, first code %q, the safe read %d times", second, first.Code, safe.reads)
	}
}

// A safe that stayed locked at the start holds the code the agents have:
// unlocked since, turning agents off and on gives that code back.
func TestPlugReadsTheKeptCodeOnceTheSafeOpens(t *testing.T) {
	safe := &changingSafe{Memory: secrets.NewMemory()}
	if err := safe.Set(codeName, "ABCD-EFGH-JKMN-PQRS"); err != nil {
		t.Fatal(err)
	}
	safe.locked = true
	p := NewPlug(PlugOptions{Safe: safe})
	defer p.Configure(false, 0, false, 0)
	if first := p.Configure(true, freePort(t), false, 0); first.CodeKept || first.Code == "ABCD-EFGH-JKMN-PQRS" {
		t.Fatalf("with the safe locked: %+v", first)
	}
	safe.locked = false
	p.Configure(false, 0, false, 0)
	if on := p.Configure(true, freePort(t), false, 0); on.Code != "ABCD-EFGH-JKMN-PQRS" || !on.CodeKept {
		t.Fatalf("off and on with the safe open: %+v, want the code it kept", on)
	}
}

// The word that the old code stays holds until the safe takes a new one: not
// lost by turning agents off and on, nor by a safe that is gone since.
func TestPlugKeepsSayingTheOldCodeStays(t *testing.T) {
	safe := &changingSafe{Memory: secrets.NewMemory()}
	p := NewPlug(PlugOptions{Safe: safe})
	defer p.Configure(false, 0, false, 0)
	p.Configure(true, freePort(t), false, 0)
	safe.refuse = secrets.ErrNoSafe
	fresh := p.NewCode()
	if !fresh.OldCodeStays {
		t.Fatalf("the safe held the old code and is gone: %+v", fresh)
	}
	if again := p.NewCode(); !again.OldCodeStays {
		t.Fatalf("a second new code: %+v", again)
	}
	fresh = p.Status()
	safe.refuse = nil
	if off := p.Configure(false, 0, false, 0); off.Code != "" {
		t.Fatalf("a code shown while off: %+v", off)
	}
	if on := p.Configure(true, freePort(t), false, 0); on.Code != fresh.Code || !on.OldCodeStays {
		t.Fatalf("off and on again: %+v, want the new code %q and the word", on, fresh.Code)
	}
}
