package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/zendev-sh/goai/provider"
	"github.com/zendev-sh/goai/provider/anthropic"
	"github.com/zendev-sh/goai/provider/compat"
)

// The online services AI settings offer.
const (
	OpenAI     = "openai"
	Anthropic  = "anthropic"
	Google     = "google"
	OpenRouter = "openrouter"
	Mistral    = "mistral"
	XAI        = "xai"
	DeepSeek   = "deepseek"
)

// How Bava talks to a service: the common format most understand, or
// Anthropic's own.
const (
	FormatCommon    = "common"
	FormatAnthropic = "anthropic"
)

// OnlineRoom is the room assumed for an online model when the service does
// not say: what current models from the listed services meet or exceed.
const OnlineRoom = 128_000

// anthropicVersion is the version of Anthropic's format Bava speaks.
const anthropicVersion = "2023-06-01"

// Service is one choice in AI settings: its usual address, filled in when
// picked, and the format it is spoken to in.
type Service struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Format  string `json:"format"`
}

// Services are the online services AI settings offer, in order. A new one
// that speaks the common format is one line here.
func Services() []Service {
	return []Service{
		{OpenAI, "OpenAI", "https://api.openai.com/v1", FormatCommon},
		{Anthropic, "Anthropic", "https://api.anthropic.com", FormatAnthropic},
		{Google, "Google", "https://generativelanguage.googleapis.com/v1beta/openai", FormatCommon},
		{OpenRouter, "OpenRouter", "https://openrouter.ai/api/v1", FormatCommon},
		{Mistral, "Mistral", "https://api.mistral.ai/v1", FormatCommon},
		{XAI, "xAI", "https://api.x.ai/v1", FormatCommon},
		{DeepSeek, "DeepSeek", "https://api.deepseek.com/v1", FormatCommon},
		{Other, "Other", "", FormatCommon},
	}
}

func formatOf(service string) string {
	if service == Anthropic {
		return FormatAnthropic
	}
	return FormatCommon
}

// The kinds of failure a service answers with, which the window words.
const (
	ErrBadKey         = "badKey"
	ErrQuota          = "quota"
	ErrRateLimit      = "rateLimit"
	ErrUnreachable    = "unreachable"
	ErrModelGone      = "modelGone"
	ErrRefusedPicture = "refusedPicture"
)

// CodeError is a failure with a code the window words and the cause as the
// service or the system gave it, with no key in it.
type CodeError struct {
	Code  string
	Cause string
}

func (e *CodeError) Error() string { return e.Code + ": " + e.Cause }

// IsCode says whether err carries code.
func IsCode(err error, code string) bool {
	var c *CodeError
	return errors.As(err, &c) && c.Code == code
}

// Classify gives a service's answer its code: the HTTP status, and the
// words of the error body where a status means more than one thing.
func Classify(status int, body string) string {
	lower := strings.ToLower(body)
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return ErrBadKey
	case status == http.StatusPaymentRequired:
		return ErrQuota
	case status == http.StatusTooManyRequests:
		if strings.Contains(lower, "quota") || strings.Contains(lower, "credit") || strings.Contains(lower, "billing") || strings.Contains(lower, "balance") {
			return ErrQuota
		}
		return ErrRateLimit
	case status == http.StatusNotFound && strings.Contains(lower, "model"):
		return ErrModelGone
	case status == http.StatusBadRequest && strings.Contains(lower, "image"):
		return ErrRefusedPicture
	}
	return ""
}

// Scrub takes key out of text, so it never reaches an error, a log or a
// chat file.
func Scrub(text, key string) string {
	if key == "" {
		return text
	}
	return strings.ReplaceAll(text, key, "•••")
}

// Checked is what Check key found: the models the key can use, and each
// one's room where the service says.
type Checked struct {
	Models []string       `json:"models"`
	Rooms  map[string]int `json:"rooms"`
}

// RoomOf is a model's room as checked, else OnlineRoom.
func RoomOf(c Checked, model string) int {
	if r := c.Rooms[model]; r > 0 {
		return r
	}
	return OnlineRoom
}

// CheckKey asks the service at address which models key can use. It sends
// the key and nothing else, to that address only.
func CheckKey(ctx context.Context, client *http.Client, service, address, key string) (Checked, error) {
	b := strings.TrimRight(strings.TrimSpace(address), "/")
	if _, err := base(b); err != nil {
		return Checked{}, &CodeError{Code: ErrUnreachable, Cause: err.Error()}
	}
	modelsURL := b + "/models"
	if formatOf(service) == FormatAnthropic {
		modelsURL = b + "/v1/models"
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return Checked{}, &CodeError{Code: ErrUnreachable, Cause: err.Error()}
	}
	if formatOf(service) == FormatAnthropic {
		req.Header.Set("x-api-key", key)
		req.Header.Set("anthropic-version", anthropicVersion)
	} else {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := clientOr(client).Do(req)
	if err != nil {
		return Checked{}, &CodeError{Code: ErrUnreachable, Cause: Scrub(err.Error(), key)}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		code := Classify(resp.StatusCode, string(raw))
		if code == "" {
			code = ErrUnreachable
		}
		return Checked{}, &CodeError{Code: code, Cause: Scrub(fmt.Sprintf("the service answered %s", resp.Status), key)}
	}
	var list struct {
		Data []struct {
			ID            string `json:"id"`
			ContextLength int    `json:"context_length"`
		} `json:"data"`
	}
	if err := jsonUnmarshal(raw, &list); err != nil {
		return Checked{}, &CodeError{Code: ErrUnreachable, Cause: "the service's answer could not be read"}
	}
	c := Checked{Rooms: map[string]int{}}
	for _, m := range list.Data {
		if m.ID == "" {
			continue
		}
		c.Models = append(c.Models, m.ID)
		if m.ContextLength > 0 {
			c.Rooms[m.ID] = m.ContextLength
		}
	}
	return c, nil
}

// OnlineChat is the online model to send a chat to, with its key. It calls
// nothing until a message is sent, and never reads an address or a key
// from the environment.
func OnlineChat(client *http.Client, service, address, model, key string) provider.LanguageModel {
	b := strings.TrimRight(strings.TrimSpace(address), "/")
	if formatOf(service) == FormatAnthropic {
		return anthropic.Chat(model, anthropic.WithBaseURL(b), anthropic.WithAPIKey(key),
			anthropic.WithHTTPClient(clientOr(client)), anthropic.WithSkipEnvResolve())
	}
	return compat.Chat(model, compat.WithBaseURL(b), compat.WithAPIKey(key), compat.WithHTTPClient(clientOr(client)), compat.WithProviderID(service))
}
