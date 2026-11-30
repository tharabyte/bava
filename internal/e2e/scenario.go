// Package e2e drives the real app through a scenario for the smoke runs on
// CI: the steps a person would take, a screenshot at each shot. Only a build
// with -tags e2e links it; a release build never does.
package e2e

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sync"
)

// Step is one thing the driver does in the page; "model" starts a stand-in
// model app on this computer and types its address into Target. Target is a
// CSS selector,
// a menu command id for "menu", a path in the scratch folder for "file",
// "zip" and "pdffile" (whose Text is what the file the app wrote must hold),
// a tool for "agent" (whose Name is its arguments as JSON and Text what its
// answer must hold),
// or the PDF's file name for "pdf" (whose Name is its setup, as
// "A4/portrait/normal", and Text what it must hold, "pages=2 size=210x297");
// Text is what to type, the key to press, or the text a "wait" expects inside
// its target or a "file" in the file. Modifiers are the keys a "key" or
// "drag" holds: shift, alt, and mod (⌘ on macOS, Ctrl elsewhere).
type Step struct {
	Do        string    `json:"do"`
	Target    string    `json:"target,omitempty"`
	Text      string    `json:"text,omitempty"`
	Name      string    `json:"name,omitempty"`
	From      []float64 `json:"from,omitempty"`
	To        []float64 `json:"to,omitempty"`
	TimeoutMs int       `json:"timeoutMs,omitempty"`
	Modifiers []string  `json:"modifiers,omitempty"`
}

// Scenario is a smoke walk: the folder picker's answers and the media
// picker's (each a list of files, empty for a cancel), in the order the
// pickers are shown, and the steps.
type Scenario struct {
	Name    string     `json:"name"`
	Folders []string   `json:"folders,omitempty"`
	Files   [][]string `json:"files,omitempty"`
	// Saves answer the save dialog, a path each, in order.
	Saves []string `json:"saves,omitempty"`
	Steps []Step   `json:"steps"`
}

var variable = regexp.MustCompile(`\$\{([A-Z_]+)\}`)

// expand replaces ${NAME} in an answer with its value in vars.
func expand(answer string, vars map[string]string) (string, error) {
	var missing error
	out := variable.ReplaceAllStringFunc(answer, func(m string) string {
		name := variable.FindStringSubmatch(m)[1]
		value, ok := vars[name]
		if !ok {
			missing = fmt.Errorf("scenario: ${%s} is not set", name)
		}
		return value
	})
	return out, missing
}

// Parse reads a scenario, replacing ${NAME} in picker answers with vars, and
// refuses one that could not run to the end.
func Parse(data []byte, vars map[string]string) (Scenario, error) {
	var sc Scenario
	if err := json.Unmarshal(data, &sc); err != nil {
		return sc, fmt.Errorf("scenario: %w", err)
	}
	if len(sc.Steps) == 0 {
		return sc, errors.New("scenario: no steps")
	}
	for i, folder := range sc.Folders {
		var err error
		if sc.Folders[i], err = expand(folder, vars); err != nil {
			return sc, err
		}
	}
	for i, save := range sc.Saves {
		var err error
		if sc.Saves[i], err = expand(save, vars); err != nil {
			return sc, err
		}
	}
	for i, answer := range sc.Files {
		for j, file := range answer {
			var err error
			if sc.Files[i][j], err = expand(file, vars); err != nil {
				return sc, err
			}
		}
	}
	for i, step := range sc.Steps {
		if err := check(step); err != nil {
			return sc, fmt.Errorf("scenario step %d: %w", i+1, err)
		}
	}
	return sc, nil
}

// Load reads a scenario file.
func Load(path string, vars map[string]string) (Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, fmt.Errorf("scenario: %w", err)
	}
	return Parse(data, vars)
}

func check(step Step) error {
	if len(step.Modifiers) > 0 && step.Do != "key" && step.Do != "drag" {
		return fmt.Errorf("%q takes no modifiers", step.Do)
	}
	for _, m := range step.Modifiers {
		if m != "shift" && m != "alt" && m != "mod" {
			return fmt.Errorf("unknown modifier %q", m)
		}
	}
	switch step.Do {
	case "click", "menu", "gone":
		if step.Target == "" {
			return fmt.Errorf("%q needs a target", step.Do)
		}
	case "wait":
		if step.Target == "" {
			return errors.New(`"wait" needs a target`)
		}
	case "type", "key", "paste":
		if step.Text == "" {
			return fmt.Errorf("%q needs text", step.Do)
		}
	case "pause":
		if step.TimeoutMs <= 0 {
			return errors.New(`"pause" needs timeoutMs`)
		}
	case "shot":
		if step.Name == "" {
			return errors.New(`"shot" needs a name`)
		}
	case "drag":
		if step.Target == "" || len(step.From) != 2 || len(step.To) != 2 {
			return errors.New(`"drag" needs a target, and from and to as [x, y]`)
		}
	case "file":
		if step.Target == "" || step.Text == "" {
			return errors.New(`"file" needs a target and the text it must hold`)
		}
	case "zip":
		if step.Target == "" || step.Text == "" {
			return errors.New(`"zip" needs a target and what it holds or lacks`)
		}
	case "pdffile":
		if step.Target == "" || step.Text == "" {
			return errors.New(`"pdffile" needs a target and what it must hold`)
		}
	case "measure":
		if step.Target == "" || step.Name == "" {
			return errors.New(`"measure" needs a target file and an element id as the name`)
		}
	case "agent":
		if step.Target == "" || step.Text == "" {
			return errors.New(`"agent" needs a tool as the target and what its answer must hold`)
		}
	case "nokey":
		if step.Text == "" {
			return errors.New(`"nokey" needs the key as its text`)
		}
	case "model":
		if step.Target == "" {
			return errors.New(`"model" needs the address field as the target`)
		}
	case "pdf":
		if step.Target == "" || step.Name == "" || step.Text == "" {
			return errors.New(`"pdf" needs a target file, its setup as the name, and what it must hold`)
		}
	default:
		return fmt.Errorf("unknown step %q", step.Do)
	}
	return nil
}

// FolderQueue answers the folder picker from a scenario, one answer per
// picker shown.
type FolderQueue struct {
	mu      sync.Mutex
	answers []string
	// picker names the dialog in a scenario error.
	picker string
}

// NewFolderQueue holds a scenario's folder answers.
func NewFolderQueue(answers []string) *FolderQueue {
	return &FolderQueue{answers: append([]string(nil), answers...), picker: "folder picker"}
}

// NewSaveQueue holds a scenario's save dialog answers, a path each.
func NewSaveQueue(answers []string) *FolderQueue {
	return &FolderQueue{answers: append([]string(nil), answers...), picker: "save dialog"}
}

// Next is the next answer; a picker shown with none left is a scenario error.
func (q *FolderQueue) Next(title string) (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.answers) == 0 {
		return "", fmt.Errorf("e2e: the %s %q was shown with no answer left", q.picker, title)
	}
	next := q.answers[0]
	q.answers = q.answers[1:]
	return next, nil
}

// FileQueue answers the media picker from a scenario, one answer per picker
// shown.
type FileQueue struct {
	mu      sync.Mutex
	answers [][]string
}

// NewFileQueue holds a scenario's file answers.
func NewFileQueue(answers [][]string) *FileQueue {
	return &FileQueue{answers: append([][]string(nil), answers...)}
}

// Next is the next answer; a picker shown with none left is a scenario error.
func (q *FileQueue) Next(kind string) ([]string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.answers) == 0 {
		return nil, fmt.Errorf("e2e: the %s picker was shown with no answer left", kind)
	}
	next := q.answers[0]
	q.answers = q.answers[1:]
	return append([]string{}, next...), nil
}
