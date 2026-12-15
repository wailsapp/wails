# Resize allocation investigation (#97)

The next two experiments remain cache-only: neither established a resize CPU improvement. Production retains the verified [guarded parent walks](resize-parent-walks-97.md). The smooth-resize target remains open.

## Current profiles

The current native gallery release is `e7b8766a…`, rebuilt byte-identically from `6d06874be7`. A resize-only Go CPU profile sampled 1.89 CPU seconds during the original forty-resize phase. `UI.Layout` accounts for 0.66 sampled seconds (34.9%), `flexItems` for 0.42 and `parentOf` for 0.16. These cumulative figures overlap. This short diagnostic identifies candidates; it does not establish precise cost fractions or release performance.

A separate sampled allocation profile reports 712.48 MB through startup, warmup and forty resizes. Its largest flat sites include document measurement, element cloning, native accessibility snapshot construction and the drawing display copy. The phase counter measures 384.32 MiB allocated during those forty resizes. Startup D-Bus export/reflection allocations in the cumulative profile must not be attributed to resizing. Profile collection performs GC/file I/O after the resize phase.

Custom measurement callbacks may retain their Widget argument. Pooling those arguments would change the contract. The display-copy paint contract is different, but any scratch implementation still needs lifetime, recursion and internal-consumer checks.

## Matched fixed-workload experiments

Each experiment used its own A–B–B–A sequence through the unchanged native harness: full gallery, forty acknowledged resizes, 120 toolkit scrolls, twenty posted updates and three deadlines. All eight invocations passed their original assertions and timeouts. These runs used NVIDIA/OpenGL in the private KWin/Xwayland session, with local task-owned builds, benchmarks and emulators quiet. Profiling, tracing and readback were disabled during timing. Unrelated shared-host activity remained.

| Experiment | Resize CPU ms, A → B | Resize allocation MiB, A → B | Scroll CPU ms, A → B |
| --- | ---: | ---: | ---: |
| Go profile-guided build | 1797.598 → 1788.597 | 382.452 → 382.851 | 3383.955 → 3379.765 |
| Contiguous flex-line views | 1868.887 → 1934.465 | 384.889 → 377.081 | 3555.563 → 3452.287 |

The profile-guided build used the current short CPU profile with standard Go 1.26.5 `-pgo`. Selected disassembly confirms different parent-helper inlining, but resize CPU changed by only −0.50% and scroll CPU by −0.12%; allocation was effectively unchanged. That does not establish a workload improvement.

The flex prototype replaces temporary per-line pointer-slice growth with capacity-capped views into the caller's private contiguous item slice. It preserves grouping, arithmetic, pointer identity and callback behavior. Isolated 128-item allocation counters improve from ten to two objects without wrapping, and from 111 to 25 with wrapping. Full-workload resize allocation falls 2.03%, but resize CPU rises 3.51% in these sample means. Scroll CPU falls 2.90%. The resize result does not justify adopting it for this bottleneck.

The flex overlay passes 8160 frozen-reference cases, root/race suites, and 32 byte-exact baseline/candidate gallery frames with equal submissions, primitives and uploads. The existing retained/full verifier passes unchanged. Functional acceptance and isolated allocation counts do not replace full-workload timing. Neither experiment proceeded to a release cadence claim.

The [bounded manifest](../artifacts/resize-allocation-97/manifest.json) links exact profiles, source overlays, binaries, workload reports and decisions by hash. Raw profiles, binaries and prototype tests remain in local cache. Source field-locality and cross-platform performance checks are separate investigations.
