package fluidui

import "slices"

// A panel's toolbar sits in its group's tab strip after the tabs, as in an IDE's tool
// windows: the panel's own actions, one click away, for as long as it is the tab chosen.

const (
	dockToolSize = 26.
	dockToolGap  = 2.
	dockToolRule = 9. // the room a separator takes
)

func dockToolID(id string) string { return "tool:" + id }

// syncToolbar makes a group's toolbar buttons those of its selected tab.
func (v *dockView) syncToolbar(group *DockNode) error {
	var wanted []string
	if panel, ok := v.workspace.panels[group.Active]; ok {
		for _, id := range panel.Toolbar {
			if id == "" || slices.ContainsFunc(panel.Actions, func(a DockAction) bool { return a.ID == id }) {
				wanted = append(wanted, id)
			}
		}
	}
	root := v.groups[group.ID]
	for i, id := range v.tools[group.ID] {
		key := dockToolKey(i, id)
		if !slices.Contains(toolKeys(wanted), key) {
			if err := v.ui.Remove(v.controlID(group.ID, key)); err != nil {
				return err
			}
		}
	}
	for i, id := range wanted {
		key := dockToolKey(i, id)
		if v.ui.byID[v.controlID(group.ID, key)] != nil {
			continue
		}
		var e Element
		if id == "" {
			e = Element{Widget: &Widget{ID: v.controlID(group.ID, key), Kind: CustomKind, Paint: func(r *Renderer, b Rect) {
				r.Fill(Rect{X: b.X + b.W/2, Y: b.Y + 5, W: 1, H: max(0, b.H-10)}, 0, r.Theme.Border)
			}}}
		} else {
			action := id
			node := group.ID
			e = idButton(v.controlID(group.ID, key), "").Variant(Ghost).OnClick(func() {
				if err := v.runTool(node, action); err != nil {
					v.ui.emit(v.root, DockError, err)
				}
			})
			e.Widget.PaintControl = v.chrome.Control
			e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
		}
		e = e.WithFlex(FlexStyle{Position: Absolute, Order: 10})
		e.Widget.component = &componentHooks{headerControl: true}
		e.Widget.Parent = root.ID
		if err := v.ui.AddTree(e); err != nil {
			return err
		}
	}
	v.tools[group.ID] = wanted
	return nil
}

func dockToolKey(index int, id string) string {
	if id == "" {
		return dockToolID("|" + string(rune('a'+index)))
	}
	return dockToolID(id)
}

func toolKeys(ids []string) []string {
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = dockToolKey(i, id)
	}
	return keys
}

func (v *dockView) runTool(group, action string) error {
	node := dockGroup(&v.workspace.layout, group)
	if node == nil {
		return nil
	}
	for _, a := range v.workspace.panels[node.Active].Actions {
		if a.ID == action && a.Run != nil {
			if a.Disabled != nil && a.Disabled() {
				return nil
			}
			return a.Run()
		}
	}
	return nil
}

// toolbarWidth is the room a group's toolbar asks of its tab strip.
func (v *dockView) toolbarWidth(group string) float64 {
	width := 0.
	for _, id := range v.tools[group] {
		if id == "" {
			width += dockToolRule
		} else {
			width += dockToolSize + dockToolGap
		}
	}
	if width > 0 {
		width += 8
	}
	return width
}

// layoutToolbar places a group's toolbar from x, at the header controls' height, and
// gives each button its action's state now. What would pass limit is hidden.
func (v *dockView) layoutToolbar(group string, x, y, limit float64) {
	node := dockGroup(&v.workspace.layout, group)
	if node == nil {
		return
	}
	actions := v.workspace.panels[node.Active].Actions
	for i, id := range v.tools[group] {
		w := v.ui.byID[v.controlID(group, dockToolKey(i, id))]
		if w == nil {
			continue
		}
		width := dockToolSize
		if id == "" {
			width = dockToolRule
		}
		w.Hidden = v.workspace.bare || x+width > limit
		w.Bounds = Rect{X: x, Y: y, W: width, H: dockToolSize}
		x += width
		if id == "" {
			continue
		}
		x += dockToolGap
		for _, a := range actions {
			if a.ID != id {
				continue
			}
			label := a.Label
			if a.Shortcut != "" {
				label += " (" + a.Shortcut + ")"
			}
			w.Icons, w.Tooltip = IconSlots{Leading: a.Icon}, label
			w.Accessibility = &AccessibilityOptions{Label: &a.Label}
			w.Disabled = a.Disabled != nil && a.Disabled()
			w.Checked = a.Checked != nil && a.Checked()
		}
	}
}
