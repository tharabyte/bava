// Package config holds user preferences.
//
// Preferences are bava's own state, not the user's work: they live in the
// platform config directory rather than in a document, and losing them costs a
// preference rather than a file. A settings file that cannot be read never
// stops the app starting.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tharabyte/bava/internal/layout"
)

// Settings are the values a user can change.
//
// The render values are named here so a change is a preference rather than a
// rebuild.
type Settings struct {
	// DebounceMS is the quiet period before a render is issued. 250 is the
	// measured value: dagre 12ms, elk 7ms, TALA 96ms on a ~25 node diagram.
	DebounceMS int `json:"debounceMs"`
	// LayoutEngine is the default for diagrams that do not name one.
	LayoutEngine string `json:"layoutEngine"`
	// Autosave is when an open, titled document is written without being
	// asked: never, a quiet period after the last change, or when the window
	// loses focus: off, afterDelay, onFocusChange.
	Autosave string `json:"autosave"`
	// AutosaveDelayMS is the quiet period for AutosaveAfterDelay.
	AutosaveDelayMS int `json:"autosaveDelayMs"`
	// VerboseLogging adds debug detail to bava's log while someone reproduces
	// a problem. Off by default; the log never holds content at any level.
	VerboseLogging bool `json:"verboseLogging"`
	// ArrowBinding is whether an arrow's ends attach to the shapes they are
	// dropped on; Cmd/Ctrl turns it over for one drag. On by default.
	ArrowBinding bool `json:"arrowBinding"`
	// MidpointSnap is whether an arrow end snaps to a side's middle. On by
	// default.
	MidpointSnap bool `json:"midpointSnap"`
	// ObjectSnap is whether a moved, resized or drawn shape snaps to other
	// elements' edges, centres and spacing; Cmd/Ctrl turns it over for one
	// drag. Off by default, so shapes move freely.
	ObjectSnap bool `json:"objectSnap"`
	// PageWidth is how wide a page shows in the Document when neither the
	// page nor its Space sets one: narrow, wide or full. A preference of this
	// viewer, never written into a page. Wide by default.
	PageWidth string `json:"pageWidth"`
	// AllowAgents is whether an AI agent the user runs on this computer may
	// connect to bava. Off by default.
	AllowAgents bool `json:"allowAgents"`
	// AgentPort is the loopback port agents connect to.
	AgentPort int `json:"agentPort"`
	// AgentIdleMinutes is how long an agent may make no call before it is
	// let go and its pages given back; 0, never. Never by default.
	AgentIdleMinutes int `json:"agentIdleMinutes"`
	// ModelWaitSeconds is how long a question to a model app or service
	// (connecting, listing models, checking a key) may wait for an answer.
	// A chat reply is not bounded by it.
	ModelWaitSeconds int `json:"modelWaitSeconds"`
	// AllowAIEdits is whether any AI may change pages; off, the AI only
	// reads and answers. Off by default.
	AllowAIEdits bool `json:"allowAIEdits"`
	// LocalApp is the kind of model app on this computer the user picked:
	// ollama, lmstudio or other; empty when none is set up.
	LocalApp string `json:"localApp"`
	// LocalAddress is where that app listens, as the user left it.
	LocalAddress string `json:"localAddress"`
	// LocalModel is the model chats use.
	LocalModel string `json:"localModel"`
	// LocalRoom is how many tokens a chat may hold: what the app reported,
	// or what the user typed when LocalRoomSet.
	LocalRoom    int  `json:"localRoom"`
	LocalRoomSet bool `json:"localRoomSet"`
	// LocalSees is whether the app says the model sees pictures: yes, no
	// or unknown.
	LocalSees string `json:"localSees"`
	// OnlineModels are the online models the user added. Their keys are in
	// the system's password safe, never here.
	OnlineModels []OnlineModel `json:"onlineModels"`
	// AIConsent is whether the user agreed to send their work to the online
	// services they set up, and AIConsentAt when (RFC 3339).
	AIConsent   bool   `json:"aiConsent"`
	AIConsentAt string `json:"aiConsentAt"`
	// ActiveModel is the model that answers: LocalModelID, or an online
	// model's id.
	ActiveModel string `json:"activeModel"`
}

// OnlineModel is an online model the user added: no key.
type OnlineModel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Service string `json:"service"`
	Address string `json:"address"`
	Model   string `json:"model"`
	// Room is how many tokens a chat may hold; RoomSet when the user typed it.
	Room    int  `json:"room"`
	RoomSet bool `json:"roomSet"`
}

// LocalModelID names the model on this computer as the active model.
const LocalModelID = "local"

// DefaultOnlineRoom is an online model's room when the service does not say.
const DefaultOnlineRoom = 128_000

// DefaultLocalRoom is the room assumed when the app does not say.
const DefaultLocalRoom = 4096

// DefaultAgentPort is where agents connect unless the user picks another.
const DefaultAgentPort = 7341

// The ports a user's program may listen on.
const (
	MinAgentPort = 1024
	MaxAgentPort = 65535
)

// The idle time's range in minutes: up to a day.
const MaxAgentIdleMinutes = 1440

// DefaultModelWaitSeconds is how long a model app is given to answer unless
// the user raises it, and the range they may set.
const (
	DefaultModelWaitSeconds = 10
	MinModelWaitSeconds     = 1
	MaxModelWaitSeconds     = 600
)

// Autosave modes.
const (
	AutosaveOff           = "off"
	AutosaveAfterDelay    = "afterDelay"
	AutosaveOnFocusChange = "onFocusChange"
)

// The autosave delay's range. Below the minimum a save lands mid-word; above
// the maximum it is not autosave in any sense a user would recognise.
const (
	MinAutosaveDelayMS = 200
	MaxAutosaveDelayMS = 60_000
)

// Defaults are what a fresh install uses.
func Defaults() Settings {
	return Settings{
		DebounceMS:   250,
		LayoutEngine: layout.DefaultEngine,
		// Off: writing to someone's files unasked is a choice they make.
		Autosave:        AutosaveOff,
		AutosaveDelayMS: 1000,
		// Arrows attach, and ends snap to side middles.
		ArrowBinding: true,
		MidpointSnap: true,
		// Off: shapes move freely unless asked to snap.
		ObjectSnap: false,
		PageWidth:  "wide",
		// Off: the AI reaches nothing until the user turns it on.
		AllowAgents:  false,
		AgentPort:    DefaultAgentPort,
		AllowAIEdits: false,
		// Never: an agent keeps its session until it goes or bava quits.
		AgentIdleMinutes: 0,
		ModelWaitSeconds: DefaultModelWaitSeconds,
		LocalRoom:        DefaultLocalRoom,
		LocalSees:        "unknown",
		ActiveModel:      LocalModelID,
	}
}

// Dir is bava's own folder in the platform config directory.
func Dir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config directory: %w", err)
	}
	return filepath.Join(dir, "bava"), nil
}

// Path is where settings live on this platform.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// IconsDir is the custom icon library, shared by every Space.
func IconsDir() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "icons"), nil
}

// Load reads the user's settings, falling back to defaults.
func Load() (Settings, error) {
	path, err := Path()
	if err != nil {
		return Defaults(), err
	}
	return LoadFrom(path)
}

// LoadFrom reads settings from a specific file.
//
// A missing, unreadable or malformed file yields defaults and no error: a
// preference file someone hand-edited badly must not stop the app starting.
// Individual values that make no sense are replaced the same way.
func LoadFrom(path string) (Settings, error) {
	lock.RLock()
	defer lock.RUnlock()
	settings, _, _ := read(path)
	return settings, nil
}

// sanitise replaces values that would otherwise reach the render pipeline or
// the debounce as nonsense.
func sanitise(settings Settings) Settings {
	if settings.DebounceMS <= 0 {
		settings.DebounceMS = Defaults().DebounceMS
	}
	if _, err := layout.Resolve(settings.LayoutEngine); err != nil {
		settings.LayoutEngine = Defaults().LayoutEngine
	}
	switch settings.PageWidth {
	case "narrow", "wide", "full":
	default:
		settings.PageWidth = Defaults().PageWidth
	}
	switch settings.Autosave {
	case AutosaveOff, AutosaveAfterDelay, AutosaveOnFocusChange:
	default:
		// Includes a mode from a newer version: never guess a different one.
		settings.Autosave = AutosaveOff
	}
	if settings.AgentPort < MinAgentPort || settings.AgentPort > MaxAgentPort {
		settings.AgentPort = DefaultAgentPort
	}
	if settings.AgentIdleMinutes < 0 || settings.AgentIdleMinutes > MaxAgentIdleMinutes {
		settings.AgentIdleMinutes = 0
	}
	if settings.ModelWaitSeconds < MinModelWaitSeconds || settings.ModelWaitSeconds > MaxModelWaitSeconds {
		settings.ModelWaitSeconds = DefaultModelWaitSeconds
	}
	switch settings.LocalApp {
	case "", "ollama", "lmstudio", "other":
	default:
		settings.LocalApp = ""
	}
	if settings.LocalRoom <= 0 {
		settings.LocalRoom = DefaultLocalRoom
	}
	var online []OnlineModel
	active := false
	for _, m := range settings.OnlineModels {
		if m.ID == "" {
			continue
		}
		if m.Room <= 0 {
			m.Room = DefaultOnlineRoom
		}
		active = active || m.ID == settings.ActiveModel
		online = append(online, m)
	}
	settings.OnlineModels = online
	if !active {
		settings.ActiveModel = LocalModelID
	}
	switch settings.LocalSees {
	case "yes", "no", "unknown":
	default:
		settings.LocalSees = "unknown"
	}
	switch {
	case settings.AutosaveDelayMS <= 0:
		settings.AutosaveDelayMS = Defaults().AutosaveDelayMS
	case settings.AutosaveDelayMS < MinAutosaveDelayMS:
		settings.AutosaveDelayMS = MinAutosaveDelayMS
	case settings.AutosaveDelayMS > MaxAutosaveDelayMS:
		settings.AutosaveDelayMS = MaxAutosaveDelayMS
	}
	return settings
}
