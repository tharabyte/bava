package secrets

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// The names of the Secret Service interface, which the desktops' password
// stores share (specifications.freedesktop.org/secret-service).
const (
	serviceName         = "org.freedesktop.secrets"
	servicePath         = dbus.ObjectPath("/org/freedesktop/secrets")
	serviceInterface    = "org.freedesktop.Secret.Service"
	collectionInterface = "org.freedesktop.Secret.Collection"
	itemInterface       = "org.freedesktop.Secret.Item"
	promptInterface     = "org.freedesktop.Secret.Prompt"
	lockedError         = "org.freedesktop.Secret.Error.IsLocked"
	goneError           = "org.freedesktop.Secret.Error.NoSuchObject"

	// noObject stands for none where the interface gives a path.
	noObject = dbus.ObjectPath("/")
)

const (
	// callWait is how long one call may take, the store's own start included.
	callWait = 30 * time.Second
	// answerWait is how long the user may take to answer the store's question.
	// Some stores ask inside a search instead, and answer it only then.
	answerWait = 2 * time.Minute
)

// System is the desktop's password store. It would hand bava any program's
// passwords once unlocked, so bava only ever asks it for entries marked as
// its own.
func System() Safe {
	return &secretService{
		// Never starts a bus: without one there is no desktop, and no store.
		connect: func() (*dbus.Conn, error) {
			conn, err := dbus.SessionBusPrivateNoAutoStartup()
			if err != nil {
				return nil, err
			}
			if err := conn.Auth(nil); err != nil {
				conn.Close()
				return nil, err
			}
			if err := conn.Hello(); err != nil {
				conn.Close()
				return nil, err
			}
			return conn, nil
		},
		call:   callWait,
		answer: answerWait,
	}
}

// secretService keeps each value as an entry of the store's default
// collection. One connection serves the whole run: some stores let a program
// in by its connection, and would ask the user again for every new one.
type secretService struct {
	connect func() (*dbus.Conn, error)
	// call and answer bound a call, and the user's answer.
	call, answer time.Duration

	mu   sync.Mutex
	conn *dbus.Conn
}

// connection is the run's connection, made anew if it was lost.
func (s *secretService) connection() (*dbus.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil && s.conn.Connected() {
		return s.conn, nil
	}
	conn, err := s.connect()
	if err != nil {
		return nil, err
	}
	s.conn = conn
	return conn, nil
}

// secretValue is a value as the interface carries it. The session is
// "plain": it stays on this user's own bus, where any program that could
// listen in could as well ask the store.
type secretValue struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string
}

// own marks an entry as bava's, and says which it is.
func own(name string) map[string]string {
	return map[string]string{"service": Service, "account": name}
}

func (s *secretService) Get(name string) (string, error) {
	store, err := s.open()
	if err != nil {
		return "", err
	}
	defer store.close()
	items, err := store.find(name)
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", ErrNotFound
	}
	var value secretValue
	if err := store.call(items[0], itemInterface+".GetSecret", store.session).Store(&value); err != nil {
		return "", storeError(err)
	}
	return string(value.Value), nil
}

func (s *secretService) Set(name, value string) error {
	store, err := s.open()
	if err != nil {
		return err
	}
	defer store.close()
	collection, err := store.collection()
	if err != nil {
		return err
	}
	properties := map[string]dbus.Variant{
		itemInterface + ".Label":      dbus.MakeVariant("bava"),
		itemInterface + ".Attributes": dbus.MakeVariant(own(name)),
	}
	secret := secretValue{Session: store.session, Parameters: []byte{}, Value: []byte(value), ContentType: "text/plain"}
	var item, prompt dbus.ObjectPath
	if err := store.call(collection, collectionInterface+".CreateItem", properties, secret, true).Store(&item, &prompt); err != nil {
		return storeError(err)
	}
	_, err = store.answer(prompt)
	return err
}

func (s *secretService) Delete(name string) error {
	store, err := s.open()
	if err != nil {
		return err
	}
	defer store.close()
	items, err := store.find(name)
	if err != nil {
		return err
	}
	for _, item := range items {
		var prompt dbus.ObjectPath
		if err := store.call(item, itemInterface+".Delete").Store(&prompt); err != nil {
			if err = storeError(err); errors.Is(err, ErrNotFound) {
				continue
			}
			return err
		}
		if _, err := store.answer(prompt); err != nil {
			return err
		}
	}
	return nil
}

// openStore is the store for the length of one use, with a session of its
// own: one kept longer would be unknown to a store started again meanwhile.
type openStore struct {
	conn    *dbus.Conn
	session dbus.ObjectPath
	// callWait and answerWait bound a call, and the user's answer.
	callWait, answerWait time.Duration
}

// open reaches the store. No bus, or no store on it, is ErrNoSafe; a store
// that is there and does not answer is an error of its own, as it may hold
// what was kept earlier.
func (s *secretService) open() (*openStore, error) {
	conn, err := s.connection()
	if err != nil {
		return nil, errors.Join(ErrNoSafe, err)
	}
	store := &openStore{conn: conn, callWait: s.call, answerWait: s.answer}
	var output dbus.Variant
	if err := store.call(servicePath, serviceInterface+".OpenSession", "plain", dbus.MakeVariant("")).Store(&output, &store.session); err != nil {
		if noStore(err) {
			return nil, errors.Join(ErrNoSafe, err)
		}
		return nil, storeError(err)
	}
	return store, nil
}

// noStore says whether err means that no store bava can use is there:
// nothing on the bus has its name or could be started for it, or it takes no
// "plain" session.
func noStore(err error) bool {
	var e dbus.Error
	if !errors.As(err, &e) {
		return false
	}
	switch e.Name {
	case "org.freedesktop.DBus.Error.ServiceUnknown", "org.freedesktop.DBus.Error.NameHasNoOwner", "org.freedesktop.DBus.Error.NotSupported":
		return true
	}
	// The bus, or the system's service manager for it, could not start one.
	return strings.HasPrefix(e.Name, "org.freedesktop.DBus.Error.Spawn.") || strings.HasPrefix(e.Name, "org.freedesktop.systemd1.")
}

func (o *openStore) close() {
	o.conn.Object(serviceName, o.session).Go("org.freedesktop.Secret.Session.Close", dbus.FlagNoReplyExpected, nil)
}

func (o *openStore) call(path dbus.ObjectPath, method string, args ...any) *dbus.Call {
	return o.callWithin(o.callWait, path, method, args...)
}

func (o *openStore) callWithin(wait time.Duration, path dbus.ObjectPath, method string, args ...any) *dbus.Call {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	return o.conn.Object(serviceName, path).CallWithContext(ctx, method, 0, args...)
}

// find is bava's entry of that name, unlocked: none, one, or in a store
// changed by hand more. The user is asked only when it is there and locked.
func (o *openStore) find(name string) ([]dbus.ObjectPath, error) {
	var unlocked, locked []dbus.ObjectPath
	if err := o.callWithin(o.answerWait, servicePath, serviceInterface+".SearchItems", own(name)).Store(&unlocked, &locked); err != nil {
		return nil, storeError(err)
	}
	if len(locked) > 0 {
		if err := o.unlock(locked); err != nil {
			return nil, err
		}
	}
	return append(unlocked, locked...), nil
}

// collection is the store's default collection, unlocked, made with the
// user's yes when the store has none yet.
func (o *openStore) collection() (dbus.ObjectPath, error) {
	var path, prompt dbus.ObjectPath
	if err := o.call(servicePath, serviceInterface+".ReadAlias", "default").Store(&path); err != nil {
		return noObject, storeError(err)
	}
	if path == noObject {
		properties := map[string]dbus.Variant{collectionInterface + ".Label": dbus.MakeVariant("Default")}
		if err := o.call(servicePath, serviceInterface+".CreateCollection", properties, "default").Store(&path, &prompt); err != nil {
			return noObject, storeError(err)
		}
		made, err := o.answer(prompt)
		if err != nil {
			return noObject, err
		}
		if got, ok := made.Value().(dbus.ObjectPath); ok {
			path = got
		}
		return path, nil
	}
	var locked dbus.Variant
	if err := o.call(path, "org.freedesktop.DBus.Properties.Get", collectionInterface, "Locked").Store(&locked); err != nil {
		return noObject, storeError(err)
	}
	if is, _ := locked.Value().(bool); is {
		return path, o.unlock([]dbus.ObjectPath{path})
	}
	return path, nil
}

// unlock asks the store to unlock what is at paths, which asks the user.
func (o *openStore) unlock(paths []dbus.ObjectPath) error {
	var unlocked []dbus.ObjectPath
	var prompt dbus.ObjectPath
	if err := o.call(servicePath, serviceInterface+".Unlock", paths).Store(&unlocked, &prompt); err != nil {
		return storeError(err)
	}
	_, err := o.answer(prompt)
	return err
}

// answer shows the store's question and waits for the user, giving what the
// store made of a yes. A no, no answer in time, or a question that cannot be
// shown is ErrLocked. No question is a yes.
func (o *openStore) answer(prompt dbus.ObjectPath) (dbus.Variant, error) {
	if prompt == noObject {
		return dbus.Variant{}, nil
	}
	completed := []dbus.MatchOption{dbus.WithMatchObjectPath(prompt), dbus.WithMatchInterface(promptInterface), dbus.WithMatchMember("Completed")}
	if err := o.conn.AddMatchSignal(completed...); err != nil {
		return dbus.Variant{}, storeError(err)
	}
	defer func() { _ = o.conn.RemoveMatchSignal(completed...) }()
	signals := make(chan *dbus.Signal, 8)
	o.conn.Signal(signals)
	defer o.conn.RemoveSignal(signals)
	// The window's id would put the question above it; bava has none to give
	// on every desktop, and the question shows without.
	if err := o.call(prompt, promptInterface+".Prompt", "").Err; err != nil {
		return dbus.Variant{}, errors.Join(ErrLocked, err)
	}
	timeout := time.NewTimer(o.answerWait)
	defer timeout.Stop()
	for {
		select {
		case signal, open := <-signals:
			if !open {
				return dbus.Variant{}, fmt.Errorf("%w: the connection ended", ErrLocked)
			}
			if signal.Path != prompt || signal.Name != promptInterface+".Completed" {
				continue
			}
			var dismissed bool
			var result dbus.Variant
			if err := dbus.Store(signal.Body, &dismissed, &result); err != nil {
				return dbus.Variant{}, fmt.Errorf("password store: %w", err)
			}
			if dismissed {
				return dbus.Variant{}, ErrLocked
			}
			return result, nil
		case <-timeout.C:
			_ = o.call(prompt, promptInterface+".Dismiss")
			return dbus.Variant{}, ErrLocked
		}
	}
}

// storeError is a call's error as the callers of this package know it.
func storeError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrNoAnswer
	}
	var e dbus.Error
	if errors.As(err, &e) {
		switch e.Name {
		case lockedError:
			return ErrLocked
		case goneError:
			return ErrNotFound
		// The bus's own words for an answer that never came.
		case "org.freedesktop.DBus.Error.NoReply", "org.freedesktop.DBus.Error.Timeout", "org.freedesktop.DBus.Error.TimedOut":
			return ErrNoAnswer
		}
	}
	return fmt.Errorf("password store: %w", err)
}
