# FluidUI in embedded Wails

This package exposes the complete FluidUI widget API, plus a Wails window host. It does not change or publish upstream Wails.

An application opens a window with `app.Window.NewFluidUIWindow` and `window.Content`. What follows is the layer beneath, for this module's own hosts.

```go
app := application.New(application.Options{Name: "My FluidUI app"})
window, err := fw.NewWindow(app, fw.WindowOptions{
    Window: application.WebviewWindowOptions{Title: "My app", Width: 900, Height: 600},
    NewView: func() (*fw.View, error) {
        view := &fw.View{UI: fluidui.NewUI(), Theme: fw.Light()}
        err := view.UI.AddTree(fluidui.NewFlex(fluidui.FlexStyle{
            Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 12,
        }, fluidui.NewText("Hello, FluidUI", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"),
            fluidui.NewButton("Save", fluidui.ButtonProps{OnClick: save}).ID("save")).ID("root"))
        return view, err
    },
})
// Handle err, then app.Run(). window.Native is registered with app.Window.
```

Use `github.com/wailsapp/wails/v3/pkg/fluidui/window` for FluidUI components and `github.com/wailsapp/wails/v3/pkg/fluidui` (the shared package, imported as `fluidui` in the example below, with this package imported as `fw`) for shared props, elements and flex layout. The generated facade uses type aliases and forwarding functions, preserving identity and methods. Run `go generate ./pkg/fluidui/window` from `v3` after the toolkit's exported API changes.

`NewView` constructs content on the Wails main thread before rendering starts. Afterwards all view and widget mutations belong to the render thread: the GTK main thread on Linux and a worker on macOS and Windows. Use callbacks or drain service/event channels from `View.Update`. Set `View.Theme` there to switch theme without discarding state. `View.Layout` handles logical-size changes; ordinary flex trees can leave it nil. `View.Close` releases view resources after rendering ends, before native destruction.

## Application starter

Use `wails3 init -n workbench -t fluidui` for a desktop application with shared documents, docking and multiple windows. The [start guide](../../../internal/fluidui/docs/start-here.md) covers generation, the authoritative catalogue and the integrated inspector. The `fluidui` template below remains a learning guide for the component API.

## Interactive documentation example

From the FluidUI root:

```sh
cd v3
go build -o ../wails3 ./cmd/wails3
../wails3 init -n toolkit-guide -t fluidui -d /path/to/projects
cd /path/to/projects/toolkit-guide
go run .
```

The starter has 16 live documentation chapters, searchable navigation, source drawn from its own Go examples, theme switching, reset, keyboard notes and an event readout. Its tests check interaction and both compact and wide layouts. `go run . -selftest` additionally exercises the native window and verifies renderer cleanup before Wails service shutdown.

For model-only tests without native libraries, the generated guide also supports a headless build:

```sh
cd /path/to/projects/toolkit-guide
CGO_ENABLED=0 go test -tags server ./...
```

The same integration can be built without Wails at all. The [FluidUI app tutorial](../../../internal/fluidui/docs/fluidui-tutorial.md) walks through a fluidui-only host using `gpudraw` and `stage.Stage`, with a complete example under `fluidui/examples/fluidui-starter`.

This host supports multiple native toolkit windows with GTK4 OpenGL/OpenGL ES on Linux, Metal on macOS and Direct3D on Windows. GTK3 and headless builds return `ErrUnsupportedPlatform`. The template requires a local FluidUI checkout and prepared Ebitengine/typography dependencies; it does not resolve against the public Wails module. Native IME, accessibility and mixed-window limitations are documented in `fluidui/wailsui/README.md`.

## Tabs in native windows

`NewWorkspaceWindows(app, WorkspaceWindowOptions{NewView: newDetachedView})`
connects a workspace to native window dragging on supported desktop hosts. Its factory returns
an application `View` and an empty, mounted `*fluidui.DockWorkspace` for each detached
window. Call `manager.BindMain(window, view, workspace.DockWorkspace)` from the
primary window's `NewView` factory. `WorkspaceWindowsSupported()` reports whether
the current host supports this integration.

Drag a tab or empty tab-bar space outside the application to create a window;
drop it over another workspace to merge or split there. On Windows and macOS a drag
stays the workspace's own until the pointer leaves the window, and a panel with
content and no `Recreate` cannot leave. Native Wayland supports
Escape cancellation; KWin's Xwayland drag bridge requires dropping back onto the
source because it does not forward Escape or a cancellation event.
Closing a detached window hides it and keeps its panels available to restore from the tab list. Applications can also call
`manager.DockBack(view)` for an explicit Dock back action. The primary window
remains open after its last tab is detached.

Each panel with content supplies `fluidui.DockPanel.Recreate`, returning
`fluidui.DockContent{Element: ..., Mounted: ...}`. Keep documents and other application
state outside window-owned controllers. The factory captures the source's text,
selection, scroll position or component state while the source is still mounted.
`Mounted` runs after the new Element is registered; it can initialise controllers
under that Element and restore their state. It must only change the new subtree.
Factory, registration or initialiser failure leaves the source intact. A new
native window also finishes renderer and initial layout setup before panels move.
Handle `fluidui.DockTransferred` to update application ownership or restore focus
after a successful transfer. Moves inside one workspace retain their controls.

For custom transport coordination, `View.DragDrop` supplies lower-level native
drag callbacks. `Prepare`
returns an application-owned token for the tab at the original pointer press;
`Over` and `Drop` receive that token and destination-local coordinates. Validate
tokens against your own active transfers before accepting them. GTK's `dropped`
flag in `End` does not prove an application destination accepted the token. Track
that acknowledgement separately; an unacknowledged, uncancelled `End` can create
a detached window. Keep source content until the destination has accepted its transfer or a
new window has initialised successfully. Different windows own separate `UI`
instances; recreate controls against the destination UI while retaining their
application model, rather than attaching a controller bound to the source UI.
For the Linux SQL workbench showcase, select `-t fluidui` during generation. Its
window uses the same API. `View.FontData` supplies an embedded primary typeface;
empty retains the default Inter. `WindowOptions.FrameLimit` provides a bounded
Linux run, and `ScreenshotPath` captures the final rendered framebuffer when the
limit is positive. Capture is explicit diagnostics; ordinary presentation remains
on the GPU. These diagnostic options are currently unsupported on macOS.
