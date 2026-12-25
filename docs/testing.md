# Testing

How bava is checked, where each check runs, and how to run it.

## The four layers

| Layer | Where | Command |
|---|---|---|
| Unit (Go, Vitest) | host and CI | `go test ./internal/... .` and `(cd frontend && npm run check && npm run lint && npm test)` |
| Integration (`frontend/tests/integration/<area>.spec.ts`) | Docker, host and CI | `cd frontend && npm run browser -- --project=integration` |
| Visual regression (`frontend/tests/visual/<area>.spec.ts`) | Docker, host and CI | `cd frontend && npm run browser -- --project=visual` |
| End-to-end (`tests/e2e/<scenario>.json`) | CI only: Linux, macOS, Windows | none locally |

Unit tests run without real layout or styles, so they are blind to drawing.

`sh .tharabyte-factory/check.sh` runs all that can run on one machine, in about
15 minutes; Docker must be running. CI has jobs of its own.

Integration areas: `agent`, `canvas`, `chat`, `components`, `dialogs`,
`document`, `export`, `import`, `palette`, `search`, `settings`, `shell`,
`space`, `start`.

Visual areas: `agent`, `canvas`, `chat`, `components`, `dialogs`, `document`,
`settings`, `shell`, `space`, `start`. The `agent` and `chat` specs keep
their pictures under `ai/`, except the chat spec's AI settings pictures,
under `settings/`.

## Browser tests

- Start Docker first. `npm run browser` runs both
  projects in `tests/docker/browser.Dockerfile` via `tests/scripts/browser.sh`.
- WebKit, with the Go side replaced by a stand-in (`frontend/tests/harness/`)
  over a pretend Space. The repo is mounted read-only, there is no network,
  results land in `frontend/tests/.results/`.
- Helpers come only from `frontend/tests/helpers.ts`; fixtures (scenes, pages,
  the sample Space) from `frontend/tests/fixtures/`.

## Pictures

- References: `testdata/visual/<area>/<screen>--<state>--<theme>.png`, the
  area and name set by `shot()` in `frontend/tests/helpers.ts`, the folder by
  `snapshotPathTemplate` in `frontend/tests/playwright.config.ts`. Both
  themes, compared pixel by pixel (only edge-smoothing noise tolerated).
- `npm run browser:update` accepts a change. Look at every new image first.
- One sheet per family of things, every state side by side
  (`harness/gallery/sheets.ts`). Assert state as data before the picture.
- Pictures show a finished state, set by fixtures or one direct action.
  Hover, focus and press are forced with `data-force` (`harness/force-states.ts`).
- Crop with `shotPane`, `shotDialog`, `shotFloating`, `shotBlock` and
  `shotRegion`; only `start` and `shell`
  picture the whole window. Text selection is hidden (`harness/screenshot.css`).
- A full run lists references no test compared, to be deleted. CI splits the
  run in four parts, one machine each (`--shard`); the `browser report` job
  joins their reports (`tests/merge.config.ts`) and makes that list.

## Goldens

D2 rendering is pinned by golden SVGs in `testdata/golden/`: each `.d2`
source beside its expected `.svg`, light and dark.
`internal/render/golden_test.go` compares them byte for byte, with no
normalising. To accept a change, run
`go test ./internal/render -run Golden -update` and read the diff by eye.

CI runs the goldens as their own step (`golden files`) on Linux, macOS and
Windows, so the same D2 must give the same bytes on every system;
`.gitattributes` keeps `*.svg` at LF line endings for that. A `password safe`
step runs `go test ./internal/secrets -run TestSystemSafe` with
`BAVA_SYSTEM_SAFE=1` against the real Keychain and Credential Manager, which
the ordinary run skips; Linux has a safe only inside Flatpak, which the
store walk covers.

## End-to-end

A build with `-tags e2e` (the driver in `internal/e2e/` and `frontend/src/e2e/`)
runs each scenario on a fresh launch, answering native pickers from the
scenario's `folders`, `files` and `saves`. The `walks` job runs them on each
system; its screenshots are kept as `walks-<os>`, and a failing step takes
one and stops the chain. A failed result also says what had focus, whether
a new page or folder was waiting to be named, in which steps the window
lost and regained focus, and the app's last 40 log lines, so a run that kept nothing else still shows what led up to it. A default build must not contain the driver: the
`release check` job checks the frontend bundle, `release_test.go` (in
`test`) the Go side. The same job also fails if the bundle holds `data-force`,
the browser tests' forced states.

| Scenario | Does |
|---|---|
| `create` | New Space, two pages, a Document with link, maths, code, image, file, online video, table, tag; saved as a template; a shape drawn; saved and read back |
| `reopen` | Reopens it, checks Media, renames a page, searches, exports a zip and PDFs and reads them back |
| `canvas` | Shapes and an attached arrow, move, undo, redo, a D2 diagram and a library icon; saved, reopened by switching pages; a D2 diagram from `/` embedded in the page; reads back shapes, bindings, labels, the icon, the embed and its picture in attachments |
| `export-proof` | System printing to PDF: A4 portrait, Letter landscape, A3 no margins, and a page over 2 MB |
| `import` | Imports the zip `reopen` wrote into a new folder of that Space: pages, their picture address rewritten, a link kept, a template numbered to keep both |
| `agent` | Turns on Allow agents and Allow the AI to edit pages, connects as the user's own agent with the shown address and code, lists, reads and searches; claims a closed page, adds a text through the page worker, releases it, and checks the stored size is what the window measures; the AI pane shows the steps; makes a folder and moves the page into it, then ⌘Z in Files moves it back, each checked on disk |
| `online` | Adds an online model (Other, at the stand-in, with a made-up key), ticking the consent; checks the key, picks the model in the message box, asks a question, sees the reply name its model; then finds the key in no file of bava's settings or chats |
| `chat` | Connects AI settings to a stand-in model app on this computer (never a real model), asks a question in the AI pane, sees the model list the pages as a step and answer, then finds the chat in Chats and reopens it from its file |

| Step | Takes |
|---|---|
| `click`, `menu`, `gone` | `target` (a selector; a menu command id for `menu`) |
| `wait` | `target`, optional `text`, `timeoutMs` |
| `type`, `key`, `paste` | `text`; `key` takes `modifiers` (`shift`, `alt`, `mod`) |
| `drag` | `target`, `from`, `to` as `[x, y]`, `modifiers` |
| `pause` | `timeoutMs` |
| `shot` | `name` |
| `file` | `target` (path in the scratch folder), `text` it must hold |
| `zip` | `target`, `text`: `holds=` and `lacks=`, items apart by `;` |
| `pdffile` | `target`, `text`: `min=` sheets, `first=` / `last=` size in mm, `clear` (no white sheet laid over the pages), `numbered` (each page numbered from 1); optional `timeoutMs` |
| `pdf` | `target`, `name` as `paper/orientation/margins[/heavy]`, `text` as `pages=2 size=210x297` |
| `agent` | `target` (a tool), `name` (its arguments as JSON; `${VERSION}` is the last version read), `text` its answer must hold; every agent step of a walk shares one connection, so a claim lasts until released |
| `model` | `target` (the address field), optional `text` (a path after the address): starts the stand-in model app the walk talks to and types its address in |
| `nokey` | `text` (a key): no file in bava's settings or chats folders holds it |
| `measure` | `target` (a page in the scratch folder), `name` (a text element's id): its stored size equals what the window measures |

The Mac download ships as an `.app` without a sandbox. The
`app walks (macos)` job walks that shape: it packs the end-to-end build with
`wails3 package` and `EXTRA_TAGS=e2e`, signs it ad hoc without entitlements,
and runs the same walks from `bin/bava.app`. What it leaves is kept as
`app-walks-macos`.

The `store walks (macos)` job walks the Mac sandbox, which is not shipped;
it is kept so a sandboxed build still works. It packs the end-to-end build
as an `.app`, signs it ad hoc with `build/darwin/entitlements.sandbox.plist`
and runs the same walks with `BAVA_E2E_SANDBOX=1`: the build lays each walk
out in its own container (its scenarios and fixtures are built in) and
leaves its result there. Screenshots the sandbox refuses are skipped, not
failures.

The `store walks (windows)` job packs
the end-to-end build as an MSIX (`build/windows/msix/app_manifest.xml`),
signs it with a certificate it makes, installs it and starts it through
Windows. A package starts without the shell's environment, so each walk is
named in `~/.bava-e2e` and lays itself out in the home.

The `store walks (linux)` job packs the end-to-end
build with a test-only manifest (`tests/flatpak/bava-ci.yml`, ID
`com.tharabyte.bava.Devel`, never submitted), installs it and runs the walks
with `flatpak run`; each lays itself out in the app's own folder,
`~/.var/app/com.tharabyte.bava.Devel`.

What each store walk leaves (results, screenshots, logs) is kept as
`store-walks-<os>`; the browser tests' results, on a failure, as
`browser-<part>`, and the joined report as `browser-report`.
`main` waits for one job, `all checks`, which passes when every other job did.
In a pull request of notes alone (`docs/` but `docs/shortcuts.md`, `.claude/`,
`.tharabyte-factory/`, the issue templates, `README.md`, `CLAUDE.md`) the test
jobs are skipped and it passes at once; merged, it starts no run on `main`.
Every job's setup but the browser parts' (which run in their container) is
`.github/actions/setup`: Linux packages, Go, Node, `npm ci`, the `wails3`
CLI at the version `go.mod` pins, each job asking for what it needs.

## Rules for every test

- **One behaviour per test**, named as a sentence. Know which code change would fail it.
- **No fixed sleeps.** Wait for a signal or use fake time. Only exception: `personPace` in browser tests, where no signal exists.
- **No shared state.** The shared teardown (`frontend/src/test-setup.ts`, `t.Cleanup`) cleans up.
- **Retries only for a named cause**, commented, giving up within five seconds.
- **Go:** `x_test.go` in package `x_test`, or `x` when the test needs unexported code; `Test<Subject><Behaviour>`, helpers from `internal/testutil`. Every result type the frontend reads pins its JSON keys.
- **Frontend:** `x.test.ts` beside the module (`x-component.test.ts` when a component shares a module's name), Node unless `// @vitest-environment jsdom`. Mount with `src/test/render.ts`, the page editor with `src/docs/test-editor.ts`. Look belongs to visual tests.

## Trying a build, and what needs a person

Each CI run keeps `bava-macos-<commit>`, `bava-windows-<commit>` and
`bava-linux-<commit>` under Artifacts for 14 days. They are unsigned: on macOS
use System Settings, Privacy & Security, Open Anyway (or
`xattr -dr com.apple.quarantine bava.app`).

Checked only at a running window: native menus and accelerators (scenarios
send commands instead), native pickers, ⌘ shortcuts, scrolling, trackpad
gestures, and the feel of a new tool or dialog.
