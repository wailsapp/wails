# Actual iOS Safari verification

The iOS checks run the installed **MobileSafari** application through public XCTest and XCUIAutomation APIs in a fresh, owned simulator. They do not substitute Playwright WebKit or an embedded WKWebView. Native typing, orientation state retention, and repeated graphics recovery pass in both themes after the `agui-b9u` fix. Landscape keyboard visibility and post-pan edge taps also pass both themes. The subsequent trusted-touch correction passes the controlled first-tap sequence on OnDemand and continuous hosts. The planned iOS acceptance is complete (`agui-ur6.9.7`); `agui-t20` remains an investigation of the historical Safari focus signal, rather than a reproduced current input defect.

## Environment and isolation

The 2026-11-01 run used macbook-node1, Xcode 27.1, the installed iOS 26.5 runtime (23F77), and an iPhone 17 Pro simulator. The host lacks Simulator.app, which prevented SafariDriver's iOS session route. `simctl` and XCTest still work without the Simulator UI.

The runner copies the installed XCTest runner and its installed toolchain dependencies into an owned directory, compiles a public XCTest UI test, and uses a version-2, path-based `.xctestrun` configuration. `UITargetAppPath` points to the runtime's actual MobileSafari.app. The documented `UseDestinationArtifacts` option was rejected for a simulator and is not used in the passing route. No private API calls, fabricated Simulator bundle, account sign-in, runtime download, or desktop Safari settings changes are involved.

Each run records the original device inventory, requires those devices to be shut down, creates and journals its own device, and deletes only that device in cleanup. All completed runs verified that the original 21 devices were unchanged and shut down. Application content comes from an owned loopback server; no personal browser windows or URLs are inspected.

## What passed

- Actual MobileSafari launch, screenshot, and native accessibility hierarchy.
- FluidUI's narrow gallery rendering at a 402 × 714 CSS viewport.
- A native canvas tap focusing the FluidUI input and displaying the iOS software keyboard.
- Native visible `x` and delete key taps, followed by a native Unicode `é` insertion: the Go model and rendered input both contain `FluidUI workspaceé`.
- The identical native burst of 16 backspaces followed by `iOS café` in a standard HTML textarea, ending with the exact value and selection 8.
- That same burst in an HTML textarea after a native button changes its presentation to the engine's 1 × 1 pixel, transparent, non-hit-testable editor geometry. The native selection is established before hiding; the fixture does not assign text or selection in JavaScript.

The telemetry reads the Go snapshot and DOM event/state metadata, then posts it to the owned loopback server. Only explicit lifecycle cases enable a separate graphics endpoint accepting `lose` and `restore`; it cannot assign application text or selection. All typing and taps originate from XCTest's native event APIs. The keyboard is checked through XCUIAutomation and captured in screenshots.

## Rapid-input defect and fix

FluidUI's focused hidden editor receives all 24 trusted key-down/up pairs in the burst, with none prevented, but WebKit emits only a subset of the corresponding input events. The original full gallery retained `FluidUI works` instead of the expected `iOS café`; subsequent frozen baseline traces retained `FluidUI work`. Individual-key success does not satisfy this failed burst assertion.

A one-input FluidUI fixture using the same engine and Composer also failed, retaining `FluidUI `. This shows full-gallery complexity is not necessary. A diagnostic build that skipped redundant equal-value assignments still failed; it is not a production fix. A forwarding-only mutation trace records equal-value clear/refill and redundant focus calls after each delivered commit. Removing both redundant writes and refocus still fails. That trace also exposes stale reseeding while queued commits catch up: the newer DOM value `FluidUI ` is temporarily replaced with the older model value `FluidUI w`, then restored. The fix preserves the native buffer while queued commits for its explicit target are drained, and forces equal-value rewriting only after actual marked composition. Opaque target identities distinguish separate UIs and widget incarnations, including removal and re-addition with the same string ID. Target changes abandon the old queue before reseeding.

Two setup failures are explicitly excluded from runtime conclusions: the first script used the wrong Safari content origin, and an early HTML control was covered by Safari's first-run popover. The corrected script verifies the actual content frame and dismisses that owned first-run popover before input. A hidden-control attempt that could not establish its initial caret also stops before the burst and is not counted as an input pass or failure.

The production build passes the unchanged 24-edit native burst in actual MobileSafari in both light and dark themes. Final runs from the current source, including the accepted glyph-rendering optimization and custom-context ownership guard, also pass both themes. Real Safari engine tests also verify marked-composition cleanup performs its required two writes, same-target queued edits survive, and a changed target cannot consume the previous target’s committed queue. These protocol tests do not substitute for OS IME candidate-window acceptance. Linux IBus Pinyin and Chromium desktop/coarse-pointer composition/undo regressions also pass.

One combined-suite run failed to focus the light input after a preceding protocol fixture crash; no typing occurred. A fresh isolated light run passes. The directly traced touch rejection from that sequence is now corrected and verified below. Its historical browser-state origin remains tracked in `agui-t20`. Actual native landscape-to-portrait rotation retains the exact text and selection. Two explicit WebGL loss/restore cycles preserve page identity and restore rendering, and a subsequent native keyboard edit succeeds. These checks pass in both themes. The original whole-screen landscape captures exposed keyboard occlusion (`agui-66j`), which state retention alone did not catch. The subsequent [keyboard visibility and edge-hit checks](browser-keyboard-viewport.md) pass after the browser viewport fixes. Desktop Safari's separate automation prerequisites are documented in [browser engines](browser-engines.md).

## Repeat a check

On an authorized Mac with an already-installed Xcode and iOS runtime, copy the browser bundle and `scripts/ios_browser` directory into an owned test workspace. Run one case per fresh simulator:

```sh
python3 scripts/ios_browser/run.py \
  --web-root /absolute/browser-bundle \
  --output /absolute/new-audit-directory \
  --runtime com.apple.CoreSimulator.SimRuntime.iOS-26-5 \
  --case light
```

Repeat with a new output directory and `--case dark`. The harness refuses to proceed if an existing simulator is active, reserves only loopback port 8849, journals its newly created device before boot, and closes only its own test process/server/device. Failure reports and XCTest result bundles are retained. It neither enables Safari automation nor restarts personal Safari.

For `--case protocol`, first compile the focused browser test binary from `gpu`:

```sh
GOOS=js GOARCH=wasm CGO_ENABLED=0 go test -c \
  -o /absolute/browser-bundle/input-engine.test.wasm ./textinput
```

The protocol page deliberately exercises the DOM input implementation; the light/dark cases use native XCTest taps and typing. Reports, traces, screenshots, and frozen binary hashes are preserved in [iOS browser evidence](../artifacts/ios-browser/manifest.json).

## Orientation and graphics lifecycle

Use `--case lifecycle-light` or `--case lifecycle-dark` with a new output directory. Each case first performs the same native typing burst, then rotates through public `XCUIDevice` APIs, retains text and selection, restores WebGL twice, and types another native character. The explicit graphics hook is served only for these cases; ordinary typing runs retain read-only telemetry.

The fixture waits for settled native screenshots after the CSS resize and uses `XCUIScreen.mainScreen` for whole-screen captures. An earlier application-element screenshot path cropped landscape output, and a dimension-only readiness check incorrectly assumed the UIImage dimensions rotate: the native app frame was 874 × 402 while its UIImage remained 402 × 874 with orientation metadata. Those diagnostic reports remain preserved. They do not count as settled landscape visual proof.

The earlier lifecycle-only captures show restored light/dark content and the original landscape keyboard occlusion. The later keyboard-case captures show the visible input after the viewport fixes. No byte-identical iOS screenshot comparison or physical-device performance claim is made. Reports, binary hash, and captures are in [lifecycle evidence](../artifacts/ios-lifecycle/manifest.json). Every completed run restored the original device inventory, including the excluded fixture failure.

For keyboard visibility and post-pan pointer alignment, use `--case keyboard-light` and `--case keyboard-dark`. These additionally check the visible caret, native insertion/deletion, a near-edge tap after real browser panning, and native keyboard dismissal. Their graphics-only stress endpoint is enabled explicitly, as for lifecycle cases.

## First-tap focus-signal investigation

The preserved combined-suite failure has now reproduced in one controlled sequence using the original failing protocol binary, followed by a relaunched MobileSafari and a fresh light page. Unique URL/page identity, native foreground state and AX/DOM frames agree. The page receives a trusted 64 ms tap inside the visible input, while `document.hasFocus()` remains false and `document.hidden` remains false. More than 3,000 observed focus queries advance; Go widget focus stays empty and the final native screenshot shows no keyboard.

The engine uses that focus query, and the shared touch dispatcher rejects edges when the engine reports unfocused. That rejection is a source-based inference here: the Go dequeue itself was not traced. The result identifies a focus-signal disagreement and does not establish whether an OS/browser automation state or another condition caused the original failure. No global focus override or forced focus was applied. That trial led to the narrow input-policy correction and background/cancellation controls described below. `agui-t20` now tracks only the unresolved historical browser-state origin. [Diagnostic sources and evidence](../artifacts/ios-first-tap/manifest.json) preserve the failed sequence and exact cleanup of the owned simulator; all 21 original devices remain unchanged.

A follow-up diagnostic build now traces the actual Go branch: both trusted start and end are dequeued, enter `discard-unfocused`, then return from the unfocused update before the Composer runs. No touch dispatch occurs. This directly proves queue rejection in the controlled sequence; the historical browser-state origin remains unresolved. The [gate trace](../artifacts/ios-first-tap/gate-trace/manifest.json) preserves the diagnostic-only source patch, native screenshot, exact binaries and cleanup. `agui-7og` tracks the narrow routing fix, including background revocation and exact editing-target ownership; same-frame pointer delivery alone is not evidence that iOS opened its native keyboard.

## Trusted touch activation

The directly traced rejection now has a production correction. A trusted touch on a visible page can reach its exact editor even when Safari's document-focus query is false. The global focus result stays unchanged; ordinary keyboard, mouse and menu input still follow the normal focus gate. Background, blur, cancellation and queue overflow revoke the gesture.

A complete tap queued between frames can activate the deferred native editor inside the original browser gesture callback. This requires an unchanged completed presentation, no pending earlier input or editing session, and the same registered editor after ordinary pointer callbacks. Core focus scrolling may reveal a partially clipped editor; application scrolling, moving, hiding, replacement or an intervening overlay invalidates the candidate. The callback cannot reenter Update/Layout, and normal frame polling does not dispatch the tap twice.

Continuous games invalidate their receipt on every Update and regain it only after a completed Draw/presentation. A continuous `FrameObserver` may mutate state after painting, so its host remains conservatively ineligible for synchronous activation and uses ordinary polling. The native continuous control observes state outside the application callback, after presentation. OnDemand callers retain the existing requirement to call `Invalidate` after programmatic changes.

The final native control repeats the preceding failed protocol page, then uses one native tap on a uniquely identified fresh light page. Both OnDemand and continuous modes receive the complete start/end batch, open the actual iOS keyboard, and revoke the lease on native Home/background before resuming the same page and text. No native contact delay, retry tap, global focus override or JavaScript-generated input is used. The two screenshots and exact source/binary scope, including subsequent small ownership refactors, are in [activation evidence](../artifacts/ios-first-tap/activation/manifest.json). All 21 original simulators remain unchanged and the owned simulator was deleted. This proves the routing correction; it does not identify why the historical Safari document-focus query became false.

The maintained engine-backed controls cover stale receipts, resize before Layout, owner replacement, pending edits, reentrant callbacks, normal core reveal versus callback scrolling, deferred Composer cancellation and provider withdrawal. They use read-only CDP observations with `userGesture:false`; ordinary browser evaluation helpers can themselves grant transient activation and invalidate these controls.

```sh
PLAYWRIGHT_MODULE=/absolute/path/to/playwright/index.mjs \
CHROME_BIN=/absolute/path/to/chrome \
python3 scripts/browser-touch-activation-tests.py --output /absolute/new-test-directory
```

These Chromium controls verify engine contracts, not iOS keyboard visibility. Windows software D3D11 and Mac hardware Metal also passed the existing 272-frame gallery/rich-text retained/full matrix and text-session ownership cases. The broader remote Cairo fixtures require unavailable libraries; their Linux resize/text counterparts pass. An additional fractional right-edge assertion failed identically on the unchanged desktop baselines during that checkpoint. The later committed-frame crop correction closed `agui-x33`; its independent native coverage and sampling checks pass on Linux, Mac and Windows. See [fractional presentation evidence](../artifacts/fractional-presentation/manifest.json).
