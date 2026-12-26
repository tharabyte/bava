package secrets

import (
	"bufio"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// privateBus starts a message bus of the test's own, which knows no service
// but what the test puts on it, and answers its address.
func privateBus(t *testing.T) string {
	t.Helper()
	program, err := exec.LookPath("dbus-daemon")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("dbus-daemon is missing, so the password store is not tested")
		}
		t.Skip("needs dbus-daemon")
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "bus.conf")
	if err := os.WriteFile(conf, []byte(`<busconfig><type>session</type><listen>unix:tmpdir=/tmp</listen>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`), 0o600); err != nil {
		t.Fatal(err)
	}
	daemon := exec.Command(program, "--config-file="+conf, "--nofork", "--print-address=1")
	out, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := daemon.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = daemon.Process.Kill(); _ = daemon.Wait() })
	address, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("the bus gave no address: %v", err)
	}
	return strings.TrimSpace(address)
}

// fakeItem is one entry of the fake store.
type fakeItem struct {
	attributes map[string]string
	value      string
	locked     bool
}

// fakeStore is a password store as a desktop offers it: one collection, its
// entries, and a question to the user whenever something is locked.
type fakeStore struct {
	conn *dbus.Conn

	mu         sync.Mutex
	items      map[dbus.ObjectPath]*fakeItem
	next       int
	locked     bool
	noDefault  bool
	sayNo      bool // the user answers no
	neverSay   bool // the user never answers
	asked      int
	searches   []map[string]string
	askers     map[dbus.Sender]bool // the connections that searched
	silent     bool                 // a session is never opened
	slowSearch time.Duration        // a search takes this long
	read       []dbus.ObjectPath
	afterwards map[dbus.ObjectPath]func() dbus.Variant
}

const fakeCollection = dbus.ObjectPath("/org/freedesktop/secrets/collection/fake")

func newFakeStore(t *testing.T, address string) *fakeStore {
	t.Helper()
	conn, err := dbus.Connect(address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	f := &fakeStore{conn: conn, items: map[dbus.ObjectPath]*fakeItem{}, askers: map[dbus.Sender]bool{}, afterwards: map[dbus.ObjectPath]func() dbus.Variant{}}
	f.export(t, map[string]any{"OpenSession": f.openSession, "SearchItems": f.searchItems, "Unlock": f.unlock, "ReadAlias": f.readAlias, "CreateCollection": f.createCollection}, servicePath, serviceInterface)
	f.export(t, map[string]any{"CreateItem": f.createItem}, fakeCollection, collectionInterface)
	f.export(t, map[string]any{"Get": f.property}, fakeCollection, "org.freedesktop.DBus.Properties")
	if reply, err := conn.RequestName(serviceName, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("own %s: %v %v", serviceName, reply, err)
	}
	return f
}

func (f *fakeStore) export(t *testing.T, methods map[string]any, path dbus.ObjectPath, name string) {
	t.Helper()
	if err := f.conn.ExportMethodTable(methods, path, name); err != nil {
		t.Fatal(err)
	}
}

func (f *fakeStore) openSession(algorithm string, _ dbus.Variant) (dbus.Variant, dbus.ObjectPath, *dbus.Error) {
	f.mu.Lock()
	silent := f.silent
	f.mu.Unlock()
	if silent {
		select {}
	}
	if algorithm != "plain" {
		return dbus.Variant{}, noObject, dbus.NewError("org.freedesktop.DBus.Error.NotSupported", nil)
	}
	return dbus.MakeVariant(""), "/org/freedesktop/secrets/session/1", nil
}

func (f *fakeStore) searchItems(wanted map[string]string, asker dbus.Sender) (unlocked, locked []dbus.ObjectPath, _ *dbus.Error) {
	f.mu.Lock()
	slow := f.slowSearch
	f.mu.Unlock()
	time.Sleep(slow)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.searches = append(f.searches, wanted)
	f.askers[asker] = true
	unlocked, locked = []dbus.ObjectPath{}, []dbus.ObjectPath{}
	for path, item := range f.items {
		if !f.has(item, wanted) {
			continue
		}
		if f.locked || item.locked {
			locked = append(locked, path)
		} else {
			unlocked = append(unlocked, path)
		}
	}
	return unlocked, locked, nil
}

func (f *fakeStore) has(item *fakeItem, wanted map[string]string) bool {
	for k, v := range wanted {
		if item.attributes[k] != v {
			return false
		}
	}
	return true
}

// ask is a question to the user: done runs once they say yes. The caller
// holds the lock.
func (f *fakeStore) ask(done func() dbus.Variant) dbus.ObjectPath {
	f.next++
	path := dbus.ObjectPath(fmt.Sprintf("/org/freedesktop/secrets/prompt/p%d", f.next))
	_ = f.conn.ExportMethodTable(map[string]any{
		"Prompt": func(string) *dbus.Error {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.asked++
			if f.neverSay {
				return nil
			}
			result := dbus.MakeVariant("")
			if !f.sayNo {
				result = done()
			}
			no := f.sayNo
			go func() { _ = f.conn.Emit(path, promptInterface+".Completed", no, result) }()
			return nil
		},
		"Dismiss": func() *dbus.Error { return nil },
	}, path, promptInterface)
	return path
}

func (f *fakeStore) unlock(paths []dbus.ObjectPath) ([]dbus.ObjectPath, dbus.ObjectPath, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []dbus.ObjectPath{}, f.ask(func() dbus.Variant {
		f.locked = false
		return dbus.MakeVariant(paths)
	}), nil
}

func (f *fakeStore) readAlias(name string) (dbus.ObjectPath, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name != "default" || f.noDefault {
		return noObject, nil
	}
	return fakeCollection, nil
}

func (f *fakeStore) createCollection(_ map[string]dbus.Variant, _ string) (dbus.ObjectPath, dbus.ObjectPath, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return noObject, f.ask(func() dbus.Variant {
		f.noDefault = false
		return dbus.MakeVariant(fakeCollection)
	}), nil
}

func (f *fakeStore) property(_, name string) (dbus.Variant, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name != "Locked" {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", nil)
	}
	return dbus.MakeVariant(f.locked), nil
}

func (f *fakeStore) createItem(properties map[string]dbus.Variant, value secretValue, replace bool) (dbus.ObjectPath, dbus.ObjectPath, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.locked {
		return noObject, noObject, dbus.NewError(lockedError, nil)
	}
	attributes, _ := properties[itemInterface+".Attributes"].Value().(map[string]string)
	for path, item := range f.items {
		if replace && maps.Equal(item.attributes, attributes) {
			item.value = string(value.Value)
			return path, noObject, nil
		}
	}
	return f.add(attributes, string(value.Value)), noObject, nil
}

// add puts an entry in the store; the caller holds the lock.
func (f *fakeStore) add(attributes map[string]string, value string) dbus.ObjectPath {
	f.next++
	path := dbus.ObjectPath(fmt.Sprintf("%s/i%d", fakeCollection, f.next))
	f.items[path] = &fakeItem{attributes: attributes, value: value}
	_ = f.conn.ExportMethodTable(map[string]any{
		"GetSecret": func(session dbus.ObjectPath) (secretValue, *dbus.Error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			item := f.items[path]
			if f.locked || item.locked {
				return secretValue{Session: session, Parameters: []byte{}, Value: []byte{}}, dbus.NewError(lockedError, nil)
			}
			f.read = append(f.read, path)
			return secretValue{Session: session, Parameters: []byte{}, Value: []byte(item.value), ContentType: "text/plain"}, nil
		},
		"Delete": func() (dbus.ObjectPath, *dbus.Error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.locked {
				return noObject, dbus.NewError(lockedError, nil)
			}
			delete(f.items, path)
			return noObject, nil
		},
	}, path, itemInterface)
	return path
}

func (f *fakeStore) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

// storeOn is bava's safe on the test's bus.
func storeOn(address string) *secretService {
	return &secretService{
		connect: func() (*dbus.Conn, error) { return dbus.Connect(address) },
		call:    5 * time.Second,
		answer:  5 * time.Second,
	}
}

func TestSecretServiceRoundTrip(t *testing.T) {
	address := privateBus(t)
	newFakeStore(t, address)
	roundTrip(t, storeOn(address))
	long := strings.Repeat("k", 6000)
	if err := storeOn(address).Set("long", long); err != nil {
		t.Fatal(err)
	}
	if got, err := storeOn(address).Get("long"); err != nil || got != long {
		t.Fatalf("Get: %d bytes, %v", len(got), err)
	}
}

// The store holds every program's passwords: bava looks for, reads and
// deletes only its own.
func TestSecretServiceReadsOnlyItsOwnEntries(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	var others []dbus.ObjectPath
	store.set(func() {
		others = append(others,
			store.add(map[string]string{"service": "mail", "account": "online:m1"}, "the mail password"),
			store.add(map[string]string{"account": "online:m1"}, "another password"))
	})
	safe := storeOn(address)
	if got, err := safe.Get("online:m1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get gave another program's entry: %q, %v", got, err)
	}
	if err := safe.Delete("online:m1"); err != nil {
		t.Fatal(err)
	}
	if err := safe.Set("online:m1", "bava's"); err != nil {
		t.Fatal(err)
	}
	if got, err := safe.Get("online:m1"); err != nil || got != "bava's" {
		t.Fatalf("Get: %q, %v", got, err)
	}
	store.set(func() {
		for _, path := range others {
			if store.items[path] == nil {
				t.Errorf("%s, another program's entry, is gone", path)
			}
			for _, read := range store.read {
				if read == path {
					t.Errorf("%s, another program's entry, was read", path)
				}
			}
		}
		for _, wanted := range store.searches {
			if wanted["service"] != Service || wanted["account"] == "" {
				t.Errorf("searched for %v, not one entry of bava's own", wanted)
			}
		}
	})
}

// A locked store is unlocked by the user's own yes, asked once.
func TestSecretServiceAsksToUnlock(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	safe := storeOn(address)
	if err := safe.Set("online:m1", "sk-1"); err != nil {
		t.Fatal(err)
	}
	for name, use := range map[string]func() error{
		"Get": func() error {
			got, err := safe.Get("online:m1")
			if err == nil && got != "sk-1" {
				err = fmt.Errorf("got %q", got)
			}
			return err
		},
		"Set":    func() error { return safe.Set("online:m2", "sk-2") },
		"Delete": func() error { return safe.Delete("online:m2") },
	} {
		if name == "Delete" {
			_ = safe.Set("online:m2", "sk-2")
		}
		store.set(func() { store.locked, store.asked = true, 0 })
		if err := use(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		store.set(func() {
			if store.asked != 1 {
				t.Errorf("%s asked %d times, want once", name, store.asked)
			}
			store.locked = false
		})
	}
}

// The user says no: the store counts as none, so a new key lasts until bava
// quits, and what is in it stays there, said to be locked rather than gone.
func TestSecretServiceTakesNoForAnAnswer(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	safe := storeOn(address)
	if err := safe.Set("online:m1", "sk-1"); err != nil {
		t.Fatal(err)
	}
	store.set(func() { store.locked, store.sayNo = true, true })
	_, getErr := safe.Get("online:m1")
	for name, err := range map[string]error{"Get": getErr, "Set": safe.Set("online:m2", "sk-2"), "Delete": safe.Delete("online:m1")} {
		if !errors.Is(err, ErrLocked) || !errors.Is(err, ErrNoSafe) {
			t.Errorf("%s: %v, want ErrLocked, which is an ErrNoSafe", name, err)
		}
	}
	store.set(func() {
		if len(store.items) != 1 {
			t.Errorf("the store holds %d entries, want the one", len(store.items))
		}
	})
}

// Nothing is asked of the user for an entry the store does not hold.
func TestSecretServiceDoesNotAskForWhatIsNotThere(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	store.set(func() { store.locked = true })
	safe := storeOn(address)
	if _, err := safe.Get("online:none"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: %v, want ErrNotFound", err)
	}
	if err := safe.Delete("online:none"); err != nil {
		t.Errorf("Delete: %v", err)
	}
	store.set(func() {
		if store.asked != 0 {
			t.Errorf("asked %d times", store.asked)
		}
	})
}

// A question nobody answers ends, as a no.
func TestSecretServiceStopsWaitingForAnAnswer(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	store.set(func() { store.locked, store.neverSay = true, true })
	safe := storeOn(address)
	safe.answer = 200 * time.Millisecond
	if err := safe.Set("online:m1", "sk"); !errors.Is(err, ErrLocked) {
		t.Fatalf("Set: %v, want ErrLocked", err)
	}
}

// A desktop whose store was never used has no collection yet: the user is
// asked to make it, and the key goes there.
func TestSecretServiceMakesTheFirstCollection(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	store.set(func() { store.noDefault, store.sayNo = true, true })
	safe := storeOn(address)
	if err := safe.Set("online:m1", "sk-1"); !errors.Is(err, ErrNoSafe) {
		t.Fatalf("Set after a no: %v, want ErrNoSafe", err)
	}
	store.set(func() { store.sayNo = false })
	if err := safe.Set("online:m1", "sk-1"); err != nil {
		t.Fatal(err)
	}
	if got, err := safe.Get("online:m1"); err != nil || got != "sk-1" {
		t.Fatalf("Get: %q, %v", got, err)
	}
}

// With no store on the bus, or no bus at all, there is no safe.
func TestSecretServiceMissing(t *testing.T) {
	for name, safe := range map[string]*secretService{
		"no store": storeOn(privateBus(t)),
		"no bus":   storeOn("unix:path=" + filepath.Join(t.TempDir(), "none")),
	} {
		_, getErr := safe.Get("online:m1")
		for call, err := range map[string]error{"Get": getErr, "Set": safe.Set("online:m1", "sk"), "Delete": safe.Delete("online:m1")} {
			if !errors.Is(err, ErrNoSafe) || errors.Is(err, ErrLocked) {
				t.Errorf("%s, %s: %v, want ErrNoSafe alone", name, call, err)
			}
		}
	}
}

// Some stores let a program in by its connection and ask the user again for
// a new one: every use shares one, made anew only when it is lost.
func TestSecretServiceKeepsOneConnection(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	safe := storeOn(address)
	if err := safe.Set("online:m1", "sk-1"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if got, err := safe.Get("online:m1"); err != nil || got != "sk-1" {
			t.Fatalf("Get: %q, %v", got, err)
		}
	}
	store.set(func() {
		if len(store.askers) != 1 {
			t.Errorf("%d connections asked, want one", len(store.askers))
		}
	})
	_ = safe.conn.Close()
	if got, err := safe.Get("online:m1"); err != nil || got != "sk-1" {
		t.Fatalf("Get once the connection was lost: %q, %v", got, err)
	}
}

// A store that is there and does not answer may hold what was kept earlier:
// it is not a system without one.
func TestSecretServiceThatDoesNotAnswer(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	store.set(func() { store.silent = true })
	safe := storeOn(address)
	safe.call = 100 * time.Millisecond
	_, getErr := safe.Get("online:m1")
	for call, err := range map[string]error{"Get": getErr, "Set": safe.Set("online:m1", "sk"), "Delete": safe.Delete("online:m1")} {
		if !errors.Is(err, ErrNoAnswer) || errors.Is(err, ErrNoSafe) {
			t.Errorf("%s: %v, want ErrNoAnswer", call, err)
		}
	}
}

// The bus says in words of its own that an answer never came.
func TestSecretServiceNoReply(t *testing.T) {
	for _, name := range []string{"NoReply", "Timeout", "TimedOut"} {
		if err := storeError(*dbus.NewError("org.freedesktop.DBus.Error."+name, nil)); !errors.Is(err, ErrNoAnswer) {
			t.Errorf("%s: %v, want ErrNoAnswer", name, err)
		}
	}
}

// Some stores ask the user inside a search and answer it only then: it may
// take as long as an answer does.
func TestSecretServiceWaitsForASearchThatAsks(t *testing.T) {
	address := privateBus(t)
	store := newFakeStore(t, address)
	safe := storeOn(address)
	if err := safe.Set("online:m1", "sk-1"); err != nil {
		t.Fatal(err)
	}
	safe.call = 200 * time.Millisecond
	store.set(func() { store.slowSearch = 600 * time.Millisecond })
	if got, err := safe.Get("online:m1"); err != nil || got != "sk-1" {
		t.Fatalf("Get: %q, %v", got, err)
	}
}
