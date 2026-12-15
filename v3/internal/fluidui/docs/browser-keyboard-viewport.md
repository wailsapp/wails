# Mobile keyboard visibility and pointer coordinates

The browser host now lifts a focused input only as far as its caret needs to remain visible above the software keyboard. It uses the engine's existing screen transform, so rendering, input and the hidden editor share the same offset. Ordinary layout, resize anchoring and application scroll positions keep their existing behavior.

The host reads `visualViewport` while its own editor is active on a coarse-pointer browser. It intersects that viewport with the renderer-owned canvas, then converts the intersection from CSS units to the canvas's actual backing pixels. A full visible canvas produces no extra shift. Browser panning is included in the calculation, so it does not receive a second full keyboard-height adjustment. Missing geometry, inactive input and pinch zoom use the existing browser behavior. The calculation does not infer a keyboard height from a device model or a timer. The coordinate meanings follow the [CSSOM View visual viewport definitions](https://drafts.csswg.org/cssom-view/#the-visualviewport-interface).

Pointer events have a separate origin: their client coordinates are relative to the viewport, while the engine transform expects canvas-local coordinates. Mouse polling, touch polling and ordered touch edges now subtract the live canvas origin before the existing device-scale/letterbox transform. Fullscreen cursor restoration uses the inverse. This preserves the engine's existing canvas sizing contract; it does not add support for arbitrary CSS transforms around the canvas.

## Actual iOS verification

The owned iOS 26.5 MobileSafari simulator passes both themes with the production build:

- Native typing followed by landscape rotation leaves the complete caret visible.
- A native tap moves the caret to the start; native insertion and deletion preserve the value.
- After WebKit pans the page, a native tap two pixels inside the rendered input's upper edge selects its end correctly.
- Portrait rotation, two graphics restorations and subsequent native typing preserve the value and selection.
- Native keyboard dismissal restores the unobscured viewport and preserves text.

The edge assertion matters. The measured browser pan moved the canvas origin by 15 CSS pixels. Centre taps still landed inside a 32-pixel control, hiding the error. The unchanged upper-edge assertion failed without canvas-origin conversion and passed with it. The fixture derives that location from the actual native editor frame and the measured text inset, rather than mixing shifted DOM caret coordinates with unshifted widget bounds.

Run `scripts/ios_browser/run.py --case keyboard-light` or `--case keyboard-dark` using the owned-device procedure in [iOS verification](browser-ios.md). Geometry tests cover full visibility, existing panning, nonzero origins, different backing ratios, fractional visible edges, invalid geometry and pinch-zoom rejection. Browser integration tests exercise ordered touches, polling, mouse coordinates and the fullscreen inverse. These tests do not claim physical-device performance or native pinch-gesture acceptance.

Reports, the failing edge control, production captures and binary hashes are preserved in [keyboard evidence](../artifacts/browser-keyboard/manifest.json). The independent first-tap observation remains tracked as `agui-t20`.

## Android and desktop controls

The [current Android acceptance](browser-android-current.md) adds independent cold
openings, native editing and repeated graphics recovery in both themes, plus real
Gboard Pinyin candidates under both inline modes. It preserves the historical
visibility ambiguity below rather than attributing it to an unproven product fix.

Actual Android16 Chrome133 confirms eight single native keyboard openings before a navigation precondition fails: the prior keyboard remains reported visible for five seconds, so the next tap is deliberately not issued. This unresolved visibility-report distinction is tracked as `agui-56h`. That exact stopped trial lacks a native screenshot, so actual keyboard persistence is unproven; the maintained harness now captures one at the failure boundary. The earlier12/12 visible-on run did not prove that the old keyboard was hidden first and is not counted as12 verified openings.

The maintained harness owns and foregrounds its test tab, waits for `IME_VISIBLE` to clear before a trial, then waits at most five seconds for it to become visible after one native tap. It never repeats that tap. A fixed1800ms check failed on both unchanged baseline and candidate; `mInputShown` can become true before the keyboard window appears. The [AOSP visibility contract](https://android.googlesource.com/platform/frameworks/base/+/refs/heads/android16-release/core/java/android/inputmethodservice/InputMethodService.java) distinguishes these states. Failed reports remain in the evidence bundle; no production cause is inferred from these timing observations.

Native Gboard letter/space entry and deletion also pass in both themes, with browser-driver select-all and undo shortcuts. The extra fixture first used an incorrect hard-coded selection length and an unacknowledged adb chord; those attempts are retained and do not establish an application shortcut defect.

Desktop Chromium editing, composition, morphing, resize and recovery pass in both themes, as do coarse-pointer Chromium typing and composition controls. Portable geometry and actual browser engine tests cover the coordinate boundary separately from OS keyboard behavior.

A subsequent single bounded rerun passed all12 strict hidden-to-visible signal checks after an ordinary boot of the same owned AVD. It did not reproduce `agui-56h`, so the earlier ambiguity remains open. Failure capture now saves the native screen first, then IME service state, window/insets visibility and frames, and DOM focus/viewport with timestamps. [The diagnostic record](../artifacts/android-ime-visibility/manifest.json) includes exact cleanup and primary Android source references. No service/window visibility oracle was substituted without a matching failure sample.

The later [timed observer investigation](../artifacts/android-ime-timing/manifest.json)
uses independent full boots in HTML → FluidUI → FluidUI → HTML order. Each boot
starts from a separate clone of the same preserved private AVD data, loads no RAM
snapshot, and must have no earlier keyboard-show request. Each trial sends exactly
one trusted native tap to the unfocused field at the same screen position. All
four returned visible state within the unchanged five-second polling rule, and
their native screenshots show Gboard:

| Subject | Visible-state command returned | Android show-animation completion |
| --- | ---: | ---: |
| HTML | 854 ms | 1022 ms |
| FluidUI | 1120 ms | 1257 ms |
| FluidUI | 1222 ms | 1363 ms |
| HTML | 4361 ms | 4537 ms |

Command timings bound the observation, while the last column is Android's own
completed ImeTracker entry; neither is a pixel-level first-visible measurement.
The response column starts after the native tap command returns; ImeTracker's
duration starts at Android's show request, so the two clocks have different origins.
The final HTML trial's first full state dump took 3983 ms and returned an earlier
not-visible state. This shows why a late command return cannot be treated as an
atomic observation. The cause of the longer show animation remains unproven;
OS/Chrome/IME startup and observer interference require separate discrimination.
One FluidUI trial may overlap native-build activity, and HTML/FluidUI readiness
occurs at different boot ages. These four samples do not establish an application
latency winner.

This is process-cold acceptance from previously initialized persistent data, not
first-ever Gboard setup or reconstruction of the exact historical failing disk
state. The original timeout, native image and sequential state dumps remain
unchanged; `agui-56h` stays unresolved. No production input fix, settings change,
forced keyboard hide/focus or retry was introduced. All owned emulator, ADB and
HTTP processes exited, and the original AVD data/configuration remained unchanged.
The maintained twelve-trial runner was not rerun in this diagnostic slice.
