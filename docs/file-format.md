# File format

What bava writes to disk: enough to read and edit a bava file without bava.

## The shape

A bava file is **Markdown**, holding a document and a canvas:

````markdown
# Ingest pipeline

Events arrive over HTTP and are written to the queue.

```d2
writer -> queue -> postgres
```

```bava-canvas
{
  "elements": [
    {
      "h": 90,
      "id": "e1",
      "type": "rect",
      "w": 160,
      "x": 40,
      "y": 24,
      "z": 1
    }
  ],
  "version": 1
}
```
````

1. **Prose**: ordinary Markdown. A fenced `d2` block in it is prose, kept as
   written; a D2 diagram inserts ordinary shapes and keeps no D2.
2. **The canvas block**: one fenced `bava-canvas` block of pretty-printed
   JSON, last in the file after one blank line, written only when the canvas
   has elements or keeps unknown top-level keys from a newer version, or when
   the prose shows a `bava-canvas` fence at column 0: an empty block after it
   keeps that fence prose.
   On read, the canvas block is the **last** `bava-canvas` fence whose
   backticks start at column 0. Every other `bava-canvas` fence (an earlier
   one, or one indented as in a list item) is prose: kept as written and never
   parsed, so a page can show an example of the format. Only the canvas block
   can make a page's canvas unreadable; bava then opens the page read-only,
   so the block is never saved over. The block is unreadable when it is not
   a JSON object, its `version` is not a whole number, `elements` is not a
   list, an element is not an object, or an element's `id`, `type`, `x`,
   `y`, `w`, `h` or `z` has the wrong type (`id` and `type` strings, the
   rest numbers, `z` a whole number). On write, the block is appended after
   the prose, which is never searched for one. Its JSON has keys in
   alphabetical order at every level, two spaces of indent, and no HTML
   escaping (`->` stays `->`).

One file, not a sidecar, so renaming, copying or committing it never separates
the canvas from its document. A page copied out of its Space can lose only its
attachments, and a missing attachment says so.

## The document

The prose is edited as formatted text and written back in one style. A page
whose prose and settings are unchanged is saved byte for byte. A page written
elsewhere is tidied on its first edited save: it renders the same, and a
second save changes nothing. Text after the canvas block is kept; the first
save moves the block after it.

### Front matter

YAML between two `---` lines, first in the file:

```markdown
---
bava:
  locked: true
  width: wide
tags: [launch, q4, road-map]
title: Kept as it is
---
```

| Key | Value | Absent means |
|---|---|---|
| `bava.locked` | `true`: read-only until unlocked | unlocked |
| `bava.width` | `narrow`, `wide`, `full` | the Space's `pageWidth`, else the app setting |
| `tags` | tags, below | none |

- Every other line and key, inside `bava:` or not, is kept in order; a changed
  setting is rewritten on its own line. With nothing to write, `bava:` is
  omitted, and a front matter that held only bava's keys is not written (one
  written empty by hand stays).
- The block ends at a line of `---` alone. A file opening with `---` then an
  empty line opens with a divider.
- Line endings are `\n`, except when only the header is rewritten: then the
  page's own (`\r\n` stays).
- **Tags** are lowercase without spaces. On read they are lowercased, each run
  of spaces becomes `-` (`Road Map` is `road-map`), empties and repeats
  dropped. Read as a flow list (quoted or not), a block list (`  - a`) or a
  single value. Written only when changed: a flow list on the key's line
  (last when new), double-quoted where YAML needs it, replacing the old lines;
  no tags removes the key. A Space-wide tag rename, merge or delete rewrites
  only this key; locked pages are skipped and named.

### Markdown style

Blocks are separated by exactly one blank line.

| Block or mark | Written as |
|---|---|
| Heading 1 to 6 | `#` to `######` and a space (setext becomes `#`) |
| Bulleted list | `- ` (`*`, `+` become `-`) |
| Numbered list | `1. ` counting up (`1)` becomes `1.`); from ten items right-aligned (` 9.`, `10.`), continuations indented to match; a list starting elsewhere keeps its first number |
| To-do | `- [ ] `, `- [x] ` |
| Quote | `> ` on each line |
| Divider | `---` |
| Line break | a trailing `\` |
| Hand-wrapped line | joined with a space |
| Nested list item | indented by the parent marker's width |
| Bold, italic | `**bold**`, `*italic*` (`_` becomes `*`) |
| Strikethrough, inline code | `~~strike~~`, `` `code` `` |
| Link | `[text](url)`; a reference link is written inline, its definition left in place; `<email>` becomes a link; one with no text (`[](url)`) is kept as written, its address still renamed |
| Underline | `<u>text</u>` |
| Text colour, highlight | `<span data-color="blue">`, `<span data-highlight="yellow">` |
| Emoji | the character (`🚀`), never `:rocket:` |

- Colours are swatch names (see Colours); unknown ones are kept, uncoloured.
- Typed text is `\`-escaped where Markdown would read syntax: `*`, `_`, `[`,
  `]`, `` ` ``, `~`, `\`, `$`, a `<` opening a tag, a `&` starting an entity.
  Entities in the file (`&amp;`, `&nbsp;`) are written as their characters.
- Unknown inline HTML (`<kbd>`, a comment, an unclosed `<u>`) and an image
  inside a line of text are kept in place.

### Invisible marks

Formatting Markdown cannot express is an HTML comment on the line before the
block, e.g. `<!-- bava: color=red background=yellow -->`.

| Key | On | Meaning |
|---|---|---|
| `list=a`, `list=i` | numbered list | letters or roman numerals (elsewhere kept as written) |
| `color=<swatch>`, `background=<swatch>` | paragraph, heading, list, quote | colours |
| `color`, `background`, `icon=<emoji>` | `[!note]` callout | custom callout |
| `wrap`, `caption` | code block | wrapping; a caption under it |
| `width`, `ratio`, `align`, `caption`, `poster`, `loop`, `muted` | image, video | Images and videos |
| `embed`, `page` | image | Canvas embeds |
| `card`, `card=extended`, `description`, `icon`, `image` | link | Cards |
| `contents`, `/contents` | own line | Contents block |

- Unknown keys are kept on the block, after the known ones (`toggle` on a
  heading included: headings never fold).
- Values with spaces are quoted (`caption="Start the server"`); inside, `&`,
  `"`, `--` are written `&amp;`, `&quot;`, `&#45;&#45;`.
- A mark with nothing after it that can carry it (before a divider or kept
  block, or at the end) is kept in place.

### Callouts

A quote opening with a kind: `> [!warning]` then `> Back up first.`

- Kinds: `info`, `note`, `success`, `warning`, `error`, lowercase. Others
  (`[!tip]`, `[!NOTE]`) are kept and shown as the nearest kind, or a note.
  Some viewers draw only some kinds.
- Text after the marker is a title; `-` or `+` after the brackets is kept.
- A custom callout is `[!note]` with `color` and `icon` in its mark.
- The first block follows the marker line directly when plain text, else
  after a `>` line.

### Toggles

`<details>`, a `<summary>` line, a blank line, any blocks, `</details>`.

- The summary is plain text with `&`, `<`, `>` as entities. `<details open>`
  is kept and starts open. Content not starting after a blank line is kept as
  written.
- Folded state is never written: bava remembers it per computer; unknown
  toggles start folded unless `open`. Headings never fold.

### Code blocks

````markdown
<!-- bava: wrap caption="Start the server" -->
```go
func main() {}
```
````

- Backtick fences, three or as many as the code needs; `~~~` becomes
  backticks unless the opening line holds a backtick.
- The language is the first word after the fence, the rest of the line kept;
  none means plain text. The code is kept byte for byte.
- Indented blocks become fences; an empty block is a fence round one empty
  line.
- In a tight list an item's code block, list, quote, heading or equation
  follows its text directly; any other block after an item's first makes the
  whole list loose.

### Equations

Inline `$\pi r^2$`; blocks with `$$` on their own lines (a one-line `$$…$$`
block is rewritten that way).

- Inline TeX is kept as written; a `$` after an odd run of backslashes is TeX.
  TeX edited in bava is one trimmed line with `$` escaped. A block never holds
  a `$$` line. `$$…$$` inside a line is kept as written.

### Footnotes

`text.[^1]` and `[^1]: The note.`

- Labels are kept; a new footnote takes the next free number.
- Notes go after the last block, in order of first reference, a blank line
  apart; later paragraphs indented four spaces.
- An unreferenced note is kept, last. One whose last reference was deleted in
  bava is dropped on save.

### Contents block

```markdown
<!-- bava: contents -->

- [Goals](#goals)
  - [Beta](#beta)

<!-- bava: /contents -->
```

- Rewritten on every save; hand edits inside are replaced. Anything but one
  list between the marks is kept as written, marks included.
- Anchors: lowercase, spaces as `-`, punctuation other than `-`, `_` dropped,
  `-1`, `-2` appended to repeats. A blank line separates the list from each
  mark.

### Tables

A Markdown table while it has only a header row, cell text and alignment:

```markdown
| Name | Role   | Hours |
|------|:------:|------:|
| Ana  | Design | 12    |
```

- Alignment: `:---` left, `:---:` centre, `---:` right, `---` none. A `|` in
  a cell is `\|`, a line break `<br>`. Padding is cosmetic; edge spaces are
  not written.

HTML once it has a merged cell, a cell colour, a column width, a header column
or no header row:

```html
<table>
<colgroup><col width="120"><col><col></colgroup>
<tr><th>Name</th><th>Role</th><th>Hours</th></tr>
<tr><th>Ana</th><td colspan="2" data-background="yellow"><strong>Design</strong><br>and review</td></tr>
</table>
```

- Read: `table`, `colgroup`, `col` (`width` px), `thead`, `tbody`, `tr`,
  `th` (header row and column), `td`; on cells `colspan`, `rowspan` (whole
  numbers, 1 to 1000), `align` (`left`, `center`, `right`), `data-background` (swatch).
- In cells: `<strong>`, `<em>`, `<u>`, `<s>`, `<code>`, `<a href title>`,
  `<span data-color>`, `<span data-highlight>`, `<br>`, `$…$`, `[^label]`;
  images and other inline HTML kept as written. Entities decoded; `&`, `<`,
  `>`, `$`, `[` written as entities.

A cell holds one line of formatted text. Kept as written: an HTML table with
anything else or a grid that does not fill exactly, a Markdown table with a
row longer than its header, any table whose cells hold blocks.

### Links between pages

An ordinary link, e.g. `[Timeline](../Marketing/Launch%20plan.md#timeline)`.

- Path relative to the linking page, `/`-separated; space, `(`, `)`, `<`,
  `>`, `%`, `#`, `?`, `|`, `"`, `\`, control characters and DEL
  percent-encoded. A heading adds its anchor (as in
  the contents block); same page is the anchor alone. Text starts as the file
  name without `.md`.
- **Renaming or moving a page or folder in bava** rewrites every link to it
  and a moved page's own links: the address, and the text where it is still
  the old file name. Only what the Document reads as a link changes (an HTML
  table's `<a href>`, a reference link's definition), never code, comments,
  front matter, equations, inline HTML, HTML blocks or kept tables. A page
  changed since read is skipped and named.
- A link to a missing page is kept, shown missing. Backlinks are not stored.

### Date chips

`<time datetime="2026-10-02">2 Oct 2026</time>`

- `datetime` is `YYYY-MM-DD`; bava writes the text as `2 Oct 2026` (English)
  and keeps hand-written text until the date changes.
- Kept as written: an invalid day, or text empty or holding a tag, entity, or
  any of `*`, `_`, `` ` ``, `~`, `[`, `]`, `\`, `$`. Plain `2026-10-02` stays
  text.

### Images and videos

An image or video alone on its line, settings in the mark above:

```markdown
<!-- bava: width=large ratio=16:9 poster="demo-poster.png" loop muted caption="Demo" -->
![Demo](.bava/attachments/demo.mp4)
```

| Setting | Values | Absent means |
|---|---|---|
| `width` | `small`, `medium`, `large`, `full` (of the column) | own size, up to the column |
| `ratio` | `16:9`, `4:3`, `1:1`, cropped about the centre | own shape |
| `align` | `left`, `right` | centred |
| `caption="…"` | text under it | none |
| `poster="<file>"` | video still, a name in the attachments folder (never a path) | first frame |
| `loop`, `muted` | flags, video files only | off |

- **Type** by extension: `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`
  images; `.mp4`, `.webm`, `.mov` videos; anything else kept as written.
- **Address**: relative to the page (encoded as links) or `https://…`; a root
  path (`/…`) or other scheme is kept as written. Web images load when shown;
  web videos load a first frame and play on request. bava adds files to
  `.bava/attachments/` and rewrites addresses when a page moves or an
  attachment is renamed in bava.
- Alt text starts as the file name without extension. Nothing autoplays.
- **Online videos**: `youtube.com/watch?v=…`, `youtu.be/…`,
  `youtube.com/shorts/…`, `vimeo.com/<number>`, `loom.com/share/<id>`. They
  take `width`, `ratio` (default 16:9), `align`, `caption`; video-file
  settings are kept, unused. A youtube thumbnail is fetched when shown (others
  and offline: a placeholder). The player loads only on play: from
  `youtube-nocookie.com`, vimeo with `dnt=1`, loom as served; on macOS youtube
  opens in the browser. Other sites are kept as written.

### Canvas embeds

A canvas frame as a picture: `embed` over a `.png` in `.bava/attachments/`
(over anything else, `embed` is an unknown key).

```markdown
<!-- bava: embed=f7 page="../Engineering/Architecture.md" width=large -->
![Write path](../.bava/attachments/Architecture%20-%20Write%20path.png)
```

- `embed=<id>`: the frame's id. `page`: its page, addressed as a link, omitted
  for this page, rewritten on moves. Pages outside a Space embed only their
  own. Not counted as a link.
- Settings `width`, `align`, `caption`; no `ratio`. Alt text starts as the
  frame label.
- The picture: PNG at 2x of the frame's area with everything over it, clipped,
  on the canvas background, without the frame's border or label, in the theme
  of the moment. Named once `<page name> - <frame label>.png` (`- Frame.png`
  unlabelled), numbered if taken, never renamed; shared by all embeds of it.
- Saving a page redraws (and writes if changed) pictures of its embedded
  frames. The open page's frames draw live.
- A deleted frame's embed keeps its last picture, marked deleted, and comes
  back live with the frame. The picture stays while a page names it.

### Cards

A link alone on its line with `card` in its mark:

```markdown
<!-- bava: card=extended description="How we ship." icon="example.com icon.png" image="example.com picture.png" -->
[Release notes](https://example.com/notes)
```

- `card`: icon, text, and file size or domain. `card=extended` adds file type
  and date, or the page's description and picture. No mark: a plain link.
- Text starts as the file name or page title; the address behaves as a link's.
- Web details live in the mark (`icon`, `image` as attachment names), saved
  when made or refreshed, so opening fetches nothing. File size, type and date
  are read live, never written.
- `card` on anything else is kept as written.

### Blocks kept as they are

Anything else (unholdable tables, HTML blocks other than `<details>` and
bava's tables, link reference definitions) is read-only and written back
**byte for byte** in place; inside a list item or quote, under the container's
indent (as spaces) or `>`.

## The canvas

- **Unknown is preserved.** An unknown `type` is kept verbatim, not drawn,
  hit, selected, erased, found, snapped to, attached to or exported, and stays
  put, its `frame` unchanged, when its group or frame moves, is deleted or is
  cut. A copy of its group holds only the copied members.
  Unknown keys and values (a swatch, an arrowhead, a size) are kept; unknown
  values draw as the default. An unknown `version` is read best-effort.
- **Ids** are unique in the file and never change.
- **Bindings are ids**, never coordinates. A binding whose target is gone is
  kept, its end left in place and marked detached; the target returning
  re-attaches it.
- **Text stores its measured size** (`measuredWidth`, `measuredHeight`),
  authoritative and recomputed only when the text changes: webviews measure
  glyphs differently.

### Elements

Every element has `id`, `type`, `x`, `y`, `w`, `h`, `z`.

| `type` | Notes |
|---|---|
| `rect`, `ellipse`, `cloud` | |
| `diamond` | vertices at the edge midpoints |
| `cylinder` | database symbol |
| `hexagon` | flat top and bottom |
| `parallelogram` | slanted right |
| `document` | wavy bottom |
| `person` | head and shoulders |
| `line`, `arrow`, `stroke` | `points` |
| `text` | `text`, `measuredWidth`, `measuredHeight`; takes `color` |
| `code` | `code`, `language`, `measuredWidth`, `measuredHeight` |
| `frame` | optional `label`; takes `stroke`, `color` |
| `group` | `children`: element ids; optional `label` |
| `image` | `file`: a picture in `.bava/attachments/`, by name, never a path |
| `icon` | `icon`: a bundled or custom icon, by name, never its drawing; optional `label` |
| `table`, `class` | `name`, `rows`: a SQL table, a UML class |

The nine shapes fill their box and take `label` (plain text, not
measured), `fill`, `stroke` and `color` (label), each a colour, absent
meaning the theme's default. A label sits in the box inside its shape, clear
of curved and slanted edges (an ellipse's inscribed box, a diamond's middle
half), less an inset; it wraps there, a word too wide broken across lines.
When a label, its size or its shape's width changes, bava makes the shape's
`h` tall enough to hold it; nothing changes on open, and a label longer than
its stored `h` draws on past the shape until it is next edited.

```json
{ "id": "e4", "type": "cylinder", "x": 40, "y": 24, "w": 120, "h": 90, "z": 2, "label": "Postgres", "fill": "blue" }
```

### Colours

A value starting with `#` is a literal `#rrggbb`; anything else is a swatch:
`gray`, `blue`, `green`, `yellow`, `orange`, `red`, `purple`, `pink` (light
and dark values live in the app). Literals draw as stored in light theme; in
dark, inverted by 93% and hue turned 180 degrees. Unknown swatches and
malformed literals draw as the default and are kept.

### Style properties

| Key | Value | Absent | Elements |
|---|---|---|---|
| `strokeWidth` | 1, 2, 4 | 2 | shapes, `line`, `arrow`, `stroke`, `frame`, `table`, `class` |
| `strokeStyle` | `solid`, `dashed`, `dotted` | `solid` | as above |
| `edges` | `sharp`, `round` | `sharp` | `rect`, `diamond`, `hexagon`, `parallelogram`, `line` |
| `opacity` | 0 to 100 | 100 | all |
| `fontSize` | 16, 20, 28, 36; `code` 11, 13, 16, 20 | 20; `code` 13 | `text`, `code`, labels |
| `align` | `left`, `center`, `right` | `center` in a shape, `left` in `text` and frame labels | `text`, labels |
| `verticalAlign` | `top`, `middle`, `bottom` | `middle`; frame `top` | labels |
| `locked` | `true` (editing only) | unlocked | all |
| `angle` | 0 to 359, clockwise about the centre | 0 | all but elbow arrows |
| `frame` | id of the owning `frame` | none | all |
| `language` | highlighting language | plain | `code` |
| `closed` | `true`: last point on the first | open | `line` |
| `arrowType` | `straight`, `elbow`, `arc` | `straight` | `arrow` |
| `startArrowhead`, `endArrowhead` | arrowhead name | `none`, `arrow` | `arrow` |
| `startBinding`, `endBinding` | id of the attached element | unattached | `arrow` |
| `startAnchor`, `endAnchor` | `[fx, fy]`, 0 to 1 on the target's upright box | centre | bound end |
| `startMode`, `endMode` | `inside`: pinned at the anchor | on the outline | bound end |
| `startRow`, `endRow` | a row's name, on a bound `table` or `class` | the whole element | bound end |
| `fixedSegments` | `[{ "index": n, "start": [x, y], "end": [x, y] }]`, dragged middle segments, arrow coordinates | routed | elbow |
| `label` | text at mid-path | none | `arrow` |
| `labelPosition` | 0 to 1 along the path | middle point (odd count), else middle of the middle segment | labelled `arrow` |
| `labelDirection` | `along`: follows the path, kept readable | upright | labelled `arrow` |

Arrowheads: `none`, `arrow`, `bar`, `triangle`, `triangle-outline`, `circle`,
`circle-outline`, `diamond`, `diamond-outline`, and crow's foot `one`, `many`,
`oneOrMany`, `exactlyOne`, `zeroOrOne`, `zeroOrMany`.

### Lines, arrows and strokes

- `points` is flat `[x1, y1, x2, y2, ...]` relative to `x, y`: two ends plus
  one per bend; a stroke has every pen sample. All take `stroke`; only a
  `closed` line takes `fill` (absent: none), removed when opened.
- New arrows are written `arrowType: "arc"`, new lines `edges: "round"`.
- Straight arrows and lines have sharp corners at the points; arcs curve
  through them (straight with no bends). An elbow's `points` are its route:
  right-angled, leaving each target from its end's side, avoiding both,
  re-routed when either moves. To elbow replaces bends with the route; away
  keeps the two ends and drops `fixedSegments`.
- `fixedSegments` hold until released, only the end legs adapting; `start`
  and `end` are rewritten from `points` on every change, and an entry for the
  first, last or a missing segment is dropped. An elbow whose `points` are not
  a route is routed on open.
- A bound end sits where the line from its anchor towards its neighbour (next
  bend, else the other end) leaves the target's outline, a fixed gap clear;
  anchors turn with the target. An `inside` end sits at its anchor. An elbow
  end is never inside: it stays on its anchor's side. An anchor without a
  binding is kept, meaningless. `points` are always written, the fallback when
  a binding cannot resolve.

### Tables and classes

```json
{ "id": "e7", "type": "table", "name": "users", "rows": "id int pk\nemail text unique", "x": 40, "y": 24, "w": 240, "h": 98, "z": 4 }
```

- `rows` is kept exactly as typed, one row a line; bava reads it each time
  it draws. A blank line is skipped.
- A `table` row is `name type… keys`: the first word the column (or a quoted
  name, spaces and all: `"first name" text`), trailing words among `pk`,
  `fk`, `unique`, `unq`, `primary-key`, `foreign-key`, `primary_key`,
  `foreign_key` (any case) its keys, drawn PK, FK, UNQ; the words between
  are its type. A D2 diagram's other constraints arrive there, part of the
  type, rather than lost.
- A `class` row starts with `+`, `-`, `#` or `~` (public, private, protected,
  package) or none. With `(` it is a method, split at the first `:` after
  its `)` into name and return; otherwise a field, split at its first `:`
  into name and type. Fields are drawn above methods, each in typed order.
  From a D2 diagram, a method's `void` return is left out, as D2 draws a
  method with no return.
- `h` follows the rows and is rewritten when they change; `w` is the user's.
  They take `fill`, `stroke`, `color` (the words), `strokeWidth`,
  `strokeStyle`, `opacity`, `angle`, `locked`, `frame`.
- An arrow bound to one may name a row (`startRow`, `endRow`): a table
  column's name, a class member's name without its marker. The end sits on
  the side facing the other end at that row's middle. A row no longer there
  leaves the end on the element as a whole and is kept; it re-attaches if
  the row returns. Of two rows with one name, the first is the one.

### Pictures

```json
{ "id": "p1", "type": "image", "file": "har gow.png", "x": 40, "y": 24, "w": 200, "h": 150, "z": 3 }
```

- `file` is the attachment's name, as a video's `poster` is: moving the page
  never breaks it. Renaming the attachment in bava rewrites it in every
  page's canvas.
- The picture fills its box; resizing keeps its proportions unless Shift is
  held. It takes `opacity`, `angle`, `locked` and `frame`; no fill, border or
  label.
- A file that cannot be loaded draws as a dashed box naming it, and is kept.

### Icons

```json
{ "id": "k3", "type": "icon", "x": 120, "y": 80, "w": 64, "h": 64, "z": 7,
  "icon": "logo/postgresql", "color": "brand",
  "label": "Orders DB", "measuredWidth": 74, "measuredHeight": 18 }
```

- `icon` is `<set>/<name>`. The sets: `line` and `solid` (general icons,
  outline and filled), `logo` (product logos), `custom` (the user's own
  library, in bava's config folder, not in the Space). A name keeps
  resolving across bava releases.
- `w` and `h` are the icon's square; resizing keeps it square. Arrows attach
  to it.
- `label` is optional plain text drawn centred under the square, wrapped at
  the wider of `w` and 160; its measured size is stored in
  `measuredWidth` and `measuredHeight`, as a text's is, and all three are
  absent when there is no label. It takes `fontSize`.
- `color` (icon and label): a colour as above, or `brand` for a logo, its
  owner's colour, drawn as is in both themes. Absent: the theme's ink. A
  custom icon keeps its own colours and ignores it; if the library has a
  dark copy (`<name>.dark.svg`), a dark canvas draws that.
- It takes `opacity`, `angle`, `locked` and `frame`; no fill or border.
- A name no set holds, or a custom icon this machine's library lacks, draws
  as a dashed box naming it, and is kept.

### Frames and code

- `frame` lives on the child: one frame at most. Moving a frame moves its
  members; deleting it keeps them and clears their `frame`.
- A `code` block's width is the user's (new: 20 columns); lines wrap at the
  last space, or the edge for a long word. Height is the user's but never less
  than the wrapped code. All measured at `fontSize` (13 absent); a new size
  re-wraps. A known `language` is named on the top edge; an unknown one is
  kept, drawn plain and unnamed.

### On the clipboard

Copy and Cut on the canvas put an SVG on the system clipboard: the copied
elements drawn as Copy as SVG draws them, with the elements themselves, as
the file stores them (contents of a copied group or frame included; Cut
removes what it copied, but leaves a locked element where it is, off the
clipboard), right after the opening `<svg>` tag:

```xml
<metadata id="bava-canvas">{"version":1,"elements":[...]}</metadata>
```

The JSON is escaped for XML. Paste reads it back as elements with fresh ids,
arrows and frames pointing at the copies, but only when `version` is 1, the
list is not empty, and every element has a string `id`, a known `type` and
numeric `x`, `y`, `w`, `h` and `z`. Otherwise, a newer bava's copy included,
the clipboard pastes as text: unlike a file, the clipboard keeps nothing
bava cannot read. Any other text pasted on the canvas
becomes one `text` element, wrapped at 400 scene units when wider. A text
element whose `w` is less than its longest line is drawn wrapped at `w`, and
stays so as it is edited.

A picture element in the copy is drawn from its file's bytes, as a data
address on an `<image data-file="<name>">`. Pasted into a Space without that
file, the bytes are attached under its name (or a free one) first.

An icon element in the copy is drawn as its own paths, so other apps get a
drawing; bava pastes it back by its name, as the file stores it.

## Spaces

A folder opened as the home of its pages: folders, `.md` pages (ordinary bava
files) and a hidden `.bava/`: `space.json`, created on first open, and
`attachments/`, `templates/` and `trash/`, each created when first needed. A nested folder with its own `.bava/` is not
a Space.

### `.bava/space.json`

```json
{ "version": 1, "order": { "": ["Marketing", "Roadmap.md"], "Marketing": ["Launch plan.md"] }, "pageWidth": "wide" }
```

| Key | Value | Absent means |
|---|---|---|
| `version` | 1; newer read as far as understood | |
| `order` | per folder path (`""` top, `/`-separated): entries in the user's order; unlisted follow by name; missing dropped on next write | all by name |
| `pageWidth` | `narrow`, `wide`, `full` | the app setting |

Unknown keys kept. Written whole and atomically, one change at a time within
one bava (a second bava open on the same Space can still race it).

A file that does not parse (a merge's conflict lines, a half-synced copy)
reads as absent: pages list by name and the app's page width applies. The
next write keeps it as `space.json.unreadable-<yyyy-mm-dd-hhmmss>` beside it,
never over another copy, starts a fresh file with that change, and the
window says so once. A file that cannot be read for another reason (no
permission, a folder in its place) is an error, as before.

### `.bava/trash/`

A trashed page, folder or attachment moves unchanged to `.bava/trash/<id>/`
(opaque, unique) with an `item.json`:
`{ "path": "Marketing/Launch plan.md", "kind": "page", "deletedAt": "2026-09-27T10:12:00Z" }`

- `kind`: `page`, `folder`, `attachment` (`path` `.bava/attachments/<name>`);
  `deletedAt`: RFC 3339.
- Nothing expires. Items go when deleted, the Trash is emptied, or the Space is
  removed with "Also delete bava's data in this folder" (deletes `.bava/`).
- Restore returns to `path`, recreating folders, numbered if taken
  (`Launch plan 2.md`); a folder lands at its parent's end, contents by name.

### `.bava/attachments/`

Every file pages show or link to, one folder per Space.

- Names kept; a different file with a taken name is numbered (`logo 2.png`);
  identical bytes reuse the existing file. A nameless paste is
  `Pasted image YYYY-MM-DD HH.MM.SS.png`.
- Use is not recorded: a file no page names is unused; while any page is
  unreadable, none is. Removing media never deletes the file.
- Date modified is the date attached.
- Renamed or removed outside bava: the media shows missing and bava offers to
  relink by name.

### `.bava/templates/`

- A template is a page file, named by its file without `.md`. A group is a
  folder directly inside; deeper folders and non-`.md` files are ignored; an
  emptied group is removed.
- Addresses are relative to the template, rewritten when a page is made from
  it or it is saved from a page. A page from a template is a plain copy.
  Deleting a template is permanent.

## Not in a file

- Per viewer, in `localStorage`: `bava.view` (view mode, the Files and AI
  panes, the Files and Media sections folded, the Media section's share),
  `bava.theme`, `bava.pane-sizes` (pane widths), `bava.recents` (recent
  Spaces and files), `bava.space.expanded:<root>` (a Space's open folders),
  `bava.space.lastPage:<root>` (its last page), `bava.lastSpace` (the Space
  open last) and `bava.folds:<page>` (which of a page's toggles are folded).
  Cursor and zoom are not kept.
- Chats: one file per chat, `<data dir>/bava/chats/<Space>/<id>.jsonl`, the
  data directory being Application Support on macOS, `%APPDATA%` on Windows
  and `$XDG_DATA_HOME` (else `~/.local/share`) on Linux. `<Space>` is the
  Space's path with every byte but letters, digits, `.`, `_` and `-` written
  `%XX`, a long one cut and ended `~` and a hash. `<id>` is when the chat
  began and four random bytes. One JSON object a line, only ever added to:
  `{"v":1,"kind":...,"at":...}` with `kind` `user` (`text`, `page`, `attach`
  as `[{kind, name, path?, text?}]`), `step` (`step`), `note` (`note`,
  `args`), `reply` (`text`, `done`, `messages`: the reply's tool calls and
  answers for the next turn) or `compact` (`text`, the summary of every line
  before line `upto`). A reply's `done` holds `sent` and `received` (tokens
  over every step), `prompt` (the last step's sent tokens: how full the
  room was), `stopped` (the user stopped it), `stepLimit` (it reached its
  step limit), `paused` (it waits there for Continue), `failed` (why it
  could not be had), `released` (the pages it gave back at its end),
  `model` (the model that wrote it) and `code` (what kind of failure
  `failed` is); `paused`, `failed`, `released`, `model` and `code` are left
  out when empty. A line cut short by a crash is skipped; a newer
  bava's keys stay because no line is written twice. A Space moved outside
  bava leaves its chats where they are. Deleting a chat removes its file;
  a chat replying or holding pages is not deleted until it stops.
- Credentials: the OS secret store, under the service `com.tharabyte.bava`:
  the Keychain on macOS; Credential Manager on Windows, a value over 2,560
  bytes kept in parts (`<name>`, `<name>#1`, ...), the first noting how
  many. Inside Flatpak, `keys.sealed` beside the settings: JSON
  `{"version":1,"nonce":...,"sealed":...}`, the names and values sealed
  with AES-GCM under a key drawn (HKDF-SHA256) from the Secret portal's
  secret for bava, a fresh nonce on every write, readable by its owner only.
  Linux outside Flatpak keeps no credentials.
- Folders and files the user allowed bava to reach, inside a sandbox
  (Flatpak's, or the Mac sandbox, which is not shipped but kept so a
  sandboxed build still works): `access.json` beside the settings, each a
  path and, in the Mac sandbox, a security-scoped bookmark. Deleting it
  only means choosing them again. The Mac download is not sandboxed and
  keeps none.
- Settings: `settings.json` in bava's config folder, `bava/` in the
  platform config directory (inside a sandbox, under that sandbox's own
  home: `~/.var/app/com.tharabyte.bava/config/bava` in Flatpak).
  A missing, unreadable or malformed file reads as the defaults; a value
  that makes no sense reads as its default (`autosaveDelayMs` zero or less
  as 1000, else out of range as the nearest end; an `activeModel` no
  model has as `local`). Saving writes the file whole and atomically. Keys
  bava does not know, at the top and inside each `onlineModels` entry
  (matched by `id`), are kept after the known ones; a value read as its
  default is written back as it was unless changed. A file that does not
  parse is kept as `settings.json.bad` before the next save. Keys:

  | Key | Value | Default |
  |---|---|---|
  | `debounceMs` | quiet period before a D2 render, ms, read at each render; no upper bound | 250 |
  | `layoutEngine` | `tala`, `dagre`, `elk` | `tala` |
  | `autosave` | `off`, `afterDelay`, `onFocusChange` | `off` |
  | `autosaveDelayMs` | 200 to 60,000; zero or less reads as 1000, else the nearest end | 1000 |
  | `verboseLogging` | bool | false |
  | `arrowBinding` | bool | true |
  | `midpointSnap` | bool | true |
  | `objectSnap` | bool | false |
  | `pageWidth` | `narrow`, `wide`, `full` | `wide` |
  | `allowAgents` | bool | false |
  | `agentPort` | 1024 to 65535 | 7341 |
  | `agentIdleMinutes` | minutes an agent may make no call before it is let go, 0 to 1440; 0 is never | 0 |
  | `modelWaitSeconds` | how long connecting, listing models and checking a key wait for an answer, 1 to 600; a chat reply is not bounded | 10 |
  | `allowAIEdits` | bool | false |
  | `localApp` | `ollama`, `lmstudio`, `other` | empty (none set up) |
  | `localAddress` | where that app listens | empty |
  | `localModel` | the model chats use | empty |
  | `localRoom` | tokens a chat may hold | 4096 |
  | `localRoomSet` | bool: the user typed `localRoom` | false |
  | `localSees` | `yes`, `no`, `unknown` | `unknown` |
  | `onlineModels` | `[{id, name, service, address, model, room, roomSet}]`, never a key; each key is in the password safe as `online:<id>`. An entry without `id` is dropped; a `room` of zero or less reads as 128,000 | none |
  | `aiConsent`, `aiConsentAt` | bool; RFC 3339 | false; empty |
  | `activeModel` | `local` or an online model's id | `local` |
- Logs: `~/Library/Logs/bava` on macOS, `%LOCALAPPDATA%\bava\logs` on
  Windows, `$XDG_STATE_HOME/bava/logs` (else `~/.local/state/bava/logs`) on
  Linux. If that folder cannot be used, `bava/logs` in the platform cache
  folder; failing that, the session is not logged.
- The custom icon library: `icons/` in bava's config folder, beside
  `settings.json`, shared by every Space.
  Plain SVG files, `<name>.svg` and its dark copy `<name>.dark.svg`, added
  cleaned; `icons/.trash/` holds deleted ones. A page names a custom icon
  (`custom/<name>`) and never carries it.

`.d2` files are not opened as diagrams, are left out of a Space's list, and
are never written.

Every format change ships with a round-trip test (write, read, compare)
covering unknown keys and elements.
