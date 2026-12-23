package fluidui

import "fmt"

// DockWindowMode controls detached window chrome, independently of its content.
type DockWindowMode uint8

const (
	DockWindowWorkspace DockWindowMode = iota
	DockWindowCompact
	// DockWindowContentOnly requires application-supplied window controls.
	DockWindowContentOnly
)

// DockWindowActions connects workspace menus to an optional native window host.
// Callbacks run on the UI thread. Nil callbacks omit their corresponding actions.
type DockWindowActions struct {
	Detach func(panel string, mode DockWindowMode) error
	// DetachGroup does the same for all of a group's tabs together.
	DetachGroup func(group string, mode DockWindowMode) error
	SetMode     func(DockWindowMode) error
	DockBack    func() error
	Close       func() error
	// HiddenWindows is queried each time the Tab list opens.
	HiddenWindows func() []DockHiddenWindow
}

// DockHiddenWindow restores an existing native window with its contents intact.
type DockHiddenWindow struct {
	Title string
	Show  func() error
}

// SinglePanel returns the sole visible panel when there are no splits or floats.
// Closed panels do not prevent compact presentation.
func (w *DockWorkspace) SinglePanel() string {
	root := w.layout.Root
	if root == nil || root.Axis != "" || len(root.Tabs) != 1 || len(w.layout.Floating) != 0 {
		return ""
	}
	return root.Tabs[0]
}

func (w *DockWorkspace) WindowMode() DockWindowMode {
	if w.SinglePanel() == "" {
		return DockWindowWorkspace
	}
	return w.windowMode
}

// SetWindowMode changes chrome without recreating content. More than one visible
// panel always retains the tab strip and group controls.
func (w *DockWorkspace) SetWindowMode(mode DockWindowMode) error {
	if mode > DockWindowContentOnly {
		return fmt.Errorf("unknown workspace window mode %d", mode)
	}
	w.windowMode = mode
	if w.view != nil {
		w.view.sync()
	}
	return nil
}

// WindowDragAt identifies the compact header's title and unused space. Header
// controls, menus, overlays and content are excluded from native window moves.
func (w *DockWorkspace) WindowDragAt(x, y float64) bool {
	v := w.view
	if v == nil || w.WindowMode() != DockWindowCompact || v.ui.selectMenu != nil || len(v.ui.overlays) != 0 {
		return false
	}
	hit := v.ui.hit(x, y)
	if hit == nil || !v.ui.available(hit) {
		return false
	}
	panel := v.panels[w.SinglePanel()]
	group := v.groups[w.layout.Root.ID]
	return hit == panel.trigger || hit.ID == group.ID+"::list"
}

func (v *dockView) paintWindowTitle(r *Renderer, w *Widget, state ControlState) bool {
	if v.chrome != nil && v.chrome.WindowTitle != nil {
		return v.chrome.WindowTitle(r, w, state)
	}
	r.DrawIconLabel(w.Bounds.Inset(8), w.Text, w.Icons, TextProps{Size: 13, Weight: 500}, r.Theme.Foreground)
	return true
}

func (v *dockView) layoutWindowHeader(id string, bounds Rect) {
	mode := v.workspace.WindowMode()
	if mode == DockWindowWorkspace {
		return
	}
	list := v.ui.byID[v.groups[id].ID+"::list"]
	if add := v.ui.byID[v.controlID(id, "add")]; add != nil {
		add.Hidden = true
	}
	for _, control := range v.headerControls(id) {
		control.Hidden = mode == DockWindowContentOnly || control.ID != v.controlID(id, "menu")
	}
	if mode == DockWindowCompact {
		unit := min(32., bounds.W/4)
		menu := v.ui.byID[v.controlID(id, "menu")]
		menu.Bounds = Rect{X: 4, Y: (list.Bounds.H - 26) / 2, W: max(0, unit-2), H: 26} // at the start, as in a group's header
		trigger := v.panels[v.workspace.SinglePanel()].trigger
		trigger.Bounds = Rect{X: unit + 4, W: max(0, bounds.W-unit-8), H: list.Bounds.H}
		trigger.PaintControl = v.paintWindowTitle
	}
	if button := v.ui.byID[v.panels[v.workspace.SinglePanel()].trigger.ID+"::tabx"]; button != nil {
		button.Hidden = true
	}
}

func (v *dockView) windowMenuOptions() []SelectOption {
	actions := v.workspace.WindowActions
	if actions == nil {
		return nil
	}
	item := v.menuItem
	var options []SelectOption
	if actions.SetMode != nil {
		for _, mode := range []DockWindowMode{DockWindowWorkspace, DockWindowCompact} {
			label := "Workspace mode"
			if mode == DockWindowCompact {
				label = "Compact mode"
			}
			option := item(label, func() error { return actions.SetMode(mode) })
			option.Disabled = mode == DockWindowCompact && v.workspace.SinglePanel() == ""
			if v.workspace.WindowMode() == mode {
				option.Shortcut = "Current"
			}
			options = append(options, option)
		}
	}
	if actions.DockBack != nil {
		options = append(options, item("Return to workspace", actions.DockBack))
	}
	if actions.Detach != nil {
		var panels []SelectOption
		for _, group := range dockGroups(v.workspace.layout) {
			if dockGroup(&v.workspace.layout, group.ID) == nil {
				continue
			}
			for _, id := range group.Tabs {
				panel := item(v.tabListOption(id).Label, nil)
				panel.Children = []SelectOption{
					item("Detach as Compact Window", func() error { return actions.Detach(id, DockWindowCompact) }),
					item("Detach as Workspace", func() error { return actions.Detach(id, DockWindowWorkspace) }),
				}
				panels = append(panels, panel)
			}
		}
		if len(panels) > 0 {
			submenu := item("Detach tab", nil)
			submenu.Children = panels
			options = append(options, submenu)
		}
	}
	if actions.HiddenWindows != nil {
		var hidden []SelectOption
		for _, window := range actions.HiddenWindows() {
			hidden = append(hidden, item(window.Title, window.Show))
		}
		if len(hidden) > 0 {
			submenu := item("Hidden windows", nil)
			submenu.Children = hidden
			options = append(options, submenu)
		}
	}
	if len(options) > 0 {
		options = append([]SelectOption{{Kind: MenuSeparator}, {Kind: MenuLabel, Label: "Window"}}, options...)
	}
	return options
}
