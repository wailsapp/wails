# Wails native GPU host

This nested module attaches FluidUI to a real Wails `application.App` window.
Linux uses a GTK4 `GtkGLArea` with hardware OpenGL or OpenGL ES; macOS attaches a
CAMetalLayer to each content NSView; iOS attaches one to a view in the Wails
view controller, inside the safe area, and turns touches into touches; Android
draws with OpenGL ES in a GLSurfaceView that replaces the activity's WebView;
Windows
uses one Direct3D 11 device with a DXGI swapchain per HWND. Wails owns the window, services, events and
menus. Native content creates no WebKit view, GLFW window or bitmap presentation
bridge. The root FluidUI module remains independent of Wails.

## Prepare and run

From `fluidui/`, prepare the pinned renderer and text-shaping dependencies:

```sh
cd wailsui
go mod download
go test ./...
```

Linux needs Go 1.26.5+, Python 3, a C compiler, GTK 4.12+ and WebKitGTK 6.0 development
packages (the Wails application package also supports ordinary webview windows).
macOS needs the Xcode Command Line Tools. Run in a logged-in desktop session.
Windows also supports `CGO_ENABLED=0`, and so does Linux with `-tags purego`: that
host needs GTK 4.12+ installed where it runs and no C compiler or development packages
to build. macOS builds with `CGO_ENABLED=0 -tags purego` too.

For a complete application, generate the Wails `fluidui` template. The
higher-level `github.com/wailsapp/wails/v3/pkg/fluidui/window` API builds a renderer from a
retained `View`, with embedded primary fonts selectable through `View.FontData`.
The low-level adapter is available for custom game sessions:

```go
app := application.New(application.Options{Name: "My app"})
window, err := wailsui.NewWindow(app, wailsui.Options{
    Window: application.WebviewWindowOptions{Width: 900, Height: 600},
    NewSession: func(m wailsui.Metrics) (wailsui.Session, error) {
        return wailsui.Session{Game: game, Close: cleanup}, nil
    },
    OnError: func(err error) { log.Print(err) },
    OnEvent: func(event *application.CustomEvent) { /* enqueue app work */ },
})
// Handle err, then run the actual Wails application.
err = app.Run()
```

The dependency replacements select this repository's `../../v3` host and the
prepared `../native` snapshots. Preparation does not patch the shared Go module
cache or another Wails checkout. Ordinary Wails webview creation keeps its own
path. The older `prepare-wails.py` records the original macOS experiment.

## Thread and lifetime contract

`NewSession` runs on the Wails main thread. On Linux, GTK supplies a current GL
context during every render callback, and `Game.Update`, drawing and session
cleanup run on that same main thread. GTK owns the frame clock, framebuffer and
presentation. The adapter asks Ebitengine for one frame at a time without entering
its window/event loop. GTK can replace the framebuffer on resize, so its current
framebuffer is supplied on every frame. Actual driver information must pass the
shared hardware-device policy before the first frame.

Native event/deadline scheduling drives serialized frames: GTK uses its frame
clock while work is continuous; macOS and Windows use main-thread callbacks and
timers. Hosts sleep when declared work settles. See
[native scheduling](../docs/native-scheduling.md). Native callbacks queue immutable
input for the renderer on all platforms. `OnEvent` follows Wails event delivery
and must enqueue work instead of mutating UI state concurrently.
`window.Native` is registered in `app.Window.GetAll()`. `Done()` closes after
session/renderer cleanup; `Err()` reports attachment or rendering failure.

GTK main-thread commands use normal GLib priority so continuously ready GPU
redraws cannot starve service-to-UI dispatch or shutdown. The native close hook
releases GPU work while its context and window are alive.
App quit waits for native cleanup before service shutdown. On Linux, a clipboard
read may dispatch GTK events while waiting for a native response; the host blocks
renderer reentry across all windows and defers teardown until the current update
returns. Linux windows reuse one display-owned GL context and one Ebitengine
device/atlas. Each window owns its game context, input queue, render targets and
session. Closing one window drains its work without terminating the shared
renderer; the last renderer performs final termination. Windows and macOS use the
same shared-device rule with separate swapchains or Metal layers. Native dialogs
can pump events, so all platforms defer cross-window rendering and teardown while
a frame is active. Ebitengine cannot restart after final termination,
so applications that keep running must retain a GPU window until GPU work ends.

On Windows and macOS, `Session.DragDrop` uses captured native pointer events and
window-server hit testing. Cross-window destinations receive logical coordinates;
Escape cancels, and an outside release requests detachment. The private token
never enters an operating-system clipboard or another application.

Linux `Session.DragDrop` connects GTK's native drag source and drop target. The
application supplies opaque tokens, validates them at destinations, draws docking
feedback in `Over`, and transfers content in `Drop`. `End` reports GTK's native
result; its `dropped` flag can be true without an application `Drop` callback.
Track accepted transfers by token, and create a detached window only when `End`
is uncancelled and no application destination has accepted it. `Label` supplies
the title for GTK's drag preview. Native
coordinates are local logical pixels, so this path does not require global
pointer positions, which Wayland does not expose. The payload uses a private
boxed GTK type without a MIME serializer, so tokens stay within this process;
the desktop cannot mistake them for text or a URL. The application still validates
each token before accepting a transfer.

Linux keyboard and text input use GTK event controllers and `GtkIMMulticontext`.
Preedit, UTF-8 commit ranges and caret positioning feed the shared text composer.
The GTK clipboard works directly on X11 and Wayland without `xclip`/`wl-copy`.
A supplied `Session.Accessibility` is published through AT-SPI; missing desktop
accessibility services are logged without preventing the window from opening.

## Verification

Run these checks in an active graphical desktop session. An inactive Linux virtual
terminal can suspend compositor presentation and prevent frame limits from being
reached. The Mac desktop must be unlocked for cross-window drag target hit-testing. On
Windows, launch from the interactive console; an SSH service desktop cannot
create DXGI swapchains. From `fluidui/`, run the checks on any desktop platform:

```sh
python3 scripts/check-wails.py
```

The script builds one binary, runs each mode in a fresh process, checks exit status
and the success marker, and saves logs under `../outputs/wails-host-check`. Each platform also saves `native.png` from its actual framebuffer. Windows and
macOS validate sampled background/tile pixels, cross-window drag acceptance,
Escape cancellation and outside-window detach. `--skip-drag` explicitly omits
the drag probe when a console is locked. Direct runs:

```sh
cd wailsui
go run ./cmd/hostcheck -mode native -capture /tmp/linux-native.png
go run ./cmd/hostcheck -mode quit
go run ./cmd/hostcheck -mode attach-failure
go run ./cmd/hostcheck -mode webview
```

Native Linux checks inspect the GTK widget hierarchy,
resize the same Wails window, verify the actual hardware device, prove that queued
main-thread dispatch runs under continuous redraw pressure, and assert
session cleanup before service shutdown. Separate modes check app quit, failed
session creation and preservation of the ordinary WebKit path. X11 desktop-event
probes also exercised typing, select/copy/paste, a button click and resize. Native
Wayland startup and framebuffer capture are checked separately.

For bounded native application diagnostics, `FrameLimit` closes the window after
N rendered frames. With a positive limit, `ScreenshotPath` writes that final GPU
framebuffer to PNG. Readback happens only for explicit capture; normal
presentation does not read pixels back to the CPU. These diagnostic options
are implemented on Linux, macOS and Windows.

The existing macOS `cmd/accessibility` demo remains available.
See [the accessibility demo guide](../docs/accessibility-demo.md) for its VoiceOver
workflow and [host capabilities](../docs/host-capabilities.md) for evidence limits.

## Current limits

- Linux GTK4, macOS and Windows native attachment and multiple GPU windows are
  implemented and tested on their respective hosts. GTK3 legacy is unsupported.
  GPU work cannot restart after the shared engine's final termination.
- Linux framebuffer scale follows GTK's widget scale. Fractional desktop scaling
  and mixed-display transitions still need dedicated acceptance. AT-SPI publishes
  content-relative geometry when no reliable global origin is available; it does
  not invent Wayland screen coordinates.
- Actual Linux X11 IBus/libpinyin and Windows Microsoft Pinyin candidate placement,
  composition, commit and undo passed in both themes. Wayland IME and actual
  macOS CJK composition remain unverified. See [IME checks](../docs/browser-ime.md)
  and [macOS input-method evidence](../docs/browser-macos-ime.md).
- Representative Orca, Narrator and VoiceOver workflows passed. The
  [host capability guide](../docs/host-capabilities.md) and platform accessibility
  guides distinguish tested scenarios from complete reader coverage.
- Native tab/workspace drag/drop is implemented on all three platforms. Touch/pen,
  cursor confinement/hiding and extra mouse buttons are not wired through this
  adapter. macOS routes native Select All, Undo, Redo, Cut, Copy and Paste actions
  to the focused editor; [native editing-command checks](../docs/native-edit-commands.md)
  verify physical shortcuts and visible Edit-menu actions separately from CJK
  composition. Prefer `window.Native` for Wails window controls. Some Ebitengine
  window APIs remain no-ops.
- Native Wayland tear-off, docking and Escape cancellation were verified on KWin.
  KWin's Xwayland drag bridge did not forward Escape or a cancellation event;
  dropping back onto the source is the available cancellation path there.
- The Wails public type is still named `WebviewWindow` when native content is
  selected; JavaScript/navigation methods have no meaning for GPU content.

Run `go run ./cmd/hostcheck --mode multiwindow` for the lifetime check: it
opens a second window after rendering starts, closes the first, reads a shared
texture from the surviving session and verifies both cleanup callbacks.

### System browser controls

`fluidui.NewSystemWebView("preview", fluidui.SystemWebViewProps{HTML: "<p>Preview</p>"})`
adds a real WebView2, WKWebView or WebKitGTK6 child to retained layout. FluidUI
windows provide `Session.WebViews` automatically; custom sessions set it to their
UI. `UI.SetSystemWebViewContent` changes the document while preserving the native
view. Changing geometry preserves document edits and browser scroll position.

JavaScript is off unless explicitly enabled. The browser has no Wails runtime,
service bindings or filesystem scheme. Top-level navigation remains on the URL's
origin plus `AllowedOrigins`; explicit app navigation replaces the primary origin.
New windows and downloads are blocked. Browser state is isolated from ordinary
Wails webview sessions. A component `OnError` handles creation/navigation errors
without terminating the other GPU controls; failed creation retries after the
component content changes or the component is recreated.

Native child windows have their own composition. Rectangular clipping, occlusion
by GPU controls, rounded corners and focus are supported. Rotated, translucent,
filtered and glass presentations hide live browser children; they cannot be
sampled by GPU effects or included in GPU-only framebuffer screenshots. Browser
content is available in native Wails hosts, not standalone or WebAssembly builds.

`go run ./cmd/webviewcheck` exercises both an explicit browser and a retained
browser over hardware GPU content, including native hit testing through clipped
gaps, rounded corners, resize/state retention, navigation limits and teardown.
