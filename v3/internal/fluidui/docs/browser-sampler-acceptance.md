# WebGL sampler acceptance (#108)

[Issue #108](https://github.com/taliesin-ai/aurora/issues/108) verifies the
[atlas-local sampler](italic-atlas-precision.md) in actual Chromium 151 and
Firefox 159, using production source base
`a6fb57886e5d0ff911a942638b854b6136e016e9`. The
[portable manifest](browser-sampler-108.json) records source/dependency/build
hashes, actual reported renderers, assertions and cleanup.

Both engines pass the original 16-case italic control at zero tolerance, plus
16 independent mask/copy controls, two same-texture cases, 96 transform/crop/
subimage cases, eight preserved-original-bounds cases and the mixed
nearest/filtered batch. The existing independent linear-filter reference passes
all three geometries. Four portable vertex layout, randomized-output,
unaligned-buffer and memory-guard tests also pass. No selected test skips.

The selected Go GPU tests run through a test-only WASM overlay: execute
`testing.M` once inside an active WebGL game loop and signal completion to the
owned page while retaining the Go runtime until the page closes. Native device
policy is replaced by actual browser WebGL2 inspection. The two filesystem
Inter constructor paths use the existing embedded loading path with the same
`assets/Inter.ttf` bytes. Text, warmups, scales, themes, directions, geometry,
references and assertions stay unchanged. The adapter, patch and raw logs remain
in the task cache; their hashes are recorded separately from production sources.

The maintained Chromium interaction suite passes both themes: keyboard editing,
Unicode clipboard, composition/undo, shared-control morphing, responsive resize
and live preferences. Three real `WEBGL_lose_context` recoveries per theme pass:
two compare stable unfocused screenshots exactly, and the third preserves
focused selection and undo/redo. Firefox passes Unicode editing/undo, morphing,
resize value retention and two exact screenshot recoveries per theme. These
checks keep the page and unsaved application state alive.

The unchanged Firefox script first stopped on its absolute `X < 250` split
check. Its preserved failure capture shows the input back in the workspace.
The final observed original and restored bounds are identical in both themes:
`{X:251, Y:223.60000000000036, W:452, H:32}`. The harness now checks captured
parent/kind/value and all four original bounds using Chromium's existing
less-than-one-pixel criterion; joining also checks child containment inside the
destination. This strengthens the oracle without changing runtime geometry.

Dependency preparation uses the authoritative scripts in an isolated cache
root and an alternate modfile. Go VCS stamping fails for this setup, so builds
use `-buildvcs=false` with independent source hashes. The incomplete-bundle and
initial font/lifecycle transport failures are preserved alongside the Firefox
stale-geometry failure. Only owned loopback servers, browser contexts and fresh
profiles were used; Chromium close was awaited, and Firefox processes stopped
and profiles removed.

Chromium's actual WebGL renderer identifies SwiftShader. Firefox reports the
sanitized `NVIDIA GeForce GTX 980, or similar` despite the requested software
library environment; its underlying device class is unverified. This is browser
correctness evidence, without FPS, hardware-performance, OS IME candidate-window,
Safari, mobile-browser, screen-reader or complete-catalogue claims. Any later
retained #97 dependency change requires refreshed browser recovery proof.
