# Full-gallery resize investigation (#97)

This report records the earlier investigation and rejected cache prototypes. Subsequent work covers [mixed glyph/shape batching](resize-batching-97.md), [clipped polygon preparation](resize-polygon-97.md), and [inline parent-cache allocation](resize-parent-cache-97.md), with their measurement and native acceptance boundaries recorded separately. The overall resize target remains unfinished.

This investigation proves a
large application CPU cost on the measured Linux path; neither an ordered-map
replacement nor the two tested cache changes is a demonstrated fix. Mygo also
stalls under this compositor, so it is not evidence that the native platform path
is already solved elsewhere. No third-party implementation was copied.

## Measured workload and source

Baseline `76f67baa7f` uses the complete gallery, all widgets, semantics and normal
input/update/draw callbacks. Its release binary rebuilt byte-for-byte identically
to the preceding accepted binary (`60bf9fb8…`). A private KWin 6.7.5/Xwayland
session used NVIDIA RTX 4070 SUPER/OpenGL, with verified application and compositor
hardware. This is an X11-path investigation, not native Wayland acceptance or
physical input-to-photon timing.

The original driver retained its owned-window/foreground checks, observation
readiness marker, 2.5-second warmup, 480 EIS pointer moves over eight seconds,
18-second observation and ten-second final wait. Cached swaps are excluded from
new-size cadence. Separate fixed workloads retain forty resizes, 120 precise
scrolls, twenty posted updates and three deadlines. All fourteen native
invocations passed; all 753 full-gallery resize requests matched one correctly
sized repaint/swap/acknowledgement.

## Full-workload candidate results

Two independent ABBA comparisons share the middle baseline: A B B A C C A.
B caches immutable glyph layout metadata; C inlines cached parent metadata in
its owning Widget. Only one candidate is present in each release binary. No
profiler, runtime trace or pixel readback runs during border timing. Task-owned
builds/tests were idle; unrelated shared-host work continued.

| Variant, run order | New-size Hz | Host busy | Submission p50 ms | 40-resize CPU ms | Resize MiB allocated | 120-scroll CPU ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| baseline | 11.91 | 65.2% | 17.58 | 2291 | 386.4 | 5053 |
| glyph | 13.29 | 56.9% | 14.67 | 2118 | 378.3 | 4677 |
| glyph | 9.61 | 86.1% | 21.70 | 2368 | 379.3 | 4907 |
| baseline | 15.03 | 45.4% | 13.71 | 2326 | 385.3 | 4870 |
| parent | 12.30 | 68.8% | 19.33 | 2062 | 384.1 | 4503 |
| parent | 14.68 | 46.3% | 14.60 | 2348 | 383.9 | 4620 |
| baseline | 17.56 | 20.5% | 12.22 | 2047 | 386.0 | 4471 |

Neither candidate establishes a repeatable full-gallery resize improvement.
The glyph candidate consistently saves about 6–8 MiB over forty resizes, but
its latency/cadence result is inconclusive. The parent candidate's full-workload
results are likewise inconclusive. Both production prototypes were removed.
They are not being shipped as resize fixes. Source, binary, test and failed
experiment identities remain in the local receipts.

Turning retained rendering off in an additional unchanged-binary diagnostic
changed one border pair from 16.09 to 16.67 Hz, at essentially equal 27.3% host
busy. Submission p50 fell from 12.89 to 10.65 ms; active process CPU was
7.15 versus 7.20 seconds. This single pair does not establish a cadence win;
no resize-only recording bypass was retained.

## BBTree: tested applicability

[BBTree](https://blog.xiangpeng.systems/posts/bbtree/) is an ordered-map index,
not a widget parent/child hierarchy. Its packed hot metadata and reduced pointer
chasing are relevant techniques. FluidUI's hot parent lookup already validates
an owner/generation/exact-parent cache before consulting its ID hash map.
Replacing that map with an ordered index does not remove layout, drawing or
semantic publication.

The independently written parent-cache prototype removes one indirection,
preserves all mutable-parent/registry checks, and grows Widget by 32 field bytes.
That sizeof difference does not establish net heap cost: the later [live-heap and
allocator-class study](resize-parent-cache-97.md) finds no Widget allocation-class
growth and removes a separate 48-byte allocation per warm cache.
Twelve samples per variant, GOMAXPROCS=1, in ABBA order measured:

| Eight-link lookup workload | Original ns | Inline ns |
| --- | ---: | ---: |
| Distributed over 1,024 widgets | 54.285 | 44.905 |
| Distributed over 16,384 widgets | 136.55 | 96.92 |
| Existing shallow geometry/visibility query | 86.115 | 87.75 |
| Existing deep geometry/visibility query | 318.35 | 312.15 |

The broad lookup working set improves 17–29%, while the existing combined query
is roughly unchanged. Four mutable-parent/copy/clone tests pass for both
variants. At that checkpoint, no ordered tree or parent inlining was adopted
from these full-gallery results.
Later inlining is retained for measured allocation/locality benefits; neither
that decision nor the corrected heap accounting rewrites these timing results.

Prepared glyph metadata separately improves an isolated six-label preparation
benchmark from 1,466–2,472 ns / 314 B / two allocations to 140–143 ns / zero B /
zero allocations. Focused metadata tests pass. A native pixel fixture compiles
but was not executed after the candidate failed the end-to-end performance gate;
there is no native pixel or cross-platform acceptance claim for that prototype.

## Actual main-thread CPU versus elapsed time

A diagnostic observer samples CLOCK_THREAD_CPUTIME_ID inside adjacent monotonic
clock samples. Every request/acknowledgement pair must have the same PID and TID,
unique counter identity, valid nondecreasing clocks and matching geometry.
Elapsed-minus-thread-CPU includes descheduling, blocking and other non-CPU time;
it is not labelled GPU or compositor wait. CPU excludes other process threads
and the GPU. Each row below is one diagnostic run, not an optimization comparison.

| Content / GDK setting | Matched requests | New-size Hz | Request CPU mean ms | Request wall mean ms | Ack→next-request CPU mean ms | Host busy |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| full | 121 | 15.11 | 38.94 | 45.56 | 15.26 | 31.7% |
| novsync | 120 | 15.07 | 39.14 | 43.45 | 17.91 | 44.3% |
| minimal | 305 | 38.23 | 5.35 | 13.38 | 2.33 | 40.2% |

The minimal control uses the same host, rendering engine, semantic bridge,
window geometry and native driver with an independently authored label/button
view. It establishes a workload discriminator, not acceptance with missing
widgets. Main-thread work per request rises from 5.35 to 38.94 ms in the full
gallery. The latter alone exceeds the 16.67 ms budget for 60 Hz. The minimal control remains below 60 Hz; its residual delay is not fully
attributed among scheduling, native rendering and presentation.
Request/acknowledgement endpoint clock brackets are at most 3.2 microseconds
for the two full-gallery captures;
one minimal-control bracket reaches 0.281 ms. All 546 requests across these
controls match exact-size swaps and acknowledgements.

GDK_DEBUG=no-vsync is a diagnostic only. In GTK 4.22.5 it bypasses both the
next-frame timeout and frozen-frame-clock checks; it is not a supported product
configuration or a timing-only switch. It leaves the full gallery near 15 Hz in
this pair, so bypassing that gate does not resolve the measured CPU bottleneck.
See [GTK's debugging guide](https://docs.gtk.org/gtk4/running.html) and
[its pinned frame-clock source](https://github.com/GNOME/gtk/blob/4.22.5/gdk/gdkframeclockidle.c).

## Where the CPU work goes

A separate current-source runtime trace joins 125 requests and 124 between-request
intervals. Its exclusive stage means reproduce the existing trace analyzer
exactly, with complete goroutine-state coverage and a 2.003 microsecond clock
uncertainty bracket:

| Stage inside request→ack | Mean wall ms |
| --- | ---: |
| Drawing tree / command generation | 11.40 |
| Layout | 7.44 |
| GPU command flush | 7.13 |
| Semantic snapshot | 4.21 |
| Semantic publication | 1.90 |
| Effects | 1.66 |

Each request has one layout, snapshot, publication and drawing pass. Every
between-request interval has another snapshot (4.07 ms) and publication
(1.70 ms), but no layout or drawing. The post-paint semantic version increment
in stage.Stage.Draw causes that refresh. An actual native Linux regression
changes only a pointed-to accessible label during an unregistered Paint callback.
The existing code publishes the new label on the next update while the retained
frame remains valid; a one-line overlay removing the post-paint version increment
leaves the label stale. Both use verified llvmpipe, and the unchanged baseline
also passes retained-frame verification. The refresh cannot simply be removed. The trace attributes wall time; independent thread CPU clocks
establish execution cost rather than interpreting Go Running/Syscall states as
CPU time or blocked time.

Temporary per-widget timers identify document measurement, text, knobs and
other complex controls; costs are distributed rather than a single runaway
widget. A separate batch diagnostic recorded 12,676 submissions across 133
repaints (95.3 per repaint), mainly clip boundaries and shape/texture switches.
Instrumentation overhead prevents using those runs as release timing results.
Numeric triangulation is a small profile fraction; no assembly kernel or Rust
index dependency was added.

An attempted root-layout shortcut was rejected independently: removing the
root's discarded intrinsic measurement changes live callback allocation order
and final child height (30 → 10). The retained regression passes unchanged
production and fails that experimental overlay.

## Mygo live resize controls

Public Mygo revision `da4de8ae47e49ea12847c86b8ef98037a3505586` (0.7.4),
Go 1.27.3, uses GTK3 rather than FluidUI's GTK4. Its gallery has different content,
so these are platform-behavior controls, not a framework speed ranking.
They use the same 480 pointer moves / eight-second geometry path and NVIDIA GPU.

| Control | Observation |
| --- | --- |
| Gallery, render-scene logging | 45 new-size GPU scenes / eight seconds; p95 gap 956 ms |
| Gallery, exact scene→swap→ack observation | 21/21 matched; p95 gap 1,003 ms |
| Gallery, no native observer | 14 new-size GPU scenes; p95 gap 1,001 ms |
| Entirely untouched gallery, external X11 observation only | 33 native geometry changes; p95 gap 985 ms |
| Independently authored static view, no timer | One size/scene/swap/ack, then stalls |
| Same static view, OnResize→Invalidate | Two matched sizes, then stalls |
| Same static view, explicit counter XFlush | One matched size, then stalls |

These accepted controls exit successfully. The untouched control excludes the
renderer logger, frame-stat logging and native observer as sufficient causes.
Mygo's cheap individual frames therefore do not establish smooth resizing on
this host. Its published [performance figures](https://mygo.egoist.dev/docs/ui/performance)
measure steady CPU frames and cannot answer this live-resize question.

A 16 ms invalidation-timer diagnostic produced hundreds of frames but failed:
480 moves took 10.739 seconds, an in-interval request lacked its acknowledgement,
and forced-close teardown produced GLXBadDrawable. It is not accepted or counted
as a speed improvement. Source notes and raw failures are preserved.
KWin also waits for a subsequent compositor surface commit after a sync
acknowledgement, so enqueue timestamps alone do not establish presentation or
identify ownership of Mygo's GTK/KWin stall. See
[KWin's pinned resize state machine](https://github.com/KDE/kwin/blob/v6.7.5/src/x11window.cpp).

## Trace integrity and remaining boundary

A failed no-vsync diagnostic exposed interleaved JSON from different processes
inheriting the observer. The trace writer now formats each record and uses one
append write, preserving the real native call's return value and errno.
Concurrent short/max-counter records and the existing ABI/error tests pass.
Stress fixtures also happen to pass the earlier writer; they are not claimed as
a deterministic reproduction. The actual malformed trace remains rejected.
The three CPU controls above were recaptured with the corrected writer and parse
in full before PID filtering.

The standalone trace fix is not a user-visible resize performance fix. The
application renderer remains unchanged. Issue #97 stays open. Finishing it needs
a material reduction in drawing/layout/semantic work, validated against the
complete native interaction; the tested micro-optimizations do not provide it.

[Bounded identities and receipts](../artifacts/resize-batches-97/manifest.json)
retain every accepted run, failed control, prototype identity and source note.
