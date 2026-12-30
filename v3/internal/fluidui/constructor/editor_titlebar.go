package constructor

import (
	"image/color"
	"maps"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Off macOS, Constructor's window has no frame of the desktop's: the navbar is its title
// bar. Its empty space moves the window, the application menu is behind a button at its
// start, as a GNOME application's is, and the window's own controls are at its end.
// macOS keeps its menu bar at the top of the screen, and its traffic lights.

const (
	appMenuButton = "editor:app-menu"
	winMinimise   = "editor:window-minimise"
	winMaximise   = "editor:window-maximise"
	winClose      = "editor:window-close"
	navWindowCtl  = 40. // one window control's width
)

// WindowControl is one of the window's own controls, for the host to carry out.
type WindowControl string

const (
	WindowMinimise WindowControl = "minimise"
	WindowMaximise WindowControl = "maximise" // or restore, when it is
	WindowClose    WindowControl = "close"
)

// mountTitleBar adds the menu button and the window's controls, hidden until the top
// bar asks for them.
func (e *Editor) mountTitleBar() error {
	menu, _ := lucide.Lookup("menu")
	if err := e.add(&fluidui.Widget{ID: appMenuButton, Kind: fluidui.DropdownKind, Text: "Menu", Tooltip: "Menu", Variant: fluidui.Ghost, Hidden: true,
		PaintControl: paintIconButton(func() lucide.Icon { return menu }),
		OnEvent: func(ev fluidui.Event) {
			// A pick is a Click with the command; opening a submenu is not one.
			if id, ok := ev.Value.(string); ok && ev.Type == fluidui.Click && id != "" && !strings.HasPrefix(id, "menu:") {
				e.RunMenuCommand(id)
			}
		}}); err != nil {
		return err
	}
	for _, control := range []struct {
		id, icon, tip string
		action        WindowControl
	}{{winMinimise, "minus", "Minimise", WindowMinimise}, {winMaximise, "square", "Maximise", WindowMaximise}, {winClose, "x", "Close", WindowClose}} {
		icon, _ := lucide.Lookup(control.icon)
		action, closing := control.action, control.action == WindowClose
		// Above any dialog, and in reach while one is open, as a desktop's title bar is.
		if err := e.add(&fluidui.Widget{ID: control.id, Kind: fluidui.ButtonKind, Tooltip: control.tip, Variant: fluidui.Ghost, Hidden: true, Guide: true,
			PaintControl: paintWindowControl(icon, closing),
			OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click && e.OnWindowControl != nil {
					e.OnWindowControl(action)
				}
			}}); err != nil {
			return err
		}
	}
	return nil
}

// syncAppMenu gives the menu button the application menu as it is now: each menu a
// submenu, each command with its shortcut, greyed while it does nothing.
func (e *Editor) syncAppMenu() {
	button := e.widgets[appMenuButton]
	if button == nil || button.Hidden {
		return
	}
	states := e.MenuStates()
	if button.Options != nil && maps.Equal(states, e.appMenuStates) {
		return // as it was: the menu keeps its options, and an open one its place
	}
	e.appMenuStates = states
	var options []fluidui.SelectOption
	for _, menu := range AppMenus() {
		var items []fluidui.SelectOption
		for _, command := range menu.Commands {
			if command.Separator && len(items) > 0 {
				items = append(items, fluidui.SelectOption{Kind: fluidui.MenuSeparator})
			}
			label, disabled := command.Label, false
			if state, ok := states[command.ID]; ok {
				label, disabled = state.Label, state.Disabled
			}
			items = append(items, fluidui.SelectOption{Value: command.ID, Label: label, Shortcut: command.shortcutText(), Disabled: disabled})
		}
		options = append(options, fluidui.SelectOption{Value: "menu:" + menu.Label, Label: menu.Label, Children: items})
	}
	button.Options = options
}

// layoutTitleBar places the menu button at the bar's start and the window's controls
// at its end, and says how much room each end now keeps.
func (e *Editor) layoutTitleBar(bounds fluidui.Rect, height float64) (left, right float64) {
	menu := e.widgets[appMenuButton]
	if menu == nil {
		return 0, 0
	}
	menu.Hidden = !e.bar.Menu
	if e.bar.Menu {
		menu.Bounds = fluidui.Rect{X: bounds.X + navInset, Y: bounds.Y + (height-navControl)/2, W: navIcon, H: navControl}
		left = navInset + navIcon + 6
		e.syncAppMenu()
	}
	x := bounds.X + bounds.W
	for _, id := range []string{winClose, winMaximise, winMinimise} {
		w := e.widgets[id]
		w.Hidden = !e.bar.Controls
		if e.bar.Controls {
			x -= navWindowCtl
			w.Bounds = fluidui.Rect{X: x, Y: bounds.Y, W: navWindowCtl, H: height}
		}
	}
	if e.bar.Controls {
		right = bounds.X + bounds.W - x + 6
	}
	return left, right
}

// paintWindowControl is a window control as a desktop draws one: its icon, a quiet
// fill under the pointer, and for close, red.
func paintWindowControl(icon lucide.Icon, closing bool) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		b, t := w.Bounds, r.Theme
		ink := color.Color(t.MutedForeground)
		if s.Hovered || s.Pressed {
			fill := t.Muted
			ink = t.Foreground
			if closing {
				fill, ink = color.NRGBA{R: 0xe8, G: 0x11, B: 0x23, A: 0xff}, color.White
			}
			r.Fill(b, 0, fill)
		}
		if s.Focused {
			r.Border(b.Inset(2), 4, 1, t.Ring)
		}
		_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-15)/2, Y: b.Y + (b.H-15)/2, W: 15, H: 15}, icon, fluidui.IconOptions{Color: ink, StrokeWidth: 1.5, AbsoluteStrokeWidth: true})
		return true
	}
}
