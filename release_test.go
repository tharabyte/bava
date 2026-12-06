package main_test

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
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

// Every packaging file names the version build/config.yml gives: a store
// shows one, the window's About another, and the installer a third
// otherwise.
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
		{"build/linux/nfpm/nfpm.yaml", `(?m)^version:\s*"([^"]+)"`, 1},
		{"build/darwin/Info.plist", `<key>CFBundle(?:ShortVersionString|Version)</key>\s*<string>([^<]+)</string>`, 2},
		{"build/darwin/Info.dev.plist", `<key>CFBundle(?:ShortVersionString|Version)</key>\s*<string>([^<]+)</string>`, 2},
		{"build/windows/info.json", `"(?:file_version|product_version|FileVersion|ProductVersion)":\s*"([^"]+)"`, 4},
		{"build/windows/nsis/wails_tools.nsh", `(?m)^\s*!define INFO_PRODUCTVERSION "([^"]+)"`, 1},
		{"build/windows/wails.exe.manifest", `<assemblyIdentity [^>]*name="com\.tharabyte\.bava" version="([^"]+)"`, 1},
		{"build/windows/msix/app_manifest.xml", `(?s)<Identity[^>]*Version="([^"]+)\.0"`, 1},
		{"build/windows/msix/template.xml", `(?s)<PackageInformation[^>]*Version="([^"]+)\.0"`, 1},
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
