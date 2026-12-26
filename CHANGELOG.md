# Changelog

## 1.0.0

This is the first version of bava: documents and diagrams, as plain files on
your computer, working offline with no account, no sync and no telemetry. The
downloads are not signed with a paid certificate, so macOS and Windows ask
before they open one.

### New

- **Pages** of formatted text, kept as Markdown: tables, to-dos, callouts,
  code, equations, pictures, videos and link cards. Pages link to each other,
  and carry tags.
- **A canvas beside every page**: shapes, arrows that stay attached, frames,
  pen strokes, text, code, pictures and icons.
- **Diagrams from D2 code**, laid out once into ordinary shapes and arrows you
  then edit by hand. SQL tables and UML classes too.
- **Spaces**: a folder of pages with its media, templates and trash.
- **Import** pages, folders and zips. **Export** a page or a Space as PDF or a
  zip, and a canvas as PNG or SVG.
- **AI, only if you want it**: a model running on your computer, an online
  model with your own key, or an agent you already run, connected to bava on
  this computer. On Linux, saved keys need the desktop's password store, as
  GNOME and KDE have. Without one, a key lasts until bava quits.
- **What goes online**: a picture or a video a page shows from a web address
  loads from that site when you open the page, and so does a YouTube video's
  still picture. An online video's player loads when you press play, and a link
  card fetches when you add or refresh it. Nothing else goes online unless you
  set up an online model.
- **`bava.dmg`** is for macOS 13 or newer, Apple silicon and Intel. The first
  time, drag bava onto Applications and open it. macOS says it could not check
  it. Then go to System Settings ▸ Privacy & Security and choose
  **Open Anyway**.
- **`bava-amd64-installer.exe`** is for Windows 10 or 11, 64-bit Intel or AMD.
  The first time, on "Windows protected your PC", choose **More info**, then
  **Run anyway**.
- **`bava.deb`** is for Ubuntu 24.04, Debian 13, or newer. Install it, then
  open bava from your applications.
- **`bava.rpm`** is for Fedora 40 or newer. Install it, then open bava from
  your applications.
- **`bava-x86_64.AppImage`** is for another 64-bit Intel or AMD Linux. Allow it
  to run first: `chmod +x bava-x86_64.AppImage`. Then open it.
- **`SHA256SUMS.txt`** has each download's checksum.
- **New versions** are on the
  [Releases page](https://github.com/tharabyte/bava/releases): bava does not
  look for updates.
- **Something wrong?** Choose Help ▸ Report Issue in bava, or
  [open an issue](https://github.com/tharabyte/bava/issues/new).
