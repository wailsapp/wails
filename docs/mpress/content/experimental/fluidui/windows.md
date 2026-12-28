---
title: "Windows"
description: "A second window, how a window looks, web and FluidUI windows together, and what is beyond the window: menus, tray, dialogs and notifications."
slug: "experimental/fluidui/windows"
sourcePath: "experimental/fluidui/windows.md"
---

## A second window

A second window is a second call. Each window has its own widgets and its own IDs, and a
property that two windows bind is the same value in both. Replace `main.go` with this:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	pressed := fluidui.NewProperty(0)
	total := fluidui.Computed(pressed, func(n int) string { return fmt.Sprint("Pressed ", n, " times") })

	app := application.New(application.Options{
		Name: "Windows",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Button", Width: 300, Height: 200,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexColumn(
				fluidui.Button("Press").Do(func() error {
					pressed.Set(pressed.Get() + 1)
					return nil
				}),
				fluidui.Button("One more window").Do(func() error {
					app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
						Title: "Another", Width: 240, Height: 120,
						Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
					})
					return nil
				}),
			).Padding(24).Gap(12)
		}),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Total", Width: 240, Height: 120,
		Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(total).Padding(24) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/windows-light.webp" dark="/assets/fluidui/windows-dark.webp" alt="The first window, with Press and One more window" expand}

### Opening and finding windows

`NewFluidUIWindow` works before `app.Run` and at any time after it, as the **One more window**
button shows. What it returns is a Wails window, so `SetTitle`, `Close` and the rest of
its API are there, as for any Wails window, and `app.Window.GetByName` and `GetAll` find
it. Give it a `Name` to look it up by. `FluidUIWindowOptions` has the fields of
`WebviewWindowOptions` that do not need a web page, with the same names and defaults:
`MinWidth`, `X`, `Frameless`, `Mac` and so on. The default size is Wails's 800 by 600.
`Width` and `Height` are the size of the content on every system, as Constructor draws it:
on Windows, where a web view window's size includes its frame, a FluidUI window opens larger
by its frame and title bar.

### Sizing to content

To size a window to what is in it, set `SizeToContent: true` and leave out the size. It opens
at that size, with nothing to see at any other, and the title bar goes around it. A `Width`
stays fixed and the height is calculated, so text from `fluidui.Text` or `fluidui.NewTypography` wraps
there, unless `.Truncate()` keeps it to one line. `MinWidth` and the like limit the result, and it fits the screen. It happens once, as the window opens, so the window can
be resized as usual. A list asks for its rows, up to 400 pixels high, and a page with nothing
but `Grow` in it has no size to ask for, so it gets the default.

## Give it a background

Any element takes a colour, a gradient or an image behind it, in one line, and theme
colours follow light and dark. [Backgrounds](/experimental/fluidui/backgrounds/) has a whole
program and everything else about them.

## How a window looks

The rest of `FluidUIWindowOptions` works as it does for a web window, with some things to know.

### Moving a window

A window that has no title bar to hold, or has a hidden one, moves by what you mark: call
`.WindowDrag()` on an element, as `--wails-draggable` does on a web page. Controls inside it
still work, and double-clicking it does what double-clicking a title bar does on the
platform. On macOS a hidden-inset title bar leaves the traffic lights over your content, as
on the web, so leave room for them: about 28 pixels at the top, or 52 with a toolbar. A view's
`titlebar` is the same thing.

### See-through windows

On Windows and Linux a see-through window is `BackgroundType:
application.BackgroundTypeTranslucent` or `Transparent`, and on Windows
`Windows.BackdropType` picks Mica or Acrylic. On macOS `BackgroundType` is not what counts:
`Mac.Backdrop`, which can be Liquid Glass, makes it see-through. The page stops being painted, so the backdrop
shows, and your widgets and text are drawn on it as usual. This is the theme's `Background`: it
is cleared unless your theme gives it some transparency of its own, which then tints the
backdrop. Paint what should stay solid, such as a content area, with `fluidui.ColorCard`.

### Sidebars

A `fluidui.NewSidebar` goes the same way, and the `fluid-sidebar` template is a window laid
out like this. Each system does it its own way. The pictures are over a busy background so
that the blur shows: sharp around the window, soft under the sidebar.

@tabs{sync-key="platform"}
[macOS]
A translucent window is the system's frosted glass, and the sidebar is cleared so that the
glass is the sidebar, as in Finder.

@image{src="/assets/fluidui/sidebar-macos.webp" alt="The fluid-sidebar template on macOS over bright stripes, circles and a checkered band: they are sharp around the window and soft coloured shapes under the frosted sidebar, below the traffic lights, beside a solid content area" expand}

[Windows]
A translucent window is the system's frosted glass, Mica, and the sidebar is cleared so
that the glass is the sidebar. Mica takes its colour from the desktop picture rather than
from the windows behind, as the system's own Settings application does.

@image{src="/assets/fluidui/sidebar-windows.webp" alt="The fluid-sidebar template on Windows 11: the sidebar and title bar are Mica, tinted faintly by the desktop picture, beside a white content area" expand}

[Linux]
A translucent window asks the compositor to blur what is behind it, and the sidebar is a
tint of its colour over that blur. KDE Plasma blurs, with GTK 4.24 or newer, as we have
seen on Plasma 6.8. GNOME and an X11 session do not, and there the sidebar is a stronger
tint that lets the desktop show faintly. This is KDE Plasma:

@image{src="/assets/fluidui/sidebar-kde.webp" alt="The fluid-sidebar template on KDE Plasma over bright stripes, circles and a checkered band: they are sharp around the window and blurred into a soft wash under the sidebar, beside a solid content area" expand}

@end

### File drops

With `EnableFileDrop: true` the window takes files dragged from the system's file manager.
`OnFileDrop` on an element hears what lands on it, and `WindowFilesDropped` on the window hears
every drop, with the ID of the element in `DropTargetDetails`.

### Options that do nothing

An option that means nothing here says so in the log rather than doing nothing quietly, and
so do calls such as `ExecJS`.

| Options | On a FluidUI window |
| --- | --- |
| `Mac.Backdrop`, `DisableShadow`, `CornerRadius`, `TitleBar`, `Appearance`, `InvisibleTitleBarHeight`, `WindowLevel`, `CollectionBehavior`, `TabbingMode`, `LiquidGlass`, `WindowClass`, `PanelPreferences` | Work. A frameless window has square corners unless you set `CornerRadius`, where a web one is rounded |
| `Mac.WebviewPreferences`, `Mac.EnableFraudulentWebsiteWarnings` | Web only |
| `Windows.BackdropType`, `DisableIcon`, `Theme`, `CustomTheme`, `DisableFramelessWindowDecorations`, `WindowMask`, `HiddenOnTaskbar`, `Menu`, `DisableMenu`, `ExStyle`, `WindowDidMoveDebounceMS` | Work |
| `Windows.NonClientRegionSupport`, `WebView2CompositionHosting`, `EnableSwipeGestures`, `Permissions`, `GeneralAutofillEnabled`, `PasswordAutosaveEnabled` | Web only |
| `Linux.Menu`, `MenuStyle` | Work |
| `Linux.WebviewGpuPolicy` | Web only |
| `Linux.Icon`, `WindowIsTranslucent`, `WindowDidMoveDebounceMS` | Do nothing on any Linux window today: use the application's icon and `BackgroundType` |

## Web and FluidUI windows together

A web window can sit beside these. `app.Window.NewWithOptions` opens one in the same
application, `app.Event.Emit` reaches both, and `app.Event.On` hears both. Calls that
need a web page, such as `ExecJS` or `SetURL`, do nothing on a FluidUI window and log a warning.

On Linux a web window needs WebKitGTK. `wails3 package` sees the window in your source and
[adds WebKitGTK](/experimental/fluidui/build/#what-linux-packages-ask-for) to the packages.

## Beyond the window

Everything around the window is Wails, so the Wails documentation applies. This is a whole
program with a confirmation, a shortcut, a menu, a tray icon and a file picker:

<!-- compile: beyond -->
```go
package main

import (
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	chosen := fluidui.NewProperty("No file chosen")
	asking := fluidui.NewProperty(false)
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	// A file picker waits for an answer, so it runs in an action.
	choose := func() error {
		path, err := app.Dialog.OpenFile().SetTitle("Open a note").
			AttachToWindow(app.Window.Current()).PromptForSingleSelection()
		if err == nil && path != "" {
			chosen.Set(path)
		}
		return err
	}

	// CloseTarget and CancelID name these, so they have IDs.
	const (
		confirmDialog = "confirm"
		keepButton    = "keep"
	)

	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(chosen).Muted(),
			fluidui.Button("Open").Do(choose),
			fluidui.Button("Delete").Variant(fluidui.Outline).OnClick(func() { asking.Set(true) }),
			fluidui.AlertDialog(
				fluidui.FlexRow(
					fluidui.Button("Keep").ID(keepButton).Variant(fluidui.Outline).CloseTarget(confirmDialog),
					fluidui.Button("Delete").CloseTarget(confirmDialog).
						OnClick(func() { chosen.Set("No file chosen") }),
				),
			).ID(confirmDialog).Title("Forget this file?").Description("The file stays where it is.").
				CancelID(keepButton).BindOpen(asking),
		).Padding(24).Gap(12)
	}

	// CmdOrCtrl is Command on macOS and Control elsewhere.
	app.KeyBinding.Add("CmdOrCtrl+K", func(application.Window) { asking.Set(true) })

	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	menu.AddSubmenu("File").Add("Forget").SetAccelerator("CmdOrCtrl+D").
		OnClick(func(*application.Context) { asking.Set(true) })
	app.Menu.Set(menu)

	tray := app.SystemTray.New()
	tray.SetLabel("Notes")
	tray.SetMenu(menu)

	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", UseApplicationMenu: true,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/beyond-light.webp" dark="/assets/fluidui/beyond-dark.webp" alt="A confirmation dialog, Forget this file?, with Keep and Delete, over the window" expand}

The [updater](/guides/updater/) has a FluidUI window in such an application, in its theme. It
follows light and dark if your windows do, and a theme that you set yourself stays. For a
window of your own, set `updater.WindowNone` and listen to the
[events of the updater](/guides/updater/#events).

### Dialogs, menus and keys

A sole row in an `AlertDialog` is its footer, and `CancelID` is the button that takes focus,
so that Enter does not confirm. A `Dialog` stacks its children and takes a last row of
buttons as its footer. `UseApplicationMenu` puts the menu from `app.Menu.Set` on a window on
Windows and Linux, as it does for a web window, and on macOS the menu is at the top of the
screen anyway. `KeyBinding` works anywhere in the window: `UI.OnKey` hears a key first, and
what a focused field types goes to the field. A dialog that waits for an answer belongs in
an action, and `AttachToWindow` keeps it on top of the window on Linux. A tray icon can open
a FluidUI window too, with `tray.AttachWindow`.

### Binding dialog titles

A title that depends on what the user chose follows a property with `BindTitle`, and
`BindDescription` does the same for the line under it. They work on a `Dialog`,
`AlertDialog`, `Sheet`, `Popover` and hover card, one way, and an open one shows the change
at once:

```go
name := fluidui.NewProperty("gaming-pc")
title := fluidui.Computed(name, func(n string) string { return "Remove " + n + "?" })

fluidui.AlertDialog(keep, remove).BindTitle(title).CancelID(keepButton).BindOpen(asking)
```

Any other kind of element refuses them, as `BindText` refuses what has no text.

### Services

A service goes in `application.Options` as it does in any Wails application, with
`Services: []application.Service{application.NewService(&Store{})}`, and it starts and
stops with the application. Go in a window can call it directly, so it is there for a web
window beside it, or to share a lifecycle.

### Shutting down on macOS

On macOS `app.Run` does not return when the application quits, so close what `main` opened
with `OnShutdown`, not with `defer`. Saves from `fluidui.Keep` and queued actions have finished
by then, or had a few seconds to:

```go
app := application.New(application.Options{
	Name:       "Notes",
	Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	OnShutdown: func() { db.Close() },
})
```

Next: [Themes and skins](/experimental/fluidui/themes/).
