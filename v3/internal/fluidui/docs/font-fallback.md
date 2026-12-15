# GPU font fallback

Use `gpudraw.NewWithOptions` when an application needs explicit font configuration. Empty options use embedded Inter with system discovery disabled; `gpudraw.New` enables installed system fonts.

```go
var fonts gpudraw.FontCache // share fallback tables while renderers use them
options := gpudraw.Options{
    // FontFile: "fonts/Primary.ttf", // empty uses embedded Inter
    FallbackFonts: []gpudraw.FontFile{
        {Path: "fonts/NotoSansArabic.ttf"},
        {Path: "fonts/Japanese.ttc", Index: 0},
    },
    SystemFonts: true, // optional; installed fonts vary across machines
    FontCache: &fonts, // optional; reuse across windows/density replacements
}
b, err := gpudraw.NewWithOptions(1440, 1012, 2, options)
if err != nil {
    return err
}
r, err := fluidui.NewGPURenderer(uihost.Key{}, 1440, 1012, 2, fluidui.NeutralLight(), b)
if err != nil {
    b.Close()
    return err
}
defer r.Close() // also closes b; GPU layers retain their shared font cache
```

Configure the options when creating each backend, including inside a density-aware `stage.Stage.ResizeRendererWithScale` callback. Keep rendering and measurement on the UI goroutine. Font choices are immutable for a backend's lifetime; create a new backend to change them. `FontFile.Index` is zero-based and only selects a face within that file, not a style or weight. Invalid explicit paths, invalid indices and fatal font-parser errors fail construction. Bundle licensed fallback fonts for deterministic coverage; use system fonts when local installation differences are acceptable.

For browser or packaged applications, `FontData` supplies primary bytes and
`FallbackFontData` accepts embedded fonts without a filesystem. For example, with
fonts you bundle yourself:

```go
options := gpudraw.Options{
    FallbackFontData: []gpudraw.FontData{{Bytes: myFallbackFont}},
}
```

`FontData.Index` selects a zero-based collection face. Keep supplied bytes
immutable while the backend lives. File fallbacks run first, then embedded
fallbacks in order, then optional system discovery. Embedded faces are local to
each backend and do not use the optional shared `FontCache`. Invalid bytes and
indices fail construction; embedded faces also participate in optional hinting.

The optional `assets/cjk` package locates unmodified Noto Sans CJK SC Regular
2.004 under the SIL Open Font License. The 15.7 MiB font is not in the
repository or in your binary: it is fetched on first use from a pinned URL
(`cjk.URL`, by default jsDelivr serving the `Sans2.004` tag of
notofonts/noto-cjk) and checked against a pinned SHA-256 (`cjk.SHA256`).
Self-hosters can set `cjk.URL` to their own copy, which must serve the same
bytes. It covers Han, kana and Hangul, with Simplified Chinese regional forms for
shared Han characters; it is not universal Unicode coverage. Applications
needing different regional forms or scripts can supply other licensed faces.

In the browser, `cjk.Fetch(url, done)` loads without blocking, using the browser
Cache API so later visits skip the download. Because font choices are immutable
for a backend, the browser demo starts the download after its first frame, then
builds a new backend with the font and lays out again
(`stage.Stage.RebuildRenderer`); text renders with the primary and system fonts
until then. Its page accepts `?cjkfont=URL` to use another URL, or `?cjkfont=off`
to skip the download. Outside the browser, `cjk.Load(ctx, download)` reads
`os.UserCacheDir()/wails/fluidui/fonts`, downloading and verifying the font when
`download` is true and it is missing. The tests that need the font skip unless it
is cached; set `FLUIDUI_FETCH_FONTS=1` to let them download it. Provenance,
checksum and the license live alongside the package. The browser build copies the
license and source notice beside WASM.

The primary font supplies line metrics and the shared baseline. Supported primary text takes the existing shaping path, preserving Latin metrics and pixels. Missing characters resolve as whole extended grapheme clusters: a Japanese base plus combining mark or an emoji sequence is never assigned separate fonts. Explicit fallbacks are tried in order, followed by system candidates covering the whole cluster. System selection considers weight and prefers supported color fonts for emoji presentation. Explicit files retain their order, including for emoji; text presentation selectors keep the primary when it has coverage. If no candidate covers a cluster, the primary font renders it, potentially with missing-glyph boxes.

HarfBuzz shaping retains surrounding paragraph context across font runs, including Arabic joining. Runs share the primary baseline and preserve script/bidi ordering within the current default left-to-right paragraph. Measurement and drawing consume the same shaping results. A taller fallback glyph can exceed the primary line box: callers still own line spacing and clipping. This API does not add inherited RTL paragraph direction, visual bidi caret navigation, native IME, cross-font kerning or CSS font-family resolution.

Shaping, font-file parsing and first-use glyph rasterization run on the CPU. Glyph images continue through the existing GPU atlas and composition path; labels and whole windows are not rasterized into CPU images. Resolution is cached for up to 4096 cluster/primary/weight combinations and shaped lines for up to 512 entries per fallback face. Layers share loaded fonts and glyph textures; closing a parent does not invalidate a live child. This change adds no C bridge.

`SystemFonts` uses the existing pure-Go `go-text/fontscan` implementation. Its first scan may read many installed files and write an index to the user cache. `FontCacheDir` optionally changes that cache directory for the process's first scan; later backends reuse the same index even if passed another path. The first discovery result, including its original failure cause, is retained for the process. A different cache directory or `FontCache.Clear()` does not retry discovery. Discovery and individual system font-loading failures are nonfatal: `b.FontFallbackError()` reports them, while primary and explicit fonts remain usable. It also reports the first malformed `morx` warning from a selected system fallback, if there is no earlier fallback error. Check it after construction and after rendering if those diagnostics matter to the application. Restart the process to retry a failed initial scan or discover newly installed fonts. These diagnostics are not a complete font validation report: other optional layout-table errors remain tolerated without reporting. A missing `morx` table is normal and produces no warning. A present table that cannot be read or parsed produces a nonfatal warning only when its system source is selected for a cluster, including the file and collection index when available. Rejected candidates stay quiet, and a usable font or completed chain prefix is retained. Primary and explicitly configured fallback fonts keep their existing constructor and diagnostic policy.

Fallback files use seekable loading: the parser copies the selected face's required tables, then closes the file. The backend retains parsed font data rather than another copy of the entire input file. Reusing the same file/index in a backend reuses its parsed source; another collection index reads its own tables. When system discovery has already parsed a font, the GPU text source reuses its immutable tables with a fresh mutable face and independent shaping caches. Variation settings and bitmap sizes cannot leak back into discovery or another source. Existing file/index cache entries retain precedence, and selection through the compact index still uses the seekable loader.

Layers share that backend's cache. Independent backends parse and retain separate font data unless they opt into the same `FontCache`. Large bitmap/emoji tables can therefore remain expensive. Tests cover the loader's mockable seek/read/close contract, shaping and lazy glyph realization after file closure, independent variable-font state, and using an already parsed font after its original file disappears.

## Sharing fonts across renderers

Keep one zero-value `FontCache` in the application and pass its pointer through `Options.FontCache` to each backend. It applies to explicit and discovered fallback fonts, including the discovery loader before it parses a font. Primary fonts, font-map queries, mutable faces, shaping caches and GPU glyph textures remain private to each backend. A nil pointer preserves independent loading. Use the same options in `ResizeRendererWithScale` to reuse tables while old and replacement renderers overlap.

`FontCache` holds weak references to immutable tables, with at most 256 exact path/index/instance lookup keys. Dead entries or the least recently used lookup are evicted when necessary. Live renderers retain their fonts safely even after eviction. This is a bound on lookup metadata, not a byte budget or a ceiling on active font memory. Relative paths and aliases are distinct keys, and relative keys include their working directory. Cache operations are synchronized, and first loads are serialized; backend operations still belong to the UI goroutine. Do not copy a cache after first use.

The cache requires no `Close`: when the final consumer releases a font, the cache does not keep its tables alive. Reuse after garbage collection is not guaranteed. Failed loads are not cached globally, so a later backend can retry; existing backend-local failure handling is unchanged. While cached tables are alive, a matching path uses that font snapshot. Call `fonts.Clear()` before creating a new backend to reread changed files. Existing backends/layers remain valid, and clearing this cache does not refresh the process's system-font discovery index.

System fonts load lazily. Constructing a replacement backend does not by itself acquire its system fonts: `Game` closes the old renderer before layout and paint use the new one. To preserve shared tables across that gap, acquire `release := fonts.Retain()` before closing the old renderer, then call `release()` after the replacement's first text measurement and paint. Release on creation failure and on shutdown if no frame will be painted. The example keeps this scoped hold until its `Paint` callback completes, and safely replaces pending holds if another resize arrives first.

`Retain` snapshots only currently live tables in the cache's bounded lookup set. It loads nothing, excludes later loads and evicted entries, and does not keep old GPU targets or mutable faces alive. Each hold is independent; its release function is idempotent and concurrent-safe. A hold keeps tables alive even across GC, but does not restore lookups invalidated by `Clear`. Keeping a hold longer than needed retains its snapshot's font data.

The graphics engine's `gpu/text` package adds collection-face loading, `text.NewGoTextFaceSourceFromFont(*font.Font)` for immutable table sharing, glyph support queries and a cluster-aware face, reusing the pinned renderer's glyph placement. The typesetting prerequisite adds a copied variation-axis accessor so constructing a shared source needs no file reread, plus an optional font-map loader hook that preserves selection order and creates a fresh mutable face. It also retains the initial discovery error under the existing `sync.Once`, so repeated and concurrent callers receive the same failure cause, and bounds `morx` chains and subtables to their declared lengths before reading arrays and ligature data. Count checks precede integer conversion, including on 32-bit targets. Callers of the source constructor must keep the supplied font tables immutable. Unicode emoji properties are generated from the licensed, pinned Unicode 17 inputs by `scripts/generate-text-unicode.py`; run it with `--check` to verify the tables. The typesetting patch also provides a read-only `Font.MorxError()` accessor over the parse-time diagnostic; shared font caches retain that immutable result, while each backend tracks its own first warning. Existing discovery/load-error aggregation is unchanged.

## Example and checks

Run from the repository root:

```sh
CGO_ENABLED=0 go run ./examples/font-fallback
CGO_ENABLED=0 go run ./examples/font-fallback --dark
CGO_ENABLED=0 go run ./examples/font-fallback --system-fonts
# Export one native Retina frame and exit:
CGO_ENABLED=0 go run ./examples/font-fallback --capture /tmp/font-fallback.png

CGO_ENABLED=0 go test ./gpudraw -run 'TestFallback'
CGO_ENABLED=0 go test ./gpudraw -run '^TestFont(Cache|Shared)'
FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./stage -run '^TestFont(Fallback|Cache)Native' -count=1
# Requires suitable Arabic, CJK, Indic and color emoji fonts installed:
FLUIDUI_SYSTEM_FONT_TESTS=1 CGO_ENABLED=0 go test ./gpudraw -run '^TestInstalledSystemFontFallback' -count=1
FLUIDUI_SYSTEM_FONT_TESTS=1 CGO_ENABLED=0 \
  go test ./gpudraw -run '^TestFontDiscoveryFailurePersistsAcrossBackends$' -count=1
FLUIDUI_NATIVE_TESTS=1 FLUIDUI_SYSTEM_FONT_TESTS=1 CGO_ENABLED=0 \
  go test ./stage -run '^TestFontCacheResizeNative' -count=1
```

The example uses the repository's OFL-licensed Noto Sans Arabic fixture and Ebitengine's M PLUS 1p test font. It follows display density and includes a real editable input. Native tests compare unchanged primary pixels exactly, and fallback glyphs/baselines against direct Ebitengine glyph rendering at 1×/2× in both themes. Layer reuse and resource lifetime are checked too.

On macOS, the resize tests exercise the native `Game` replacement path with paint-only system text, synthetic 1× → 2× → 1× density changes and GC before each first paint. They compare exact pixels to independently loaded fonts and cover factory failure and shutdown before paint. The density provider is controlled by the test; these checks do not simulate an OS display move or multiple physical windows. Set `FLUIDUI_SYSTEM_FONT_TESTS=1` when using `check-macos.py` to enable these installed-font cases.

Selected-system-font diagnostic tests cover absent, valid and malformed optional `morx` data, retained chain prefixes, rejected-candidate silence, prior-error precedence and shared-cache consumers with independent faces. The dependency checks distinguish read failures from parse failures, preserve their causes and exercise concurrent read-only access. Primary/explicit policy stays unchanged, and all 120 native comparison captures remained identical after adding the diagnostic.

The discovery-failure regression runs in a fresh child process. A blocked cache path makes the first scan fail; a second backend with a valid directory must preserve that cause without retrying, while primary and explicit Arabic shaping still work. The maintained fontscan tests also check repeated and concurrent calls under the race detector.

Installed Apple emoji tests cover six sequences (skin-tone ZWJ, flag, keycap, heart, watch and coffee) at four logical sizes, 1×/2× scale and both themes. Their 96 native cases check color output and stable cached frames without repeated glyph uploads. Installed fonts are not portable golden assets; captures can be compared across a local parser change. The `morx` correction preserved all 96 captures byte-for-byte.

The 24 LTR rows in `testdata/font-fallback.json` were imported from the integration branch's Chromium measurements. Twenty mixed-script/CJK/Arabic rows are checked with a 1/64px-per-glyph shaping tolerance; four Latin rows are explicitly skipped because current primary Inter metrics already differ. Primary compatibility has separate exact tests. These stored records are not a fresh browser run or a claim of browser pixel parity.

macOS Metal and installed-font smoke checks exercise the native path. Cross-builds alone do not establish Linux or Windows runtime coverage. Emoji selection and shaping tests do not establish complete emoji raster fidelity; unsupported COLRv1-only glyphs, native font hinting and platform/browser parity remain separate work.

## Startup measurements

The opt-in macOS startup harness separates font-cache construction (primary parsing plus system discovery), first shaping, and a second identical shape. Each Latin, CJK, Arabic and emoji case runs in a fresh process. One separate child primes a discovery-index directory; measured cases use either an empty directory or that populated directory. This avoids reusing fontscan's process-global index between cases. These are empty/prepopulated **discovery-index** states, not controlled physical-disk cache states.

```sh
CGO_ENABLED=0 go test -c -o /tmp/fluidui-font-startup.test ./gpudraw
(cd gpudraw && FLUIDUI_FONT_STARTUP_PROFILE=1 \
  FLUIDUI_FONT_STARTUP_REPORT=/tmp/font-startup.json \
  /tmp/fluidui-font-startup.test -test.run '^TestFontStartupProfile$' -test.v)
```

The timers exclude explicit GC, RSS sampling and coverage checks. After timing, the harness verifies selected-font coverage and records post-GC Go heap, sampled process RSS, lifetime peak RSS, selected file/index/size, index bytes and shaping dimensions. Empty/populated pairs must select the same files and produce the same dimensions and glyph count. Priming samples are excluded.

The following baseline predates the `morx` bounds correction described below. On macOS / Apple M4 Max / Go 1.26.5 with 788 indexed faces, three-trial constructor medians were 70.73–71.30 ms with an empty index and 45.12–45.69 ms with a populated index. Representative populated-index medians were:

| Text | First shape | Go heap after GC | Sampled process RSS | Peak process RSS |
| --- | ---: | ---: | ---: | ---: |
| Latin | 0.20 ms | 7.58 MiB | 100.20 MiB | 100.27 MiB |
| CJK | 1.82 ms | 16.35 MiB | 96.05 MiB | 96.11 MiB |
| Arabic | 1.63 ms | 9.38 MiB | 102.36 MiB | 102.42 MiB |
| Emoji | 20.39 ms | 201.23 MiB | 278.91 MiB | 279.00 MiB |

Repeated shaping took about 1–2 µs. Latin used primary Inter without a fallback file; the other cases each selected one installed font: Hiragino, Arial and Apple Color Emoji respectively. This is not a claimed speedup from preserving discovery errors. A separate before-patch run selected identical fonts and produced identical shaping dimensions. Timings include parsing and shaping, but exclude glyph texture realization, GPU rendering, window creation and first presentation. RSS includes the process, not just font memory; OS file caching and normal measurement variation remain uncontrolled. Actual multi-window/display startup and a font byte-budget policy remain separate work.

For retained-allocation attribution, set `FLUIDUI_FONT_STARTUP_HEAP_DIR` to an existing absolute directory in a separate startup-harness run. It writes `<workload>.heap` after the timed phases while the font cache is still alive; later index cases overwrite the same workload filename. Use a single child (`FLUIDUI_FONT_STARTUP_WORKLOAD=emoji`, `FLUIDUI_FONT_STARTUP_INDEX=empty`, `FLUIDUI_FONT_STARTUP_CACHE_DIR` set to a new empty directory) to capture one precise state. Keep profile runs separate: writing a profile affects process peak RSS and allocations.

## Memory measurements

The opt-in macOS measurement harness runs each workload in a fresh process. It records Go heap after GC, cumulative allocations, sampled process RSS and lifetime peak RSS; it also lists selected font files and collection indices. It requires suitable installed Arabic/CJK/Indic/emoji fonts and access to `/bin/ps` and `/usr/bin/time -l`.

```sh
CGO_ENABLED=0 go test -c -o /tmp/fluidui-font-memory.test ./gpudraw
(cd gpudraw && FLUIDUI_FONT_MEMORY_PROFILE=1 \
  FLUIDUI_FONT_MEMORY_REPORT=/tmp/font-memory.json \
  /tmp/fluidui-font-memory.test -test.run '^TestFontMemoryProfile$' -test.v)
```

For allocation attribution, create an empty directory and set `FLUIDUI_FONT_MEMORY_HEAP_DIR` to its absolute path in a separate harness run. It writes `<scenario>.heap` after each loaded sample's GC; inspect with `go tool pprof -inuse_space /tmp/fluidui-font-memory.test /path/to/system.heap`. Do not combine that profiling run with the before/after measurement report: writing profiles adds allocations and affects later samples.

Set `FLUIDUI_FONT_MEMORY_SHARED=1` to compare the optional cache against the default workload. The harness keeps that cache alive through the final GC sample, checking that it does not retain unused parsed tables.

On macOS / Apple M4 Max / Go 1.26.5, replacing whole-file retention with seekable table reads gave these results for the same selected fonts and shaping workload:

| Workload | Retained Go heap before → after | Peak process RSS before → after |
| --- | ---: | ---: |
| One system-font cache, three-trial median | 720.36 → 507.28 MiB | 768.59 → 560.33 MiB |
| Three simultaneous system-font caches, one trial | 2154.48 → 1515.22 MiB | 2230.38 → 1575.72 MiB |
| Three replacements warmed before old close, three-trial median | 720.36 → 507.28 MiB after old caches close | 1679.81 → 1251.39 MiB |

The installed-font workload indexed 788 faces and selected four files totalling 213.08 MiB. The one-cache retained-heap reduction was 29.6%. Embedded-Inter-only heap/allocations stayed unchanged; the explicit bundled Arabic/CJK workload fell from 18.08 to 15.59 MiB retained heap. Font selections, measured glyph positions and native comparison images stayed unchanged.

A second increment reuses the parsed tables already loaded by system discovery. Its before measurements use the seekable loader above; results on the same machine and workload were:

| Workload | Retained Go heap before → after | Peak process RSS before → after |
| --- | ---: | ---: |
| One system-font cache, three-trial median | 507.28 → 259.27 MiB | 560.77 → 305.22 MiB |
| Three simultaneous system-font caches, one trial | 1515.22 → 771.19 MiB | 1578.39 → 833.12 MiB |
| Three replacements warmed before old close, three-trial median | 507.28 → 259.27 MiB after old caches close | 1250.89 → 748.55 MiB |

The one-cache retained-heap reduction was another 48.9%, or about 64.0% across both increments. Separate sampled heap profiles confirmed that the second dominant font-parsing path disappeared. Latin-only and explicit bundled-font retained heap stayed unchanged. All selected file/index/size records matched, as did exact primary metrics, variable-font shaping and 20 native comparison captures (14 fallback scenes and six bounded emoji cases). Final cache closure reduced live Go heap to 3.32 MiB in this workload; final layer closure reduced it to 4.25 MiB.

The optional shared cache was then measured against the current default with the same selected fonts. Three-trial medians were:

| Workload | Go heap, default → shared | Peak process RSS, default → shared |
| --- | ---: | ---: |
| Three simultaneous renderer font caches | 771.19 → 275.18 MiB | 833.20 → 333.22 MiB |
| Three replacements warmed before old close | 259.27 → 259.27 MiB after old caches close | 748.55 → 318.44 MiB |

Sharing reduced the three-cache heap by 64.3%. One renderer's retained heap stayed at 259.27 MiB, and its initial cumulative allocations increased from 359.15 to 360.71 MiB. Primary fonts and mutable per-renderer state still consume separate memory. With the shared cache itself kept alive, final renderer closure returned to 3.31–3.32 MiB Go heap and final layer closure to 4.25 MiB, matching independent loading. The cache retains small lookup metadata, not idle parsed-font payloads.

Those replacement workloads shape the new renderer before closing the old one. They demonstrate warmed overlap and do not establish reuse when GC occurs before the replacement's first system-font use. The separate `system-replacement-lazy-gc` scenario constructs an unshaped replacement, closes the old cache, forces GC, then shapes. This follows the native adapter's ordering under a forced-GC stress condition; it is not a physical display-move or frame-time measurement.

In three trials of that scenario, sharing without a hold parsed four fonts initially and four again on each replacement (16 total). Holding a `Retain()` snapshot until the new owner shaped kept the count at four. Cumulative allocations fell from 1176.74 to 405.88 MiB across the three replacements (65.5%), while median peak RSS stayed at approximately 312.86 MiB in both modes. The held tables necessarily remain live during the GC gap: about 255.97 MiB heap versus 7.96 MiB without a hold. After shaping both use about 259.28 MiB. Releasing holds and closing the final owner returns to 3.31 MiB, even with the cache and released callbacks still reachable. This measures avoided reparsing, not a peak-RSS reduction.

Run the existing compiled harness from `gpudraw` with `FLUIDUI_FONT_MEMORY_PROFILE=1 FLUIDUI_FONT_MEMORY_SCENARIO=system-replacement-lazy-gc FLUIDUI_FONT_MEMORY_SHARED=1`; add `FLUIDUI_FONT_MEMORY_RETAIN=1` for the held variant. Per-phase counters report fallback loader calls, excluding primary fonts and index scanning. Existing default scenarios remain unchanged.

### Bounding ligature parsing

Profiling the emoji-only startup case attributed most retention to one 182.28 MiB `sbix` bitmap table, shared by all nine strikes. It also found excess `morx` ligature arrays: a parser read through neighboring subtables rather than stopping at the [declared subtable length](https://developer.apple.com/fonts/TrueType-Reference-Manual/RM06/Chap6morx.html). The installed font's 13 ligature subtables yielded 2,264,513 entries instead of the 2,536 within their boundaries. The maintained patch validates each total length before slicing and checks the three ligature offsets before indexing the bounded payload. It preserves every bitmap strike and the closed-file font snapshot.

Three trials of the same emoji-only workload gave these medians:

| Discovery index | Retained Go heap before → after | Cumulative allocations before → after | Peak process RSS before → after |
| --- | ---: | ---: | ---: |
| Empty | 201.653 → 192.992 MiB | 298.762 → 285.754 MiB | 279.594 → 279.688 MiB |
| Prepopulated | 201.227 → 192.571 MiB | 266.199 → 253.187 MiB | 278.516 → 283.750 MiB |

This avoids about 8.66 MiB retained heap and 13.01 MiB cumulative allocation in the fixture. Peak RSS did not improve; its ranges overlap. All 48 before/after startup cases selected the same files and matched shaping dimensions/counts, and 120 native captures (including the emoji matrix) remained byte-identical. These measurements do not establish a frame-time or GPU-memory improvement. The large bitmap table still dominates retention; a selective storage strategy must preserve source lifetime and all glyph sizes. The subsequent chain-boundary correction is described below; it is not included in these memory measurements.

### Preserving chain boundaries

A `morx` chain can contain padding or version 3 glyph-coverage data after its last subtable. The maintained parser advances to the declared chain end so this data is not mistaken for the next chain header. It bounds the chain before reading feature/subtable arrays and validates counts before conversion or multiplication. Truncated headers, lengths outside the containing bytes and counts that cannot fit are rejected by the table parser. Payloads cannot consume a following chain to satisfy their declared bounds. A physically impossible top-level chain count now fails before parsing any prefix; a plausible count followed by a malformed later chain still returns the completed prefix to the optional-table loader.

Self-contained two-chain fixtures cover both version 2 padding and version 3 coverage arrays, plus malformed bounds and counts. The correction preserved all 120 native comparison images, including the 96-case emoji size/scale/theme matrix.

Trailing coverage remains opaque; this correction does not implement coverage-based shaping shortcuts or introduce stricter alignment requirements. Public Go APIs, optional-table failure policy and the GPU drawing path remain unchanged. Nonfatal diagnostics for selected system-font `morx` data use the existing `FontFallbackError()` API as described above ([issue #45](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/45)). The example reports that diagnostic when it exits, after exercising lazy fallback selection. Applications can check after shaping or drawing and display or log the warning without closing the renderer.

These are CPU font-loading/shaping measurements, not GPU-memory or frame-time measurements. Elapsed timings include GC and process sampling and may use warm OS file caches, so they establish no shaping or cold-disk speedup. Closing the final cache/layer releases its Go references, but the Go runtime may keep freed pages resident. Parsed tables still dominate one renderer's system-font heap; a precisely scoped byte budget, cold/warm startup, actual multi-window/display replacements and other-platform runtime measurements remain tracked in [issue #43](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/43).
