# Offline Android CJK verification

[Issue #117](https://github.com/taliesin-ai/aurora/issues/117) adds native Trime
coverage for source `6d06874be7`, WASM SHA256
`5364d09970475d154663dcc8d0638b29096888298f97c659148c6ce602161834`.
No application or maintained runner code changed.

A [later-bundle check](browser-trime-current-117.md) found an intermittent
preedit cursor defect, also reproduced with this older bundle under diagnostics.
The results below describe the original successful runs, not a guarantee that
this provider has no intermittent input defect.

## Provider and offline fixture

The unmodified [official Trime v3.3.13 release](https://github.com/osfans/trime/releases/tag/v3.3.13)
provides the x86_64 APK used in a new owned Android 16/API 36 clone. Its SHA256
`d3bfbc84a99d77e150e9918ddb9d1a348a730bdbbbea5c0c1ee4375356a6f221`
matches GitHub's release-asset digest. Android's verifier accepts its v1/v2
signatures; the recorded certificate digest is in the receipt. This verifies
artifact integrity and official release provenance, without claiming an
independent author-key attestation.

The APK bundles Luna Pinyin schemas, dictionary and vocabulary. Wi-Fi and mobile
data were disabled before installation/setup, the default network remained
absent, and the app declares no INTERNET permission. The browser accessed only
the owned HTTP server through a private ADB reverse. Native candidate screenshots
independently show conversion while Chrome reports no internet connection.

The actual provider is `com.osfans.trime/.ime.core.TrimeInputMethodService`,
version 3.3.13, with the visible Luna Pinyin scheme in Chinese mode. Its native
settings separately verify **Disable** and **Composing text** inline modes.
**Commit text preview** was not tested. The upstream app identifies
GPL-3.0-or-later; pinned Luna Pinyin and essay sources carry LGPL v3 licenses.
The external test dependency and its data are not vendored into FluidUI.

## Observed results

Clean standalone HTML ran before FluidUI. Both subjects pass in light and dark
modes: **16 cases**, across these four groups:

- Disabled inline mode: select the original text, type Pinyin through native
  key touches, select the visible `你好` candidate, Undo, Redo and blur.
- Composing text mode: append and cancel preedit with native Escape, then select
  and replace the original text with `你好`, Undo, Redo and blur.
- Selected-range cancellation: replace the selected original with preedit, then
  press native Escape. Both HTML and FluidUI become empty with caret `[0,0]` and
  retain focus. Redo restores empty.
- Disabled inline mode cancellation: native Escape preserves the original
  committed text and clears the candidate bar. Its pixels match the reviewed
  empty bar; a fresh Pinyin sequence then commits `你好` normally.

Undo behavior differs. After an inline commit or selected-range cancellation,
HTML's first Undo restores the final preedit string `ni hao‸`. FluidUI restores
`FluidUI workspace` as one edit. Redo reaches the committed/cancelled result in
both subjects. These results establish cancellation behavior, not identical
history granularity.

Inline mode produces trusted native composition starts/updates. Chrome 133
reports untrusted composition ends on both subjects; no author composition
`dispatchEvent` was observed. Native letters, candidates and Escape are separate
from browser-driver selection and Undo/Redo.

## Limits and evidence

The [earlier Gboard model-readiness failures](browser-postmerge-117.md) remain
failed prerequisites. Trime acceptance does not establish a Gboard fix, a cold
keyboard latency improvement, physical-device coverage or acceptance of a later
bundle. Issue #117 remains open for its Gboard follow-up.

One initial CDP connection timed out while Chrome was backgrounded during setup,
before input assertions. That failure is retained alongside the successful runs.
All owned emulator/ADB/HTTP processes exited, private ports closed, and source
AVD metadata/configuration fingerprints match their originals.

[Receipts, provenance, reviewed screenshots and retained raw hashes](../artifacts/browser-trime-117/manifest.json)
include locations and hashes for the exact cache-only diagnostic runner sources.
No APK is committed.
