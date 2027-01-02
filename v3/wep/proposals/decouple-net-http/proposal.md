# Wails Enhancement Proposal (WEP)

## Decouple `net/http` from `internal/assetserver` and `pkg/application`

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: @Xelus22  
**Created**: 2027-01-02  
**Discussion**:  
**Implementor**: @Xelus22  
**Target**: Wails v3

## Summary

Decouple Wails v3's internal WebView asset-serving and IPC pipeline (`v3/internal/assetserver`, its five platform
`webview` backends, and `v3/pkg/application`) from Go's `net/http` standard library package, and introduce an opt-in
`wails_no_nethttp` build tag alongside `AssetOptions.FS` for offline production builds. Default builds keep full `http.Handler`
compatibility; builds with `-tags production,wails_no_nethttp` drop `net/http` and 33 transitive networking/TLS packages from
the binary, cutting stripped production binary sizes by **0.9–1.5 MiB** (and unstripped sizes by ~3 MiB).

## Motivation

Every Wails v3 desktop and mobile production binary currently links `net/http` — even when the application is completely
offline, serves only embedded `embed.FS` assets, and never opens a network socket or makes an outbound HTTP request.

Importing `net/http` transitively pulls in 34 stdlib and vendored packages, including `crypto/tls`, `crypto/mlkem`,
`crypto/hpke`, `net/textproto`, `mime/multipart`, `http2/hpack`, `idna`, and `unicode/norm`. None of these are used at
runtime by a production WebView application (`-tags production`, without `-tags server` or `-tags mcp`), because
requests arrive from native WebView resource callbacks (`WebResourceRequested`, `WKURLSchemeHandler`,
`WebKitURISchemeRequest`, `shouldInterceptRequest`) and responses go straight back to the WebView.

Today `net/http` is only used as a **vocabulary package** (`http.Handler`, `http.ResponseWriter`, `*http.Request`,
`http.Header`, `http.Flusher`, status codes, `http.Error`, `http.NoBody`, `http.MaxBytesReader`, `http.ServeContent`,
and `http.DetectContentType`). Removing it requires design agreement because:

1. `AssetOptions.Handler`, `AssetOptions.Middleware`, `AssetFileServerFS`, `BundledAssetFileServer`,
   `AssetServerTransport`, and `TransportHTTPHandler` expose `net/http` types in `pkg/application`.
2. In Go, if *any* compiled file in `pkg/application` or its dependencies imports `net/http`, the linker pulls the entire
   package graph into the binary.
3. All five platform `internal/assetserver/webview` backends (Windows, macOS CGo/purego, Linux GTK3/GTK4/purego, iOS,
   Android) plus `internal/webview2/pkg/edge` reference `net/http` types directly.

This also enables a future binary size reduction for the WebAssembly target proposed in
[#6836](https://github.com/wailsapp/wails/pull/6836) once `internal/assetserver` compiles for `GOOS=js` (currently
`baseURL` is undefined for `js`), where `net/http` is the single largest avoidable contributor to `.wasm` module size.

## Detailed Design

The change has two layers: an internal zero-`net/http` vocabulary used by the WebView pipeline in all builds, and a
build-tagged `net/http` compatibility bridge that stays enabled by default and is excluded under `-tags production,wails_no_nethttp`.

### Where it fits

```mermaid
flowchart TB
    app["<b>Wails application</b><br/>AssetOptions.FS (all builds)<br/>AssetOptions.Handler / Middleware (!wails_no_nethttp)"]
    core["<b>pkg/application</b><br/>runtime.js, /wails/runtime, /wails/stream,<br/>event payloads, Android asset bridge"]
    adapter["<b>net/http bridge (!wails_no_nethttp)</b><br/>adapter_nethttp.go, transport_nethttp.go,<br/>server mode, dev proxy, MCP"]
    as["<b>internal/assetserver</b><br/>AssetServer, assetFileServer,<br/>contentTypeSniffer, fallbackResponseWriter"]
    ah["<b>internal/assetserver/assethttp (new)</b><br/>Header, Request, ResponseWriter, Flusher,<br/>Handler, ServeContent, DetectContentType"]
    wv["<b>internal/assetserver/webview</b><br/>Windows, macOS (cgo + purego),<br/>Linux (gtk3 + gtk4 + purego), iOS, Android"]
    guard["<b>internal/buildguard (new)</b><br/>rejects wails_no_nethttp with !production,<br/>server, or mcp"]

    app --> core
    core <-->|"assethttp"| as
    core -.->|"only when !wails_no_nethttp"| adapter
    adapter <-->|"zero-copy Header cast"| as
    as --> ah
    wv --> ah
    as <--> wv
    core --> guard

    classDef new stroke:#d33,stroke-width:3px
    class ah,guard new
```

### One codebase, two builds

Applications that only serve static or embedded assets configure `AssetOptions.FS` once and can build in either mode:

```go
app := application.New(application.Options{
    Name: "MyApp",
    Assets: application.AssetOptions{
        FS: assets,
    },
})
```

```mermaid
flowchart LR
    source["<b>One codebase</b><br/>AssetOptions{FS: assets}"]

    subgraph default["go build -tags production"]
        direction TB
        d1["Default build (!wails_no_nethttp)"]
        d2["http.Handler, Middleware, server, dev proxy available"]
        d3["238 packages (includes net/http + crypto/tls)"]
        d1 --> d2 --> d3
    end

    subgraph minimal["go build -tags production,wails_no_nethttp"]
        direction TB
        m1["Minimal offline build (wails_no_nethttp)"]
        m2["Static fs.FS + /wails/runtime + /wails/stream"]
        m3["204 packages (zero net/http, zero crypto/tls)"]
        m1 --> m2 --> m3
    end

    source --> default
    source --> minimal
```

### 1. Lightweight internal vocabulary (`v3/internal/assetserver/assethttp`)

A small internal package with zero dependency on `net/http` (only `bytes`, `context`, `encoding/binary`, `errors`,
`fmt`, `io`, `maps`, `net/url`, `slices`, `strconv`, `strings`, `time`):

- **`Header`** (`map[string][]string`) with `Get`, `Set`, `Add`, `Del`, `Values`, `Clone`, and `CanonicalHeaderKey`
  matching `net/textproto.CanonicalMIMEHeaderKey`. Because the underlying type matches `http.Header`, the `!wails_no_nethttp`
  bridge converts between `assethttp.Header` and `http.Header` with zero copies.
- **`Request`** (`Method`, `URL`, `Header`, `Body`, `ContentLength`, `Host`, `RequestURI`, `RemoteAddr`, `Context()`,
  `WithContext()`) and `NewRequestWithContext` (including HTTP method token validation).
- **`ResponseWriter`**, optional **`Flusher`**, **`Handler`** (`ServeAsset`), **`HandlerFunc`**, **`NoBody`**,
  **`Error`**, **`NotFound`**, **`StripPrefix`**, **`MaxBytesReader`** / **`MaxBytesError`**.
- **Status codes & `StatusText(code int) string`** covering standard IANA HTTP status codes.
- **`DetectContentType([]byte) string`**: WHATWG MIME sniffing matching `http.DetectContentType` (including HTML, XML,
  PDF, images, audio/video, fonts, archives including RAR v5, WASM, and text/binary fallback).
- **`ServeContent`**: RFC 9110 conditional requests (`If-Match`, `If-Unmodified-Since`, `If-None-Match`,
  `If-Modified-Since`, `If-Range`), `HEAD`, single byte `Range` requests (`206 Partial Content`, `416 Requested Range
  Not Satisfiable` with cache header stripping) for media seeking in WebViews. Multi-range requests fall back to a
  full `200 OK` response.

### 2. Migrating `internal/assetserver`, `webview`, and `internal/webview2/pkg/edge`

- **`v3/internal/assetserver/webview`**: `webview.Request.Header()` returns `(assethttp.Header, error)` and
  `webview.ResponseWriter` embeds `assethttp.ResponseWriter`. All five platform backends (Windows, macOS CGo + purego,
  Linux GTK3 + GTK4 + purego, iOS, Android) switch from `http.*` to `assethttp.*`. Windows continues *not* to implement
  `Flusher`.
- **`v3/internal/webview2/pkg/edge`**: `ICoreWebView2WebResourceResponse.go` uses `assethttp.StatusText` instead of
  `http.StatusText`, removing the last `net/http` import from the Windows WebView2 package.
- **`v3/internal/assetserver`**: Core types (`AssetServer`, `assetFileServer`, `BundledAssetServer`, `contentTypeSniffer`,
  `fallbackResponseWriter`, `mimecache`, `common`, `assetserver_webview`) run natively on `assethttp`.
- **`v3/internal/assetserver/adapter_nethttp.go`** (`//go:build !wails_no_nethttp`): Bridges `http.Handler`, `Middleware`,
  `AssetServer.ServeHTTP`, `AttachServiceHandler`, `NewAssetFileServer`, `NewBundledAssetFileServer`, and
  `http.ServeContent` (so `assethttp.ServeContent` runs *only* under `wails_no_nethttp` and default builds preserve
  exact stdlib `http.ServeContent` behavior, including multi-range `206 multipart/byteranges`).
  - Preserves `*http.Request` protocol state (`TLS`, `Form`, `PostForm`, `MultipartForm`, `PathValue`, `Proto*`,
    `Trailer`, `GetBody`, `Pattern`) by carrying the original `*http.Request` in an opaque field on `assethttp.Request`
    and shallow-copying it with updated fields on the way back.
  - Preserves `Unwrap() http.ResponseWriter` (walking the `assethttp` wrapper chain to the original `http.ResponseWriter`
    so `http.ResponseController` reaches `Hijack`, `SetWriteDeadline`, etc.), `http.CloseNotifier` (required by
    frameworks such as Gin), and `http.Flusher` (exposed only when the wrapped `assethttp.ResponseWriter` implements
    `assethttp.Flusher`).

### 3. Decoupling `v3/pkg/application`

- Internal endpoints in `application.go` (`/wails/runtime.js`, `/wails/transport.js`, `/wails/custom.js`,
  `serveEventPayload`), `transport_http.go` (`/wails/runtime` + chunk reassembly), `transport_http_notserver.go`,
  `transport_http_server.go`, `stream_transport.go` (`/wails/stream`), and `application_android.go` (`serveAssetForAndroid`,
  which also drops its production `net/http/httptest` import) move to `assethttp`.
- `AssetOptions` gains **`FS fs.FS`** in all builds. If `Handler` is nil and `FS` is set, Wails serves `FS` directly
  via `assetserver.NewAssetFileServerHandler(opts.FS)`.
- Public `net/http`-typed symbols (`AssetOptions.Handler`, `AssetOptions.Middleware`, `Middleware`, `ChainMiddleware`,
  `AssetFileServerFS`, `BundledAssetFileServer`, `AssetServerTransport`, `TransportHTTPHandler`, `HTTPTransport.Handler`)
  move into `*_nethttp.go` files guarded by `//go:build !wails_no_nethttp`, with minimal `wails_no_nethttp` counterparts in
  `application_options_wails_no_nethttp.go`.
- `v3/internal/buildguard/guard_wails_no_nethttp.go` (`//go:build wails_no_nethttp && (server || mcp || !production)`) turns
  incompatible tag combinations into one clear compile-time error, matching the existing `purego` build guard.

### Implementation steps

1. Add `v3/internal/assetserver/assethttp` with unit tests verifying parity with `net/http`.
2. Migrate `v3/internal/assetserver/webview` (all 5 platforms) and `v3/internal/webview2/pkg/edge`.
3. Migrate `v3/internal/assetserver` core and add `adapter_nethttp.go` (`!wails_no_nethttp`).
4. Migrate `v3/pkg/application` internal handlers, add `AssetOptions.FS`, split `net/http` public API behind
   `!wails_no_nethttp`, and add `v3/internal/buildguard/guard_wails_no_nethttp.go`.
5. Add CI verification asserting `go list -tags "production,wails_no_nethttp" -deps ./pkg/application` contains neither
   `net/http` nor `crypto/tls`.

## Non-Goals

- Removing `net/http` from server mode (`-tags server`), dev mode (`!production`), or MCP (`-tags mcp`). Those modes
  genuinely need TCP HTTP servers, reverse proxying, or HTTP clients.
- Breaking `AssetOptions.Handler`, `AssetOptions.Middleware`, `AssetFileServerFS`, `BundledAssetFileServer`, or
  `http.Handler` service routes in default builds.
- Implementing a wire HTTP parser, HTTP/2, TLS, or network sockets in `assethttp`.
- Changing the frontend JS runtime (`@wailsio/runtime`) or IPC wire protocol.
- Adding a `wails3 build --no-nethttp` CLI flag in this initial change (can follow separately if desired).

## Platform Considerations

All five Wails v3 platforms are supported and gain zero-`net/http` production builds:

- **Windows**: WebView2 (`request_windows.go`, `responsewriter_windows.go`, `edge/ICoreWebView2WebResourceResponse.go`).
  The Windows `webview.ResponseWriter` continues to buffer until `Finish()` and omit `Flusher` (as on `master`,
  `contentTypeSniffer` above it still implements `Flush`).
- **macOS**: Both CGo (`*_darwin.go`) and purego (`*_darwin_purego.go`) `WKURLSchemeTask` paths migrate to `assethttp`
  and preserve `Flusher`.
- **Linux**: GTK3 (`*_linux_gtk3.go`), GTK4 (`*_linux.go`), and purego (`*_linux_purego.go`) WebKitGTK paths migrate in
  lockstep and preserve `Flusher`.
- **iOS**: `WKURLSchemeTask` (`request_ios.go`, `responsewriter_ios.go`) migrates to `assethttp`.
- **Android**: `request_android.go` and `application_android.go` migrate to `assethttp`, also removing `net/http/httptest`
  from production Android binaries.

### Measured binary size

Measured on a minimal offline Wails v3 app (`AssetOptions{FS: assets}`, single window) built with Go 1.26 and
`-ldflags "-s -w"`:

| Target | `-tags production` | `-tags production,wails_no_nethttp` | Delta |
|---|---:|---:|---:|
| `linux/amd64` (gtk3, CGo) | 9.38 MiB | 8.45 MiB | **-0.93 MiB (-9.9%)** |
| `linux/amd64` (purego, gtk3) | 9.18 MiB | 8.27 MiB | **-0.92 MiB (-10.0%)** |
| `windows/amd64` | 9.67 MiB | 8.22 MiB | **-1.45 MiB (-15.0%)** |
| `darwin/arm64` (purego) | 8.45 MiB | 7.11 MiB | **-1.34 MiB (-15.8%)** |

Transitive package count for `v3/pkg/application` on `linux/amd64` drops from **238** to **204** (-34 packages,
eliminating `net/http`, `crypto/tls`, `crypto/mlkem`, `crypto/hpke`, `mime/multipart`, `net/textproto`, `http2/hpack`,
and `idna`).

**Footprint & stacking**:
- `assethttp` itself compiles to only **22.9 KiB** in the binary, and `internal/assetserver` drops `net` as well.
- The standalone savings (0.93–1.45 MiB stripped; 1.29–2.04 MiB unstripped) are smaller than the full ~3.5 MiB
  cost of `net/http` because `http.Server` / `http.Transport` are already dead-code-eliminated in `-tags production`,
  and `pkg/updater` still keeps `crypto/x509`, `nistec`, `edwards25519`, `math/big`, and `encoding/xml` live.
- The tag name `wails_no_nethttp` matches the companion opt-in perf tags in
  [#6958](https://github.com/wailsapp/wails/pull/6958) (`wails_no_updater`) and
  [#6960](https://github.com/wailsapp/wails/pull/6960) (`wails_no_reflect`), and pairs with
  [#6957](https://github.com/wailsapp/wails/pull/6957) (drop `regexp`),
  [#6959](https://github.com/wailsapp/wails/pull/6959) (drop `net/http` from `webview2/pkg/edge`), and
  [#6962](https://github.com/wailsapp/wails/pull/6962) (lazy `AlphaAssets`). Combined
  (`-tags production,wails_no_nethttp,wails_no_updater,wails_no_reflect`), the shared crypto/reflect layers collapse
  together.
- Savings disappear if the application itself or a dependency imports `net/http` (for example, any of the four
  built-in `pkg/updater` providers).

## Pros/Cons

### Pros

- Cuts stripped binary size by **0.9–1.5 MiB** (10–16%) on offline desktop and mobile builds without packers like UPX.
- Drops 34 unused networking, TLS, and MIME packages from the dependency graph and attack surface.
- Zero breaking changes in default builds: existing `http.Handler` routers, middleware, server mode, dev proxy, and
  service routes work unmodified.
- `AssetOptions.FS` simplifies the common case of serving an `embed.FS` even in default builds.
- Isolates `net/http` to the boundary where real HTTP or user-provided `http.Handler`s exist.

### Cons

- Touches ~80 files across `internal/assetserver`, all 5 `webview` backends, and `pkg/application`.
- Adds an internal `assethttp` package (~1,150 lines of implementation across `header.go`, `status.go`, `http.go`,
  `sniff.go`, and `servecontent.go`) that Wails maintains instead of delegating to `net/http`.
- Introduces one more build tag (`wails_no_nethttp`) to keep green in CI.
- Default builds with custom `http.Handler`s go through a thin wrapper adapter (headers are zero-copy type conversions).

## Alternatives Considered

- **Replace `AssetOptions.Handler` directly (breaking change)**: Moves `net/http` integration into a separate subpackage
  so offline builds drop `net/http` by default without a build tag. Rejected for now because it breaks nearly every
  existing Wails v3 app, template, and example (`AssetFileServerFS`, custom `http.Handler` middleware, `http.Handler`
  services).
- **Parallel `minimal_assetserver` implementation without refactoring `internal/assetserver`**: Avoids touching existing
  code, but duplicates all 5 platform `webview` bridges, `transport_http.go`, `stream_transport.go`, and
  `serveEventPayload` — creating high maintenance risk and security drift.
- **Rely on Go linker dead-code elimination**: Does not work in practice; `net/http` `init()` functions and interface
  tables keep `crypto/tls` and HTTP/2 code live whenever `net/http` is imported.

## Backwards Compatibility

- **Default builds (`!wails_no_nethttp`)**: Fully backwards compatible for existing public APIs, middleware, server mode,
  `http.ServeContent` (including multi-range `206 multipart/byteranges`), `Hijack`, `SetWriteDeadline`,
  `http.CloseNotifier` (e.g. Gin), `r.TLS`, `r.Form`, `r.PathValue`, and custom transports embedding `*HTTPTransport`.
  `AssetOptions.FS` is purely additive; `Handler` takes precedence if both are set.
- **Opt-in `wails_no_nethttp` builds**: Applications passing `-tags production,wails_no_nethttp` must use `AssetOptions.FS` and
  cannot reference `AssetOptions.Handler`, `AssetOptions.Middleware`, `-tags server`, `-tags mcp`, or non-`production`
  builds; invalid tag combinations fail at compile time with a single error from `internal/buildguard`. Declaring a
  service `Route` under `wails_no_nethttp` fails fast at service startup with an explicit error.

## Security and Privacy

- **Body size limits**: `assethttp.MaxBytesReader` enforces the exact same payload ceilings (`maxRuntimeBodyBytes`,
  `maxChunkBodyBytes`, `streamMaxFrameBytes`) as `http.MaxBytesReader`.
- **Method & header validation**: `assethttp.NewRequestWithContext` rejects invalid HTTP method tokens, and
  `assethttp.CanonicalHeaderKey` matches `net/textproto.CanonicalMIMEHeaderKey` so case-insensitive lookups for
  `x-wails-window-id`, `x-wails-chunk-*`, `Origin`, and `Sec-Fetch-Site` behave identically.
- **Smaller attack surface**: Offline binaries built with `wails_no_nethttp` no longer link `net/http` or `crypto/tls`.

## Test Plan

- Unit tests in `v3/internal/assetserver/assethttp` verify `Header` operations, `CanonicalHeaderKey`, `StatusText`,
  `DetectContentType` (including RAR v5 and `0x7F`), `MaxBytesReader`, and `ServeContent` preconditions (`If-Range`,
  `If-None-Match`, `If-Match`, `If-Unmodified-Since`, `If-Modified-Since`, `416` header stripping, `Range` +
  `Content-Encoding`) directly against `net/http`.
- Unit tests in `v3/internal/assetserver/adapter_nethttp_test.go` verify `FromHTTPHandler` / `ToHTTPHandler`,
  `FromHTTPMiddleware`, `Flusher` preservation, `http.CloseNotifier`, `Unwrap` (`Hijack` / `SetWriteDeadline`), and
  `*http.Request` state (`TLS`, `FormValue`, `PathValue`).
- Unit tests in `v3/pkg/application` verify `AssetOptions{FS: ...}` serving and custom transports embedding
  `*HTTPTransport` with overridden `Handler()`.
- Existing `v3/internal/assetserver/...` (including golden characterization snapshots) and `v3/pkg/application` test
  suites pass under `-tags gtk3`, `-tags gtk3,server`, and `CGO_ENABLED=0 -tags purego,gtk3`.
- Build guard checks verify compile-time rejection of `-tags wails_no_nethttp` (without `production`),
  `-tags production,wails_no_nethttp,server`, and `-tags production,wails_no_nethttp,mcp`.
- CI dependency check asserts `go list -tags "production,wails_no_nethttp" -deps ./pkg/application` contains neither
  `net/http` nor `crypto/tls` across Linux, Windows, and macOS.

## Reference Implementation

[`feat/v3-decouple-net-http`](https://github.com/Xelus22/wails/tree/feat/v3-decouple-net-http) implements steps 1–4
across `v3/internal/assetserver/assethttp`, all five `webview` backends, `v3/internal/webview2/pkg/edge`,
`v3/internal/assetserver`, `v3/internal/buildguard`, and `v3/pkg/application`. Step 5 (CI workflow integration) will
be added once the proposal direction is agreed upon.

## Maintenance Plan

`v3/internal/assetserver/assethttp` is small, self-contained, and covered by parity tests against `net/http`. A single
`go list -tags "production,wails_no_nethttp" -deps` check in CI prevents accidental `net/http` imports from creeping back into
the decoupled path. The author will maintain the implementation and update it to match any changes requested during WEP
review.

## Conclusion

Decoupling `net/http` internally via `assethttp` and exposing an opt-in `-tags production,wails_no_nethttp` build mode with
`AssetOptions.FS` saves 0.9–1.5 MiB on stripped offline binaries and removes 34 unused networking/TLS packages, while
keeping default Wails v3 builds 100% compatible with Go's `net/http` ecosystem.
