# WebView2 binding generator

Generates the Go bindings in `v3/internal/webview2/pkg/webview2` from the
WebView2 SDK's `WebView2.idl`, so new WebView2 APIs become available to Wails
by regenerating rather than hand-writing COM wrappers.

The Wails runtime itself still drives WebView2 through the hand-maintained
`pkg/edge` package; `pkg/webview2` is the generated, complete API surface that
code can adopt interface by interface.

## Updating

Run from `v3/internal/webview2/scripts` (with `GOWORK=off` if a workspace is
active):

```sh
go run . -check                    # exit 1 if a newer stable SDK exists
go run .                           # update to the newest stable SDK
go run . -force -version 1.0.x.y   # regenerate from a specific SDK
go test ./...                      # generator tests + determinism gate
```

The newest stable version comes from the NuGet package index; the IDL comes
from the NuGet package and is cached as `WebView2.<version>.idl` (commit it:
the determinism gate regenerates from it). Bindings are generated and
validated in memory before anything is written; release notes
(`latest_release_notes.txt`, `pkg/edge/version_map.go`) are best-effort; and
`latest_version.txt` is written last.

`.github/workflows/webview2-bindings-v3.yml` runs this weekly on Windows and
opens a pull request, and verifies pull requests that touch the bindings.

## Output

Every generated file starts with the Welsh line
`// Cynhyrchwyd y ffeil hon yn awtomatig. PEIDIWCH Â MODIWL`, as every file
Wails generates does, then `// Code generated ... DO NOT EDIT.`
Regeneration replaces those files and deletes the ones a new SDK no longer
produces; files without the header (tests such as `vtable_chain_test.go` and
`live_windows_test.go`) are never touched, and a generated file that would
replace one is an error. Do not edit generated files: change the generator and
regenerate, or `TestCommittedBindingsUpToDate` fails.

## How arguments are marshalled

`generator/types/abi.go` classifies every parameter and is the only place that
decides how it crosses the call boundary. Anything it does not recognise is a
generation error, so a new SDK with a new parameter shape fails loudly instead
of producing a binding that corrupts the call.

| IDL | Go | Call words |
| --- | --- | --- |
| integers ≤ 32 bits, enums, handles | same | one word |
| `BOOL` | `bool` | 4-byte int by value; `int32` in structs and out-params |
| `LPCWSTR` in / `LPWSTR*` out | `string` | UTF-16 pointer; out strings are `CoTaskMemFree`d |
| `double` | `float64` | `doublecall.CallFloats` (FP register on arm64) |
| `RECT`, `POINT`, `COREWEBVIEW2_COLOR`, `EventRegistrationToken`, 64-bit ints | same | per-arch layout in `abi_<arch>.go`: by reference above 8 bytes on amd64, ≤16 bytes in registers on arm64, pushed by value on 386 |
| `[in] T*`, `[out] T**` interfaces | `*T` | pointer |
| `[in]` counted arrays of strings or interfaces (`size_is`, or a `UINT32` count before them) | `[]string`, `[]*T` | count derived from the slice |
| `[out] UINT32* count` + `[out] T**` | `[]T` | elements copied out, native array `CoTaskMemFree`d |

On arm64 a 16-byte aggregate needs two free integer registers; a signature
that would split one across x7 and the stack, or that needs more than four
doubles (or more than eight integer words alongside doubles), is rejected at
generation time rather than marshalled incorrectly.

Methods with by-value aggregates or doubles assemble their words in
`comArgs`, which pins any Go memory they reference for the duration of the
call. Errors are returned for failing HRESULTs (`FAILED(hr)`), never from the
thread's stale last-error value.

Derived interfaces embed their parent's vtable, so inherited slots keep their
COM index. Each newer interface gets a `Get<Interface>()` QueryInterface helper
on the first interface of its chain (`ICoreWebView2.GetICoreWebView2_27()`).

## Tests

- `scripts`: determinism gate, NuGet version selection, release-notes parsing,
  version-map merging, and the writer's handling of hand-written files.
- `scripts/generator`: per-declaration fixtures (`testfiles/`, refresh with
  `UPDATE_FIXTURES=1 go test -count=1 ./generator` and review the diff) and hashes of
  the parsed model and output for every stored IDL.
- `pkg/webview2`: vtable layout, native string callbacks, and
  `TestLiveRoundTrip` (`WEBVIEW2_LIVE=1`, needs a desktop session), which reads
  back every argument class through the installed WebView2 Runtime.
