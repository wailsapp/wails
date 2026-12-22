# FluidUI windows

Package `window` puts FluidUI content in Wails windows. An application opens one with
`app.Window.NewFluidUIWindow`, and `window.Content` is what it shows:

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`window.WithView` reaches the window's `UI`, for settings such as `OnActionError`:

```go
window.Content(hello, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool { /* ... */ return false }
}))
```

The guides are at https://v3.wails.io/experimental/fluidui/. `wails3 init -l` lists the
FluidUI templates.

`NewWindow` and `View` are the layer beneath `NewFluidUIWindow`, for this module's own hosts.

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
