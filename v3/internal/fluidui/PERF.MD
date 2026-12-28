# FluidUI performance log

What FluidUI applications spend on memory and CPU, what has been done about it, and what
is left. Add to it with each change: the cause, the change, and numbers before and after
from the same machine.

## How sections 1 and 2 were measured

A window of 420x220 with a text, an input and a button (`examples/fluidui-starter`), built
with `-tags production`, read a few seconds after it settles.

- **Go heap**: `runtime.MemStats.HeapAlloc` after a collection.
- **Anonymous memory**: `RssAnon` in `/proc/self/status`: the Go heap, C allocations and,
  on a software renderer, textures.

Baseline: v3.2.0 (`4dadd1189`). Machine: Linux amd64, 2 cores, Xvfb, GTK 4.14, Mesa
llvmpipe, 540 fonts installed. There is no GPU, so drawing and its textures are charged to
the process. Read total CPU and RSS here as comparisons, not as what a desktop shows.
The figures in sections 1 and 2 are from this Linux software renderer. Sections 3–7
cover hardware GPUs on separate Linux, Windows and macOS machines. Section 8 is the
software renderer again. Sections 9–11 return to Linux and Windows hardware GPUs.

## 1. Fonts (done)

Causes, all of them in every application, whatever it showed:

- Every glyph of Inter and of two monospace faces was parsed as a window opened, with how
  each varies. Parsed, a glyph is several times its size in the file.
- Every window did that again and kept its own copy.
- The index of the system's fonts was read as each window opened, needed or not.
- A system font used for one emoji or one Chinese character was copied into the heap whole.
  These files are 10 to 30 MB here, and larger on some systems.

Changes:

- Glyph outlines (`glyf`) and variations (`gvar`) are parsed when used. Each face keeps the
  last 512 or fewer, since a change of weight measures the same glyphs again.
- The bundled fonts are parsed once for the process, in place, and shared by its windows.
  The monospace faces are read when something is drawn in them.
- The index of system fonts is read when text needs a font the application does not have.
  Where there is no index on disk yet it is made in the background.
- Font files of 1 MB and over are mapped, not copied, and windows share the parsed tables.
- The cache of glyph extents is allocated in pages, not for every glyph a font has.

| Window | Go heap before | after | Anonymous before | after |
|---|---:|---:|---:|---:|
| Starter | 25.0 MB | 5.2 MB | 101 MB | 72 MB |
| with emoji | 35.8 MB | 7.6 MB | 115 MB | 78 MB |
| with Chinese and Japanese | 54.5 MB | 11.8 MB | 127 MB | 82 MB |
| two windows | 45.8 MB | 7.4 MB | 134 MB | 86 MB |
| four windows | 87.1 MB | 11.4 MB | 210 MB | 116 MB |

| Benchmark | Before | After |
|---|---:|---:|
| Opening the fonts for a window after the first | 35 ms, 33 MB | 0.008 ms, 12 KB |
| Measuring a label not seen before | 67 us | 68 us |
| Allocated in all by the starter | 61 MB | 14 MB |

A page of Latin, emoji, Chinese, Japanese, Korean, Arabic, Hebrew, Devanagari and monospace
text is the same as v3.2.0 draws it, pixel for pixel.

Without the cache of parsed glyphs, measuring a new label took 123 us. Keep it.

To watch: the first text to need a system font now waits for the index then, not as the
window opens. A mapped font file on Windows cannot be replaced while the application runs.

## 2. CPU while nothing changes (done)

- **`OnFrame` never slept.** Its documentation says a hidden element's step does not run
  and the window sleeps. The step did not run, but the element had no `OnStepPending`, so
  `HasPendingTimers` kept the window drawing at full rate. The scheduler now checks
  visibility and reduced motion independently of the widget's other timers.
- **A desktop with no settings to read woke the window every second.** The worker that
  polls the system's settings published every failed read, and each drew a frame. It now
  publishes a failure once, until it changes.
- **Each poll on Linux opened a D-Bus connection.** The process now keeps one.

CPU of one core over 5 seconds with no input, two runs each. This desktop has no settings
portal, so it shows the second cause; one that has a portal did not wake for it.

| Example | v3.2.0 | after |
|---|---:|---:|
| `fluidui-starter` | 0.8-1.0% | 0% |
| `fluidui-list-detail` | 3.0% | 0% |
| `fluidui-motion`, particles on a page not showing | 130% | 0-0.2% |

## 3. Linux desktop with a hardware GPU

The earlier measurements used a software renderer. These runs used Fedora Linux
on a Ryzen 9 3950X, Go 1.27.5, GTK 4.24, Wayland with Xwayland and an NVIDIA
GeForce RTX 4070 SUPER. The application reported hardware OpenGL. See section 4
for the Windows runs and section 6 for the Components template on macOS.

Build from the `v3` directory with
`go build -tags fluidui,production -o /tmp/starter ./examples/fluidui-starter`.
Run one process at a time with the same font index and desktop. Warm the driver
cache once for each executable and take the median of three further launches.
The first launch can be considerably larger while the driver compiles shaders.

Read RSS and PSS from `/proc/PID/smaps_rollup` three seconds after launch. RSS
counts resident shared pages in full. PSS divides those pages among the processes
using them, so it also changes with other desktop applications. CPU is the sum of
user and system time in `/proc/PID/stat` over those three seconds. In separate runs,
read `runtime.MemStats.HeapAlloc` after `runtime.GC()` at 2.5 seconds. The three-window
run opens three copies of the same 420×220 window in one process.

| Starter build | RSS (MiB) | PSS (MiB) | CPU (ms) | Go heap (MiB) | Go heap, three windows (MiB) |
|---|---:|---:|---:|---:|---:|
| v3.2.0 (`4dadd1189`) | 251.9 | 192.8 | 670 | 23.88 | 65.11 |
| Font and idle changes (`70ea814b6`) | 216.6 | 157.4 | 580 | 4.30 | 8.60 |
| Same revision with Linux changes alone | 139.4 | 95.6 | 320 | 4.43 | — |
| Linux, renderer and font fixes together | 134.5 | 83.3 | 310 | 3.00 | 4.25 |

The first launch of the final executable measured 194.9 MiB RSS at three seconds.
An earlier set of warmed runs measured 136.2 MiB RSS and 88.2 MiB PSS. The large
change comes from the Linux host. Differences of a few MiB vary between runs.

### Where the memory went

Most of the remaining RSS belongs to the native graphics stack and executable.
One 134.5 MiB run broke down as follows in `/proc/PID/smaps`. The Go heap is
already included in anonymous memory. GPU memory outside the process address
space is excluded.

| Mapping | RSS (MiB) |
|---|---:|
| NVIDIA libraries and device mappings | 48.9 |
| GTK and other shared libraries and files | 37.9 |
| Application executable | 22.5 |
| Anonymous mappings and stacks | 16.7 |
| Native heap (`[heap]`) | 8.5 |

- The GTK4 purego host defers WebKitGTK, JavaScriptCore and libsoup until it needs
  a webview or an explicit version query. Startup logging leaves them unloaded.
- When FluidUI selects GTK's GL renderer on NVIDIA, it disables Vulkan interop
  unless the user configured GDK. On a hardware-only, single-NVIDIA Wayland setup,
  EGL can also avoid loading Mesa and LLVM just to enumerate devices. Those
  libraries accounted for about 27 MiB here. Hybrid systems, software rendering and
  explicit vendor overrides keep normal EGL discovery.
- Motion, glass, surface and composition shaders compile on first use. The first
  glyph atlas starts at 1024×64 and grows without moving packed glyphs. The source
  texture atlas starts at 256×256. Small text caches grow with their contents.
- Writable OpenType scratch buffers are separate from read-only font tables.
  The first backend with system fonts enabled selects the discovery directory.
  File mappings check file identity on replacement and have a process-wide address
  space budget. A custom monospace face shared between weights has one FreeType
  handle. Bundled hinted faces open on first use.

### CPU while drawing

The Wayland host skips the X11 window search even when `DISPLAY` is set. Failed
X11 searches retry at most once a second. The OpenGL driver reuses uniform storage
between frames and clears borrowed values before reuse.

With an update callback changing the starter label once per frame, start a Go CPU
profile after two seconds and stop it after 300 updates. In three runs per build,
the median sampled CPU time fell from 920 ms at `70ea814b6` to 670 ms, with about
five seconds of elapsed time for both. Allocations fell from about 43 KB to 32 KB
per update. A hidden `OnFrame` callback used 0–0.2% of one core over five idle
seconds. The scheduler tracks animation separately from a widget's own step timer,
so assigning either callback first works.

For an isolated measurement of opening another window and measuring its three
labels, run `go test -tags fluidui -run '^$' -bench BenchmarkAdditionalWindowText -benchmem ./internal/fluidui/gpudraw`.
This took about 0.44 ms and 268 KB per window on this machine. It includes shaping
and measurement, which the font-opening benchmark in section 1 excludes.

## 4. Windows 11 with hardware Direct3D 11

The 420×220 starter ran in an interactive Windows 11 Pro desktop (build 26300)
on AMD Radeon Graphics. Both executables reported verified hardware Direct3D 11.
The test used Go 1.27.5, Windows amd64, `CGO_ENABLED=0` and
`-tags fluidui,production`. A test-only overlay logged heap statistics and
provided the hidden and changing-label workloads.

Alternate the two builds, warm each once, then take the median of three launches
per build. At three seconds, read `WorkingSet64`, `PrivateMemorySize64` and
`TotalProcessorTime` from the application process. At four seconds, record
`HeapAlloc` after `runtime.GC()`. Working set counts resident pages, including
shared pages. Private bytes measure private committed memory, which can include
pages outside the working set. Compare each column across builds on the same OS.

| Starter | Working set (MiB) | Private bytes (MiB) | CPU (ms) | Go heap (MiB) |
|---|---:|---:|---:|---:|
| v3.2.0 (`4dadd1189`) | 97.1 | 133.5 | 406 | 22.77 |
| Font and renderer changes (`d752e6d75`) | 63.3 | 89.8 | 266 | 2.48 |

A separate run with three windows reduced the working set from 145.1 to 64.1 MiB
and the Go heap from 63.78 to 3.40 MiB. With a hidden `OnFrame` callback,
the process used 203 ms of CPU between seconds three and eight on v3.2.0.
The new build recorded no measurable CPU time in that interval.

### Active rendering

Changing the label for 300 frames took five seconds on both builds. In three
runs, median process CPU time was 375 ms on v3.2.0 and 391 ms on the new build.
The observed ranges overlapped (344–406 ms and 375–500 ms). This test did not
establish an active CPU improvement on Direct3D. The Linux OpenGL uniform
optimisation does not apply here.

Allocations measured by the change in `TotalAlloc` were 19,188 and 21,653 bytes
per frame respectively. To check the cost of reusing labels, two fresh processes
per build each drew the same 300 labels three times. Across the four repeat
passes per build, the medians were 13,462 and 13,746 bytes per frame. The largest
difference was on the first pass.

### Native checks

The separate framebuffer suite passed all 13 selected tests using the software
Direct3D 11 device. Those runs checked rendering correctness and were excluded
from the performance figures. The font and scheduler checks passed 42 tests,
including FreeType hinting. Atomic replacement of a mapped file was skipped on
Windows. The installed-font test failed for six colour emoji cases with Segoe UI
Emoji on both revisions. Arabic, Japanese and Devanagari passed on both.

### Components on Windows

The 1440 × 900 Components template ran on a Ryzen 9 6900HX with verified
Radeon Direct3D 11 on the Windows desktop above. These builds used Go 1.26.10,
Windows amd64, `CGO_ENABLED=0` and `-tags fluidui,production`. The figures
below are medians of three alternating runs per build. Warm each stock build
and scroll probe once. Sample process counters every 100 ms for 12 seconds.
Measure the Go heap separately after a collection at four seconds.

First, the composition target change in section 6 (`8b6f0e994` to
`a0528b6fe`) cut private bytes at 12 seconds from 281.6 to 222.7 MiB.
Working set barely moved, from 162.5 to 162.0 MiB.

The paired runs below start at `7d5ed7505`. The Windows adapter rebuilt the
map of accessibility nodes and the child lists on every publication. It now
clears the old node values after computing notifications and reuses storage
when IDs, order and parents match. It still validates new values and copies
mutable data before replacing the live tree. Flex layout now reuses cleared
measurement maps and slices the existing item list into lines.

| Components on Direct3D 11 | Before | After |
| --- | ---: | ---: |
| Private bytes at 12 s | 215.7 MiB | 215.1 MiB |
| Working set at 12 s | 163.2 MiB | 163.4 MiB |
| Live Go heap at 4 s | 41.98 MiB | 42.77 MiB |
| Cumulative Go allocations at 4 s | 634.6 MiB | 539.0 MiB |
| Go allocations per scroll update | 2.98 MiB | 2.19 MiB |
| Scroll interval, median | 25.79 ms | 26.05 ms |
| Scroll interval, p95 | 32.03 ms | 33.01 ms |

Using the 300-update scroll probe from section 6 without profiling, the patch
reduced allocated bytes per update by 26.8%. All 900 intervals per build exceeded
16.67 ms. Run medians ranged from 22.68 to 27.59 ms before and from 23.64 to
27.70 ms after. These runs do not establish a scrolling speedup.

The live heap grew by 0.8 MiB. The ranges for private bytes and working set
overlapped between builds. Median process CPU time between seconds eight and
twelve was zero at the resolution of the Windows process counters.

In a separate `nativeperf -gallery -workloads -demand -resizes 60` run per
build at 1100 × 760, allocations for 120 precise scroll events went from
351.8 to 256.7 MiB. Median acknowledgement time was 23.38 and 23.17 ms.
The 60 resizes allocated 339.9 and 298.0 MiB, with median times of 33.87
and 34.18 ms and p95 of 45.93 and 46.21 ms. CPU profiling was enabled
during resize on both builds.

### Scrolling and restoring idle windows

At `18e6125a8`, the Windows Components scroll profile spent time walking
the same widget ancestors separately for each focus restriction, sampling
stationary transitions and checking distant points against thin polygon
triangles. The common focus check now walks the ancestry once. Transformed
widgets keep the original evaluation order because presentation callbacks
can change eligibility. Stationary tweens skip sampling after timing edits
are handled. Polygon triangulation rejects points outside each candidate
triangle's bounding box before computing cross products.

On the Windows 11 Radeon desktop from section 4, warm each build once and
run four pairs of the 300-update probe from section 6, reversing the order
for the middle two pairs. These are medians of the per-run results, with
profiling disabled in the timed runs.

| Components at 1440 × 900 | Before | After |
| --- | ---: | ---: |
| Median scroll interval | 22.02 ms | 20.34 ms |
| Scroll interval, p95 | 26.30 ms | 25.64 ms |
| CPU time per 300 updates | 7.66 s | 7.10 s |
| Intervals over 16.67 ms | 1,198 of 1,200 | 1,168 of 1,200 |

Run medians ranged from 21.56 to 22.29 ms before and 20.22 to 21.09 ms
after. The median improved in every pair. The p95 ranges overlapped.

For native input, run `nativeperf -gallery -workloads -demand -resizes 60`
at 1100 × 760 in three pairs, reversing the middle pair. Each run includes
120 precise scroll events and profiles CPU during resize. Median scroll
acknowledgement fell from 23.13 to 20.50 ms and p95 from 26.70 to 24.50 ms.
Process CPU time for those events fell from 3.41 to 3.09 s. Resize medians
were 34.18 and 33.93 ms, with p95 of 44.56 and 45.04 ms. Median resize CPU
time went from 2.28 to 2.44 s with overlapping ranges.

An idle window can need its retained picture again without a change to its
contents. The Metal host now observes system and display wake through the
workspace notification centre. The Direct3D host schedules a presentation
on resume or display change and remembers to present after minimisation.
A two-window probe on both desktops checked the original picture on reveal
and restore, then a different colour after an update while hidden. Each
app-local wake test went from zero presentations to one, with zero repaints.
Both windows returned to idle. The tests delivered native notifications
without putting the computers to sleep.

### Components wheel scrolling on Windows

The 1440 × 900 gallery painted all 41 sections even when only a few were
on screen. Its sections now declare a 128 logical pixel margin for overhang
with `Widget.CullMargin`. Outside that margin a scroll area can skip painting
the subtree. All sections stay mounted, laid out, focusable and accessible.
Leave the margin zero when painting can escape the box by an unknown amount
or has side effects. A smooth wheel gesture changing only its destination
also keeps the current layout. The physics step still advances the offset,
and the host refreshes hover at the stationary pointer.

The first solid panel entering view used to compile the Direct3D surface
shader, including image sampling and blurred shadows. That took about
400 ms in D3DCompile. Solid fills and borders now use the existing rounded
shape shader. Windows limits repeated UI Automation tree snapshots during
scrolling to 15 per second and publishes any outstanding version on the
first stationary update. Focus changes and native actions bypass this
limit. Announcements and window geometry still update on every pass.

Compare with `315aa3926` on the Windows 11 Radeon desktop above using a
production build of the Components template. Three seconds after the first
frame, post 120 WM_MOUSEWHEEL messages at 50 ms intervals at client position
(228, 161), using screen coordinates for the message. Alternate 30 notches
down and 30 up twice. Keep the template's normal on-demand timing. Count
frames selected for presentation by the Direct3D host and time their starts
during those six seconds. Check that the gallery offset changes and peaks
above 1000 logical pixels. This measures application throughput. It cannot
tell which frames reached the monitor.

Three paired runs on a quiet desktop, reversing the order in the middle
pair, gave the following results. The first three rows are medians across
runs. The last three cover all three runs together.

| Measurement | 315aa3926 | With changes |
| --- | ---: | ---: |
| Frames per second | 52.48 | 60.00 |
| Frame interval p95 | 25.19 ms | 17.43 ms |
| Median renderer time | 16.58 ms | 8.02 ms |
| Worst frame interval | 399.58 ms | 21.50 ms |
| Intervals over 25 ms | 46 of 907 | 0 of 1,078 |
| Renderer calls over 16.67 ms | 534 of 910 | 26 of 1,081 |

In four earlier alternating pairs, the run median went from 40.6 to
59.4 fps, with 215 of 972 intervals over 25 ms before and 18 of 1,420
after. At a second pointer position (400, 300), both additional runs of
the changed build submitted 360 frames in six seconds. Each consecutive
pair had a different scroll offset.

The separate 300-update test from section 6 forces full invalidation even
for programmatic scrolling. Across four pairs the median allocation per
update fell from 1.72 to 0.71 MiB. The first timed pair ran at 42.5 and
60.0 fps. Another CPU-intensive process started partway through this series.
The changed build ranged from 45.9 to 60.0 fps across all four runs.
In three pairs of `nativeperf -gallery -workloads -demand -resizes 60`,
median precise-scroll acknowledgement went from 32.68 to 19.63 ms.
Those runs also overlapped the other process, so their timings are
indicative only. The wheel runs provide the direct test of scrolling.

## 5. Icon grids, SVG decoding and interactive workloads

This round compares `85f14e96f` with `f7297ba83` on `perf/fluidui-fonts`.
The baseline already includes the font, scheduling and graphics changes above.
The tests used the Linux OpenGL and Windows Direct3D 11 machines and production
flags from sections 3 and 4. The Mac build was cross-compiled only.

### A 420×220 window with 24 icons

Replace the starter's content with the first 24 icons from `lucide.All()` in
catalogue order. Use `fluidui.NewIcon(icon, fluidui.IconOptions{})` in three
`FlexRow` elements of eight icons each, with a gap of 6. Put the rows in a
`FlexColumn` with a gap of 4 and padding of 20.

Alternate the two builds, discard one warm-up per build, and take the median
of three runs. Read process memory and CPU at three seconds, before any manual
collection. CPU is cumulative process time since launch.

| Platform and metric | Before | After |
|---|---:|---:|
| Linux RSS | 351.6 MiB | 168.5 MiB |
| Linux PSS | 304.8 MiB | 121.5 MiB |
| Linux CPU | 690 ms | 520 ms |
| Windows working set | 231.8 MiB | 80.8 MiB |
| Windows private bytes | 343.0 MiB | 135.7 MiB |
| Windows CPU | 406 ms | 313 ms |

The graphics command queue grew while drawing uncached icons. Each command
kept a slice of the vertex array just to count its elements. When the array
grew, commands still pointed at earlier copies, even after they returned to
the pool. Commands now keep a count and release references on successful
completion. The queue drops unusually large buffers after one-off bursts
and retains storage for recurring workloads.

Vector fills also submitted duplicate endpoints and triangles with two
identical vertices. Sharing endpoints and omitting those triangles reduced
the first frame from 7,422,240 to 1,489,632 vertex floats. Nine framebuffer
comparisons covering 72 icons at 1×, 1.25× and 2× on Linux software OpenGL
were byte-identical, including fractional placement and partial opacity.

In a separate Linux run with forced collection, the icon grid's live Go heap
at six seconds fell from 158.6 to 4.1 MiB. Windows median heap at four seconds
fell from 158.3 to 3.7 MiB. The plain Linux text starter showed no comparable
gain. Median RSS went from 134.2 to 136.6 MiB and startup CPU from 450 to
440 ms, with 33.5 MiB of anonymous PSS in both builds. The large savings
depend on the vector workload.

### SVG and per-frame allocations

The workspace probe imports the gallery, which decodes the animated Wails
logo during package initialisation. Its 1291×314 still image previously
allocated a full floating-point buffer for each item and repeatedly resolved
the same mask geometry and gradients. Each decode now reuses an item buffer,
and each mask resolves those inputs once per sample time.

Across three processes per build, each decoding the logo once to warm up and
three more times for measurement, median Linux decode time fell from 310 to
118 ms. Cumulative allocations fell from 221.4 to 31.1 MiB per decode. The
resulting RGBA bytes matched. To measure the fixture from `v3`, run

```sh
go test -tags fluidui -run '^$' -bench BenchmarkDecodeAnimatedSVG -benchmem ./pkg/fluidui
```

Batch draws reuse clip uniforms. Plain accessibility nodes avoid an extra
heap allocation for a component callback, and the Linux AT-SPI bridge sizes
its snapshot storage from the supplied tree. In `BenchmarkAccessibilityTree/1000`
the tree went from 1,013 allocations and 762 KB per snapshot to 13 allocations
and 378 KB. The published nodes still have detached storage.

For the starter changing a label on each of 300 updates, median bytes allocated
per update fell from 26,949 to 23,133 on Linux and from 21,845 to 18,086 on
Windows. Process CPU times overlapped across the three runs per build. An
empty Linux `View.Update` callback without a `NextUpdate` deadline still cost
about 740 ms of CPU in five seconds. It kept requesting presentation at the
display rate even when nothing needed repainting.

### Linux workspace

From `v3`, run the workspace probe with

```sh
go run -tags fluidui,production ./internal/fluidui/wailsui/cmd/nativeperf \
  -demand -workloads -resizes 30 -allocs /tmp/workspace.allocs
go tool pprof -top -inuse_space /tmp/workspace.allocs
```

In three alternating runs per build, the median sampled live heap after
collection following 30 resizes fell from 66.1 to 21.2 MiB. The allocation
profile also includes startup. The phase counters below cover only the
named work and report median totals over three runs on a shared desktop.

| Workload | Allocated before | Allocated after | CPU before | CPU after |
|---|---:|---:|---:|---:|
| 30 resizes | 90.6 MiB | 45.3 MiB | 668 ms | 462 ms |
| 120 scrolls | 63.0 MiB | 55.7 MiB | 1,042 ms | 1,028 ms |
| 120 edit, undo and redo operations | 81.7 MiB | 75.7 MiB | 1,020 ms | 1,119 ms |
| 60 dock, float, hide and reopen operations | 46.3 MiB | 41.9 MiB | 646 ms | 619 ms |
| 60 interrupted structural morphs | 148.0 MiB | 137.9 MiB | 967 ms | 1,005 ms |

Only resizing showed a clear CPU reduction in this run. Editing CPU ranged
from 889 to 1,160 ms before and 1,099 to 1,190 ms after. Repeat on an idle
desktop to check the higher median. Interrupted morphs still allocated about
2.3 MiB per operation.

## 6. Components on macOS with Metal

The baseline here is `4a9a4b38c` on this branch. Both builds ran on the same
Apple M4 Max with macOS 27.0.1, Go 1.26.10, `fluidui,production` and verified
hardware Metal. The Components template opened at its default 1440 × 900.
The table gives medians of three alternating runs per build after warm-up.
The Go heap was measured separately after a collection four seconds after launch.

| Components | Before | After |
| --- | ---: | ---: |
| Physical footprint at 3 s | 991 MiB | 807 MiB |
| Physical footprint at 8 s | 865 MiB | 456 MiB |
| Live Go heap at 4 s | 98.9 MiB | 44.6 MiB |
| CPU time through 3 s | 3.12 s | 2.07 s |
| CPU with no input, seconds 3–8, one core | 44.2% | 27.1% |
| Scroll interval, median | 30.55 ms | 12.77 ms |
| Scroll interval, p95 | 33.36 ms | 16.70 ms |
| Go allocations per scroll update | 10.47 MiB | 3.66 MiB |

The console used to request updates continuously. It now requests them during
the slide animation or while output is queued. The shell reader wakes the window
after a write. The first few seconds still include startup work. In a separate
20-second run per build, CPU use from seconds 10 to 20 fell from 23.9% to
0.09% of one core.

The offscreen PDF viewer used to render a page and thumbnails at startup. The
gallery now reserves the same space and opens the document on first view. The
viewer stays mounted on subsequent visits, so the initial memory saving depends
on which sections have been opened.

Scrolling used to send every accessibility property to AppKit on every update.
The adapter still publishes the full Go snapshot for queries and notifications.
It compares native values, parent-relative frames and child lists before calling
AppKit setters. In separate profiles of the same 300 scroll updates,
`publishAccessibility` fell from 4.98 s (59% of CPU samples) to 0.47 s (13%).

For the scroll probe, drive each window continuously after three seconds and
call `ScrollTo` in 16-point steps between 0 and 1,200 and back twice. Time all
300 intervals between update callbacks per run, without a profiler. Across the
three runs, intervals over 16.67 ms fell from 900 of 900 to 50 of 900.

A separate run of `nativeperf -gallery -workloads -demand -resizes 60` at
1100 × 760 measured median acknowledgement times of 29.87 ms before and
11.21 ms after for 120 precise scroll events. The 60 resizes went from
41.55 ms to 24.40 ms at the median and from 46.76 ms to 26.48 ms at p95.
CPU profiling was enabled during resize in both runs.

### Releasing large composition targets

The next comparison starts at `8b6f0e994`. On the same M4 Max, the 1440 × 900
gallery renders at 2880 × 1800 physical pixels. Three nested opacity effects
during startup left three full-window scratch targets allocated after the
animation ended. Small neighbours on shared texture pages could keep an entire
page alive. The renderer and the independent presentation copy each needed
2944 × 1920 pixels after resize padding, but each took 4096 × 2048 on the GPU.

Large scratch targets now get separate textures. At the end of each retained
frame the renderer releases targets of at least one megapixel when their area
exceeds four times the space needed at that depth. The presentation copy also
uses a dedicated texture. Standalone dimensions of 1024 pixels or more round
up to multiples of 64. Packed atlas pages keep their power-of-two sizes.

| Components on Metal | Before | After |
| --- | ---: | ---: |
| Peak sampled physical footprint | 815 MiB | 705 MiB |
| Physical footprint at 3 s | 807 MiB | 702 MiB |
| Physical footprint at 8 s | 454 MiB | 288 MiB |
| Physical footprint at 12 s | 454 MiB | 288 MiB |
| RSS at 12 s | 242 MiB | 242 MiB |
| CPU with no input, seconds 8–12, one core | 0.14% | 0.14% |

Sample the stock production builds every 100 ms for 12 seconds and take the
median of three alternating launches per build after warm-up. On the last
launch of each, `vmmap -summary` reported 211.7 MiB and 61.8 MiB respectively
in resident IOAccelerator graphics memory. RSS alone misses those savings.

The same 300-update scroll probe as above measured 12.03 ms before and
12.22 ms after at the median, with p95 at 14.68 ms and 14.60 ms. The
60-resize `nativeperf` run without profiling measured 24.89 ms and 24.94 ms
at the median. The scroll medians varied from 11.94 to 12.56 ms across the
six runs.

Across 20 paired light and dark gallery captures, 1,332 pixels differed by
one level in an 8-bit channel. None differed by more. The nested opacity
test also checked the bottom-right pixel after releasing and recreating
the targets, and compared each retained frame with a full replay.

## 7. GGUIX million-row table on Linux

[Justin Israel's comparison](https://github.com/justinfx/go-gui-experiments/wiki/Addendum-Wails-FluidUI)
uses macOS. These runs use the Fedora Wayland desktop from section 3. The
machine was shared with other builds. Timing ranges overlap, especially at
startup and during sorting. Compare within each series. The figures do not
establish how the two applications rank on a Mac.

### Workload and controls

Use [GGUIX at 395823f](https://github.com/justinfx/go-gui-experiments/tree/395823f91b6a2c3a0d684b0583a4861f5590ca1f).
The reference apps are `apps/mygoui` at MyGo v0.9.0 and `apps/wails-fluid`
with a local Go module replacement. For the latter, from its directory run

```sh
go mod edit -replace github.com/wailsapp/wails/v3=/path/to/wails/v3
go build -trimpath -tags production -ldflags '-s -w' -o bin/gguix-wails-fluid .
```

Build MyGo with its own `make build`. Run each executable directly with
`GGUIX_BENCH=1`, a fresh `GGUIX_PREFS_DIR` and a separate `GGUIX_BENCH_EXPORT`
path. Alternate the apps, warm up once per binary and report medians of five
runs. Leave the data generator, page latency (50 ms), benchmark drivers and
ready checks unchanged. FluidUI waits for a painted row. MyGo checks loaded
data. Both apps exported 49,898 rows in each run. Peak memory is the maximum
sampled process-tree RSS using the harness's `tree_rss_kb` with a 100 ms
sleep between samples. The scroll probe times delivery of a UI callback,
so a gap measures thread responsiveness and does not count presented frames.

### Why scrolling fell behind

Each table step checks the visible data and then moves the viewport. Both
calls used to wait for a frame to run their posted work. On this display
the 200 steps scheduled at 16 ms intervals needed 8,844 ms at `4a9a4b38c`.
Servicing posts on the native UI thread between refreshes brought that to
3,236 ms in the same series. The jump fell from 97.8 to 54.5 ms, switching
to cards from 166.5 to 121.7 ms and peak RSS from 294.8 to 284.8 MiB.
Loading steps went from 19 to 29 as the scroll reached its intended speed.
The final version also limits callbacks that post more callbacks to eight
batches between frames. Normal updates still drain the queue.

The shape cache held roughly a second of scrolled-off strings and their
glyphs. Above the soft limit it now keeps the last four ticks and the
current one. Glyph images retain their previous lifetime. The Linux AT-SPI
bridge also spent time reflecting all the text, selection and table methods
for every new row. It now registers methods based on the node's advertised
interfaces and checks for changes on subsequent snapshots.

### Final comparison

This separate series used `bbf8c4996`. The FluidUI column uses the original
app. The last column is a separate application experiment. It generates
the data on the first pager worker while opening the window, defers requests
for transient scroll positions during a view switch and changes the prefetch
margin from 50 to 100 rows. It retains 200-row pages, 20 cached pages and two
concurrent requests. These app changes are outside Wails.

| Metric | MyGo | FluidUI | FluidUI with app changes |
|---|---:|---:|---:|
| Ready (ms) | 335.6 | 517.7 | 432.1 |
| Jump to row 500,000 (ms) | 60.7 | 59.7 | 60.6 |
| Table scroll (ms) | 3,224.6 | 3,221.2 | 3,205.3 |
| Maximum UI delay during table scroll (ms) | 25.5 | 23.5 | 28.0 |
| 95th percentile UI delay (ms) | 17.8 | 18.8 | 20.8 |
| Steps with loading rows / 200 | 24 | 31 | 12 |
| Switch to cards (ms) | 62.6 | 113.6 | 55.8 |
| Maximum UI delay during card scroll (ms) | 14.0 | 21.7 | 20.6 |
| Sort (ms) | 520.9 | 531.9 | 574.1 |
| Search (ms) | 53.3 | 56.9 | 64.6 |
| Peak RSS (MiB) | 292.7 | 288.8 | 283.5 |

Ready times were 322.6–436.9 ms for MyGo,
427.9–559.0 ms for the original app on FluidUI and 391.7–438.3 ms
for the modified app.

In separate idle tests with no input, after five seconds to settle, the
median CPU over three 30-second samples was 0.2% of a core for FluidUI and
below the process clock resolution for MyGo. The three samples ranged from
0.067% to 0.5% and 0% to 0.233% respectively. These used the initial series
before the batch limit. A single `make build` with a fresh Go cache, warm
dependencies and `GOMAXPROCS=8` took 73.7 s for FluidUI and 32.9 s for MyGo.
The Wails CLI was built from the checkout beforehand. Both apps were built
from source archives. MyGo needed `GOFLAGS=-buildvcs=false` outside a Git tree.

The macOS native window now enters the window list transparently while
waiting for activation, following [issue #6790](https://github.com/wailsapp/wails/issues/6790).
The wiki already included a startup patch. The macOS and Windows GGUIX
builds were cross-compiled only. Window visibility was not timed on Wayland.

## 8. Every template, and drawing less

Every FluidUI template of `wails3 init`, built with `-tags fluidui,production`, on the
software renderer of section 1. Before is `a0528b6f`, which has all of the above. Idle CPU
is of one core over five seconds, from nine seconds after the window opens. One run each,
so read differences of 2 or 3 MB as nothing. Anonymous memory includes textures here. With
a GPU most of those are in the driver's memory, so expect other savings there.

| Template | Idle CPU before | after | Anonymous before | after | RSS before | after |
|---|---:|---:|---:|---:|---:|---:|
| fluid-starter | 0% | 0.2% | 60 MB | 59 MB | 165 MB | 164 MB |
| fluid-list-detail | 0% | 0.2% | 83 MB | 78 MB | 188 MB | 185 MB |
| fluid-sidebar | 0.2% | 0% | 94 MB | 91 MB | 200 MB | 199 MB |
| fluid-navbar | 0% | 0% | 88 MB | 84 MB | 194 MB | 190 MB |
| fluid-wizard | 0.2% | 0% | 72 MB | 72 MB | 177 MB | 178 MB |
| fluid-launcher | 0% | 0% | 66 MB | 65 MB | 173 MB | 172 MB |
| fluid-tray | 0% | 0% | 32 MB | 32 MB | 123 MB | 123 MB |
| fluid-views | 0.2% | 0% | 78 MB | 75 MB | 199 MB | 196 MB |
| fluid-motion | 0% | 0% | 96 MB | 92 MB | 202 MB | 198 MB |
| fluid-components | 188% | 0% | 205 MB | 188 MB | 320 MB | 300 MB |

`fluid-components` before was still playing its opening animation, in slow motion, when it
was read. It reaches 0% too, later: what is gone is the cost of the animation, not of rest.

A user on NixOS with niri reported 600 to 800 MB and about 8% CPU for `fluid-components`,
and about 115 MB for `fluid-sidebar`, before this section and possibly before sections 5
to 7. Neither has been measured again there, and the 600 to 800 MB is not explained.

Causes and changes:

- **A fading group was the size of the window.** `Backend.Opacity` drew in a target as
  large as the window, cleared and blended whole, however little was in it. The animated
  logo of `fluid-components` opens hundreds in a frame. A group is now as large as its
  clip. This was most of the 189%.
- **A frame that painted nothing was still presented.** A game can now say that it has
  nothing to paint (`gpu.PaintReporter`), and the host presents nothing. GTK gives each
  render a framebuffer to fill, so on Linux the update runs first and asks for a render
  only if there is something to show. Such polls are at 60 Hz on every system, and
  stop while a render is awaited, so that callbacks which post more cannot hold it up. This is for
  pending timers, held buttons and an `Update` with no `NextUpdate`.
- **Each window kept two copies of its picture.** The host now shows the renderer's own
  target (`Stage.PresentTarget`). At 3840x2160 a copy is about 33 MB.
- **Small targets were kept at rest.** Section 6 gives large ones textures of their own
  and releases them. All of them, with those for glass and scrolling, are now given up when
  the window comes to rest.
- **Finding the cursor walked the tree on every poll.** It is found again only after a
  change. The index for finding children in order is reused, not allocated each time.
- **Memory freed after a burst stayed with the process.** Two seconds after a window comes
  to rest, and at most once a minute, the heap goes back to the system if over 32 MB of it
  is free.

Posting to the UI thread and waiting, 200 times over, took 357 and 362 ms before and 328 and
347 ms after. A callback that always posts itself again ran 541 and 601 times a second, so it
is still held to the display. Each frame it causes on Linux now updates twice, once for the
poll and once for the render.

Checks: with these changes on `d752e6d7`, screenshots of the nine templates with a
window were the same before and after, pixel for pixel, at rest and after a resize. So was
`fluid-components` after a hover, a click and being hidden. `fluid-sidebar` differed after
a click by 1 in 255 in several hundred values, as do two runs of the build before. A group
in a clip is the same, byte for byte, as one the size of the window at 1x, 1.25x, 1.5x and
2x. The `gpu_pixels` suite of `gpudraw` fails the same five tests as `d752e6d7` does,
leaving out `TestFluidUIApplicationGPU`, which panics in both.

**This section has not been run on Windows, macOS or a hardware GPU.** Both systems compile
and pass `go vet`. Not presenting depends on the window keeping its last picture, so check
there: uncovering and moving a window, restoring it, moving it between screens, sleep and
wake, and transparent windows. A window that goes blank or stale there should set
`HostFrame.Redraw`.

## 9. Window setup, idle CPU and table rendering

### Renderer setup and scrolling

The two shaders every window needs now compile to intermediate code once.
Opening a visible window starts that work while the OS sets up the window.
Each renderer still owns its driver programs, uniforms and disposal. The
renderer also intersects ordinary clips once per scope. Left-aligned text
in a left-to-right layout skips the width pass, and ordinary spacing skips
cluster tracking.

On the Linux machine in section 3, using Go 1.27.5, the median of three runs
of each benchmark in `internal/fluidui/gpudraw` was as follows. The starting
point was `a0528b6fe`. The table runs alternated between builds.

| Benchmark | Before | After |
| --- | ---: | ---: |
| Open another 800 × 600 renderer | 3.95 ms | 0.016 ms |
| Allocated per additional renderer | 989,554 B | 15,159 B |
| Allocations per additional renderer | 11,612 | 41 |
| Draw 320 table labels in nested clips | 2.54 ms | 1.74 ms |

`BenchmarkOpenRenderer` uses 50 iterations after opening one renderer.
`BenchmarkTableText` uses 1,000 iterations of 32 rows with ten labels.
These measure CPU setup and drawing with driver submission excluded.
The first window still pays for any compilation left when it needs the shaders.

### Desktop preferences

The Linux host gets reduced motion with the opening preference snapshot.
It no longer starts a separate `gdbus` process. All windows share a D-Bus
subscription and check once a minute for missed changes. Failed reads
retry at the original interval. Explicit polling and application sources
keep their own schedules.

The million-row app idled for five seconds before each of three 30-second
samples per build on Linux. At `21e14c76b`, all three used 0.10% of one core.
At `5ab279781`, one used 0.033% and two were below the process clock's
resolution of one 10 ms tick. Median RSS at the end was 210.7 and 210.8 MiB
respectively.

### Building on Linux

GTK's full headers now stay in the C implementations of the native surface
and clipboard. The host queries width, height and scale in one call. In
paired builds of the same app at the two revisions above, cgo generation
for `internal/fluidui/wailsui` fell from 12.24 to 1.02 s of wall time and
from 13.05 to 2.03 s of CPU time. Both builds used fresh Go caches,
downloaded modules and eight Go workers. Total build times were 124.9 and
92.1 s. Load varied enough that cgo generation for the unchanged
`pkg/application` alone took 60.7 and 46.2 s.

A separate build of the same app using the existing Go-only GTK backend
took 24.0 s with a fresh Go cache, downloaded modules and eight Go workers.
This is a single Linux build on a shared machine. It does not change the
default backend. To reproduce from the app directory with a local module
replacement for the checkout, run

```sh
GOCACHE="$(mktemp -d)" GOMAXPROCS=8 go build -trimpath -tags production,fluidui -ldflags '-s -w' -o /tmp/fluid-app .
```

### Million-row table on Linux and Windows

The first two builds use the unchanged app from section 7, with Wails at
`21e14c76b` and `5ab279781`. The third uses the updated framework with a
separate app patch. It starts the pager before the window opens, skips
requests for intermediate views and prefetches 150 rows ahead. Pages still
hold 200 rows, with 20 cached pages, two concurrent requests and 50 ms
service latency. These paging changes live outside Wails.

All builds used `-tags production`. Each machine ran one warm-up per build
and three measured runs in rotating order. The table gives medians. Linux
used GTK4 and NVIDIA OpenGL. Windows used AMD Radeon Graphics with Direct3D
11. All runs exported 49,898 rows. The Windows exports were byte-identical.

| Metric | Linux before | Linux after | Linux + app | Windows before | Windows after | Windows + app |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Ready (ms) | 695.0 | 785.3 | 639.9 | 1,245.0 | 1,272.6 | 1,366.6 |
| Jump (ms) | 70.7 | 67.1 | 77.7 | 59.3 | 59.4 | 62.1 |
| Table scroll (ms) | 3,538.2 | 3,454.6 | 3,637.2 | 3,214.2 | 3,213.0 | 3,200.3 |
| 95th percentile UI delay (ms) | 27.9 | 25.9 | 36.9 | 10.1 | 9.8 | 10.5 |
| Maximum table delay (ms) | 43.0 | 38.7 | 87.3 | 15.0 | 13.7 | 13.3 |
| Steps with loading rows / 200 | 44 | 38 | 15 | 25 | 25 | 5 |
| Switch to cards (ms) | 147.0 | 109.7 | 67.6 | 118.1 | 109.4 | 62.7 |
| Maximum card delay (ms) | 41.3 | 23.0 | 43.8 | 9.1 | 11.1 | 10.1 |
| Sort (ms) | 730.2 | 670.6 | 731.8 | 514.7 | 427.7 | 429.9 |
| Search (ms) | 67.9 | 64.4 | 61.0 | 62.0 | 51.4 | 54.4 |
| Process CPU (s) | 8.45 | 8.87 | 8.73 | 6.80 | 6.56 | 6.59 |
| Peak memory (MiB) | 281.6 | 285.3 | 292.2 | 157.7 | 155.8 | 157.3 |

CPU is cumulative process time through the last sample. Linux sampled
the process at benchmark events and measured process-tree RSS as in
section 7. Windows sampled CPU and working set every 100 ms. Compare
memory within each OS.

The app patch cut loading steps and card switch times on both machines.
On Linux it also raised peak RSS and the 95th percentile delay. Ready
times varied from 587 to 1,013 ms on Linux and 806 to 1,523 ms on Windows.
With only three measured runs and other builds sharing the Linux machine,
there is no consistent startup, active CPU or memory improvement. An
earlier Linux series with the same two framework builds saw process CPU
fall from 8.55 to 8.23 s and peak RSS from 286.2 to 284.8 MiB. The series
above went the other way. Sorting and search use the app's data service
and their timings overlap. The macOS build was cross-compiled only.

### The templates again, on a software renderer

Two alternating rounds of the measurement in section 8, for `21e14c76` and `7d5ed750`. CPU
at rest is 0 to 0.2% of a core for every template in both. Anonymous memory is within
2 MB for all but `fluid-components`, which read 182 and 192 MB before and 193 and 192 MB
after. RSS is up by 2 to 5 MB in most. For the starter that is pages of the executable
itself, which the system can drop, and not memory it allocated.

`fluid-tray` did not start on `7d5ed750`. A window with `SizeToContent` is measured before
its first frame, and called `Preferences.Read`, which following the portal had left nil on
Linux and Windows. It now reads the system directly there. A production build discards the
log, so this showed only as an exit with status 1. With the fix it reads 0% and 31 MB.

## 10. Startup, scrolling CPU and peak memory

### What changed

- **First frame.** On Windows, compiling the transition shader alone took
  354–366 ms in instrumented Direct3D 11 runs. Even a simple fade used it.
  An opacity-only group now draws its captured texture at the original pixel
  positions with premultiplied alpha. Filters and transforms still use the
  transition shader. Framebuffer tests compare the two paths at 1×, 1.25×,
  1.5× and 2×, including nested groups and rounded clips.
- **Text.** Alternating regular, medium and bold text used to discard glyph
  measurements on every weight change. Each face now keeps the two previous
  sets of measurements, limited to 16 populated pages each. Changing the
  bitmap size drops both. Cached runs reference their original shaped glyphs
  and copy font variations only on a render cache miss.
- **Accessibility.** Linux registers the AT-SPI methods once for the whole
  subtree. Each call checks the current object's path and interfaces.
  Virtualized rows can change without registering the methods again. Native
  windows also reuse cleared snapshot storage for up to 2,048 nodes after the
  bridge copies them. Public snapshots remain independently owned.

### Million-row table

Section 7's unmodified FluidUI app, Go 1.27.5, production builds of
`d846c8df2` and `23d2fc8a4`. Each process started with fresh preferences.
After one warm-up per build, five measured pairs alternated launch order.
The table gives medians. Both GPUs reported hardware rendering. Linux used
GTK4 on Wayland with an RTX 4070 SUPER and Windows 11 used Direct3D 11 with
AMD Radeon Graphics.

| Metric | Linux before | Linux after | Windows before | Windows after |
| --- | ---: | ---: | ---: | ---: |
| Ready (ms) | 568.1 | 537.2 | 1,332.2 | 384.3 |
| Jump (ms) | 55.5 | 55.5 | 59.7 | 60.9 |
| 95th percentile table UI delay (ms) | 17.0 | 19.3 | 7.0 | 7.0 |
| Steps with loading rows / 200 | 31 | 31 | 25 | 25 |
| Switch to cards (ms) | 122.8 | 117.9 | 103.4 | 105.4 |
| Sort (ms) | 417.7 | 614.2 | 287.7 | 294.7 |
| Search (ms) | 54.7 | 60.3 | 54.3 | 54.5 |
| CPU during both scrolls and card switch (s) | 5.63 | 4.87 | 3.36 | 3.45 |
| Whole run CPU (s) | 7.67 | 7.29 | 5.469 | 4.266 |
| Peak memory (MiB) | 290.54 | 285.89 | 156.64 | 157.96 |

Sample the application process every 25 ms. Peak memory is the highest
observed RSS on Linux and working set on Windows. Whole run CPU includes
startup through the last sample. Scrolling CPU spans the end of the jump
through the end of card scrolling. Windows used a separate five-pair pass
to record CPU at those events. Table scrolling alone went from 1.89 to
1.75 CPU seconds on Windows. Including cards, the ranges overlapped
(3.22–3.69 and 3.00–3.47 s), with no clear improvement in active CPU.

Windows ready times ranged from 704–1,341 ms before and 331–393 ms after.
On the shared Linux machine the ranges overlapped (479–953 and 437–679 ms).
Linux used 13.5% less CPU during scrolling, but table delay, sorting and
search took longer. Other builds were active and much of the sort ran in
the application's name comparison. Peak memory ranges overlapped on both
desktops.

The small `examples/fluidui-starter` window showed little change in memory.
In three measured pairs after warm-up, median RSS at three seconds went
from 143.65 to 144.36 MiB on Linux and working set from 61.44 to 61.70 MiB
on Windows. CPU through that sample went from 460 to 390 ms on Linux and
328 to 312 ms on Windows.

### Where the memory goes

One Linux allocation profile per build showed 884.47 → 646.25 MiB allocated
over the full run. Glyph outline evaluation accounted for 130.58 → 7.50 MiB
of that total. These figures count short-lived allocations too. In the
updated build, the application's million rows and ordering index accounted
for about 28 MiB of the 38 MiB live Go heap sampled after collection.

`BenchmarkAlternatingExtents` measures 62 alphanumeric glyphs at weights
400, 600 and 700. The median of three 3,000-iteration runs dropped from
726 to 2.68 µs per iteration and from 1,011 allocations (436,217 bytes) to
three (246 bytes). This isolated comparison used the font code at
`18e6125a8` and the changes in `d694a9a7c`.

The app's CSV helper created a new writer and a 4 KiB buffer per row,
about 195 MiB of buffers for 49,898 rows. Two separate experiments tested
reusing that encoder in the app and setting `GOGC=50` for only the app
process. Each used the updated framework and a fresh control series with
one warm-up and three measured pairs per platform.

| Experiment | Linux peak (MiB) | Linux CPU (s) | Windows peak (MiB) | Windows CPU (s) |
| --- | ---: | ---: | ---: | ---: |
| Reuse CSV writer | 292.86 → 271.71 | 7.30 → 7.47 | 159.22 → 146.12 | 4.297 → 4.484 |
| `GOGC=50` | 285.68 → 262.27 | 7.38 → 6.99 | 158.94 → 134.91 | 4.141 → 4.375 |

All exports had the same SHA-256 digest across builds and operating systems.
A separate Linux profile with the CSV change recorded 399.17 MiB of total
allocations. The lower GC target saved about 24 MiB per machine and cost 6%
more CPU on Windows. Wails leaves the process GC settings alone. The CSV
experiment belongs to the benchmark app. Neither experiment is included
in the framework results above.

## 11. Windows scroll work and peak memory

The same production app and hardware as section 10, comparing `315aa3926`
with `a90dbc213`. Only the local Wails dependency changed. The app used its
original paging, rendering and CSV code and the default Go GC settings.

### What the profiles showed

- Windows issued about 17,200 draws in a diagnostic run, with about 2,950
  render target changes. Direct3D 11 now keeps the same target, texture
  bindings, shader, blend state and scissor rectangle where possible within
  one submission. Each draw still uploads its own uniforms. Changing the
  target clears sampled textures first. Ending a submission drops the cache.
- The graphics queue reclaims the extra uniform block when adjacent draws
  merge. It releases geometry over 256 KiB after 16 consecutive submissions
  below one eighth of capacity. The larger one-off allocation rule still
  applies above 1 MiB.
- The text renderer allocated fresh maps after every 8,192 distinct labels.
  It now clears and reuses the maps at 1,536 entries. Left-aligned glyph
  placement is independent of box width, so resizing can reuse the same ink
  bounds. Centered and right-to-left text still use the width.
- Measuring a whole line sums the shaped runs without allocating a table
  of caret positions. Printable ASCII and ellipses in a left-to-right label
  need only one script run. Font selection and shaping still apply. Lazy
  glyphs carry their placement data in the caller's slice.
- Windows UI Automation now keeps the nodes in reading order, reuses storage
  when rows change and pins COM interfaces on first exposure. Synchronous
  queries still see the current tree. Event diffs run when UI Automation
  reports subscribers. It reported subscribers during the instrumented run.
- Layout animation now uses the group already found during the same step.

The CPU-only `BenchmarkTableText` went from 80,347 to 12,344 bytes and 905
to 245 allocations per iteration. In `BenchmarkResizeClippedTextInk`, the
smaller cache initially slowed resizing by evicting entries for earlier
widths. Reusing width-independent ink brought the median from 816 to
466 µs and from 111,062 to 40,578 bytes. Both comparisons used the median
of three runs of 100 iterations per build.

### Desktop measurements

One warm-up per build, then eight pairs alternating launch order with fresh
preferences. Figures are medians. CPU is process time, sampled every 25 ms.
The active interval starts at the end of the jump and ends at the end of
card scrolling. It includes the switch to cards. Individual medians do not
necessarily add up to the median for that interval. The high-water marks
come from Windows `PeakWorkingSet64` and Linux `VmHWM` at the last available
samples. These are process metrics and exclude dedicated GPU memory.

| Metric | Windows before | Windows after | Linux before | Linux after |
| --- | ---: | ---: | ---: | ---: |
| Peak sampled memory (MiB) | 157.98 | 155.07 | 280.03 | 275.54 |
| OS high-water mark (MiB) | 157.98 | 155.25 | 280.03 | 275.54 |
| Table scroll CPU (s) | 2.086 | 2.000 | 2.845 | 2.845 |
| Card switch and scroll CPU (s) | 1.508 | 1.414 | 2.485 | 2.635 |
| Active CPU (s) | 3.531 | 3.359 | 5.305 | 5.480 |
| Whole run CPU (s) | 4.953 | 4.602 | 7.580 | 7.965 |
| Time spent scrolling both views (ms) | 6,413 | 6,412 | 6,428 | 6,436 |
| 95th percentile table UI delay (ms) | 9.6 | 8.0 | 14.9 | 16.5 |
| Steps with loading rows / 200 | 25 | 25 | 29 | 28 |
| Ready (ms) | 438.0 | 403.6 | 533.2 | 545.4 |
| Sort (ms) | 410.0 | 352.8 | 494.9 | 628.7 |
| Search (ms) | 53.8 | 53.3 | 56.0 | 58.7 |

Windows peak working set fell in all eight pairs. Scrolling CPU fell in
six pairs, with overlapping ranges (2.91–4.41 s before and 2.84–3.81 s
after). An earlier eight-pair run before the resize correction also used
less scrolling CPU (3.42 → 3.09 s) but had a higher 95th percentile UI
delay (7.85 → 8.60 ms). There is no consistent change in UI delay.

Linux peak RSS fell in six pairs. Median peak anonymous memory fell from
130.21 to 125.83 MiB. Linux scrolling CPU and sort time increased in this
series while local builds and software-rendered tests shared the machine.
A separate five-pair Linux repeat after those jobs finished measured
281.34 → 276.77 MiB peak RSS, with lower peaks in every pair. Active CPU
was effectively unchanged (4.91 → 4.92 s), and sort took 394 → 404 ms.
All 48 exports across these three series, including warm-ups, contained
49,898 rows and had the same SHA-256 digest.

## 12. What is resident at the Windows peak?

The 155.25 MiB in section 11 is a median across processes. To locate the
pages, we repeated the run on win-node1 with the same 1280×800 window, AMD
Radeon Graphics and Direct3D 11. The original production executable reached
157.79 MiB on one repeat, with 157.56 MiB of pages captured. The peak was
during CSV export.

### One working set, counted once

A separate diagnostic build of `7bce491b6` logged the addresses and lengths
of Go's Windows reservations and allocations, with releases, plus D3D11
resource lifetimes. A sampler in another process matched the 4 KiB pages
from [`QueryWorkingSet`](https://learn.microsoft.com/en-us/windows/win32/api/psapi/nf-psapi-queryworkingset)
to `VirtualQueryEx` regions and `GetMappedFileNameW`
paths. This snapshot was 0.20 MiB below the process high-water mark of
156.70 MiB. Windows reported 113.80 MiB of identified private pages across
all categories, including private copies of image pages.

| Resident pages | MiB |
| --- | ---: |
| Go arenas, including goroutine stacks, unused spans and slack | 87.285 |
| Other Go runtime storage, including span metadata and GC bitmaps | 5.062 |
| Other private allocations | 19.039 |
| Application executable, including code and embedded data | 14.977 |
| AMD driver images (5.57 MiB in amdxx64.dll) | 5.930 |
| D3DCompiler_47.dll | 1.977 |
| D3D11, DXGI, composition and other graphics images | 2.648 |
| Remaining DLLs | 18.340 |
| File and shared-section mappings | 1.199 |
| Pages without a matching region | 0.035 |
| **Total** | **156.492** |

Of the 19.04 MiB in other private allocations, 1.93 MiB belonged to
regions already present before device creation. Regions first observed
during `D3D11CreateDevice` held 16.64 MiB at peak. About 0.46 MiB appeared
later or could not be timed. This identifies when regions appeared. Other
threads can allocate during that call, and allocation stacks inside the
driver are unavailable. A first run of a new binary could cost considerably
more. One diagnostic first run touched 11.44 MiB of amdxx64.dll and had
31.34 MiB in non-Go private allocations.

The last Go sample before that 156.49 MiB snapshot was 17 ms earlier.
It had 46.18 MiB allocated in 55.66 MiB of in-use heap spans, 30.63 MiB
of idle heap still backed by memory, and 1.38 MiB of stacks. Windows and
Go sample different things at different times. The Go counters describe
pages already represented in the table. Sampled heap allocation reached
75.46 MiB during this run.

From the sample near search to the one near export completion the Go heap
grew from 71.58 to 86.28 MiB excluding released pages. Total Go allocations
rose by 215.17 MiB over that interval and six collections completed. In a
separate heap profile during export the app's data occupied 22.96 MiB and
the sort index 3.82 MiB.
The export and data service are unchanged.

### Direct3D resources

Windows GPU Process Memory reported 25.41 MiB dedicated and 15.71 MiB
shared, with 41.12 MiB committed at the closest counter sample. This
[GPU accounting](https://devblogs.microsoft.com/directx/gpus-in-the-task-manager/)
can overlap process residency. In another run with pauses
to let counters update, commitment was 3.85 MiB after device creation,
34.99 MiB after creating the swap chain and 35.32 MiB after the first
presentation. The pauses were used only to attribute resources.

| Live D3D11 resource payload at export | Before (MiB) | After (MiB) |
| --- | ---: | ---: |
| Two 1280×800 swap-chain buffers | 7.8125 | 7.8125 |
| 1280×896 backing target | 5.0000 | 4.3750 |
| 1280×832 temporary target | 5.0000 | 4.0625 |
| 512×1024, 512×256 and 1024×256 textures | 3.5000 | 3.5000 |
| Vertex, index and constant buffers | 0.5661 | 0.5661 |
| **Total** | **21.8786** | **20.3161** |

These are RGBA8 texture extents and buffer byte widths. Four programs also
held 16,408 bytes of distinct CPU-side shader bytecode. The gap between
the live payload and the Windows commitment includes costs Windows does
not split out per resource, such as allocation granularity, driver storage
and work in flight. Do not add either graphics total to the working set.

### Changes and production comparison

- The clear, filter and ordinary window shaders ship with DXBC generated
  on Windows. Matching uses the emitted HLSL, entry point, target profile
  and compiler flags. Custom and changed shaders still compile normally.
  In a repeat, the compiler DLL touched 0.42 MiB instead of 1.98 MiB.
- Above 512 pixels the GPU engine now rounds dimensions to 64-pixel
  boundaries. Both offscreen targets previously rounded up to 1024 rows.
  The payload fell by 1.56 MiB. The driver still reported around 41 MiB
  committed, so this is a reduction in requested storage only.
- An inline frame can reuse the queue it just retired. The host used to
  acquire its next queue before submitting the current one. The maximum
  combined Go capacity for vertices, indices and uniforms went from
  1,664 to 832 KiB. Uniform blocks of at least 128 KiB now follow the
  geometry policy of releasing storage after 16 consecutive submissions
  below one eighth of capacity. The final submission held 7 KiB across
  those buffers. Readbacks and asynchronous submissions keep ownership
  until they complete. A failed submission stays quarantined.

The final comparison used upstream `785c7dcf6` and `150795125` with Go
1.27.5 and the section 11 production harness. Only the local Wails
dependency changed. No tracing, forced collections, GC setting changes or
working-set trimming were used. Each build had one warm-up followed by
eight alternating pairs with fresh preferences and a separate CSV per run.

| Median | Upstream | Revised |
| --- | ---: | ---: |
| Windows high-water mark (MiB) | 155.51 | 150.07 |
| Peak sampled working set (MiB) | 155.23 | 150.07 |
| Ready (ms) | 386.2 | 263.8 |
| Table scroll CPU (s) | 1.625 | 1.680 |
| Card switch and scroll CPU (s) | 1.258 | 1.234 |
| Active CPU (s) | 2.852 | 2.883 |
| Whole run CPU (s) | 4.164 | 4.016 |
| 95th percentile table UI delay (ms) | 6.4 | 6.7 |
| Steps with loading rows / 200 | 25 | 25 |

High-water marks fell in all eight measured pairs. The ranges were
152.95–158.69 MiB upstream and 149.46–153.47 MiB revised. Active CPU
varied from 2.56 to 3.59 seconds upstream and 2.77 to 3.03 seconds
revised. There is no clear scrolling CPU improvement. Both builds spent
about 6.41 seconds scrolling. An earlier eight-pair trial with precompiled
shaders, tighter targets and an eight-submission buffer threshold but
without queue reuse measured 155.17 → 152.78 MiB and 2.92 → 2.91 s active
CPU. All 36 exports across the two series, including warm-ups, had 49,898
rows and identical SHA-256 digests.

### First launch

The revised executable's warm-up reached 174.25 MiB. In a separate
diagnostic first launch, 11.80 MiB of AMD driver images and 31.19 MiB
of native private pages were resident near a 172.61 MiB peak. The next
launch of that same binary had 5.93 and 18.99 MiB respectively near a
153.27 MiB peak. Most of the difference was outside Go. Windows GPU
commitment was 41.88 and 41.12 MiB respectively.

To separate this from a normal repeat, each production executable was
also copied to eight unused filenames on the same machine. Launch order
alternated and the system and driver caches were left alone. The first
launch under each name had a median high-water mark of 174.90 MiB
upstream and 176.71 MiB revised. First-launch ready time was 436.1 →
324.9 ms. Of eight pairs, four had lower first-launch peaks. In the
subset of three pairs launched a second time, the medians were 155.18 →
150.17 MiB, with lower peaks in all three. All 22 exports matched.

In four additional first launches with an external sampler, the AMD driver
images accounted for 11.80–11.88 MiB and GPU commitment was 42.63 MiB.
One 15.81 MiB private region held 3.25 and 3.58 MiB upstream and 5.85 and
10.22 MiB revised. Diagnostic builds first showed a region of that size
during first-frame texture setup. It was absent on warm repeats. The
page map cannot identify its owner. The working-set improvement is
reliable on warm runs. The first-launch comparison was inconclusive.

### Exact pixels with smaller targets

Rounding targets to 64 pixels, and trimming scratch targets, changed how fractional edges
round on their way through the viewport, since that depends on its size. Redrawing part of a
frame then differed from drawing all of it, by a few bytes, in four native pixel tests. On
Linux, targets of up to 4096 pixels now share one 4096-pixel viewport, which OpenGL clips to
the target. No target grew. Windows, macOS and browsers keep a viewport the size of the
target, as some drivers reject a larger one and this has not been tried there, so the same
small differences remain possible.

`OnFrame` no longer runs, or keeps the window awake, for an element scrolled out of view.

## 13. CPU still to look at

- **Moving the pointer** repaints on every event: about 25% for the starter and 120% for
  list-detail and the sidebar here, unchanged. Under 6% of the CPU samples there were
  FluidUI's own frame, and most of the rest was the software renderer. Measure with a GPU
  first.
- Windows and macOS still poll settings every second per window. On macOS this runs
  on the main thread. Both could use system notifications.

## 14. Memory still to look at

- `fluid-components` has 38 MB live on the Go heap at rest, and its pictures share a
  2048x2048 atlas.
- Each renderer still needs driver programs for the shape and texture shaders.
- The GTK4 cgo backend still links WebKitGTK even with no webview.
