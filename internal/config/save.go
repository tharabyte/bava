package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/tharabyte/bava/internal/store"
)

// lock is held to read a settings file and, exclusively, to change one, so
// a change is read, made and written as one step and two made at once both
// land.
var lock sync.RWMutex

// Update changes the settings in the file at path: change is given them as
// the file holds them now, and what it leaves is written, creating the
// directory if needed. Every writer goes through here.
//
// Unlike a document, this file is ours: creating its directory is expected
// rather than a surprise.
//
// The file is written whole and atomically. Keys this version does not know,
// at the top and inside each online model, are written back as they were,
// after the ones it knows; so is a value it refused on reading (a newer
// version's, say) unless change replaced it. A file that does not parse is
// kept as settings.json.bad before the new one is written.
func Update(path string, change func(*Settings)) error {
	lock.Lock()
	defer lock.Unlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	loaded, file, broken := read(path)
	if broken {
		if err := os.Rename(path, path+".bad"); err != nil {
			return fmt.Errorf("keep unreadable settings: %w", err)
		}
	}

	next := loaded
	next.OnlineModels = slices.Clone(loaded.OnlineModels)
	change(&next)

	content, err := encode(file, loaded, sanitise(next))
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	if err := store.Save(path, string(content)); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

// SaveTo writes settings whole, as Update does.
func SaveTo(path string, settings Settings) error {
	return Update(path, func(s *Settings) { *s = settings })
}

// read answers the file's settings, sanitised over the defaults; its
// top-level keys as written, in order; and whether it exists but does not
// parse. The caller holds lock.
func read(path string) (Settings, []member, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Defaults(), nil, false
	}
	file, err := members(content)
	if err != nil {
		return Defaults(), nil, true
	}
	// Decoded over the defaults, so a key the file omits keeps its default,
	// which is the normal case once a newer version adds one.
	settings := Defaults()
	if err := json.Unmarshal(content, &settings); err != nil {
		return Defaults(), file, false
	}
	return sanitise(settings), file, false
}

// member is one key of a JSON object with its value as written.
type member struct {
	key   string
	value json.RawMessage
}

// members reads a JSON object's keys and values in the order written.
func members(data []byte) ([]member, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var out []member
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, errors.New("not a JSON object")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		out = append(out, member{key, value})
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("text after the JSON object")
	}
	return out, nil
}

// encode writes next as the settings file: the known keys in Settings' order
// (merged by merge), then the file's other keys as it had them, indented.
func encode(file []member, loaded, next Settings) ([]byte, error) {
	merged, err := merge(file, loaded, next)
	if err != nil {
		return nil, err
	}
	// Online models changed: each one still in the file keeps its own
	// unknown keys, found by id.
	written := lastOf(file)
	for i, m := range merged {
		if raw, ok := written["onlineModels"]; ok && m.key == "onlineModels" && !bytes.Equal(m.value, raw) {
			if merged[i].value, err = mergeModels(raw, loaded.OnlineModels, next.OnlineModels); err != nil {
				return nil, err
			}
		}
	}

	var out bytes.Buffer
	if err := json.Indent(&out, object(merged), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// merge answers next's known keys in their struct order, then the keys of
// file it does not know. A known value next holds as it was read (equal to
// loaded's) keeps the file's text for it, so a value this version refused is
// not replaced by the default it was read as.
func merge(file []member, loaded, next any) ([]member, error) {
	written := lastOf(file)
	before, err := fields(loaded)
	if err != nil {
		return nil, err
	}
	after, err := fields(next)
	if err != nil {
		return nil, err
	}
	out := make([]member, 0, len(after)+len(file))
	// By key in lower case: encoding/json reads a key in any case, the last
	// one winning, so a known key the file wrote in another case is that
	// key, and kept after it would read back over the change.
	seen := map[string]bool{}
	for i, f := range after {
		seen[strings.ToLower(f.key)] = true
		if raw, ok := written[f.key]; ok && bytes.Equal(f.value, before[i].value) {
			f.value = raw
		}
		out = append(out, f)
	}
	for _, m := range file {
		if key := strings.ToLower(m.key); !seen[key] {
			seen[key] = true
			out = append(out, m)
		}
	}
	return out, nil
}

// mergeModels writes the online models next holds, each one the file has
// (by id) keeping the keys this version does not know.
func mergeModels(raw json.RawMessage, loaded, next []OnlineModel) (json.RawMessage, error) {
	var entries []json.RawMessage
	_ = json.Unmarshal(raw, &entries)
	inFile := map[string][]member{}
	for _, entry := range entries {
		model, err := members(entry)
		if err != nil {
			continue
		}
		var id string
		_ = json.Unmarshal(lastOf(model)["id"], &id)
		if _, twice := inFile[id]; id != "" && !twice {
			inFile[id] = model
		}
	}
	read := map[string]OnlineModel{}
	for _, m := range loaded {
		read[m.ID] = m
	}

	out := make([]json.RawMessage, 0, len(next))
	for _, m := range next {
		file, ok := inFile[m.ID]
		before, wasRead := read[m.ID]
		if !ok || !wasRead {
			encoded, err := json.Marshal(m)
			if err != nil {
				return nil, err
			}
			out = append(out, encoded)
			continue
		}
		merged, err := merge(file, before, m)
		if err != nil {
			return nil, err
		}
		out = append(out, object(merged))
	}
	return json.Marshal(out)
}

// fields answers a struct's JSON keys and encoded values in declared order.
func fields(v any) ([]member, error) {
	value := reflect.ValueOf(v)
	kind := value.Type()
	out := make([]member, 0, kind.NumField())
	for i := range kind.NumField() {
		field := kind.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}
		encoded, err := json.Marshal(value.Field(i).Interface())
		if err != nil {
			return nil, err
		}
		out = append(out, member{name, encoded})
	}
	return out, nil
}

// lastOf indexes members by key; a key written twice reads as its last
// value, as encoding/json reads it.
func lastOf(ms []member) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(ms))
	for _, m := range ms {
		out[m.key] = m.value
	}
	return out
}

// object writes members as a compact JSON object, in order.
func object(ms []member) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, m := range ms {
		if i > 0 {
			out.WriteByte(',')
		}
		key, _ := json.Marshal(m.key)
		out.Write(key)
		out.WriteByte(':')
		out.Write(m.value)
	}
	out.WriteByte('}')
	return out.Bytes()
}
