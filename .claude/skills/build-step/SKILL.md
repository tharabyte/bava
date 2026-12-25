---
name: build-step
description: The complete build process for bava. Activate for any implementation work in this repo, large or small.
---

# Build step

bava's build process, self-contained: invoke no other build-discipline skill.
The order of work, and each piece's plan and settled questions, live in the
maintainer's notes outside the repo. Plans are written there, never in the
repo. Never skip a gate.

**Rules:** no behavior code without a failing test first; no fix without the
root cause; no completion claim without fresh verification output; no service
of ours; commit or push only when asked (`CLAUDE.md` 4).

## The loop

1. **Locate the work** from what the user asked and what exists in the tree. If ambiguous, ask.
2. **Read the agreed behaviour** the user gives and the relevant `docs/`. Behaviour that seems wrong: stop and raise it.
3. **Resolve holes** with the user, one question at a time; the answers go in the maintainer's notes, not the repo.
4. **File format:** a change to what bava writes goes into `docs/file-format.md` before the code, with a round-trip test.
5. **UI:** check `.ai/rules/design-system.md` for an existing component, Ark primitive and tokens; new tokens go in `frontend/src/styles/tokens/` first. New or changed UI is drawn first: update the bava Design System and add or change the screens in the bava Mockup canvas (`docs/design.md`), and the user sees them before the plan.
6. **Plan** for the maintainer's notes, never a file in the repo; the user approves it before any code.
7. **Implement** task by task, test first per the table below, running affected tests after each.
8. **Sync artifacts** (checklist below) in the same change.
9. **Gates:** `go vet ./internal/... .`, `go test ./internal/... .`, `npm run check`, `npm run lint`, `npm test`, `npm run build` (bundles the app and its workers as CI does); `npm run browser` when anything drawn or page behavior changes.
10. **Review:** dispatch `spec-reviewer` on the diff; verify each finding, push back on wrong ones.
11. **Report** what shipped, files, test counts, every deviation from the agreed behaviour, and a one-line commit message prefixed by area or kind (`canvas:`, `ci:`, `docs:`). Then stop.

## Commands

| Purpose | Command |
|---|---|
| Go tests | `go test ./internal/... .` (one: `go test ./internal/<pkg> -run <Name>`) |
| Goldens | `go test ./internal/render -run Golden` (`-update` to regenerate) |
| Vet / format | `go vet ./internal/... .` / `gofmt -w .` |
| Svelte types / lint / tests | `npm run check` / `npm run lint` / `npm test` |
| Browser tests (Docker) | `(cd frontend && npm run browser)`, `-- --project=visual` or `integration` |
| Design system files | `(cd frontend && npm run design)`, then publish `designs/out/project/` |
| Accept screenshots | `(cd frontend && npm run browser:update)`, then open every changed image |
| Bindings | `wails3 generate bindings -f '' -clean=true -ts -i` after any bound Go change, comments included |
| Env check | `wails3 doctor` |

Go commands are scoped to `./internal/... .` because `frontend/node_modules` ships a Go package.

## What gets a failing test first

| Work | Approach |
|---|---|
| Pipeline, file I/O, IPC, parsing | Failing Go test from the agreed behaviour first |
| File format | Failing round-trip test first, always |
| Diagram output | Golden fixture; read the SVG by eye before keeping it |
| Bindings, config, build scripts | Implement, then a contract test |
| Components | `check`, `lint`, a visual check, a keyboard pass |
| Anything drawn | Visual check; a new screen or dialog gets a test in `frontend/tests/visual/` |
| Canvas, editor wiring | Tests where logic exists (coordinates, staleness, debounce, selection) |

Name the production change that would make a test fail; if you cannot, it asserts nothing.

## Plan format

For the plan kept outside the repo:

```markdown
# <Name>
**Goal:** one sentence.  **Settled questions:** where they are recorded.
**File format impact:** or "none".  **UI impact:** or "none".
## Constraints    (values copied verbatim from the agreed behaviour)
## Tasks
### Task N: <name>
**Files:** exact paths.  **Behavior:** the agreed behaviour.
- [ ] Failing test: <name>; expected failure: <why>
- [ ] Implement
- [ ] Green: `<exact command>`
## Artifacts
## Out of scope
```

No placeholders or "TBD". Each plan ends with an "As built" section.

## Debugging

Root cause, then pattern (a working equivalent here, every difference listed),
then one testable hypothesis, then a failing test and the fix. After three
failed fixes, stop: the model is wrong. A measurement that agrees with you on
the first try: check the instrument.

## Verification gate

Run the proving command fresh and in full, read the whole output, judge by
exit code (`npm test` can fail with every test passed).

| Claim | Requires |
|---|---|
| Tests pass / types / lint / build | That command's output this session, exit 0 |
| Goldens clean | Golden run, changed SVGs read by eye |
| Bug fixed | The original failing test, now green |
| Component done | Keyboard pass, both themes |
| Visual behavior | `npm run browser` green, every changed screenshot read in both themes; CI end-to-end for anything crossing into Go |
| Spike cleaned up | Diff shown, dependency gone from `package.json`, lockfile and `node_modules` |
| Cross-platform | CI matrix result, never a local build |
| Subagent finished | Its diff, read |

## Artifact checklist

- File format changed: `docs/file-format.md` and a round-trip test
- IPC method added or changed: `docs/ipc.md`
- New component: inventory in `.ai/rules/design-system.md`
- Colour token used by the diagram: the Go theme mapping
- D2, Wails, Svelte or Ark bump: goldens re-run and read; versions below
- New shortcut: `docs/shortcuts.md`
- New user-facing string: `frontend/src/i18n/messages.ts`
- Durable convention: a rule in `.ai/rules/`, registered in `index.md`
- Closed open question: dated row in `docs/decisions.md`
- Gate change: the repo state below

## Red flags

| Thought | Reality |
|---|---|
| "I'll write the tests after" | A test written after proves nothing |
| "The golden changed, regenerate it" | Look at the SVG first |
| "Should pass now" | Run the command |
| "The behaviour is unclear, I'll pick" | Raise it |
| "The canvas as a Svelte component" | The documented performance trap |
| "localStorage for now" | Document state lives in files |
| "A hardcoded colour or z-index" | Tokens and `--z-*` layers only |
| "Ark directly, just this screen" | Wrap it in `components/` |

## Current repo state

What is true now and affects the gates. Update it when a gate's numbers or an
open problem change.

**Not yet for release:** Help ▸ Report Issue is hidden
(`REPORT_ISSUE_ENABLED` in `frontend/src/shell/report-issue.ts`); the
installer art (the DMG icon and background in `build/darwin/`) is still the
Wails template.

**Toolchain:** module `github.com/tharabyte/bava`, `go 1.27.4` in `go.mod`
(CI installs exactly the directive's version); D2 `v0.10.1` (TALA in-library);
Wails `v3.1.0`, `@wailsio/runtime` pinned exactly to `3.1.0`
(a test holds them equal); Node 24 (`.nvmrc`); Ark UI pinned exactly to `5.24.2` (from
5.24.3 the tree fills and focuses its name field a frame after showing it, so
what is typed first joins the old name), Konva `10.11`, Vitest
`5.1.2` (Node by default; a file opts into jsdom; `resolve.conditions:
['browser']` is required);
Playwright `1.65.1`, the browser image's tag held equal to it by a test;
pdfcpu `v0.16.4`, stateless mode. npm installs nothing published in the last
7 days (`frontend/.npmrc`).

**How tests run:** Go, vitest, check, lint and build on the host. Browser
tests only in Docker (`tests/scripts/browser.sh`; OrbStack must be running).
The real app only on CI: `-tags e2e` walks every scenario in `tests/e2e/`
(the workflow's `WALKS`, which `internal/e2e/ci_test.go` holds equal to the
folder) on all three platforms (`walks`), from the packaged Mac `.app` as the
download ships (`app walks`), and again inside the Windows (MSIX) and Linux
(Flatpak) packages and the unshipped Mac sandbox (`store walks`). A `bindings`
job fails when `frontend/bindings` differ from the bound Go. CI runs the browser tests in four parts at once (`browser (n/4)`), joined by `browser report`; a pull request touching only notes skips the test jobs, and `all checks` gives the one result `main` waits for. Jobs share their setup through
`.github/actions/setup`. Never `wails3 dev` locally.

**Gates:** all green on the host (go vet, also `GOOS=windows` and `-tags e2e`;
go test 20 packages, `-race` on the changed ones; 2 golden fixtures; check,
lint, `npm test` 3,695 passed (1 skipped), build); `npm run browser` 688 tests,
388 references in `testdata/visual/`; CI end-to-end green, inside each
package and the Mac sandbox too. `npm run build`'s minifier rejects some CSS the browser
tests accept (WebKit-only selectors).

**Owed at a running window:** `docs/release-checklist.md`, the one list of
what only a person can check. A change that adds such a check adds its line
there, in the same change.

**Open problems:**
- Browser tests see WebKit in a container, not the real webviews.
- The `import` walk on macOS lost its new folder's name (step 5 or 8): launch reopened the last Space, and the walk's own Open Space of it, still loading, cleared the naming. Opening the Space already open now does nothing; green on CI once (run 47647242547), so not yet proven against a rare repeat. A path spelled differently from the Space's root (possible on Windows) still reopens it.
- Picture tests in `canvas.spec.ts` failed about 8 in 120 under load: `saveNow` waited on autosave after a change landed mid-save. Fixed (120 of 120 repeated); green on CI once (run 47647242547).
- Dark dialogs (`dialogs.spec.ts`, a page's PDF export, renaming in Media) and the folded Files section (`space.spec.ts`) each failed once in a full run and passed alone; so did three canvas tests (`canvas.spec.ts`) while other gates ran beside it.
- The agent plug counted a session that never introduced itself (fixed: only introduced agents count) and kept counting a session dropped by a new code until its end was heard (fixed: uncounted at once, told once). If `TestPlugTellsWhenAgentsComeAndGo` fails again, its message names every session; read that first.
- The `agent` walk in the Mac sandbox (`store walks (macos)`) failed once at step 9 and passed on the next run: the connection code never showed after allowing agents, so the plug did not come on in 45 seconds. Not investigated: the failure does not say whether the port was taken or the password safe was slow.

**Traps:**
- Headless WebKit can keep painting a menu's first state; assert rows from the page.
- WebKitGTK and WebView2 draw differently from the Mac's WebKit; a picture or measurement from one does not hold for the others.
- `go build .` drops a `bava` binary in the repo root; build into `bin/`.
- `no-literals.test.ts` reads `#faded` as a hex colour, comments included.
- Svelte snippet names share scope with script variables.
- A bound method the page can cancel must end with no error once cancelled: the Wails runtime reports an error arriving after a cancel as an unhandled rejection, which shows the unexpected-error dialog. Return a result that says so, as export and import do.
- A walk's launch reopens the last Space by itself, so a wait for one of its rows passes before the walk's own Open Space has finished. Wait for something only the step itself brings.
- `saveNow` saves until a save ends with nothing newer: a change landing during a save leaves the page unsaved, and waiting for autosave instead overran polls on a loaded machine.
- `.gitattributes` forces LF so goldens compare across platforms; never relax it.
- Under the 7-day guard, `npm audit fix` can move a package back to an older version when the fixed one is too new; read `npm ls` after it.
- The serializer's state is written only through `write` and `text`: since prosemirror-markdown 1.14 it tracks what came last, and a direct write to `out` breaks every block after it.
