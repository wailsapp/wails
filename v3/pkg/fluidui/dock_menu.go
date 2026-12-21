package fluidui

import (
	"fmt"
	"slices"
)

func (v *dockView) tabMenuID() string { return v.root.ID + "::tab-menu" }

func (v *dockView) tabListButton(id, text string, compact bool) Element {
	e := idButton(id, text).Variant(Ghost).OnClick(func() {
		if err := v.workspace.OpenTabList(id); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	}).WithFlex(FlexStyle{Position: Absolute, Order: 10})
	if compact && v.chrome != nil {
		e.Widget.PaintControl = v.chrome.Control
	}
	label := "Tab list"
	e.Widget.Accessibility = &AccessibilityOptions{Label: &label, Description: "Switch open tabs or reopen closed tabs"}
	e.Widget.Tooltip = "Tab list · open and closed tabs"
	e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	return e
}

// The zero-sized menu owner keeps popup behaviour in the existing menu system.
// It is not a tab stop or an invisible hit target. Its visible invoking button
// owns return focus, including a button outside the workspace.
func (v *dockView) tabListMenu() Element {
	e := idNewContextMenu(v.tabMenuID(), ContextMenuProps{OnAction: v.activateListedTab}).WithFlex(FlexStyle{Position: Absolute, Width: Px(0), Height: Px(0)})
	e.Widget.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return false }}
	return e
}

// OpenTabList opens the workspace's open/closed tab menu below an available
// widget in the same UI. This also supports a persistent application toolbar
// button when every panel is closed. Escape returns focus to the invoking widget.
func (w *DockWorkspace) OpenTabList(anchorID string) error {
	v := w.view
	if v == nil {
		return fmt.Errorf("dock workspace is not mounted")
	}
	anchor := v.ui.byID[anchorID]
	if anchor == nil || !v.ui.available(anchor) {
		return fmt.Errorf("unavailable tab list anchor %q", anchorID)
	}
	menu := v.ui.byID[v.tabMenuID()]
	v.menuGroup = ""
	v.windowMenuActions = make(map[string]func() error)
	options := append(v.tabListOptions(), v.windowMenuOptions()...)
	b := v.ui.screenBounds(anchor)
	// A button-triggered list has a keyboard selection even when opened by
	// pointer. Context-menu placement supplies collision handling and scrolling.
	if err := v.openMenu(options, b.X, b.Y+b.H+4, anchorID); err != nil {
		return err
	}
	menu.PopupBounds.W = 300
	return nil
}

func (v *dockView) tabListOptions() []SelectOption {
	options := []SelectOption{{Kind: MenuLabel, Label: "Open tabs"}}
	for _, group := range dockGroups(v.workspace.layout) {
		if dockGroup(&v.workspace.layout, group.ID) == nil {
			continue
		}
		for _, panel := range group.Tabs {
			option := v.tabListOption(panel)
			if panel == group.Active {
				option.Shortcut = "Active"
			}
			options = append(options, option)
		}
	}
	if len(options) == 1 {
		options = append(options, SelectOption{Kind: MenuLabel, Label: "No open tabs", Disabled: true})
	}
	options = append(options, SelectOption{Kind: MenuSeparator}, SelectOption{Kind: MenuLabel, Label: "Closed tabs"})
	if !slices.ContainsFunc(v.workspace.layout.Hidden, func(h DockHidden) bool { return !h.Unlisted }) {
		options = append(options, SelectOption{Kind: MenuLabel, Label: "No closed tabs", Disabled: true})
	}
	// Recently closed groups first, retaining document order within a group.
	for i := len(v.workspace.layout.Hidden) - 1; i >= 0; i-- {
		if v.workspace.layout.Hidden[i].Unlisted {
			continue
		}
		for _, panel := range v.workspace.layout.Hidden[i].Group.Tabs {
			option := v.tabListOption(panel)
			option.Shortcut = "Reopen"
			options = append(options, option)
		}
	}
	return options
}

func (v *dockView) tabListOption(id string) SelectOption {
	panel := v.workspace.panels[id]
	title := panel.Title
	if title == "" {
		title = id
	}
	return SelectOption{Value: id, Label: title, Icons: IconSlots{Leading: panel.Icon}}
}

func (v *dockView) activateListedTab(panel string) {
	var err error
	if action := v.windowMenuActions[panel]; action != nil {
		if err = action(); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		return
	}
	if dockLocate(&v.workspace.layout, panel) == nil {
		err = v.workspace.Reopen(panel)
	} else {
		err = v.workspace.Select(panel)
	}
	if err != nil {
		v.ui.emit(v.root, DockError, err)
		return
	}
	if v.workspace.view == v {
		if trigger := v.panels[panel].trigger; trigger != nil && v.ui.available(trigger) {
			v.ui.setFocus(trigger, true)
		}
	}
}
