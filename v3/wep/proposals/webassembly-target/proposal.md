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
generated bindings and events work as on the desktop. The target is experimental.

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
   made first stands for the page. What a page cannot do does nothing or returns an error, as in server mode.
2. `internal/operatingsystem`, `internal/fileexplorer`, `internal/assetserver`, `internal/browser` and `pkg/updater`
   each get a small `_js.go` file.
3. `pkg/application/wails_wasm.js` starts the module. It provides `window.wails.invoke` and
   `window.wails.invokeAsync`, the bridge that `@wailsio/runtime` already uses on Android. The runtime does not change.

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

This depends on names inside the runtime, such as `window._wailsAndroidCallback`. The test in CI runs the real runtime
bundle, so a change to that bridge that breaks this target does not go unnoticed.

The page can start before Go does. The script queues calls and messages until Go connects, and events until the runtime
has loaded. If the application cannot start or ends, waiting and running calls are rejected and the page gets a
`wails:wasm:failed` event. Shutdown hooks finish when the application quits, but not when the user closes or
reloads the tab, which ends it at once.

Go calls the event dispatcher directly instead of evaluating script source. A Content-Security-Policy therefore only
needs `'wasm-unsafe-eval'`, which WebAssembly always does.

There is no new Go API, option or CLI command. An application builds with `go build` and copies `wasm_exec.js` and
`wails_wasm.js` next to its frontend. A frontend that does not bundle `@wailsio/runtime` needs a copy of `runtime.js` too.

`application.System.IsMobile`, `IsDesktop` and `IsServer` are all false, although exactly one of them is documented to be
true, and `system_test.go` checks that. CI does not run that test for this target. A page is none of these,
and a new `IsWeb` would be public API for an experiment. Until then, `runtime.GOOS == "js"` tells. I am happy to add it if maintainers prefer that.

Platform-specific modules need nothing from Wails. Go's own build constraints choose between, for example,
`store_js.go` and `store_native.go` behind an interface of the application. The guide and the example show this.

Impact on existing platforms: the build constraints of four files learn about `js`. No other existing Go file changes.

## Non-Goals

- `wails3 build` and `wails3 dev` support, and templates. These can follow once the target has proved itself.
- Dialogs, clipboard, menus, streams and more than one visible window.
- Running Go in a Web Worker. Some APIs, such as those that ask the user for a file or device, only exist on the page.
- A registry or other mechanism for swapping modules.
- Requiring or bundling TinyGo.

## Platform Considerations

- **Windows, macOS, Linux, Android, iOS, server mode**: no change.
- **Browsers**: meant for current versions of all major browsers. Tested in Chrome 147 so far. APIs that an application
  uses itself may need more, as not every browser has all of them.
- **TinyGo**: 0.45 also compiles the target. This is a tested bonus, not a promise.

| Module, gzipped | Go 1.26 | TinyGo 0.45 |
|---|---|---|
| `examples/wasm` | 3.5 MB | 1.9 MB |

Built with `-tags production`, and `-ldflags "-s -w"` for Go or `-no-debug` for TinyGo.

## Pros/Cons

Pros:

- One codebase for desktop and web, with the same bindings.
- Static hosting. User data stays on the user's device, unless the application or a script in its page sends it elsewhere.
- Small and separate: mostly new files, no runtime change, no new API.

Cons:

- A download of several megabytes. `pkg/application` brings `net/http` and the updater, which a page does not need.
  Leaving them out would touch shared code, so it is not part of this proposal.
- One more platform to keep compiling, which CI checks with a build and a test in Node.
- The bridge has the limits of the Android one: errors arrive as a plain `Error`, without their type or cause (#6053).

## Alternatives Considered

- **Server mode**: needs a server, and cannot reach the user's devices.
- **A `Transport` in the application**: `pkg/application` does not compile for js, so there is nothing to plug it into.
- **An HTTP layer in a Service Worker**: keeps the default transport, but adds a second script lifecycle, a first load
  that has to be repeated, and copies of every message.
- **A new bridge in `@wailsio/runtime`**: a cleaner name than the Android one, but it changes both runtime bundles for
  no gain in function. It can be done later without affecting applications.
- **A `wasm` build tag, like `server`**: `GOOS` already says it.

## Backwards Compatibility

Nothing that compiles today changes. While the target is experimental, its behaviour may change.

## Security and Privacy

- Go code runs in the browser's sandbox with the rights of the page.
- The bridge is reachable from every script in the page, as on Android. The page and the application are one trust zone.
- Anybody can download and inspect the module, so it must not contain secrets. The guide says so.
- A Content-Security-Policy needs `'wasm-unsafe-eval'`. Only applications that call `ExecJS` need `'unsafe-eval'`.

## Test Plan

- CI builds `examples/wasm` and runs it in Node with the real frontend runtime: calls made before Go is ready, events, a
  listener that throws, errors, a swapped module, a host that sends the wrong content type, shutdown hooks, and calls
  during and after the end of the application.
- The existing tests for desktop and server mode pass unchanged.
- By hand in Chrome (done), Firefox and Safari (to do): the example, with a Content-Security-Policy.

## Reference Implementation

[`feat/v3-wasm-target`](https://github.com/Xelus22/wails/tree/feat/v3-wasm-target). It includes the example, which
works with both compilers.

## Maintenance Plan

The author maintains the target and handles its issues. Its code is in files that only compile for `js`. If it breaks
and nobody repairs it, maintainers can move its CI step out of the required checks or remove the target, without affecting
other platforms.

## Conclusion

Applications gain a serverless web version from the code they have. For Wails it is a small, separate platform that
reuses the existing runtime bridge.
