# Release checklist

What no automated test can see, checked by a person before each release.
Run it in full on the three downloads, in both themes unless a line says
otherwise: the disk image on macOS, the installer on Windows, and the
AppImage, `.deb` or `.rpm` on Linux. Write the date and the build at the top
of your notes. A change that adds something only a person can check adds its
line here, in the same change.

A **keyboard pass** means Tab order, arrow keys, Enter and Escape: a focus
ring always shows, and Escape closes and hands the keys back to what opened
it.

## Before you start

Start bava as if it had never run:

- **macOS:** delete `~/Library/Application Support/bava` (settings,
  chats, custom icons), `~/Library/Logs/bava`, `~/Library/Caches/bava` if
  there, and `~/Library/WebKit/com.tharabyte.bava` (the window's own storage).
- **Windows:** delete `%APPDATA%\bava` (settings, chats, custom icons),
  `%LOCALAPPDATA%\bava` (logs) and `%APPDATA%\bava.exe` (the window's own
  storage).
- **Linux:** delete `~/.config/bava` (settings, custom icons),
  `~/.local/share/bava` (chats and the window's own storage),
  `~/.local/state/bava` (logs) and `~/.cache/bava` if there. Where an `XDG_`
  variable moves one of these, delete it there.
- **Saved keys:** on macOS delete the `com.tharabyte.bava` items in Keychain
  Access; on Windows delete them in Credential Manager; on Linux delete the
  entries named "bava" in the desktop's password app.

## Downloads

On each download; a line naming a system is for that system only.

- [ ] Linux: the `.deb` and the `.rpm` each install with the packages they need and put bava, with its icon, among the applications; the AppImage starts once it is allowed to run. CI never installs the `.rpm`: open a Space and a page in it.
- [ ] macOS: the disk image opens on a plain light window with bava and Applications side by side, both names readable in light and dark; bava dragged onto Applications starts from there.
- [ ] Windows: from an account without administrator rights, the installer runs to the end and never asks for one; the panda is at the left of its first and last page.
- [ ] Windows: on a computer without the WebView2 Runtime, the installer fetches it and bava opens.
- [ ] Install an older version, change a setting, then install this one over it: bava opens with the setting and the Spaces as they were. On Windows, pick a folder of your own for the older version: this one offers the same folder.
- [ ] Remove bava the system's own way: it is gone from the applications, and the Spaces and settings are still on disk.
- [ ] Windows: install into a folder, make a Space inside that folder, then remove bava: `bava.exe`, `uninstall.exe` and the shortcuts are gone, and the Space is whole. With nothing else in it, the folder goes too.
- [ ] Open Space, pick a folder, quit, reopen: the Space opens without asking again.
- [ ] Move or rename a recent Space's folder: it reads "Can't open: find it again"; choosing it opens the folder dialog where it was; picking it restores it; Remove still removes it.
- [ ] A card for a file outside the Space reads "Outside this Space"; opening it asks for that file once, then opens it, and not again until bava quits.
- [ ] Drop a picture from elsewhere onto a page: it shows, and still shows after a relaunch.
- [ ] Export a PDF and a zip to Desktop: both files are written.
- [ ] Linux: the folder and file dialogs are the system's own.
- [ ] Windows: in a Space, ask an agent to read or move `BAVA~1` (the short name `dir /x` shows for `.bava`), and open `/bava-file/?path=BAVA~1/...` from a page link: each is refused.

## Spaces and files

- [ ] New Space, Open Space, and switching between two with the switcher each land in the right place.
- [ ] Create, rename, reorder, move into a folder and duplicate pages and folders in the tree.
- [ ] Delete an item, restore it into a folder that was itself deleted, then empty the Trash.
- [ ] Quit and reopen: bava returns to the last Space and page.
- [ ] With autosave off, type on a page, then quit from the menu, with ⌘Q or Ctrl+Q, and by closing the window: each asks Save, Discard or Cancel; Cancel keeps bava open with the words; Discard quits; Save saves, then quits. On macOS also quit from the Dock. A second quit while it asks quits anyway.
- [ ] With autosave on, type on a page that has a file, then quit: bava saves and quits without asking.
- [ ] Rename a page in Finder or Explorer, come back: bava follows the change.
- [ ] Remove a Space from the start screen with "also delete data" on: its `.bava` folder is gone from disk.
- [ ] File ▸ Open Recent in the native menu lists recent Spaces and files, and each opens.
- [ ] Keyboard pass: the Space tree, switcher, start screen, Trash, Space settings and the section tabs.

## Page

- [ ] Type, save, reopen: the page is as it was.
- [ ] With a page open, change it in another editor and come back: bava says the file changed on disk, and both Reload from disk and Keep mine do what they say.
- [ ] Keyboard pass: the `/` menu, the bubble (Alt+F10 in, arrows along, Escape back), the block handle, the page's ⋯ and right-click menus, and the find bar (⌥⌘F lands in Replace).
- [ ] Tags by keyboard: chips, their remove buttons, Add tag, the suggestions, Backspace in an empty field reaches the last chip.
- [ ] Filtering a large Space by tags stays quick.
- [ ] Templates: Add ▸ New page from template and a folder's right-click submenu work; a template with a canvas can be edited, words and canvas, then Done.
- [ ] A canvas embed in the page redraws about a quarter second after drawing beside it, and after a theme change.
- [ ] Clicking an embed opens Both, with its frame selected and centred; the frame picker works by keyboard.

## Canvas

- [ ] Dragging and panning stay smooth with a few hundred elements.
- [ ] Rotate with and without Shift: Shift snaps the angle.
- [ ] Resize against other shapes with snapping on: it snaps; ⌘ moves freely. Alt+S ticks the menu item.
- [ ] Hover the selection toolbar: each tooltip shows.
- [ ] Double-click a line, and ⌘ double-click an arrow: both enter point editing; Shift-click, Alt, ⌘D and dragging a segment work there; Canvas ▸ Edit Points (⌘Enter) enters it from the menu too.
- [ ] Arrow ends dropped on overlapping shapes, a locked shape and into a frame attach as expected; an attached arrow follows rotate, resize and nudge.
- [ ] Text at a free arrow end, and "along" labels on vertical and leftward arrows, sit right.
- [ ] A styled label looks the same while typing and after.
- [ ] Type a long label into a rectangle, an ellipse, a diamond and a cloud: each grows taller as typed, the text inside its shape, in both themes; a long address breaks across lines.
- [ ] Mid-drag, raise a system alert, switch apps, or let a gesture take over (a trackpad's swipe, a touchscreen's palm): the drag ends where it was, on each system.
- [ ] View ▸ Zoom to Fit (⇧1) and Zoom to Selection (⇧2) fill the canvas with the drawing and with the selection.
- [ ] A code block of several lines stays visible while typing and fits after Escape.
- [ ] Canvas ▸ Diagram ▸ D2 Diagram: the preview keeps up while typing; switching engine visibly changes it; dragging a container brings its contents; a shape recolours.
- [ ] Arrow heads and labels match between the canvas and an export.
- [ ] By eye: line stubs, side dots, rounded corners, the anchor disc, cursors, a code block's bottom edge.
- [ ] Submenus: the highlight in light theme, and moving between them by mouse.
- [ ] While dragging a shape, an `x · y` readout shows below it and clears on release.
- [ ] Copy shapes and an arrow between them in one bava window, paste in another: the same shapes, the arrow attached; on each system.
- [ ] Paste text from a browser and from an email app onto the canvas: one text element, its lines kept, a long paragraph wrapped.
- [ ] Copy shapes, then paste into a vector drawing app: the picture shows.
- [ ] Canvas ▸ Copy as ▸ PNG and ▸ SVG, pasted into another app (an image editor, a document): the picture shows.
- [ ] Drop a picture from the Finder, Explorer and a Linux file manager onto the canvas: it lands where dropped; a PDF dropped there stays out.
- [ ] Paste a screenshot onto the canvas; drag a picture from Media onto it; Canvas ▸ Picture.
- [ ] A canvas picture in a PDF export and in a frame embed; copy shapes with a picture into another Space and it comes along.
- [ ] Rename a picture in Media: every canvas showing it follows.
- [ ] + ▸ Diagram ▸ SQL table and UML class: place one, type rows, Escape; it grows with its rows; dark theme too.
- [ ] An arrow dropped on a table's row attaches there; typing a row above it moves the end with its row.
- [ ] A D2 diagram with `sql_table`, `class` and a column-to-column link arrives as tables, a class and an arrow on both rows.
- [ ] A table and a class in a PDF export and a frame embed.
- [ ] Canvas ▸ Icon and + ▸ Icon: General, Logos and Custom tabs, search, arrow keys and Enter place an icon; the grid scrolls on to more.
- [ ] Icons stay sharp at 400% zoom, and in a PNG export at 3x.
- [ ] A logo set to Brand keeps its colour in dark theme; a line icon in ink turns light with the theme.
- [ ] An icon's label: double-click to type, centred under it; a new size re-wraps it.
- [ ] Icon ▸ Custom ▸ Add icons: the system's file dialog takes SVGs; an SVG with a script or a remote picture is added without them; Show folder opens the library; a file dropped there by hand shows next time Custom opens.
- [ ] A custom icon with `name.dark.svg` beside it switches copies with the theme, on the canvas and in a dark export.
- [ ] Rename and Delete from a custom icon's right-click menu; a deleted one is in the library's `.trash` folder.
- [ ] Type D2 in the D2 diagram's editor and in a canvas code block set to D2: colours in both themes, Enter indents inside `{`, a typed `}` lines up, brackets and quotes close, ⌘/ comments; in the dialog ⌘Enter inserts and ⇧⌥M (Shift+Alt+M on Windows and Linux) lets Tab leave the editor.
- [ ] A D2 diagram with `icon: server`, an icon address and one bava lacks: the first two arrive as icons with their labels and arrows, the last stays a box and is named under the preview; no request leaves the machine (watch the network).

## Media

- [ ] macOS: a video shows its first frame until play, then plays in place.
- [ ] A YouTube card shows its thumbnail and opens in the browser; other online videos play in the page.
- [ ] Keyboard pass: the Media section (rows, Enter) and the Media dialog's grid (arrows).
- [ ] Dropdowns and ⋯ menus inside dialogs (Media's Type and Sort, Tags' Sort, the Tags and Templates menus) open, take keys and give focus back.

## Export

- [ ] Save dialogs suggest `<page>.pdf` and a sensible zip name.
- [ ] A page's PDF looks like the screen: fonts, pictures, equations, code, tables, callouts; dark fills to the edge; page numbers at the bottom centre of every page, the page itself showing under them; the Canvas on its own sheet.
- [ ] A Space's PDF: the contents' numbers match the sheets, bookmarks nest folders over pages, dark contents, page numbers.
- [ ] A Space's PDF of pages not open: attached arrows end at their shapes' edges; a tall or wide Canvas stays on one sheet; embeds of other pages' frames likewise.
- [ ] A large Space's PDF counts "Drawing N of M", Cancel stops it, and the window stays usable.
- [ ] Unzip a Space zip and open it as a Space: pages, pictures, templates and settings are all there.
- [ ] Keyboard pass: Export page, Export Space and their PDF settings, and File ▸ Export.
- [ ] A large Space's zip counts "Writing N of M", and Cancel leaves no file; a Space's PDF says "Printing N pages", and Cancel leaves no file.

## Import

- [ ] File ▸ Import ▸ Folder and ▸ Files open the system's own dialogs (Files offers pages and zips only), and a folder's right-click Import does too.
- [ ] Import a folder of notes with pictures from elsewhere on disk: bava asks about those, by where they are; Copy in: it lands whole, its pictures show, and its links between pages still work. Leave out: only the pictures from elsewhere are missing.
- [ ] Import one page whose picture is beside it: bava asks about the picture, and it shows after Copy in.
- [ ] Quit while bava asks about pictures from elsewhere, then open the Space again: the pages are there, and the pictures that came with them show.
- [ ] Import the same folder again: it comes in numbered, and nothing is overwritten.
- [ ] Import a Space's zip into another Space: pages, pictures and templates arrive; the Space's own settings are untouched.
- [ ] A large import counts "Importing N of M", the window stays usable, and Cancel leaves the Space as it was.
- [ ] Escape while importing, writing a zip or printing stops it; the dialog stays until it has stopped, then the status bar says it was cancelled.
- [ ] Import a zip made on a Linux machine holding "Plan: Q4.md" and both "A.md" and "a.md": the first is listed as left behind, the others come in as "A" and "a 2".
- [ ] Keyboard pass: the Import dialog, Into, Import and Cancel, and the question about pictures from outside.

## Search

- [ ] ⇧⌘F and File ▸ Search open the palette.
- [ ] Keyboard pass: the palette, the page's find bar and the Canvas's (⌘F).
- [ ] ⇧⌘P (Ctrl+Shift+P) opens the command palette on each system, in the page, on the canvas and in the code editor; Undo run from it undoes where you were typing; a command that cannot run now is not offered.
- [ ] Searching a large Space is quick and shows at most 50 rows.

## Menus and keys

- [ ] Windows and Linux: the native menus show and every item works, punctuation shortcuts included (⌘, ⌘= ⌘- ⌘/ ⇧⌘[ ⇧⌘]).
- [ ] ⌘Z undoes in whichever editor has focus; Cut, Copy and Paste work on the canvas, the page and in a text field.

## Look

- [ ] The look on each system's webview, both themes; mono labels, sizes, dates and counts at real size.
- [ ] Icons at 16px (Finder list, Windows taskbar, Linux launcher) and 1024px.
- [ ] The mark in the title bar, the empty state and About.
- [ ] Theme set to Follow system: change the system's theme while bava runs, and bava follows at once.

## Your own agent

- [ ] With Allow agents on, an agent you run (such as a coding assistant's MCP client) connects with the address and code AI settings show, on each system; with a new code, it is turned away until given the new one.
- [ ] The agent reads, claims and changes a page that is open and one that is not; the open page goes read-only with the bar, the tree mark and the pane's list; Stop gives it back with the changes kept; ⌘Z on each page takes them back, the closed one after opening it.
- [ ] Canvas text the agent adds to a closed page looks the same once the page is opened as the same text typed by hand.
- [ ] With another program on the agent port, AI settings say the port is in use and offer to choose another; a new port works.
- [ ] macOS and Windows: the Keychain or Credential Manager keeps the code across a restart; on first use a Mac may ask once to allow bava its own item.
- [ ] Linux: the desktop's password store keeps the code across a restart. With no store running, AI settings say the code lasts until bava quits, and after a restart they show a new one.

## A model on this computer

- [ ] With Ollama and with LM Studio running a model, AI settings connect at the usual address, list the models, and show the room each app reports; Other with llama.cpp's server reads its room too. Nothing is called before Connect.
- [ ] A chat in the AI pane streams its reply, shows the steps, stops on Stop, and keeps the chat in Chats after a restart; a folder attached before the restart asks to be picked again.
- [ ] Asked to change a page, the model claims it, the bar shows, the changes land, the summary lists them, and ⌘Z takes the reply's changes back in one step.
- [ ] A picture goes to a model that sees (such as a vision model in Ollama) and is left out, with the note, for one that does not.
- [ ] A long chat with a small room (set Room to 2,048) shows "Summarised earlier messages" and carries on; the app never cuts the chat silently.

## Tasks of several steps

- [ ] A long job ("document this Space") stops at 20 steps with Continue; the pages it holds stay held; Continue carries on, and the summary comes once, at the end. Stop, and a new message, each end it and give the pages back.
- [ ] "Tidy this Space" with a locked page in it: the AI makes folders, renames and moves pages, every link to them still opens its page, the locked page is skipped and named, and Trash is never emptied.
- [ ] ⌘Z in the Files tree takes back the AI's last move with its links, and again for the one before.

## Online models with your key

- [ ] With a real key for each of OpenAI, Anthropic and Google, Check key lists the models; a chat answers, names its model and shows its tokens; on each system.
- [ ] One more service from the list (Other, pointed at any service that speaks the common format, or one of the rest) checks its key and answers a chat.
- [ ] A wrong key, a spent quota and no connection each show their own words in the chat; the key appears in none of them, nor in bava's log.
- [ ] After adding a model, the key is in the Keychain (macOS), Credential Manager (Windows) or the desktop's password store (Linux), and on no system in a plain file; Remove and Withdraw take it out of each.
- [ ] Linux, on GNOME and on KDE: after a restart, a chat with an online model answers without the key being typed again. With the store locked, the desktop asks to unlock it: yes, and the chat answers; no, and the chat says the store is locked.
- [ ] Linux: with the store locked, add a model and say no: AI settings say keys last until bava quits, and the model answers until then.
- [ ] Linux: with the store locked and several models added, Withdraw asks to unlock it once; a no keeps the models, and says why.
- [ ] Linux: with KeePassXC as the password store, bava asks for access at most once in a run, however many messages are sent.
- [ ] Withdraw asks first, then the models go from AI settings and the message box answers with the model on this computer.
- [ ] In the Model field, typing filters the list and Enter picks the first match, on each system's webview; a click elsewhere or Escape puts the chosen model back.
- [ ] Edit on an online model lists its models without asking for the key, saves a new name and model, and the chat goes on answering with it.
- [ ] Copy on a chat error puts the message, the model and the service on the clipboard; pasted, it holds no key.
- [ ] A chat is deleted from its row and from the AI menu after the confirmation, and is gone after a restart; while it replies, Delete is unavailable and says why.

## Logs and errors

- [ ] In a release build, a forced Go panic and a frontend exception both land in the log folder.
- [ ] With several errors queued, Escape dismisses one and the next still shows.
- [ ] Help ▸ Report Issue opens a new issue in the browser, naming this version and system, with nothing sent before you submit it.
- [ ] Help ▸ Open Logs Folder opens the log folder in the system's file manager; Help ▸ Copy Diagnostics puts a report on the clipboard that holds no file names or page text.

## Release build

- [ ] About names the version being released, and its Licences button shows the list, which scrolls to its end by mouse and by keyboard.
