package main_test

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/app"
)

// deps lists the packages a build of bava links, with the given build tags.
func deps(t *testing.T, tags ...string) string {
	t.Helper()
	args := []string{"list", "-deps"}
	if len(tags) > 0 {
		args = append(args, "-tags", strings.Join(tags, ","))
	}
	out, err := exec.Command("go", append(args, ".")...).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The smoke test driver never ships: a build without the e2e tag must not
// link it at all.
func TestAReleaseBuildHasNoSmokeDriver(t *testing.T) {
	if strings.Contains(deps(t), "github.com/tharabyte/bava/internal/e2e") {
		t.Error("a build without -tags e2e links internal/e2e")
	}
	if !strings.Contains(deps(t, "e2e"), "github.com/tharabyte/bava/internal/e2e") {
		t.Error("a build with -tags e2e does not link internal/e2e, so this test proves nothing")
	}
}

// The tests' shared helpers are for tests only: no build links them.
func TestNoBuildLinksTheTestHelpers(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "./internal/render").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "github.com/tharabyte/bava/internal/testutil") {
		t.Fatal("render's tests do not link internal/testutil, so this test proves nothing")
	}
	for _, tags := range [][]string{nil, {"e2e"}} {
		if strings.Contains(deps(t, tags...), "github.com/tharabyte/bava/internal/testutil") {
			t.Errorf("a build with tags %v links internal/testutil", tags)
		}
	}
}

// Every packaging file names the version build/config.yml gives: the system
// shows one, bava's About another, and the installer a third otherwise.
func TestEveryVersionMatches(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	want := regexp.MustCompile(`(?m)^\s+version:\s*"([^"]+)"`).FindStringSubmatch(read("build/config.yml"))
	if want == nil {
		t.Fatal("build/config.yml names no version")
	}
	version := want[1]
	for _, c := range []struct {
		path    string
		pattern string
		count   int
	}{
		{"internal/app/version.go", `(?m)^const Version = "([^"]+)"`, 1},
		{"build/linux/nfpm/nfpm.yaml", `(?m)^version:\s*"([^"]+)"`, 1},
		{"build/darwin/Info.plist", `<key>CFBundle(?:ShortVersionString|Version)</key>\s*<string>([^<]+)</string>`, 2},
		{"build/darwin/Info.dev.plist", `<key>CFBundle(?:ShortVersionString|Version)</key>\s*<string>([^<]+)</string>`, 2},
		{"build/windows/info.json", `"(?:file_version|product_version|FileVersion|ProductVersion)":\s*"([^"]+)"`, 4},
		{"build/windows/nsis/wails_tools.nsh", `(?m)^\s*!define INFO_PRODUCTVERSION "([^"]+)"`, 1},
		{"build/windows/wails.exe.manifest", `<assemblyIdentity [^>]*name="com\.tharabyte\.bava" version="([^"]+)"`, 1},
	} {
		found := regexp.MustCompile(c.pattern).FindAllStringSubmatch(read(c.path), -1)
		if len(found) != c.count {
			t.Errorf("%s: %d versions found, want %d", c.path, len(found), c.count)
			continue
		}
		for _, f := range found {
			if f[1] != version {
				t.Errorf("%s says %s, build/config.yml %s", c.path, f[1], version)
			}
		}
	}
}

// The oldest macOS bava says it runs on is the one it is built for: Go
// decides how old that may be, and an older system must refuse to open it.
func TestTheOldestMacOSMatches(t *testing.T) {
	const oldest = "13"
	for path, want := range map[string][]string{
		"build/darwin/Info.plist":     {"<key>LSMinimumSystemVersion</key>", "<string>" + oldest + ".0.0</string>"},
		"build/darwin/Info.dev.plist": {"<key>LSMinimumSystemVersion</key>", "<string>" + oldest + ".0.0</string>"},
		"build/darwin/Taskfile.yml": {
			`CGO_CFLAGS: "-mmacosx-version-min=` + oldest + `.0"`, `CGO_LDFLAGS: "-mmacosx-version-min=` + oldest + `.0"`,
			`MACOSX_DEPLOYMENT_TARGET: "` + oldest + `.0"`,
		},
		"README.md":                            {"macOS " + oldest + " or newer"},
		"docs/releases/" + app.Version + ".md": {"macOS " + oldest + " or newer"},
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, words := range want {
			if !strings.Contains(string(data), words) {
				t.Errorf("%s does not say %s", path, words)
			}
		}
	}
}

// The release workflow makes every download the README and the notes offer,
// without the smoke driver, and this version has its notes.
func TestTheReleaseMakesEveryDownload(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	workflow, readme := read(".github/workflows/release.yml"), read("README.md")
	notes := read("docs/releases/" + app.Version + ".md")
	_, uploads, found := strings.Cut(workflow, "name: upload the downloads")
	if !found {
		t.Fatal("release.yml uploads no downloads")
	}
	made := regexp.MustCompile(`(?m)^\s+bin/(bava\S+)$`).FindAllStringSubmatch(uploads, -1)
	if len(made) != 5 {
		t.Fatalf("release.yml uploads %d downloads, want 5", len(made))
	}
	for _, m := range made {
		if !strings.Contains(readme, "`"+m[1]+"`") {
			t.Errorf("README.md does not offer %s", m[1])
		}
		if !strings.Contains(notes, "`"+m[1]+"`") {
			t.Errorf("the notes do not offer %s", m[1])
		}
	}
	for _, offered := range regexp.MustCompile("\\| `(bava[^`]+)` \\|").FindAllStringSubmatch(readme+notes, -1) {
		if !strings.Contains(uploads, "bin/"+offered[1]+"\n") {
			t.Errorf("%s is offered, and release.yml does not make it", offered[1])
		}
	}
	for _, driver := range []string{"EXTRA_TAGS", "e2e", "VITE_BAVA_E2E"} {
		if strings.Contains(workflow, driver) {
			t.Errorf("release.yml names %s: the smoke driver never ships", driver)
		}
	}
}
