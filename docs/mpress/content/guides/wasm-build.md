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
wails=$(go list -m -f '{{.Dir}}' github.com/wailsapp/wails/v3)

GOOS=js GOARCH=wasm go build -tags production -ldflags "-s -w" -o dist/app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
cp "$wails/pkg/application/wasm/wails_wasm.js" dist/
```

Load the scripts in `index.html` before your frontend:

```html
<script src="wasm_exec.js"></script>
<script src="wails_wasm.js" data-app="app.wasm"></script>
<script type="module" src="main.js"></script>
```

The frontend can call Go right away. Calls wait until the application has started. If it cannot start, or ends, calls fail and the window gets a `wails:wasm:failed` event whose `detail` is the reason.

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

## Limits

- The first window stands for the page. Its title and size work. Other windows are not shown.
- Dialogs, menus, the system tray, the clipboard, screens, streams and global shortcuts are not available.
- `net/http` uses `fetch`, so other sites must allow requests with CORS headers.
- A Content-Security-Policy needs `'wasm-unsafe-eval'`, and `'unsafe-eval'` if you call `ExecJS`.
- Errors from Go reach the frontend as a message, without their cause.
- Everybody who opens the page can read the module. Do not put secrets in it.
