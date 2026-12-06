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
		"windows/msix/template.xml",
		"windows/msix/app_manifest.xml",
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

// The Microsoft Store's package starts what CI builds: an x64 bava.exe, as
// the application and its full-trust process alike.
func TestTheMSIXManifestStartsTheBuiltExecutable(t *testing.T) {
	content, err := os.ReadFile(testutil.RepoPath(t, "build", "windows", "msix", "app_manifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(content)
	if !strings.Contains(manifest, `ProcessorArchitecture="x64"`) {
		t.Error("the package is not x64, which CI builds")
	}
	if n := strings.Count(manifest, `Executable="bava.exe"`); n != 2 {
		t.Errorf("bava.exe named %d times; want the application and its full-trust process", n)
	}
}

// The app ID the stores know bava by, and its publisher, in every file the
// app is packaged from. The ID can never change after the first release.
func TestEveryPlatformFileNamesTharabytesApp(t *testing.T) {
	want := map[string][]string{
		"config.yml":                    {`productIdentifier: "com.tharabyte.bava"`, `companyName: "tharabyte"`, `copyright: "© 2026 tharabyte"`},
		"darwin/Info.plist":             {"<string>com.tharabyte.bava</string>", "<string>© 2026 tharabyte</string>"},
		"darwin/Info.dev.plist":         {"<string>com.tharabyte.bava</string>", "<string>© 2026 tharabyte</string>"},
		"windows/info.json":             {`"CompanyName": "tharabyte"`, `"LegalCopyright": "© 2026 tharabyte"`},
		"windows/msix/app_manifest.xml": {`Name="com.tharabyte.bava"`, `Publisher="CN=tharabyte"`, "<PublisherDisplayName>tharabyte</PublisherDisplayName>", `<Application Id="com.tharabyte.bava"`},
		"windows/msix/template.xml":     {`PublisherName="CN=tharabyte"`, `PublisherDisplayName="tharabyte"`, `Id="com.tharabyte.bava"`},
		"windows/nsis/wails_tools.nsh":  {`!define INFO_COMPANYNAME "tharabyte"`, `!define INFO_COPYRIGHT "© 2026 tharabyte"`},
		"windows/wails.exe.manifest":    {`name="com.tharabyte.bava"`},
		"linux/nfpm/nfpm.yaml":          {`vendor: "tharabyte"`, `license: "Apache-2.0"`, `homepage: "https://github.com/tharabyte/bava"`},
		"windows/nsis/project.nsi":      {`# Default "tharabyte"`},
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

// The Mac sandbox (not shipped; kept so a sandboxed build still works), as CI signs the sandboxed run: what the user
// chooses is kept across launches, a web card may be fetched, the user's own
// agent may connect on this computer, a page may be printed, and nothing
// more is asked for.
func TestTheSandboxEntitlementsAskForWhatBavaUsesAlone(t *testing.T) {
	content, err := os.ReadFile(testutil.RepoPath(t, "build", "darwin", "entitlements.sandbox.plist"))
	if err != nil {
		t.Fatal(err)
	}
	keys := regexp.MustCompile(`<key>([^<]+)</key>\s*<true/>`).FindAllStringSubmatch(string(content), -1)
	got := []string{}
	for _, k := range keys {
		got = append(got, k[1])
	}
	want := []string{
		"com.apple.security.app-sandbox",
		"com.apple.security.files.user-selected.read-write",
		"com.apple.security.files.bookmarks.app-scope",
		"com.apple.security.network.client",
		"com.apple.security.network.server",
		"com.apple.security.print",
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("entitlements = %v; want %v", got, want)
	}
}
