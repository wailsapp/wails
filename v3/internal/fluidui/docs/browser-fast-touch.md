# Short taps and mobile editor focus

The browser host keeps an ordered, bounded queue of touch edges. A complete tap
can begin and end between animation frames; polling only the current contacts
loses that tap. The shared `Game` input adapter now drains the queued down/move/up
sequence, including the final release position. Other hosts retain their polling
path. Consecutive moves can coalesce without erasing turns or reversals;
multitouch, cancellation, focus loss and queue overflow cancel the current gesture.

Editor focus has a separate constraint. Mobile browsers may require a user event
to open their keyboard. Chromium Android exposes the VirtualKeyboard API and
retains transient activation briefly after a trusted tap. The hidden editor can
use that capability when the queued tap reaches the next frame. Browsers without
that capability keep the synchronous event-based fallback. Actual iOS keyboard
behavior is verified separately through native XCTest; see
[iOS verification](browser-ios.md) for its evidence and remaining limitations.

## Reproduce on an owned Android test device

Serve the current browser build, enable Chrome remote debugging on the test device,
and forward its debugging socket. For the existing emulator on port5580:

```sh
adb -s emulator-5580 forward tcp:9226 localabstract:chrome_devtools_remote
adb -s emulator-5580 reverse tcp:8852 tcp:8852
PLAYWRIGHT_MODULE=/absolute/path/to/playwright/index.mjs \
  FLUIDUI_WEB_URL=http://127.0.0.1:8852/ \
  node scripts/browser-android-tap.mjs
```

`ANDROID_SERIAL`, `ANDROID_CDP_URL` and `FLUIDUI_TAP_OUTPUT` override the defaults.
Chrome must be running. The script creates and foregrounds its own tab, issues
one native `adb input tap` per trial and observes twelve trials across light and
dark themes. It checks trusted event coordinates, FluidUI focus, DOM editor focus
and the actual Android keyboard, requiring a hidden-to-visible OS acknowledgment.
It does not prolong contact, retry failed taps,
call focus itself or grant debugger user activation. Reports are saved even when
an assertion fails, and the owned tab is closed. Run it only on a test device
because it changes foreground focus and opens the keyboard.

Each full `dumpsys input_method` observation records command start/end wall
timestamps, monotonic duration and output byte count, alongside the existing
elapsed time and visibility fields. Capture commands and the native tap have
their own timing boundaries. A dump is not an atomic snapshot: its fields can be
read before the command finishes. Do not treat its return time as the instant
Android changed keyboard visibility.

The existing 5000 ms polling rule is unchanged, including checking a returned
state before the next loop deadline check. `returnedWithinDeadline` distinguishes
a response received by that deadline from a slow command that returned afterward;
the latter is not evidence of visibility within five seconds. Set
`FLUIDUI_IME_POST_FAILURE_MS=5000` to add a bounded attribution-only observation
after the original failure capture. Values from zero to 10000 are accepted;
zero is the default. A later matching result remains separate and cannot turn
the original failed keyboard assertion into a pass. This does not force focus,
hide the keyboard, repeat the tap or change Android settings.
The configured value is a polling budget; an individual `adb` command retains
its existing 20-second timeout and can finish after the polling deadline.

For a single first-opening diagnostic, `scripts/browser-android-cold-ime.mjs`
compares the FluidUI field with the ordinary textarea in
`scripts/android-ime-control.html`. It requires an explicit emulator serial,
expected AVD name and boot ID, owned loopback URL/output/CDP endpoint and subject
(`html` or `fluidui`); there are no default device targets. It refuses a prior
keyboard show request in the current boot. The caller must supply independent
cold boots from the same private data baseline and reverse subject order; calling
both subjects within one boot would warm Gboard for the second. Record boot age,
source/bundle hashes and exact cleanup separately. This probe retains the original
5000 ms result even when its extra failure observation subsequently sees Gboard.

On Android16 / Chrome133 / Gboard, the baseline lost five of six short taps in the
lightweight native event trace. Preserving edges alone focused FluidUI but left the
keyboard closed in four completed trials. The combined change passed twelve of
twelve native taps with the earlier visible-on check. The later stricter
hidden-to-visible check confirms eight openings before an OS visibility
precondition fails; see [keyboard verification](browser-keyboard-viewport.md) and
`agui-56h` for the preserved ambiguity. A separate trusted-event timer experiment demonstrated actual
keyboard opening after the event, with debugger activation disabled throughout.

The coarse-pointer regression in `scripts/browser-mobile-input.mjs` also runs
without an artificial contact delay. It covers typing, replacement text,
composition and undo; it is browser emulation, separate from the native Android
keyboard checks. Unit tests cover release outside the control, drag release
coordinates, out-and-back scrolling, multitouch, cancellation and queue overflow.
