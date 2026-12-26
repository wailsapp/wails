---
title: "WebAssembly Build"
description: "Run Wails applications in a web page without a server"
slug: "guides/wasm-build"
sourcePath: "guides/wasm-build.md"
---

Compiled with `GOOS=js GOARCH=wasm`, a Wails application runs inside a web page. The Go code, its services and events work as on the desktop, and any static web host can serve the result. This is experimental.

To run Go on a server and open the application in browsers, see [Server Build](/guides/server-build/).

## Build

A web build is your frontend with three more files next to `index.html`:

```bash
wails=$(go list -f '{{.Dir}}' github.com/wailsapp/wails/v3/pkg/application)

GOOS=js GOARCH=wasm go build -tags production -ldflags "-s -w" -o dist/app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
cp "$wails/wails_wasm.js" dist/
```

Load the scripts in `index.html` before your frontend:

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

This is for a frontend that bundles `@wailsio/runtime` from npm. One that loads `/wails/runtime.js` instead needs a copy of that file too, as there is no Wails server to provide it. Do not add `async`, `defer` or `type="module"` to the first two scripts, which must run before the runtime loads.

The frontend can call Go right away. Calls wait until the application has started. If it cannot start, or ends, calls fail and the window gets a `wails:wasm:failed` event whose `detail` is the reason. `window._wailsWasm.failure` has it too, for scripts that load later.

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

A function that JavaScript calls must not wait for a promise, as that stops the page. Service methods can: they run in their own goroutine.

## TinyGo

[TinyGo](https://tinygo.org) 0.45 or later makes smaller modules. Use the `wasm_exec.js` that comes with it:

```bash
tinygo build -target wasm -no-debug -tags production -o dist/app.wasm .
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" dist/
```

Give each `http.Client` a `Transport`, for example `&http.Transport{}`. Without one, TinyGo does not use the browser's `fetch`.

A panic outside a service method ends a standard Go application. With TinyGo, the page is not told, and calls may wait forever.

## Limits

- The window that was made first stands for the page. Setting its title and reading its size work. It cannot be resized, and other windows are not shown.
- Dialogs, menus, the system tray, the clipboard, screens, streams and global shortcuts are not available.
- Shutdown hooks run when the application quits, but not when the user closes or reloads the tab. Save changes when they happen.
- `net/http` uses `fetch`, so other sites must allow requests with CORS headers.
- A Content-Security-Policy needs `'wasm-unsafe-eval'`, and `'unsafe-eval'` if you call `ExecJS`.
- Errors from Go reach the frontend as an `Error` with a message, without their type or cause.
- `System.IsMobile`, `IsDesktop` and `IsServer` are all false. In Go, check `runtime.GOOS == "js"`.
- `Browser.OpenURL` opens a tab, which browsers may block unless it follows a click.
- Flags are empty until Go has started, when the window gets a `wails:runtime-config-ready` event.
- The runtime looks for an optional `/wails/custom.js`, so the browser may log a harmless 404.
- Everybody who opens the page can read the module. Do not put secrets in it.
