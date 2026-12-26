# Set-up

How to build, run, package and test bava from source. Every block of commands
starts from the repository root.

## Tools

| Tool | Version | Kept in | Needed for |
|---|---|---|---|
| [Go](https://go.dev/dl/) | 1.27.4 or later | `go.mod` | everything |
| [Node](https://nodejs.org/), with npm | 24 | `.nvmrc` | everything |
| `wails3`, the [Wails](https://v3.wails.io/) command | v3.1.0, exactly | `go.mod` | building and running |
| Docker | none set | | the browser tests |

If this table and the file it names differ, the file is right.

Each system needs a little more:

- **macOS:** the Xcode Command Line Tools, for their C compiler:
  `xcode-select --install`.
- **Linux:** a C compiler, and the development packages of GTK 4 and
  WebKitGTK 6.0. On Ubuntu:

  ```
  sudo apt-get install build-essential pkg-config libgtk-4-dev \
    libwebkitgtk-6.0-dev libsoup-3.0-dev libglib2.0-dev libx11-dev
  ```

- **Windows:** no C compiler. The app's window needs the WebView2 Runtime,
  which Windows 10 and 11 normally have.

## Install

With Go and Node in place, install the `wails3` command, then the frontend's
packages:

```
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
cd frontend
npm ci
```

`go install` puts `wails3` in Go's `bin` folder (`~/go/bin` unless you moved
it), which must be on your `PATH`. `wails3 doctor` reports what your system
still lacks.

## Run

```
wails3 task dev
```

This builds bava in development mode, starts it, and reloads on change.

## Build

```
wails3 build
```

The app lands in `bin/`: `bin/bava` on macOS and Linux, `bin/bava.exe` on
Windows. `wails3 task run` starts it.

macOS and Linux builds use cgo; the Windows build has it off. A Linux build
that finds neither `gcc` nor `clang` turns to Docker instead, and stops if the
image for that was never made: install the compiler.

The tasks are defined in `Taskfile.yml` and `build/`.

## Make the downloads

One command, on each system for its own downloads:

```
wails3 package
```

| System | Lands in `bin/` | Needs, besides the tools above |
|---|---|---|
| macOS | `bava.dmg`, and the `bava.app` inside it | nothing |
| Windows | `bava-amd64-installer.exe` | [NSIS](https://nsis.sourceforge.io/), which makes the installer |
| Linux | `bava-x86_64.AppImage`, `bava.deb` and `bava.rpm` | the `file` command and, on Ubuntu 26.04, `ibus-gtk4` and `librsvg2-common` (`sudo apt-get install file ibus-gtk4 librsvg2-common`; a desktop normally has all three), and a connection the first time, to fetch the tool that packs the AppImage |

On Windows, install NSIS with `winget install -e --id NSIS.NSIS`, then add its
folder, normally `C:\Program Files (x86)\NSIS`, to your `PATH`:
`makensis -VERSION` must answer.

Each download is for the kind of processor it was made on. On ARM the
installer's name says `arm64` and the AppImage's `aarch64`. A disk image for
both kinds of Mac takes two commands:

```
wails3 task darwin:package:universal
wails3 task darwin:create:dmg
```

The downloads are not signed with a paid certificate, so macOS and Windows may
warn when one is opened.

What they do on a computer:

- **The Windows installer** installs for the current user, without
  administrator rights, in `%LOCALAPPDATA%\Programs\bava` or a folder the user
  picks. It fetches the WebView2 Runtime from Microsoft when that is missing.
- **A newer version** is installed over the older one, on Windows into the
  same folder. Settings stay.
- **Removing bava** takes away only what was installed. Spaces, settings and
  logs stay, also a Space kept in the folder bava was installed in.
  [`release-checklist.md`](release-checklist.md) lists where settings and logs
  are.

## Release

A release is an issue named "Release" and the version, in the milestone of that
version, and the last of its issues. The version is in `build/config.yml`,
`internal/app/version.go` and the packaging files; `go test .` fails while any
of them differs.

1. The pull request of the issue writes what the version brings in
   `CHANGELOG.md`, and gives bava the version. After its merge, the release is
   drafted on GitHub, with those notes, for that commit.
2. Start the `release` workflow on `main` (Actions ▸ release ▸ Run workflow).
   It makes the five downloads of the draft's commit, each on its own system,
   and adds them to the draft with their checksums. Started again, it replaces
   them.
3. Go through [`release-checklist.md`](release-checklist.md) on them.
4. Publish the draft on the repository's Releases page. That makes the tag.

The workflow can be started at any other time to try the downloads: with no
draft for the version, they stay on the run's page for 14 days.

## Test

The frontend's types, lint and unit tests:

```
cd frontend
npm run check
npm run lint
npm test
```

The Go tests need the frontend built once: `main.go` embeds `frontend/dist`,
which is not in the repository. Without it they stop at "pattern
all:frontend/dist: no matching files found". `wails3 build` makes it too.

```
cd frontend
npm run build
cd ..
go test ./internal/... .
```

The browser tests, with Docker running:

```
cd frontend
npm run browser
```

They start through a bash script, `tests/scripts/browser.sh`, which the
Windows command prompt and PowerShell cannot run by themselves. CI runs them
on Linux.

## Where to read on

- [`testing.md`](testing.md): what each kind of test covers, how to accept
  changed pictures and goldens, and how to try a build made by CI
- [`ipc.md`](ipc.md): the calls between the Go side and the window, and
  regenerating their bindings
- [`file-format.md`](file-format.md): what bava writes to disk
- [`design.md`](design.md): where the look is kept
- [`decisions.md`](decisions.md): decisions and why
