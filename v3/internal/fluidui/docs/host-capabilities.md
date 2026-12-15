# Host capabilities

Capabilities belong to a host and platform. Shared drawing and semantics alone
do not create an operating-system window, input context or accessibility root.
This matrix describes the current implementation; runtime evidence and remaining
acceptance work are listed separately below.

| Capability | Standalone macOS | Standalone Windows | Standalone Linux | Wails native host |
| --- | --- | --- | --- | --- |
| GPU presentation | Metal | Direct3D 11 | OpenGL | macOS Metal; Windows D3D11/DXGI; Linux GTK4 OpenGL/OpenGL ES |
| Device policy | Verify the actual device; software rendering is explicit | Same | Same | Same shared policy; tests identify hardware versus software |
| Pointer, keyboard, focus, resize | Ebitengine/Game input | Ebitengine/Game input | Ebitengine/Game input | Native input queues and serialized UI updates on all three platforms |
| Composition and caret | Shared composer/macOS input | Shared composer/Windows input | Shared composer/X11 input | AppKit marked text, Windows IME/UTF-16 and GTK IM context paths |
| Clipboard | Text commands; native text/HTML format exchange | Native text/HTML format exchange | Text via wl-clipboard or xclip/xsel | Native GTK clipboard on Linux; platform text/HTML providers on macOS/Windows |
| Native accessibility | Explicit NSView attachment | Explicit HWND/UIA attachment, amd64 | Explicit AT-SPI registration/geometry | Managed adapters when a session supplies its accessibility provider; FluidUI views supply their UI |
| Multiple GPU windows | One Ebitengine run/window | One Ebitengine run/window | One Ebitengine run/window | Shared device with separate native surfaces and lifetimes on all three platforms |
| Tab/window transfer | Application-managed | Application-managed | Application-managed | GTK4 private drag tokens; captured native pointer/window hit testing on macOS and Windows |
| System browser children | Not provided | Not provided | Not provided | WKWebView, WebView2 and WebKitGTK6 with retained geometry and explicit browser policies |
| Idle scheduling | Game/host-dependent | Same | Same | Native events, toolkit work and application deadlines; unknown polling callbacks remain continuous |

See the [Wails host guide](../wailsui/README.md), [native scheduling](native-scheduling.md)
and [native performance measurements](native-performance.md) for contracts and
reproducible checks. GTK3 legacy builds reject native GPU content.

The [browser target](browser.md) uses the same retained Go controls through
WebAssembly/WebGL2. It has its own input, clipboard and graphics-recovery checks;
it does not expose native application windows, OS accessibility adapters or system
browser children. Browser support is not inferred from native-host test results.
Actual desktop Safari and Firefox have separate editing, morphing, resize and
graphics-recovery evidence in the [browser engine guide](browser-engines.md).
The [ordered browser input](browser-ordered-input.md) adapter fixes the reproduced
unpaced key/text ordering and pointer-focus ownership failures. Its startup,
editing and actual-engine checks retain their source/build identities separately
from rendering and OS IME acceptance. Actual [iOS Safari checks](browser-ios.md)
also pass the planned keyboard and lifecycle scenarios on an owned simulator;
physical-device and OS candidate-window behavior require separate evidence.

## Accessibility attachment

`stage.Stage.Accessibility` accepts a `Publish`/`DrainActions` adapter. Native
actions run against the UI on its owning goroutine. A changed semantic tree is
published as a detached snapshot after layout; idle publication can be skipped
without dropping accepted actions or geometry updates. Publication errors reach
the host through `Update`. Without an adapter there is no native registration.

Custom hosts supply the actual HWND/NSView or bus registration, obey OS-thread
requirements, refresh geometry and close the adapter before destroying its native
window. Do not attach a second adapter to a Wails-managed surface. Linux hosts
must distinguish native window activation from the focused control within the UI.

The semantic vocabulary includes controls, menus, tabs, lists, trees and tables;
editable text and selection; text attributes and geometry; scalar changes;
disclosure, scrolling and announcements. Protected text is redacted. Supported
operations depend on the node and platform, and rejected/stale requests cannot
revive removed controls. See the [macOS](accessibility-macos.md),
[Windows](accessibility-windows.md) and [Linux](accessibility-linux.md) contracts.

## Runtime evidence

The native Wails host probes ran on Linux, `win-node1` and `mac-node1`, using
OpenGL, D3D11 and Metal respectively. They exercised GPU presentation, native
input, multiple windows, teardown and tab transfer. Windows checks ran in the
interactive desktop; Mac cross-window checks ran with the physical console
unlocked. Native system-browser checks also covered geometry, focus, navigation
restrictions and teardown on all three platforms.

Matched native workloads separately cover resizing, scrolling, Unicode editing
and undo/redo, docking, interrupted morphs and idle deadlines. Retained drawing is
compared with full drawing in separate correctness runs. Software-rendered tests
establish rendering correctness, not hardware performance; reported timings state
their actual renderer and measurement boundary.

Real AppKit, COM and D-Bus/libatspi probes validate the accessibility protocols,
including extended text queries, clipboard actions, scalar/scroll setters and
native action wakeups. Reader acceptance is separate: actual Narrator and Orca
workflows have been exercised.
VoiceOver caption capture now verifies checkbox state, name editing, live
announcements, modal title and focus return after dismissal, logical virtual-list
positions, tree navigation, table editing, menu marks and tab activation. Scoped
reader acceptance and evidence are recorded in `agui-who`; native protocol
checks alone do not establish spoken output.

## Remaining boundaries

- Actual Linux X11 IBus/libpinyin and Windows Microsoft Pinyin preedit,
  candidate placement, commit and undo passed in native and browser controls,
  in both themes. See [IME checks](browser-ime.md).
- The macOS host publishes UTF-16 insertion and marked-selection ranges with
  session-owned cleanup, verified through real AppKit calls. Actual macOS CJK
  composition and candidate placement remain open: the test host also delivered
  literal text in a standard Cocoa field. See [native range checks](native-ime-ranges.md)
  and [macOS input-method evidence](browser-macos-ime.md).
- Wayland IME and actual mixed-display density transitions still need dedicated
  acceptance. Fixed-density and fractional-target checks do not establish a
  physical monitor crossing.
- Linux publishes content-relative AT-SPI geometry when no reliable global origin
  is available. It does not invent Wayland screen coordinates.
- Native Wayland tab cancellation passed on KWin. Under KWin/Xwayland, Escape
  during GTK4 dragging still does not reach the cancellation handler. The
  remaining toolkit/compositor investigation is tracked in `agui-vzn`.
- Native browser children cannot participate in arbitrary GPU transforms, filters
  or glass sampling. See the host guide for clipping and occlusion behavior.
- Supported native APIs and tested reader scenarios are distinct from complete
  Orca, Narrator, NVDA or VoiceOver acceptance. Current limitations remain explicit
  in each platform guide and the browser engine verification notes.
