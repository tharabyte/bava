package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tharabyte/bava/internal/config"
)

func TestDefaultsWhenTheFileIsAbsent(t *testing.T) {
	settings, err := config.LoadFrom(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if settings.DebounceMS != config.Defaults().DebounceMS {
		t.Errorf("DebounceMS = %d, want the default", settings.DebounceMS)
	}
	if settings.LayoutEngine != config.Defaults().LayoutEngine {
		t.Errorf("LayoutEngine = %q, want the default", settings.LayoutEngine)
	}
}

func TestSettingsRoundTripThroughDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := config.Settings{DebounceMS: 400, LayoutEngine: "dagre", Autosave: config.AutosaveAfterDelay, AutosaveDelayMS: 2500, PageWidth: "narrow",
		AllowAgents: true, AgentPort: 7400, AgentIdleMinutes: 30, ModelWaitSeconds: 60, AllowAIEdits: true, LocalRoom: config.DefaultLocalRoom, LocalSees: "unknown", ActiveModel: config.LocalModelID}

	if err := config.SaveTo(path, want); err != nil {
		t.Fatalf("SaveTo: %v", err)
	}
	got, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip: got %+v, want %+v", got, want)
	}
}

// A settings file someone hand-edited into invalid JSON must not stop the app
// starting. Settings are a preference; the app is the point.
func TestMalformedFileFallsBackToDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	settings, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom returned an error rather than falling back: %v", err)
	}
	if !reflect.DeepEqual(settings, config.Defaults()) {
		t.Errorf("settings = %+v, want defaults", settings)
	}
}

// A partial file is the normal case once a newer version adds a key.
func TestMissingKeysTakeTheirDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"debounceMs": 500}`), 0o644); err != nil {
		t.Fatal(err)
	}

	settings, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if settings.DebounceMS != 500 {
		t.Errorf("DebounceMS = %d", settings.DebounceMS)
	}
	if settings.LayoutEngine != config.Defaults().LayoutEngine {
		t.Errorf("LayoutEngine = %q, want the default", settings.LayoutEngine)
	}
}

// Nonsense values would otherwise reach the render pipeline and the debounce.
func TestInvalidValuesAreRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"debounceMs": -1, "layoutEngine": "nomnoml"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	settings, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if settings.DebounceMS != config.Defaults().DebounceMS {
		t.Errorf("a negative debounce was accepted: %d", settings.DebounceMS)
	}
	if settings.LayoutEngine != config.Defaults().LayoutEngine {
		t.Errorf("an unknown engine was accepted: %q", settings.LayoutEngine)
	}
}

func TestPathIsUnderTheUsersConfigDirectory(t *testing.T) {
	path, err := config.Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if filepath.Base(path) != "settings.json" {
		t.Errorf("path = %q", path)
	}
	if !filepath.IsAbs(path) {
		t.Errorf("path %q is not absolute", path)
	}
}

// bava's own folder holds the settings and the custom icon library side by side.
func TestDirHoldsTheSettingsAndTheIcons(t *testing.T) {
	dir, err := config.Dir()
	if err != nil {
		t.Fatal(err)
	}
	path, _ := config.Path()
	if filepath.Dir(path) != dir || filepath.Base(dir) != "bava" {
		t.Errorf("dir = %q, settings at %q", dir, path)
	}
	icons, _ := config.IconsDir()
	if icons != filepath.Join(dir, "icons") {
		t.Errorf("icons at %q", icons)
	}
}

// Autosave writes to the user's files without being asked. It is opt-in.
func TestAutosaveDefaultsToOff(t *testing.T) {
	settings := config.Defaults()
	if settings.Autosave != config.AutosaveOff {
		t.Errorf("Autosave = %q, want %q", settings.Autosave, config.AutosaveOff)
	}
	if settings.AutosaveDelayMS != 1000 {
		t.Errorf("AutosaveDelayMS = %d, want 1000", settings.AutosaveDelayMS)
	}
}

// A mode this version does not know (a typo, or a newer version's setting)
// must not turn into some other kind of autosave. Off is the only safe guess.
func TestUnknownAutosaveModeFallsBackToOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"autosave": "onWindowChange"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	settings, err := config.LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if settings.Autosave != config.AutosaveOff {
		t.Errorf("Autosave = %q, want off", settings.Autosave)
	}
}

func TestAutosaveDelayIsClampedToASensibleRange(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"zero takes the default", 0, 1000},
		{"negative takes the default", -5, 1000},
		{"too fast writes on every keystroke", 10, config.MinAutosaveDelayMS},
		{"in range is kept", 3000, 3000},
		{"too slow is not autosave any more", 10_000_000, config.MaxAutosaveDelayMS},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := config.SaveTo(path, config.Settings{AutosaveDelayMS: tc.in}); err != nil {
				t.Fatal(err)
			}
			got, err := config.LoadFrom(path)
			if err != nil {
				t.Fatal(err)
			}
			if got.AutosaveDelayMS != tc.want {
				t.Errorf("AutosaveDelayMS = %d, want %d", got.AutosaveDelayMS, tc.want)
			}
		})
	}
}

// Verbose logging records more detail (still never content) and is opt-in.
func TestVerboseLoggingDefaultsToOff(t *testing.T) {
	if config.Defaults().VerboseLogging {
		t.Error("VerboseLogging defaults to on")
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := config.SaveTo(path, config.Settings{VerboseLogging: true}); err != nil {
		t.Fatal(err)
	}
	got, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.VerboseLogging {
		t.Error("VerboseLogging did not survive a save")
	}
}

// Attaching arrows and the side-middle snap are on unless the
// user turns them off, including for a settings file written before they
// existed.
func TestArrowSettingsDefaultOn(t *testing.T) {
	if d := config.Defaults(); !d.ArrowBinding || !d.MidpointSnap {
		t.Fatalf("defaults: ArrowBinding=%v MidpointSnap=%v, want both on", d.ArrowBinding, d.MidpointSnap)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"debounceMs": 300}`), 0o644); err != nil {
		t.Fatal(err)
	}
	older, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if !older.ArrowBinding || !older.MidpointSnap {
		t.Errorf("an older file: ArrowBinding=%v MidpointSnap=%v, want both on", older.ArrowBinding, older.MidpointSnap)
	}
	if err := os.WriteFile(path, []byte(`{"arrowBinding": false, "midpointSnap": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	off, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if off.ArrowBinding || off.MidpointSnap {
		t.Errorf("turned off: ArrowBinding=%v MidpointSnap=%v, want both off", off.ArrowBinding, off.MidpointSnap)
	}
}

// Snapping to objects is off unless the user turns it on,
// including for a settings file written before it
// existed, and it survives a save.
func TestObjectSnapDefaultOff(t *testing.T) {
	if config.Defaults().ObjectSnap {
		t.Fatal("defaults: ObjectSnap is on, want off")
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"arrowBinding": true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	older, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if older.ObjectSnap {
		t.Error("an older file: ObjectSnap is on, want off")
	}
	on := config.Defaults()
	on.ObjectSnap = true
	if err := config.SaveTo(path, on); err != nil {
		t.Fatal(err)
	}
	got, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.ObjectSnap {
		t.Error("ObjectSnap did not survive a save")
	}
}

// The page width a page shows at when neither it nor its Space sets one.
func TestPageWidthDefaultsToWideAndRefusesOthers(t *testing.T) {
	if got := config.Defaults().PageWidth; got != "wide" {
		t.Errorf("default PageWidth = %q, want wide", got)
	}
	for value, want := range map[string]string{"narrow": "narrow", "full": "full", "huge": "wide", "": "wide"} {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(`{"pageWidth": "`+value+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		settings, err := config.LoadFrom(path)
		if err != nil {
			t.Fatalf("pageWidth %q: %v", value, err)
		}
		if settings.PageWidth != want {
			t.Errorf("pageWidth %q read as %q, want %q", value, settings.PageWidth, want)
		}
	}
}

// The AI is off until the user turns it on: no agent may connect and no
// AI may change a page on a fresh install.
func TestAgentsAndAIEditsStartOff(t *testing.T) {
	d := config.Defaults()
	if d.AllowAgents || d.AllowAIEdits {
		t.Errorf("defaults allow agents %v, AI edits %v; want both off", d.AllowAgents, d.AllowAIEdits)
	}
	if d.AgentPort != config.DefaultAgentPort {
		t.Errorf("AgentPort = %d, want %d", d.AgentPort, config.DefaultAgentPort)
	}
}

// A port no program may listen on as a user falls back to the default.
func TestAgentPortOutOfRangeFallsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, bad := range []string{"0", "80", "70000", "-5"} {
		if err := os.WriteFile(path, []byte(`{"agentPort": `+bad+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		settings, _ := config.LoadFrom(path)
		if settings.AgentPort != config.DefaultAgentPort {
			t.Errorf("agentPort %s: got %d, want the default", bad, settings.AgentPort)
		}
	}
}

func TestLocalModelStartsUnsetAndRoundTrips(t *testing.T) {
	d := config.Defaults()
	if d.LocalApp != "" || d.LocalAddress != "" || d.LocalModel != "" || d.LocalRoom != config.DefaultLocalRoom || d.LocalSees != "unknown" {
		t.Fatalf("defaults: %+v", d)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	want := config.Defaults()
	want.LocalApp, want.LocalAddress, want.LocalModel = "ollama", "http://localhost:11434", "qwen3:8b"
	want.LocalRoom, want.LocalRoomSet, want.LocalSees = 32768, true, "yes"
	if err := config.SaveTo(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := config.LoadFrom(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: %+v, want %+v (%v)", got, want, err)
	}
}

func TestLocalModelNonsenseFallsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"localApp":"cloud","localRoom":-3,"localSees":"maybe"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := config.LoadFrom(path)
	if got.LocalApp != "" || got.LocalRoom != config.DefaultLocalRoom || got.LocalSees != "unknown" {
		t.Fatalf("got %+v", got)
	}
}

func TestOnlineModelsRoundTripWithoutKeys(t *testing.T) {
	d := config.Defaults()
	if len(d.OnlineModels) != 0 || d.AIConsent || d.ActiveModel != config.LocalModelID {
		t.Fatalf("defaults %+v", d)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	want := config.Defaults()
	want.AIConsent, want.AIConsentAt = true, "2026-12-01T10:00:00Z"
	want.OnlineModels = []config.OnlineModel{{ID: "m1", Name: "Work account", Service: "anthropic", Address: "https://api.anthropic.com", Model: "claude-x", Room: 200000}}
	want.ActiveModel = "m1"
	if err := config.SaveTo(path, want); err != nil {
		t.Fatal(err)
	}
	got, _ := config.LoadFrom(path)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip %+v", got)
	}
	// An active model that is no longer there falls back to the local one.
	_ = os.WriteFile(path, []byte(`{"activeModel":"gone","onlineModels":[{"id":"m1","name":"x","service":"openai","address":"https://api.openai.com/v1","model":"gpt-x","room":-1}]}`), 0o644)
	got, _ = config.LoadFrom(path)
	if got.ActiveModel != config.LocalModelID || got.OnlineModels[0].Room != 128000 {
		t.Fatalf("sanitised %+v", got)
	}
}

// An agent is never let go for being idle unless the user picks a time, and a
// model app is given 10 seconds to answer; values outside the ranges fall back.
func TestLimitsDefaultAndOutOfRange(t *testing.T) {
	d := config.Defaults()
	if d.AgentIdleMinutes != 0 || d.ModelWaitSeconds != config.DefaultModelWaitSeconds || config.DefaultModelWaitSeconds != 10 {
		t.Fatalf("defaults: idle %d, wait %d; want 0 and 10", d.AgentIdleMinutes, d.ModelWaitSeconds)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, c := range []struct {
		file       string
		idle, wait int
	}{
		{`{}`, 0, 10},
		{`{"agentIdleMinutes": -5, "modelWaitSeconds": 0}`, 0, 10},
		{`{"agentIdleMinutes": 2000, "modelWaitSeconds": 9999}`, 0, 10},
		{`{"agentIdleMinutes": 45, "modelWaitSeconds": 45}`, 45, 45},
		{`{"agentIdleMinutes": 1440, "modelWaitSeconds": 600}`, 1440, 600},
	} {
		if err := os.WriteFile(path, []byte(c.file), 0o644); err != nil {
			t.Fatal(err)
		}
		settings, _ := config.LoadFrom(path)
		if settings.AgentIdleMinutes != c.idle || settings.ModelWaitSeconds != c.wait {
			t.Errorf("%s: idle %d, wait %d; want %d and %d", c.file, settings.AgentIdleMinutes, settings.ModelWaitSeconds, c.idle, c.wait)
		}
	}
}
