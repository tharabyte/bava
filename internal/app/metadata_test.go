package app_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/testutil"
)

// The Wails template names the app "My Product" everywhere it is packaged.
// macOS shows CFBundleName as the application menu's title, so a leftover is
// visible the moment the app starts.
func TestPackagingMetadataIsNotTheWailsTemplate(t *testing.T) {
	placeholders := []string{"My Product", "My Company", "mycompany", "myproduct", "does X", "This is a comment", "Some Product Comments", "A bava application", "wails.io", `license: "MIT"`}
	files := []string{
		"config.yml",
		"darwin/Info.plist",
		"darwin/Info.dev.plist",
		"linux/desktop",
		"windows/info.json",
		"windows/nsis/wails_tools.nsh",
		"linux/nfpm/nfpm.yaml",
	}
	for _, name := range files {
		content, err := os.ReadFile(testutil.RepoPath(t, "build", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, placeholder := range placeholders {
			if strings.Contains(string(content), placeholder) {
				t.Errorf("%s still contains the template's %q", name, placeholder)
			}
		}
	}
}

// The key and its value, whatever the indentation between them.
var bundleName = regexp.MustCompile(`<key>CFBundleName</key>\s*<string>bava</string>`)

func TestMacAppMenuIsTitledBava(t *testing.T) {
	for _, name := range []string{"darwin/Info.plist", "darwin/Info.dev.plist"} {
		content, err := os.ReadFile(testutil.RepoPath(t, "build", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bundleName.Match(content) {
			t.Errorf("%s: CFBundleName is not bava", name)
		}
	}
}

// The app's ID and its publisher, in every file the app is packaged from.
// The ID can never change after the first release.
func TestEveryPlatformFileNamesTharabytesApp(t *testing.T) {
	want := map[string][]string{
		"config.yml":                   {`productIdentifier: "com.tharabyte.bava"`, `companyName: "tharabyte"`, `copyright: "© 2026 tharabyte"`},
		"darwin/Info.plist":            {"<string>com.tharabyte.bava</string>", "<string>© 2026 tharabyte</string>"},
		"darwin/Info.dev.plist":        {"<string>com.tharabyte.bava</string>", "<string>© 2026 tharabyte</string>"},
		"windows/info.json":            {`"CompanyName": "tharabyte"`, `"LegalCopyright": "© 2026 tharabyte"`},
		"windows/nsis/wails_tools.nsh": {`!define INFO_COMPANYNAME "tharabyte"`, `!define INFO_COPYRIGHT "© 2026 tharabyte"`},
		"windows/wails.exe.manifest":   {`name="com.tharabyte.bava"`},
		"linux/nfpm/nfpm.yaml":         {`vendor: "tharabyte"`, `license: "Apache-2.0"`, `homepage: "https://github.com/tharabyte/bava"`},
		"windows/nsis/project.nsi":     {`# Default "tharabyte"`},
	}
	for name, lines := range want {
		content, err := os.ReadFile(testutil.RepoPath(t, "build", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, line := range lines {
			if !strings.Contains(string(content), line) {
				t.Errorf("%s: no %s", name, line)
			}
		}
		if strings.Contains(string(content), "tenesh") {
			t.Errorf("%s still names the old owner", name)
		}
	}
}

// Windows shows a file's version and details from a language block it knows:
// US English (0409), with both versions in it and in the fixed part.
func TestWindowsFilePropertiesCarryTheVersion(t *testing.T) {
	content, err := os.ReadFile(testutil.RepoPath(t, "build", "windows", "info.json"))
	if err != nil {
		t.Fatal(err)
	}
	var info struct {
		Fixed struct {
			FileVersion    string `json:"file_version"`
			ProductVersion string `json:"product_version"`
		} `json:"fixed"`
		Info map[string]map[string]string `json:"info"`
	}
	if err := json.Unmarshal(content, &info); err != nil {
		t.Fatal(err)
	}
	if info.Fixed.FileVersion == "" || info.Fixed.ProductVersion != info.Fixed.FileVersion {
		t.Errorf("fixed versions = %q, %q; want both, equal", info.Fixed.FileVersion, info.Fixed.ProductVersion)
	}
	english, ok := info.Info["0409"]
	if !ok || len(info.Info) != 1 {
		t.Fatalf("language blocks = %v; want only 0409", info.Info)
	}
	for _, key := range []string{"FileVersion", "ProductVersion"} {
		if english[key] != info.Fixed.FileVersion {
			t.Errorf("0409 %s = %q; want %q", key, english[key], info.Fixed.FileVersion)
		}
	}
	if english["ProductName"] != "bava" {
		t.Errorf("0409 ProductName = %q; want bava", english["ProductName"])
	}
}
