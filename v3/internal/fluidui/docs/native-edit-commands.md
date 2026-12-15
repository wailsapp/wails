# Native editing commands

GPU controls participate in the macOS responder chain for Select All, Undo,
Redo, Cut, Copy and Paste. The host publishes an immutable availability snapshot
from the focused control, then queues native actions for the next UI update.
Execution uses the same keyboard handlers and undo history as ordinary input.

A queued command retains the UI, widget and registration identity. Removal and
reinsertion (even reusing the same widget pointer), focus transfer, hidden or
disabled controls, and changed capabilities invalidate old actions. Validation
happens before confirming an existing composition. Clipboard errors preserve
the existing keyboard error policy and do not close the window.

Custom controls can provide `Widget.EditCommands`, a read-only availability
callback run on the UI goroutine, and handle the corresponding existing keyboard
shortcuts. Native callbacks never call that function directly. Built-in text,
rich-text and selectable Markdown controls advertise their capabilities;
protected text suppresses Copy/Cut and read-only rich text suppresses mutations.

Actual mac-node1 acceptance on Apple M2 Pro / Metal passed physical-keycode
Cmd+A, replacement by one physical letter, Cmd+Z, and visible Edit-menu
Redo, Select All and Undo. Evidence is in `artifacts/macos-edit-commands`.
An earlier harness incorrectly expected one undo to remove five independent
keystrokes; it correctly removed only the last letter. That failed expectation
is retained separately and does not support an undo-coalescing claim.

The route is installed only on the GPU content view. Ordinary WKWebView
responders and application keybindings keep their existing dispatch path.
