# Browser engine acceptance

The browser target uses each browser's WebAssembly and WebGL2 implementation. These checks exercise the installed browser: Firefox through WebDriver BiDi, and desktop Safari through a guarded native GUI route. Apple's `safaridriver` is an optional route whose session creation remains blocked on the tested hosts. Playwright WebKit is not evidence of Safari support.

## Firefox

Use Firefox 159 or later for BiDi colour-scheme emulation. Start the development server (`python3 scripts/browser.py --serve --port 8842`) and a separate Firefox profile. For a Linux Flatpak installation:

```sh
mkdir -p "$HOME/.var/app/org.mozilla.firefox/cache/fluidui-bidi-audit"
flatpak run org.mozilla.firefox --headless --no-remote \
  --profile "$HOME/.var/app/org.mozilla.firefox/cache/fluidui-bidi-audit" \
  --remote-debugging-port 9226 about:blank
```

In another shell, with Node.js 22 or later:

```sh
FLUIDUI_WEB_URL=http://127.0.0.1:8842/ node scripts/browser-firefox-smoke.mjs
```

`FIREFOX_BIDI_URL` selects another loopback endpoint. Close the separate browser after the check. Do not enable remote control on a personal browsing profile or expose the endpoint to the network.

Actual Firefox 159.0 (Linux Flatpak, headless) passed on 2026-11-01 in both light and dark modes: Unicode keyboard editing, undo, controls moving between parents while preserving their value, value retention after viewport resize, and two WebGL context losses per theme. Recovery preserved page identity and unsaved text; screenshots before and after each recovery matched exactly. This is functional evidence, not a hardware performance measurement.

Firefox's BiDi implementation rejected the reduced-motion media override. The check therefore waits for normal animations to settle. It does not automate OS IME candidate windows or clipboard permission prompts. Reports and screenshots are under `artifacts/firefox-checks/`.

## Safari

Actual Safari 27.2 on macOS passed the light and dark gallery checks on 2026-11-02 through native AX window control and trusted native keyboard/pointer events. Each case verified Unicode editing and undo, shared controls moving into the inspector and back with their edited value and correct parent geometry, a changed native window size acknowledged by the page viewport, and two WebGL context losses/restorations. Page identity and the edited value survived all four recoveries. Decoded pixels from each owned-window recovery capture matched its resized baseline exactly; this is functional evidence, not a performance measurement.

The unchanged trusted test controller created one new Safari window per case. Before app input or capture, the helper required that exact window to have focus, an owned loopback URL with a unique nonce, and matching page telemetry. It inspected no personal page contents. Each case closed only its owned window, verified the original opaque window identities and Safari PID, and restored the original fixture through the existing guarded titlebar/AX helper with independent fresh-process confirmation. Simple activation alone was insufficient; earlier false restoration fields remain in the evidence. No Safari restart, automation/security setting change, clipboard operation or OS IME test was involved.

See the [bounded startup evidence](../artifacts/safari-native-gui/startup.json) and [both-theme acceptance evidence](../artifacts/safari-native-gui/acceptance.json), with frozen diagnostic helpers beside them. The input uses trusted OS events, not physical hardware typing. Selection acknowledgements are explicit test prerequisites. The later [ordered input implementation](browser-ordered-input.md) has its own unpaced Chromium controls and final actual Safari/Firefox regressions, including single deletion, continued typing and two Undo steps in both themes.

For the optional WebDriver route, use actual Safari on macOS. In Safari Settings, **Allow remote automation** under Developer must already be enabled. Apple's `safaridriver --enable` may require administrator authentication. Start `/usr/bin/safaridriver -p 4444`, then:

```sh
FLUIDUI_WEB_URL=http://127.0.0.1:8842/ node scripts/browser-safari-smoke.mjs
```

`SAFARI_DRIVER_URL` selects another loopback driver endpoint. Set `FLUIDUI_THEME=light` or `FLUIDUI_THEME=dark` to check an explicit gallery theme (otherwise the system scheme). The script checks Unicode editing and undo, shared controls, resize retention, and repeated context restoration. It captures recovery screenshots but does not assert byte-identical Safari screenshots. It does not automate OS IME candidate windows or clipboard permission prompts. Reports are separated by theme under `artifacts/safari-checks/`.

Safari 27.2 was detected on mac-node1 on 2026-11-01. The user enabled **Allow remote automation and external agents**, confirmed by reading the actual Settings checkbox. After restarting the driver, session creation timed out after 30 seconds while requesting a Safari automation session, both when launched through SSH and through an authorized desktop controller. A further `safaridriver --diagnose` run confirmed the same HTTP 500 response before any navigation command; it supplied no more specific cause. No page navigation or Safari runtime assertion ran through that driver route. This environment failure is not evidence of a FluidUI rendering defect; the later native GUI acceptance above is independent of it. Existing personal Safari windows were left open.

A separate MacBook check used macOS 27.0.1 (26A434), Safari 27.0.1
(22625.1.29.11.28) and its matching system driver. Session creation failed
immediately because **Allow remote automation** was disabled. No automation
session, page navigation or FluidUI assertion ran; no browser settings changed.
The owned driver exited and no static server was started. The report is in
`artifacts/safari-macbook-prerequisite/report.json`. This prerequisite is separate
from mac-node1's timeout with automation already enabled; neither is a Safari
runtime pass.


The user subsequently authorized a temporary MacBook automation toggle. The
administrator authorization route failed without changing settings; the user
then enabled the checkbox directly. Fresh SSH and owned GUI-bootstrap drivers
both reached session creation but timed out at **Request creation of a new
automation session**, before navigation. The GUI job was removed and both
drivers stopped. No static server or test page was opened, and personal Safari
was not restarted. After the user turned the checkbox off, a fresh driver again
rejected the explicitly disabled prerequisite, verifying restoration of the
original setting. Reports are in
`artifacts/safari-macbook-authorized/manifest.json`. The prepared WebDriver theme selector remains syntax-checked, not runtime-proven. The later native GUI checks above ran on the separate Safari 27.2 host and required no automation-setting changes.

## iOS Safari

Actual MobileSafari XCTest rendering, individual-key checks and the rapid native typing burst pass on an owned iOS simulator in both themes. Orientation state retention, repeated graphics recovery, landscape keyboard avoidance and exact post-pan edge taps also pass both themes. The separate first-tap observation agui-t20 remains open; see [iOS verification](browser-ios.md) for passed controls and cleanup boundaries.
