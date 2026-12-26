package secrets

import (
	"context"
	"errors"
	"fmt"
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
		wait: answerWait,
	}
}

// secretService keeps each value as an entry of the store's default
// collection. Every use has a connection of its own, closed after it: the
// store forgets the session with it.
type secretService struct {
	connect func() (*dbus.Conn, error)
	wait    time.Duration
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

// openStore is the store for the length of one use.
type openStore struct {
	conn    *dbus.Conn
	session dbus.ObjectPath
	wait    time.Duration
}

// open reaches the store. No bus, no store on it, or one that does not
// answer, is ErrNoSafe.
func (s *secretService) open() (*openStore, error) {
	conn, err := s.connect()
	if err != nil {
		return nil, errors.Join(ErrNoSafe, err)
	}
	store := &openStore{conn: conn, wait: s.wait}
	var output dbus.Variant
	if err := store.call(servicePath, serviceInterface+".OpenSession", "plain", dbus.MakeVariant("")).Store(&output, &store.session); err != nil {
		conn.Close()
		return nil, errors.Join(ErrNoSafe, err)
	}
	return store, nil
}

func (o *openStore) close() { _ = o.conn.Close() }

func (o *openStore) call(path dbus.ObjectPath, method string, args ...any) *dbus.Call {
	ctx, cancel := context.WithTimeout(context.Background(), callWait)
	defer cancel()
	return o.conn.Object(serviceName, path).CallWithContext(ctx, method, 0, args...)
}

// find is bava's entry of that name, unlocked: none, one, or in a store
// changed by hand more. The user is asked only when it is there and locked.
func (o *openStore) find(name string) ([]dbus.ObjectPath, error) {
	var unlocked, locked []dbus.ObjectPath
	if err := o.call(servicePath, serviceInterface+".SearchItems", own(name)).Store(&unlocked, &locked); err != nil {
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
	if err := o.conn.AddMatchSignal(dbus.WithMatchObjectPath(prompt), dbus.WithMatchInterface(promptInterface), dbus.WithMatchMember("Completed")); err != nil {
		return dbus.Variant{}, storeError(err)
	}
	signals := make(chan *dbus.Signal, 8)
	o.conn.Signal(signals)
	defer o.conn.RemoveSignal(signals)
	// The window's id would put the question above it; bava has none to give
	// on every desktop, and the question shows without.
	if err := o.call(prompt, promptInterface+".Prompt", "").Err; err != nil {
		return dbus.Variant{}, errors.Join(ErrLocked, err)
	}
	timeout := time.NewTimer(o.wait)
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
	var e dbus.Error
	if errors.As(err, &e) {
		switch e.Name {
		case lockedError:
			return ErrLocked
		case goneError:
			return ErrNotFound
		}
	}
	return fmt.Errorf("password store: %w", err)
}
