package e2e_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// main waits for one job, `all checks`: a job it did not wait for could fail
// without anyone being told.
func TestCIResultWaitsForEveryJob(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	_, jobs, found := strings.Cut(string(raw), "\njobs:\n")
	if !found {
		t.Fatal("ci.yml has no jobs")
	}
	m := regexp.MustCompile(`(?s)\n  result:\n    name: all checks\n.*?\n    needs: \[([^\]]+)\]`).FindStringSubmatch(jobs)
	if m == nil {
		t.Fatal("ci.yml has no job named `all checks` that needs the others")
	}
	waited := strings.FieldsFunc(m[1], func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	var others []string
	for _, job := range regexp.MustCompile(`(?m)^  ([a-z0-9-]+):$`).FindAllStringSubmatch(jobs, -1) {
		if job[1] != "result" {
			others = append(others, job[1])
		}
	}
	slices.Sort(waited)
	slices.Sort(others)
	if !slices.Equal(waited, others) {
		t.Errorf("`all checks` waits for %v; ci.yml has %v", waited, others)
	}
}

// CI walks every scenario in tests/e2e: the list is written once, as the
// workflow's WALKS, and the one job that walks loops over it.
func TestCIRunsEveryScenario(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	ci := string(raw)
	m := regexp.MustCompile(`(?m)^  WALKS: (.+)$`).FindStringSubmatch(ci)
	if m == nil {
		t.Fatal("ci.yml sets no WALKS")
	}
	listed := strings.Fields(m[1])
	files, err := filepath.Glob("../../tests/e2e/*.json")
	if err != nil {
		t.Fatal(err)
	}
	var scenarios []string
	for _, f := range files {
		scenarios = append(scenarios, strings.TrimSuffix(filepath.Base(f), ".json"))
	}
	slices.Sort(scenarios)
	sorted := slices.Sorted(slices.Values(listed))
	if !slices.Equal(sorted, scenarios) {
		t.Errorf("WALKS is %v; tests/e2e holds %v", listed, scenarios)
	}
	// No job keeps a list of its own.
	if n := strings.Count(ci, "create reopen"); n != 1 {
		t.Errorf("the walks are listed %d times in ci.yml, want once (WALKS)", n)
	}
	if loops := strings.Count(ci, "in $WALKS"); loops != 1 {
		t.Errorf("%d loops over WALKS, want 1, in the job `walks`", loops)
	}
}

// ciJob is one job of ci.yml, from its key to the next one's.
func ciJob(t *testing.T, key string) string {
	t.Helper()
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	_, job, found := strings.Cut(string(raw), "\n  "+key+":\n")
	if !found {
		t.Fatalf("ci.yml has no job %q", key)
	}
	if next := regexp.MustCompile(`(?m)^  [a-z0-9-]+:$`).FindStringIndex(job); next != nil {
		job = job[:next[0]]
	}
	return job
}

// The walks go through what people download, on every system: never the bare
// program a plain build leaves in bin/.
func TestCIWalksTheDownloads(t *testing.T) {
	job := ciJob(t, "walks")
	for _, want := range []string{
		"os: linux", "os: macos", "os: windows",
		"wails3 package EXTRA_TAGS=e2e",
		"./bin/bava.deb", "bava-amd64-installer.exe", "bin/bava.app/", "bava-x86_64.AppImage",
	} {
		if !strings.Contains(job, want) {
			t.Errorf("the job `walks` has no %q", want)
		}
	}
	for _, bare := range []string{"wails3 build", "app=bin/bava ", "bin/bava.exe"} {
		if strings.Contains(job, bare) {
			t.Errorf("the job `walks` has %q: it must run the installed app", bare)
		}
	}
}

// whatChanged is what the job `what changed` decides for these files.
func whatChanged(t *testing.T, files ...string) (code, browser bool) {
	t.Helper()
	cmd := exec.Command("bash", "../../tests/scripts/what-changed.sh")
	cmd.Stdin = strings.NewReader(strings.Join(files, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("what-changed.sh: %v", err)
	}
	lines := strings.Fields(string(out))
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "code=") || !strings.HasPrefix(lines[1], "browser=") {
		t.Fatalf("what-changed.sh wrote %q", out)
	}
	return lines[0] == "code=true", lines[1] == "browser=true"
}

func needsBash(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the script runs on a Linux machine; bash on Windows may be another system's")
	}
}

func TestCIRunsWhatAChangeNeeds(t *testing.T) {
	needsBash(t)
	for _, c := range []struct {
		name          string
		files         []string
		code, browser bool
	}{
		{"notes alone", []string{"docs/testing.md", "CLAUDE.md", ".claude/skills/build-step/SKILL.md", ".tharabyte-factory/x", ".github/ISSUE_TEMPLATE/bug.yml"}, false, false},
		{"the shortcuts' list", []string{"docs/shortcuts.md"}, true, false},
		{"what the release offers", []string{"README.md", "docs/releases/1.0.0.md"}, true, false},
		{"Go code", []string{"internal/space/space.go", "docs/ipc.md"}, true, false},
		{"packaging", []string{"build/linux/Taskfile.yml", "main.go"}, true, false},
		{"a walk", []string{"tests/e2e/create.json"}, true, false},
		{"the frontend", []string{"internal/space/space.go", "frontend/src/App.svelte"}, true, true},
		{"a reference picture", []string{"testdata/visual/dialogs/import-dark.png"}, true, true},
		{"the menus", []string{"internal/app/menu/spec.json"}, true, true},
		{"the browser's image", []string{"tests/docker/browser.Dockerfile"}, true, true},
		{"CI itself", []string{".github/workflows/ci.yml"}, true, true},
		{"a name git quotes", []string{`"frontend/src/caf\\303\\251.ts"`}, true, true},
	} {
		if code, browser := whatChanged(t, c.files...); code != c.code || browser != c.browser {
			t.Errorf("%s: code=%v browser=%v, want %v and %v", c.name, code, browser, c.code, c.browser)
		}
	}
}

// What the pages and the browser tests read outside frontend/ must start the
// browser tests when it changes: else a pull request could change a screen
// and skip them.
func TestCIRunsTheBrowserTestsForAllTheyRead(t *testing.T) {
	needsBash(t)
	outside := regexp.MustCompile(`['"]((?:\.\./)+(?:build|designs|docs|internal|testdata|tests)/[^'"]*)['"]`)
	read := map[string]string{}
	root := "../../frontend"
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "node_modules", "dist", "bindings", ".results":
				return filepath.SkipDir
			}
			return nil
		}
		// The unit tests run whenever any code changes.
		unit := strings.HasSuffix(file, ".test.ts") || entry.Name() == "vitest.config.ts"
		if ext := filepath.Ext(file); unit || (ext != ".ts" && ext != ".svelte" && ext != ".scss") {
			return nil
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		from := path.Dir(strings.TrimPrefix(filepath.ToSlash(file), "../../"))
		for _, m := range outside.FindAllStringSubmatch(string(content), -1) {
			if target := path.Join(from, m[1]); !strings.HasPrefix(target, "frontend/") && !strings.HasPrefix(target, "..") {
				read[target] = file
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(read) < 3 {
		t.Fatalf("only %v read outside frontend/: the search is broken", read)
	}
	for target, file := range read {
		// A folder stands for the files in it.
		if _, browser := whatChanged(t, target+"/x"); browser {
			continue
		}
		if _, browser := whatChanged(t, target); !browser {
			t.Errorf("%s reads %s, whose change would skip the browser tests: add it to tests/scripts/what-changed.sh", file, target)
		}
	}
}

// `all checks` passes a skipped job only where it was meant to be skipped.
func TestCIResultTakesOnlyIntendedSkips(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("no jq here; CI's machines have it")
	}
	m := regexp.MustCompile(`(?s)jq -e [^']*'([^']+)'`).FindStringSubmatch(ciJob(t, "result"))
	if m == nil {
		t.Fatal("`all checks` has no jq rule")
	}
	for _, c := range []struct {
		name                 string
		event, code, browser string
		results              map[string]string
		want                 bool
	}{
		{"all passed on main", "push", "true", "true", nil, true},
		{"a pull request builds no app", "pull_request", "true", "true", map[string]string{"build": "skipped"}, true},
		{"no browser tests needed", "pull_request", "true", "false", map[string]string{"build": "skipped", "browser": "skipped", "browser-report": "skipped"}, true},
		{"notes alone", "pull_request", "false", "false", map[string]string{"test": "skipped", "build": "skipped", "browser": "skipped", "browser-report": "skipped", "walks": "skipped"}, true},
		{"main without its build", "push", "true", "true", map[string]string{"build": "skipped"}, false},
		{"browser tests needed but skipped", "pull_request", "true", "true", map[string]string{"build": "skipped", "browser": "skipped"}, false},
		{"walks skipped", "pull_request", "true", "false", map[string]string{"build": "skipped", "walks": "skipped"}, false},
		{"a failure", "pull_request", "true", "false", map[string]string{"build": "skipped", "test": "failure"}, false},
		{"a failure among notes", "pull_request", "false", "false", map[string]string{"test": "failure"}, false},
		{"cancelled", "pull_request", "true", "true", map[string]string{"build": "skipped", "walks": "cancelled"}, false},
		{"what changed never answered", "pull_request", "", "", map[string]string{"changes": "failure", "test": "skipped", "build": "skipped", "browser": "skipped", "browser-report": "skipped", "walks": "skipped"}, false},
	} {
		jobs := []string{}
		for _, job := range []string{"changes", "test", "build", "browser", "browser-report", "walks"} {
			result := "success"
			if r, ok := c.results[job]; ok {
				result = r
			}
			jobs = append(jobs, `"`+job+`":{"result":"`+result+`"}`)
		}
		cmd := exec.Command("jq", "-e", "--arg", "event", c.event, "--arg", "code", c.code, "--arg", "browser", c.browser, m[1])
		cmd.Stdin = strings.NewReader("{" + strings.Join(jobs, ",") + "}")
		out, err := cmd.CombinedOutput()
		if got := strings.TrimSpace(string(out)); got != "true" && got != "false" {
			t.Fatalf("%s: jq answered %q (%v)", c.name, got, err)
		}
		if passed := err == nil; passed != c.want {
			t.Errorf("%s: passes = %v, want %v", c.name, passed, c.want)
		}
	}
}
