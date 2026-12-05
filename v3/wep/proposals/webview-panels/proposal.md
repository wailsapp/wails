# Wails Enhancement Proposal (WEP)

## Native webview panels in a window

**WEP Number**:\
**Status**: Draft\
**Author**: Ch3nyang ([@WCY-dt](https://github.com/WCY-dt))\
**Created**: 2026-11-29\
**Discussion**: [wailsapp/wails#1997](https://github.com/wailsapp/wails/issues/1997)\
**Implementor**: [@WCY-dt](https://github.com/WCY-dt)\
**Target**: Wails v3

## Summary

Add `WebviewPanel`, a native child webview hosted by a `WebviewWindow`. A window can host several panels alongside its main UI. Go creates panels and chooses what they load. The Wails frontend runtime can position, show, hide, and focus panels that Go has already created.

## Motivation

A news reader may want to show an article next to its feed list and comments. A development tool may want to show a preview of a local web app next to its logs and controls. Both need an independently navigable web page in the same OS window.

An iframe works for pages that allow framing. A page served with `X-Frame-Options` or a restrictive CSP `frame-ancestors` directive can refuse to load in an iframe. A native child webview loads the page as a top-level document in its own browsing context, with the engine's usual web security rules. A second OS window can also load the page, but the user has to manage two windows for one workflow.

## Detailed Design

### Go API

Add `(*WebviewWindow).NewPanel(WebviewPanelOptions) *WebviewPanel`, with lookup and removal on the owning window. A panel can be created before `app.Run()` or while its parent is running.

```go
panel := window.NewPanel(application.WebviewPanelOptions{
    Name:   "preview",
    URL:    "/preview.html",
    X:      320,
    Y:      0,
    Width:  800,
    Height: 600,
    Anchor: application.AnchorFill,
})
if panel != nil {
    panel.SetURL("https://example.com")
}
```

- Names are unique within a window. An empty name gets a generated identifier. An explicit duplicate returns the existing panel with its original configuration. Creation returns `nil` once parent teardown starts.
- `Hide` and `Show` keep the same native view and page. `Destroy`, `window.RemovePanel`, and parent close release native resources. A repeated destroy is safe. Native work runs on the UI thread and queued work checks that the panel is still alive.
- Content can come from the Wails asset server or an external URL. An empty initial URL leaves the panel blank. `SetURL` changes the requested location from Go. `URL()` reports the last Go-requested location, while the engine tracks redirects and links followed in the panel.
- The options cover initial bounds, visibility, zoom, appearance, and developer tools. The reference also offers a per-panel user agent and custom headers for the initial navigation request. Later `SetURL` calls and reloads use the engine's normal request behavior.

### Positioning and frontend control

Bounds use CSS pixels relative to the window's content area. A panel without anchors keeps its bounds on resize. Anchored edges retain their original margins. Opposite anchors stretch the panel, and a right-only or bottom-only anchor moves it with that edge. `AnchorFill` retains all four margins. To fill the window, start with zero margins. Explicit bounds changes set a new resize baseline.

Panels sit above the main webview. Higher z-index values sit above lower values among siblings, with creation order breaking ties. The parent page's DOM clipping, transforms, and stacking contexts do not apply to native panels. An app can use a `ResizeObserver` on a placeholder and pass the measured rectangle to the panel.

```ts
import { Panel } from "@wailsio/runtime";

const preview = Panel.Get("preview");
await preview.SetBounds({ x: 320, y: 0, width: 800, height: 600 });
await preview.Show();
```

The runtime offers bounds, sibling stacking, visibility, zoom, focus, reload, developer tools subject to Go configuration, and destruction. Existing Wails runtime window targeting selects the owning window. Panel lookup stays within that window. Creation and content selection stay in Go. A frontend control can call an application-defined Go service with a site key when it needs to select a destination.

### Implementation

Keep lifecycle, identity, anchor calculations, and runtime argument validation in shared Go code. Use the existing Wails UI-thread dispatch for native creation, resizing, focus, and teardown. Implement small adapters for the desktop webview engines and test the Go and TypeScript runtime dispatch together.

The reference implementation exposes layout helpers such as `DockLeft` and `FillBeside`, plus `ForceReload`. The proposal discussion should settle which convenience methods belong in the first release and whether Windows' ordinary-reload fallback warrants exposing `ForceReload` there.

## Non-Goals

- A new DOM element, split-pane layout manager, or automatic resizing of the main webview when a panel is hidden.
- A browser UI or a browser automation API for reading page content, injecting HTML, or executing scripts in a panel.
- Per-panel storage isolation, a shared cookie API, or uniform browser permissions across engines.
- Native panels on iOS, Android, or server builds in the initial scope.

## Platform Considerations

| Platform | Native implementation | Behavior |
| --- | --- | --- |
| Windows | WebView2 child controller | Converts content bounds using parent-window DPI. The reference `ForceReload` uses ordinary reload. |
| macOS | `WKWebView` child view | Developer tools follow development build or `devtools` build availability. |
| Linux | WebKitGTK widget in a `GtkOverlay` | Supports GTK4 and the legacy `gtk3` build path. |
| iOS, Android, server | No native panel support | Outside the desktop scope. Server mode has no native window to host a child webview. |

The OS webview engine determines rendering, networking, storage, and permission behavior.

## Pros/Cons

**Pros**

- Apps can show independently navigable content beside trusted UI in one desktop window.
- A common API covers bounds, visibility, focus, and lifecycle across the three desktop backends.
- Panels are opt-in and can be used from Go with any Wails frontend.

**Cons**

- Each panel consumes native webview resources. Apps that keep many hidden views will still use memory.
- Native overlays require explicit layout and bring platform-specific focus, DPI, and stacking behavior that Wails must test.
- The initial-header option needs a clear contract because redirect behavior differs across engines.

## Alternatives Considered

- **Iframe.** The simplest option for pages that allow framing, with CSS layout and clipping. Site framing policy can prevent it from displaying the content.
- **Separate `WebviewWindow` or the system browser.** Both support independent navigation. Neither keeps content beside app controls inside one window.
- **A native split layout or a general-purpose web-contents API.** A split layout would handle simple side-by-side cases but constrain overlays and layouts measured by the frontend. A general web-contents API could support reparenting, more navigation events, and richer browser controls. Those capabilities have a larger cross-platform contract. [#5008](https://github.com/wailsapp/wails/pull/5008) is a related prototype.

## Backwards Compatibility

The proposed entry point is on the concrete `WebviewWindow` type. Apps that never create a panel continue to use the normal single-webview window. The new frontend runtime module is opt-in. The public names and method set in the unmerged reference PR are open for review. Numeric runtime dispatch IDs are internal to the bridge.

## Security and Privacy

- Panel content, including bundled pages, receives neither the Wails message bridge nor runtime injection by default. Only the existing trusted Wails frontend can use the panel controls through its runtime channel. A panel does not gain access to Go bindings by being placed in the same OS window.
- Go owns programmatic navigation and request configuration. The panel runtime does not expose URL selection, HTML injection, script execution, or custom headers. Pages can still follow ordinary links and redirects. App-defined navigation services should validate caller inputs and choose approved destinations.
- Browser origin rules, TLS verification, and the engine's permissions remain in effect. A native panel does not make cross-origin requests available to the parent DOM.
- Treat initial headers as potentially sensitive. The reference implementation applies them to the initial request, then follows native redirect handling. Apps sending credentials should use HTTPS and endpoints whose redirects they trust. The proposal discussion should decide whether the first release needs a stronger redirect or origin rule for custom headers before making them public.
- A native child view is a separate browsing context. The proposal makes no guarantee of a separate OS process, profile, cookie jar, or private session.

## Test Plan

- Add Go tests for creation before and after window startup, unique names, anchor margins, resize baselines, and repeat or concurrent destroy. Exercise validation of geometry, URLs, and zoom.
- Test TypeScript runtime methods against the Go dispatcher. Verify that a focus query cannot dispatch destruction, unavailable content-control calls reject, and panel names resolve in the selected window.
- Run the graphical smoke app on Windows/WebView2, macOS/WKWebView, and Linux with GTK4 and GTK3. Use bundled assets and a local test server to check local and HTTP content, initial headers, user agent, visibility, bounds, zoom, dynamic creation, and teardown. Verify that panel content has no Wails binding access.
- Check keyboard focus between the main view and panels, sibling stacking, window resizing, and mixed-DPI movement interactively. Build mobile and server targets to check that the desktop API adds no native dependency there.
- Document the browser security boundary, the platform differences, and an example of a frontend-measured layout.

## Reference Implementation

[#4880](https://github.com/wailsapp/wails/pull/4880) is the reference implementation. It includes Go and TypeScript APIs, native desktop backends, an interactive example, and a graphical smoke app. The PR describes the Windows, macOS, GTK4, and GTK3 checks performed on the prototype.

## Maintenance Plan

The implementor will update the reference implementation after the WEP review and maintain the example and documentation alongside the API. Shared lifecycle, layout, and runtime tests should cover contract regressions. Use the graphical smoke app when changing the native backends or updating their webview dependencies.

## Conclusion

Native webview panels let a Wails app show its own controls and independently loaded pages in the same desktop window. Go owns panel creation and navigation, and the existing app frontend can position and control the native views. Review should settle the initial public method set and the custom-header policy before the implementation is merged.
