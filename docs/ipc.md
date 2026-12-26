# IPC

The Go services the frontend calls, registered in `main.go`: `RenderService`,
`FileService`, `SpaceService`, `ExportService`, `IconService`,
`MenuService`, `LogService`, `QuitService`, `AgentService`, `ModelService`
and `ChatService`. The generated bindings are committed in
`frontend/bindings/github.com/tharabyte/bava/internal/app/`: after any change
to a bound Go method or type, regenerate them with
`wails3 generate bindings -f '' -clean=true -ts -i` and keep the result. CI
regenerates them and fails when they differ from what is committed. Argument
names below are the bindings'. Keep the surface small: every method must
survive a Wails upgrade.

**Errors are data** throughout: a problem the user can act on (missing file,
permission, malformed block, bad D2) comes back in the result's `error`. A
returned Go `error` means the request itself was malformed. Cancelling a
dialog returns an empty path, not an error.

**Every path the user picks or drops is remembered until bava quits**
(`internal/access`). A file card's file outside the opened folders is read or
opened only when it, or a folder holding it, was chosen this way: its card
says `outside` until then, and opening it asks with the system's dialog. An
import refuses a source that was not chosen, and `attach` refuses (`outside`) a
file that was neither chosen nor agreed to. For `attach`, a file is in a chosen
folder only when it really is there: a link in that folder leading out of it is
refused, while a link the user picked itself is a choice of what it leads to.
Nothing is written, so a new launch starts with nothing chosen.
`ChatService.Pick` keeps its picks in a list of its own.

**A picture from outside an import is copied in only once the user agrees.**
An imported page can show a picture or video that did not come in with it: one
elsewhere on the disk, beside a page picked on its own, or behind a link. Once
the pages are in, the frontend first writes every address that needs no answer
(`relink`), so quitting later leaves those working. It then asks
`ImportOutside` which of these files are there, shows the user those outside
what was picked, by where they really are, in one question for them all, and
passes a yes to `AgreeOutside`. `attach` then takes exactly those files:
nothing beside them, and they do not count as chosen for a file card or an
import. A second `relink`, from the pages as they read by then, writes the
addresses that lead to them. On a no nothing is copied and those addresses stay
as written.

**Long tasks are stopped by name.** `Import`, `ExportZip` and `SpacePDF`
take a `run`, a random name the frontend gives the task, so it stays unique
when the page reloads while Go runs on;
`SpaceService.Cancel(run)` stops it. The call itself still answers, once
nothing it began is left behind, with `code` `cancelled`; one that finished
first answers as done. The runtime's own cancel is never used: it rejects
the promise at once and drops Go's answer, so the page could not learn how
the task really ended.

## RenderService

```go
func (s *RenderService) Render(ctx context.Context, source string, opts render.Options) (render.Result, error)
```

Serves D2 diagram only: a preview SVG and the `layout` the frontend
converts into shapes and arrows (`frontend/src/canvas/import/convert.ts`). The
D2 source is not kept, and the canvas never round-trips through Go.

`ctx` is the call's own and hidden from the page. A render has no time limit;
the page cancels the call (the promise's `cancel()`) when a newer edit
replaces it or the D2 diagram editor closes, and the render stops. The call
then ends with an empty result and no error: the runtime reports an error that
arrives after a cancel as an unhandled rejection, which would show the
unexpected-error dialog.

| Request | Type | Meaning |
|---|---|---|
| `source` | string | D2 source |
| `opts.engine` | string | `tala` (default when empty), `dagre`, `elk`; anything else is a returned error |
| `opts.direction` | string | `down`, `right`, `up`, `left`, or empty. Appended as a top-level `direction` only when the source sets none. TALA ignores it, so the UI hides it there. Unknown is a returned error |
| `opts.theme` | object, optional | Diagram colours. Absent renders D2's defaults (what the goldens expect). The frontend never sends it |

```ts
type Result = {
  svg: string;                      // no XML declaration; empty on failure
  errors: Diagnostic[] | null;      // compile diagnostics
  layout: Layout;                   // geometry to build shapes from; empty on failure
};
type Diagnostic = { message: string; from: number; to: number; line: number };
```

- **Compile errors** return a successful call with `errors` set and `svg`
  empty. `from`/`to` are **UTF-16 code units** (`UTF16Pos`), never bytes;
  `line` is **1-indexed**.
- **`layout`**: each shape's `id`, `type`, `parent`, position, size and
  label (`markdown` set when it is markdown as written), a `sql_table`'s or `class`'s `rows` as bava writes them ("id int
  pk", "+ save(): bool"), and its `icon` as written (a name or an address,
  never fetched: the canvas looks it up by name among its own icons); each
  connection's `id`, `src`, `dst`, arrowheads, label, `route`, and
  `srcColumn` and `dstColumn`, the `sql_table` columns it joins by index
  when it joins columns rather than whole tables. No colours,
  opacity, dashes, tooltips or links: inserted diagrams take bava's style. `parent` comes from the dotted absolute id resolved against existing
  ids, so a dot in a label cannot invent a container. SVG and layout come from
  one compile and never disagree.
- **Fixed options:** `NoXMLTag` and `OmitVersion` (D2's stamped version is
  wrong) set, `Salt` unset.
- **Client** (`frontend/src/ipc/render.svelte.ts`): 250ms debounce; requests
  carry an incrementing id and stale responses are dropped.

## FileService

Reads and writes files; parsing is `internal/format`'s.

| Method | Returns |
|---|---|
| `Open(path)` | `OpenResult`: path, source (the prose: the file without its canvas block), scene, stamp, error, canvasError. `error` is set only when the file could not be opened. A malformed canvas block sets `canvasError` instead and still returns the prose; the page opens read-only, as saving would replace that block. Allows the page's folder for `/bava-file/` |
| `Save(path, source, scene)` | `SaveResult`: path, new stamp, error |
| `ChangedOnDisk(path, stamp)` | bool |
| `ChooseFileToOpen()` | `DialogResult`: a path, empty when cancelled |
| `ChooseFileToSave(suggestedName)` | `DialogResult`: as above |
| `Settings()` | `config.Settings`, defaults when unreadable. `arrowBinding` and `midpointSnap` default on (absent reads as on), `objectSnap` off |
| `SaveSettings(settings)` | error string, empty on success |
| `ChooseMedia(kind)` | `PathsResult`: images (`image`), videos (`video`), any files (`file`), or pages and zips to import (`import`) from the native dialog, several at once; none when cancelled |
| `FileDetails(root, rel)` | `FileDetailsResult`: whether a file in an opened folder exists, its size and date modified (for a file card). A file outside (`../…` or a full path) reads only once the user chose it; until then `outside` is true and nothing is read |
| `OpenFile(root, rel)` | error string, empty on success: opens the file in its own app; a program, script or folder is revealed in its folder instead, so a click never runs code. A file outside the opened folder, not chosen yet, is asked for once through the system's dialog at its place; cancelling opens nothing |
| `ClipboardImage()` | the clipboard image as base64 PNG, empty when none (the webview pastes text only) |

- **A scene crosses whole.** `format.Scene` and `format.Element` do their own
  JSON, so unknown keys survive the round trip; Wails therefore types `Scene`
  as `any`, and `canvas/scene.ts` describes it.
- **`stamp`** is size plus modification time. The time, in nanoseconds,
  crosses as a decimal string (`modifiedUnixNano: "1790444150393195667"`):
  as a JSON number JavaScript would round it.

### `progress` (Go to frontend)

How far a long task has got: `{ task, done, total }`, `task` naming it
(`import`, `zip`). Sent after each item, so the last says `done` equals
`total`. Several tasks never run at once from one window.

### `space:fileSetAside` (Go to frontend)

A Space's `space.json` could not be read, so the write that needed it kept it
aside and started afresh: `{ root, name }`, the Space and the copy's name in
its `.bava`. The window showing that Space says so in its status bar.

### `files:dropped` (Go to frontend)

Files dragged onto an element marked `data-file-drop-target` (the Document, the canvas):
`{ paths, x, y }`, the point in CSS pixels from the page's top left. The window
sets `EnableFileDrop`.

## Asset server

Images and videos load from the app's asset server, not a binding:
`GET /bava-file/?root=<folder>&path=<relative>`, an `AssetOptions.Middleware`
before the embedded frontend. Range requests are answered. Anything not
meeting all of these is a 404:

- `root` is absolute and was opened this session (`SpaceService.Open` or
  `Create`, or a page's folder via `FileService.Open`); kept in memory only.
- `path` is relative, `/`-separated, has no `\` or `:`, stays inside `root`,
  passes through no link, and is opened through `os.OpenRoot`.
- No hidden part, except `.bava/attachments/<file>`.
- Extension is an image (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`, `.ico`) or
  a video (`.mp4`, `.webm`, `.mov`), served with that type.

Every response carries `X-Content-Type-Options: nosniff` and a sandboxing
`Content-Security-Policy`, so an SVG is only ever an image.

## SpaceService

A Space on disk (`docs/file-format.md`, "Spaces"), changed through one
`Apply` method. Every change is a real file operation in `internal/space`.

| Method | Returns |
|---|---|
| `Create(parent, name)` | `SpaceInfo`: makes folder `name` in absolute `parent` and opens it; a taken or invalid name is refused with a `code` |
| `Open(dir)` | `SpaceInfo`: root, name (the folder's), page width; creates `.bava/space.json` when missing |
| `List(root, folder)` | `SpaceList`: one folder's pages (`.md`) and folders in the Space's order; never hidden entries, `.d2` files or `.bava` |
| `Templates(root)` | `TemplateList`: each `group`, `name`, `path` (from the root); groups by name, each group's by name, then ungrouped |
| `SaveTemplate(root, group, name, source, scene, replace)` | `OpResult`: the template's `path`, written as a page; a taken name is `exists` unless `replace` |
| `CreatePageFrom(root, folder, name, source, scene)` | `OpResult`: the new page's `path` |
| `Attachments(root)` | `AttachmentList`: each file in `.bava/attachments` (no folders, links or hidden files) with size and date modified |
| `FetchCard(root, address)` | `CardDetails`: a web page's title, description, and icon and picture saved as attachments (their names; none outside a Space). Only on the user's paste or Refresh details. At most 8 s, 5 redirects, 1 MB of page, 2 MB per picture; no cookies; `User-Agent: bava` |
| `Apply(root, op)` | `OpResult`: new path, Trash item id, renamed Space root, or attachment name (below) |
| `Index(root, withText)` | `SpaceIndex`: every page (path, name without `.md`, and with `withText` its text, or `unreadable` set, meaning its links are unknown) in tree order; `folders`, every folder by path, sorted, an empty one too (what Import's Into and Export Space's What offer); never hidden entries or `.bava`. The frontend reads links from the text |
| `Search(root, query, open)` | `SpaceSearch`: `hits` and `more` (over 50 found). Each hit: `kind`, `path`, `name`, `folder`, `count`, `best` (`where`: `name`, `document` or `canvas`; `text`, about 80 characters around the match; `word`; `occurrence`, earlier matches of the word in the Document; `element`, the canvas element id). Every query word must start a word (case ignored) in the name, Document or Canvas. Names first, then count, then tree order. Pages and folders only. `open` (`path`, `source`, `scene`) is searched instead of its file. Writes nothing |
| `ZipPlan(root, scope)` | `ZipPlanResult`: `files` (`path` in the zip, `size`), sorted by path. `scope`: `kind` (`space`, `folder`, `page`), `path`, `attachments` (names the pages use). A Space's zip is every file with `.bava` minus its Trash; a folder's or page's keeps its place with only the named attachments. Hidden files and links never followed |
| `ExportZip(root, run, scope, out)` | `Problem`: writes that zip to `out` via a temporary file renamed into place, sending `progress` (`task: "zip"`). `Cancel(run)` leaves nothing at `out`, `code` `cancelled` |
| `ImportPlan(root, sources, into)` | `ImportPlanResult`: `plan` (`into`; `origins`, each pick's `path` and the `root` its entries' `from` start in, `""` for a zip; `entries`, each `kind` (`page`, `folder`, `file`, `template`), `origin`, `from`, `entry` (its path in a zip), `to` (a path in the Space, a file's name for the attachments, a template's path under the templates folder) and `size`; `renames` (`from`, `to`) for what is numbered to keep both, names inside what comes in that differ only in case included; `skipped`, what stays behind because a Space cannot hold its name, by its path in its pick, a folder once (never what is hidden or a link); `pages`, `files`, `templates`, `bytes`). `sources`: pages, folders or zips the user picked, refused (`outside`) if not; anything else is `notImport`. A folder comes in whole, pages land in `into`, a zip keeps its folders; hidden files, links (a linked `.bava` or its folders too) and names a Space cannot hold as they are (one it would trim) stay behind, while a page or folder picked by such a name lands under the name the Space holds; a zip's file at its top goes to the attachments; a Space's or bava zip's attachments and templates come, never its settings or Trash. Writes nothing |
| `Import(root, run, sources, into)` | `ImportResult`: `result` (`plan` as carried out, `pages` written with their `path`, `origin` and `from`, `attached` mapping `"<origin>:<from>"` to the attachment each file became). Planned afresh, so a name taken since is numbered, never overwritten. Pages byte for byte; identical bytes reuse an attachment. Sends `progress` (`task: "import"`). `Cancel(run)` removes what it made, folders it made included, and the result's `code` is `cancelled` |
| `ImportOutside(sources, paths)` | `[]OutsideFile`: which of `paths` (whole paths imported pages show that the import of `sources` did not bring) are there, each with its `path` as asked, `file`, where it really is with links followed, and `picked` when that is in one of `sources`, so nothing has to be asked. Only pictures and videos, never in a hidden folder, both judged by `file`; the rest are left out. Copies nothing |
| `AgreeOutside(files)` | nothing: the user agreed to have these copied in, each a `file` that `ImportOutside` gave; until bava quits, `attach` takes them. Anything `ImportOutside` would leave out, or a link, is ignored |
| `Cancel(run)` | nothing: stops the `Import`, `ExportZip` or `SpacePDF` named `run`, now or as it starts; that call answers `cancelled` |
| `Trash(root)` | `TrashList`: items (`id`, `path`, `kind`, `deletedAt`, `size`) and total size |
| `ChooseFolder(title, near)` | `DialogResult`: native folder picker (can make a folder), opening at `near` or the nearest folder above it still there; empty when cancelled |
| `Reachable(paths)` | `[]bool`: whether each path is there now; it grants nothing |
| `Forget(path)` | nothing: takes back the folder grant for `path` as the user removes it from the recent list, until it is picked again. Nothing to forget is not a failure |
| `Reveal(root, path)` | `Problem` (`error`, `code`), empty on success: the Space folder, or an item selected in it (an attachment as `.bava/attachments/<name>`; other hidden paths refused); `revealUnavailable` with no file manager |

`Apply` operations (`op.kind`, with its fields):

| Kind | Fields and effect |
|---|---|
| `createPage`, `createFolder`, `rename`, `duplicate`, `trash`, `restore`, `deleteForever`, `emptyTrash`, `renameSpace`, `setPageWidth` | as named: `createPage` and `createFolder` take `folder` and `name`; `rename` takes `path` and `name`; `duplicate` and `trash` take `path`; `restore` and `deleteForever` take the Trash item's `id`; `renameSpace` takes `name`; `setPageWidth` takes `width`; `emptyTrash` takes nothing |
| `move` | `path` moved into `folder` at `index` (-1 for the end) |
| `relink` | `edits`: each page's `path`, `before`, `after`; a page is written only if it still reads as `before`; `missed` lists the rest |
| `attach`, `attachData` | `source` (any file, by its whole path; a relative one is refused, and one the user neither chose nor agreed to is `outside`) copied into `.bava/attachments`, or `data` (base64) saved as `name` or `Pasted image <date> <time>.png` |
| `renameAttachment`, `trashAttachment` | `attachment` renamed to `name` (extension kept), or to the Trash (back with `restore`) |
| `savePicture` | a canvas embed's picture, `data` in base64: saved under `name`, numbered when taken, never sharing a file with the same bytes; with `replace`, written to `name` itself (made if gone, untouched if identical). Returns the name used |
| `deleteSpaceData` | deletes `.bava` for good (Trash included); pages in the Space's folders kept; a `.bava` that is a link is `throughLink` |
| `renameTemplate`, `moveTemplate`, `duplicateTemplate`, `deleteTemplate` | `path`: renamed to `name` in its group; moved to group `folder` ("" for none); copied beside itself, numbered; deleted for good. An emptied group goes |

`attach`, `attachData` and `renameAttachment` return the attachment's `name`:
numbered when taken by a different file, or the existing identical file's. A
template name taken in its group is `exists`.

- **Root** must be absolute and hold `.bava/`. **Paths** are relative,
  `/`-separated; absolute, outside, hidden or through a link is refused.
  Nothing is overwritten (a case-only rename is allowed).
- **Codes** (`internal/space/errors.go`, worded by the frontend as
  `space.error.*`): `exists`, `nameEmpty`, `nameSlash`, `nameDot`,
  `nameReserved`, `intoItself`, `notFolder`, `onlyPage`, `outside`,
  `throughLink`, `notSpace`, `changed`, `notAttachment`, `notPage`,
  `notImport`, plus `revealUnavailable` from `Reveal` and `cancelled` from a
  stopped task (`internal/app/import.go`). Other failures have an empty `code` and
  `error` is shown as is.

## ExportService

Writes exports the frontend drew (`frontend/src/canvas/export/`,
`internal/export`). Separate from `FileService`: an export never touches the
open file, its stamp or history.

| Method | Returns |
|---|---|
| `Save(path, contentsBase64)` | error string, empty on success. Base64 because the JSON bridge would send bytes as a number array. Written through `store.Save` (temp file renamed into place); a missing folder is an error |
| `PagePDF(root, req, out)` | `Problem`: prints a page to a PDF at `out`. Codes: `notOpened` (folder not opened this session), `unavailable` (no printing here), `setup` (paper or margins unprintable), `nothing` (neither Document nor Canvas), `failed` (`error` says how) |
| `SpacePDF(root, run, req, out)` | `SpacePDFResult` (`error`, `code`, `page`): a folder or the Space as one PDF, contents first. `PagePDF`'s codes, plus `page` when a page failed (`page` names it; nothing written). `SpaceService.Cancel(run)` stops it between pages and writes nothing, `code` `cancelled` |

- **Page request:** `setup` (`internal/pdfprint` page setup); `document` (the
  page's HTML, styles, `widthPx`, 0 for full width); `canvas` (SVG, `width`,
  `height`); `dark` with `paper`; `numbers` with `ink`. Go embeds the bundled
  fonts and the pictures (opened folders, images only) in one file under a
  policy that loads nothing else, and the system webview prints it. The Canvas
  gets its own sheet, landscape when wider than tall, scaled to fit. Dark fill
  and page numbers are applied after printing with pdfcpu; parts are joined
  and written like a save.
- **Space or folder request:** `title`; `entries` in Files tree order, each a
  folder (`folder`, `depth`, `title`) or a page (`path`, `document` with HTML
  and `widthPx`, `canvas`); `css` once for all pages; `setup`, `dark`,
  `paper`, `text`, `ink`, `numbers`. Pages print as above, then the contents
  (title, folders as headings, each page's starting sheet, reprinted if its
  length shifts them). Numbering starts at the contents; bookmarks nest pages
  under folders.

## IconService

The custom icon library (`internal/icons`): SVG files in bava's config folder
(`<config>/bava/icons/`), shared by every Space, named by file; `<name>.dark.svg`
is `<name>`'s dark copy. Every SVG is cleaned as it is added and again as it
is read, so a file dropped in the folder by hand is held to the same rules:
only drawing elements and drawing attributes are kept (an allow-list of each);
a title or description keeps its words only; a stylesheet is never written,
its plain class rules moved onto the elements they style; a value with an
escape or `@`, or calling anything but colours, transforms and `url(#id)`,
goes; a reference is to the file itself or a picture carried as data; the
root keeps no way to draw past its box. It is sized by its viewBox, and a
file whose class rules would make it more than four times its size, or
nested more than 256 deep, is refused.

| Method | Returns |
|---|---|
| `List()` | `IconsResult` (`icons`, `error`): each icon's `name`, cleaned `svg` and `darkSvg`, by name. A file that is not a whole SVG, and a dark copy with no icon, are left out. Text, not bytes: an icon is a small drawing. The whole library is sent each time it is read (opening Custom, after a change), so a library of icons carrying large embedded pictures costs that much each time; each file is at most 1 MB |
| `Add()` | `AddResult` (`added`, `problems`, `error`): asks for SVG files and copies them in, cleaned; a name taken gets a number; a dark copy goes with its icon or to one already there without one. `problems` says, a line each, what could not be added (not an SVG, larger than 1 MB, a dark copy with nowhere to go). Cancelled: all empty |
| `Rename(from, to)` | `Problem`: the icon and its dark copy renamed. Codes: `notFound`, `unavailable` (no library folder), `refused` (a name taken, empty, starting with a dot, ending in `.dark`, or holding a character a file name cannot) |
| `Delete(name)` | `Problem`: the icon and its dark copy moved to the library's `.trash/`, under a free name. Codes `notFound`, `unavailable`, `refused` |
| `ShowFolder()` | `Problem`: the library's folder, made if new, in the file manager. Codes `unavailable` (the folder cannot be found or made), `revealUnavailable` |

## MenuService

The native menu is declared in `internal/app/menu/spec.json` and built in Go
(`app.InstallMenu`, called after `application.New`, not bound). An item's
`when` names the menu states it needs to run, all of them (`hasSelection`,
`hasSpace`, `hasDocument`, `showsCanvas`, `canPasteStyles`, `hasLocked`): Go
enables it from the state the page sends with `SetState`, and the command
palette leaves out what cannot run, from the same state.

### `menu:command` (Go to frontend)

Every click on a dispatchable item emits `{ "id": "file.save" }` or
`{ "id": "file.openRecent", "arg": "/path/to/notes.md" }`.
`frontend/src/shell/commands.ts` maps ids to actions; a test fails on an id
without a handler or the reverse. Unknown ids are ignored.

- Native roles (Hide, Quit, Close Window, Minimise, Zoom, Full Screen) never
  emit. Cut, Copy and Paste are commands using the Wails clipboard API (the
  Windows roles never reach the canvas). Items with a punctuation `shortcut`
  emit only on click; the page handles the key with the same id.

### `SetState(state)` (frontend to Go)

| Field | Menu effect |
|---|---|
| `viewMode` | Document / Both / Canvas radio |
| `showsFiles`, `showsAI` | pane checkboxes |
| `theme` | Appearance radio |
| `tool` | Tools radio |
| `hasSelection` | enables Group, Ungroup, Arrange, Flip, Duplicate, Align, Distribute, Copy Styles, Copy as, Export Selection, Lock and Zoom to Selection |
| `canPasteStyles` | with `hasSelection`, enables Paste Styles |
| `hasLocked` | enables Unlock All |
| `hasDocument` | enables File ▸ Export ▸ Canvas |
| `showsCanvas` | with `hasDocument`, enables the Canvas insert items: Diagram ▸ D2 Diagram, SQL Table and UML Class, Picture and Icon |
| `hasSpace` | enables New Folder, Trash, Space Settings and Import |
| `objectSnap` | ticks Canvas ▸ Snap to Objects |
| `recents` | rebuilds Open Recent; empty shows a disabled placeholder |

Which items each state enables is the `when` of each item in `spec.json`; this table follows it.

Checks and enablement are set on the items directly; the menu is rebuilt
(`Menu.Update`, main thread) only when `recents` changes. Calling it before
the menu is installed does nothing.

## LogService

The frontend's way into bava's own log. Nothing leaves the machine.

| Method | Returns |
|---|---|
| `Report(entry)` | nothing. `entry` is `{level, kind, stack, source}`, **never the message** (it can quote input). Kind capped at 200 characters, stack at 8,000. At most 20 per 10 seconds; the dropped count is noted on the next report |
| `Build()` | `{version, os}`: which bava this is and what it runs on, for About and a reported issue |
| `Diagnostics(userAgent)` | text to copy: build, OS, webview, whether the last session ended unexpectedly, last 200 log lines, redacted |
| `OpenLogsFolder()` | error message, empty on success |
| `TakeNotices()` | pending notices, once: `{kind: "unexpectedExit" \| "webviewReloaded", session}` |
| `SetVerbose(on)` | error message, empty on success; sets the live level and saves `verboseLogging` |

### `app:error` (Go to frontend)

Emitted when Go recovers a panic in a bound method, a Wails goroutine, or one
started with `app.Go`. Carries `{id}` (finds the stack in the log), never the
stack or content. A panic inside Wails' `InvokeSync`, or in its window-event
and event hooks, ends the process instead; the next launch reports the
unexpected exit.

## QuitService

Keeps quitting and closing the window from losing unsaved work. Go never
waits on the page: with work unsaved, the quit gate (`ShouldQuit`: the menu,
⌘Q, the Dock, logging out) and a hook on the window closing refuse, and
`app:quit` asks the page to settle. Quitting or closing again while the page
is asked goes ahead, so a page that cannot answer never keeps bava open. On
Windows closing the last window ends the app without the quit gate, so the
hook is the gate there.

| Method | Returns |
|---|---|
| `SetUnsaved(unsaved)` | nothing. The page calls it whenever its unsaved state changes |
| `Quit()` | nothing. Ends bava; from here on both gates let everything through |
| `Stay()` | nothing. The page settled and bava stays open (Cancel, or a save that failed); the next quit asks again |

### `app:quit` (Go to frontend)

No data. The page settles unsaved work: with autosave on and a page that has
a file, it saves without asking; otherwise, or when that save fails, it asks
Save, Discard or Cancel. Then it calls `Quit()`, or `Stay()` on Cancel or a
failed save. Another question asked meanwhile (Open, say) cancels this one.
The CI walks quit through `e2e.QuitAfter`, past both gates.

## AgentService

The page's side of the agent plug: an MCP server on `127.0.0.1` (`internal/agent`), on loopback only, behind the connection code, while AI settings allow agents. Nothing reaches beyond this computer.

| Method | Returns |
|---|---|
| `Configure(allowAgents, port, allowEdits, idleMinutes)` | `{on, address, code, codeKept, oldCodeStays, connected, editing, problem}`; the page calls it at launch and on each change to AI settings. `idleMinutes` (0: never) closes an agent session that makes no call for that long; a new port or idle time re-opens the plug, and the agents connected connect again on their next call. `problem` is `portInUse` (another program holds the port), `start` (it could not be opened otherwise) or empty; a safe that cannot be read gives a code for this run only (`codeKept` false). Edits off release every claim; agents off, the agent's |
| `NewCode()` | the status, with a fresh connection code kept in the password safe; agents using the old one are dropped. `oldCodeStays` when the safe did not take it: the new code lasts until bava quits, and the one in the safe works again after that |
| `Answer(id, result, failure)` | nothing: the page's answer to `agent:ask`, `result` as JSON or `failure` saying why; a late answer is dropped |
| `StopClaim(page)` | nothing: the user's Stop; the changes made stay, the page refuses more this round |

The connection code is a credential: it crosses this binding only to be shown and copied, and is never logged.

### `agent:ask` (Go to frontend)

`{id, kind, args}`: what only the page knows, answered with `Answer(id, …)` within 10 s, else the tool fails. A closed window fails every question in flight at once. An `organise` with `op` `skipped` is a notice, not a question: Go sends it without waiting (its id starts `tell-`) and drops whatever the page answers.

| Kind | Args | Answer |
|---|---|---|
| `space` | none | `{root, open: {path, source, scene}}` (the page as on screen), or null with no Space |
| `pageText` | `{path, file}` | `{text}`: the page as the AI reads it, with its version, block numbers and element ids. `file` (`{source, scene}`, read by Go) is sent for a page not on screen, which the page worker reads |
| `selection` | none | `{text}`: the selected elements or words |
| `icons` | `{query}` | `{names}`: icon names as a canvas stores them |
| `claim` | `{path, file}` | `{locked}`: the open page waits for a pause in typing, is held, then saved; a closed page's lock is read from `file` |
| `apply` | `{path, edit, file, holder}` | `{text, report: {applied, refused}, stale?, locked?, unheld?, file?}`: the AI's changes, in the open page's editor and scene, or for a page not on screen in the page worker, whose new `file` Go saves only if the page still reads as it did; `unheld` when the window has not heard the page is held, and Go, which knows whether the user stopped the AI, says why |
| `organise` | `{op, path, name, folder, holder}` | `{path, repaired, skipped, missing, locked}`: `op` is `folder`, `rename`, `move` or `trash`, done with the Files tree's own code and its link repair, or `skipped`: a page Go refused (`name` is `held`, another AI edits it, or `stopped`, the user stopped it), only listed in the summary. `path` is where it is now, `repaired` the links repaired, `skipped` the pages whose link could not be, `missing` the pages whose link now leads nowhere (Trash). `locked` when the page, or a page in the folder, is locked; nothing was done. Go has already refused a path outside the Space, hidden or missing, and one another holder edits |

### `agent:claims`, `agent:status`, `agent:step` (Go to frontend)

`agent:claims` carries `[{page, holder}]` after each change, sent one at a time so the last the window hears is the list as it stands: each page is read-only in the window, marked in the tree, listed in the AI pane. `holder` is `agent`, or `chat:<id>` for a chat's reply; a change's summary counts toward its holder's. `agent:status` carries the status when an agent connects or goes, in turn the same way; `connected` counts only agents that have introduced themselves, never a session still half open. `agent:step` carries `{id, tool, state, subject}` as each tool call starts and ends (`running`, `done`, `failed`, `unavailable`).

## ModelService

The models AI settings set up: a model app on this computer, and online services with the user's keys. It calls an address the user left in AI settings, and only when asked: on Connect, on choosing a model, and on Check key. It never looks for an app by itself and never calls another address. With the chat, this is how bava reaches a model, on an address the user chose. An online model's key goes only to its own address, never follows a redirect, and is never read from the environment.

| Method | Returns |
|---|---|
| `Connect(kind, address)` | `{models, problem}`: the models the app offers (`GET <address>/v1/models`), or why nothing answered. `Connect`, `Read` and `CheckKey` each wait at most `modelWaitSeconds` from AI settings |
| `Services()` | the online services AI settings offer, `[{id, name, address, format}]`: OpenAI, Anthropic, Google, OpenRouter, Mistral, xAI, DeepSeek, Other; `format` is `common` or `anthropic` |
| `CheckKey(service, address, key, agreed)` | `{models, rooms, problem, cause}`: the models the key can use and each room where the service says, or a code (`badKey`, `quota`, `rateLimit`, `unreachable`, `modelGone`) and the cause with the key taken out. Sends the key and nothing else, to that address only; `noConsent`, sending nothing, unless consent was given or `agreed` (the box ticked in the form now) |
| `CheckSavedKey(id)` | `CheckKey`'s answer for a model already added, with the key the password safe keeps for it, so editing the model never shows the key to the window; `noConsent` before the user agreed, `noKey` when the model or its key is gone, `keysLocked` when the safe stayed locked, `keysAway` when it did not answer |
| `AddOnline(m, key)` | `{id, kept, problem}`: the key kept in the password safe as `online:<id>` (`kept` false where there is none, or it stayed locked: the key lasts until bava quits); `noConsent` before the user agreed, `keysAway` when the safe did not answer: the model is not added. The window then saves the model, without its key |
| `RemoveOnline(id)` | why the password safe kept the model's key (`keysLocked` when it stayed locked, `keysAway` when it did not answer), or empty once it is deleted. `keyMayStay`: the safe could not be reached and may hold it; the model goes all the same, and the user is told |
| `Withdraw()` | why the password safe kept a key, as `RemoveOnline` says it, or empty once every online model's key is deleted; only then, or with `keyMayStay`, does the window clear the models and the consent. It stops at the first key the safe keeps, so the user is asked to unlock it once |
| `Read(kind, address, name)` | `{room, roomTold, sees}`: the room the app runs the model `name` with and whether it sees pictures (`yes`, `no`, `unknown`), where the app says (Ollama `/api/ps` and `/api/show`, LM Studio `/api/v0/models`, llama.cpp `/props`); else 4,096 and `unknown` |

## ChatService

A chat with that model (`internal/chat`). The model gets the agent's menu, run as the reply's own holder; the reply's end releases its claims. Chats are kept per Space as described in `file-format.md`, "Not in a file".

| Method | Returns |
|---|---|
| `Chats(space)` | `[{id, name, page, at, busy}]`, the most recently used first; `busy` while the chat replies or holds pages |
| `New()` | a fresh chat id; nothing is written until its first message |
| `Open(space, id)` | `{records, needsPicking}`: the chat's lines, and the folders and files it attached that must be picked again before they can be read |
| `Send(space, id, draft)` | why it could not start (`notSetUp`, `noSpace`, `noChatsFolder`, `busy`, `noConsent`, `noKey`, `keysLocked`, `keysAway`; for an attachment `pickAgain:<name>`, `tooLarge:<name>` (a picture over 10 MB) or `unreadable:<name>`, each worded by the window), or empty; the reply then arrives as `chat:event`. `draft` is `{text, open, attach}`: the words, the page on screen, and `[{kind, name, path?, text?}]` (`page`, `selection`, `folder`, `file`, `picture`; `text` is a selection as sent) |
| `Retry(space, id, draft)` | the same, attachment codes included, answering the chat's last message again |
| `Continue(space, id)` | the same, carrying on a reply paused at its step limit for 20 more steps from the chat as it stands; no message is sent. A chat near three quarters of its room is summarised first, the whole job if need be, and the model is then told to carry on from the summary. When the last reply did not pause, an `error` event says so and nothing is sent |
| `Stop(id)` | nothing: the reply ends; what it did stays. A reply paused at its step limit ends here: its pages are given back and `done` comes with `stopped` |
| `Delete(space, id)` | `busy` while the chat replies, holds pages (Stop it first, which gives them back) or is being deleted; `noSpace`, `noChatsFolder`; `notDeleted` when its file could not be removed (the log says the kind of failure, never the path); else empty. A chat with no file yet is not an error, and a reply cannot start on a chat being deleted |
| `Pick(kind)` | `{kind, name, path}` from the system picker for a `folder`, `file` or `picture`, readable until bava quits; empty when cancelled; a returned error when no picker is available |

### `chat:event` (Go to frontend)

`{chat, kind, …}` as a reply goes: `text` (a piece of the words), `step` (the `agent:step` shape), `note` (`checking`, `diagramBroken`, `summarised`, `pictureLeftOut`, `onlineWithdrawn` before a reply stopped because consent was withdrawn or its online model removed, with `args`), `error`, and `done` with `{sent, received, prompt, stopped, stepLimit, paused?, model, failed?, code?, released?}`; `done` comes once the reply is in the chat's file, or with an `error` after it when it could not be written; `paused` is a reply at its step limit that keeps its pages and waits for `Continue`, `Stop` or a new message (which gives them back); `code` is one of `CheckKey`'s, `refusedPicture`, or `broke` (the reply ended on an internal error: it is logged with an id, its pages are given back), for the window to word, and no key is ever in `failed`.

