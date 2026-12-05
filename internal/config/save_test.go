package config_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tharabyte/bava/internal/config"
)

// keysOf answers an object's keys in the order the file holds them.
func keysOf(t *testing.T, data []byte) []string {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		t.Fatalf("not an object: %s", data)
	}
	var keys []string
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key.(string))
		var skip json.RawMessage
		if err := decoder.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// Keys a newer bava wrote, at the top and inside an online model, survive a
// save by this one (the file format's forward-compatibility rule), after the
// keys it knows, which keep their usual order.
func TestUnknownKeysSurviveASave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	written := `{
  "laterKey": true,
  "debounceMs": 300,
  "onlineModels": [{"id": "m1", "name": "Work", "service": "openai", "address": "https://example.test/v1", "model": "gpt", "room": 1000, "roomSet": false, "futureField": "kept"}],
  "futureTopLevel": {"a": 1},
  "activeModel": "m1"
}`
	if err := os.WriteFile(path, []byte(written), 0o644); err != nil {
		t.Fatal(err)
	}

	settings, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	settings.PageWidth = "full"
	if err := config.SaveTo(path, settings); err != nil {
		t.Fatalf("SaveTo: %v", err)
	}
	settings.OnlineModels[0].Name = "Work, renamed"
	settings.OnlineModels = append(settings.OnlineModels, config.OnlineModel{ID: "m2", Name: "Home", Room: 2000})
	if err := config.SaveTo(path, settings); err != nil {
		t.Fatalf("SaveTo: %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		LaterKey       *bool                        `json:"laterKey"`
		FutureTopLevel map[string]int               `json:"futureTopLevel"`
		OnlineModels   []map[string]json.RawMessage `json:"onlineModels"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		t.Fatalf("the file does not parse: %v\n%s", err, content)
	}
	if file.LaterKey == nil || !*file.LaterKey || file.FutureTopLevel["a"] != 1 {
		t.Errorf("unknown top-level keys were lost:\n%s", content)
	}
	if len(file.OnlineModels) != 2 || string(file.OnlineModels[0]["futureField"]) != `"kept"` {
		t.Errorf("an online model's unknown key was lost:\n%s", content)
	}
	if _, ok := file.OnlineModels[1]["futureField"]; ok {
		t.Errorf("a new model took another's key:\n%s", content)
	}

	keys := keysOf(t, content)
	if tail := keys[len(keys)-2:]; !reflect.DeepEqual(tail, []string{"laterKey", "futureTopLevel"}) {
		t.Errorf("keys %v: want the known keys first, then laterKey and futureTopLevel as the file had them", keys)
	}
	if keys[0] != "debounceMs" {
		t.Errorf("keys %v: want the known keys in their usual order", keys)
	}

	got, err := config.LoadFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, settings) {
		t.Errorf("read back %+v, want %+v", got, settings)
	}
}

// A value this version refuses (a newer version's autosave mode, a delay out
// of today's range) is shown as the default but written back as it was,
// unless the user changes it.
func TestARefusedValueIsWrittenBackUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"autosave": "onIdle", "autosaveDelayMs": 100}`), 0o644); err != nil {
		t.Fatal(err)
	}
	settings, _ := config.LoadFrom(path)
	if settings.Autosave != config.AutosaveOff {
		t.Fatalf("Autosave = %q, want off", settings.Autosave)
	}

	settings.PageWidth = "narrow"
	if err := config.SaveTo(path, settings); err != nil {
		t.Fatal(err)
	}
	var file map[string]json.RawMessage
	content, _ := os.ReadFile(path)
	if err := json.Unmarshal(content, &file); err != nil {
		t.Fatal(err)
	}
	if string(file["autosave"]) != `"onIdle"` || string(file["autosaveDelayMs"]) != "100" {
		t.Errorf("refused values were replaced:\n%s", content)
	}

	settings.Autosave = config.AutosaveAfterDelay
	if err := config.SaveTo(path, settings); err != nil {
		t.Fatal(err)
	}
	if got, _ := config.LoadFrom(path); got.Autosave != config.AutosaveAfterDelay {
		t.Errorf("a changed value was not written: %q", got.Autosave)
	}
}

// A settings file that does not parse is kept beside the new one, never
// silently replaced: someone may have meant every byte of it.
func TestAFileThatDoesNotParseIsKeptBeforeASave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings, _ := config.LoadFrom(path)
	if _, err := os.Stat(path + ".bad"); !os.IsNotExist(err) {
		t.Fatalf("reading moved the file: %v", err)
	}

	settings.PageWidth = "full"
	if err := config.SaveTo(path, settings); err != nil {
		t.Fatal(err)
	}
	if kept, err := os.ReadFile(path + ".bad"); err != nil || string(kept) != "{not json" {
		t.Errorf("settings.json.bad = %q (%v), want the old file", kept, err)
	}
	if got, _ := config.LoadFrom(path); got.PageWidth != "full" {
		t.Errorf("the new file was not written: %+v", got)
	}
}

// Saves from the page and from Go may come at once. Someone reading the file
// meanwhile (another bava, an editor) always finds whole JSON.
func TestConcurrentSavesNeverLeaveAnUnreadableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := config.SaveTo(path, config.Defaults()); err != nil {
		t.Fatal(err)
	}

	var done atomic.Bool
	var bad atomic.Value
	var reader sync.WaitGroup
	// On Windows a file held open for reading cannot be replaced, so the
	// outside reader is left out there.
	if runtime.GOOS != "windows" {
		reader.Go(func() {
			for !done.Load() {
				content, err := os.ReadFile(path)
				if err == nil && !json.Valid(content) {
					bad.Store(string(content))
					return
				}
			}
		})
	}

	var writers sync.WaitGroup
	for i := range 8 {
		writers.Go(func() {
			for j := range 25 {
				settings := config.Defaults()
				settings.LocalModel = fmt.Sprintf("model-%d-%d", i, j)
				if err := config.SaveTo(path, settings); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	writers.Wait()
	done.Store(true)
	reader.Wait()

	if seen := bad.Load(); seen != nil {
		t.Errorf("a reader saw a file that does not parse: %q", seen)
	}
	content, err := os.ReadFile(path)
	if err != nil || !json.Valid(content) {
		t.Errorf("the final file does not parse: %q (%v)", content, err)
	}
}

// Every writer goes through Update, which reads, changes and writes under one
// lock, so two changes made at once both land.
func TestUpdatesMadeAtOnceAllLand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	var writers sync.WaitGroup
	for i := range 20 {
		writers.Go(func() {
			err := config.Update(path, func(s *config.Settings) {
				s.OnlineModels = append(s.OnlineModels, config.OnlineModel{ID: fmt.Sprintf("m%d", i), Room: 1})
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	writers.Wait()

	got, _ := config.LoadFrom(path)
	if len(got.OnlineModels) != 20 {
		t.Errorf("%d models saved, want 20: changes made at once were lost", len(got.OnlineModels))
	}
}

// encoding/json reads a key in any case, the last one written winning: a
// key bava knows, written in another case, was kept after the known one and
// read back over it, so the change was lost.
func TestAKnownKeyInAnotherCaseIsReplacedByTheChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"Autosave": "afterDelay", "onlineModels": [{"id": "m1", "Name": "Old", "name": "Old"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := config.Update(path, func(s *config.Settings) {
		s.Autosave = config.AutosaveOff
		s.OnlineModels[0].Name = "New"
	}); err != nil {
		t.Fatal(err)
	}
	got, _ := config.LoadFrom(path)
	if got.Autosave != config.AutosaveOff {
		content, _ := os.ReadFile(path)
		t.Errorf("Autosave = %q, want off:\n%s", got.Autosave, content)
	}
	if len(got.OnlineModels) != 1 || got.OnlineModels[0].Name != "New" {
		content, _ := os.ReadFile(path)
		t.Errorf("the model's name was not changed:\n%s", content)
	}
}
