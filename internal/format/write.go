package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Write renders a File back to Markdown: its Source, taken as prose and
// never searched, then the canvas block.
//
// Prose is never reformatted. The file may have been written by hand or by
// another editor, and "improving" its whitespace is corrupting it. A
// bava-canvas fence in the prose is the page's own text, such as an example
// of the format, so it is kept as written and the block goes after it.
func Write(file File) (string, error) {
	// A scene with nothing in it adds no block: a document stays a document.
	//
	// "Nothing" means no elements *and* nothing a newer version left behind.
	// Dropping the block because we see no elements would delete data we were
	// specifically told to preserve.
	//
	// Unless the prose shows a bava-canvas fence at column 0, an example of
	// the format, say: with nothing after it, the next read would take that
	// example for the canvas. An empty block after it keeps it prose.
	if len(file.Scene.Elements) == 0 && len(file.Scene.Extra) == 0 && canvasBlock(file.Source) == nil {
		return file.Source, nil
	}

	encoded, err := encodeScene(file.Scene)
	if err != nil {
		return "", err
	}
	block := "```" + CanvasInfo + "\n" + encoded + "```\n"

	// Appended last, after everything the user wrote.
	prefix := file.Source
	if prefix != "" && !strings.HasSuffix(prefix, "\n") {
		prefix += "\n"
	}
	if prefix != "" {
		prefix += "\n"
	}
	return prefix + block, nil
}

// Prose is a file's text without its canvas block: what the page edits.
// The blank line before the block goes with it, so writing the prose back
// with its scene (Write appends the block) gives the same file. Text a hand
// left after the block stays in the prose, after what came before it.
func Prose(source string) string {
	block := canvasBlock(source)
	if block == nil {
		return source
	}
	before := strings.TrimRight(source[:block.Start], "\n")
	after := strings.TrimLeft(source[block.End:], "\n")
	switch {
	case before == "" && after == "":
		return ""
	case before == "":
		return after
	case after == "":
		return before + "\n"
	}
	return before + "\n\n" + after
}

// encodeScene writes the scene, merging each element's known fields over the
// raw object it was read from so unknown keys survive.
func encodeScene(scene Scene) (string, error) {
	top := map[string]json.RawMessage{}
	for key, value := range scene.Extra {
		top[key] = value
	}

	version, err := json.Marshal(max(scene.Version, Version))
	if err != nil {
		return "", err
	}
	top["version"] = version

	elements := make([]json.RawMessage, 0, len(scene.Elements))
	for _, element := range scene.Elements {
		encoded, err := encodeElement(element)
		if err != nil {
			return "", err
		}
		elements = append(elements, encoded)
	}
	encodedElements, err := marshalUnescaped(elements)
	if err != nil {
		return "", err
	}
	top["elements"] = encodedElements

	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	// Pretty-printed: minified JSON is one enormous line, and one enormous
	// line makes every git diff useless. The diff is what has to stay readable.
	encoder.SetIndent("", "  ")
	// Not HTML-escaped: a label "A -> B" must stay "A -> B" in the user's
	// file, not become "A -\u003e B" on every save.
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(top); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func encodeElement(element Element) (json.RawMessage, error) {
	fields := map[string]json.RawMessage{}

	if len(element.Raw) > 0 {
		if err := json.Unmarshal(element.Raw, &fields); err != nil {
			return nil, fmt.Errorf("element %s: %w", element.ID, err)
		}
	}

	known, err := json.Marshal(struct {
		ID   string  `json:"id"`
		Type string  `json:"type"`
		X    float64 `json:"x"`
		Y    float64 `json:"y"`
		W    float64 `json:"w"`
		H    float64 `json:"h"`
		Z    int     `json:"z"`
	}{element.ID, element.Type, element.X, element.Y, element.W, element.H, element.Z})
	if err != nil {
		return nil, err
	}

	var knownFields map[string]json.RawMessage
	if err := json.Unmarshal(known, &knownFields); err != nil {
		return nil, err
	}
	for key, value := range knownFields {
		fields[key] = value
	}

	return marshalUnescaped(fields)
}

// marshalUnescaped is json.Marshal without HTML escaping, which would rewrite
// "<", ">" and "&" in text the user wrote.
func marshalUnescaped(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}
