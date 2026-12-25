package e2e_test

import (
	"os"
	"path/filepath"
	"regexp"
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

// CI walks every scenario in tests/e2e, in every job that walks: the list is
// written once, as the workflow's WALKS, and each job loops over it.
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
	if loops := strings.Count(ci, "$WALKS") + strings.Count(ci, "$env:WALKS"); loops < 5 {
		t.Errorf("%d jobs loop over WALKS, want 5 (walks, app walks and three store walks)", loops)
	}
}
