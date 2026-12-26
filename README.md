# bava

Documents and diagrams, as plain files on your computer.

bava is a desktop app for writing pages and drawing on a canvas, side by
side, in the same file. It works offline, keeps everything as Markdown in
folders you choose, and has no account, no sync and no telemetry.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/both-dark.png">
  <img alt="bava showing a page about a shop's architecture beside its canvas: frames for customers, the shop and partners, joined by labelled arrows" src="docs/images/both-light.png">
</picture>

## What it does

**Pages.** A page is written as formatted text: headings, lists, to-dos,
tables, callouts, toggles, code with highlighting, equations, footnotes,
dates, pictures, videos and link cards. Pages link to each other, and each
page lists the pages that link to it.

**A canvas beside every page.** Place, draw and connect anything, anywhere:
shapes, arrows that stay attached when you move things, frames, pen strokes,
text, code, pictures and icons. Snap to other elements when you want to.
Show the page, the canvas, or both.

**Diagrams from code.** Write a diagram as D2 code and bava lays it out once
into ordinary shapes and arrows you then edit by hand. SQL tables and UML
classes are typed as lines, and arrows can join their rows.

**Spaces.** A Space is a folder of pages with a shared media library,
templates and a trash. Import pages and folders; export a page as PDF or a
Markdown zip, a canvas as PNG or SVG, and a whole Space.

**AI, only if you want it.** Chat with a model running on this computer, or
an online model with your own key, kept in your system's password safe. Or
let an AI agent you already run connect to bava on this computer to read
and edit your Space: bava serves it as an MCP server, you talk to the agent
in its own app, and bava's AI pane shows each step it takes. Nothing is
sent anywhere you did not choose.

<table>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/canvas-dark.png">
        <img alt="A checkout flowchart on the canvas" src="docs/images/canvas-light.png">
      </picture>
      <p align="center">A flowchart on the canvas</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/tables-dark.png">
        <img alt="Five SQL tables joined by crow's-foot arrows" src="docs/images/tables-light.png">
      </picture>
      <p align="center">SQL tables joined row to row</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/document-dark.png">
        <img alt="A page with a callout, a to-do list and a table" src="docs/images/document-light.png">
      </picture>
      <p align="center">A page on its own</p>
    </td>
    <td width="50%">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/palette-dark.png">
        <img alt="The command palette open over a roadmap page, searching for export" src="docs/images/palette-light.png">
      </picture>
      <p align="center">Every command, one shortcut away</p>
    </td>
  </tr>
</table>

## Why plain files

- **Your files are the source of truth.** A page and its canvas are one
  Markdown file, readable and diffable in any editor and easy to keep in
  git. The format is documented in [`docs/file-format.md`](docs/file-format.md).
- **No service of ours.** No accounts, no sync, no telemetry, no crash
  reporting, no update check. bava goes online only for what you or your
  pages ask for: a picture or video from the web, a card for a web link, or
  an online model you set up.
- **Desktop only.** macOS, Linux and Windows.

## Install

Download bava from this repository's
[Releases](https://github.com/tharabyte/bava/releases):

| System | Download |
|---|---|
| macOS 13 or newer, Apple silicon and Intel | `bava.dmg` |
| Windows 10 or 11, 64-bit Intel or AMD | `bava-amd64-installer.exe` |
| Ubuntu 24.04, Debian 13, or newer | `bava.deb` |
| Fedora 40 or newer | `bava.rpm` |
| Another 64-bit Intel or AMD Linux | `bava-x86_64.AppImage` |

The downloads are not signed with a paid certificate, so your system asks
before it opens one the first time:

- **macOS:** drag bava onto Applications and open it. macOS says it could not
  check it. Then go to System Settings ▸ Privacy & Security and choose
  **Open Anyway**.
- **Windows:** on "Windows protected your PC", choose **More info**, then
  **Run anyway**.
- **Linux, the AppImage:** allow it to run first:
  `chmod +x bava-x86_64.AppImage`.

bava does not look for updates: you download a new version by hand. Your
Spaces and settings stay as they are.

## Building from source

[`docs/setup.md`](docs/setup.md) lists the tools bava needs on macOS, Linux
and Windows, and says how to build, run and test it.

## Docs

For people reading or changing the code:

- [`docs/setup.md`](docs/setup.md): how to build, run and test bava
- [`docs/file-format.md`](docs/file-format.md): what bava writes to disk
- [`docs/ipc.md`](docs/ipc.md): the calls between the Go side and the window
- [`docs/shortcuts.md`](docs/shortcuts.md): keyboard shortcuts
- [`docs/decisions.md`](docs/decisions.md): decisions and why
- [`docs/testing.md`](docs/testing.md): how bava is tested
- [`docs/design.md`](docs/design.md): where the look is kept and how it stays current
- [`docs/release-checklist.md`](docs/release-checklist.md): what a person checks before a release

## Licence

Apache-2.0. See [`LICENSE`](LICENSE) and [`NOTICE`](NOTICE). The licences of
everything bava is built with are in the app, under About ▸ Licences.
