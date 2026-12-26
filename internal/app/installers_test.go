package app_test

import (
	"encoding/binary"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/config"
	"github.com/tharabyte/bava/internal/testutil"
)

// taskBody is one task of a system's Taskfile, comments left out.
func taskBody(t *testing.T, system, name string) string {
	t.Helper()
	file := testutil.ReadRepoFile(t, "build", system, "Taskfile.yml")
	_, body, ok := strings.Cut(file, "\n  "+name+":\n")
	if !ok {
		t.Fatalf("%s/Taskfile.yml has no task %s", system, name)
	}
	// The next line indented as a task's name is ends this one.
	if end := regexp.MustCompile(`(?m)^ {0,2}[^\s#]`).FindStringIndex(body); end != nil {
		body = body[:end[0]]
	}
	return regexp.MustCompile(`(?m)^\s*#.*$`).ReplaceAllString(body, "")
}

// nsis is an installer script without its comments.
func nsis(t *testing.T, name string) string {
	t.Helper()
	script := testutil.ReadRepoFile(t, "build/windows/nsis", name)
	return regexp.MustCompile(`(?m)(^|\s)[#;].*$`).ReplaceAllString(script, "")
}

// nsisSection is what the install or the uninstall section of the installer
// runs.
func nsisSection(t *testing.T, header string) string {
	t.Helper()
	found := regexp.MustCompile(`(?ms)^Section` + header + `[ \t]*$(.*?)^SectionEnd`).FindStringSubmatch(nsis(t, "project.nsi"))
	if found == nil {
		t.Fatalf("project.nsi has no Section%s", header)
	}
	return found[1]
}

// One command, `wails3 package`, makes every download a system offers, and
// nothing bava does not offer.
func TestPackageMakesEveryDownloadOfItsSystem(t *testing.T) {
	calls := regexp.MustCompile(`(?m)^\s*- task: (.+)$`)
	for _, c := range []struct {
		system string
		want   []string
	}{
		{"darwin", []string{"package:app", "create:dmg"}},
		{"linux", []string{"build", "create:appimage", "create:deb", "create:rpm"}},
		{"windows", []string{`'{{if eq (.FORMAT | default "nsis") "msix"}}create:msix:package{{else}}create:nsis:installer{{end}}'`}},
	} {
		got := []string{}
		for _, call := range calls.FindAllStringSubmatch(taskBody(t, c.system, "package"), -1) {
			got = append(got, call[1])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s package runs %v; want %v", c.system, got, c.want)
		}
	}
	// CI walks bin/bava.app, so packaging leaves it beside the disk image.
	if !strings.Contains(taskBody(t, "darwin", "package:app"), "create:app:bundle") {
		t.Error("darwin package:app makes no .app")
	}
}

// brandColour is a colour of the brand, as the app's own styles name it.
func brandColour(t *testing.T, name string) color.RGBA {
	t.Helper()
	styles := testutil.ReadRepoFile(t, "frontend/src/styles/tokens/_color.scss")
	hex := regexp.MustCompile(`(?m)^\$brand-` + name + `: #([0-9a-f]{6});`).FindStringSubmatch(styles)
	if hex == nil {
		t.Fatalf("_color.scss has no $brand-%s", name)
	}
	v, err := strconv.ParseUint(hex[1], 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

// The disk image shows bava's icon on bava's paper, never the template's art.
func TestTheDiskImageIsDrawnInBavasOwnArt(t *testing.T) {
	art := []string{}
	for _, pattern := range []string{"*.png", "*.icns", "*.car"} {
		found, err := filepath.Glob(testutil.RepoPath(t, "build/darwin", pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range found {
			art = append(art, filepath.Base(path))
		}
	}
	if want := []string{"appicon-mac.png", "dmg-background.png", "icons.icns"}; !slices.Equal(art, want) {
		t.Errorf("build/darwin holds the art %v; want %v", art, want)
	}

	task := taskBody(t, "darwin", "create:dmg")
	for name, file := range map[string]string{
		"DMG_BACKGROUND":  "build/darwin/dmg-background.png",
		"DMG_VOLUME_ICON": "build/darwin/icons.icns",
		"DMG_FILE_ICON":   "build/darwin/icons.icns",
	} {
		if !strings.Contains(task, name+`: '{{.`+name+` | default "`+file+`"}}'`) {
			t.Errorf("create:dmg: %s is not %s", name, file)
		}
	}

	f, err := os.Open(testutil.RepoPath(t, "build/darwin/dmg-background.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	background, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	size := background.Bounds().Size()
	if size.X != 540 || size.Y != 380 {
		t.Errorf("the background is %v; want the window's 540x380", size)
	}
	paper := brandColour(t, "paper")
	for y := range size.Y {
		for x := range size.X {
			if got := color.RGBAModel.Convert(background.At(x, y)); got != paper {
				t.Fatalf("the background at %d,%d is %v; want paper, %v", x, y, got, paper)
			}
		}
	}
}

// The installer's side picture is the panda, paper on ink, in the one format
// the installer reads: an uncompressed 24-bit bitmap of 164x314.
func TestTheWindowsInstallerIsDrawnInBavasOwnArt(t *testing.T) {
	script := nsis(t, "project.nsi")
	for _, line := range []string{
		`!define MUI_ICON "..\icon.ico"`,
		`!define MUI_UNICON "..\icon.ico"`,
		`!define MUI_WELCOMEFINISHPAGE_BITMAP "sidebar.bmp"`,
	} {
		if !strings.Contains(script, line) {
			t.Errorf("project.nsi: no %s", line)
		}
	}

	bitmap := []byte(testutil.ReadRepoFile(t, "build/windows/nsis/sidebar.bmp"))
	if len(bitmap) < 54 || string(bitmap[:2]) != "BM" {
		t.Fatal("sidebar.bmp is not a bitmap")
	}
	pixels := int(binary.LittleEndian.Uint32(bitmap[10:]))
	width, height := int(binary.LittleEndian.Uint32(bitmap[18:])), int(binary.LittleEndian.Uint32(bitmap[22:]))
	depth, compression := binary.LittleEndian.Uint16(bitmap[28:]), binary.LittleEndian.Uint32(bitmap[30:])
	if width != 164 || height != 314 || depth != 24 || compression != 0 {
		t.Fatalf("sidebar.bmp is %dx%d, %d-bit, compression %d; want 164x314, 24-bit, 0", width, height, depth, compression)
	}
	stride := (width*3 + 3) &^ 3
	if len(bitmap) < pixels+stride*height {
		t.Fatal("sidebar.bmp is cut short")
	}

	// Every pixel is ink, paper, or an edge between them: as far from ink
	// towards paper in each channel.
	ink, paper := brandColour(t, "ink"), brandColour(t, "paper")
	counts := map[color.RGBA]int{}
	for y := range height {
		for x := range width {
			at := pixels + y*stride + x*3
			got := color.RGBA{R: bitmap[at+2], G: bitmap[at+1], B: bitmap[at], A: 0xff}
			counts[got]++
			share := func(v, from, to uint8) float64 { return (float64(v) - float64(from)) / (float64(to) - float64(from)) }
			r, g, b := share(got.R, ink.R, paper.R), share(got.G, ink.G, paper.G), share(got.B, ink.B, paper.B)
			if min(r, g, b) < 0 || max(r, g, b) > 1 || max(r, g, b)-min(r, g, b) > 0.02 {
				t.Fatalf("sidebar.bmp has %v at %d,%d, which is not between ink and paper", got, x, y)
			}
		}
	}
	if counts[ink] < width*height/2 || counts[paper] < width*height/20 {
		t.Errorf("sidebar.bmp has %d pixels of ink and %d of paper; want the panda on ink", counts[ink], counts[paper])
	}
}

// The Windows installer is for the user who runs it, so it never asks for an
// administrator, and it brings the web view when the computer has none.
func TestTheWindowsInstallerNeedsNoAdministrator(t *testing.T) {
	taskfile := testutil.ReadRepoFile(t, "build/windows/Taskfile.yml")
	defaults := regexp.MustCompile(`\.INSTALL_SCOPE \| default "(\w+)"`).FindAllStringSubmatch(taskfile, -1)
	if len(defaults) == 0 {
		t.Error("windows/Taskfile.yml sets no scope for the installer")
	}
	for _, d := range defaults {
		if d[1] != "user" {
			t.Errorf("windows/Taskfile.yml installs for the %s by default; want the user", d[1])
		}
	}
	// makensis is told the scope whichever it is, so the script's own default
	// never overrules the task's.
	if n := strings.Count(taskBody(t, "windows", "create:nsis:installer"), "makensis -DWAILS_INSTALL_SCOPE={{.INSTALL_SCOPE}} "); n != 2 {
		t.Errorf("create:nsis:installer passes the scope to makensis %d times; want on Windows and elsewhere", n)
	}

	// By hand, without the task: the script's own default, set before the
	// template's file fills in "machine".
	script := nsis(t, "project.nsi")
	own, include := strings.Index(script, `!define WAILS_INSTALL_SCOPE "user"`), strings.Index(script, `!include "wails_tools.nsh"`)
	if own < 0 || include < 0 || own > include {
		t.Error("project.nsi does not set the user's scope before wails_tools.nsh")
	}
	if strings.Contains(script, "REQUEST_EXECUTION_LEVEL") || strings.Contains(script, "RequestExecutionLevel") {
		t.Error("project.nsi sets the rights to ask for; they follow from the scope")
	}
	if !strings.Contains(nsisSection(t, ""), "!insertmacro wails.webview2runtime") {
		t.Error("the installer does not bring the web view")
	}
}

// The user may keep a Space in the folder bava is installed in, so the
// uninstaller names each file it deletes and leaves a folder with anything
// else in it.
func TestTheWindowsUninstallerDeletesOnlyWhatItInstalled(t *testing.T) {
	// /r deletes a folder with all it holds, wherever it stands on the line.
	recursive := regexp.MustCompile(`(?im)^\s*RMDir\b.*\s/r\b.*$`)
	for _, name := range []string{"project.nsi", "wails_tools.nsh"} {
		for _, line := range recursive.FindAllString(nsis(t, name), -1) {
			t.Errorf("%s deletes a whole folder: %s", name, strings.TrimSpace(line))
		}
	}

	section := nsisSection(t, ` "uninstall"`)
	removed := []string{}
	for _, line := range regexp.MustCompile(`(?im)^\s*((?:Delete|RMDir)\b.*?)\s*$`).FindAllStringSubmatch(section, -1) {
		removed = append(removed, line[1])
	}
	want := []string{
		`Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"`,
		`Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"`,
		`Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"`,
		`RMDir "$INSTDIR"`,
	}
	if !slices.Equal(removed, want) {
		t.Errorf("the uninstaller removes\n%s\nwant\n%s", strings.Join(removed, "\n"), strings.Join(want, "\n"))
	}
	// uninstall.exe goes first, or the folder is never empty.
	if strings.Index(section, "!insertmacro wails.deleteUninstaller") > strings.Index(section, `RMDir "$INSTDIR"`) {
		t.Error("the folder is removed before uninstall.exe, which is still in it")
	}
}

// A newer version replaces the one there, in the folder the user chose for it:
// the installer reads the folder back from the entry the last one wrote.
func TestAWindowsUpdateGoesWhereBavaIs(t *testing.T) {
	if !strings.Contains(nsis(t, "project.nsi"), `InstallDirRegKey HKCU "${UNINST_KEY}" "UninstallString"`) {
		t.Error("project.nsi does not look for the folder bava is in")
	}
	if !strings.Contains(nsis(t, "wails_tools.nsh"), `WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""`) {
		t.Error("wails_tools.nsh does not write the folder where project.nsi reads it")
	}
}

// The Linux packages say the same whoever builds them, and name the processor
// they are built for.
func TestTheLinuxPackagesDoNotDependOnWhoBuildsThem(t *testing.T) {
	if packages := testutil.ReadRepoFile(t, "build/linux/nfpm/nfpm.yaml"); !strings.Contains(packages, "\nmaintainer: \"tharabyte\"\n") {
		t.Error("nfpm.yaml does not name tharabyte as the maintainer")
	}
	// nfpm.yaml's ${GOARCH}: unset, every package says amd64.
	for _, name := range []string{"generate:deb", "generate:rpm"} {
		if !strings.Contains(taskBody(t, "linux", name), `GOARCH: '{{.ARCH | default (ternary ARCH "amd64" (eq OS "linux"))}}'`) {
			t.Errorf("%s does not say which processor the package is for", name)
		}
	}
}

// Settings outlive an update and a removal: nothing that installs or removes
// bava names the folder they are in, on any system.
func TestNoInstallerTouchesTheSettings(t *testing.T) {
	dir, err := config.Dir()
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(base, "bava") {
		t.Fatalf("settings are in %s, not in bava's folder of the system's own; this test looks for the wrong folder", dir)
	}
	// What a script calls the system's folder for settings, or the home folder
	// it is in: Windows, then macOS and Linux.
	settings := regexp.MustCompile(`(?i)\$\{?APPDATA|%APPDATA%|\$PROFILE|Application Support|\.config\b|XDG_CONFIG|\$\{?HOME\b|~/|/home\b`)
	for _, name := range []string{
		"windows/nsis/project.nsi",
		"windows/nsis/wails_tools.nsh",
		"linux/nfpm/nfpm.yaml",
		"linux/nfpm/scripts/postinstall.sh",
	} {
		for _, found := range settings.FindAllString(testutil.ReadRepoFile(t, "build", name), -1) {
			t.Errorf("%s names %s, where the settings are", name, found)
		}
	}
	// The one script the Linux packages run is checked above.
	_, scripts, _ := strings.Cut(testutil.ReadRepoFile(t, "build/linux/nfpm/nfpm.yaml"), "\nscripts:\n")
	if got := strings.TrimSpace(scripts); got != `postinstall: "./build/linux/nfpm/scripts/postinstall.sh"` {
		t.Errorf("the Linux packages run %q; want the one script this test reads", got)
	}
}
