# Wails Enhancement Proposal (WEP)

## Hide a window when the user clicks outside the application

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: @Lui22  
**Created**: 2026-12-21  
**Discussion**: none  
**Implementor**: @Lui22  
**Target**: Wails v3

## Summary

Add `WebviewWindowOptions.HideOnClickOutside bool`. While the window is visible, a mouse button press in
another application hides it. This is similar to macOS `NSPopover`
[`.transient`](https://developer.apple.com/documentation/appkit/nspopover/behavior-swift.enum/transient), and it
is what tray popup windows usually need.

## Motivation

Tray popups need to dismiss themselves. `HideOnFocusLost` hides on focus loss, but losing focus does not mean the
user is done with the popup. Keyboard-invoked utilities take focus without the user leaving it. For example: open
the tray popup, press a clipboard manager hotkey, pick an entry with the keyboard, paste it into the popup. With
`HideOnFocusLost` the popup is gone before the paste.

## Detailed Design

```go
window := app.Window.NewWithOptions(application.WebviewWindowOptions{
    Hidden:             true,
    HideOnClickOutside: true,
})
tray.AttachWindow(window)
```

- **Trigger**: a mouse button press delivered to another application: the desktop, the menu bar or taskbar,
  other apps' windows.
- **Not a trigger**: clicks on the application's own windows and tray icon (except on Linux X11, see Platform
  Considerations), scrolling, keyboard input, focus changes.
- **Action**: `window.Hide()`, like `HideOnFocusLost` and `HideOnEscape`. If combined with `HideOnFocusLost`,
  either event hides the window.
- **Lifetime**: clicks are observed only while a window with the option is visible.

A click on the tray icon toggles the popup once. On Linux X11 the press already hides the popup, so a tray click
shortly after such a hide is ignored, and a press held longer than that re-opens it.

### Open questions

- Should a click on another window of the same application hide the popup, as `NSPopover` does? Proposed: no,
  because a popup often opens a dialog or settings window that should not dismiss it.
- On Wayland, no-op or fall back to `HideOnFocusLost`? Proposed: no-op, so the app decides.

## Non-Goals

- A general global mouse event API.
- Changes to `HideOnFocusLost`.

## Platform Considerations

| Platform      | Mechanism                             | Notes                                                                 |
|---------------|---------------------------------------|-----------------------------------------------------------------------|
| macOS         | `NSEvent` global monitor (public API) | Does not see the app's own events, including its tray icon.           |
| Windows       | `WH_MOUSE_LL` hook                    | Presses inside the tray icon rectangle are ignored.                   |
| Linux X11     | XInput2 raw button events             | The panel draws the tray icon and menu, so clicks on them count as outside and hide the popup; a tray click shortly after that hide is ignored. Links `xi` (already pulled in by GTK) and adds an `x11-xcb` build dependency. |
| Linux Wayland | none                                  | A client cannot observe other clients' input. No-op.                  |

## Pros/Cons

### Pros

- The dismiss behaviour users expect from popups.
- Utilities that take focus no longer close the popup.

### Cons

- Three platform backends to maintain, one of them a system-wide mouse hook on Windows.
- A new `x11-xcb` build dependency on Linux.
- No Wayland support.

## Alternatives Considered

- **`HideOnFocusLost`**: breaks the flow in Motivation.
- **A transparent full-screen window that catches clicks**: swallows the first click meant for another app.
- **Doing it in each app**: needs cgo or raw Win32 in every app, and cannot fix the tray double toggle.

## Backwards Compatibility

None. The option defaults to false.

## Security and Privacy

While a window with the option is visible, mouse presses are observed system-wide. Only the press position is
used, events are not stored or modified, the keyboard is not observed, and no permission or privilege is
needed.

## Test Plan

Extend the manual test `v3/test/manual/systray/hide-options` with outside clicks, inside clicks, tray icon clicks
and a focus-stealing utility, on macOS, Windows, Linux X11 and Wayland. Add unit tests that a tray click shortly
after an outside-click hide is ignored, and that a long press re-opens the popup.

## Reference Implementation

An application-side macOS prototype with the same `NSEvent` monitor is used in the tray app that motivated this
proposal. It is not public; the Wails implementation PR will be linked here.

## Maintenance Plan

The author will implement and maintain the backends, the manual test and the docs.

## Conclusion

An opt-in option for the dismiss behaviour users expect from tray popups.
