# Wails Enhancement Proposal (WEP)

## Open a file chooser when a dialog accepts files and directories

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: Julian Storer  
**Created**: 2026-12-20  
**Discussion**: [#6355](https://github.com/wailsapp/wails/issues/6355) (the report), [#4793](https://github.com/wailsapp/wails/pull/4793) (documented folder pattern), [#6264](https://github.com/wailsapp/wails/pull/6264) (Windows multiple folder selection)  
**Implementor**: Julian Storer  
**Target**: Wails v3

## Summary

When an `OpenFile` dialog accepts both files and directories, Linux and Windows
open a file chooser, in which folders stay navigable. They open a folder
chooser only when directories are all the dialog accepts
(`canChooseDirectories && !canChooseFiles`). This is the rule Android and iOS
already use. macOS is unchanged.

## Motivation

`OpenFileDialogStruct` carries `canChooseFiles` and `canChooseDirectories` as
independent flags, and `newOpenFileDialog` defaults `canChooseFiles` to `true`.
So `OpenFile().CanChooseDirectories(true)` describes a dialog for files *or*
directories.

The Linux and Windows backends read only `canChooseDirectories`. When it is
`true` they open a folder chooser (`GTK_FILE_CHOOSER_ACTION_SELECT_FOLDER`, and
`cfd.NewSelectFolderDialog`), whatever `canChooseFiles` says. A user cannot pick
a file: GTK greys files out, and Windows does not list them. The "Open
File/Directory" items in `v3/examples/dialogs` show it on both platforms.

GTK and the Windows common item dialog have one mode or the other, so a dialog
that accepts both must pick one. Today directories win, and the one thing the
caller certainly allowed, a file, cannot be chosen.

## Detailed Design

The rule: **a dialog opens in folder mode only when it accepts directories and
not files.** Otherwise it opens as a file chooser.

- Add one unexported predicate to `OpenFileDialogStruct`:

  ```go
  func (d *OpenFileDialogStruct) selectsDirectoriesOnly() bool {
      return d.canChooseDirectories && !d.canChooseFiles
  }
  ```

- Linux (GTK3 and GTK4) uses it to choose between
  `GTK_FILE_CHOOSER_ACTION_SELECT_FOLDER` and `GTK_FILE_CHOOSER_ACTION_OPEN`.
- Windows passes it to `openDialogKindFor` in place of `canChooseDirectories`.
  Multiple selection still applies to folders when the dialog is folder-only
  (#6264), and to files otherwise.
- Android and iOS replace their inline copies of the same expression with the
  predicate. Their behaviour does not change.

No public API is added or removed.

## Non-Goals

- A chooser that returns files and folders together on Linux or Windows. Neither
  native dialog offers one. In the file chooser, folders can be opened but not
  returned.
- Any change to macOS, where `NSOpenPanel` takes both flags and already offers
  both.
- Any change to the `OpenFileDialogOptions` defaults.

## Platform Considerations

| Platform | Files and directories | Directories only |
|---|---|---|
| macOS | Unchanged: `NSOpenPanel` offers both | Unchanged |
| Linux (GTK3, GTK4) | **Changes**: file chooser (was folder chooser) | Unchanged: folder chooser |
| Windows | **Changes**: file dialog (was folder dialog) | Unchanged: folder dialog, multiple selection supported |
| Android | Unchanged (already this rule) | Unchanged |
| iOS | Unchanged (already this rule) | Unchanged |

## Pros/Cons

**Pros**

- `OpenFile().CanChooseDirectories(true)` can select files on every platform,
  as its flags say.
- Linux and Windows match the mobile backends exactly and macOS as closely as
  their dialogs allow.
- One predicate replaces three separate readings of the flags.

**Cons**

- Code that relies on `CanChooseDirectories(true)` alone to get a folder chooser
  on Linux or Windows gets a file chooser instead, and needs one extra call.

## Alternatives Considered

- **Keep "directories win" and document it.** This needs no code change, but it
  leaves a dialog that cannot return the files its flags allow, and keeps Linux
  and Windows different from the other three platforms.
- **Make `CanChooseDirectories(true)` clear `canChooseFiles`.** This hides the
  problem, breaks the macOS dialog that offers both, and makes the builder
  depend on the order of its calls.

## Backwards Compatibility

The change affects only Go builder callers that use `CanChooseDirectories(true)`
without `CanChooseFiles(false)` and expect a folder chooser on Linux or Windows.
The migration is one call:

```go
path, err := app.Dialog.OpenFile().
    CanChooseDirectories(true).
    CanChooseFiles(false).
    PromptForSingleSelection()
```

This is already the documented folder pattern (#4793). Every folder example in
the docs and in `v3/examples` uses it, and is unaffected. Multiple folder
selection on Windows (#6264) works as before with this pattern.

Callers that pass `OpenFileDialogOptions`, including the JS runtime, are
unaffected when they set only `CanChooseDirectories`: `SetOptions` leaves
`CanChooseFiles` false in that case, so the dialog is folder-only already.

The implementation adds a changelog entry that names the migration.

## Security and Privacy

None. The dialog still returns only paths the user picks.

## Test Plan

- A table test of `selectsDirectoriesOnly` over the four combinations of the two
  flags.
- The existing `openDialogKindFor` test, updated so that it covers the
  files-and-directories case with and without multiple selection.
- Manual check of `v3/examples/dialogs` on Windows, GTK3 and GTK4: "Open
  File/Directory" can select a file, and the "Open Directory" items still open
  folder choosers.

## Reference Implementation

A fix with tests is ready: it adds the predicate and uses it in all five
backends (7 files, about 70 lines). It has been in use in a downstream
application since September 2026. It will be opened as a PR once this WEP is
accepted.

## Maintenance Plan

The rule lives in one predicate that every backend calls. A new backend uses the
same predicate, so the platforms cannot drift apart again.

## Conclusion

A dialog that accepts files should be able to return one. With this rule,
`canChooseFiles` and `canChooseDirectories` mean the same thing on every
platform. The only cost is one documented call for code that wants a folder
chooser, and the documented folder pattern already makes that call.
