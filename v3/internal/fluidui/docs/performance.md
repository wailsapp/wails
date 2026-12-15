# Performance measurements

Measured on 2026-10-04 with Go 1.26.5, macOS 26.4.1, and an Apple M4 Max MacBook Pro with 36 GB memory. The reported builds use `CGO_ENABLED=0`, matching the shipped Go demo and macOS validation script. These are single-machine observations from bounded runs. The live renderer uses GPU targets and shaders; diagnostic PNG exports and native pixel tests are the only paths that read pixels back.

## Go Liquid Glass

The final animated joined-controls and Music demos each ran for 1,800 updates at 1180×820 logical pixels, 2× rendering, regular glass, saturation 1.5, thickness 11, and bevel radius 9. Both include the optical controls; Music includes the bundled Unsplash photographs. CPU diagnostics retain the first 600 draws; the first 30 are excluded. GPU timestamps use a separate ten-second window after two seconds of warmup. Each scene has one capture, so these are observations rather than a statistical performance guarantee.

| Full demo | CPU new-frame median | CPU new-frame 95th percentile | GPU mean per engine frame | GPU 95th percentile |
| --- | ---: | ---: | ---: | ---: |
| Joined controls | 0.418 ms | 0.718 ms | 1.930 ms | 3.564 ms |
| Music | 0.672 ms | 1.069 ms | 1.463 ms | 2.451 ms |

CPU values measure the whole demo's drawing callback, including backdrop, material, icons, text, and controls. Cached callbacks remain below 0.001 ms. CPU timings exclude asynchronous GPU execution and final screen presentation. GPU values merge completed command-buffer execution intervals within each engine frame, including both newly painted and cached frames: 1,199 frames for each scene. These are full-app measurements, not an isolated material pass, GPU occupancy, or input-to-display latency. No Swift/Go performance parity comparison was performed.

The material uses one cropped backdrop snapshot, one downsample pass, two separable blur passes, and one final refraction/light pass per material group. Each active opacity ancestor adds a snapshot composition. Blur textures are approximately one pixel per two logical pixels; their work does not grow with Retina density as quickly as the final material pass. Scratch targets are reused. Joined regions share the snapshot and blur work.

Generated evidence: `artifacts/perf/metal-command-timings-cgo0/results/comparison.json` and the `glass-{controls,music}-*` reports alongside it. The evidence directory includes CPU samples, raw GPU timestamps, commands, executable/source hashes, display state, and process CPU usage. The earlier pre-optical-controls CPU capture remains in `artifacts/perf/glass-controls-2x-cpu.json` for historical context. Reproduce CPU diagnostics with either scene:

```sh
CGO_ENABLED=0 go build -o artifacts/liquid-glass ./cmd/liquid-glass
EBITENGINE_GRAPHICS_LIBRARY=metal artifacts/liquid-glass \
  --scene=controls --animate --width=1180 --height=820 --scale=2 \
  --frames=1800 --diagnostics=artifacts/perf/glass-controls-final-cpu.json
```

## Particle pipeline

The Wails workload uses 12,000 particles with trails and grid, playback starting at 2 seconds, a 1360×880 logical window, and 2× rendering. The initial stepwise CPU measurements below ran for 600 updates each; diagnostics retain the first 600 draw callbacks. The first 30 recorded draws are excluded. New frames are identified by an advancing update number, rather than pooling them with repeated display callbacks. This distinction matters on the 120 Hz display with 60 updates per second.

| CPU submission for a new update | Median | 95th percentile |
| --- | ---: | ---: |
| Original CPU geometry | 3.990 ms | 4.893 ms |
| Procedural GPU vertex path | 2.094 ms | 4.174 ms |
| GPU vertex path plus temporal depth order | 1.858 ms | 3.978 ms |

The final new-frame median is 53.4% lower than the original measurement. Repeated callbacks originally redrew the UI: median 0.561 ms and 95th percentile 0.785 ms. With `PaintOnUpdate`, repeated callbacks reuse the render target and spend less than 0.001 ms in the measured callback. GPU presentation still happens; that cached CPU number must not be presented as total frame latency.

The optional `//fluidui:vertex` hook leaves ordinary Kage shaders unchanged. Static seeds now drive GPU deformation, projection, trails, glow, and particle size. Exact CPU depth/index order is retained for transparent blending. Reusing the prior order gives the sorter an already-near-sorted sequence while preserving the same total comparison, including arbitrary time seeks and camera changes.

The isolated 12,000-particle ordering benchmark used three equal 1,200-frame runs, reported as median runtime:

| Ordering workload | Reset to ascending indices | Reuse prior order |
| --- | ---: | ---: |
| Playback including loop wrap | 1.235 ms | 0.862 ms |
| Arbitrary seeks | 1.236 ms | 1.063 ms |
| Camera jumps | 1.242 ms | 1.186 ms |

All these ordering cases remain allocation-free. Native Metal differential rendering covers seven motion cases, including loop boundaries, reverse time, dense and sparse extremes, trails, clipping, and Retina targets. The largest observed channel difference is one byte, affecting at most 0.03125% of pixels. Sorting tests require exact reference order, rather than a visual approximation.

No additional Go assembly was justified by these profiles. The measured gains came from removing duplicate rendering, moving particle geometry to the GPU, and reusing temporal order. Exact float64 depth ordering remains portable Go; the other, smaller studies retain their existing CPU geometry path and GPU rasterization.

Generated evidence: `artifacts/perf/wails-playing-2x-before.json`, `wails-playing-2x-after.json`, `wails-playing-2x-final.json`, their CPU profiles, and `motion-final-comparison.json`. The final comparison also records the executable hash. The original JSON predates the workload metadata field; its launch workload was recorded during the baseline run. Reproduce the final run with:

```sh
CGO_ENABLED=0 go build -o artifacts/perf/motion-after-temporal ./cmd/motion
EBITENGINE_GRAPHICS_LIBRARY=metal artifacts/perf/motion-after-temporal \
  --shape=wails --time=2 --scale=2 --width=1360 --height=880 --frames=600 \
  --diagnostics=artifacts/perf/wails-playing-2x-final.json \
  --cpu-profile=artifacts/perf/wails-playing-2x-final.pprof
```

## Matched Metal command-buffer measurements

Because Instruments did not finalize the after traces, a diagnostic Go build overlay reads `GPUStartTime` and `GPUEndTime` only after Ebitengine has already observed completed command buffers. It adds no GPU waits, completion callbacks, status polls, pixel reads, or rendering commands. A fixed buffer collects timestamps and writes them after the collection window. The same overlay bytes were used for the baseline commit `bcae4d4` and implementation commit `2dd227f`; both binaries embed Go 1.26.5 and `CGO_ENABLED=0`.

Two alternating baseline/current pairs ran the same Wails workload for 1,800 updates each. Analysis retains complete engine frames in GPU timestamp seconds 2–12, with 1,199 frames per run. No timestamps were invalid or dropped, and no competing demo was detected. macOS reported no recorded thermal or performance warnings. All values below average the two runs' statistics unless a range is shown.

Fresh CPU new-update medians were 3.720 / 3.863 ms for the baseline and 1.829 / 1.805 ms for the optimized pairs: a 52.1% reduction in the mean of the two run medians, consistent with the earlier 53.4% result. CPU samples still cover the independently warmed first 600 draw callbacks, rather than the GPU analysis window.

| Command-buffer metric | Original CPU geometry | Final GPU vertex/temporal path |
| --- | ---: | ---: |
| Mean interval union per engine frame | 2.103 ms | 1.536 ms |
| Per-frame 95th percentile, run range | 2.279–2.292 ms | 2.487–2.491 ms |
| Union of all retained intervals over ten seconds | 2,521.0 ms | 1,665.0 ms |

The mean per-engine-frame command-buffer time fell 27.0%; the union across the whole ten-second window fell 34.0%. These are distinct metrics: buffers from different engine frames can overlap, so dividing the global interval union by the frame count does not yield the mean per-frame union. Engine frames mix updated and cached work. The 95th percentile was consistently about 9% slower, despite lower overall work; a third optimized run used for the overhead check had a 2.481 ms 95th percentile. This is a CPU/GPU tradeoff, not evidence that every GPU frame became faster.

Command-buffer start/end intervals may contain scheduling gaps. They do not measure active-channel busy time, shader occupancy, presentation cadence, or total display latency, and must not be compared directly with the Instruments interval data below. Two enabled and two disabled probe controls averaged 3.13% more process CPU time with collection enabled: 8.872 / 8.820 seconds enabled versus 8.411 / 8.744 seconds disabled. Collection lasts 14 seconds of each approximately 30-second run, and disabled-run variation is material, so this is not a precise estimate of the hook's active cost. The probe is not free. CPU `Draw` timings exclude the cleanup hook, which is why the overhead check also measures whole-process CPU usage.

Reproduction evidence and the scratch overlay generator/analyzer are retained in `artifacts/perf/metal-command-timings-cgo0/`. The raw reports, run status, source manifests, build settings, and executable hashes identify the measured builds. An earlier `CGO_ENABLED=1` run set remains in `artifacts/perf/metal-command-timings/`; it is excluded from the final tables above. Instrumentation remains outside the production renderer.

## Earlier Instruments trace limits

The successful original Metal System Trace attached to the exact application PID for 25 seconds. Analysis uses the 2–22 second interval and merges overlapping GPU intervals before summing them. Baseline GPU busy time per presented frame was 2.051 ms median and 2.233 ms at the 95th percentile. The application's GPU interval union occupied 24.84% of the analysis window. Presentation callbacks were approximately 120 Hz. Thermal state was nominal.

These measurements describe observed command execution intervals, not shader occupancy, hardware utilization percentage, or input-to-display latency. The per-present distribution can mix newly painted and cached presentations. CPU update timings, GPU interval union, and presentation cadence must remain separate.

Two attempts to capture the final binary reached the 25-second recording limit but did not finish Instruments trace finalization within 90 and 240 seconds respectively. No matching after-Instruments result is available. The unusable partial bundles were removed; their exact PIDs, arguments, executable hashes, file sizes, outcomes, and logs remain in `artifacts/perf/failed-metal-traces-manifest.json` and the associated status/log files. The successful baseline trace and exported summary are retained. The separate matched command-buffer comparison above uses a different metric and does not fill in the missing Instruments trace.

## GPU readback resource retention

A bounded check on 2026-10-06 used the Apple M4 Max Metal backend with Go 1.26.5 and `CGO_ENABLED=0`. The same diagnostic program ran 240 actual frames, each with three 64×64 texture uploads, shader draws and pixel readbacks. Both the baseline and patched engine passed all 720 readbacks and 2,949,120 exact RGBA pixel comparisons.

| Post-GC live Go heap | Baseline | Frame-retirement patch |
| --- | ---: | ---: |
| Frame 40 | 3.10 MiB | 1.70 MiB |
| Frame 120 | 5.99 MiB | 1.72 MiB |
| Frame 240 | 10.32 MiB | 1.73 MiB |

Heap profiles attribute the difference to the corrected lifetimes. Upload-pool allocations retained 8,916,048 bytes at frame 240 before the fix versus 73,856 bytes afterward; uniform buffers retained 134,400 versus 4,608 bytes. Both patched categories stayed constant between frames 120 and 240. Ebitengine's reported image storage remained 4.42 MiB in both runs; this metric does not include every GPU allocation.

Intermediate queues now remain outside the reusable pool until successful frame completion retires their upload finalizers and uniforms on the render thread. OpenGL clears cached uniform aliases on non-presented completion as well as presentation. Queue-manager tests cover repeated presented/non-presented frames, blocked asynchronous completion, next-frame enqueue and the absence of explicit finalizer calls on failed completion. The subsequent [issue #50](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/50) increment latches asynchronous errors on the manager and quarantines failed/already-dispatched queues for its lifetime, with forced-GC and concurrent enqueue checks. A subsequent shutdown increment adds an optional internal failed-frame drain: Metal retires frame storage only after all tracked command buffers reach a terminal state, with a 250ms wait limit and conservative refusal of active or unknown states. Only then may the manager finalize and drop quarantined/current queues; it never reuses failed queues or clears the error. Unsupported backends and failed drains retain quarantine. This does not implement full renderer destruction or recovery, and failure-path cleanup is separate from the successful-frame memory measurements here. A separate fake-GL regression verifies changed uniforms are uploaded after backing-storage reuse.

Native Metal failure observation additionally checks tracked command-buffer statuses at frame boundaries and after readbacks. These checks introduce no new GPU waits; the existing synchronous readback still waits as before. Error details are copied only on a reported failure. Shutdown performs a final nonblocking observation before deciding whether a failed-frame drain is needed, so failures still pending at that last observation may remain unseen. These reliability changes are not a frame-time optimization claim.

These are two matched synthetic runs, with `MemProfileRate=1` and two garbage collections at each sampled frame boundary. They demonstrate bounded retention for this workload, not frame-time performance or a universal memory bound. Pools retain reusable capacity. Native runtime evidence here is Metal; OpenGL's alias regression uses its real state code with a fake GL context, and other platforms still need runtime validation.

Local evidence and the exact diagnostic source are preserved in `../work/issue47-native-comparison.json`, `../work/issue47-native/main.go`, and the `../work/issue47-native-{before,after}/` profiles/build manifests. Run the `gpu/internal/graphicscommand` and `gpu/internal/graphicsdriver/opengl` tests to reproduce the lifetime checks.

## Native Metal status polling

The healthy error observer was profiled on Apple M4 Max with Go 1.26.5,
purego v0.11.0, and `CGO_ENABLED=0`. The allocation profile identified the
reflective `objc.ID.Send` path beneath `CommandBuffer.Status`. Status now uses
the existing purego integer-call path with a cached `objc_msgSend` address.
It still performs ordinary Objective-C dispatch on every call; no status,
class implementation, or completion result is cached. The method takes only
`self` and `_cmd` and returns [NSUInteger](https://developer.apple.com/documentation/metal/mtlcommandbufferstatus?language=objc),
so no floating-point or structure-return ABI is involved on Darwin arm64/amd64.
No C bridge or custom assembly was added.

Matched CPU benchmark medians (five 300ms samples per case) use benign, retained,
already-completed native command buffers. Creation, submission and waiting are
outside the timed section:

| Tracked buffers | Before | After | Before bytes / allocations | After bytes / allocations |
| --- | ---: | ---: | ---: | ---: |
| 0 | 4.05 ns | 4.11 ns | 0 / 0 | 0 / 0 |
| 1 | 251.0 ns | 95.84 ns | 128 / 5 | 16 / 1 |
| 8 | 1.753 µs | 559.3 ns | 1,024 / 40 | 128 / 8 |
| 32 | 6.900 µs | 2.130 µs | 4,098 / 160 | 512 / 32 |

This reduces measured allocations by 80% and bytes by approximately 87.5% per
status check. One allocation remains for the escaping two-word `SyscallN`
argument slice; the regression test enforces that one-allocation budget after
warmup. These are CPU microbenchmark results, not GPU or application frame-time
improvements. Runtime validation is macOS arm64; Darwin amd64 is compile-only.

Reproduce from `gpu`:

```sh
FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./internal/graphicsdriver/metal \
  -run '^$' -bench '^BenchmarkHealthyNativeStatus$' -benchmem -count=5 -benchtime=300ms
```

The benchmark is opt-in because it requires a working native Metal device.
Profiles and matched samples are in the enclosing workspace's
`../work/issue52-{baseline,after}.log`, `issue52-*-allocation-profile.txt`, and
`issue52-benchmark-comparison.json`. Error observation and shutdown limitations
described above remain unchanged.

## Further GPU work

GPU sorting is a larger engine feature. The current vertex hook supports arithmetic and uniforms; it deliberately rejects texture access and fragment-only operations. Vertex texture fetch would require Metal vertex-stage resource binding, Direct3D 11 vertex resource binding, and Direct3D 12 descriptor visibility/resource-state changes, followed by backend validation. Ebitengine's current driver interface has no compute, storage buffers, indirect drawing, or retained mesh resource API.

A portable texture-based bitonic sort needs 105 dependent passes for 16,384 entries, or 120 for 32,768. GPU float32 deformation cannot guarantee the existing float64 transcendental depth ordering. Preserving that exact ordering would still require CPU-computed depth keys, plus their upload and a way for vertices to consume the sorted indices. Sparse trails and glows must retain their per-particle blend order too.

Retained GPU meshes could remove the current roughly 2.8 MB of Wails vertex/index transfer per updated frame, but would cross Ebitengine's image, command-queue, resource-restoration, and driver boundaries. Neither feature is justified as a small shader patch; compare its measured CPU savings, additional GPU work, and maintenance cost against the exact temporal-order path before expanding the engine fork.

## Borealis gallery resizing on Linux

Measured on 2026-10-29 with Go 1.26.5, a Ryzen 9 3950X, an NVIDIA RTX 4070
SUPER, and hardware OpenGL through KDE Wayland/Xwayland on a 59.94 Hz display.
The full `cmd/fluidui-demo --gallery` ran at 1× density with ordinary animations
enabled. An external pointer driver held the window border and resized it
between approximately 1000×700 and 1600×1000 for eight seconds after warmup.
Both builds used the same diagnostic wrapper; the baseline was `66ad8b0b9c`.
These are bounded observations on one machine, not a platform guarantee.

| Metric during border dragging | Baseline | Optimized |
| --- | ---: | ---: |
| Acknowledged new-size updates per second | 6.56 | 16.03 |
| Resize request to acknowledgement, median | 94.26 ms | 42.51 ms |
| Resize request to acknowledgement, 95th percentile | 119.76 ms | 52.10 ms |
| CPU layout when size changed, median | 23.97 ms | 9.04 ms |
| CPU update callback, median | 32.35 ms | 4.40 ms |
| CPU draw submission when size changed, median | 20.34 ms | 20.42 ms |

The native window-manager synchronization trace recorded 53 completed resize
updates in 8.08 seconds before the changes and 129 in 8.05 seconds afterward.
The optimized run also presented 118 cached frames. Counting all swaps would
report 30.70 per second, which is **not** the rate at which newly resized content
appeared. Acknowledgement latency is not input-to-photon latency. Pixel readback
verification was disabled in these performance runs.

The improvement comes principally from avoiding duplicate layouts: a stationary
pointer and the hidden console no longer invalidate freshly resized geometry,
selection highlights settle with the viewport, and flex subtree measurements
are reused within one layout walk. Definite flex containers avoid discarded
intrinsic measurements. Input-group state visits its own descendants using the
existing child index. Fully clipped quads and cached text skip GPU preparation
while retaining their raw ink for scrolling. These changes preserve ordinary
control animations and do not lower rendering density.

Resizing is about 2.4 times faster, but still below smooth 30/60 Hz updates.
Drawing remains expensive: the gallery still visits offscreen widgets, and
callbacks, portals and transformed content prevent indiscriminate subtree
culling. The draw median was effectively unchanged in this comparison. Further
work must measure those costs without changing callback behavior or hiding
rendering differences.

Native verification also exposed a precision issue: moving a render target
inside the texture atlas changed antialiased edge rounding between the original
draw and replay. A paired diagnostic reproduced a two-level channel difference
near a chevron with managed targets. Dedicated backend render targets eliminated
all differences in 186 matched frames; glyph atlases and composition targets
keep their existing allocation policy. The final combined build then passed
334 retained/full comparisons with zero differences, including one-level
channel differences, across light/dark resizing, scrolling and 2× dark scrolling.
These correctness runs were separate from performance measurement. A focused
atlas-peer regression also fails with the original allocation and passes all
24 cases with the correction on verified llvmpipe. No verifier tolerance was
changed.

Local diagnostic sources, original/current binaries, CPU profiles and native
presentation traces are in `artifacts/gallery-perf/`. `drag.py` performs the
border drag and `compare-border.py` produces `border-stable-comparison.json` from
`border-before` and `border-stable`. These generated artifacts are not committed.
The maintained CPU-only layout benchmark can be run separately:

```sh
go test ./internal/templates/fluid-components/gallery -run '^$' -bench '^BenchmarkGalleryResizeLayout$' -benchmem -count=5
```

That benchmark omits native font shaping, GPU work and presentation; its numbers
must not be reported as application frame rates.

### Inactive transform ancestry, November 2026

A resize profile found that `presentationTransform` resolved `worldBounds` even
for controls without a component transition. Resolving each ancestor's transform
therefore performed another ancestry walk whose result was discarded. The
ordinary path now returns before this geometry lookup; active component and
portal transitions keep their existing geometry handling.

A matched native full-gallery comparison on the same Linux hardware used 120
programmatic size changes, final native frame-clock scheduling, and the same
width-only morph demo fix in both builds. Only the inactive-transform guard
differed. Nativeperf report version 2 measures from the caller enqueueing the
resize through the layout callback, including the main-thread queue wait. It
does not measure final presentation or input-to-photon latency.

| Metric | Baseline | Guard |
| --- | ---: | ---: |
| Resize request to layout, median | 111.60 ms | 99.16 ms |
| Resize request to layout, 95th percentile | 142.82 ms | 119.25 ms |
| Process CPU across 120 resizes | 13.69 s | 11.82 s |
| Total workload duration | 13.55 s | 11.84 s |
| Allocated memory | 2260.52 MiB | 2260.53 MiB |

An earlier run of the identical baseline reported a 121.99 ms 95th percentile.
Other applications were active on this shared desktop, so these are bounded
observations, not an isolated-machine guarantee. CPU reduction is corroborated
by the profile: cumulative `presentationTransform` time fell to about 0.30 s.
The improvement does not establish smooth 30/60 Hz gallery resizing. Follow-up
work remains tracked in `agui-egy.10`.

The frozen builds, Go overlay inputs, and profiles are retained locally under
`~/.cache/fluidui-borealis-build/gallery-core-pair/` and
`artifacts/gallery-transform-{baseline,final}.{json,pprof}`. Performance runs
exclude pixel readback. `TestFullGalleryResizeRetainedFrames` separately checks
full-gallery resizing and scrolling in light/dark at 1×/2× against exact full
replay, including the reduced-motion gate.
The same 32 gallery frames and 240 projected-control frames passed on macOS
(M2 Pro, hardware Metal) and Windows (the test suite's explicit software Direct3D
policy); these correctness runs are not Windows hardware performance evidence.

### Rejecting offscreen list queries before global hit testing

`VirtualList.RowAt` previously traversed the whole widget tree to find the top
input target before checking whether the point lay inside the list's viewport.
It now rejects that same outside point first. Inside queries still check global
occlusion and scrollbar exclusion; moving outside still clears row hover.

On the matched 120-resize native gallery workload above, this isolated change
reduced process CPU from 11.32 to 10.04 seconds, allocated memory from 2260 to
2188 MiB, median caller-to-layout latency from 88.15 to 82.83 ms, and the 95th
percentile from 110.94 to 89.00 ms. Workload duration fell from 11.06 to 9.79
seconds. The same shared-desktop and presentation limitations apply; this is
not a measurement of presentation cadence.

The focused `BenchmarkVirtualListOutsideViewport` with 1000 unrelated widgets
went from 686–725 microseconds and 25.7 KB per query to about 55 nanoseconds and
zero allocations. This microbenchmark is a lookup cost, not an application frame
rate. Full-gallery native profiles and matched JSON results are in
`artifacts/list-hit-native-{baseline,candidate}.{json,pprof}`. The cumulative
allocation profile `artifacts/gallery-native-allocs.pprof` includes startup and
warmup; it identifies flex item creation and synthetic text-measurement widgets
as larger remaining allocation sources.
Focused tests cover occlusion, scrollbar exclusion, and clearing hover on exit.
The change also passed 32 full-gallery resize frames and nine collection frames
with scaled list clicks on Linux, macOS, and Windows, using the same native
verification policies described above.
After adding inverse-projection mapping for collection correctness, the same
outside-list query costs about 0.24 microseconds with either zero or 1000
unrelated widgets, still with zero allocations. This keeps the traversal saving
while correctly handling transformed controls.

### Bounded document measurement cache

Markdown and rich-text layout used a fresh full `Widget` for every text-width
query, including repeated words and prefixes within the same layout. A shared
layout-local cache now remembers up to 512 `(text, size, weight, family)` widths.
It expires with that layout, so later font, scale and measurer changes take
effect. Misses still pass independent widgets to application callbacks; no
scratch widget is reused. Existing fallback measurement and scaling are preserved.

Two alternating matched pairs of the native 120-resize gallery workload on the
Linux RTX 4070 SUPER reduced allocations consistently from about 1893 to 1704
MiB (10%). Both pairs used frozen binaries with identical sources except this
measurement change and the same unprofiled command options. Their timings were:

| Pair | Process CPU before → after | Median layout acknowledgement before → after | p95 before → after |
| --- | ---: | ---: | ---: |
| Candidate then baseline | 9.168 → 8.231 s | 69.99 → 67.60 ms | 139.19 → 91.76 ms |
| Baseline then candidate | 8.519 → 8.942 s | 69.09 → 72.08 ms | 111.17 → 128.22 ms |

Latency varies across these shared-desktop runs. This is a repeatable allocation
reduction, not evidence of a stable frame-time improvement. A separate cumulative
allocation profile still identifies private flex item creation as the largest
remaining source. Profiles include startup and warmup; phase allocation totals
above exclude them. Local reports, profiles and source hashes are under
`artifacts/document-measurement/`.
The frozen change also passed 240 rich-text editing frames and 32 full-gallery
resize frames per platform, light/dark at 1×/2×, with exact retained/full agreement.
macOS used hardware M2 Pro Metal; Linux used isolated llvmpipe and Windows the
standalone test's software Direct3D policy. This correctness matrix is separate
from the hardware timing measurements. Source and binary manifests accompany
`outputs/document-measure-native/` at the repository root.

### Scoped flex item storage

The next cumulative allocation profile attributed about 665 MiB to creating
private flex items during gallery resizing. Layout now obtains those items from
fixed chunks for one layout pass. Separate chunks preserve live item addresses;
nested layouts use separate scopes. Cleanup clears every initialized slot before
returning chunks to a garbage-collector-discardable pool, so pooled storage does
not retain widgets. Standalone intrinsic-size queries keep their existing
allocation path. Application measurement widgets are never pooled.

On the same Linux RTX 4070 SUPER native gallery workload, three matched pairs
consistently reduced resize-phase allocation from about 2021 to 1385 MiB (31.5%).
The final pair includes cleanup limited to initialized slots and fixes to preserve
outer layout flags, viewport and measurement cache during nested layout calls:

| Final 120-resize pair | Before | After |
| --- | ---: | ---: |
| Allocated memory | 2020.95 MiB | 1385.13 MiB |
| Process CPU | 10.71 s | 10.31 s |
| Caller-to-layout median | 84.10 ms | 83.90 ms |
| Caller-to-layout p95 | 153.33 ms | 154.90 ms |

The two earlier pairs varied considerably in CPU and latency, including a reverse
pair with a slightly slower candidate median. This is a stable allocation
reduction, not a consistent latency improvement or smooth-resizing claim. The
measurements include native queueing through the layout callback, not final
presentation. Both variants used frozen source overlays and identical profiling
options on a shared desktop. Profiles include startup and warmup; the table's
allocation totals cover only the resize phase.

A two-button layout benchmark checks the small-interface tradeoff: the final
pair measured 7.47–8.11 microseconds before and 5.21–5.83 microseconds after.
An earlier repeated pair overlapped; neither supports a general frame-time claim.
Allocation fell from 2680 to about 940 bytes per layout. Tests also
cover recursive measurement callbacks and recovery after a measurement panic.
Reports, profiles and source/binary hashes are in `artifacts/flex-scratch/`;
the final small-layout samples are `artifacts/flex-scratch-small-accepted*.log`.
The final frozen implementation also passed 320 exact retained/full frames per
platform: 240 rich-text editing, 32 full-gallery resizing and 48 projected
collection interaction frames, both themes at 1×/2×. macOS used M2 Pro Metal;
Linux used isolated llvmpipe and Windows the standalone software Direct3D policy.
The correctness logs and frozen source/binary manifest are in
`../outputs/flex-scratch-native/`.

### Guarded parent registry lookups

The following native profile attributed 1.46 seconds of a 9.41-second CPU sample
to string-map lookups, mainly repeated ancestry walks. Bounds, visibility,
enabled-state, clipping and projection walks now reuse a parent registry answer
when the UI identity, registry generation and exact public `Parent` string still
match. They continue reading bounds, transforms and other live properties on
every walk. Registry add/remove/replacement invalidates the answer; changing
`Parent` is detected without requiring a setter. Clone and removal paths clear
cached references, as does resolving an empty parent. Numeric UI identities do
not retain the owning UI. The existing traversal order and cycle limits remain.

The final matched group ran baseline, candidate, candidate, baseline with the
same frozen binaries and CPU profiling options on the Linux RTX 4070 SUPER.
Each run acknowledged 120 native resizes and 120 precise-scroll frames:

| Paired order | Resize CPU before → after | Resize median before → after | Resize p95 before → after |
| --- | ---: | ---: | ---: |
| Baseline then candidate | 10.063 → 8.718 s | 83.90 → 69.03 ms | 129.61 → 85.61 ms |
| Candidate then baseline | 9.489 → 8.852 s | 83.40 → 79.55 ms | 95.11 → 86.90 ms |

Scroll process CPU fell from 6.766/6.226 to 5.501/5.763 seconds in those pairs.
Scroll acknowledgement medians fell from 66.74/65.05 to 50.25/50.30 ms, and CPU
draw-submission medians from 13.06/13.05 to 10.86/10.73 ms. Allocations remained
about 1385 MiB per resize phase and 673 MiB per scroll phase. The focused ancestor
benchmark also improved for a two-level scene (158–162 to 85–102 ns) and an
eight-level scene with 3000 unrelated widgets (875–933 to 338–369 ns), with no
steady-state allocations in either variant.

An earlier reverse pair on the same final source was worse: resize CPU rose from
9.52 to 10.39 seconds and p95 from 88.48 to 143.39 ms. Shared-desktop variability
remains significant; the repeated group supports retaining the lookup reduction,
not a universal latency guarantee. Resize acknowledgements still exclude final
presentation; these latency samples do not measure presentation cadence.
A separate matched workspace pair passed scrolling, editing/undo/redo, docking,
floating/hiding/reopening and interrupted structural morphing; its timings and
allocations were broadly unchanged, so no workspace speed claim is made.

Correctness tests cover immediate public reparenting, missing parents added later,
replacement/removal/re-addition, copied widgets across registries, staging clones,
and changes inside callbacks. Full core/demo tests pass. The frozen implementation
also passed 560 exact retained/full frames per platform: 480 structural morph,
32 gallery resize and 48 projected collection frames, light/dark at 1×/2×.
macOS used M2 Pro Metal; Linux used isolated llvmpipe and Windows test-policy
software Direct3D. Timing reports, profiles and source/binary hashes are in
`artifacts/parent-lookup/`; native correctness manifests and logs are in
`../outputs/parent-lookup-native/`.
