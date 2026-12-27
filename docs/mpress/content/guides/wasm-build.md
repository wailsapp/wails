---
title: "WebAssembly Build"
description: "Run Wails applications in a web page without a server"
slug: "guides/wasm-build"
sourcePath: "guides/wasm-build.md"
---

Compiled with `GOOS=js GOARCH=wasm`, a Wails application runs inside a web page. The Go code, its services and events work as on the desktop, and any static web host can serve the result. This is experimental.

To run Go on a server and open the application in browsers, see [Server Build](/guides/server-build/).

## Build

A web build is your built frontend with three more files next to its `index.html`. Build the frontend first, and copy it to a new `dist` directory. In a project made from a template, it is in `frontend/dist`:

```bash
(cd frontend && npm run build)
mkdir -p dist && cp -r frontend/dist/. dist/

wails=$(go list -f '{{.Dir}}' github.com/wailsapp/wails/v3/pkg/application)

GOOS=js GOARCH=wasm go build -tags production -trimpath -ldflags "-s -w" -o dist/app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
cp "$wails/wails_wasm.js" dist/
```

Load the scripts in `index.html` before your frontend:

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

`data-app` is relative to `wails_wasm.js`, not to the page.

This is for a frontend that bundles `@wailsio/runtime` from npm. One that loads `/wails/runtime.js` instead needs a copy of that file, as there is no Wails server to provide it:

```bash
mkdir -p dist/wails
cp "$wails/../../internal/assetserver/bundledassets/runtime.js" dist/wails/
```

Import it with a relative path, such as `./wails/runtime.js`, if the site is not at the root of its host. Do not add `async`, `defer` or `type="module"` to the first two scripts, which must run before the runtime loads.

The frontend can call Go right away. Calls wait until the application has started. If it cannot start, or ends, calls fail and the window gets a `wails:wasm:failed` event. Its `detail` says what happened, including why it could not start, or the exit code of a crash. Errors that Go prints are in the browser console. `window._wailsWasm.failure` has the same text, for scripts that load later.

Events wait until the scripts of the page have loaded. Listeners that are added later miss earlier events. That includes those that a module adds after a top-level `await`, so add listeners first.

`v3/examples/wasm` is a complete application for the desktop and the web.

## Code for one platform

Go only compiles files that end in `_js.go` for the web, and leaves out those that start with `//go:build !js`. Use this for whatever a browser does not have, such as files, processes and cgo packages:

```go
// store.go
type Store interface {
    Save(value string) error
}

// store_js.go uses localStorage
func newStore() Store { return localStorage{} }

// store_native.go, with //go:build !js, uses a file
func newStore() Store { return fileStore{} }
```

Move `//go:embed` of the frontend into a native file as well. Otherwise the module contains the frontend a second time.

Reading a property that throws, such as `localStorage` when the user blocks site data, crashes Go. `Call` is safe, because its exceptions become a panic that Go can recover from. The example shows this in `store_js.go`.

A function that JavaScript calls must not wait for a promise, as that stops the page. Service methods can: they run in their own goroutine.

## TinyGo

[TinyGo](https://tinygo.org) 0.45 or later makes smaller modules. Use the `wasm_exec.js` that comes with it:

```bash
tinygo build -target wasm -no-debug -tags production -o dist/app.wasm .
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" dist/
```

Give each `http.Client` a `Transport`, for example `&http.Transport{}`. Without one, TinyGo does not use the browser's `fetch`.

A panic outside a service method ends the application, as with standard Go. The `wails:wasm:failed` event then says that it crashed, without an exit code.

## Lifecycle

Services, `ApplicationStarted`, `ShouldQuit` and shutdown hooks run in the same order as on the desktop. The browser decides about the page, though:

- When the user closes, reloads or leaves the page, `ShouldQuit`, `WindowClosing` hooks and shutdown hooks do not run. Save changes when they happen, or at the latest on the page's `visibilitychange` event.
- A browser may keep a page that the user leaves, and show it again when they go back. Go then continues where it was, without starting again.
- Reloading starts Go again with empty memory. `Window.Reload` does the same.
- A browser slows down timers in hidden tabs. It may also freeze a page and continue it later, or discard it.
- Closing the last window does not end the application. Call `app.Quit()` for that.
- Every tab runs its own application, and all of them share the site's storage. `SingleInstance` has no effect.

## Limits

- The window that was made first stands for the page, even if it is `Hidden`. When it closes, the next one takes over. Only this window runs `ExecJS` and becomes ready. The options `URL`, `HTML`, `JS` and `CSS` have no effect.
- Setting the title of that window and reading its size work. It cannot be hidden or resized, and there are no events for focus or size.
- Dialogs, menus, the system tray, the clipboard, screens, streams, key bindings, global shortcuts, notifications and dock badges are not available. Calls from the frontend to open a dialog fail. In Go, the callbacks of a message dialog never run, so do not wait for them.
- There is no Wails server. `Assets.Handler`, middleware and the `Route` of a service have no effect, and a custom `Transport` is not used for calls.
- The updater can find an update but not install it. Reloading the page gets the version that the host has.
- `net/http` uses `fetch`, so other sites must allow requests with CORS headers.
- A Content-Security-Policy needs `'wasm-unsafe-eval'`, and `'unsafe-eval'` if you call `ExecJS`.
- Errors from Go reach the frontend as an `Error` with a message, without their type or cause.
- `System.IsMobile`, `IsDesktop` and `IsServer` are all false. In Go, check `runtime.GOOS == "js"`.
- `Browser.OpenURL` opens a tab, which browsers may block unless it follows a click. `Browser.OpenFile` returns an error.
- A production build replaces the context menu of the browser as on the desktop. Set `--default-contextmenu: show` in the CSS of `body` to keep it.
- Flags and the environment are empty until Go has started, when the window gets a `wails:runtime-config-ready` event. Check `window._wails.environment` first, as that may have happened already.
- The runtime looks for an optional `/wails/custom.js`, so the browser may log a harmless 404.
- Everybody who opens the page can read the module. Do not put secrets in it.
