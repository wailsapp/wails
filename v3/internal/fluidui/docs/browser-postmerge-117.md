# Browser verification after hot parent walks

[Issue #117](https://github.com/taliesin-ai/aurora/issues/117) records the completed
verification subset for source `6d06874be7`, including `f41b43a881`'s guarded parent
walks. Current WASM SHA256:
`5364d09970475d154663dcc8d0638b29096888298f97c659148c6ce602161834`.
No application or runner implementation changed in this task.

## Completed checks

The unchanged desktop software-WebGL smoke passes both themes: editing,
text/HTML clipboard, protocol composition and Undo, rendered caret placement,
shared-control morphing, anchored responsive resize and live preferences.

Two independent owned Android boots pass the unchanged first-opening gate and
native Gboard editing, deletion, continued typing, Undo, three WebGL recoveries
per theme, post-recovery typing and blur retention. Keyboard observation commands
returned visible at 4854 ms/light and 2057 ms/dark, within the unchanged 5000 ms
budget. The light sample is near that boundary; neither it nor the earlier
passing samples establishes a latency fix. Command returns are not first-visible
pixel timestamps. Native keyboard pixels were independently checked. Letters and
deletion used keyboard touches; selection and Undo used the browser driver.

## Gboard retry remains unverified

The new clone's first Pinyin attempt displayed the native message
`正在等待下载语言包…` (waiting to download the language pack). It emitted ordinary
committed Latin input events and `nihao`, without a validated Chinese candidate.
One bounded same-attribute HTML readiness control behaved the same way. Both
attempts remain failed/not-ready records; no candidate selection was approved.
Testing stopped after that control, without resetting an AVD or retrying downloads.

Bounded Gboard logs contain MDD FileValidator failures opening download resources.
These observations establish an unavailable language-model prerequisite, not an
FluidUI regression or an isolated download/network root cause. The earlier
successful read-only clone retained no initialized model overlay or RAM snapshot;
its persistent image sizes/mtimes still match the English baseline. No personal
AVD was used as a replacement fixture.

The [12 native CJK cases in #114](browser-android-current.md) remain valid for
their recorded `5c215688…` bundle. They are not relabelled as acceptance of the
new `5364d099…` bundle. Desktop protocol composition is separate evidence.

## Selected-replacement cancellation coverage

The initial #114 selected-range Escape attempt reached only the clean
same-attribute HTML light reference, which became empty. It stopped before
FluidUI ran. The later passing matrix cancelled preedit appended after existing
text; that is a different case. Neither FluidUI parity nor a behavioral difference
for selected-replacement cancellation was established by those runs.

The targeted Gboard comparison was prepared but never executed because the
native CJK prerequisite failed. Its prototype remains in the build cache,
outside production and maintained runners.

A later [offline Trime comparison](browser-trime-117.md) now observes native CJK
and selected-range cancellation on this same bundle in both themes. That is
separate-provider acceptance; the current Gboard retry remains open under #117.

[Exact receipts, source hashes, images and retained failures](../artifacts/browser-postmerge-117/manifest.json)
include cleanup of all owned browser/emulator/ADB/HTTP resources and unchanged
source AVD fingerprints. Original #114 receipts remain untouched.
