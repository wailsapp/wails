# Resize critical-path trace

`nativeperf -runtime-trace /absolute/run.trace` (or `FLUIDUI_RUNTIME_TRACE`) records
only the bounded measurement action. Native clock alignment currently requires
Linux. The trace's `.clock.json` sidecar brackets start/end runtime log events
with `CLOCK_MONOTONIC` samples. The joiner rejects missing anchors or incompatible
clock brackets rather than guessing a clock conversion.

The runtime file also records scheduler/GC events for deeper inspection.

Go's parsed debug output repeats full stack dumps and can be much larger than
the binary trace. Keep the event headers consumed by this analyser:

```sh
set -o pipefail
go tool trace -d=parsed /absolute/run.trace |
  rg '^M=.* (RegionBegin|RegionEnd|Log) ' > /absolute/run.events.txt
```

Wait for that pipeline to exit successfully before analysing its output. Filtering
removes unconsumed scheduler/stack dumps; it retains all region and log headers,
including the clock anchors. The analyser also streams an unfiltered parsed file
when necessary, without retaining its stack dumps in memory.

The private-display driver supplies the exact owned process/window and sync
counter IDs. `x11_trace.c` preserves the existing acceptance trace fields and adds
monotonic timestamps, native thread IDs and poll-call boundaries. Compile and use
it only with the owned probe process; keep the original workload and geometry
acceptance checks unchanged.

```sh
python3 analyze.py \
  --parsed /absolute/run.events.txt \
  --clock /absolute/run.trace.clock.json \
  --native /absolute/run-native.jsonl \
  --driver /absolute/run-driver.json \
  --output /absolute/run-stages.json
python3 -m unittest -v test_analyze.py
```

Each received resize must have exactly one matching counter acknowledgement and
one new-size swap at matching native/application dimensions. Cached swaps remain
separate. Nested regions have exclusive wall durations within each goroutine;
cross-goroutine overlaps stay separate and have explicit concurrency buckets.
Overall region, swap and poll coverage uses interval unions, so overlapping or
nested calls do not inflate the observed interval.

Region wall time includes blocking and scheduling. Swap/poll call durations do
not identify compositor presentation or a wake reason. Untraced time and gaps
between acknowledgement and the next request remain unattributed. Counter events
observe enqueue-call returns, not receipt by the window manager. Clock uncertainty
is reported, and ordering ambiguities affecting frame association are rejected.
Boundary-truncated regions outside resizing are listed; incomplete spans that
could overlap resizing fail analysis. No result is physical input-to-photon time.

Build the Linux observer separately; it is not linked into the application:

```sh
cc -std=c11 -shared -fPIC -O2 -Wall -Wextra -Werror \
  -o /absolute/observer.so x11_trace.c -ldl -lX11 -lXext -pthread
```

`FLUIDUI_BORDER_TRACE=/absolute/run-native.jsonl` selects its output. Load it with
`LD_PRELOAD` only in the owned probe process, preserving that process's PID when
using an `exec` wrapper. For poll events, `width` is the requested timeout in
milliseconds; ppoll events use `width=-2` because their timeout is not recorded.
Neither field establishes why the wait returned. Event handling, hook installation and logging preserve the real call's errno.

For an external border run, set `FLUIDUI_PERF_RUN_NONCE` to a fresh per-process
nonce. The probe emits `NATIVEPERF_EXTERNAL_READY` only after its UI thread has
installed the active observation interval. The marker identifies the process,
nonce and exact report start timestamp. Without the environment variable, the
probe emits no marker.

`drive_ready.py NAME BINARY FIXTURE_DIRECTORY` is the bounded external driver
used for issue #97. Run it only inside an owned private KWin session with its own
AT-SPI bus, using a prepared fixture directory containing `trace.so` and
`pointer_ei`. It waits for the owned observation marker before the original
2.5-second warmup, then performs the same 480 moves over 8 seconds. Observation
remains 18 seconds and the final process wait remains 10 seconds. Process exit,
wrong ownership, missing readiness, mismatched report timestamps and teardown
errors remain failures. Existing raw failed runs must be preserved separately.

```sh
python3 -m unittest -v test_observation_ready.py
```
