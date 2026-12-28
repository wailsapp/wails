package fluidui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The actions every panel header offers, as DockPanel.Pins and Pin name them.
// Which of them a panel's menu shows depends on where the panel is.
const (
	DockActionFloat      = "float"       // Float, or Dock when floating
	DockActionMaximize   = "maximize"    // Maximize or Restore
	DockActionWindow     = "window"      // Open in window
	DockActionMove       = "move"        // Move to, a list of the other groups
	DockActionTabs       = "tabs"        // Tabs, open and closed
	DockActionClose      = "close"       // Close the tab, or a detached window
	DockActionCloseGroup = "close-group" // Close every closable tab in the group
	DockActionAutoHide   = "auto-hide"   // Auto-hide, for a docked group
	DockActionKeepOpen   = "keep-open"   // Keep open, while auto-hidden
)

func dockBuiltinAction(id string) bool {
	switch id {
	case DockActionFloat, DockActionMaximize, DockActionWindow, DockActionMove, DockActionTabs, DockActionClose, DockActionCloseGroup, DockActionAutoHide, DockActionKeepOpen:
		return true
	}
	return false
}

// DockAction is one command in a panel's header menu, which the person can pin to
// the header as a button. ID is unique within the panel and is what a saved layout
// remembers. Run is called on the UI goroutine; an error arrives as a DockError.
type DockAction struct {
	ID, Label string
	Icon      lucide.Icon
	Shortcut  string
	// Disabled and Checked are asked each time the action is shown.
	Disabled, Checked func() bool
	Run               func() error
	// Last lists the action after the built-in ones, for one that reaches beyond
	// the panel. Others come first.
	Last bool
}

// dockCommand is an action as it stands for one panel. Children make it a submenu.
type dockCommand struct {
	action   DockAction
	disabled bool
	checked  bool
	toggle   bool // a tick says which way it is: Checked says nothing without one
	children func() []SelectOption
}

func dockCommandOf(action DockAction) dockCommand {
	return dockCommand{action: action, disabled: action.Disabled != nil && action.Disabled(), checked: action.Checked != nil && action.Checked()}
}

// commands lists what applies to a group's selected tab, in menu order.
func (v *dockView) commands(group *DockNode) []dockCommand {
	w := v.workspace
	panel := w.panels[group.Active]
	var list []dockCommand
	for _, action := range panel.Actions {
		if !action.Last {
			list = append(list, dockCommandOf(action))
		}
	}
	builtin := func(id, label string, icon lucide.Icon, run func() error) *dockCommand {
		list = append(list, dockCommand{action: DockAction{ID: id, Label: label, Icon: icon, Run: run}})
		return &list[len(list)-1]
	}
	floating := w.Floating(group.Active)
	fixed := panel.Fixed
	switch {
	case fixed:
		// Where the layout puts it, it stays: only its size and its tabs are its own.
	case floating:
		builtin(DockActionFloat, "Dock", lucide.PanelTop, func() error { return w.Redock(group.Active) })
	default:
		builtin(DockActionFloat, "Float", lucide.PictureInPicture2, func() error { return w.FloatGroup(group.ID, Rect{}) })
	}
	if v.maximized(group.ID) {
		builtin(DockActionMaximize, "Restore", lucide.Minimize2, func() error { return w.ToggleMaximize(group.ID) }).action.Shortcut = "Ctrl+Shift+Enter"
	} else {
		builtin(DockActionMaximize, "Maximise", lucide.Maximize2, func() error { return w.ToggleMaximize(group.ID) }).action.Shortcut = "Ctrl+Shift+Enter"
	}
	if !floating && !fixed {
		on := !group.AutoHide
		auto := builtin(DockActionAutoHide, "Auto-hide", lucide.PanelRightClose, func() error { return w.SetAutoHide(group.Active, on) })
		auto.checked, auto.toggle = group.AutoHide, true
		// A group on its own has no neighbours to give its space to.
		auto.disabled = w.layout.Frame == group.ID || dockParent(w.layout.Root, group.ID) == nil
		if _, folded := v.placed.Strips[group.ID]; folded {
			id := group.ID
			keep := builtin(DockActionKeepOpen, "Keep open", lucide.Pin, func() error { return v.keepOpen(id) })
			keep.checked, keep.toggle = v.reveals[id] != nil && v.reveals[id].kept, true
		}
	}
	if actions := w.WindowActions; actions != nil && actions.Detach != nil && !fixed {
		window := builtin(DockActionWindow, "Open in window", lucide.ExternalLink, func() error { return actions.Detach(group.Active, DockWindowWorkspace) })
		window.disabled = !w.canDetach([]string{group.Active})
	}
	if v.hasOtherGroups(group) && !fixed {
		builtin(DockActionMove, "Move to", lucide.Move, nil).children = func() []SelectOption { return v.moveOptions(group) }
	}
	builtin(DockActionTabs, "Tabs", lucide.List, nil).children = v.tabListOptions
	compact := w.WindowMode() == DockWindowCompact && w.WindowActions != nil && w.WindowActions.Close != nil
	switch {
	case compact:
		builtin(DockActionClose, "Close window", lucide.X, w.WindowActions.Close)
	case !panel.Unclosable:
		builtin(DockActionClose, "Close", lucide.X, func() error { return w.Close(group.Active) })
	}
	closable := 0
	for _, id := range group.Tabs {
		if !w.panels[id].Unclosable {
			closable++
		}
	}
	if closable > 1 {
		builtin(DockActionCloseGroup, "Close all tabs", lucide.CircleX, func() error { return w.CloseGroup(group.ID) })
	}
	for _, action := range panel.Actions {
		if action.Last {
			list = append(list, dockCommandOf(action))
		}
	}
	return list
}

func (v *dockView) maximized(id string) bool {
	if v.workspace.layout.Frame == id {
		return true
	}
	for _, floating := range v.workspace.layout.Floating {
		if floating.Group.ID == id {
			return floating.PreviousBounds != nil
		}
	}
	return false
}

func (v *dockView) hasOtherGroups(group *DockNode) bool {
	for _, other := range dockGroups(v.workspace.layout) {
		if other.ID != group.ID && dockGroup(&v.workspace.layout, other.ID) != nil {
			return true
		}
	}
	return false
}

// moveOptions lists the other groups, so that docking has a way from the keyboard.
func (v *dockView) moveOptions(group *DockNode) []SelectOption {
	var options []SelectOption
	for _, other := range dockGroups(v.workspace.layout) {
		if other.ID == group.ID || dockGroup(&v.workspace.layout, other.ID) == nil {
			continue
		}
		name := v.tabListOption(other.Active).Label
		target := other.ID
		options = append(options, v.menuItem(name, func() error {
			return v.workspace.Dock(group.Active, DockTarget{Node: target, Edge: DockCenter, Index: -1})
		}))
	}
	return options
}

// menuItem registers an action behind a menu value.
func (v *dockView) menuItem(label string, action func() error) SelectOption {
	value := fmt.Sprintf("%s::action:%d", v.root.ID, len(v.windowMenuActions))
	for v.workspace.panels[value].ID != "" {
		value += ":"
	}
	v.windowMenuActions[value] = action
	return SelectOption{Value: value, Label: label}
}

// panelMenuOptions builds a group's menu: its panel's actions and the built-ins,
// then the means of pinning any of them.
func (v *dockView) panelMenuOptions(group *DockNode) []SelectOption {
	v.windowMenuActions = make(map[string]func() error)
	commands := v.commands(group)
	var options, pins []SelectOption
	pinned := v.workspace.Pins(group.Active)
	for i, command := range commands {
		// Actions of the same kind stay together.
		if i > 0 && dockBuiltinAction(command.action.ID) != dockBuiltinAction(commands[i-1].action.ID) || command.action.ID == DockActionClose && i > 0 {
			options = append(options, SelectOption{Kind: MenuSeparator})
		}
		option := SelectOption{Label: command.action.Label, Icons: IconSlots{Leading: command.action.Icon}, Shortcut: command.action.Shortcut, Disabled: command.disabled, Checked: command.checked}
		if command.children != nil {
			option.Value, option.Children = fmt.Sprintf("%s::submenu:%s", v.root.ID, command.action.ID), command.children()
		} else {
			option = v.commandItem(option, command.action.Run)
		}
		if command.toggle {
			option.Kind = MenuCheckbox
		}
		options = append(options, option)
		id := command.action.ID
		panel := group.Active
		toggle := v.menuItem(command.action.Label, func() error {
			if slices.Contains(v.workspace.Pins(panel), id) {
				return v.workspace.Unpin(panel, id)
			}
			return v.workspace.Pin(panel, id)
		})
		toggle.Kind, toggle.Checked, toggle.Icons = MenuCheckbox, slices.Contains(pinned, id), IconSlots{Leading: command.action.Icon}
		pins = append(pins, toggle)
	}
	options = append(options, v.windowMenuOptions()...)
	return append(options, SelectOption{Kind: MenuSeparator}, SelectOption{Value: v.root.ID + "::submenu:pins", Label: "Pin to header", Icons: IconSlots{Leading: lucide.Pin}, Children: pins})
}

func (v *dockView) commandItem(option SelectOption, run func() error) SelectOption {
	item := v.menuItem(option.Label, run)
	option.Value = item.Value
	return option
}

// OpenPanelMenu opens the header menu of a panel's group under an available
// widget, as the group's "⋯" button does.
func (w *DockWorkspace) OpenPanelMenu(panel, anchorID string) error {
	v := w.view
	if v == nil {
		return fmt.Errorf("dock workspace is not mounted")
	}
	group := dockLocate(&w.layout, panel)
	anchor := v.ui.byID[anchorID]
	if group == nil || anchor == nil || !v.ui.available(anchor) {
		return fmt.Errorf("unavailable panel menu for %q", panel)
	}
	b := v.ui.screenBounds(anchor)
	v.menuGroup = group.ID
	if err := v.openMenu(v.panelMenuOptions(group), b.X, b.Y+b.H+4, anchorID); err != nil {
		return err
	}
	// The menu ends where its button does, at the strip's end: a menu opens 2 px beside
	// the point it is opened at.
	if opened, menu := v.ui.selectMenu, v.ui.byID[v.tabMenuID()]; opened != nil && opened.owner == menu.ID {
		if x := b.X + b.W - v.ui.selectBounds(menu).W - 2; x >= 0 {
			opened.anchorX = x
		}
	}
	return nil
}

const dockMenuWidth = 240.

func (v *dockView) openMenu(options []SelectOption, x, y float64, returnFocus string) error {
	menu := v.ui.byID[v.tabMenuID()]
	if !v.ui.available(menu) {
		return fmt.Errorf("dock workspace is unavailable")
	}
	menu.Options = options
	menu.PopupBounds.W = dockMenuWidth
	v.ui.openMenuState(menu, &selectMenu{owner: menu.ID, context: true, anchorX: x, anchorY: y, returnFocus: returnFocus})
	if opened := v.ui.selectMenu; opened != nil && opened.owner == menu.ID {
		for i, option := range menu.Options {
			if optionSelectable(option) {
				opened.active = i
				break
			}
		}
	}
	return nil
}

// headerContextMenu is the secondary button, or Shift+F10, in a header. A tab
// selects itself first, so the menu that opens belongs to the tab.
func (v *dockView) headerContextMenu(target *Widget, x, y float64, keyboard bool) bool {
	if !v.inHeader(target) {
		return false
	}
	panel := ""
	for id, widgets := range v.panels {
		if widgets.trigger == target {
			panel = id
		}
	}
	id := v.headerGroup(target)
	if id == "" {
		return false
	}
	if panel != "" {
		if err := v.workspace.Select(panel); err != nil {
			v.ui.emit(v.root, DockError, err)
			return true
		}
	}
	group := dockGroup(&v.workspace.layout, id)
	if group == nil {
		return false
	}
	returnFocus := v.ui.focused
	if keyboard {
		b := v.ui.screenBounds(target)
		x, y = b.X+b.W/2, b.Y+b.H
	}
	v.menuGroup = id
	if err := v.openMenu(v.panelMenuOptions(group), x, y, returnFocus); err != nil {
		v.ui.emit(v.root, DockError, err)
	}
	return true
}

// headerGroup finds the group a header widget belongs to.
func (v *dockView) headerGroup(w *Widget) string {
	for id, root := range v.groups {
		if v.ui.descendant(w, root.ID) {
			return id
		}
	}
	return ""
}

func (v *dockView) isHeaderControl(w *Widget) bool {
	return w.component != nil && w.component.headerControl || v.inHeaderSlot(w)
}

func (v *dockView) menuButton(node string) Element {
	id := v.controlID(node, "menu")
	e := idButton(id, "").Variant(Ghost).OnClick(func() {
		group := dockGroup(&v.workspace.layout, node)
		if group == nil {
			return
		}
		if err := v.workspace.OpenPanelMenu(group.Active, id); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	}).WithFlex(FlexStyle{Position: Absolute, Order: 10})
	e.Widget.PaintControl = v.chrome.Control
	e.Widget.Icons = IconSlots{Leading: lucide.Ellipsis}
	e.Widget.component = &componentHooks{headerControl: true}
	label := "Panel menu"
	e.Widget.Accessibility = &AccessibilityOptions{Label: &label, Description: "Float, dock, maximise, close and pin this panel's actions"}
	e.Widget.Tooltip = "Panel menu"
	e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	return e
}

func (v *dockView) pinButton(node, action string) Element {
	e := idButton(v.controlID(node, "pin:"+action), "").Variant(Ghost).OnClick(func() {
		if err := v.runPinned(node, action); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	}).WithFlex(FlexStyle{Position: Absolute, Order: 10})
	e.Widget.PaintControl = v.chrome.Control
	e.Widget.component = &componentHooks{headerControl: true}
	e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	return e
}

func (v *dockView) runPinned(node, action string) error {
	group := dockGroup(&v.workspace.layout, node)
	if group == nil {
		return fmt.Errorf("unknown dock group %q", node)
	}
	for _, command := range v.commands(group) {
		if command.action.ID != action {
			continue
		}
		if command.children != nil {
			id := v.controlID(node, "pin:"+action)
			anchor := v.ui.screenBounds(v.ui.byID[id])
			v.windowMenuActions = make(map[string]func() error)
			v.menuGroup = node
			return v.openMenu(command.children(), anchor.X, anchor.Y+anchor.H+4, id)
		}
		return command.action.Run()
	}
	return fmt.Errorf("panel %q has no action %q", group.Active, action)
}

// Pins lists the actions a panel shows as header buttons.
func (w *DockWorkspace) Pins(panel string) []string {
	if pins, ok := w.layout.Pins[panel]; ok {
		return slices.Clone(pins)
	}
	return slices.Clone(w.panels[panel].Pins)
}

// Pin shows an action as a button in the panel's header. It is kept in the layout.
func (w *DockWorkspace) Pin(panel, action string) error {
	pins := w.Pins(panel)
	if w.panels[panel].ID == "" || strings.TrimSpace(action) == "" {
		return fmt.Errorf("cannot pin %q to dock panel %q", action, panel)
	}
	if slices.Contains(pins, action) {
		return nil
	}
	return w.setPins(panel, append(pins, action))
}

// Unpin takes an action's button back out of the panel's header.
func (w *DockWorkspace) Unpin(panel, action string) error {
	if w.panels[panel].ID == "" {
		return fmt.Errorf("unknown dock panel %q", panel)
	}
	pins := w.Pins(panel)
	index := slices.Index(pins, action)
	if index < 0 {
		return nil
	}
	return w.setPins(panel, slices.Delete(pins, index, index+1))
}

func (w *DockWorkspace) setPins(panel string, pins []string) error {
	layout := w.Layout()
	if layout.Pins == nil {
		layout.Pins = make(map[string][]string)
	}
	if pins == nil {
		pins = []string{}
	}
	layout.Pins[panel] = pins
	return w.commit(layout, DockPinned, []string{panel})
}

// syncPins makes a group's pin buttons those of its selected tab.
func (v *dockView) syncPins(group *DockNode) error {
	commands := v.commands(group)
	var wanted []string
	for _, id := range v.workspace.Pins(group.Active) {
		if slices.ContainsFunc(commands, func(c dockCommand) bool { return c.action.ID == id }) {
			wanted = append(wanted, id)
		}
	}
	root := v.groups[group.ID]
	for _, id := range v.pins[group.ID] {
		if !slices.Contains(wanted, id) {
			if err := v.ui.Remove(v.controlID(group.ID, "pin:"+id)); err != nil {
				return err
			}
		}
	}
	for _, id := range wanted {
		widget := v.ui.byID[v.controlID(group.ID, "pin:"+id)]
		if widget == nil {
			e := v.pinButton(group.ID, id)
			e.Widget.Parent = root.ID
			if err := v.ui.AddTree(e); err != nil {
				return err
			}
			widget = e.Widget
		}
		for _, command := range commands {
			if command.action.ID != id {
				continue
			}
			label := command.action.Label
			widget.Icons, widget.Disabled, widget.Checked, widget.Tooltip = IconSlots{Leading: command.action.Icon}, command.disabled, command.checked, label
			widget.Accessibility = &AccessibilityOptions{Label: &label}
		}
	}
	v.pins[group.ID] = wanted
	return nil
}

// canDetach reports whether panels can be rebuilt in another window. Content moves
// between UIs by recreation, so a panel needs a Recreate to go.
func (w *DockWorkspace) canDetach(panels []string) bool {
	for _, id := range panels {
		panel := w.panels[id]
		if panel.Content.Widget != nil && panel.Recreate == nil {
			return false
		}
	}
	return true
}
