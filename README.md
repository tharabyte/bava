# Bava

A local-first desktop app for diagrams and documents. Free and file-based.
It works offline and goes online only when you ask it to: a card for a web
link, an online video, or an online model with your own key.

Each file holds a page and a canvas. On the canvas you place, draw and
connect anything, anywhere. A diagram can also be written as D2 code: Bava
lays it out once and turns it into ordinary shapes and arrows you then edit
freely.

- **Your files are the source of truth.** Pages and canvases are plain text
  on disk, readable and diffable in any editor.
- **No service of ours.** No accounts, no sync, no telemetry, no update
  check. Network calls happen only where you configure or trigger them.
- **Desktop only.** macOS, Linux and Windows.

AI is optional. You can chat with a model running on this computer, with an
online model using your own key (kept in the system's password safe where
there is one, never in a plain file), or let an AI agent you already run connect to Bava on this
computer to read and edit your Space. Nothing is sent anywhere you did not
choose.

Bava is under active development and not yet released.

## Building from source

Needs Go 1.27+, Node 24 and the [Wails v3](https://v3.wails.io/) CLI at the
version `go.mod` pins (currently `v3.0.0-beta.28`):

```
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.28
```

On Linux, also install the GTK 4 and WebKitGTK 6.0 development packages. On
Ubuntu:

```
sudo apt-get install build-essential pkg-config libgtk-4-dev \
  libwebkitgtk-6.0-dev libsoup-3.0-dev libglib2.0-dev
```

Then, from the repository root:

```
wails3 build      # the app lands in bin/
wails3 task dev   # runs it in development mode, reloading on change
```

The tasks are defined in `Taskfile.yml` and `build/`.

## Tests

```
go test ./internal/... .
cd frontend && npm run check && npm run lint && npm test
```

Browser tests run in Docker (`npm run browser`); see
[`docs/testing.md`](docs/testing.md).

## Docs

- [`docs/file-format.md`](docs/file-format.md): what Bava writes to disk
- [`docs/ipc.md`](docs/ipc.md): the calls between the Go side and the window
- [`docs/shortcuts.md`](docs/shortcuts.md): keyboard shortcuts
- [`docs/decisions.md`](docs/decisions.md): decisions and why
- [`docs/testing.md`](docs/testing.md): how Bava is tested
- [`docs/design.md`](docs/design.md): where the look is kept and how it stays current
- [`docs/release-checklist.md`](docs/release-checklist.md): what a person checks before a release

## Licence

Apache-2.0. See [`LICENSE`](LICENSE) and [`NOTICE`](NOTICE).
