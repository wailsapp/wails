# Native IME range metadata

The hosted macOS text client reports an active insertion range and marked-text
selection in UTF-16 units. These offsets describe the Composer's virtual
document: its `Before` and `After` strings surround an insertion point, with the
application's original selection excluded. The existing composition session
still owns replacement of that original selection and its undo entry.

The optional host callback `SetTextInputSelection(offsetUTF16, active)` carries
only range metadata. It sends no additional application text. Inactive sessions
return `NSNotFound`; marked selections are clamped to the preedit's UTF-16
length. Cancellation restores the session insertion point. Commit advances it
until the session ends or a replacement session publishes its new position.

The bridge binds cleanup to the original host and event channel. Ending an old
session cannot clear a newer one. Repeated `Start` calls on an open channel
update caret geometry without resetting preedit. Reset, focus loss and host
shutdown clear the native range state. Hosts without this optional callback
retain their existing behavior.

## Verify

On an active
macOS desktop run from `fluidui/wailsui`:

```sh
go run ./cmd/imecontextcheck
```

The bounded check owns its window. It verifies an emoji-containing prefix,
native marked selection, unchanged committed value during preedit, replacement,
undo and inactive ranges after blur. It prints its result before macOS
termination; a failure exits nonzero. Portable range tests cover bounds,
overflow, cancellation and session reset. Engine tests cover channel and host
ownership on Linux, macOS and Windows.

This check calls `NSTextInputClient` methods explicitly. It verifies the
toolkit/host protocol, not operating-system keyboard composition or candidate
windows. Actual keyboard acceptance and the current test-host limitations are
recorded in [macOS IME verification](browser-macos-ime.md).

On mac-node1 (M2 Pro, Metal), the production check exited zero with its PASS
marker. The same check built with a Go overlay replacing
`SetTextInputSelection` with a no-op exited one with its FAIL marker. This
negative control confirms that missing native range publication is detected.
