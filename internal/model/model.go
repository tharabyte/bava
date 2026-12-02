// Package model talks to a model app the user runs on this computer, at the
// address they connected, in the common format most such apps understand.
// It never looks for an app by itself and never calls another address.
package model

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zendev-sh/goai/provider"
	"github.com/zendev-sh/goai/provider/compat"
)

// The kinds of model app AI settings offers.
const (
	Ollama   = "ollama"
	LMStudio = "lmstudio"
	Other    = "other"
)

// DefaultRoom is the room assumed when the app does not say: the usual
// default of local model apps.
const DefaultRoom = 4096

// What the app says about the model seeing pictures.
const (
	SeesYes     = "yes"
	SeesNo      = "no"
	SeesUnknown = "unknown"
)

// askTimeout bounds a question to the app; answering a chat has no bound
// but the user's Stop.
const askTimeout = 10 * time.Second

// UsualAddress is where an app of that kind listens unless its user
// changed it; Other has none.
func UsualAddress(kind string) string {
	switch kind {
	case Ollama:
		return "http://localhost:11434"
	case LMStudio:
		return "http://localhost:1234"
	}
	return ""
}

// base is the app's address as typed, without a trailing slash or the
// common format's /v1, which bava adds itself.
func base(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", errors.New("no address")
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%q is not an http address", address)
	}
	trimmed := strings.TrimRight(address, "/")
	trimmed = strings.TrimSuffix(trimmed, "/v1")
	return strings.TrimRight(trimmed, "/"), nil
}

// staying is the client bava talks to a model app with: it never follows
// a redirect, so an app or anything at its address cannot send bava to
// another address.
var staying = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func clientOr(c *http.Client) *http.Client {
	if c == nil {
		return staying
	}
	if c.CheckRedirect == nil {
		kept := *c
		kept.CheckRedirect = staying.CheckRedirect
		return &kept
	}
	return c
}

// Connect asks the app at address which models it offers.
func Connect(ctx context.Context, client *http.Client, address string) ([]string, error) {
	b, err := base(address)
	if err != nil {
		return nil, err
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := get(ctx, client, b+"/v1/models", &list); err != nil {
		return nil, fmt.Errorf("nothing answered at %s: %w", b, err)
	}
	models := make([]string, 0, len(list.Data))
	for _, m := range list.Data {
		if m.ID != "" {
			models = append(models, m.ID)
		}
	}
	return models, nil
}

// Report is what the app says about one model.
type Report struct {
	// Room is how many tokens a chat may hold: the app's own figure when
	// RoomTold, else DefaultRoom.
	Room     int    `json:"room"`
	RoomTold bool   `json:"roomTold"`
	Sees     string `json:"sees"`
}

// Read asks the app what it says about model, where an app of that kind
// says anything; an app that says nothing gets the defaults.
func Read(ctx context.Context, client *http.Client, kind, address, model string) Report {
	r := Report{Room: DefaultRoom, Sees: SeesUnknown}
	b, err := base(address)
	if err != nil {
		return r
	}
	switch kind {
	case Ollama:
		readOllama(ctx, client, b, model, &r)
	case LMStudio:
		readLMStudio(ctx, client, b, model, &r)
	default:
		readLlamaCpp(ctx, client, b, &r)
	}
	return r
}

// readOllama: the room the loaded model runs with (the model's own
// maximum is not what the app gives it), and whether it sees pictures.
func readOllama(ctx context.Context, client *http.Client, b, model string, r *Report) {
	var ps struct {
		Models []struct {
			Name          string `json:"name"`
			Model         string `json:"model"`
			ContextLength int    `json:"context_length"`
		} `json:"models"`
	}
	if get(ctx, client, b+"/api/ps", &ps) == nil {
		for _, m := range ps.Models {
			if (m.Name == model || m.Model == model) && m.ContextLength > 0 {
				r.Room, r.RoomTold = m.ContextLength, true
			}
		}
	}
	var show struct {
		Capabilities []string `json:"capabilities"`
	}
	if post(ctx, client, b+"/api/show", map[string]string{"model": model}, &show) == nil && show.Capabilities != nil {
		r.Sees = SeesNo
		for _, c := range show.Capabilities {
			if c == "vision" {
				r.Sees = SeesYes
			}
		}
	}
}

func readLMStudio(ctx context.Context, client *http.Client, b, model string, r *Report) {
	var list struct {
		Data []struct {
			ID                  string `json:"id"`
			Type                string `json:"type"`
			LoadedContextLength int    `json:"loaded_context_length"`
		} `json:"data"`
	}
	if get(ctx, client, b+"/api/v0/models", &list) != nil {
		return
	}
	for _, m := range list.Data {
		if m.ID != model {
			continue
		}
		if m.LoadedContextLength > 0 {
			r.Room, r.RoomTold = m.LoadedContextLength, true
		}
		switch m.Type {
		case "vlm":
			r.Sees = SeesYes
		case "llm":
			r.Sees = SeesNo
		}
	}
}

// readLlamaCpp reads llama.cpp's server, the usual app behind Other.
func readLlamaCpp(ctx context.Context, client *http.Client, b string, r *Report) {
	var props struct {
		Settings *struct {
			NCtx int `json:"n_ctx"`
		} `json:"default_generation_settings"`
		Modalities *struct {
			Vision bool `json:"vision"`
		} `json:"modalities"`
	}
	if get(ctx, client, b+"/props", &props) != nil {
		return
	}
	if props.Settings != nil && props.Settings.NCtx > 0 {
		r.Room, r.RoomTold = props.Settings.NCtx, true
	}
	if props.Modalities != nil {
		r.Sees = SeesNo
		if props.Modalities.Vision {
			r.Sees = SeesYes
		}
	}
}

// Chat is the model to send a chat to. It calls nothing until a message
// is sent.
func Chat(client *http.Client, address, model string) provider.LanguageModel {
	b, err := base(address)
	if err != nil {
		b = address
	}
	return compat.Chat(model, compat.WithBaseURL(b+"/v1"), compat.WithHTTPClient(clientOr(client)), compat.WithProviderID("local"))
}

func get(ctx context.Context, client *http.Client, u string, out any) error {
	return do(ctx, client, http.MethodGet, u, nil, out)
}

func post(ctx context.Context, client *http.Client, u string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return do(ctx, client, http.MethodPost, u, strings.NewReader(string(raw)), out)
}

func do(ctx context.Context, client *http.Client, method, u string, body io.Reader, out any) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := clientOr(client).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the app answered %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

func jsonUnmarshal(raw []byte, out any) error { return json.Unmarshal(raw, out) }
