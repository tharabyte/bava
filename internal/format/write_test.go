package format_test

import (
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/format"
)

func TestOmitsTheCanvasBlockWhenTheSceneIsEmpty(t *testing.T) {
	file, err := format.Read("# Just prose\n\nNothing else.\n")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	out, err := format.Write(file)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if strings.Contains(out, format.CanvasInfo) {
		t.Error("a canvas block was added to a document with no canvas")
	}
	if out != file.Source {
		t.Errorf("a document with no canvas was modified:\n got %q\nwant %q", out, file.Source)
	}
}

func TestCanvasBlockIsLastInTheFile(t *testing.T) {
	file, _ := format.Read("# Title\n\nProse.\n")
	file.Scene.Elements = []format.Element{{ID: "e1", Type: "rect", W: 10, H: 10, Z: 1}}

	out, err := format.Write(file)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	blocks := format.Scan(out)
	if len(blocks) == 0 {
		t.Fatal("no blocks in output")
	}
	last := blocks[len(blocks)-1]
	if last.Info != format.CanvasInfo {
		t.Errorf("last block is %q, want the canvas", last.Info)
	}
	if strings.TrimSpace(out[last.End:]) != "" {
		t.Errorf("content after the canvas block: %q", out[last.End:])
	}
}

func TestCanvasBlockIsPrettyPrinted(t *testing.T) {
	file, _ := format.Read("p\n")
	file.Scene.Elements = []format.Element{{ID: "e1", Type: "rect", W: 1, H: 1, Z: 1}}

	out, _ := format.Write(file)

	block := format.Scan(out)[0]
	if !strings.Contains(block.Body, "\n  ") {
		t.Errorf("canvas block is not indented; one long line makes every diff useless:\n%s", block.Body)
	}
}

// The property that stops us mangling files we did not author.
func TestProseIsByteIdenticalAfterWriting(t *testing.T) {
	prose := "# Title\n\nSome *emphasis*, a [link][ref], and   odd   spacing.\n\n> quote\n\n[ref]: http://example.com\n"
	file, err := format.Read(prose)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	file.Scene.Elements = []format.Element{{ID: "e1", Type: "rect", W: 1, H: 1, Z: 1}}

	out, err := format.Write(file)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.HasPrefix(out, prose) {
		t.Errorf("prose was altered:\n got %q\nwant prefix %q", out, prose)
	}
}

// The prose Write is given is never searched: a page showing an example of
// the format keeps it, and the scene goes after it.
func TestWriteKeepsAProseExampleAndAppendsTheBlock(t *testing.T) {
	prose := "before\n\n```bava-canvas\n{\"version\":1,\"elements\":[]}\n```\n\nafter\n"
	scene := format.Scene{Version: 1, Elements: []format.Element{{ID: "e9", Type: "ellipse", W: 2, H: 2, Z: 1}}}

	out, err := format.Write(format.File{Source: prose, Scene: scene})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}

	if !strings.HasPrefix(out, prose+"\n```"+format.CanvasInfo+"\n") {
		t.Errorf("the example was not kept verbatim with the block after it:\n%s", out)
	}
	if strings.Count(out, format.CanvasInfo) != 2 {
		t.Errorf("expected the example and one canvas block:\n%s", out)
	}
	back, err := format.Read(out)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(back.Scene.Elements) != 1 || back.Scene.Elements[0].ID != "e9" {
		t.Errorf("the scene read back is %+v, want e9", back.Scene.Elements)
	}
}

// A page ending in an example of the format, with nothing on its canvas,
// read its example as the canvas on the next open: a malformed one made the
// page unreadable, a valid one became the canvas. An empty block after it
// keeps the example prose.
func TestEmptySceneKeepsAProseExample(t *testing.T) {
	for name, example := range map[string]string{
		"valid":     "{\"version\":1,\"elements\":[{\"id\":\"x\",\"type\":\"rect\"}]}",
		"malformed": "{ \"elements\": [ ... ] }",
	} {
		t.Run(name, func(t *testing.T) {
			prose := "before\n\n```bava-canvas\n" + example + "\n```\n"
			out, err := format.Write(format.File{Source: prose})
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			if !strings.HasPrefix(out, prose) {
				t.Errorf("the prose changed:\n got %q\nwant it to start %q", out, prose)
			}
			file, err := format.Read(out)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if len(file.Scene.Elements) != 0 {
				t.Errorf("the example became the canvas: %d elements", len(file.Scene.Elements))
			}
			if got := format.Prose(out); got != prose {
				t.Errorf("Prose = %q, want %q", got, prose)
			}
		})
	}
}

// With no example in it, a page with nothing on its canvas has no block.
func TestEmptySceneAddsNoBlockToPlainProse(t *testing.T) {
	out, err := format.Write(format.File{Source: "before\n"})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if out != "before\n" {
		t.Errorf("Write = %q", out)
	}
}

// An element read from a newer file must go back with its own fields intact.
func TestUnknownElementIsWrittenBackVerbatim(t *testing.T) {
	src := "p\n\n```bava-canvas\n{\"version\":1,\"elements\":[{\"id\":\"x1\",\"type\":\"hologram\",\"x\":0,\"y\":0,\"w\":1,\"h\":1,\"z\":1,\"spin\":42}]}\n```\n"
	file, err := format.Read(src)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	out, err := resave(file)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.Contains(out, "\"spin\"") {
		t.Errorf("an unknown element lost its fields:\n%s", out)
	}
	if !strings.Contains(out, "hologram") {
		t.Error("an unknown element type was dropped")
	}
}

func TestUnknownTopLevelKeysAreWrittenBack(t *testing.T) {
	src := "p\n\n```bava-canvas\n{\"version\":1,\"elements\":[],\"grid\":{\"size\":8}}\n```\n"
	file, _ := format.Read(src)
	out, _ := resave(file)
	if !strings.Contains(out, "\"grid\"") {
		t.Errorf("an unknown top-level key was dropped:\n%s", out)
	}
}

func TestProseLeavesOutTheCanvasBlock(t *testing.T) {
	block := "```" + format.CanvasInfo + "\n{\n  \"elements\": [],\n  \"version\": 1\n}\n```\n"
	example := "```" + format.CanvasInfo + "\n{\"example\": true}\n```\n"
	indented := "- item\n\n  ```" + format.CanvasInfo + "\n  {}\n  ```\n"
	cases := []struct{ name, source, want string }{
		{"no canvas", "# T\n\nProse.\n", "# T\n\nProse.\n"},
		{"canvas last", "# T\n\nProse.\n\n" + block, "# T\n\nProse.\n"},
		{"canvas alone", block, ""},
		{"text after the canvas", "# T\n\n" + block + "\nAfter.\n", "# T\n\nAfter.\n"},
		{"an earlier block is prose", "# T\n\n" + example + "\n" + block, "# T\n\n" + example},
		{"an indented block is prose", "# T\n\n" + indented, "# T\n\n" + indented},
		{"an indented block after the canvas is prose", block + "\n" + indented, indented},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := format.Prose(tc.source); got != tc.want {
				t.Errorf("Prose = %q, want %q", got, tc.want)
			}
		})
	}
}

// The page edits the prose alone; saving it with the scene gives the file
// back byte for byte.
func TestProseWrittenWithItsSceneIsTheFile(t *testing.T) {
	file, _ := format.Read("# Title\n\nProse.\n")
	file.Scene.Elements = []format.Element{{ID: "e1", Type: "rect", W: 10, H: 10, Z: 1}}
	saved, err := format.Write(file)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	read, _ := format.Read(saved)
	again, err := format.Write(format.File{Source: format.Prose(saved), Scene: read.Scene})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if again != saved {
		t.Errorf("not the same file:\n got %q\nwant %q", again, saved)
	}
}
