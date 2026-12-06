# Wails

Traps in Wails v3 and the native shell, checked against v3.1.0.

## v3 only, pinned
`v3/pkg/application` and `v3/pkg/events` only; never v2 `runtime` or the alpha docs
(`v3alpha.wails.io`). The tag is pinned in `go.mod`; never float it, and never
take a nightly. `@wailsio/runtime` is pinned to the same version
(`frontend/tooling/wails-pins.test.ts`).

## Build the frontend before any Go command
`main.go` embeds `all:frontend/dist`, which is gitignored. On a clean checkout
every Go build fails with `pattern all:frontend/dist: no matching files found`.
A stale local `dist/` hides it.

## Linux is GTK4, not GTK3
Install `libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev libglib2.0-dev
libx11-dev` (X11 for global shortcuts, which Wails compiles in on Linux).
GTK3 is opt-in behind the `gtk3` tag. `wails3 doctor` lists both variants'
packages; the build tags are the authority.

## Menu role items need a running application
`AddRole` panics outside a running app. Build menus after `application.New`;
in tests pass `menu.Options{AddRole: …}` a no-op.

## Windows needs `UseApplicationMenu`
It defaults to false and Windows does not fall back to the app menu, so
without it there is no menu bar (`TestWindowUsesTheApplicationMenu`).

## Native accelerators: letters, digits, F-keys only
Windows matches by virtual-key name, so `CmdOrCtrl+=` shows but never fires.
A punctuation shortcut is a spec `shortcut` handled by the page
(`TestNativeAcceleratorKeysArePortable`).

## Native roles bind keys you did not write
Hide, Hide Others, Quit, Close Window, Minimise, Full Screen: recorded in
`RoleAccelerators` and read per platform through `RoleAccelerator`
(`internal/app/menu/spec.go`); Full Screen is `⌃⌘F` on macOS and `F11`
elsewhere. **The `Delete` role binds
bare Backspace: never use it.** Cut, Copy and Paste roles never reach a canvas,
so those are commands.

## Menu shortcuts never reach the page as keys
A bound accelerator is consumed by the menu. Handle it as `menu:command` and
remove it from every JS keymap, or it runs twice or not at all.

## Native menus change on the main thread only
macOS AppKit menus crash when changed off the main thread. Every change from a
bound call goes through `application.InvokeSync` (`MenuService.onMain`).
`Menu.Update` rebuilds the whole menu: only on structural change.

## Native menus are unverified on Windows and Linux
CI dispatches `menu:command` in the page, never a native item or key. A report
there that a menu item does nothing is a plausible bug.

## A stale Assets.car keeps the template icon
`CFBundleIconName` resolves through `Assets.car` and wins over `icons.icns`.
bava ships neither; `wails3 update build-assets` can restore the key
(`TestNoAssetsCarShipsSoMacOSUsesTheIcns`).

## `wails3 generate icons` takes one input for every platform
macOS and Windows need different masters: run once per platform, passing an
empty filename (`-windowsfilename ""`) to skip the other.

## The macOS title bar draws over the page
`MacTitleBarHidden` puts the traffic lights over the webview; the title bar
reserves room with `--size-titlebar-inset-start` under
`:root[data-platform='darwin']`.

## Only Windows aligns a tab in a menu label
`Label\tHint` hints go in labels on Windows only. On macOS a punctuation key
without Shift or Option may be native (`nativeOn: ["darwin"]`), and the page's
matcher must stand down.

## The default PanicHandler exits
bava's `app.PanicHandler` logs, emits `app:error` and carries on, except inside
`InvokeSync*` (the caller would block forever, so it exits). Window-event and
event hooks are not recovered; the next launch reports via the session marker.

## Webview crash events are macOS-only
Only `mac:WebViewWebContentProcessDidTerminate` exists; Windows and Linux show
a blank window. Re-check at every Wails bump.

## Shutdown runs in more than one place
On macOS `Run` never returns: shutdown belongs in `Options.PostShutdown` or
`OnShutdown` (`TestPostShutdownClosesTheSession`). On Windows the last window
skips both and `Run` returns, so repeat it after `Run`, idempotently.

## Files reach the page through the asset server
Files the page shows reach it through `/bava-file/` (`app.FileRoute`), never
base64; it checks each request against `app.OpenedFolders`, and new file kinds
go through it. Two bound calls carry base64 by design: `ClipboardImage` (bava
reads the image itself, as Wails' clipboard reads text only) and
`ExportService.Save` (bytes the page drew).

## PDF printing reaches into Wails on Windows
`internal/pdfprint` reads unexported `WebviewWindow.impl` and its `chromium`
to call `Page.printToPDF`. At every Wails bump, CI's `export-proof` walk is the
check.

## A cancelled call never hears from Go
A bound call's own `cancel()` rejects its promise at once (a `CancelError`)
and drops whatever Go returns, while Go may still be undoing. A long task the
user can stop takes a `run` name instead, and `SpaceService.Cancel(run)`
(`space.go`, through `Runs.Stop` in `runs.go`) stops it: the call then answers
how it really ended.
