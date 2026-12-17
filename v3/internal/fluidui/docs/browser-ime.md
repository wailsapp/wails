# Actual operating-system IME checks

The browser demo supports composition through the operating system's input
method, including candidate-window placement, commit and undo. Run this check
when changing the hidden browser editor, caret geometry or text-session lifetime.
It sends X11 key events to an actual IBus/libpinyin engine; it does not inject a
composition through the browser's developer protocol.

## Run

Build and serve the demo as described in [Browser target](browser.md). On Linux,
install Xvfb, IBus with libpinyin, `gsettings`, `xdpyinfo`, `xdotool`, ImageMagick's `import`
command, Node and Playwright. Use an installed Chromium browser.

From `fluidui/`, with the server running on port 8840:

```sh
CHROME_BIN=/usr/bin/google-chrome python3 scripts/browser-ime-smoke.py
```

`PLAYWRIGHT_MODULE` can select an existing Playwright ESM module, as in the other
browser checks. `FLUIDUI_WEB_URL` selects a different demo server. `--xvfb` selects
an Xvfb executable outside PATH; `--display` selects an unused X11 display
(default 143), and `--output` changes the artifact directory.

The runner refuses an occupied display. It creates a separate X11 server, D-Bus
session, input-method configuration and cache. It does not replace HOME or change
the user's keyboard configuration or clipboard. Each browser context has a fresh
profile. Owned process groups are stopped on exit, including failure. Logs,
screenshots and `report.json` are written to `artifacts/browser-ime-checks/`.

## What passes

Both light and dark cases select the existing field value, wait for that
selection to reach the application, then type `nihao` through IBus. The check
verifies all of the following:

- The hidden editor holds the preedit `你好` while the committed widget value is
  unchanged.
- A real IBus candidate window appears beside the current caret. The native
  window's asynchronous geometry update is awaited without replaying input.
- Space commits `你好` once; the caret anchor stays in the same place after commit.
- Ctrl+Z restores the original value.
- No browser page errors occur.

The captures include the operating-system popup and the committed field.
The demo downloads an optional CJK fallback font on first use, so these captures contain
readable Han glyphs. See [Font fallback](font-fallback.md) for custom applications.

## Evidence and limits

On 2026-11-01, actual Chromium 151 with IBus/libpinyin passed both themes on the
Linux X11 test desktop. A previous build anchored the candidate window at the
old selection endpoint until commit. Browser caret updates now move the hidden
editor without changing its value, focus or selection. The ordinary
`browser-smoke.mjs` also checks the composition anchor against the painted caret
in both themes.

The native GTK4 reader fixture passed the same real IBus preedit, candidate,
commit and undo sequence in cold light/dark runs. Its original value remained
unchanged until commit. A standard GTK entry passed the same sequence as a
control. The automated runner above covers the browser; the native evidence is
recorded separately in the native IME acceptance artifacts.

The browser runs use explicit SwiftShader software WebGL and establish input
behaviour, not GPU performance. These checks do not establish Wayland IME protocols,
mobile CJK keyboards or macOS operating-system candidate-window behaviour. Those
require their own native input-method checks. Chromium developer-protocol
composition tests are kept separate from this OS-level evidence.
Actual Android Latin-keyboard acceptance is recorded in [Mobile input](browser-mobile-input.md).

## Windows Microsoft Pinyin

On 2026-11-01, Windows 11 build 26200 passed actual Microsoft Pinyin input in
the native Direct3D11 fixture and Chrome 156.0.8078.79, in light and dark themes.
Real Windows keyboard events selected the original value and typed `nihao`.
The application kept its committed value unchanged during preedit; the operating
system displayed `ni'hao` with a candidate popup beside the composition. Space
committed `你好` once, and Ctrl+Z restored the original value. Browser composition
events were trusted OS events, not developer-protocol injection. Captures show
both readable Han glyphs and the actual candidate window.

The browser used explicit SwiftShader WebGL and disabled browser GPU compositing
so an owned-window capture included both browser content and the OS candidate.
This verifies input behaviour, not hardware-browser rendering performance. The
native case used the host's AMD Direct3D11 device. Each assertion waited for the
application's selection or composition acknowledgement before the next action.

The host initially lacked Chinese Basic Typing. The check temporarily installed
only `Language.Basic~~~zh-CN~0.0.1.0`, enabled its existing Microsoft Pinyin profile
and selected it only for owned test processes/threads. Afterwards it removed that
capability and verified `NotPresent`, `RestartNeeded=false`, the original exact
profile-override absence, language/default/preload settings and CHS settings.
Owned tasks and test processes were removed. The check did not use the clipboard,
change preferred/display languages, select a session-wide keyboard or reboot.

Detailed synthetic model reports, source/bundle hashes, candidate and committed
captures, and the final restoration report are retained at
`~/.cache/fluidui-borealis-build/windows-ime/`. The principal files are
`native-ime-results.json`, `browser-ime-results.json`, `browser-manifest.json`
and `ime-final-restoration.json`. This was a bounded native-host acceptance run;
the maintained Linux runner above does not automate Windows dependency setup.
