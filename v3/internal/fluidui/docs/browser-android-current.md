# Current Android browser acceptance

[Issue #114](https://github.com/taliesin-ai/aurora/issues/114) verifies application
source `42253800b8`, including mixed GPU batches, unmanaged glyph pages and current
parent lookup. WASM SHA256:
`5c215688541f82cabd07458d35133eff0348cd9683d533e6b4fe742f286d96e7`.
No application input, focus or rendering implementation changed.

[Postmerge verification](browser-postmerge-117.md) records the newer parent-walk
bundle and its current OS-readiness limits; this report retains the hash above.

Two independent full boots of private Android 16/API 36 AVD clones passed the
unchanged first-opening gate, one per theme: hidden IME, no prior show request,
one trusted native tap, then visible IME. Observation commands returned after
1403/1739 ms, within the existing 5000 ms budget; these are not first-visible
pixel timestamps. Native Gboard typing, deletion, continued typing, Undo,
three WebGL restorations per theme, post-recovery typing and blur retention
passed. Focus, selection and unsaved values survived all six restorations.
Images show intact text/glyphs/controls; live caret images are not compared for
pixel equality.

## Native Pinyin

A separate disposable clone compared same-attribute and plain HTML textareas
with FluidUI in both themes and both Gboard modes: **12 passing cases**.

- **Inline OFF:** Gboard held `nihao` internally, without requiring DOM
  composition events. Native candidate selection committed `你好`; Undo restored
  the original value, Redo restored Chinese text and blur retained it.
- **Inline ON:** native start/update events carried preedit. Native Escape
  cancelled preedit inserted after existing text without changing that text.
  A subsequent selected replacement committed `你好`; Undo/Redo and blur passed.

The passing cancellation cases appended preedit after existing text. An earlier
selected-range cancellation attempt became empty in the clean HTML reference
and stopped before FluidUI ran. It does not establish FluidUI's behavior for that
different case; see the [follow-up coverage](browser-postmerge-117.md).

Native candidate images and IME subtype/configuration dumps independently prove
conversion and the inline setting. Letters and candidate selection used Android
touchscreen events; Select All, End, Undo, Redo and FluidUI's Tab used the browser
driver. Chrome 133.0.6943.137 emitted trusted start/update but untrusted end events.
Fresh HTML references had no Go runtime, FluidUI inspector or canvas; those ends
targeted their own `field`, had constructor `CompositionEvent`, and no author
composition dispatch was observed. FluidUI matched that metadata. Native candidate
and commit evidence therefore accompanies the recorded end-event trust.

## Reproduce

`python3 scripts/browser.py --tests` includes `control-same.html` and
`control-plain.html`. Use an owned emulator clone, private ADB/HTTP/CDP endpoints,
explicit serial/AVD/boot ID and a separate output directory per run.

`browser-android-cold-ime.mjs` keeps its original gate. Set `FLUIDUI_COLD_THEME`
to `light` or `dark`; optional `FLUIDUI_ANDROID_EDIT_RECOVERY=1` adds post-gate
editing/recovery. `FLUIDUI_ANDROID_KEYMAP` supplies screenshot-reviewed physical
`h`, `i`, `Space`, `Delete` points and the hash of `acceptance-screen.png`.

`browser-android-cjk.mjs` requires `FLUIDUI_CJK_MODE=off` or `on`, configured only
in the disposable clone. It checks `same`, `plain`, `aurora` in both themes.
For each label, supply `keys-<label>.json` (screenshot basename/hash and physical
`n`, `i`, `h`, `a`, `o` points) and `candidate-<label>.json` (screenshot
basename/hash and candidate `point`). It waits 120 seconds for each map. Reuse
coordinates only after checking their actual keyboard/candidate pixels against
the reviewed image. Observations use `userGesture:false`; no synthetic
composition is injected.

## Evidence and limits

[Receipts and hashes](../artifacts/android-browser-current-114/manifest.json)
retain earlier fixture failures: the inline-OFF event assumption, browser-chrome
focus/origin mistakes, a premature keyboard image, the all-ends-trusted assertion
and selected-text cancellation assumption. They remain separate failed attempts.

Historical `agui-56h` remains unexplained. These initialized-data, process-cold
checks do not reconstruct its disk state or establish first-ever setup or
physical-device performance. Light cold predates only browser-version metadata;
its executed source is retained. Dark/CJK report Chrome 133.0.6943.137 directly.
All owned processes exited; source AVD fingerprints remained unchanged. The
historical root WASM test compile blocker is fixed by
[issue #115](https://github.com/taliesin-ai/aurora/issues/115).
