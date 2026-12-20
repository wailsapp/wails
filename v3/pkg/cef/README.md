# CEF backend for Wails v3 (unsupported)

> [!WARNING]
> **This is unsupported, experimental code.**
>
> - It is on the `experimental/CEF` branch only. It is not part of any Wails
>   release and is not covered by Wails support.
> - It can change, break or be removed at any time, without notice and without
>   a migration path.
> - It is not ready for production. Some features do nothing yet (see
>   [Known gaps](#known-gaps)), and Windows and Linux have had less testing
>   than macOS.
> - You use it at your own risk.

The CEF backend renders a Wails v3 application with the
[Chromium Embedded Framework](https://bitbucket.org/chromiumembedded/cef)
(CEF) instead of the system webview. Every user gets the same Chromium. The
cost is an application about 200MB larger, slower to start and heavier on
memory.

Application code does not change. CEF is a build option: the `cef` build tag.

This folder holds no Go code. The backend is part of
`github.com/wailsapp/wails/v3/pkg/application`:

- `pkg/application/cef_*.go` and `webview_window_cef_*.go` are the backend.
  They compile only with `-tags cef`.
- Native-backend files carry `!cef`, so the two backends never compile
  together.
- The `setup:cef`, `build:cef`, `package:cef` and `run:cef` tasks are in
  `internal/commands/build_assets/<os>/Taskfile.yml`. `wails3 init` copies them
  into new projects.

| Platform | State on this branch |
|---|---|
| macOS (arm64, amd64) | Most complete. Builds, packages, runs; bindings work. |
| Linux (arm64, amd64) | Early. Tested on arm64 with GTK4: builds, packages, runs; bindings work. |
| Windows (amd64, arm64) | Early. Tested on amd64: builds and packages. |

## What you need

- Go and Node.js, as for any Wails v3 project.
- About 1GB of free disk space for the CEF download and builds.
- **Windows:** a C compiler, because a CEF build uses cgo. Install
  [MinGW-w64](https://www.mingw-w64.org/) and put its `bin` folder on `PATH`.
  Check with `gcc --version`. You do not need Unix tools: the tasks use
  PowerShell and the `curl.exe` and `tar.exe` that ship with Windows.
- **Linux:** the packages for a normal Wails build (GTK4 and its development
  headers).
- **macOS:** the Xcode command line tools.

## Get the branch

```bash
git clone --branch experimental/CEF https://github.com/wailsapp/wails.git wails-cef
cd wails-cef/v3
go install ./cmd/wails3
wails3 version
```

The CEF tasks come from this `wails3`, so it must be the one on your `PATH`.
`wails3 version` must show a `-dev` version. If it shows a release, put
`$(go env GOPATH)/bin` (or your `GOBIN`) first on your `PATH`.

## Test the code

Do these in order. Each one tests more of the backend than the one before.

### 1. Compile checks (any platform)

From `wails-cef/v3`. These need no CEF download. They make sure the native
backends still build on this branch:

```bash
go build ./pkg/application/
GOOS=windows GOARCH=amd64 go build ./pkg/application/
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags purego ./pkg/application/
```

The same in PowerShell on Windows:

```powershell
go build ./pkg/application/
$env:GOOS = "linux"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -tags purego ./pkg/application/
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

### 2. Backend tests

These run the `pkg/application` tests with `-tags cef`, from `wails-cef/v3`.
They need [Task](https://taskfile.dev) and a CEF distribution. Step 3 below downloads one into your project's `build/cef`; you
can point `CEF_ROOT` at that.

```bash
task test:cef CEF_ROOT=/path/to/cef
task test:cef CEF_ROOT=/path/to/cef -- -run TestScreen -v   # go test flags work
```

On Linux the tests need a display and a session bus. On a machine without them:

```bash
dbus-run-session -- xvfb-run -a task test:cef CEF_ROOT=/path/to/cef
```

### 3. End-to-end check (all platforms)

Make the app in [Make a CEF application](#make-a-cef-application), then:

1. Run it with `wails3 task run:cef`. The template page must show.
2. Type a name and click **Greet**. The reply comes from Go, so this tests
   the bindings.
3. Look at the clock at the bottom of the page. Go sends it every second, so
   this tests events.
4. While the app runs, `curl http://127.0.0.1:9222/json` must list a page at
   `wails://localhost/`.

## Make a CEF application

### Step 1: Make a project

```bash
cd ~/projects
wails3 init -n hello-cef -t vanilla
cd hello-cef
go mod edit -replace github.com/wailsapp/wails/v3=$HOME/projects/wails-cef/v3
go mod tidy
```

The `replace` line is necessary: the published Wails module does not contain
the CEF backend. Use the path of your clone. On Windows, write it with forward
slashes, for example `C:/Users/you/projects/wails-cef/v3`.

### Step 2: Build

```bash
wails3 task build:cef
```

The first build downloads CEF into `build/cef`: about 130MB on macOS, 170MB on
Windows and 310MB on Linux. It is a pinned build (CEF 151.3.24, Chromium
151.0.7922.174), checked against a SHA-1 in the Taskfile. A download that does
not match is deleted. The project's `.gitignore` excludes `build/cef`.

To use a CEF copy that you already have:

```bash
wails3 task build:cef CEF_ROOT=/opt/cef
```

The binary from this step does not run by itself. CEF needs its runtime files
beside it. Step 3 adds them.

### Step 3: Run

```bash
wails3 task run:cef
```

This builds, assembles the CEF runtime in `bin/`, and starts the app. It also
opens the Chrome DevTools Protocol on port 9222 while the app runs.

There is no `wails3 dev` for CEF. A CEF app runs only from its assembled
bundle, so it cannot use the Vite dev server. `run:cef` builds the frontend
for production each time.

### Step 4: Package

```bash
wails3 task package:cef
```

What you ship is in `bin/`:

- **macOS:** `bin/hello-cef.app`, with the CEF framework and five helper apps
  in `Contents/Frameworks`. Each helper is a copy of your executable.
- **Windows:** `bin/hello-cef.exe` with `libcef.dll`, the other CEF DLLs,
  the `.pak`, `.dat` and `.bin` files, and a `locales` folder.
- **Linux:** `bin/hello-cef` with `libcef.so`, the same resource files and a
  `locales` folder.

Ship the whole bundle or folder. CEF is needed only to build, so a shipped app
does not depend on the CEF download server.

### Debugging a packaged app

```bash
WAILS_CEF_DEVTOOLS_PORT=9222 ./bin/hello-cef.app/Contents/MacOS/hello-cef   # macOS
WAILS_CEF_DEVTOOLS_PORT=9222 ./bin/hello-cef                                # Linux
```

> [!CAUTION]
> Never set `WAILS_CEF_DEVTOOLS_PORT` in a shipped build. The port lets any
> local process run JavaScript in your app. It is off unless you set it.

### Existing projects

`wails3 init` adds the CEF tasks only to new projects. To add them to an
existing project, make a new project as in Step 1 and copy into yours:
`build/<os>/Taskfile.yml` for each platform, the four `*:cef` tasks from the
root `Taskfile.yml`, and the `build/cef` line from `.gitignore`. Compare the
platform Taskfiles before you overwrite yours, so you keep your own changes.
This route has not been tested.

## Building without the Taskfile

`$CEF_ROOT` is the folder that holds the CEF distribution. The macOS and Linux
examples are for a Unix shell.

```bash
# macOS
export CGO_CFLAGS="-I$CEF_ROOT"
export CGO_LDFLAGS="-F$CEF_ROOT/Release -framework 'Chromium Embedded Framework'"
go build -tags cef -o myapp .

# Linux
export CGO_CFLAGS="-I$CEF_ROOT"
export CGO_LDFLAGS="-L$CEF_ROOT/Release -lcef -Wl,-rpath,\$ORIGIN"
go build -tags cef -o myapp .
```

Windows, in PowerShell. MinGW links against the MSVC import library
`libcef.lib`:

```powershell
$cef = "C:/path/to/cef"
$env:CGO_ENABLED = "1"
$env:CGO_CFLAGS = "-I$cef"
$env:CGO_LDFLAGS = "$cef/Release/libcef.lib"
go build -tags cef -o myapp.exe .
```

On Windows, use forward slashes in these paths: cgo refuses a linker argument
with a backslash (`invalid flag in go:cgo_ldflag`). After a manual build, use
`wails3 task package:cef` to assemble the runtime.

To fetch CEF from a mirror, or to use another CEF build:

```bash
wails3 task setup:cef CEF_BASE_URL=https://cef.example.com/binaries   # checksum still checked
wails3 task setup:cef CEF_VERSION=<version> CEF_SHA1=<sha1>           # refused without a matching SHA-1
```

## Known gaps

These do nothing or return an error in a CEF build, on all platforms:

- printing
- global shortcuts and autostart
- `SetIcon` and the system accent colour

Also on macOS:

- application-level events, such as activation and theme changes (window
  events work)
- `SetResizable`, a window's own menu, and the menu bar calls (these work on
  Linux)

Request bodies and running copies behave differently from the system webview:

- Chromium does not give the application the contents of a `Blob`, `File`,
  `FormData` or stream request body. A script that Wails adds to every page it
  serves sends such bodies as plain bytes instead, for `fetch` and for
  `XMLHttpRequest`. It holds the whole body in memory. It does not cover a
  worker, a synchronous `XMLHttpRequest` or a plain HTML form with a file.
  Those get a `501` response, and your handler does not run. Send an
  `ArrayBuffer` from a worker. `navigator.sendBeacon` throws a `TypeError`,
  because Chromium allows it only on `http` and `https` pages.
- When two copies of the application run at the same time, each has its own
  cookies and local storage, because Chromium allows one process for each
  profile directory. Use the `SingleInstance` option if only one copy must run.
- All windows that show the application's own pages share one zoom level.
  `SetZoom` and the `Zoom` option of one window change the others too. The
  application starts at 100%, whatever the zoom was when it last ran.
- The first page of a window made with `HTML`, or after `SetHTML`, has the
  address `/?wails-window-html=<window id>`. Relative URLs in it go to the
  application's assets.
- Under XWayland on the Weston compositor, `document.hasFocus()` is false in a
  window that has the focus. Other Wayland desktops have not been tested.

Other features work as on the system webview: bindings, events, window events,
key bindings, dialogs, menus, context menus, file drops, frameless windows and
dragging, the system tray, screen information, window size and state, zoom,
navigation and `ExecJS`.

On macOS, the transparent and translucent backdrops work as well
(`MacBackdropTransparent`, and `MacBackdropTranslucent` with
`TranslucentMaterial` to pick the material): transparent parts of the page
show the desktop, or the effect view behind the browser. The Liquid Glass
backdrop does not yet.

On macOS, CEF builds use `--use-mock-keychain`, so there is no Keychain prompt
at first launch. As a result, Chromium encrypts stored cookies and similar data
with a well-known key, not a Keychain-protected one. That data stays in the
app's own data folder.
