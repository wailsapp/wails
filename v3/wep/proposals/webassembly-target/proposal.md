# Wails Enhancement Proposal (WEP)

## Run applications in the browser with WebAssembly

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: @Xelus22  
**Created**: 2026-12-26  
**Discussion**: [#4178](https://github.com/wailsapp/wails/issues/4178)  
**Implementor**: @Xelus22  
**Target**: Wails v3

## Summary

Let a Wails v3 application compile with `GOOS=js GOARCH=wasm` and run inside a web page, without a server. This covers
applications with a web frontend, whose services, generated bindings and events work as on the desktop, and applications
drawn with FluidUI. The target is experimental and opt-in: only a build with `GOOS=js` contains it.

## Motivation

Some applications are useful both installed and as a link. Server mode covers this when Go should run on a server.
It does not fit applications that need the user's own device or data, or whose authors do not want to run a server.

Browsers offer many device and file APIs, but only to the page itself, so a server cannot use them for the application.
The rest of such an application is often ordinary Go that a browser can run.

Today `pkg/application` does not compile for js/wasm, so such an application needs its own replacement for the bindings,
the events and the runtime bridge.

The same gap stops FluidUI applications. `pkg/fluidui` already compiles for js/wasm and draws with WebGL2 in a
[browser demo](https://github.com/wailsapp/wails/blob/master/v3/internal/fluidui/docs/browser.md), but the demo has a host
of its own. An application that uses `application.New` and `NewFluidUIWindow` cannot be built for the browser.

## Detailed Design

`js` becomes a platform like the others, selected by `GOOS`:

1. `application_js.go` and `webview_window_js.go` implement `platformApp` and `webviewWindowImpl`. The window that was
   made first stands for the page. When a window with a web frontend closes, the next one takes over. What a page cannot
   do does nothing or returns an error, as in server mode. What it can do works, see
   [What a page can do](#what-a-page-can-do).
2. `internal/operatingsystem`, `internal/fileexplorer`, `internal/assetserver`, `internal/browser`, `pkg/updater` and the
   dock and notifications services each get a small `_js.go` file.
3. `pkg/application/wails_wasm.js` starts the module. It provides `window.wails.invoke` and
   `window.wails.invokeAsync`, the bridge that `@wailsio/runtime` already uses on Android. In the runtime, only the name
   of the function that receives the answers changes, see [The bridge](#the-bridge).
4. `pkg/fluidui/window` gets a host for the browser, which draws a FluidUI window on a canvas that fills the page, see
   [FluidUI](#fluidui).

### Where it fits

The new platform plugs into the two interfaces that every platform implements. Everything above and below it is shared.

```mermaid
flowchart TB
    app["<b>Wails application</b><br/>services, events, app.Run()"]
    core["<b>pkg/application</b><br/>bindings, events, windows, message processor"]
    native["<b>Existing platforms</b><br/>Windows, macOS, Linux,<br/>Android, iOS, server"]
    web["<b>Browser, GOOS=js (new)</b><br/>application_js.go<br/>webview_window_js.go"]
    loader["<b>wails_wasm.js (new)</b><br/>starts app.wasm, queues calls,<br/>reports failures"]
    fluid["<b>pkg/fluidui/window</b><br/>browser host (new)"]
    canvas["<b>Canvas</b><br/>WebGL2"]
    runtime["<b>@wailsio/runtime</b><br/>neutral callback name"]
    page["<b>Web frontend</b><br/>with generated bindings"]

    app <-->|"public Go API, unchanged"| core
    core <-->|"platformApp, webviewWindowImpl"| native
    core <-->|"platformApp, webviewWindowImpl"| web
    web <-->|"window._wailsWasm"| loader
    native <-->|"existing transports"| runtime
    loader <-->|"window.wails.invoke, invokeAsync"| runtime
    runtime <--> page
    web <-->|"FluidUI window"| fluid
    fluid <--> canvas

    classDef new stroke:#d33,stroke-width:3px
    class web,loader,fluid new
```

This follows what Wails already does:

- **Mobile** ([#5562](https://github.com/wailsapp/wails/pull/5562)): one `main.go` for every platform, the standard
  runtime, and on Android a bridge, because the HTTP transport does not work there. A page without a server has the same
  problem, so it
  uses the same bridge.
- **Server mode** ([#4903](https://github.com/wailsapp/wails/pull/4903)): a build without a native window, in which
  functions that need one do nothing or return an error.
- **Transports** ([#4702](https://github.com/wailsapp/wails/pull/4702)): the review asked that developers should not
  have to copy transport code into their frontend. Here the runtime finds the bridge by itself, so frontend code
  does not change and needs no `setTransport`.

### One codebase, two builds

The frontend, or the FluidUI content, and the Go services are the same in both builds. Only code that talks to the platform differs, and Go's
build constraints choose it.

```mermaid
flowchart LR
    source["<b>One codebase</b><br/>frontend, services,<br/>bindings"]

    subgraph desktop["go build"]
        direction TB
        d1["Frontend in a native webview"]
        d2["Go in a native process"]
        d3["store_native.go<br/>files on disk"]
        d1 <--> d2 <--> d3
    end

    subgraph browser["GOOS=js GOARCH=wasm go build"]
        direction TB
        b1["Frontend in a browser tab"]
        b2["Go as app.wasm in the same tab"]
        b3["store_js.go<br/>browser storage"]
        b1 <--> b2 <--> b3
    end

    source --> desktop
    source --> browser
```

### How it runs

A page with a web frontend loads the scripts in this order:

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

```mermaid
sequenceDiagram
    participant F as Frontend
    participant L as wails_wasm.js
    participant G as Go (app.wasm)

    Note over L: Loads first and adds window.wails
    L->>G: Fetch and start app.wasm
    F->>L: Call a service method
    Note over L: Go is not ready, so the call waits
    Note over G: Services start, then ApplicationStarted
    G->>L: app.Run() connects
    L->>G: Waiting messages and calls
    Note over G: The message processor runs the method
    G-->>L: Result or error
    L-->>F: The promise settles

    Note over F,G: From here on, calls do not wait
    G->>L: app.Event.Emit()
    L->>F: Event listeners run

    Note over F,G: If the application ends or cannot start
    L-->>F: Open calls fail, wails:wasm:failed event
```

The page can start before Go does. The script queues calls and messages until Go connects, and events until the runtime
and the scripts of the page have loaded. A script that adds listeners after a top-level `await` can miss the first ones.
If the application cannot start or ends, waiting and running calls are rejected and the page gets a `wails:wasm:failed`
event, whose `detail` says why. `window._wailsWasm.failure` has the same text, for scripts that load later.

Go calls the event dispatcher directly instead of evaluating script source. A Content-Security-Policy therefore only
needs `'wasm-unsafe-eval'`, which WebAssembly always does.

### What a page can do

Some functions of a window or the application have an equivalent in the browser, for both kinds of window:

- **Events**: `WindowDidResize`, `WindowFocus`, `WindowLostFocus`, `WindowShow`, `WindowHide`, `WindowFullscreen`,
  `WindowUnFullscreen` and `ThemeChanged` come from the events of the page.
- **Clipboard**: reading and writing text. The browser allows it only on HTTPS and localhost, and may ask the user.
- **Fullscreen**: only just after a click or a key press, which is the browser's rule.
- **Screens**: one, the screen that the page is on.

### The bridge

The runtime finds the bridge by `window.wails.invokeAsync` and receives the answers in `window._wailsAndroidCallback`.
The first name is neutral, the second is not. The runtime therefore registers the same function as
`window._wails.dispatchCallResult` too, and the browser target uses that name. The Android one stays as an alias, because
the `WailsJSBridge.java` in existing Android projects calls it. Android does not change otherwise.

A frontend needs a version of `@wailsio/runtime` with the new name, so one from the same release as Wails. The test in CI
runs the real runtime bundle, so a change to the bridge that breaks this target does not go unnoticed.

### FluidUI

A FluidUI application builds for the browser without changes to its source:

```go
app := application.New(application.Options{Name: "Notes"})
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
    Title:   "Notes",
    Content: window.Content(notes),
})
```

- **Window**: `pkg/fluidui/window` has a host for each platform behind `newWindow`, and returns `ErrUnsupportedPlatform`
  where there is none. The new one for `js` shows a canvas that fills the page. It takes what `window.Content` and
  `window.Retained` return, so both work.
- **Host code**: what the native host and the new one have in common moves out of `window_native.go` into a file that both
  use. Native windows behave as before.
- **Drawing**: the host asks the browser for frames only while something changes, so a page at rest draws nothing.
- **Calls**: the user interface calls Go directly. It needs neither the bridge nor generated bindings nor
  `@wailsio/runtime`.
- **Page**: it loads `wasm_exec.js` and `wails_wasm.js` and has no frontend of its own. The script starts the module and
  reports failures as above, and does not queue events for a runtime that never loads. The page gets a `wails:ready` event
  after the first frame, so that it can take away what it showed while the application loaded. The guide has a page to
  copy.
- **Events, services and lifecycle**: as for web frontends, since both use the same platform.

What differs from FluidUI on the desktop:

- **Accessibility**: everything is drawn on a canvas, and there is no bridge to the accessibility features of the browser.
  **People who use a screen reader cannot use such an application.** This is the largest gap. An application that must be
  accessible in the browser should use a web frontend there. The guide says so at the start.
- **Windows**: a page shows one window, as with a web frontend. The renderer can start only once in a process, so when the
  FluidUI window that stands for the page closes, the application quits, with its shutdown hooks. Opening a second one
  reports an error. If an application has web and FluidUI windows, the one that was made first stands for the page.
- **Fonts**: only the bundled ones and those the application brings, not those of the system. The bundled ones have no
  Chinese, Japanese, Korean or Arabic, so an application needs a way to add a font. This is the only new Go API:
  `View.FallbackFontData` in `pkg/fluidui/window`, and the option `view.FallbackFonts` for a view file. Both work on the
  desktop too. The demo downloads a font from a public CDN. The host does not do that by itself, because a request to a
  third party is for the application to decide.
- **Threading**: Go and drawing share the main thread of the page, so long work in Go stalls the user interface.
  Goroutines do not help, as they run on the same thread. Sound that Go streams can stutter for the same reason. Giving
  the browser whole sounds as an `AudioBuffer` avoids that, and the guide says so.
- **Embedded webviews**: not available.

### Lifecycle

Inside the application, the lifecycle is that of the desktop, because the shared code runs it: the order in which services
start and stop, `ApplicationStarted`, `ShouldQuit`, shutdown hooks, cancelling calls, and closing windows. What differs
comes from the page:

| Situation | In the browser | Compare |
|---|---|---|
| The user closes the page | Go ends at once, without `ShouldQuit` or shutdown hooks | As on Android and iOS |
| The user leaves the page | The same, or the browser keeps the page and Go continues when the user goes back | No equivalent |
| The user reloads the page | Go starts again with empty memory | On the desktop, Go keeps running |
| The browser freezes the page | Go pauses, and continues with the page | As when a mobile system suspends an application |
| The page becomes hidden or visible | The window gets `WindowHide` or `WindowShow` | As when a window is hidden or shown |
| The last window closes, with a web frontend | The application keeps running until `app.Quit()` | As in server mode |
| The FluidUI window of the page closes | The application quits, with its shutdown hooks | On the desktop, this depends on the platform and the options |
| A second tab opens | It runs its own application, `SingleInstance` has no effect | Android and iOS keep one instance themselves |
| Go crashes | Calls are rejected, and `wails:wasm:failed` has the exit code, or the error with TinyGo | On the desktop, the window is gone |

`ServiceShutdown` and `OnShutdown` do not run when the page closes, and the target does not try to run them on `pagehide`.
The browser does not wait for asynchronous work there, such as a write to IndexedDB. It can also keep the page and show it
again later, and the user would then return to an application that has shut down.

Services should save when something changes, as `fluidui.Keep` does. The last chance to save is when the page becomes
hidden. A web frontend can use the page's `visibilitychange` event, but a FluidUI application has no script of its own.
The platform therefore turns this event into the existing `events.Common.WindowHide` and `WindowShow`. Work that has to
wait for the browser may still not finish. The guide explains this for services that come from a desktop application.

The platform adds no Go API, option or CLI command. The FluidUI window adds the two names for fonts above. For the page
there are the `data-app` attribute, the `wails:wasm:failed` and `wails:ready` events and `window._wailsWasm.failure`.

An application builds with `go build` and copies `wasm_exec.js` and `wails_wasm.js` next to its frontend. A frontend that does not bundle `@wailsio/runtime` needs a copy of `runtime.js` too.

`application.System.IsMobile`, `IsDesktop` and `IsServer` are all false, although exactly one of them is documented to be
true, and `system_test.go` checks that. CI does not run that test for this target. A page is none of these,
and a new `IsWeb` or `IsBrowser` would be public API for an experiment. Until then, `runtime.GOOS == "js"` tells. I am happy to add it if maintainers prefer that.

Platform-specific modules need nothing from Wails. Go's own build constraints choose between, for example,
`store_js.go` and `store_native.go` behind an interface of the application. The guide and the example show this.

Impact on existing platforms: the runtime registers its callback under a second name, the build constraints of a few files
learn about `js`, and four shared files change by a few lines:

- `webview_window.go`: a platform can deliver the events of a window without evaluating script. No other one does so yet.
- `messageprocessor.go`: cancelling a call no longer needs a window, just as the call itself does not. This also fixes
  server mode and custom transports, so it gets a PR of its own.
- `application.go`: a platform can learn that `Run` failed, and why. It is a hook that no other platform sets, so it has
  no effect without this target and comes with it.
- `internal/browser/browser.go`: `OpenFile` returns an error in a page, which has no files to open.

### Implementation steps

The work has two phases. Phase 1 is the platform with web frontends (steps 1 to 3). Phase 2 is the FluidUI window (step 4),
which builds on the same platform. Phase 1 can be merged and released without phase 2.

Both phases have a prototype, see [Reference Implementation](#reference-implementation). They were written separately, and
each has its own `application_js.go` and `webview_window_js.go`. These become one platform in step 3, which takes the
loader, the bridge and web frontends from the first, and what is in [What a page can do](#what-a-page-can-do) from the
second. Step 4 is then only the FluidUI window. This order is a suggestion, and maintainers may prefer another.

Each step is a PR of its own, and useful without the ones after it:

1. Cancelling a call without a window.
2. The neutral name in the runtime, with both bundles.
3. The platform with web frontends, its CI job, the guide and an example.
4. The FluidUI window: the code that it shares with the native host, the browser host, the API for fonts, its CI checks
   and an example. The renderer should also remove its listeners from the page when the application quits. Today they stay,
   and each event logs an error in the console.
5. If there is interest, a Taskfile task, like `build:server` for server mode, and a smaller module, see
   [Module size](#module-size).

## Non-Goals

- `wails3 build` and `wails3 dev` support, and templates, in these steps. These can follow once the target has proved
  itself.
- Dialogs, clipboard contents other than text, menus, key bindings, notifications, dock badges, streams and more
  than one visible window.
- The Wails asset server: the `Route` of a service, `Assets.Handler`, middleware and calls through a custom `Transport`.
- Installing updates. Reloading the page gets the version that the host has.
- Go events for a page that is frozen.
- An accessible version of FluidUI in the browser. It would need its own proposal.
- Running Go in a Web Worker. Some APIs, such as those that ask the user for a file or device, only exist on the page.
- A registry or other mechanism for swapping modules.
- Requiring or bundling TinyGo.

## Platform Considerations

- **Windows, macOS, Linux, Android, iOS, server mode**: no change, except that a call can be cancelled without a window.
- **Browsers**: meant for current versions of all major browsers. The prototype with web frontends is tested in Chrome
  147 so far, the one with FluidUI in a Chromium browser on Windows. FluidUI needs WebGL2. APIs that an application uses itself may need more, as not every browser has all of them.
- **TinyGo**: 0.45 also compiles the target with a web frontend, and passes the same tests when run by hand. This is a
  bonus, not a promise. It is not tested with FluidUI.

### Module size

| Module, gzipped | Go 1.26 | TinyGo 0.45 |
|---|---|---|
| `examples/wasm`, a web frontend | 3.5 MB | 2.0 MB |
| `examples/fluidui-browser` of #6944, a small FluidUI application | 12.6 MB | not tested |
| FluidUI demo with its component gallery | 16.6 MB | not tested |
| FluidUI renderer with an empty window, without `pkg/application` | 11.6 MB | not tested |

Built with `-tags production`, and `-ldflags "-s -w"` for Go or `-no-debug` for TinyGo.

For a web frontend, this size is acceptable for an experiment. The largest known saving is `net/http`, which a page does
not need: a small program that uses it is about 2 MB larger than one that does not. Leaving it out of `pkg/application`
touches shared code, so it is a later step with a PR of its own.

A FluidUI application is several times larger, and most of that is there without the gallery. Making it smaller is work in
the toolkit, for example loading some of the bundled fonts only when they are needed. This is not a condition for step 4,
but the guide states the size.

## Pros/Cons

Pros:

- One codebase for desktop and web, with the same bindings or the same FluidUI content.
- Static hosting. User data stays on the user's device, unless the application or a script in its page sends it elsewhere.
- Small and separate: mostly new files, few shared lines, one more name in the runtime, and no new Go API except for
  fonts in FluidUI.

Cons:

- A download of several megabytes, and more than ten with FluidUI.
- FluidUI applications are not accessible to screen readers in the browser.
- One more platform to keep compiling, and a second kind of window on it. CI checks both.
- The bridge has the limits of the Android one: errors arrive as a plain `Error`, without their type or cause (#6053).

## Alternatives Considered

- **Server mode**: needs a server, and cannot reach the user's devices.
- **A `Transport` in the application**: `pkg/application` does not compile for js, so there is nothing to plug it into.
- **An HTTP layer in a Service Worker**: keeps the default transport for calls, but adds a second script lifecycle, a first load
  that the worker does not control until it claims the page, and copies of every message. Events would still need a
  bridge.
- **The Android names as they are**: no change to the runtime, but it ties two experiments together by a name that is
  wrong for one of them.
- **A separate bridge in `@wailsio/runtime`**: a second implementation of what the Android one already does.
- **Only web frontends**: less to maintain, but FluidUI applications need the same platform, and their renderer already
  runs in the browser.
- **Running `ServiceShutdown` on `pagehide`**: see [Lifecycle](#lifecycle).
- **A `wasm` build tag, like `server`**: `GOOS` already says it.

## Backwards Compatibility

Nothing that compiles today stops compiling. On existing platforms, only cancelling a call without a window differs: it
now works instead of returning an error. The Android name in the runtime stays. The target would be an experiment on the same terms as those in the
[WEP guide](../../README.md#do-i-need-a-wep), outside the stable compatibility contract. Its behaviour may change, and
what it adds for applications and pages would go through a WEP before it becomes stable. If this is accepted, the
PR with the platform also adds the target to the list of experiments in that guide. FluidUI is an experiment itself and
stays one.

## Security and Privacy

- Go code runs in the browser's sandbox with the rights of the page.
- The bridge is reachable from every script in the page, as on Android. The page and the application are one trust zone.
- Anybody can download and inspect the module, so it must not contain secrets. The guide says so.
- A Content-Security-Policy needs `'wasm-unsafe-eval'`. Only applications that call `ExecJS` need `'unsafe-eval'`.

## Test Plan

- CI builds `examples/wasm` and runs it in Node with the real frontend runtime: calls made before Go is ready, events, a
  listener that throws, errors, a swapped module, dialogs, blocked storage, hosts that send another content type,
  shutdown hooks, and calls
  during and after the end of the application.
- A second application checks the lifecycle there, with `eval` blocked: calls and events before the start, the order of
  hooks at the start and the end, a failed start, quitting while starting, a refused quit, a missing module, a crash with
  calls running and waiting, events and messages from the page, and windows that close and take over.
- The existing tests for desktop and server mode pass. One snapshot changes, for cancelling without a window.
- By hand in Chrome (done), Firefox and Safari (to do): the example, with a Content-Security-Policy.
- FluidUI, in step 4: CI already builds the demo for js/wasm. It also builds the example and opens it in a headless browser
  with software WebGL, to check the first frame, a click, typing, a resize, a service that is called from the user
  interface, and a failed start. The existing browser scripts of FluidUI keep covering editing and graphics recovery.

The CI job is required for PRs that change v3. Its first step is `go vet` for js/wasm, so a new file in `pkg/application`
that does not compile there fails early. The message says what to do, with the command to repeat it locally:

```sh
cd v3
GOOS=js GOARCH=wasm go vet ./pkg/application
```

## Reference Implementation

[`feat/v3-wasm-target`](https://github.com/Xelus22/wails/tree/feat/v3-wasm-target) has the platform with web frontends. It
includes the example, which works with both compilers. It does not have the neutral name, most of
[What a page can do](#what-a-page-can-do) or the FluidUI window.

[#6944](https://github.com/wailsapp/wails/pull/6944) by @oktalz has the FluidUI window, on a small platform of its own
without web frontends. It runs `examples/fluidui-browser`, and a larger game, without changes to their source. It starts the
module with a script in the page instead of `wails_wasm.js`.
[#6943](https://github.com/wailsapp/wails/pull/6943) fixes a custom element that is drawn again and again while the
pointer rests on it. This concerns the desktop too, so it is separate.

## Maintenance Plan

The author maintains the platform and handles its issues. The FluidUI window shares its renderer with the desktop, so its
host needs review and help from people who know FluidUI. @oktalz wrote its prototype and has offered to help
with it. Nearly all of the code of the platform is in files that only compile for `js`.
If it breaks and nobody repairs it, maintainers can take its CI job out of the required results or remove the target,
without affecting other platforms.

## Conclusion

Applications with a web frontend or FluidUI gain a serverless web version from the code they have. For Wails it is a small,
separate platform that reuses the existing runtime bridge and the browser renderer that FluidUI already has.
