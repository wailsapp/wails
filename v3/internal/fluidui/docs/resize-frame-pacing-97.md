# Native resize frame pacing (#97)

The full gallery still delivers about twenty new-size swaps per second in the
private NVIDIA/KWin/Xwayland border workload. This follow-up to the
[layout and publication profile](resize-layout-origins-97.md) separates native
main-thread CPU from elapsed time on the accepted `c90d1f09…` binary.

## Measurement

One run retained the original readiness, foreground, geometry and counter
assertions: 480 pointer moves over eight seconds inside the eighteen-second
observation. The application and its 1,588 dependency inputs were unchanged.
An existing preload observer added bracketed thread-CPU timestamps; there was
no sampling profiler, readback or application rebuild in this run.

All 22,540 JSON records parsed before PID filtering. The original verifier
matched 160 unique requests, acknowledgements and new-size swaps. Required
endpoints shared the same native thread, and clock checks reported no errors.

| Paired interval | Count | Mean wall ms | Mean main-thread CPU ms | Mean residual ms |
| --- | ---: | ---: | ---: | ---: |
| Request receipt → acknowledgement | 160 | 35.186 | 27.224 | 7.961 |
| Acknowledgement → next request receipt | 159 | 14.985 | 11.253 | 3.732 |
| Whole request period | 159 | 50.194 | 38.478 | 11.716 |
| Before each intervening cached swap | 163 | 11.023 | 10.647 | 0.375 |

Whole periods were computed from their own paired endpoints; the table does
not subtract percentiles or combine means from different populations.
Every inter-request gap crossed cached callbacks and swaps: 155 gaps had one,
four had two. Each pre-swap partition begins at the preceding acknowledgement
or cached-swap end; it is not a direct timer around the Go update callback.
The active drag used 7.03 process CPU seconds and retained 19.969 new-size Hz.

Most of this gap is active main-thread work. It does not establish an idle
fifteen- or fifty-millisecond timer. CPU includes Go, native calls and observer
cost on that thread; residual wall time includes blocking and descheduling.
Other threads have a different measurement scope. Required endpoint clock-read
brackets were at most 3.095 µs, but these brackets do not bound all observer
overhead. Raw residuals and their bracket bounds remain available without
clamping. The observer did not serialize initial realtime/monotonic clock
return statuses; successful ordering checks cannot retroactively prove them.

## Scheduling path

The [native view scheduler](../../v3/pkg/fluidui/window/window_native.go) resets
`quietFrames` after every repaint and requests continuous updates until two
cached frames have followed. Only then does it consult `View.NextUpdate`.
Consequently, the probe's `NextUpdate=-1` does not bypass that settling policy.
Linux enables GTK frame-clock ticks for this zero-delay path; it does not use
the Go `AfterFunc` fallback. Each hosted frame still runs an update and final
composition when its retained drawing is cached.

This policy supplies a concrete explanation for extra frames, but the trace
does not identify each frame's tick, wake or damage source. It also does not
prove those updates removable: callbacks remain observable, the next update
publishes postpaint accessibility changes, and GTK owns the destination FBO.
Only scheduling requests whose complete work has already been consumed are
plausible coalescing targets; this capture does not establish such a generation
boundary. No scheduling or publication behavior changed.

The [manifest](../artifacts/resize-frame-pacing-97/manifest.json) binds raw pairs,
clock calculations, source checks and cleanup evidence. This single instrumented
run does not measure release improvement, GPU completion or physical presentation.
