# CGO-free macOS backend (purego)

This is a port of the Wails v3 **macOS** backend that runs with `CGO_ENABLED=0`
by driving the Objective-C runtime through
[`github.com/ebitengine/purego`](https://github.com/ebitengine/purego) and its
`objc` subpackage instead of compiling Objective-C via cgo.

## Building

```sh
CGO_ENABLED=0 go build -tags purego ./...
```

The `purego` build tag selects this backend; without it the existing cgo
backend is used (unchanged). The two are mutually exclusive: every cgo darwin
file carries `&& !purego`, and every file here carries `&& purego`.

Frameworks (AppKit, WebKit, Foundation, CoreGraphics, ...) are `dlopen`ed at
runtime rather than linked at build time, so a purego binary links only
libSystem/CoreFoundation/Security.

## Design

- `darwin_purego_cocoa.go` — the foundation. A thin `id` wrapper over `objc.ID`
  with `send`/`get[T]`, selector caching, class lookup, NSString/NSURL/NSData
  helpers, CG/NS geometry structs, autorelease pools and a
  `registerDelegateClass` helper.
- Objective-C delegates (NSApplicationDelegate, NSWindowDelegate,
  WKScriptMessageHandler, WKURLSchemeHandler, WKNavigationDelegate, ...) are
  created at runtime with `objc.RegisterClass`; their methods are Go closures
  (IMPs) that push onto the same channels the cgo `//export` callbacks used.
- The main-thread dispatcher uses libdispatch (`dispatch_async` onto
  `_dispatch_main_q`) with a block from `internal/objcblock`. Use
  `objcblock.New`, never `objc.NewBlock`: see that package for why.

## Verified working (CGO_ENABLED=0)

`examples/window` builds and launches: NSApplication lifecycle fires
`ApplicationDidFinishLaunching` through the runtime-registered delegate, the
WKWebView is created, and the `wails://` scheme handler serves the frontend
(asset-server request observed). JS↔Go bridge (`external` message handler) and
the window-event delegate are wired.

## Parity status

| Area | State |
|------|-------|
| App lifecycle, delegate, theme/power events, terminate, open-file/url | implemented |
| Main-thread dispatch, run loop | implemented |
| Window: create, show/hide/close/destroy, focus, center | implemented |
| Window: size/position/bounds, min/max, resizable, always-on-top | implemented |
| Window: minimise/maximise/fullscreen + state queries | implemented |
| WKWebView: setURL/setHTML/execJS, reload, zoom, devtools | implemented |
| Asset serving (WKURLSchemeHandler), JS message bridge | implemented |
| Window events (~60 NSWindowDelegate notifications) | implemented |
| Drag/drop (frontend throttling + native file-drop) | implemented |
| Clipboard, screens | implemented |
| Menu / menu items / roles, system tray | implemented |
| Dialogs (message/open/save), window-attached sheets | implemented |
| Global shortcuts (Carbon), autostart (SMAppService), single-instance | implemented |
| Bundle id (`pkg/mac`), events | implemented |
| Dock badge, notifications services | implemented |
| Window levels, collection behavior, window buttons, content protection, ignore-mouse | implemented |
| Titlebar presets (transparent/hide/full-size/toolbar/style/separator), appearance, backdrop (transparent/translucent) | implemented |
| Context menu, print, attach-modal (sheet), start-drag, disable-size-constraints, frameless toggle, CSS injection, key-event routing | implemented |
| Frameless native title-bar drag (invisible title-bar mouse monitor), show-toolbar-when-fullscreen | implemented |
| Disable-escape-exits-fullscreen, frameless keyboard focus (canBecomeKey/Main) | implemented (NSWindow subclass) |
| Liquid glass backdrop (NSGlassEffectView via KVC, translucent fallback) | implemented |
| Native file-drop overlay view (drag-drop of files) | implemented (NSView <NSDraggingDestination>) |
| Window key-binding capture (keyDown: accelerator mapping) | implemented |

## Known gaps

The full macOS backend interface is implemented CGO-free with behaviour matching
the cgo backend, including window-attached dialog sheets and the
already-stopped-`WKURLSchemeTask` handling (avoided via a stopped-task registry
rather than an Objective-C `@try/@catch`).

Desktop-validated: built with `CGO_ENABLED=0 -tags purego` and run on a real
macOS 26 desktop (`examples/window`). Confirmed on screen: a native NSWindow
(title bar + standard traffic-light buttons), the native application menu bar,
and a live WKWebView rendering the `wails://` asset-served frontend with
interactive HTML controls. Interaction was exercised via the accessibility API:
clicking the native minimize button miniaturised the window (AXMinimized=true)
and restoring it brought it back intact, with the process staying alive
throughout. Broader per-feature interactive testing is still recommended before
production, but the core stack is verified working in the target environment.
