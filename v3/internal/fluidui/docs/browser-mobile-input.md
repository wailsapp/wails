# Mobile browser input

The browser editor commits ordinary software-keyboard edits as they arrive.
An input event with `isComposing: true` remains provisional until composition
ends. Pointer type does not decide whether text is committed: treating every
touchscreen edit as a composition caused Android typing to disappear on blur.
Later corrections can still replace surrounding text through the editor's
replacement-range input path.

## Regression check

Build and serve the browser demo, then run from `fluidui/`:

```sh
CHROME_BIN=/usr/bin/google-chrome node scripts/browser-mobile-input.mjs
```

Use `FLUIDUI_WEB_URL` for a server other than `http://127.0.0.1:8840/` and
`PLAYWRIGHT_MODULE` for an existing Playwright installation. This suite exercises
Chromium's coarse-pointer path in both themes: touch focus, ordinary text commit,
blur retention, replacement text, provisional composition and commit, and undo. It uses
software WebGL and emulated touch; it does not establish OS keyboard behavior.
Results are written to `artifacts/browser-mobile-input/report.json`.

## Actual Android acceptance

On 2026-11-01, a fresh Android 16/API 36 Pixel 7 emulator ran Chrome
133.0.6943.137 with Gboard. Both light and dark cases passed:

- Touching the field opened the actual software keyboard.
- Tapping Gboard keys inserted `hi ` into the committed application value.
- Gboard backspace deleted one character; the editor's Ctrl+Z command restored it.
- Moving focus away preserved the edited text.
- The compact section picker accepted a Gboard search and touch selection of the
  Map section. Portrait/landscape rotation retained the changed map zoom.

Keyboard visibility and native input events were recorded independently of the
application model. Typing/deletion used Android touchscreen events; select-all
and undo used browser keyboard shortcuts. No clipboard was involved. The test
device used isolated AVD/user-data directories and host OpenGL after the installed
emulator's bundled SwiftShader crashed before Android finished booting.

The original build reproduced lost edits; the fixed build passed both the real
keyboard check and the separate coarse-pointer regression. These are input
correctness results, not device-performance measurements. Actual Android CJK
candidates and both Gboard inline modes now have [current native acceptance](browser-android-current.md),
alongside cold opening and graphics recovery. Physical-device behavior and other
browser versions need separate checks; see [iOS verification](browser-ios.md) for iOS.
