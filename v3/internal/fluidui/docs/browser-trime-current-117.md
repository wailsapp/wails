# Current Android IME check: unresolved cursor jump

[Issue #117](https://github.com/taliesin-ai/aurora/issues/117) retested source
`c5a87ba339de61bd3bd35fc95d96997a88dc25f8`, WASM SHA256
`ab08bd0961156fed866c4c8cf7001a6653052c2e326fb24c8b5213f284185a5b`.
The native matrix has 16 successful cases, **and an intermittent preedit cursor
failure**. This is incomplete acceptance; a successful rerun does not clear it.
No application code or input assertions changed.

## Fixture and successful cases

A fresh owned Android 16/API 36 clone used Chrome 133.0.6943.137 and the same
unmodified, [official Trime 3.3.13 dependency](browser-trime-117.md). APK,
signature and bundled Luna Pinyin dictionary hashes were rechecked. Wi-Fi/mobile
data were disabled before installation and setup; no default network was present.
The test server was accessible through the private ADB reverse only.

Native settings verified Disable and Composing text inline modes. Clean HTML
preceded FluidUI in each light/dark group. The unchanged assertions passed four
cases per group: candidate commit/Undo/Redo/blur with inline disabled; append
preedit cancellation and subsequent commit with composing enabled; selected-range
cancellation; and disabled-inline pending-candidate cancellation. All four empty
candidate bars matched their reviewed native reference pixels.

Selected-range cancellation still leaves both subjects empty, caret `[0,0]`,
with focus retained. Undo granularity differs as in the prior report: HTML
restores its final preedit string; FluidUI restores the original text as one edit.

## Failure and bounded comparison

The first composing-enabled matrix passed HTML light/dark and FluidUI light.
FluidUI dark then emitted trusted preedit updates `ni ha‸` → `ni h‸a` →
`ni ho‸a`; its visible candidate was `霓虹`, rather than `你好`. The native
candidate review refused approval and the unchanged gate failed. This original
observer records event order, but lacks per-event timestamps and DOM selection
snapshots. Those details cannot be reconstructed.

One unchanged rerun passed the four composing-enabled cases. A separate,
read-only event observer then recorded performance timestamps, hidden-editor DOM
value/selection, model text/selection and composition stage. The same owned boot
and IME ran one paired HTML/FluidUI matrix for each frozen bundle:

| Bundle | HTML light/dark | FluidUI light | FluidUI dark |
| --- | --- | --- | --- |
| Prior source `6d06874be7`, WASM `5364d099…` | Passed | Preedit cursor moved backwards; candidate `鳥` | Not reached after failure |
| Current source `c5a87ba339`, WASM `ab08bd09…` | Passed | Same cursor failure; candidate `霓虹` | Not reached after failure |

In the current diagnostic, DOM input held `ni ha‸` with selection `[6,6]`;
model text remained `FluidUI workspace`, selection `[0,16]`. The next trusted
composition update already contained `ni h‸a`; its DOM range selected the
previous preedit `[0,6]` before replacement. The old bundle similarly produced
`ni h‸` → `ni‸h` → `niao‸h`.

This establishes a reproducible boundary in native preedit handling before model
commit, and shows the defect also exists in the prior bundle. It does not
identify a JavaScript selection writer or prove an IME/browser root cause. The
observer adds overhead, so these runs do not establish a failure rate. Relative
timestamps belong to each document's recorded `performance.timeOrigin`; they
must not be compared directly across documents.

## Remaining work and cleanup

Attribution continues in [issue #118](https://github.com/taliesin-ai/aurora/issues/118)
with separately labelled diagnostic builds and controlled caret-geometry
experiments, recorded in the [#118 investigation](android-preedit-118.md). The acceptance gate and all failed runs stay unchanged.
Gboard's separate language-model readiness problem remains open; its proposed
normal app-storage reset/download diagnostic was held while investigating this
defect. Trime results do not establish a Gboard fix.

A helper-name collision caused one earlier prerequisite failure before native
editing. Renaming the cache helper from `inspect.py` to `native_ui.py` removed
its Python standard-library shadowing; the input assertions were unchanged. A
separate pre-assertion boot was stopped for another task's timing window.
Both attempts remain in the cache.

All owned emulator/ADB/HTTP processes and the event observer exited, all five
private ports closed, and original AVD metadata/configuration fingerprints were
unchanged. No personal AVD was modified. No APK or dictionary is vendored.

[Curated receipts, screenshots and raw hash inventory](../artifacts/browser-trime-current-117/manifest.json)
retain both successful and failed outcomes. The prior bundle's
[16-case report](browser-trime-117.md) remains historical evidence, rather than
acceptance of this bundle. Issue #117 stays open.
