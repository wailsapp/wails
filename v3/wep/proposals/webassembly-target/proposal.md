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

Let a Wails v3 application compile with `GOOS=js GOARCH=wasm` and run inside a web page, without a server. Services,
generated bindings and events work as on the desktop. The target is experimental and opt-in: only a build with
`GOOS=js` contains it.

## Motivation

Some applications are useful both installed and as a link. Server mode covers this when Go should run on a server.
It does not fit applications that need the user's own device or data, or whose authors do not want to run a server.

Browsers offer many device and file APIs, but only to the page itself, so a server cannot use them for the application.
The rest of such an application is often ordinary Go that a browser can run.

Today `pkg/application` does not compile for js/wasm, so such an application needs its own replacement for the bindings,
the events and the runtime bridge.

## Detailed Design

`js` becomes a platform like the others, selected by `GOOS`:

1. `application_js.go` and `webview_window_js.go` implement `platformApp` and `webviewWindowImpl`. The window that was
   made first stands for the page, and when it closes, the next one takes over. What a page cannot do does nothing or
   returns an error, as in server mode.
2. `internal/operatingsystem`, `internal/fileexplorer`, `internal/assetserver`, `internal/browser`, `pkg/updater` and the
   dock and notifications services each get a small `_js.go` file.
3. `pkg/application/wails_wasm.js` starts the module. It provides `window.wails.invoke` and
   `window.wails.invokeAsync`, the bridge that `@wailsio/runtime` already uses on Android. The runtime does not change.

### Where it fits

The new platform plugs into the two interfaces that every platform implements. Everything above and below it is shared.

```mermaid
flowchart TB
    app["<b>Wails application</b><br/>services, events, app.Run()"]
    core["<b>pkg/application</b><br/>bindings, events, windows, message processor"]
    native["<b>Existing platforms</b><br/>Windows, macOS, Linux,<br/>Android, iOS, server"]
    web["<b>Browser, GOOS=js (new)</b><br/>application_js.go<br/>webview_window_js.go"]
    loader["<b>wails_wasm.js (new)</b><br/>starts app.wasm, queues calls,<br/>reports failures"]
    runtime["<b>@wailsio/runtime</b><br/>unchanged"]
    page["<b>Frontend</b><br/>with generated bindings"]

    app <-->|"public Go API, unchanged"| core
    core <-->|"platformApp, webviewWindowImpl"| native
    core <-->|"platformApp, webviewWindowImpl"| web
    web <-->|"window._wailsWasm"| loader
    native <-->|"existing transports"| runtime
    loader <-->|"window.wails.invoke, invokeAsync"| runtime
    runtime <--> page

    classDef new stroke:#d33,stroke-width:3px
    class web,loader new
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

The frontend and the Go services are the same in both builds. Only code that talks to the platform differs, and Go's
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

The page loads the scripts in this order:

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

The bridge depends on names inside the runtime, such as `window._wailsAndroidCallback`. The test in CI runs the real runtime
bundle, so a change to that bridge that breaks this target does not go unnoticed.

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
| The last window closes | The application keeps running until `app.Quit()` | As in server mode |
| A second tab opens | It runs its own application, `SingleInstance` has no effect | Android and iOS keep one instance themselves |
| Go crashes | Calls are rejected, and `wails:wasm:failed` has the exit code, or the error with TinyGo | On the desktop, the window is gone |

There is no Go event for a page that is hidden or frozen, as Wails has no common one for mobile either. Applications can
use the page's `visibilitychange` event.

There is no new Go API, option or CLI command. For the page there are the `data-app` attribute, the `wails:wasm:failed`
event and `window._wailsWasm.failure`. An application builds with `go build` and copies `wasm_exec.js` and
`wails_wasm.js` next to its frontend. A frontend that does not bundle `@wailsio/runtime` needs a copy of `runtime.js` too.

`application.System.IsMobile`, `IsDesktop` and `IsServer` are all false, although exactly one of them is documented to be
true, and `system_test.go` checks that. CI does not run that test for this target. A page is none of these,
and a new `IsWeb` would be public API for an experiment. Until then, `runtime.GOOS == "js"` tells. I am happy to add it if maintainers prefer that.

Platform-specific modules need nothing from Wails. Go's own build constraints choose between, for example,
`store_js.go` and `store_native.go` behind an interface of the application. The guide and the example show this.

Impact on existing platforms: the build constraints of four files learn about `js`. Four shared files change by a few
lines:

- `webview_window.go`: a platform can deliver the events of a window without evaluating script. No other one does so yet.
- `messageprocessor.go`: cancelling a call no longer needs a window, just as the call itself does not.
- `application.go`: a platform can learn that `Run` failed, and why. No other one does so yet.
- `internal/browser/browser.go`: `OpenFile` returns an error in a page, which has no files to open.

### Implementation steps

1. One PR with the platform, its CI tests, the guide and the example.
2. If there is interest, a second PR with a Taskfile task, like `build:server` for server mode.

## Non-Goals

- `wails3 build` and `wails3 dev` support, and templates, in the first PR. These can follow once the target has proved
  itself.
- Dialogs, clipboard, menus, key bindings, notifications, dock badges, streams and more than one visible window.
- The Wails asset server: the `Route` of a service, `Assets.Handler`, middleware and calls through a custom `Transport`.
- Installing updates. Reloading the page gets the version that the host has.
- Go events for a page that is hidden or frozen.
- Running Go in a Web Worker. Some APIs, such as those that ask the user for a file or device, only exist on the page.
- A registry or other mechanism for swapping modules.
- Requiring or bundling TinyGo.

## Platform Considerations

- **Windows, macOS, Linux, Android, iOS, server mode**: no change, except that a call can be cancelled without a window.
- **Browsers**: meant for current versions of all major browsers. Tested in Chrome 147 so far. APIs that an application
  uses itself may need more, as not every browser has all of them.
- **TinyGo**: 0.45 also compiles the target, and passes the same tests when run by hand. This is a bonus, not a promise.

| Module, gzipped | Go 1.26 | TinyGo 0.45 |
|---|---|---|
| `examples/wasm` | 3.5 MB | 2.0 MB |

Built with `-tags production`, and `-ldflags "-s -w"` for Go or `-no-debug` for TinyGo.

## Pros/Cons

Pros:

- One codebase for desktop and web, with the same bindings.
- Static hosting. User data stays on the user's device, unless the application or a script in its page sends it elsewhere.
- Small and separate: mostly new files, few shared lines, no runtime change, no new Go API.

Cons:

- A download of several megabytes. `pkg/application` brings `net/http` and the updater, which a page does not need.
  Leaving them out would touch shared code, so it is not part of this proposal.
- One more platform to keep compiling, which CI checks with a build and a test in Node, in a job of its own.
- The bridge has the limits of the Android one: errors arrive as a plain `Error`, without their type or cause (#6053).

## Alternatives Considered

- **Server mode**: needs a server, and cannot reach the user's devices.
- **A `Transport` in the application**: `pkg/application` does not compile for js, so there is nothing to plug it into.
- **An HTTP layer in a Service Worker**: keeps the default transport for calls, but adds a second script lifecycle, a first load
  that the worker does not control until it claims the page, and copies of every message. Events would still need a
  bridge.
- **A new bridge in `@wailsio/runtime`**: a cleaner name than the Android one, but it changes both runtime bundles for
  no gain in function. It can be done later without affecting applications.
- **A `wasm` build tag, like `server`**: `GOOS` already says it.

## Backwards Compatibility

Nothing that compiles today stops compiling. On existing platforms, only cancelling a call without a window differs: it
now works instead of returning an error. The target would be an experiment on the same terms as those in the
[WEP guide](../../README.md#do-i-need-a-wep), outside the stable compatibility contract. Its behaviour may change, and
what it adds for applications and pages would go through a WEP before it becomes stable. If this is accepted, the first
PR also adds the target to the list of experiments in that guide.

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

## Reference Implementation

[`feat/v3-wasm-target`](https://github.com/Xelus22/wails/tree/feat/v3-wasm-target). It includes the example, which
works with both compilers.

## Maintenance Plan

The author maintains the target and handles its issues. Nearly all of its code is in files that only compile for `js`.
If it breaks and nobody repairs it, maintainers can take its CI job out of the required results or remove the target,
without affecting other platforms.

## Conclusion

Applications gain a serverless web version from the code they have. For Wails it is a small, separate platform that
reuses the existing runtime bridge.
