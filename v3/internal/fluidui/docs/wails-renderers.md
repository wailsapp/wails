# Wails renderer integration

Status: runnable macOS experiment, 6 October 2026. [`wailsui`](../wailsui/README.md) now runs Constructor inside a real Wails `application.App` with a native Metal content view. The ordinary root Constructor command still uses its Ebitengine window. The `wailsui/cmd/constructor` host used for this review was removed on 4 November 2026, along with the project generator it drove; `wailsui/cmd/hostcheck` still exercises the same window path. The sections below preserve the broader architecture review; proposed cross-platform interfaces remain design sketches.

## Implemented experiment

The nested `wailsui` module contains the actual `NewWindow(app, Options)` API. `Options.Window` configures the real Wails window; `NewSession(Metrics)` returns an `gpu.Game` and cleanup callback; `OnEvent` receives Wails application events and `OnError` receives renderer failures. Wails owns the app/event loop/window/delegate. A generated, pinned Ebitengine backend runs on a locked worker OS thread and attaches CAMetalLayer directly to the Wails content NSView. The native Wails branch never constructs WKWebView. There is no GLFW window or CPU frame transport.

```sh
python3 scripts/prepare-wails.py
cd wailsui
go mod download
go run ./cmd/hostcheck -mode native
```

The Wails source is acquired from the official `wailsapp/wails` repository at commit `25137cef7e8c3ee4781aa735d497d7b3438c0feb`, preserving licensing, and generated under ignored `native/wails`; root `go.mod` stays unchanged. `--source` can read an existing clone without editing it. The adapter adds no C bridge, but Wails itself still requires its existing cgo platform implementation. This nested application therefore requires macOS, cgo, and developer tools; root FluidUI's CGO-free checks remain separate.

Validation on macOS 26.4.1 / Apple Silicon:

- Constructor rendered at 2880×1800; captured GPU output was pixel-identical to the equivalent standalone Ebitengine constructor capture.
- Native inspection reported `WebviewWindow > GPUUIWailsContentView[CAMetalLayer]` and one registered Wails window. Wails service startup/shutdown and application-event delivery were observed.
- The bounded `go run ./cmd/hostcheck -mode native` probe passed native Cocoa NSEvent key/text/release delivery, content resize, position roundtrip, session cleanup and service shutdown. The `quit` variant passed app quit while frames were active, and `attach-failure` passed partial cleanup/error completion with explicit app quit.
- `-mode webview` found an ordinary WKWebView in the normal branch and passed service shutdown. Full mixed-window behavior remains unverified.
- Nested `go test ./...`, generated backend repeat/focus/precise-scroll regression tests, and the root test suite passed. Native probes have a 15-second timeout.

The production boundary is unfinished: macOS only, one GPU run per process, no cross-platform attachment API, incomplete text preedit/caret placement and accessibility, and several optional Ebitengine window capabilities remain no-ops. Physical trackpad/IME, mixed windows, and moving across displays need further native coverage. See the [module README](../wailsui/README.md) for commands, lifecycle ownership, and current limitations. The following sections describe the intended broader design, not additional implemented platform support.

## Decision

Keep one real Wails `application.App` in charge of the native application, window lifetime, menus, services, dialogs, clipboard, and application events. Make the content renderer selectable per window. Reuse the current GPU drawing and shader implementation by giving Ebitengine a host-owned window backend, rather than letting its GLFW backend create another window.

Start with an additive macOS integration. Preserve `application.New` and the existing webview window API. A `wailsui.NewGPUApplication` convenience function can live in this repository, but it should return or expose the real Wails app, not introduce a second application implementation. A global GPU-only application type would unnecessarily prevent an app from mixing GPU and webview windows.

The first runnable scope is a single macOS GPU window. Windows and Linux should share the lifecycle and input contracts, report unsupported attachment explicitly until implemented, and retain their normal webview behavior. A shared interface is not evidence that all platform implementations work.

## Reviewed source

The review used `constructor-reference` at `f8b9f80491858ea3c444c320d7454f1e5fd83a5c`, the existing `fluidui` architecture at `a506041`, and its pinned Ebitengine `v2.10.4` sources. The reference checkout contains the full Wails v3 implementation.

Existing upstream checkouts at `17e943df1` and `c86fac83f` were also reviewed without modifying their local work. The implementation uses a pinned, reproducible dependency patch in its own generated directory.

The relevant Wails files are under `v3/pkg/application`:

| File | Responsibility and constraint |
| --- | --- |
| `application.go` | `App.Run` starts services, event dispatch, pending windows, menus, and the platform event loop. Reuse this lifecycle. `New` currently also initializes web transports and assets. |
| `window_manager.go` | Stores `Window` values, but `NewWithOptions` hardcodes `NewWindow` and its `WebviewWindow` result. This is the factory seam. |
| `window.go` | `Window` mixes native window behavior with JavaScript, navigation, printing, and editing methods. Private methods prevent a fresh external type from implementing the interface directly. |
| `webview_window.go` | Owns IDs, hooks, close cancellation, destruction state, common event mapping, and main-thread dispatch. `Run` hardcodes the platform implementation. `DispatchWailsEvent` serializes events into JavaScript. |
| `webview_window_darwin.go` | `windowNew` creates an NSWindow, its Wails delegate, content NSView, and WKWebView together. `run` waits for navigation before showing a normal window. |
| `webview_window_darwin.m` | Existing NSWindow subclass and delegate deliver Wails window events, keybindings, close requests, and drag/drop. These are useful independently of WebKit. |
| `mainthread.go`, `mainthread_darwin.go` | Public `InvokeSync`/`InvokeAsync` already dispatch work to the Wails main thread. App dispatch executes inline when already on that thread. |
| `webview_window_windows.go` | Native HWND creation and WebView2 creation are interleaved. Focus, resize, showing, and message handling contain Chromium assumptions. |
| `webview_window_linux.go`, `linux_cgo.go` | GTK window creation, content hierarchy, input signals, WebKit creation, and load readiness are coupled. GTK4 is the default in this reference. |

Ebitengine already provides a useful internal boundary in `internal/ui/ui_desktop.go`: `uiBackend` and `backendWindow` separate the running window system from frame execution. GLFW is initialized lazily. `internal/ui/ui_vmguest_desktop.go` is a working example of supplying another backend while reusing the image/frame machinery.

On macOS, `internal/graphicsdriver/metal/graphics_darwin.go` has `SetWindow(uintptr)` and `SetMainThreadRunner(func(func()))`. `view_macos.go` attaches the CAMetalLayer to the supplied NSWindow's content view. These are real integration points; no CPU screenshot transport or second native window is required.

## Public boundary

Separate application/window ownership from renderer ownership. The following is a proposed contract sketch, not an existing API or committed signature:

```go
type SurfaceMetrics struct {
    Width, Height           float64 // logical content points
    PixelWidth, PixelHeight int     // actual drawable pixels
    Scale                   float64
    Visible, Focused        bool
}

type Surface interface {
    NativeHandle() NativeHandle
    Metrics() SurfaceMetrics // immutable, race-safe snapshot
    Invoke(func()) error     // synchronous main-thread work; rejects after close
    RequestClose()
}

type Renderer interface {
    Attach(context.Context, Surface) error
    Close() error
}

type RendererFactory interface {
    NewRenderer() (Renderer, error)
}
```

`NativeHandle` must be a tagged platform value, not an unqualified pointer that callers guess at. Darwin supplies NSWindow and content NSView; Windows supplies HWND; Linux needs its GTK widget plus the selected graphics integration contract. Go ownership stays with Wails. The renderer may not release the window or run the native event loop.

`Attach` installs the renderer and starts its worker without blocking the native event loop. The renderer must signal readiness or failure explicitly; window visibility cannot depend on a WebView navigation event. `Close` is idempotent and joins rendering work before the content view is destroyed. A production API should separate cancellation from joining if close is initiated on the main thread, so the main thread can still service an in-flight synchronous renderer request.

Input, events, and editing should be small optional interfaces, rather than enlarging the renderer's mandatory lifecycle interface:

```go
type InputReceiver interface { EnqueueInput(InputEvent) }
type EventReceiver interface { DispatchEvent(ApplicationEvent) }
type EditorCommands interface { PerformEdit(EditCommand) bool }
```

Input delivery must enqueue immutable data; native callbacks must not mutate widgets concurrently with frame rendering. Define timestamps, coordinates, modifier keys, repeat, scroll phase/momentum, focus loss, and text composition explicitly. An input snapshot adapter can feed the existing `stage.Stage`; application logic should remain independent of Ebitengine key codes. Text input needs committed text and IME composition, not just `keyDown` characters.

Retain the current large `application.Window` interface for source compatibility initially. New application code should consume narrower interfaces such as window commands, events, and dialogs. Webview-only capabilities should be requested through a webview interface. Avoid a GPU implementation full of silent JavaScript no-ops exposed as its public API.

A possible user-facing shape is:

```go
app := application.New(application.Options{
    Name: "Constructor",
    Services: []application.Service{application.NewService(projectService)},
})
window, err := wailsui.NewWindow(app, wailsui.Options{
    Title: "Constructor",
    Width: 1440, Height: 900,
    Renderer: rendererFactory,
})
// Existing app.Event, app.Dialog, app.Menu, services and app.Run remain real Wails APIs.
```

A convenience `NewGPUApplication` may compose these operations. It should not hide the Wails app, silently initialize GLFW, or claim multiple GPU windows until the renderer supports them.

## macOS implementation

The smallest credible integration uses Wails' existing native shell, event manager, and application loop with a custom renderer creation path. It does not require a comprehensive renaming of `WebviewWindow` before a prototype can run.

The native-only branch can instantiate the already registered `WebviewWindow` Objective-C class, `WebviewWindowDelegate`, and a plain/custom NSView through `purego/objc`. Assign the existing Wails window ID to the delegate, preserve the class's native close/event behavior, install the view, and leave `webView` nil. This introduces no new C bridge. It still uses Wails' existing cgo/Cocoa infrastructure: the resulting Wails app is not a `CGO_ENABLED=0` binary.

The window's common configuration should be factored from its content creation. Preserve title, constraints, screen placement, titlebar, fullscreen, collection behavior, and visibility. Native-only windows skip WebKit configuration, URL/HTML loading, JavaScript injection, navigation-ready callbacks, and runtime-JS event delivery. Audit every reused helper for WebKit assumptions; Objective-C nil messaging alone is not a sufficient safety argument. Avoid creating a WKWebView and then hiding/removing it.

Install a custom content NSView through Go Objective-C method registration. It supplies pointer, button, keyboard/text, scroll, focus, and resize events to the input queue. Wails keeps the window delegate. Do not steal the NSApplication delegate, call `[NSApp run]` from Ebitengine, or change Wails' menu ownership. Route edit commands and shortcuts once, to avoid duplicate Command-C/Command-S handling.

In `gpu`, add a host backend and an explicit host entry point which constructs `gameForUI` and calls that backend. The backend creates the Metal graphics driver on the Wails main thread, supplies the Wails native handle and dispatcher, publishes itself as the running backend, and drives `context.updateFrame` on one rendering goroutine. Window methods and input snapshots delegate to the host. There is no GLFW-created window and no call to the normal GLFW runner.

Do not use `stage.DefaultRenderScale()` before attaching: its call to `gpu.Monitor()` can initialize GLFW. Read backing scale from the Wails/native surface. Similarly, audit monitor queries, clipboard, cursor shape, window movement, focus, and resize calls made by `stage.Stage`. The current backend publishes a global UI and a global graphics driver, so the first implementation must reject a second GPU attachment rather than imply independent multi-window support.

For resize, use logical content bounds for layout and hit testing and actual backing pixels for the screen target. Keep the existing retained-frame and bounded resize behavior, but observe backing-property changes even when logical size is unchanged. Metal's existing drawable-size and live-resize handling is worth preserving. Its main-thread runner must remain serviceable during native live resize; validate actual Wails dispatch behavior in that nested run loop rather than assuming normal dispatch is enough.

Services can be invoked directly from Go. Wails custom events still go through `app.Event`; the renderer receives them through a typed optional event receiver instead of serialization to JavaScript. A later cleanup may make web transports/assets optional for native-only apps; this is independent of proving correct native window ownership.

## Windows and Linux

Windows can use the same renderer lifecycle contract with a real Wails-created HWND and Ebitengine's DirectX presentation. It needs a native-content creation path around the existing `CreateWindowEx`, without constructing or embedding WebView2. Existing focus, resize, DPI, show/hide, and WndProc branches must be audited because many dereference `chromium`. Native input should preserve WM_CHAR/IME semantics, pointer capture, DPI transitions, and composition behavior. Return a clear unsupported error until this path has been exercised on Windows.

Linux cannot treat `WebviewWindow.NativeWindow()` as an X11 window ID: it returns a GTK window pointer. GTK4/Wayland and GTK3/X11 need explicit presentation choices. A GTK GL area with a compatible OpenGL driver, or a properly supported Vulkan/EGL integration, is a different adapter from passing an HWND to DirectX. Preserve GTK's event loop, scale changes, frame clock, focus, clipboard, input method, and drag/drop. Separate native GTK window/content creation from WebKit and readiness first. Existing Wails cgo may remain; additional integration can use purego bindings where feasible, but portability must be tested, not inferred from the macOS interface.

## Alternatives considered

| Approach | Benefit | Cost or limitation |
| --- | --- | --- |
| Wails native shell plus injected content renderer | Real Wails lifecycle, no webview for the GPU window, preserves renderer and shaders | Requires a narrow Wails patch and an Ebitengine host backend |
| Full renderer-neutral Wails window-core refactor first | Clean long-term separation and fewer legacy names | Large blast radius across desktop/mobile/server backends; delays a runnable proof |
| Hide a Wails webview and run a separate Ebitengine window | Quick demo | Window ownership, focus, menus, close behavior and event loop are split; does not satisfy the goal |
| Create then remove WKWebView | Reuses existing startup | Still initializes web content, depends on navigation hooks and teardown details; not a clean renderer seam |
| Render GPU frames into a webview via image readback | Simple transport | Adds CPU readback/upload, browser compositor cost, and changes rendering behavior |
| Rewrite gpudraw for Metal immediately | Removes Ebitengine integration work | Duplicates shaders, batching, atlases, text, effects, and platform work already functioning |

The recommended order is additive native attachment first, followed by extraction of shared native window behavior after the real app proves the boundary. Keep webview capability separation visible in the design while avoiding a speculative rewrite of every platform.

## Acceptance evidence

A runnable Constructor should use `app.Run`, appear in `app.Window.GetAll`, and close through Wails hooks. Its only content view should be the GPU host; inspecting the view tree should find no WKWebView or GLFW window. A registered Wails service should start and stop with the app, and a Wails event should reach the editor. Dialog and menu actions should target the same native window.

Exercise native pointer input, precise trackpad scroll, Command shortcuts, text entry/IME, window resizing, Retina scale changes, minimize/restore, hide/show, and close cancellation. Check that no black flash or stretched hit targets appear during resize. Verify shutdown while a frame is waiting on main-thread work and while minimized. Capture normal output and use existing Constructor automation to verify editing, saving, loading, and render equivalence.

Pure-Go lifecycle tests should use fake surfaces, renderer factories, and dispatchers to verify attach failure, one-time cleanup, rejection after close, queued input, and renderer replacement boundaries. These tests do not substitute for native presentation checks. Keep existing webview examples working to demonstrate that additive changes did not alter their startup or event behavior.
