package format

import (
	"encoding/json"
	"fmt"
)

// Read parses a bava file.
//
// On a malformed canvas block it returns both the error *and* a File carrying
// the prose. Losing a whole document to one bad trailing block is the worst
// outcome available, so the caller can still show what was written.
func Read(source string) (File, error) {
	file := File{Source: source}

	block := canvasBlock(source)
	if block == nil {
		return file, nil
	}
	file.HasCanvas = true
	scene, err := parseScene(block.Body)
	if err != nil {
		return file, fmt.Errorf("canvas block: %w", err)
	}
	file.Scene = scene
	return file, nil
}

// canvasBlock finds the canvas block: the last bava-canvas fence starting at
// column 0. Every other one is prose, such as a page showing an example of
// the format or one inside a list item, and is never parsed. Read, Prose and
// so search all find the block here.
func canvasBlock(source string) *Block {
	var found *Block
	for _, block := range Scan(source) {
		if block.Info == CanvasInfo && source[block.Start] == '`' {
			found = &block
		}
	}
	return found
}

func parseScene(body string) (Scene, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &top); err != nil {
		return Scene{}, err
	}

	scene := Scene{Version: Version, Extra: map[string]json.RawMessage{}}

	for key, value := range top {
		switch key {
		case "version":
			if err := json.Unmarshal(value, &scene.Version); err != nil {
				return Scene{}, fmt.Errorf("version: %w", err)
			}
		case "elements":
			var raws []json.RawMessage
			if err := json.Unmarshal(value, &raws); err != nil {
				return Scene{}, fmt.Errorf("elements: %w", err)
			}
			for _, raw := range raws {
				var element Element
				if err := json.Unmarshal(raw, &element); err != nil {
					return Scene{}, fmt.Errorf("element: %w", err)
				}
				// Element.UnmarshalJSON has kept the whole object, unescaped.
				scene.Elements = append(scene.Elements, element)
			}
		default:
			// An unknown top-level key, kept for the same reason as unknown
			// elements: a newer version put it there on purpose.
			scene.Extra[key] = value
		}
	}

	return scene, nil
}
