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

The browser target is exercised in actual Chromium and Firefox (and desktop Safari
through a native test window) for editing, undo, shared-control morphing, window
resize and graphics recovery, in both themes. Linux and Windows OS input methods,
Android (Gboard and Trime) and iOS Safari have their own manual checks; see
[real IME checks](browser-ime.md), [mobile input](browser-mobile-input.md) and
[ordered browser input](browser-ordered-input.md). Actual macOS CJK composition
remains unverified, and physical-device performance is not established.

The gallery opts into resize anchoring: responsive reflow preserves the visible
content instead of retaining an absolute offset that refers to another section.
