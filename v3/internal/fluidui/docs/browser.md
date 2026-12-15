# FluidUI in the browser

The browser target runs the same Go widgets, layout, editing, transitions and GPU drawing code as the native demo. Its host is WebAssembly and WebGL2. It does not translate widgets into HTML controls.

From `fluidui/`, prepare the pinned dependencies with the normal project setup, then run:

```sh
python3 scripts/browser.py --serve
```

Open `http://127.0.0.1:8840/`. The command compiles `cmd/fluidui-web` and copies the **matching Go toolchain's** `wasm_exec.js`. Rebuild after source changes and refresh the page. Build output is `artifacts/browser/`; the directory can be served by a static HTTPS host. The local server binds only to localhost by default. It is a development server.

Supported entry points:

- `?section=shared-controls` opens the retained-control morph example in the gallery.
- `?view=morphs` opens the control-combination study.
- `?view=workspace`, `controls`, `dynamic`, or `transitions` opens the corresponding study.
- `?theme=dark` or `?theme=light` chooses an explicit initial appearance. Without it, appearance follows the system until the user changes the demo's theme switch.

The host follows browser colour scheme, contrast, reduced-motion and regional preferences. It uses bundled fonts; it does not enumerate installed system fonts. Browser clipboard actions exchange text and HTML through the Clipboard API. Availability depends on secure context, permissions and user activation. Denial returns an error to the editor instead of silently substituting a private clipboard. Native application windows, operating-system accessibility bridges, system webview children and CPU reference renderers are not browser APIs.

## Interaction verification

Install the pinned Playwright dependency in `reference/`, start the development server with `--tests --serve`, then run:

```sh
FLUIDUI_CLIPBOARD_TESTS=1 node scripts/browser-smoke.mjs
```

`CHROME_BIN` selects a browser executable. `PLAYWRIGHT_MODULE` can point to an existing Playwright ESM entry point. `FLUIDUI_WEB_URL` selects a running server. The suite explicitly uses SwiftShader software WebGL; it is functional evidence, not a hardware benchmark. It checks actual mouse/keyboard editing, Unicode clipboard copy/paste, Chromium composition and undo, moving controls between parents without losing values, values after resize, and live colour-scheme/reduced-motion changes in both themes. Clipboard tests also verify HTML formatting and unsupported/oversized data. Screenshots and a JSON result are saved under `artifacts/browser-checks/`.

`node scripts/browser-startup-smoke.mjs` additionally checks immediate click, select-all and unpaced typing after the first rendered frame, in both themes at normal and four-times-throttled Chromium CPU speed. It adds no waits for toolkit focus or hidden-textarea activation between those actions. Reports go to `artifacts/browser-startup-checks/`. This is input correctness evidence, not a performance benchmark.

The `test=1` URL enables a read-only snapshot used by this test. Ordinary launches do not expose it. It includes edited values and should only be enabled with synthetic test data.

## Graphics context recovery

WebGL loss pauses graphics work until the browser restores its context. FluidUI
then recreates programs, textures, framebuffers and buffers, reuploads source
pixels into their current atlas slots, discards derived glyph/icon/layer caches,
and requests a complete repaint. The Go application and its editing, selection,
focus, undo and component state stay alive; the page does not reload.

Source uploads have a CPU copy on the browser target. Weak image references and
explicit disposal release these copies with their images. Atlas moves retain
the source identity, and reduced-resolution mipmaps regenerate after recovery.
This adds no GPU readback or draw-command history to ordinary frames. Native
builds do not keep these browser upload copies.

Application-owned render targets created by drawing GPU commands need repainting,
just like the renderer's own caches. Set `stage.Stage.OnGraphicsRestored` to
regenerate those targets. CPU-uploaded images and FluidUI's own caches are handled
automatically. A custom host can observe `gpu.GraphicsContextGeneration()`
and call `Renderer.InvalidateGraphicsResources()` before repainting.

Run `node scripts/browser-context-smoke.mjs` against the development server
(`FLUIDUI_WEB_URL` defaults to `http://127.0.0.1:8841/` for an isolated test build).
It invokes the real `WEBGL_lose_context` extension three times per theme, compares
stable screenshots byte for byte, and checks unsaved text, component position,
focused selection and undo/redo. Reports and images go to
`artifacts/browser-context-checks/`. It uses the same software WebGL and browser
selection variables as the interaction suite.

## Verification status

The atlas-local texture sampler passes its original strict control and the
texture/filter matrix in actual Chromium and Firefox, together with maintained
editing, morph, resize and context-recovery checks in both themes. See the
[WebGL sampler acceptance](browser-sampler-acceptance.md) for source hashes,
the Firefox geometry-oracle correction and device/coverage limits.

Firefox 159 and actual desktop Safari 27.2 passed editing, undo, shared-control
morphing, window resize and graphics recovery in both themes. Safari used a
guarded native test window; its optional WebDriver session still cannot start on
the tested hosts. No browser restart or settings change was required for the
native route. See [browser engine verification](browser-engines.md) for evidence
and limits.

Actual Linux IBus/libpinyin and Windows Microsoft Pinyin preedit, candidate
placement, commit and undo passed in native and Chromium controls in both themes;
see [real IME checks](browser-ime.md). The ordinary Chromium composition check
uses the browser input protocol and does not establish OS candidate-window
behavior. Actual Android Gboard Pinyin candidate selection, replacement/composition,
cancellation, commit and Undo now pass against standard HTML controls in both
themes; see [current Android acceptance](browser-android-current.md).
Actual macOS CJK composition remains unverified.

The newer [postmerge browser check](browser-postmerge-117.md) passes desktop and
native Android cold editing/recovery on the hot-parent-walk bundle. Its native
CJK retry stopped on Gboard language-model readiness in both FluidUI and a clean
HTML control. A subsequent [offline Trime check](browser-trime-117.md) passes
native CJK and selected-range cancellation in both themes on that same bundle;
Gboard readiness remains open. The report preserves the different Undo results
in standard HTML and FluidUI.

Actual MobileSafari on an owned iOS simulator passed native typing, rotation,
graphics recovery, landscape keyboard visibility and post-pan edge taps in both
themes. Trusted visible touches now reach their original editor even when the
browser reports false document focus, including native keyboard activation for
a complete tap received between updates. Cancellation and backgrounding revoke
that authority; global focus remains truthful. The originating browser state of
the historical first-tap observation remains unproven under `agui-t20`. See
[iOS verification](browser-ios.md) for supported lifecycle checks and the
continuous-frame-observer fallback. Current Android checks pass independent
first keyboard openings, native editing and three graphics recoveries per theme;
see [current Android acceptance](browser-android-current.md). Earlier warm-keyboard
checks used a separate standard HTML field and remain separate evidence.
One earlier run verified eight keyboard openings before
stopping ahead of the next tap because OS visibility reports disagreed. A later
bounded rerun passed all 12 strict hidden-to-visible checks, but did not explain
the earlier observation tracked in `agui-56h`. The stopped trial is not counted
as a failed tap or a proven keyboard opening. See
[mobile input](browser-mobile-input.md) and
[keyboard visibility checks](browser-keyboard-viewport.md).

Earlier Chromium startup stress runs passed, including the throttled initial
frame. Later unchanged, unpaced runs reproduced key/text ordering failures:
Select All followed by typing could append to the previous value, and multiple
navigation keys received in one update could run out of order. The production
[ordered browser input](browser-ordered-input.md) adapter now fixes both defects,
with the unchanged unpaced startup sequence passing in both themes at normal and
throttled execution speeds. Its separate editing, cancellation, clipboard, pointer
focus and actual-engine regressions are recorded with their source/build hashes;
the earlier paced geometry checks remain separate evidence.

The gallery opts into resize anchoring: responsive reflow preserves the visible
content instead of retaining an absolute offset that refers to another section.
These checks do not establish physical-device performance or complete acceptance
of every browser and input method.
