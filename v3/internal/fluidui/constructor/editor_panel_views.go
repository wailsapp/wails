package constructor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// A panel that can show more than one thing, as the Library its components or the
// page's layers, says which in its header: a drop-down there, with the panel's name,
// takes the place of its title, as an IDE's tool window chooses its view.

// panelViewID is the drop-down in a panel's header.
func panelViewID(panel string) string { return "panel-view:" + panel }

// panelView is one of the things a panel can show.
type panelView struct {
	value, label, icon string
}

// mountPanelViews puts the drop-down in a panel's header, choosing chosen, and calls
// change with the value of another chosen there. It does nothing without a header.
func (e *Editor) mountPanelViews(panel string, views []panelView, chosen string, change func(string)) error {
	header := e.Workspace.HeaderID(panel)
	if header == "" || e.widgets[panelViewID(panel)] != nil {
		return nil
	}
	options := make([]fluidui.SelectOption, len(views))
	icons := map[string]lucide.Icon{}
	for i, v := range views {
		options[i] = fluidui.SelectOption{Value: v.value, Label: v.label}
		icons[v.value], _ = lucide.Lookup(v.icon)
	}
	width := 0.
	for _, v := range views {
		width = max(width, e.naturalWidth(fluidui.ButtonKind, v.label))
	}
	viewName := "Show in this panel"
	w := &fluidui.Widget{ID: panelViewID(panel), Parent: header, Kind: fluidui.SelectKind, Options: options, Choice: chosen, Tooltip: "Show something else here", Accessibility: &fluidui.AccessibilityOptions{Label: &viewName},
		// Short of room, beside tabs, it gives way to its icon and chevron.
		Flex: &fluidui.FlexStyle{Basis: fluidui.Px(width + 30), Height: fluidui.Px(26), Shrink: 1, MinWidth: fluidui.Px(44)},
		PaintControl: func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
			return paintPanelView(r, w, s, icons[w.Choice])
		},
		OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				if value, ok := ev.Value.(string); ok {
					change(value)
				}
			}
		}}
	return e.add(w)
}

// choosePanelView shows a view as if it were chosen in the drop-down.
func (e *Editor) choosePanelView(panel, value string) {
	if w := e.widgets[panelViewID(panel)]; w != nil {
		w.Choice = value
	}
}

// paintPanelView is the drop-down as the panel's title: its icon, its name, and a
// chevron that says there is more.
func paintPanelView(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState, icon lucide.Icon) bool {
	b, t := w.Bounds, r.Theme
	if s.Hovered || s.Pressed {
		r.Fill(b, 7, mixInk(t.Card, t.Secondary, .55))
	}
	label := w.Text
	for _, option := range w.Options {
		if option.Value == w.Choice {
			label = option.Label
		}
	}
	chevron, _ := lucide.Lookup("chevron-down")
	if b.W < 90 {
		label = "" // its icon says it, and the menu the rest
	}
	r.DrawIconLabel(fluidui.Rect{X: b.X + 8, Y: b.Y, W: max(0, b.W-30), H: b.H}, label, fluidui.IconSlots{Leading: icon}, fluidui.TextProps{Size: 12, Weight: 600}, t.Foreground)
	_ = r.DrawIcon(fluidui.Rect{X: b.X + b.W - 20, Y: b.Y + b.H/2 - 6, W: 12, H: 12}, chevron, fluidui.IconOptions{Color: t.MutedForeground})
	if s.Focused {
		r.Border(b.Inset(1), 7, 1.5, t.Ring)
	}
	return true
}
