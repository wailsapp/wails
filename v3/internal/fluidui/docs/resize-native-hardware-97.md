# Fixed resize workload on native hardware (#97)

The full gallery completes the original forty resizes, 120 toolkit scrolls, twenty posted updates and three deadlines on actual Mac and Windows hardware. Both accepted runs exit successfully with foreground ownership verified for resizing and subsequent phases. The smooth-resize target remains open.

Both builds use source `6d06874be7`, Go 1.26.5, standard optimisation, `-trimpath` and `-buildvcs=false`. Hardware verification accepts Metal / Apple M2 Pro and Direct3D 11 / AMD Radeon respectively; these are separate from earlier WARP correctness fixtures.

| Host | Forty-resize process CPU ms | Resize acknowledgement p50 / p95 ms | Drawing submission p50 / p95 ms | Resize allocation MiB |
| --- | ---: | ---: | ---: | ---: |
| Mac M2 Pro / Metal | 2158.034 | 48.338 / 53.133 | 5.917 / 7.509 | 697.527 |
| Windows Ryzen 9 6900HX / AMD D3D11 | 1718.750 | 34.005 / 42.909 | 11.205 / 14.977 | 326.340 |

Each host contributes one accepted sample. Hardware, display geometry and native adapters differ, so this is not an operating-system speed comparison or a source-change speedup. Acknowledgements and drawing submission exclude physical presentation and GPU completion. Their medians must not be subtracted to assign the remaining CPU cost. These are closed-loop programmatic resizes, not live-drag FPS measurements.

Mac records forty updates during resizing and 120 during scrolling; Windows records 41 and 120. The much larger Mac allocations therefore need attribution beyond an assumed extra-update loop. Native drawing submission alone does not explain the entire resize acknowledgement path; UI layout, updates and semantic publication also run outside that measurement.

## Qualification and restoration

The initial idle phase's foreground prefix remains unverified and is excluded from the accepted comparison. Mac ownership is independently confirmed 773.9 ms after launch, before the source-derived earliest resize start at 2750 ms: readiness precedes the existing 750 ms wait and two-second idle phase. A live main-runloop observer, fresh-process foreground query and positive owned-window geometry agree. Windows uses one eligible owned top-level window and a retained process handle for its exit status.

Earlier controller failures remain separate evidence: stale Mac foreground observations, an incompatible Swift deployment target, a Windows lost exit code and a rejected activation. An extra Mac qualification gate also aborted a run; its exception path failed to restore the original foreground. The original state was recovered with bounded checks, and cleanup now runs on every path. Nonvisible fault controls cover failure and restoration decisions. The successful Mac run additionally validates the known-owned fallback after normal application exit, requiring unchanged identity, window inventory, source preferences and input-event counters before restoration.

Both accepted runs finish with owned processes/tasks removed and original foreground/input state verified. The older audit window remains untouched. The physical Mac IME test was never launched. Private preferences, application contents and binaries are not included in this report.

The [accepted measurements](../artifacts/resize-native-hardware-97/measurements.json) and [bounded manifest](../artifacts/resize-native-hardware-97/manifest.json) retain source/build identities, raw report hashes, controller proofs, earlier failures and recovery locations. The [Linux investigation](resize-allocation-97.md) retains its own workload and profiling boundaries.
