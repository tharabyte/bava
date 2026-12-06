package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/model"
)

// ConnectResult is the models the app offers, or why it could not be
// reached.
type ConnectResult struct {
	Models  []string `json:"models"`
	Problem string   `json:"problem"`
}

// ModelService is AI settings' side of the models: one on this computer,
// and online ones with the user's keys. It calls an address only when
// asked: on Connect, on choosing a model, and on Check key.
type ModelService struct {
	client   *http.Client
	keys     *Keys
	settings func() config.Settings
}

// ModelServiceOptions wire the service, made in main.
type ModelServiceOptions struct {
	// Client talks to models; nil is bava's own, which follows no redirect.
	Client *http.Client
	Keys   *Keys
	// Settings reads AI settings as they are now.
	Settings func() config.Settings
}

// NewModelService talks to apps through client; nil is bava's own.
func NewModelService(client *http.Client) *ModelService {
	return NewModelServiceWith(ModelServiceOptions{Client: client})
}

// NewModelServiceWith is the service with its keys and settings.
func NewModelServiceWith(opts ModelServiceOptions) *ModelService {
	if opts.Keys == nil {
		opts.Keys = NewKeys(nil)
	}
	if opts.Settings == nil {
		opts.Settings = func() config.Settings { s, _ := config.Load(); return s }
	}
	return &ModelService{client: opts.Client, keys: opts.Keys, settings: opts.Settings}
}

// ProblemNoConsent: an online model was added before the user agreed to
// send their work to the services they set up.
const ProblemNoConsent = "noConsent"

// Services are the online services AI settings offer, in order.
func (s *ModelService) Services() []model.Service {
	return model.Services()
}

// CheckResult is the models a key can use, with their rooms, or why not.
type CheckResult struct {
	Models  []string       `json:"models"`
	Rooms   map[string]int `json:"rooms"`
	Problem string         `json:"problem"`
	Cause   string         `json:"cause"`
}

// CheckKey asks the service which models key can use, sending the key and
// nothing else, to address only. The key is not kept. Nothing is sent
// before the user agrees: consent given before, or the box ticked in the
// form now (agreed).
func (s *ModelService) CheckKey(service, address, key string, agreed bool) CheckResult {
	if !agreed && !s.settings().AIConsent {
		return CheckResult{Problem: ProblemNoConsent}
	}
	checked, err := model.CheckKey(context.Background(), s.client, service, address, key)
	var c *model.CodeError
	if errors.As(err, &c) {
		return CheckResult{Problem: c.Code, Cause: model.Scrub(c.Cause, key)}
	}
	if err != nil {
		return CheckResult{Problem: model.ErrUnreachable, Cause: model.Scrub(err.Error(), key)}
	}
	return CheckResult{Models: checked.Models, Rooms: checked.Rooms}
}

// CheckSavedKey is CheckKey for a model already added, with the key the
// password safe keeps for it, so editing the model never shows the key to
// the window. No such model, or no key kept, answers ProblemNoKey.
func (s *ModelService) CheckSavedKey(id string) CheckResult {
	settings := s.settings()
	if !settings.AIConsent {
		return CheckResult{Problem: ProblemNoConsent}
	}
	for _, m := range settings.OnlineModels {
		if m.ID != id {
			continue
		}
		key, err := s.keys.Get(id)
		if err != nil || key == "" {
			return CheckResult{Problem: ProblemNoKey}
		}
		return s.CheckKey(m.Service, m.Address, key, false)
	}
	return CheckResult{Problem: ProblemNoKey}
}

// OnlineAdded is the new model's id, whether its key outlasts this run, or
// why it was not added.
type OnlineAdded struct {
	ID      string `json:"id"`
	Kept    bool   `json:"kept"`
	Problem string `json:"problem"`
}

// AddOnline keeps key in the password safe for a new online model and
// answers its id; the window then saves the model, without the key, in
// settings. Refused before the user agreed to send their work.
func (s *ModelService) AddOnline(m config.OnlineModel, key string) OnlineAdded {
	if !s.settings().AIConsent {
		return OnlineAdded{Problem: ProblemNoConsent}
	}
	id := m.ID
	if id == "" {
		var r [6]byte
		_, _ = rand.Read(r[:])
		id = hex.EncodeToString(r[:])
	}
	kept, err := s.keys.Set(id, key)
	if err != nil {
		return OnlineAdded{Problem: "safe: " + err.Error()}
	}
	return OnlineAdded{ID: id, Kept: kept}
}

// RemoveOnline deletes an online model's key, answering why the safe kept
// it, or nothing.
func (s *ModelService) RemoveOnline(id string) string {
	if err := s.keys.Delete(id); err != nil {
		return "safe: " + err.Error()
	}
	return ""
}

// Withdraw deletes every online model's key, answering why the safe kept
// one, or nothing; only then does the window clear the models and the
// consent.
func (s *ModelService) Withdraw() string {
	problem := ""
	for _, m := range s.settings().OnlineModels {
		if err := s.keys.Delete(m.ID); err != nil && problem == "" {
			problem = "safe: " + err.Error()
		}
	}
	return problem
}

// UsualAddress is where an app of that kind listens unless changed.
func (s *ModelService) UsualAddress(kind string) string {
	return model.UsualAddress(kind)
}

// Connect asks the app at address which models it offers.
func (s *ModelService) Connect(kind, address string) ConnectResult {
	models, err := model.Connect(context.Background(), s.client, address)
	if err != nil {
		return ConnectResult{Problem: err.Error()}
	}
	return ConnectResult{Models: models}
}

// Read is what the app says about model: its room and whether it sees
// pictures.
func (s *ModelService) Read(kind, address, name string) model.Report {
	return model.Read(context.Background(), s.client, kind, address, name)
}
