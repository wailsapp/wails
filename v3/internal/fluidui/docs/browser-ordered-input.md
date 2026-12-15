# Ordered browser editing

Browser key edges and native textarea edits now share one ordered publication
stream. This fixes two reproduced failures: rapid Select All followed by typing
could append to the previous value, and Down followed by Enter in one update
could run in reverse order and reopen a combobox.

The browser adapter opts in; desktop hosts retain their native composition and
keyboard polling paths. The stream does not add an application-facing widget API.

## Ownership and ordering

A publication lock assigns each key or native text state its sequence, enqueues
its native payload, and publishes the completed watermark together. Each Update
consumes only that captured watermark. Events arriving while a clipboard or
application callback yields remain in the next batch. No application callback
runs while the publication or native-state queue lock is held.

The completed batch is consumed before pointer callbacks can change its editor's
focus. Browser touch events are captured before those keyboard callbacks, so a
touch arriving during a yielding callback cannot overtake deferred text. This
preserves the native editor's exact ownership; it does not add a chronological
mouse-event stream or retarget old IME states to a clicked field.

Editor commands run through the renderer's existing selection, navigation,
clipboard and undo handlers. They do not substitute the hidden textarea's
wrapping or cursor geometry. Held navigation/deletion keys repeat; held shortcut
keys do not repeat commands. Key releases retain their original order and modifier
state. Composition-owned keydown stays with the native session. Virtual
Backspace also keeps its existing native `deleteContentBackward` path; intercepting
it and rewriting the hidden textarea interrupted WebKit editing during a burst.
The native branch suppresses duplicate raw keydown when it owns the deletion.

An ordered focus command can hand off positively identified, trusted physical
insertion to the next editor's exact current editing session. Old native
composition/reconversion states keep their original Target and are discarded
when it becomes invalid. The adapter never relabels those states as edits for the
new editor. Raw value changes, same-ID replacement, UI replacement and custom
callback focus changes invalidate the handoff.

Relative native replacements must match their captured context and valid UTF-8
boundaries. The adapter rejects stale edits rather than guessing a range. Native
command and commit baselines stay owned through callbacks, including asynchronous
clipboard completion, so queued DOM input cannot fall into the legacy whole-value
path. Cleanup is conditional on the original session, scope and registration;
callbacks that install a populated successor do not lose it.

## Cancellation

The queue is bounded to 4,096 publications, counting native-only text states as
well as key edges. Overflow cancels the complete batch. Blur, page hide and hidden
document state also revoke it. The host cancels the old native owner before
acknowledging the exact cancellation epoch; unrelated or stale registrations
cannot acknowledge it. A callback that closes the Game or revokes the epoch stops
further events from that batch, including queued key releases.

Unfocused ordinary keys are dropped and cannot replay on focus return. The
existing narrow touch editing lease can continue native editing, but cannot
execute dropped keyboard commands. Its trusted gesture generation and non-touch
epoch remain distinct from stream chronology. Pending commands also prevent
synchronous touch activation from stealing an active editing transaction.

## Regression checks

Run `python scripts/browser-ordered-input-tests.py --output <directory>` with
`PLAYWRIGHT_MODULE` and `CHROME_BIN` set as described in [browser setup](browser.md).
The runner adds its fixture through a Go overlay; production contains no test
hooks. It preserves the existing startup and full-smoke action sequences.

The final Chromium fixture passes 15 editing cases, seven focus/IME handoff cases,
three held/repeated-key cases, four cancellation/overflow cases, a coarse-pointer
single-deletion/continued-typing/two-Undo case, eight mouse/touch focus-boundary
cases at normal and throttled execution speeds, one explicitly
yielding clipboard case, six compact-picker cases, four immediate startup cases
and full smoke in both themes. The clipboard control preserves a deterministic
before-fix failure (`FluidUI workspaceX`) and after-fix result (`X`). Its deliberate
callback pause is a causal control, not a replacement for the unpaced tests.

The touch activation suite separately passes 61 controls. Native fallback and
rich-editing regressions pass on Linux llvmpipe, Windows test-policy Basic Render
Driver and macOS Apple M2 Pro Metal, with 240 retained/full rich-text frames per
platform. The final native Cocoa range probe also passes UTF-16 insertion, marked
selection, commit/undo and blur via explicit platform calls; it is not a physical
OS-IME test. Engine session tests cover a rejected callback installing a populated
successor with either the same or a replacement stream registration.

Actual iOS keyboard checks pass both themes, including the unchanged 24-edit
burst, single-character partial deletion, rotation, graphics recovery and edge
alignment. The earlier failed iOS candidate is preserved separately from the
passing narrow virtual-Backspace control and final maintained build.

The final pointer scheduling build also passes actual Safari and Firefox editing,
single deletion, continued typing, two Undo steps, arrow navigation, shared-control
movement, resize and two graphics recoveries in each theme. Safari uses the owned
native-input route; its separate WebDriver timeout remains documented. Android
Chrome and native Gboard pass single deletion, continued typing and two Undo steps
in both themes after warming the IME with an independent HTML control. The earlier
cold keyboard-opening timeout remains open as `agui-56h`.

The three desktop native fallback and retained-frame matrices precede the pointer
scheduling follow-up. Current Linux editing unit checks and all 61 browser touch
controls pass separately. The manifest distinguishes these builds rather than
claiming the earlier native binaries contain the final browser scheduling change.

Reports, source/binary hashes and the preserved clipboard failure are in
[`artifacts/browser-ordered-input`](../artifacts/browser-ordered-input/).
These are correctness results, not input-latency or rendering-speed measurements.
