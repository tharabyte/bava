# Decisions

The choices that shape bava's code, grouped by area. Each closes a question
that could have gone another way, and says why it went this way.

## Licence and principles

| Decision | Why |
|---|---|
| bava is licensed Apache-2.0 | It keeps MIT dependencies and store distribution open (bava is in no store today), and adds a patent grant and a trademark clause. |
| bava is a download from its GitHub Releases on macOS, Windows and Linux, and is in no store | Every system gets a release from the same place. There is no updater or update check, so a new version is downloaded by hand. |
| Replaced by the row above: bava ships through the Microsoft Store and Flathub, and on macOS as a download from GitHub Releases | All three cost nothing to publish, and the stores would have updated bava. |
| Work reaches `main` through a branch and a pull request, merged once CI passes; a release is a version tag on `main` | `main` stays green, and every change has its CI run before it lands. |
| Canvas code adapted from MIT-licensed sources keeps its attribution in `NOTICE` | That is the usual way to reuse such code; rewriting it would risk the canvas's most delicate parts for no gain. |
| Third-party licences are listed in a generated file for release builds, not kept by hand in `NOTICE` | Every bundled package keeps its own licence, and a hand-kept list would drift. `npm run licences` writes the list from the packages as installed, a test fails when it is out of date, and About ▸ Licences shows it. |
| Code comments explain the code in their own words | Anything a comment pointed to elsewhere would go out of date. |
| bava launches with no file open | Demo content would be content nobody wrote. |
| Comments on a canvas or page are not a feature | A local-only app has no one to address a comment to. |

## Files and format

| Decision | Why |
|---|---|
| A bava file is Markdown with a trailing `bava-canvas` block | A fenced block cannot be separated from its page by a rename or a partial copy. |
| Markdown is scanned, never parsed and rewritten | A parser round-trips prose approximately, which corrupts files others wrote. |
| What the page editor cannot edit is kept byte for byte | Opening and saving never changes what bava does not understand. |
| A page's settings live in a front-matter header under `bava:` | Other Markdown tools expect a YAML header; other lines are kept as written. |
| Formatting Markdown lacks is written as invisible marks and small HTML | `<!-- bava: color=red -->`, `<u>`, `<span data-…>`: other viewers show plain text and lose nothing. |
| Saves are atomic: a temp file in the same folder, fsync, rename | A crash leaves the old file or the new one, never a truncated one. |
| Saving into a folder that does not exist is an error | Creating folders would turn a path typo into empty folders. bava's own config folder is the exception. |
| A conflict is found by size plus modification time, not a hash | It is cheap enough to check on every focus change. |
| A file's modification time crosses to the frontend as a string | As a number its nanoseconds rounded, raising false conflicts. |
| The file writer does not HTML-escape | Escaping rewrote labels like "A -> B" on every save. |
| Elements carry every key across the frontend bridge | Unknown and element-specific keys must survive a save. |
| Choosing a property's default removes its key | The file records only what was chosen, and older files read the same. |
| Scaled geometry is rounded to three decimals | Floating-point dust would be written into the file. |
| Canvas text is measured in the frontend, and the size is stored in the file | Webviews disagree on glyph advances, so stored sizes make a scene reopen the same. D2 text is measured in Go. |
| A shape's label is not measured separately | It wraps inside its box, so webview differences move nothing else. |
| A Space is a folder with a hidden `.bava/` | Pages are plain files; the Space's own data (`space.json`, the Trash, templates, attachments) sits in `.bava/`. |
| The Trash never empties itself | A local app has no storage reason to delete by age. |
| Removing a Space from the list asks, and can delete its `.bava` folder | Deleting is off by default and permanent, as bava has no system-Trash support; pages are kept. |
| A template group is a folder: `.bava/templates/<group>/<name>.md` | It is visible and editable in any file manager. |
| A template is copied as it is, with no fill-ins, and edited like a page | One way to edit, and nothing hidden in the copy. |
| A deleted template is gone for good, after asking | It does not go to the Trash. |
| A tag is lowercase with no spaces, converted as typed | `Road Map` becomes `road-map`; a page's tags are rewritten only when that page's tags change. |
| Tag commands (rename, merge, delete) rewrite only the pages' `tags` key | Nothing else in a page changes. |
| Preferences live in the platform config folder | They are bava's state, not the user's work; an unreadable or bad value falls back to its default, value by value. |
| Recent Spaces and files stay in browser storage | A convenience, not work product: losing them costs a click. |
| What the user chose is remembered until bava quits, and never written | No download runs in a sandbox, so nothing has to be regained at the next launch; the list holds file cards, imports and files copied into a Space to what the user chose. An `access.json` an earlier sandboxed build left is ignored, not deleted. |
| Autosave is off by default | Writing to someone's files unasked is their choice. Modes: `off`, `afterDelay` (1000 ms, 200 to 60000), `onFocusChange`. |
| Autosave never writes an untitled document | That would need a save dialog or an invented path. |
| A conflict, or a save Go refuses, pauses autosave without a prompt | A dialog mid-sentence is worse. The status bar says why, and a manual save resumes. |
| A save marks the document clean only if nothing changed while it wrote | An edit made during the write is not on disk. |
| Loading a document resets its undo history | Opening a file is not an edit, and undo must not bring the previous file back. |
| A missing attachment is offered for relinking, never relinked by itself | Nothing changes until the user presses Relink. |

## Canvas

| Decision | Why |
|---|---|
| The canvas is free placement, on Konva | Konva gives a scene graph, hit-testing and transforms, framework-agnostic. |
| Undo is patch-based, through `immer` | One mutation gives both directions, and a no-op records no step. |
| A drag, a resize, an erase or placing text is one undo step | One undo puts it back, and never leaves an empty element behind. |
| Re-routing arrows runs inside `history.mutate` | Every edit gets it, and one undo restores a shape with its arrows. |
| The canvas repaints from a published snapshot, not a counter | The render effect then depends on the actual data. |
| No spatial index | Measured on 2,000 shapes (`canvas/scale.bench.test.ts`), every query is cheap enough; snapping keeps sorted targets instead. |
| Movement under three pixels is a click | Otherwise a click leaves a zero-size element. |
| Resize goes through the pointer handler, not Konva's Transformer | One input path, so a handle press cannot also start a move. |
| Shift constrains a drag, and is read while dragging | The preview follows the key as it is pressed or released. |
| An element stores an upright box and an `angle`, turned about its centre | The file stays readable: upright `x`, `y`, `w`, `h` plus one number. |
| One selected element is outlined at its own angle; several are outlined upright | Several elements share no angle. |
| Shift snaps rotation to 15° steps; a multi-selection turns in 15° steps | Several elements keep their relative angles. |
| A rotated member of a multi-selection scales through its drawn bounds | The frame's scale is resolved into each element's own axes. |
| Grouping does not move its children | Children keep their coordinates, so ungrouping only removes the wrapper. |
| Every pointer drag expands a group to its children | Dragging only the wrapper moved nothing visible. |
| Deleting a frame keeps its contents | Deleting a container must not delete unselected work. |
| A locked element is inert but still drawn and exported | Unlock All on the empty canvas's right-click avoids selecting the unselectable. |
| New elements take the last style chosen, for the session only | A run of shapes needs one style choice; it is not document state. |
| Shape colours are scene data: eight named swatches plus the theme default | `gray`, `blue`, `green`, `yellow`, `orange`, `red`, `purple`, `pink`, each with light and dark values; the file stores the name. They are the user's content, not chrome. |
| A colour is a swatch name or a `#rrggbb` literal | A picked colour shows as picked in light and inverted in dark; named swatches keep their own dark values. |
| Eleven style keys are optional, the element's default meaning "unset" | Older files read the same, and unknown values round-trip. |
| Round edges are a fixed radius on a rectangle, a proportional one on a polygon | Rectangle corners keep their size; curved outlines take no `edges`. |
| Drawing reads style defaults from `canvas/style-defaults.ts` | It breaks an import loop that left defaults undefined. |
| A properties panel holds every style a selection has | Every style is set in one place. |
| A right-click menu and a bottom selection toolbar share one tree | `canvas/context-menu.ts` serves both, listing only working actions. |
| A toolbar control that does not fit moves into More, as a submenu | Overflowing controls had vanished. |
| The toolbar's colour controls are chips, named by tooltip | Labels made the bar wrap. |
| An icon rail with an insert panel holds the tools | Common tools on the rail, every other shape searchable in the panel. |
| Flip mirrors positions and points only | Mirroring an asymmetric body would need a stored flag. |
| Canvas keys leave Enter, Space, Tab and arrows to a focused control | Handled at window level they broke button activation. |
| The canvas shows a dot grid | A dot every 20 px, thinned when zoomed out, never exported or saved. |
| Shapes snap to other objects, off by default | Free placement stays free; on in Settings ▸ Canvas or with `⌥S`, inverted by `⌘`/`Ctrl` while dragging. |
| Every element snaps by its box | One rule (corners, side middles, centre) fits every element and the selection box. |
| A moving frame's contents and arrows attached to what moves are not snap targets | They would draw guides to where nothing is. |
| Equal spacing counts neighbours only | Counting every pair stalled a drag start by 152 ms on 2,000 shapes. |
| A resize draws no marquee | The marquee belongs to dragging empty space. |
| The rotate cursor is a small inline image, black on white | CSS has no rotate cursor, and system cursors ignore the theme too. |
| Canvas drawing sizes are tokens; tuning constants stay named in code | Sizes are `--size-*` tokens; tuning constants sit beside their logic. |

### Arrows and lines

| Decision | Why |
|---|---|
| A binding stores the attached element's id, never coordinates | Moving a shape re-aims its arrows with nothing to sync. |
| A binding whose target disappears freezes its end and is marked detached | Deleting a shape must not move or delete its arrows. |
| An attached arrow aims at the centre and stops on the outline | The file stores only the attached ids. |
| An arrow end dropped inside a shape is pinned there | Stored as `startMode`/`endMode: "inside"`; `⌥` pins anywhere, `⌘`/`Ctrl` leaves it free. |
| Drawing an arrow onto a shape attaches it; a line never binds | A generated diagram survives its first move. |
| Both ends of an arrow may attach to one shape | So a self-loop can be drawn. |
| A lone attached arrow lets go only past 10 units, and when resized or rotated | A small slip no longer detaches it. |
| Attaching and the side-middle snap are settings | Two toggles in Settings ▸ Canvas, on by default. |
| An arrow's shape is a route computed from its points | `arrows.ts` is pure and testable, and stored points stay what the user dragged. |
| An elbow arrow stores its route in its points | Routing needs the scene, which the drawing path lacks, so it is computed once and stored. |
| An elbow arrow does not rotate | A turned elbow is no longer orthogonal. |
| An attached elbow is not dragged away by its body | Its route belongs to its shapes. |
| Elbow padding is 40 clear on every side | A turn never crowds a shape or its head. |
| New arrows are curved and new lines round | A hand-drawn line reads as drawn; the kind is written, so older files are unchanged. |
| A two-point curved arrow is straight | With nothing to bend around, a bow surprises. |
| A line can be closed into a loop, and a closed line filled | Stored as `closed: true`; `fill` only while closed. |
| A bent line offers its segment middles only in point editing | A bent line's handles stay few outside point editing. |
| A middle handle sits beside an arrow's label, never on it | It covered the label's text; one rule (`besideLabel`) places it. |
| Delete with no point selected, and double-click on a bend, do nothing | Both could delete by mistake. |
| An arrow's label sits on its middle point | The middle point, or the middle of the middle segment. |
| An arrow's label can lie along the arrow | `labelDirection: along`, never upside down; absent means upright. |
| Heads are sized by kind, in scene units | Arrow 25, diamond 12, crow's foot 15, cardinality 20, others 15, capped on short arrows. |
| Outline heads are filled with the canvas colour | The line does not show through them. |
| Dash patterns scale with the stroke width | Dashed [8, 8 + width], dotted [1.5, 6 + width], non-solid 0.5 thicker. |

### Text and code on the canvas

| Decision | Why |
|---|---|
| A text block's size is its widest line and one line height per line | Measured as one line, multi-line text drew only its first line. |
| Line breaking and smoothing happen once, outside the renderers | `text-layout.ts` and `curves.ts` keep canvas and export identical. |
| A code block is drawn as canvas text, not a picture | Sharp at any zoom, selectable in exports, themed. |
| A code block's width and height are the user's, never below its code | Code wraps with the height following, so it is never hidden. |
| A code block shows its language on its top edge, and takes a font size | Sizes 11, 13, 16, 20 (absent means 13); plain text shows no name. |
| Each code language loads the first time it is used | Dynamic imports from the app's own files keep startup light; a test asserts no network. |
| A language name is a proper noun, not a message key | Language names are not translated. |

### Icons

| Decision | Why |
|---|---|
| An icon is an element of its own: a square with an optional label under it | Stored by name (`line/`, `solid/`, `logo/`, `custom/`), so the file stays readable. |
| General icons and logos ship with the app, built from pinned packages | Nothing is fetched; logos under a licence bava cannot ship are left out, and cloud providers' own sets are never bundled. |
| Bundled icons take bava's palette; a logo can also take its brand colour | Icons match the canvas and theme. |
| Custom icons live in one library in bava's config folder | Added, renamed and deleted from the picker or the folder itself, cleaned on the way in, drawn in their own colours with an optional dark copy. A Space does not carry them; a missing one shows a box. |
| A remote icon address is never fetched | Fetching it would tell a server that someone opened the file. |

## Document

| Decision | Why |
|---|---|
| Code in a page is page text, highlighted, not a code editor inside the page | One undo history and no focus hand-off. |
| The `/` menu is one list in three groups: Basic, Advanced, Inline | Labels and dividers, never submenus. |
| Turn into works only within a family | Text and headings into one another; lists into lists, the whole list at once. |
| A line can be added before or after any block; a page always ends in a line | `⌘Enter` after, `⇧⌘Enter` before; the trailing empty line is never saved. |
| The toggle list is the only fold, and folding is remembered on this computer | A folded heading hid too much; folding never changes the file. |
| A toggle's summary is plain text | Formatting in `<summary>` shows as raw asterisks elsewhere. |
| A custom callout keeps its colour and icon in an invisible mark | Other apps show a plain note. |
| A code block's wrap and caption go in an invisible mark | The fence stays plain for every app. |
| The contents block is written out as a list | Links between `<!-- bava: contents -->` marks, rewritten on save. |
| A footnote whose reference is deleted loses its note only on save | Cut and paste does not lose the note's text. |
| Enter in a footnote starts a new line in that note | A note can span lines. |
| A table is a Markdown table until it uses a rich option, then HTML | Merged cells, colours, widths or header changes need `<table>`. |
| A table cell holds formatted text, never blocks | Both table forms can hold it, so other apps show the same table. |
| A date chip is a date tag around the readable date | `<time datetime="…">`: other apps show the date. |
| A page link's text follows the page's name, unless reworded | A relative, `%20`-encoded link; a rename rewrites addresses and unreworded text. |
| A page, a template or another Space opens only once a rename, move or Trash under way is done, at its new path if it moved meanwhile; of several asked for, only the last opens, whichever is read first, and choosing the open page or Space again keeps it | The tree shows the new name before every link has followed it: a page read in between would show the old link, and the page left would keep it in its file. Going on together, an earlier click could undo a later one; so a Space keeps its place from the click until it shows, and gives way only to what was asked for after it. A Space slow to load waits again before it shows, or a rename still to come, the Space's own included, would be done in it instead. |
| One reader decides what a link is | A rename touches exactly the links the page shows, and only changed pages are written. |
| A click on a link shows its card; `⌘`/`Ctrl`-click opens it | A click can still place the caret. |
| Emoji use the system's emoji font, listed up to Unicode emoji 14.0 | A colour emoji font would add about 10 MB; newer emoji show as boxes on older system fonts. |
| Tags sit at the bottom of the page, and filter the Files tree | After the content, before Linked from; the tree shows pages with all chosen tags. |
| Pictures and video files are Markdown images with a mark | Every app shows the picture; only bava applies the mark's settings. |
| Pictures on the web are shown; videos on the web wait for play | Any Markdown viewer shows web pictures. |
| An online video is the image form with a mark, played in a sandboxed frame | One click never runs code; a site that refuses bava's window plays in the browser instead. |
| A web card is a link with a mark; its details are fetched in Go with hard limits | 8 s, 5 redirects, 1 MB, no cookies. A card never runs a program. |
| An embedded canvas frame is a PNG at twice size, of everything in the frame's area | Every app shows it the same, sharp on dense screens; no border or label. |
| An embed's picture is drawn in the theme bava has when it is saved | It matches the screen. |
| An embed takes a picture's width, alignment and caption, but no ratio | The frame decides the shape. |
| A loose page asks to become a Space before it embeds | Every picture a page holds follows that rule. |
| Opening an embed from the Document view shows Both | The page stays, with the frame selected beside it. |

## D2 diagrams

| Decision | Why |
|---|---|
| A D2 diagram is rendered once and converted into ordinary shapes and arrows | Converted shapes (`frontend/src/canvas/import/convert.ts`) edit like any other, with no second copy to keep in sync; the D2 is not kept. |
| D2 is the only diagram language | It covers writing a diagram as text; a second language would cost a large library. |
| No `internal/compile/` package | `d2lib.Compile` fuses parse, compile and layout, so the package would wrap one call. |
| Positions cross the boundary as UTF-16 code units (`CompileOptions.UTF16Pos`) | D2 reports UTF-8 bytes and JavaScript indexes UTF-16, so markers landed wrong on non-ASCII source. |
| `OmitVersion` and `NoXMLTag` are set on every render | D2 emits a wrong version string a golden must not record, and an XML declaration is invalid inside a div. |
| An unknown layout engine is an error, never a fallback to another engine | A typo that silently changed engine would go unnoticed. |
| The D2 diagram dialog chooses the layout engine, and the choice becomes the default | The preview shows the difference; the code's own `direction:` wins. |
| Render output may be injected as HTML, through `withoutRemoteRefs` | Probed at the pinned D2: no HTML, `foreignObject`, handlers or `javascript:` URLs reach the output, and remote references are stripped. Re-probe on any D2 upgrade. |
| All 18 D2 theme slots are mapped, and `Render` rejects a partly filled theme | An unmapped slot keeps D2's pale default; a partial theme renders subtly wrong instead of failing. |
| A generated shape arrives in bava's own style, at its own size, centred and selected | D2's palette is not carried over, text stays readable, and it lands where the user is looking. |
| A connection whose ends are not both shapes is not inserted | A half-attached arrow nobody drew is worse than none. |
| A D2 `icon:` becomes the icon alone, found by name, never fetched | Looked up in the custom library, the general icons, then the logos; a shape with an icon lands as that icon with its label, a container keeps its box, and an icon not found leaves the shape plain and is named in the dialog. |
| D2 is coloured and edited as D2 wherever it is written | One stream tokeniser (no grammar package) serves the D2 diagram's editor and `d2` code blocks on the canvas and in pages: indent by brace, closing brackets and quotes, `⌘/` comments, bracket matching; no folding or completion. |
| In the D2 diagram's editor, `⇧⌥M` lets Tab move focus again | Tab indents; the editor's usual key for this is Minimise on Windows and Linux. |

## Shell, menus and keys

| Decision | Why |
|---|---|
| The window opens at 1280 × 800 | Four regions must fit side by side; a test pins it. |
| The native window background is not set | A pinned dark background flashed behind a light page at launch. |
| macOS uses the standard hidden title bar | The inset variant placed the window controls below bava's 36 px bar. |
| A splash covers startup, with an indeterminate bar | Shown until settings and fonts load, capped at 2 seconds; nothing reports real progress. |
| Document and canvas regions are hidden with CSS, never unmounted | Unmounting would destroy the editors and their undo history. |
| Settings is a dialog reached from the native menu | There is no navigation model to hang a route on, and a title bar button duplicated the menu. |
| Space settings apply on Save | Cancel, close and Escape discard. |
| Translations are a typed key map, not a library | One locale needs no library, and an unknown key fails to compile. |
| Class names on Ark's own elements are prefixed | Those rules must be `:global()`, so a generic name would leak app-wide. |
| The native menu is data | `internal/app/menu/spec.json` declares the tree; tests check ids, accelerators, handlers and docs. |
| Menu labels are English in the spec | Go builds the menu before the frontend exists, and bava has one locale. |
| Menu and button labels carry no trailing ellipsis | The dialog a command opens says enough. |
| Menu hints appear in labels on Windows only | Only Windows right-aligns text after a tab. |
| No accelerator without a modifier | A native accelerator on a bare key steals it from every text field. |
| `⌘B`, `⌘I`, `⌘U`, `⌘E`, `⌘K`, `⌘/` and `⇧⌘X` are reserved for the Document | A test fails if a menu accelerator takes one. |
| Only necessary shortcuts are bound | Universal, drawing, Flip, Lock, view and point-editing keys are kept; rare or clashing ones live in menus. |
| Menu-bound shortcuts leave the JS keymap | Handled in both places, a key would act twice. |
| Edit commands route by focus | The focused element decides, so Select All then Delete cannot empty a hidden canvas. |
| A dropdown that closes takes the focus back only if no other field has it | Ark gives it back a frame late without looking, and has no option for it, so what is typed in the next field could change the dropdown. `components/late-focus.ts` holds it off for `Select.svelte` and `Combobox.svelte`. |
| Cut, Copy and Paste are commands, not native roles | The roles never reach the canvas on Windows and Linux; the Wails clipboard works on all three. |
| Punctuation shortcuts are handled by the page | Wails on Windows never fires a punctuation accelerator, so the page matches `event.code`. |
| ⌘O opens a Space; ⇧⌘O opens a file; ⌘N makes a page beside the open one | A Space is the main way in; a new page is named in the tree first. |
| New Space asks for a name and a place | One dialog makes and opens the folder; a taken name is refused, never merged. |
| Opening the Space already open changes nothing but showing Files | Reopening it closed the page, losing its undo history, and ended a name being typed in Files. |
| Open and Save live in the File menu | A desktop user looks for them there. |
| No menu state for unsaved changes or undo, no Clear Recent, no native About panel | About is an in-app dialog. |
| About shows the version, which is a constant in the code | A test holds it equal to the packaging files, so no build can be made that names another. |
| No Copy link in the page menu | Pages link to each other from inside a page. |
| What adds to the canvas sits in the Canvas menu | D2 Diagram, Picture and Icon are under Canvas, and in the command palette. |
| Search is a palette on ⇧⌘F over names, page text and canvas text, one row per page | Results open at their match; ⌘K stays Link. |
| The Canvas has its own find bar on ⌘F | It outlines matching elements and steps through them. |

## Look

| Decision | Why |
|---|---|
| bava looks quiet and precise, in black and white, with no accent setting | The chrome stays in ink and paper, and leaves colour to the user's content. |
| Geist and Geist Mono, bundled as variable woff2 | OFL 1.1 and small; Geist for chrome, Geist Mono for code, labels and data. |
| Every Space letter is the ink; the canvas ground is white | The canvas sits on the ground colour. |
| Selected text uses bava's `selection` colour, not the system highlight | One look on every platform. |
| The brand mark is paper on ink, always | Held in `--color-mark` and `--color-mark-tile`. |
| The empty-state mark fades only in the dark theme | Faded on light, its ink tile becomes a mid-grey; 0.32 dark, 1 light. |
| The mark ships as the drawing only, without its content credentials | A test pins its path data by SHA-256. |
| App icons are designer exports, not generated in the repo | Each platform's master is a design decision, and generating needs a rasteriser. |
| No `Assets.car` on macOS | It cannot be rebuilt without Xcode's `actool`, so `CFBundleIconName` is not set. |
| Radius, motion and z scales follow the mockups and honour reduced motion | The design sheet specifies none. |
| Hover and pressed tokens exist only for controls, the accent and danger (`control-hover`, `control-active`, `accent-hover`, `accent-active`, `danger-active`) | Added as components needed them; the mockups show no other such states. |
| The no-literals rule is a test, not a grep | `src/styles/no-literals.test.ts` runs with the suite; a command nobody runs decays. |

## Export and import

| Decision | Why |
|---|---|
| An export is drawn by the canvas's own code, never a second renderer | Stage and exporter share `canvas/paint.ts`, so they cannot differ. |
| An exported SVG carries the font when it carries lettering | Geist embedded as base64 (about 93 KB) reads the same without the font installed. |
| An embedded face is named after the first family of the stack | A face named after the whole stack matches nothing. |
| Exporting in the other theme swaps `data-theme` for the length of the draw | Tokens are scoped to `:root[data-theme]`; the swap is synchronous and restores on a throw. |
| Copy as PNG goes through the webview clipboard | The Wails clipboard carries text only; a refused write opens the export dialog. |
| Export is grouped by what is exported: Page, Canvas, Space | Each offers only its own formats. |
| A PDF is made by each system's own page printing | Real, selectable text drawn as bava draws it; nothing leaves the machine. On Windows a hidden window prints. |
| A page fits the paper's width, with no scale to choose | The page's width fills the paper between margins. |
| A folder or the Space exports one combined PDF, contents first | Contents and bookmarks by folder, joined and numbered with pdfcpu; a page that cannot print stops the export. |
| Page numbers read as the number alone, bottom centre, stamped in Helvetica | The webview printed them white over each page on macOS and misplaced them; the one exception to Geist everywhere. |
| A zip carries everything but the Trash | It reopens as the same Space. |
| Import takes pages, folders and bava zips, into a folder chosen | A folder comes in whole; a clash is numbered, never overwritten; other files are attached; hidden files are left behind; a zip brings its templates but never its settings; addresses are rewritten only where they must change. |
| A picture from outside an import is copied in only once the user agrees | A page from someone else could name any picture on the disk, and a shared Space would carry it. One question lists them all by where they really are; a no leaves the addresses as written. Everything that needs no answer is written before it is asked, so quitting then leaves the rest of the import working. Never copying them would lose the pictures of a page imported on its own. |
| Import and export count their work and can be cancelled | A long task is stopped by a name the page gives it, so its call answers how it really ended. |

## AI and credentials

| Decision | Why |
|---|---|
| AI is off until the user turns it on | The AI reaches nothing until allowed. |
| Credentials go to the system's password safe | Keychain on macOS, Credential Manager on Windows, the desktop's password store on Linux. Where there is none, or the user leaves it locked, a new key or code lasts until bava quits; it never goes to a file. |
| On Linux bava uses the password store every program shares | It was avoided because, once unlocked, it gives any program that asks any password in it. That is so for every program the user runs, with bava or without, so staying away protected nothing, and cost typing every key again at each start. bava asks only for entries marked as its own, and a test holds it to that. |
| Replaced by the two rows above: inside Flatpak a file sealed with the Secret portal's lock for bava, and no saved keys on other Linux systems | bava is no longer shipped as a Flatpak. |
| A key never appears in an error, a log, or a settings or chat file | Each error says what to do instead. |
| A model app on this computer is contacted only on Connect, at the address the user confirms | Choosing a kind fills in its usual address, which the user can change; bava never looks for an app by itself or calls another address. |
| Every model app on this computer is spoken to in the common format | One format for all, so pictures reach every app. |
| Online services come from a list that fills in their usual address | The common format for all but one service that has its own; a new service is one line. Other takes any address. |
| Several models, picked in the message box | Any number of online models beside the local one; each reply names its model. |
| A model's room is what it reports, else a default the user can change | 4,096 for a model app, 128,000 online; bava never asks for more. Older messages are summarised before three quarters of the room is used. |
| What can go with a message: this page, the selection, another page, a folder, a file and a picture | A picture is left out, with a note, for a model that cannot see. Folders and files are readable until bava quits; an old chat asks for them again. |
| Chats are kept per Space in bava's data folder, one file per chat | A chat stays out of the Space's pages. Each is a plain text file whose lines are only ever added, so a newer bava's keys survive (`internal/chat/store.go`). |
| A chat is deleted only after a confirmation, and never while busy | Its file goes for good. A chat replying, or holding pages at its step limit, is refused until stopped, so no page stays held by a chat that is gone. |
| An online model's name and model can be edited; its service and key cannot | Editing lists the models with the key already in the safe, so the window never sees it. Another service or key is another model: Remove, then Add. |
| A chat's error card shows the model and service, and copies them with the message | What a person pastes into a report says which model failed; the key is never among it. |
| A reply runs at most 20 tool steps, then pauses | Continue allows 20 more; the pages stay held while it waits; Stop or a new message ends it; the summary comes at the end. There is no separate task mode. |
| The AI edits a page it claims, with no review | Claiming makes the page read-only for the user (typing saved first); changes land at once as one undo step; Stop keeps what was done; nothing is merged. |
| The page code writes what the AI reads | Block numbers and element ids come from the code that applies the change: the open page's editor or the page worker. Every read and change carries a version fingerprint, and a stale change is refused. |
| A page not on screen is changed in a background worker | The worker uses the editor's own page code and sizes canvas text with the bundled fonts; Go saves the file only if it still reads as it did. |
| ⌘Z in the Files tree takes back the AI's renames and moves | Through the tree's own rename and move, links repaired back; kept in memory until bava quits; the user's own are not on it. |
| Your own agent connects on `127.0.0.1` with a code bava shows | Only a program on this computer that holds the code can reach the Space, and only while Allow agents is on. |
| Replies are formatted by markdown-it with raw HTML off, and DOMPurify as a second guard | Nothing in a reply loads a web picture or runs code. |

## Privacy and logs

| Decision | Why |
|---|---|
| Errors and logs stay on the user's machine | Per-session logs (10 sessions, 50 MB), plain dialogs, nothing uploaded. |
| Logs never hold file paths, names or content | A file name can be content. |
| Frontend errors are logged by kind and frames, never message | JavaScript messages quote input. |
| Wails gets a warn-only logger with no attribute values | Wails logs bound calls' arguments at debug, which is document content. |
| The first unexpected error opens a dialog; later ones only note the status bar | A repeating failure must not stack dialogs. |
| A crashed panel is contained, and reloading it loses its undo | `<svelte:boundary>` contains it, and the fallback says the undo history goes. |
| A panic inside InvokeSync exits | Wails would leave the caller waiting forever; the next launch reports the crash. |
| One session marker per process, keyed by PID | Two running bavas must not report each other as crashed. |
| The log session closes in `PostShutdown` | On macOS `Run` never returns, so quits were reported as crashes; the call after `Run` stays for Windows. |

## Build, release and distribution

| Decision | Why |
|---|---|
| `@wailsio/runtime` is pinned exactly, matching the Go module's tag | A floating version drifted a beta ahead of the Go side. |
| The module is `github.com/tharabyte/bava` and the app ID `com.tharabyte.bava` | Both are fixed from the first release. |
| bava ships as packages for macOS, Windows and Linux, with no updater and no update check | A new version is downloaded by hand, so bava makes no network call of its own. |
| The Windows installer is for the current user, not for everyone on the computer | It needs no administrator, and neither does the next version. |
| The Windows uninstaller deletes bava's own files by name, and its folder only when that is empty | The user picks the folder and may keep a Space in it. Settings and the window's own storage stay, as on macOS and Linux. |
| Help ▸ Report Issue opens a new issue in the browser, with a template naming the version and the system | bava sends nothing itself: the user reads the words, adds to them and submits them, or does not. |
| A release is drafted first, with its notes from `CHANGELOG.md`; a workflow adds the downloads to the draft, and publishing makes the tag | Each system makes its own downloads, so no one needs all three. Nothing is public before a person has tried exactly what will be published, not even the tag. |
| The Linux downloads are made on the oldest Ubuntu bava supports | Made on a newer one, they could ask for a newer C library than an older system has. |
| Each CI build on `main` is kept as a download for 14 days | The real app on real files, to try before a release. A pull request makes none: its walks package the app already. |
| CI walks the app installed from its download on every system, never the bare program | It is what people run, and a fault in the installer or the package shows before a release. |
| A pull request runs the browser tests only when something they are drawn from changes; `main` always runs them | They are a third of CI's time, and a change to Go or packaging alone cannot move a picture. |

## Testing

| Decision | Why |
|---|---|
| Golden SVGs are compared byte for byte with no normalising | Output was measured stable across processes, so scrubbing would only hide regressions. |
| Canvas unit tests use a mocked 2D context, not a native canvas | They check scene patching, not pixels, and need no native build on CI. |
| Saving and opening policy lives in `files/actions.svelte.ts`, not markup | It is the logic that broke, so it is tested directly. |
| Pictures are sheets: each family of things once per theme, every state side by side | Hundreds of single pictures were slow to review and said little. |
| Every picture in both themes, screens and dialogs included | A dark-theme fault can belong to one screen. |
| The log permissions test skips on Windows | Windows reports fixed mode bits and uses ACLs, so the check means nothing there. |
