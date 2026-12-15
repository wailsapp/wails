# macOS input-method acceptance

The macOS SDK's TextInputSources contract describes one current keyboard input
source. `TISSelectInputSource` replaces that selection; `TISEnableInputSource`
changes the user's available sources. Neither API isolates those changes to one
application. A mode requires its parent input method to be enabled.

[`NSTextInputContext`](https://developer.apple.com/documentation/appkit/nstextinputcontext)
can constrain locales or select a source for an active text context. The SDK's
TSM document override likewise chooses a source when that document activates.
These interfaces do not make an unavailable source privately available, and do
not establish isolation from the current system selection. The acceptance
harness therefore treats source changes as temporary user-session changes.

On the inspected mac-node1, Australian is selected. The persisted source list
contains Australian and CharacterPalette. The installed Simplified Chinese
method `com.apple.inputmethod.SCIM` and Pinyin mode
`com.apple.inputmethod.SCIM.ITABC` are both disabled. Some installed Japanese
modes report enabled even though their parent is disabled; restoring only a
flattened list of selectable sources would lose that distinction.

## Guarded native test

Build `scripts/macos-ime/input_sources.m` with AppKit and Carbon, and
`key_event.m` with AppKit and ApplicationServices, using ARC and a deployment
target supported by the test host. The first helper defaults to read-only JSON
inventory. `--snapshot NEW_PATH` creates a private, exclusive, fsynced plist of
raw enabled/selected sources and both host scopes of HIToolbox preferences.

Build `fluidui/wailsui/cmd/imecheck`, launch it with `-state PRIVATE_JSON`, and
bring only that owned fixture to the foreground. It records committed text,
selection, composition events and the native caret rectangle after rendering.
The controller closes it only after source restoration finishes; it has no automatic timeout.

Run the transaction from a controller already authorized to post keyboard events:

```sh
python3 scripts/macos-ime/with_source.py \
  --helper /absolute/path/input-sources \
  --pid OWNED_FIXTURE_PID \
  --baseline /private/test-directory/unique-baseline.plist -- \
  python3 scripts/macos-ime/native_check.py \
    --state /private/test-directory/state.json \
    --keys /absolute/path/key-event \
    --output /private/test-directory/result.json
```

The transaction refuses to proceed unless the expected app is foreground. It
checks both foreground PID and selected input source while the test runs. The
child sends physical keycodes through the OS input system, checks that preedit
leaves the committed value intact, cancels composition, commits `你好`, then
undoes it. It does not call `insertText` or a browser composition injection API.

Cleanup selects the original source, disables only modes and parents enabled
by this transaction, and restores changed source-related preference keys. It
then verifies every original enabled bit and both preference scopes. macOS can
keep a disabled method's last-used mode flagged enabled until its persisted
source entry is restored, so the final raw-state check follows preference
restoration. Both scopes are validated before either is written. Independent
enabled-source or preference changes are preserved and reported. If the
user changes foreground or selection, the test stops rather than overwriting
that new state; the private baseline and recovery journal remain. A journal
status of `restoration-required` is a failure requiring investigation, never a
successful cleanup. No preferred-language or default-language setting is changed.

## Browser and candidate-window scope

Use an owned Chrome for Testing profile for browser acceptance. Keep the same
source transaction around the owned browser PID and observe actual DOM
composition, committed FluidUI text, cancellation and undo after physical key
input. Candidate-window position requires a separate native screenshot/geometry
observation against the caret; model assertions alone do not prove placement.
Run both themes and retain the original fixture value throughout preedit.

## Current evidence and remaining gap

The helpers compile on mac-node1. Thirteen cleanup/interference tests pass, including
signals during restoration, a child-exit race, and the SDK distinction between
an input source ID and its stored input-mode ID. The runner reads
`kTISPropertyInputModeID`; it does not guess aliases or relax ownership to every
mode in the same bundle.

The [native responder defect](native-edit-commands.md) is fixed: actual
physical-keycode shortcuts and visible Edit-menu actions pass on Metal.
Actual CJK composition remains unverified. On macOS 27.2 build 26B123:

- Pinyin selects SCIM.ITABC in TIS and NSTextInputContext, but FluidUI and a
  separately packaged standard Cocoa text field receive literal `nihao`.
- The standard Cocoa field also receives literal `nihon ` with the Japanese
  Hiragana source selected; its `hasMarkedText` is false and marked length zero.
- PID-directed and HID keycode routes were exercised. Secure event input is
  false during the owned Cocoa test. The input-menu status item says Japanese;
  its conversion-mode submenu had not yet been independently verified.

A later shared test-helper audit found missing explicit modifier releases.
The keyboard helper now requires clean physical/session modifiers and releases
its own Command flag explicitly. Earlier composition trials had no verified modifier baseline. A fresh HID-keycode
Pinyin trial with a packaged Cocoa field now verifies clean combined/session
and physical flags before and after typing, yet still inserts literal `nihao`
without preedit. This narrows the evidence without identifying the cause.

The clean Japanese retry stopped before typing: selecting Hiragana enabled
its Kana palette (`com.apple.50onPaletteIM`), which the strict source transaction
correctly rejected as an unexpected companion change. A scoped rollback restored
only the observed added Japanese parent and palette, then the exact original
preferences. This exception was not added to the reusable runner. No clean
Japanese composition result is claimed; a separate earlier retry also stopped
because the minimal Cocoa fixture had no Edit menu for its setup shortcut.

These observations identify a prerequisite gap shared with a standard control;
they do not establish its cause or prove that physical hardware input fails.
Candidate placement, browser CJK behavior and both-theme acceptance remain open
in `agui-ur6.9.9`. Evidence is in `artifacts/macos-ime-prerequisites`.

All owned trial apps have exited. Selected source and raw enabled flags were
restored. AppKit repopulated three Australian-only source-history keys when the
original window regained focus; the after-exit check caught this. A guarded
comparison confirmed those were the only changes, restored their original
absence, and five fresh checks matched both preference scopes exactly. The
failed check and final recovery are retained separately. Recovery baselines
containing private preferences remain on the test host, outside the repository.

Personal Safari has not been restarted. This Mac's Command Line Tools-only
prerequisite check is separate from the later [actual iOS Safari acceptance](browser-ios.md)
on macbook-node1. Its owned-simulator keyboard and lifecycle checks passed both
themes (`agui-ur6.9.7`); they do not establish macOS CJK composition or candidate
placement.

## Activated-context diagnostic

A later standard Cocoa fixture creates its field in `applicationDidFinishLaunching`
and traces only its own keyboard dispatch. Before and during Pinyin input, its
key window, field editor, active `NSTextInputContext` and context client all match;
`allowedInputSourceLocales` is nil. Five clean HID keycodes still follow
`keyDown` → `interpretKeyEvents` → `insertText`, with no `setMarkedText` call.
This rules out an inactive context or locale restriction in that control. It does
not identify the remaining OS/input-method or synthetic-input cause.

The installed SCIM extension is registered and running. Source selection also
exposed a separate underlying layout identity, `com.apple.keylayout.PinyinKeyboard`,
which the original transaction guard correctly refused as unknown. The public
`TISCopyCurrentKeyboardLayoutInputSource` contract identifies the layout used by
the currently selected method or mode. The helper now captures that identity once
immediately after its owned selection; only that exact value is accepted for the
layout preference. Every later guard rejects layout changes rather than learning
new aliases. Interference tests cover both API identity and preference changes.

The final bounded trace used the Australian underlying layout while SCIM.ITABC
was selected; a prior owned selection returned PinyinKeyboard. Neither observation
by itself proves the method's conversion mode. No source-service restart or
explicit context-activation workaround was applied. The earlier bare-app Cmd+A
setup failure remains separate; the final diagnostic sends text keycodes directly
and does not weaken its marked-text assertion.

`artifacts/macos-ime-context` retains the frozen Cocoa source, synthetic event
trace, failed composition result, earlier guard failure/recovery and final
restoration checks. The owned fixture exited, the original fixture regained focus,
and five fresh after-exit checks matched the earliest source selection, raw enabled
map and both preference scopes. The only after-exit cleanup removed the same three
observed Australian metadata additions described above. `agui-ur6.9.9` stays open.


## Event-source contrast

The public input-status branch identifies **Pinyin – Simplified** and marks it
selected. Pressing that status item through accessibility returned
`AXCannotComplete`; its conversion submenu was unverified in that trial. The retained
capture contains only the input-status branch, not unrelated application menus.

Apple documents combined-session event state for ordinary login-session posting,
and private state for remote-control tools in
[`CGEventSourceStateID`](https://developer.apple.com/documentation/coregraphics/cgeventsourcestateid).
The diagnostic helper now accepts `FLUIDUI_IME_PRIVATE_SOURCE=1` to compare the
latter without changing its default source, keycodes or keyboard type. It does
not use the HID-system state intended for hardware drivers and daemons.

In one guarded Pinyin session on the standard Cocoa field, the combined source
inserted literal `nihao`; the private source then appended literal `nihao`.
Both used keyboard type 198, clean modifiers, the same active context, and the
same frozen Australian underlying layout. Neither produced marked text or a
`setMarkedText` call. The comparison preserves its fixed order and different
initial field contents; it does not establish that synthetic event provenance
is irrelevant in every configuration. It supplies no justification for changing
FluidUI's input handling or claiming successful Mac CJK composition.

`artifacts/macos-ime-source-contrast` records the dispatch trace, bounded checker,
status-menu result and restoration checks. The transaction restored automatically;
after the owned app exited, the same three Australian-only metadata additions
were removed under exact-state guards. Five fresh checks matched the earliest
selected source, raw enabled map and both preference scopes. Private baselines
remain on the host. No input-method service, personal browser or language default
was changed. `agui-ur6.9.9` remains open. Repeating the same synthetic input variants would not settle the distinction
from physical hardware input. A later menu-only control is recorded below.


## Native input-menu observation

A guarded native click subsequently opened the actual Pinyin status menu. Its
checked **Pinyin – Simplified** entry showed the 拼 icon; Australian was unchecked.
The Chinese/Simplified branch exposed conversion commands including **Convert
Text to Full Width**, **Show Substitution Candidates**, and **Enter Stroke Sequence**.
No separate English/ASCII-mode switch appeared. **Use Halfwidth Punctuation**
was present; Apple documents that setting as punctuation width, not a
Chinese/English mode switch. See [Apple’s input-source settings](https://support.apple.com/guide/chinese-input-method/change-chinese-and-cantonese-settings-cim21aa5fa50/104/mac/27).

The helper required the exact selected source, clean modifiers including Caps
Lock, a fresh focused-app/window identity, and an AX hit test matching that status
item before clicking. A first attempt stopped before action; the instrumented
retry observed a transient unavailable focused application, then waited for the
exact owned Cocoa PID without weakening the guard. Only the input-status branch
and its new popup were captured. No menu option, mode or text action was invoked.

The existing source transaction restored automatically. After the owned Cocoa
app exited, five fresh checks matched the new pre-launch baseline’s selection,
raw enabled map and both preference scopes, and the original fixture regained
focus. The new baseline preserved any-host preference differences already present
before this investigation; it did not overwrite them with an older snapshot.
Private preference backups remain only on the host.

[Menu evidence and helpers](../artifacts/macos-ime-mode-menu/manifest.json) resolve
the previously unobserved menu state. They do not establish conversion-backend
health or explain the earlier literal `nihao`. No mode change was justified, so
no identical typing retry was performed. Actual native/browser CJK composition
and candidate placement remain open under `agui-ur6.9.9`.
