package format_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/format"
)

// The mandatory test. Write → read → compare, not a writer test plus a reader
// test: asymmetries hide exactly in the gap between two separate tests.
func TestRoundTripPreservesEverything(t *testing.T) {
	cases := map[string]string{
		"prose only":            "# Title\n\nJust words.\n",
		"canvas only":           "```bava-canvas\n{\n  \"version\": 1,\n  \"elements\": [\n    {\n      \"h\": 4,\n      \"id\": \"e1\",\n      \"type\": \"rect\",\n      \"w\": 3,\n      \"x\": 1,\n      \"y\": 2,\n      \"z\": 1\n    }\n  ]\n}\n```\n",
		"prose and diagrams":    "# T\n\n```d2 id=a\nx -> y\n```\n\nmid\n\n```d2 id=b\np -> q\n```\n",
		"unknown element type":  "p\n\n```bava-canvas\n{\"version\":1,\"elements\":[{\"id\":\"x1\",\"type\":\"hologram\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1,\"spin\":42}]}\n```\n",
		"unknown keys":          "p\n\n```bava-canvas\n{\"version\":1,\"elements\":[{\"id\":\"e1\",\"type\":\"rect\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1,\"glow\":true}]}\n```\n",
		"unknown top level key": "p\n\n```bava-canvas\n{\"version\":1,\"elements\":[{\"id\":\"e1\",\"type\":\"rect\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1}],\"grid\":{\"size\":8}}\n```\n",
		"unicode prose":         "# Café ☕️\n\nThe naïve approach → résumé.\n",
		"no trailing newline":   "# Title\n\nNo newline at the end.",
		"crlf":                  "# Title\r\n\r\nWindows wrote this.\r\n",
		"nested fences":         "````md\nexample:\n```d2\na -> b\n```\n````\n",
		"a newer version":       "p\n\n```bava-canvas\n{\"version\":2,\"elements\":[{\"id\":\"e1\",\"type\":\"rect\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1}]}\n```\n",
	}

	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			first, err := format.Read(source)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			written, err := resave(first)
			if err != nil {
				t.Fatalf("write: %v", err)
			}
			second, err := format.Read(written)
			if err != nil {
				t.Fatalf("re-read: %v", err)
			}

			if second.Scene.Version != first.Scene.Version {
				t.Errorf("version changed: %d -> %d", first.Scene.Version, second.Scene.Version)
			}
			if len(second.Scene.Elements) != len(first.Scene.Elements) {
				t.Errorf("element count changed: %d -> %d",
					len(first.Scene.Elements), len(second.Scene.Elements))
			}
			for i, element := range first.Scene.Elements {
				got := second.Scene.Elements[i]
				if got.ID != element.ID || got.Type != element.Type {
					t.Errorf("element %d changed: %+v -> %+v", i, element, got)
				}
			}
			if format.Prose(second.Source) != format.Prose(first.Source) {
				t.Errorf("prose changed: %q -> %q", format.Prose(first.Source), format.Prose(second.Source))
			}
		})
	}
}

// Writing twice must change nothing the second time. Without this, every save
// adds a blank line or shifts an indent and the file churns in git forever.
func TestRoundTripIsIdempotent(t *testing.T) {
	sources := []string{
		"# Title\n\nProse.\n",
		"p\n\n```bava-canvas\n{\"version\":1,\"elements\":[{\"id\":\"e1\",\"type\":\"rect\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1}]}\n```\n",
		"# T\n\n```d2 id=a\nx -> y\n```\n",
	}

	for _, source := range sources {
		file, err := format.Read(source)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		once, err := resave(file)
		if err != nil {
			t.Fatalf("write: %v", err)
		}

		reread, err := format.Read(once)
		if err != nil {
			t.Fatalf("re-read: %v", err)
		}
		twice, err := resave(reread)
		if err != nil {
			t.Fatalf("second write: %v", err)
		}

		if once != twice {
			t.Errorf("writing twice changed the file:\n once: %q\ntwice: %q", once, twice)
		}
	}
}

// A page showing an example of the format saves as it was read.
func TestRoundTripKeepsAProseExampleOfTheCanvasBlock(t *testing.T) {
	source := "# Format\n\nA page looks like this:\n\n```bava-canvas\n{not json\n```\n\n- or in a list\n\n  ```bava-canvas\n  {}\n  ```\n\n```bava-canvas\n{\n  \"elements\": [\n    {\n      \"h\": 1,\n      \"id\": \"e1\",\n      \"type\": \"rect\",\n      \"w\": 1,\n      \"x\": 0,\n      \"y\": 0,\n      \"z\": 1\n    }\n  ],\n  \"version\": 1\n}\n```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	written, err := format.Write(format.File{Source: format.Prose(source), Scene: file.Scene})
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if written != source {
		t.Errorf("not the same file:\n got %q\nwant %q", written, source)
	}
}

// Another tool's .d2 file goes home unchanged. bava writes nothing of its own
// into a file it did not create.
func TestForeignD2FileIsWrittenBackUnchanged(t *testing.T) {
	source := "# a comment\nusers -> web: request\nweb -> db\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	out, err := resave(file)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if out != source {
		t.Errorf("a foreign file was modified:\n got %q\nwant %q", out, source)
	}
}

func TestAddingACanvasToProseKeepsTheProse(t *testing.T) {
	prose := "# Title\n\nParagraph one.\n\nParagraph two.\n"
	file, _ := format.Read(prose)
	file.Scene.Elements = []format.Element{{ID: "e1", Type: "rect", W: 5, H: 5, Z: 1}}

	out, err := resave(file)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if !strings.HasPrefix(out, prose) {
		t.Errorf("prose was altered:\n%q", out)
	}

	back, err := format.Read(out)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	if len(back.Scene.Elements) != 1 {
		t.Errorf("scene did not survive: %+v", back.Scene)
	}
}

// Every shape type, with a label and all three colours, must
// read and write back byte for byte, including an unknown swatch name.
func TestRoundTripEveryShapeWithLabelAndColours(t *testing.T) {
	var elements []string
	for i, shape := range []string{"rect", "ellipse", "diamond", "cylinder", "hexagon", "parallelogram", "document", "person", "cloud"} {
		elements = append(elements, fmt.Sprintf(`    {
      "color": "blue",
      "fill": "ultraviolet",
      "h": 40,
      "id": "e%d",
      "label": "Café %s: A -> B & <C>",
      "stroke": "red",
      "type": "%s",
      "w": 80,
      "x": %d,
      "y": 0,
      "z": %d
    }`, i, shape, shape, i*100, i+1))
	}
	elements = append(elements, `    {
      "h": 10,
      "id": "a1",
      "points": [
        0,
        0,
        50,
        10
      ],
      "stroke": "green",
      "type": "arrow",
      "w": 50,
      "x": 0,
      "y": 60,
      "z": 20
    }`)
	source := "# Shapes\n\n```bava-canvas\n{\n  \"elements\": [\n" + strings.Join(elements, ",\n") + "\n  ],\n  \"version\": 1\n}\n```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	// Through the frontend bridge as well, since that is how the app saves.
	bridged, err := json.Marshal(file.Scene)
	if err != nil {
		t.Fatal(err)
	}
	var scene format.Scene
	if err := json.Unmarshal(bridged, &scene); err != nil {
		t.Fatal(err)
	}
	written, err := format.Write(format.File{Source: format.Prose(file.Source), Scene: scene})
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("shapes did not round-trip.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// Style keys the writer models none of: they survive only
// through the raw element. A regression here is silent data loss in a file
// written by a newer bava, or by this one after the frontend adds a key.
func TestRoundTripStylePropertiesAndLiteralColours(t *testing.T) {
	source := "# Styles\n\n```bava-canvas\n{\n  \"elements\": [\n" + strings.Join([]string{
		`    {
      "align": "right",
      "angle": 45,
      "edges": "round",
      "fill": "#e03131",
      "fontSize": 28,
      "h": 40,
      "id": "s1",
      "label": "Styled",
      "locked": true,
      "opacity": 60,
      "strokeStyle": "dashed",
      "strokeWidth": 4,
      "type": "rect",
      "verticalAlign": "top",
      "w": 80,
      "x": 0,
      "y": 0,
      "z": 1
    }`,
		`    {
      "arrowType": "elbow",
      "endArrowhead": "triangle-outline",
      "h": 10,
      "id": "a1",
      "points": [
        0,
        0,
        50,
        10
      ],
      "startArrowhead": "circle",
      "stroke": "#0b7285",
      "type": "arrow",
      "w": 50,
      "x": 0,
      "y": 60,
      "z": 2
    }`,
		`    {
      "edges": "hexagonal",
      "h": 10,
      "id": "u1",
      "opacity": "very",
      "someFutureKey": {
        "nested": [
          1,
          2
        ]
      },
      "strokeWidth": 3,
      "type": "rect",
      "w": 10,
      "x": 0,
      "y": 100,
      "z": 3
    }`,
	}, ",\n") + "\n  ],\n  \"version\": 1\n}\n```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("round trip changed the file:\n--- want ---\n%s\n--- got ---\n%s", source, written)
	}
}

// Bindings and containment are ids, and a file keeps them exactly as written:
// an arrow attached to a shape that no longer exists still names it, because
// the endpoint freezes rather than the binding being dropped
// (docs/file-format.md, "The canvas").
func TestRoundTripBindingsAndContainment(t *testing.T) {
	source := "# Plan\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "frame": "f1",
      "h": 20,
      "id": "a",
      "type": "rect",
      "w": 20,
      "x": 0,
      "y": 0,
      "z": 1
    },
    {
      "endBinding": "gone-long-ago",
      "h": 10,
      "id": "arrow1",
      "label": "carries a label",
      "points": [
        0,
        0,
        40,
        10
      ],
      "startBinding": "a",
      "type": "arrow",
      "w": 40,
      "x": 20,
      "y": 0,
      "z": 2
    },
    {
      "framingStyle": "something-later",
      "h": 80,
      "id": "f1",
      "type": "frame",
      "w": 120,
      "x": 0,
      "y": 0,
      "z": 3
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("bindings or containment changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// A code block is text the user typed, in a language this build may not
// bundle: both survive exactly, or a file silently says something else
// (docs/file-format.md, "Frames and code").
func TestRoundTripCodeBlocks(t *testing.T) {
	source := "# Notes\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "code": "func main() {\n\tfmt.Println(\"hi\")\n}\n",
      "h": 60,
      "id": "c1",
      "language": "go",
      "measuredHeight": 60,
      "measuredWidth": 220,
      "type": "code",
      "w": 220,
      "x": 0,
      "y": 0,
      "z": 1
    },
    {
      "code": "SELECT 1;",
      "fontSize": 16,
      "h": 20,
      "id": "c2",
      "language": "a-language-from-later",
      "measuredHeight": 20,
      "measuredWidth": 80,
      "type": "code",
      "w": 80,
      "x": 0,
      "y": 80,
      "z": 2
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("a code block changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// A picture names its attachment, never a path, and takes the keys every
// element takes; a key from a later bava rides along untouched
// (docs/file-format.md, "Pictures").
func TestRoundTripPictures(t *testing.T) {
	source := "# Menu\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "angle": 0.25,
      "file": "har gow.png",
      "frame": "f1",
      "h": 150,
      "id": "p1",
      "locked": true,
      "opacity": 50,
      "type": "image",
      "w": 200,
      "x": 10,
      "y": 20,
      "z": 2
    },
    {
      "crop": [
        0,
        0,
        1,
        1
      ],
      "file": "a picture from later.webp",
      "h": 40,
      "id": "p2",
      "type": "image",
      "w": 40,
      "x": 0,
      "y": 200,
      "z": 3
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("a picture changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// An icon names its set and icon, never its drawing; a label keeps its
// measured size, a logo its brand colour, and a key from a later bava
// rides along (docs/file-format.md, "Icons").
func TestRoundTripIcons(t *testing.T) {
	source := "# Stack\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "h": 64,
      "icon": "line/database",
      "id": "i1",
      "type": "icon",
      "w": 64,
      "x": 0,
      "y": 0,
      "z": 1
    },
    {
      "color": "blue",
      "h": 48,
      "icon": "solid/database",
      "id": "i2",
      "type": "icon",
      "w": 48,
      "x": 100,
      "y": 0,
      "z": 2
    },
    {
      "color": "brand",
      "fontSize": 20,
      "h": 64,
      "icon": "logo/postgresql",
      "id": "i3",
      "label": "Orders DB",
      "measuredHeight": 18,
      "measuredWidth": 74,
      "type": "icon",
      "w": 64,
      "x": 200,
      "y": 0,
      "z": 3
    },
    {
      "angle": 0.5,
      "frame": "f1",
      "h": 40,
      "icon": "custom/acme-billing",
      "id": "i4",
      "locked": true,
      "opacity": 60,
      "spin": "a key from later",
      "type": "icon",
      "w": 40,
      "x": 300,
      "y": 0,
      "z": 4
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("an icon changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// A table's and a class's rows are kept exactly as typed, and an arrow's
// row beside its binding (docs/file-format.md, "Tables and classes").
func TestRoundTripTablesAndClasses(t *testing.T) {
	source := "# Schema\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "fill": "blue",
      "h": 118,
      "id": "users",
      "name": "users",
      "rows": "id int pk\nemail   text  UNIQUE\n\nteam_id int fk",
      "type": "table",
      "w": 240,
      "x": 0,
      "y": 0,
      "z": 1
    },
    {
      "h": 90,
      "id": "User",
      "name": "User",
      "rows": "+ email: string\n# notify(to: User)",
      "stereotype": "a key from later",
      "type": "class",
      "w": 260,
      "x": 0,
      "y": 200,
      "z": 2
    },
    {
      "endBinding": "User",
      "endRow": "email",
      "h": 200,
      "id": "a1",
      "points": [
        0,
        0,
        0,
        200
      ],
      "startBinding": "users",
      "startRow": "team_id",
      "type": "arrow",
      "w": 0,
      "x": 240,
      "y": 50,
      "z": 3
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("a table, class or row binding changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// Bends, anchors and a label position are plain JSON the frontend writes; an
// older reader keeps them verbatim, and this one must too
// (docs/file-format.md, "Lines, arrows and strokes", "Attachment and
// containment").
func TestRoundTripBentArrowWithAnchorsAndLabelPosition(t *testing.T) {
	source := "# Plan\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "endAnchor": [
        0.5,
        0
      ],
      "endBinding": "b",
      "endMode": "inside",
      "fixedSegments": [
        {
          "end": [
            40,
            60
          ],
          "index": 2,
          "start": [
            40,
            0
          ]
        }
      ],
      "h": 60,
      "id": "arrow1",
      "label": "slides",
      "labelPosition": 0.25,
      "points": [
        0,
        0,
        40,
        60,
        80,
        0
      ],
      "startAnchor": [
        0.125,
        0.875
      ],
      "startBinding": "a",
      "startMode": "inside",
      "type": "arrow",
      "w": 80,
      "x": 20,
      "y": 0,
      "z": 1
    },
    {
      "h": 10,
      "id": "line1",
      "points": [
        0,
        0,
        5,
        10,
        10,
        0
      ],
      "type": "line",
      "w": 10,
      "x": 0,
      "y": 100,
      "z": 2
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("bends, anchors or a label position changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// A closed, filled line and the kind a new element is written with:
// plain JSON the frontend writes, kept verbatim (docs/file-format.md, "Lines,
// arrows and strokes").
func TestRoundTripClosedFilledLine(t *testing.T) {
	source := "# Loop\n\n```bava-canvas\n" + `{
  "elements": [
    {
      "closed": true,
      "edges": "round",
      "fill": "blue",
      "h": 10,
      "id": "loop",
      "points": [
        0,
        0,
        10,
        0,
        10,
        10,
        0,
        0
      ],
      "type": "line",
      "w": 10,
      "x": 0,
      "y": 0,
      "z": 1
    },
    {
      "endArrowhead": "zeroOrMany",
      "fontSize": 28,
      "h": 0,
      "id": "crowfoot",
      "label": "has",
      "labelDirection": "along",
      "points": [
        0,
        0,
        40,
        0
      ],
      "type": "arrow",
      "w": 40,
      "x": 0,
      "y": 80,
      "z": 3
    },
    {
      "arrowType": "arc",
      "h": 0,
      "id": "curved",
      "points": [
        0,
        0,
        40,
        0
      ],
      "type": "arrow",
      "w": 40,
      "x": 0,
      "y": 40,
      "z": 2
    }
  ],
  "version": 1
}
` + "```\n"

	file, err := format.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	written, err := resave(file)
	if err != nil {
		t.Fatal(err)
	}
	if written != source {
		t.Errorf("a closed line changed on the way through.\nwant:\n%s\ngot:\n%s", source, written)
	}
}

// A page embedding its own frame and another page's: the marks and the
// pictures are prose, kept byte for byte, beside the frame they name.
func TestRoundTripPageWithCanvasEmbeds(t *testing.T) {
	prose := "# Ingest\n\n" +
		"<!-- bava: embed=f3 width=large caption=\"The write path\" -->\n" +
		"![Ingest pipeline](.bava/attachments/Architecture%20-%20Ingest%20pipeline.png)\n\n" +
		"<!-- bava: embed=f7 page=\"../Engineering/Architecture.md\" -->\n" +
		"![Write path](../.bava/attachments/Architecture%20-%20Write%20path.png)\n"
	file, _ := format.Read(prose)
	file.Scene.Elements = []format.Element{
		{ID: "f3", Type: "frame", W: 400, H: 300, Z: 1, Raw: json.RawMessage(`{"label":"Ingest pipeline"}`)},
		{ID: "e1", Type: "rect", X: 40, Y: 40, W: 120, H: 80, Z: 2, Raw: json.RawMessage(`{"frame":"f3"}`)},
	}
	out, err := resave(file)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if !strings.HasPrefix(out, prose) {
		t.Errorf("the embeds' prose was altered:\n%q", out)
	}
	back, err := format.Read(out)
	if err != nil {
		t.Fatalf("re-read: %v", err)
	}
	again, err := resave(back)
	if err != nil {
		t.Fatalf("write again: %v", err)
	}
	if again != out {
		t.Errorf("not byte for byte on a second round trip:\n%s", again)
	}
	var member map[string]any
	if len(back.Scene.Elements) != 2 || json.Unmarshal(back.Scene.Elements[1].Raw, &member) != nil || member["frame"] != "f3" {
		t.Errorf("the frame and its member did not survive: %+v", back.Scene.Elements)
	}
}

// resave writes a file read back as the app saves a page: its prose, then
// its scene.
func resave(file format.File) (string, error) {
	return format.Write(format.File{Source: format.Prose(file.Source), Scene: file.Scene})
}
