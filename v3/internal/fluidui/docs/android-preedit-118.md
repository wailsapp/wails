# Android preedit cursor investigation (#118)

[Issue #118](https://github.com/taliesin-ai/aurora/issues/118) remains unresolved.
Inline preedit can reorder while using native Trime in FluidUI, with the wrong
candidate. These diagnostic controls establish neither a product fix nor a cause.
The [earlier native matrix](browser-trime-current-117.md) retains its successful
cases and failures; a passing diagnostic does not complete that acceptance.

## Covered source writes

The traced build uses source `c5a87ba339`, with twelve instrumented owned source
groups covering value, selection, focus, deferred positioning and the six-write
caret geometry function. During the captured corrupted append, only geometry
groups execute; no covered owned value/selection/focus setter executes while
composing. This excludes those captured setters as an intervening writer, not
Chromium, Android, the IME or an uninstrumented path. Initial static textarea
creation was outside the write trace.

The original assertion process exited zero despite corruption retained in its
event stream; the enclosing probe classified acceptance as unresolved. An earlier
ChromeHome blur-coordinate attempt navigated away and provides no FluidUI code
coverage. Both remain in the raw receipts.

## Geometry controls and timing

Each fixed light-theme sequence paired plain HTML with FluidUI, retained the
original five native touches, and cancelled all eight compositions successfully.

| Diagnostic | Recorded outcome | Interpretation |
| --- | --- | --- |
| A–B–B–A: B freezes composing CSS geometry | Final aligned HTML 4/4 correct; first A FluidUI corrupt, second A and both B correct | Inconclusive: the declared two-failing-A/two-correct-B separator was absent |
| A–C–C–A: C stabilises layout and translates the host | A/HTML correct; original C candidate verdicts failed, later aligned preedit/DOM correct | Inconclusive: candidate images/content were not timing-coherent; the separator was absent and geometry invariants passed |

Immediate snapshots sometimes preceded the final native `o` update. The freeze
summary therefore uses the last trusted preedit/input before native cancellation,
aligned through each document's captured `timeOrigin`; host receipt clocks are
not used to order browser events. Raw early snapshots are retained unchanged.
For C, the original failed candidate verdicts remain preserved. Their images
and later aligned trusted preedit/DOM are not timing-coherent; this does not
establish a coherent terminal candidate defect or explain the earlier verdicts.

C kept its actual box/font stable, tracked the requested origin with zero
measured CSS-pixel error, and cleared translation after cancellation. Requested
width alternated 1↔2 CSS pixels while actual CSS width stayed 2; the stabilised
border box was about 7.52×20.52 CSS pixels,
with client size 6×19 and offset size 8×21. Native horizontal scrolling reached
about 203 CSS pixels without an owned scroll write. Origin tracking is not full
candidate-placement acceptance, and does not prove that geometry caused a cursor
move. Pre-launch plan files still say C was unrun; completed run/geometry JSON
and cleanup receipts are authoritative.

## Provider hypothesis and upstream review

The pinned [Trime selection callback](https://github.com/osfans/trime/blob/b5cad1a49095a3652e9188982de400ca3a653f37/app/src/main/java/com/osfans/trime/ime/core/TrimeInputMethodService.kt#L430-L475)
can queue a Rime cursor move when a collapsed native selection inside composition
differs from the current preedit length. A generation check rejects superseded
jobs. Delayed selection relative to newer preedit is a plausible mechanism;
the actual Android callback arguments and causal route have not been captured.
Cursor-anchor positioning is a separate callback, so a DOM rectangle change
alone does not establish a selection callback or cursor move.

U+2038 `‸` is provider preedit text from the pinned
[librime caret path](https://github.com/rime/librime/blob/56737cd29a4d393a104a2098ece3697aa2810465/src/rime/context.cc#L38-L45),
not FluidUI's painted caret. Raw spacing, markers and selection offsets remain in the evidence.
The recorded upstream review found Trime 3.3.13 was the latest stable release;
develop `57feda7007` was five commits ahead, with the four reviewed cursor/inline
files byte-identical to the pinned release. No provider upgrade was performed.

PID-scoped read-only logcat retained the same provider process and changed no
settings or log buffer. It captured no cursor-update DEBUG messages. The reviewed
[release logger](https://github.com/osfans/trime/blob/b5cad1a49095a3652e9188982de400ca3a653f37/app/src/main/java/com/osfans/trime/TrimeApplication.kt#L136-L169)
filters below INFO; absent DEBUG output does not show that the callback did not
run. The provider hypothesis remains unproved.

## Plain HTML hidden-host control

Six light-theme native trials ran static, constant-RAF, sequence, sequence, constant-RAF,
static, without Go/WASM. The four static/constant observations qualified and were
correct. Both sequence trials applied 1/7 groups before prefix supersession
invalidated replay; they are not clean negatives. All six retained correct raw,
intermediate and terminal preedit, coherent native `你好` candidate images, and
native Escape restoration. No corruption without Go was observed; no attribution
or product fix follows from this bounded sequence.

The explicit 1→16 initialisation and JavaScript RAF do not reproduce the original
keyboard-visible End/Go notification timing. Composition-start scrollLeft was
139.81 CSS pixels in the new static controls versus 7.62 in FluidUI A, despite
selection16; this limits equivalence and does not prove a scrolling cause.
Terminal native input/microtask/RAF
acknowledgement preceded one bracketed screenshot; no expected-value polling or
resampling was used. Pretyping EditorInfo probe output was not retained, so native
input-connection equivalence is not claimed. An erroneous raw boolean
`noGoUnnecessaryPositiveObserved=true` is corrected by a separate hashed note to
`goUnnecessaryCorruptionObserved=false`; original receipts remain unchanged.

## Controlled End initialisation history

Four static-composition HTML trials ran Early → Late → Late → Early. Both arms
received trusted CDP End after native keyboard visibility, observed
`defaultPrevented=true`, conditionally set selection 16 and issued two identical
ordered geometry groups before composition. Early had already published 16 on its
first RAF; Late changed 1→16 after End. The original Go trace positively observed
its setter, but its End prevention was source-derived rather than logged. This
shared End stage augments Early relative to the preceding six-trial fixture.

All four observations qualified: raw/intermediate/final preedit, bracketed native
`你好` candidates and native Escape restoration were correct. Both Late trials
matched FluidUI's composition-start/first-`n` scrollLeft of 7.619 CSS pixels,
versus 139.810 in Early; `ni` reached 157.714 in all four. Matching this history
alone was insufficient to reproduce corruption with static composition geometry.
The original Go trace still differs in composition-time geometry and scheduling;
RAF does not reproduce its dispatch latency or internal session transitions.
No corruption without Go was observed. Cause, product fix and current-main
acceptance remain unproved.
The failed assumed provider launcher was corrected before the native trials and
remains in the setup receipt; all owned handles/ports were subsequently closed.

## EditContext lifecycle feasibility

Actual Chrome 133.0.6943.137 exposed the EditContext constructor, element property
and six required methods. Before provider setup, an unfocused detached-canvas
probe retained `a😀b` with collapsed UTF16 selection 3 through attachment.
Four fixed offline Trime 3.3.13 trials passed: HTML cancel → EC cancel → EC commit
→ HTML commit, using twenty native letter taps, two Escapes and two native
`你好` candidate commits. Every checked intermediate, candidate bracket and final
text/caret agreed. EC reconstructed text and selection from UTF16 `textupdate`
ranges; `compositionend` never copied native state back into that model.

The EC preedit replacements were `[16,16)` → `n‸` (caret 18), `[16,18)` → `ni‸`
(19), `[16,19)` → `ni h‸` (21), `[16,21)` → `ni ha‸` (22), and `[16,22)` →
`ni hao‸` (23). Each was followed by format and character-bounds updates; all ten
character-bounds requests were answered. Cancellation then replaced `[16,23)`
with empty text/caret 16; commit replaced it with `你好`/caret 18. Each terminal
text update preceded format clearing and `compositionend`. HTML end events
recorded `isTrusted:false`, EC ends `true`; these flags are observations, not a
claim that native input was synthesised by the fixture. Exact ranges, flags and
event order remain in the hashed reports.

This establishes lifecycle feasibility for one light, monospace browser control,
including BMP Chinese commit/cancel. The supplementary-character constructor
probe is not supplementary-character IME acceptance. Simple scalar boxes and a
bottom candidate strip do not establish shaping, zoom/transforms or full
candidate placement. Accessibility, clipboard, app history/selected replacement,
focus handoff, other providers/browsers and current FluidUI remain unverified.
No FluidUI adapter was tested; no #118 cause, fix or acceptance follows, and none
of the earlier gates or verdicts changes. Provider/offline/API provenance and
owned teardown receipts remain outside the repository with the raw files.
Optional transport implementation is tracked in [#119](https://github.com/taliesin-ai/aurora/issues/119).

## Acceptance and retained evidence

Full native acceptance still requires reliable append preedit/candidates,
commit/cancel, selected-range cancellation, Undo/Redo, both inline settings and
themes in the existing native matrix. These focused controls do not complete
that gate or candidate-placement acceptance. Existing assertions and native input
pacing remain unchanged; no diagnostic overlay has been adopted as a product fix.

Completed runs record owned emulator exit, server/ADB termination and unchanged
source-AVD configuration/statistics. The HTML cleanup independently verifies all
five private ports closed; prior trace cleanup also records closed owned ports. Heavy traces, screenshots, provider sources, APKs,
dictionaries and diagnostic WASM stay outside the repository.
The [bounded manifest](../artifacts/android-preedit-118/manifest.json) identifies
the source bundles, outcome summaries, raw-cache hashes and cleanup receipts.
Issue #118 and the full native acceptance gate remain open.
