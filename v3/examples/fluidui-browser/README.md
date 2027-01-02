# fluidui-browser

A FluidUI application that is also a web page. `main.go` is the same for both.

```sh
go run .    # the desktop application
```

For the browser, build it with `GOOS=js GOARCH=wasm` and put three files beside each other:

```sh
mkdir -p dist
GOOS=js GOARCH=wasm go build -tags production -trimpath -ldflags "-s -w" -o dist/app.wasm .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" index.html dist/
```

Any static host can serve `dist`, if it sends `app.wasm` as `application/wasm`. To try it on
this computer, run `python3 -m http.server -d dist` and open <http://localhost:8000>.

The module is about 13 MB gzipped, most of it the renderer and the bundled fonts, so have the
host compress it.

## The page

`index.html` starts the module and is yours to change. It has two things to go by:

- The window gets a `wails:ready` event once the first frame is drawn.
- `go.run` returns when the application quits. `go.exit` is given the exit code, which is
  not 0 if the application failed, and the console then has the reason.

## What is different in the browser

- **There is no accessibility.** The interface is drawn on a canvas, and a screen reader finds
  nothing in it.
- The page is the application's one window. It opens the first `NewFluidUIWindow`, and any other
  window is reported to `ErrorHandler`. A window with a web frontend is not supported.
- Closing the page ends the application at once, without `ShouldQuit`, `OnShutdown` or
  `ServiceShutdown`. Save as things change. `events.Common.WindowHide` is the last word an
  application hears as a page goes to the background.
- There are no files. Use `syscall/js` to reach the browser's storage, in a file with
  `//go:build js`.
- Fonts are the bundled ones and those the application brings: `View.FallbackFontData`, or
  `view.FallbackFonts` for a view file. Inter has no Chinese, Japanese, Korean or Arabic.
- Go and drawing share the page's one thread, so long work stops the interface, also from a
  goroutine.
- Wails' dialogs, menus, system tray, global shortcuts and updater do nothing or return an error.
- It needs WebGL2.
