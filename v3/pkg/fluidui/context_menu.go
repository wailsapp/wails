package fluidui

import "fmt"

// ContextMenuKind is an unstyled, focusable region that opens Options with the
// secondary pointer button or Shift+F10. Its children remain ordinary widgets.
// PopupBounds.W/H optionally size the menu; its position always comes from the
// invocation point. Paint can draw the region; otherwise Text supplies a label.
const ContextMenuKind Kind = "context-menu"

// MenuRowKind is a row of an open menu, as Inspect reports it. A menu draws in an
// overlay of its own, so this is the one Kind that no Widget has.
const MenuRowKind Kind = "menu-row"

// OpenContextMenu opens at a viewport point, in logical pixels. The menu prefers
// the right of that point and flips/shifts to remain inside the viewport.
func (ui *UI) OpenContextMenu(id string, x, y float64) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ContextMenuKind || !ui.available(w) {
		return fmt.Errorf("unavailable context menu %q", id)
	}
	if !finite(x) || !finite(y) {
		return fmt.Errorf("context menu coordinates must be finite")
	}
	if w.OptionsAt != nil {
		w.Options = w.OptionsAt(x, y)
	}
	ui.openMenuState(w, &selectMenu{owner: id, context: true, anchorX: x, anchorY: y, returnFocus: ui.focused})
	return nil
}

func (ui *UI) contextMenuAncestor(w *Widget) *Widget {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Kind == ContextMenuKind {
			if ui.available(w) {
				return w
			}
			return nil
		}
		w = ui.byID[w.Parent]
	}
	return nil
}

// componentContextMenu offers the gesture to w's component ancestors.
func (ui *UI) componentContextMenu(w *Widget, x, y float64, keyboard bool) bool {
	for t, depth := w, 0; t != nil && depth <= len(ui.widgets); t, depth = ui.byID[t.Parent], depth+1 {
		if t.component != nil && t.component.contextMenu != nil && ui.available(t) && t.component.contextMenu(ui, w, x, y, keyboard) {
			return true
		}
	}
	return false
}

// SecondaryPointerDown dispatches a desktop context-menu gesture. Secondary
// clicks never activate the primary action of the region or a descendant.
func (ui *UI) SecondaryPointerDown(x, y float64) {
	if !finite(x) || !finite(y) {
		return
	}
	ui.interruptWheelBurst()
	ui.pointerX, ui.pointerY, ui.hasPointer = x, y, true
	if w := ui.tooltipOwner(); w != nil && ui.tooltipContains(w, x, y) {
		return
	}
	ui.focusVisible = false
	ui.CancelPointer()
	// A popup consumes its own secondary clicks, including disabled rows.
	if ui.selectMenu != nil {
		if depth, _ := ui.menuHit(x, y); depth >= 0 {
			return
		}
	}
	if ui.gutterMenu(x, y) {
		return
	}
	if ui.ReportsSecondaryRelease && ui.secondaryDrag(x, y) {
		return
	}
	ui.secondaryMenu(x, y)
}

// secondaryDrag readies a drag of what a secondary press is on, for a component that
// moves things that way, as a workspace's panels by their header.
func (ui *UI) secondaryDrag(x, y float64) bool {
	w := ui.hit(x, y)
	for t, depth := w, 0; t != nil && depth <= len(ui.widgets); t, depth = ui.byID[t.Parent], depth+1 {
		if t.component != nil && t.component.secondaryDrag != nil && ui.available(t) && t.component.secondaryDrag(ui, w, x, y) {
			if ui.drag != nil {
				ui.drag.secondary = true
			}
			return true
		}
	}
	return false
}

// SecondaryPointerUp ends a secondary press. One held and dragged drops what it
// dragged; one let go where it was pressed opens the context menu it would have opened
// at once. Hosts that report it say so with ReportsSecondaryRelease; without them, a
// secondary press opens its menu as it goes down.
func (ui *UI) SecondaryPointerUp(x, y float64) {
	if !finite(x) || !finite(y) {
		return
	}
	d := ui.drag
	if d == nil || !d.secondary {
		return
	}
	if d.active {
		ui.dragPointerMove(x, y)
		ui.finishDrag(false)
		return
	}
	ui.drag = nil
	ui.secondaryMenu(d.startX, d.startY)
}

// secondaryMenu opens the context menu for a secondary press at x, y.
func (ui *UI) secondaryMenu(x, y float64) {
	// Use paint order rather than hit(): disabled descendants still belong to
	// their enabled context region, and overlapping unrelated widgets block it.
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if ui.inert(w) || !ui.visible(w) || !ui.pointVisible(w, x, y) || !ui.containsPoint(w, x, y) {
			continue
		}
		if target := ui.contextMenuAncestor(w); target != nil {
			_ = ui.OpenContextMenu(target.ID, x, y)
			return
		}
		if ui.componentContextMenu(w, x, y, false) {
			return
		}
		if !isDecoration(w.Kind) {
			break
		}
	}
	ui.CloseSelect()
}

func (ui *UI) contextMenuKey(key Key, modifiers Modifiers) bool {
	if key != KeyContextMenu && !(key == KeyF10 && modifiers.Shift) {
		return false
	}
	if modifiers.Control || modifiers.Meta || modifiers.Alt {
		return false
	}
	w := ui.byID[ui.focused]
	target := ui.contextMenuAncestor(w)
	if target == nil {
		return ui.componentContextMenu(w, 0, 0, true)
	}
	ui.focusVisible = true
	b := ui.screenBounds(w)
	_ = ui.OpenContextMenu(target.ID, b.X, b.Y+b.H)
	return true
}

func (ui *UI) drawContextMenuTarget(r *Renderer, w *Widget, s State) {
	r.WithOpacity(s.DisabledOpacity(.5), func() {
		if w.Paint != nil {
			w.Paint(r, w.Bounds)
		} else if w.Text != "" {
			r.Text(w.Bounds, w.Text, 14, 400, r.Theme.Foreground, false)
		}
		if s.Focused && ui.selectMenu == nil {
			r.Border(w.Bounds.Inset(-3), r.Theme.Corner(RadiusMD), 3, alpha(r.Theme.Ring, .5))
		}
	})
}

func (ui *UI) menuNaturalWidth(options []SelectOption, fontSize float64) float64 {
	width := 128.
	for _, option := range options {
		label := float64(len([]rune(option.Label))) * fontSize * ui.TextScale() / 2
		if ui.MeasureWidget != nil {
			label, _ = ui.MeasureWidget(&Widget{Kind: TextKind, Text: option.Label, Size: fontSize})
		}
		padding := 26.
		if option.Inset || option.Kind == MenuCheckbox || option.Kind == MenuRadio {
			padding += 24
		}
		if len(option.Children) > 0 {
			padding += 24
		}
		// An icon takes its own room, beside a check box's when it has both.
		if option.Icons.Leading.Valid() {
			padding += 24
		}
		if option.Icons.Trailing.Valid() {
			padding += 24
		}
		if option.Shortcut != "" {
			padding += 16 + float64(len([]rune(option.Shortcut)))*max(1, fontSize-2)*ui.TextScale()*1.05
		}
		padding += ui.menuDetailWidth(option, fontSize) // menu_detail.go
		width = max(width, label+padding)
	}
	return width
}

func (ui *UI) contextMenuBounds(w *Widget) Rect {
	menu := ui.selectMenu
	width, height := w.PopupBounds.W, w.PopupBounds.H
	if width <= 0 {
		width = ui.menuNaturalWidth(w.Options, ui.menuFontSize(w))
	}
	if height <= 0 {
		height = ui.menuOptionsHeight(w.Options)
	}
	return ui.placeSideMenu(Rect{menu.anchorX, menu.anchorY, 0, 0}, width, height, 2)
}

// Radix ContextMenu/ SubContent use side=right, align=start, zero collision
// padding. Flipping changes the side; shifting keeps the entire panel visible.
func (ui *UI) placeSideMenu(anchor Rect, width, height, gap float64) Rect {
	b := Rect{anchor.X + anchor.W + gap, anchor.Y, max(128, width), height}
	v := ui.Viewport
	if v.W <= 0 || v.H <= 0 {
		return b
	}
	b.W, b.H = min(b.W, v.W), min(b.H, v.H)
	right, left := v.X+v.W-anchor.X-anchor.W-gap, anchor.X-v.X-gap
	if b.W > right && left > right {
		b.X = anchor.X - gap - b.W
	}
	b.X = clamp(b.X, v.X, v.X+v.W-b.W)
	b.Y = clamp(b.Y, v.Y, v.Y+v.H-b.H)
	return b
}

func menuOptionRow(b Rect, options []SelectOption, index int, scroll float64) Rect {
	row := Rect{b.X + 5, b.Y + 5 - scroll, max(0, b.W-10), 0}
	if index < 0 || index >= len(options) {
		return row
	}
	for _, option := range options[:index] {
		row.Y += optionHeight(option)
	}
	row.H = optionHeight(options[index])
	return row
}

func (ui *UI) menuPanelBounds(depth int) Rect {
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	if depth == 0 {
		return ui.selectBounds(w)
	}
	parent := ui.menuPanelBounds(depth - 1)
	options := menu.options(w, depth-1)
	index := menu.levels[depth-1].trigger
	if index < 0 || index >= len(options) {
		return Rect{}
	}
	row := ui.menuOptionRow(parent, options, index, menu.panel(depth-1).scroll)
	width := options[index].SubmenuWidth
	if width <= 0 {
		width = ui.menuNaturalWidth(options[index].Children, ui.menuFontSize(w))
	}
	// A filtered submenu is as tall as the rows it keeps (menu_filter.go).
	return ui.placeSideMenu(row, width, ui.menuOptionsHeight(menu.options(w, depth)), 0)
}

func (ui *UI) menuHit(x, y float64) (depth, index int) {
	menu := ui.selectMenu
	if menu == nil {
		return -1, -1
	}
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		return -1, -1
	}
	ui.trimMenuPath()
	for depth = len(menu.levels); depth >= 0; depth-- {
		b := ui.menuPanelBounds(depth)
		if !b.Contains(x, y) {
			continue
		}
		options := menu.options(w, depth)
		for i, option := range options {
			if optionSelectable(option) && b.Inset(1).Contains(x, y) && ui.menuOptionRow(b, options, i, menu.panel(depth).scroll).Contains(x, y) {
				return depth, i
			}
		}
		return depth, -1
	}
	return -1, -1
}

func (ui *UI) trimMenuPath() {
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	for depth, panel := range menu.levels {
		// A level's rows are as it shows them, filtered (menu_filter.go).
		options := menu.options(w, depth)
		if panel.trigger < 0 || panel.trigger >= len(options) || !optionSelectable(options[panel.trigger]) || len(options[panel.trigger].Children) == 0 {
			ui.trimAnimatedMenu(depth)
			menu.focusDepth = min(menu.focusDepth, depth)
			menu.hoverPending = false
			return
		}
	}
}

func (ui *UI) scrollMenuPanel(depth int, delta float64) {
	menu := ui.selectMenu
	if menu == nil || depth < 0 || depth > len(menu.levels) {
		return
	}
	options := menu.options(ui.byID[menu.owner], depth)
	b := ui.menuPanelBounds(depth)
	panel := menu.panel(depth)
	old := panel.scroll
	panel.scroll = clamp(old+delta, 0, max(0, ui.menuOptionsHeight(options)-b.H))
	// A scrolled-away trigger cannot retain a detached submenu.
	if panel.scroll != old && depth < len(menu.levels) {
		row := ui.menuOptionRow(b, options, menu.levels[depth].trigger, panel.scroll)
		if row.Y < b.Y+5 || row.Y+row.H > b.Y+b.H-5 {
			ui.trimAnimatedMenu(depth)
			menu.focusDepth = min(menu.focusDepth, depth)
		}
	}
}

func (ui *UI) cancelMenuPointer() {
	if ui.selectMenu != nil {
		ui.selectMenu.hoverPending = false
		ui.selectMenu.graceUntil = 0
	}
}

func (ui *UI) openSubmenu(depth, index int, keyboard bool) bool {
	menu := ui.selectMenu
	if menu == nil || depth < 0 || depth > len(menu.levels) {
		return false
	}
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		return false
	}
	options := menu.options(w, depth)
	if index < 0 || index >= len(options) || !optionSelectable(options[index]) || len(options[index].Children) == 0 {
		return false
	}
	changed := menu.panel(depth).active != index
	menu.panel(depth).active = index
	if depth == len(menu.levels) || menu.levels[depth].trigger != index {
		ui.trimAnimatedMenu(depth)
		menu.levels = append(menu.levels, menuPanel{trigger: index, active: -1})
		ui.inheritMenuFilter(w, depth, options[index])
		changed = true
	}
	menu.hoverPending = false
	if keyboard {
		menu.focusDepth = depth + 1
		menu.panel(menu.focusDepth).active = -1
		ui.moveSelect(KeyHome)
		changed = true
	}
	return changed
}

// StepMenus advances the 100ms submenu hover delay using AnimationTime. Adapter
// loops call this while menus are visible; headless tests advance the same clock.
// It reports visible state changes so adapters can invalidate a cached frame.
func (ui *UI) StepMenus() bool {
	menu := ui.selectMenu
	if menu == nil {
		return false
	}
	if !ui.available(ui.byID[menu.owner]) {
		ui.CloseSelect()
		return true
	}
	depthCount := len(menu.levels)
	ui.trimMenuPath()
	changed := len(menu.levels) != depthCount
	for depth := 0; depth <= len(menu.levels); depth++ {
		panel := menu.panel(depth)
		oldScroll, oldCount := panel.scroll, len(menu.levels)
		ui.scrollMenuPanel(depth, 0)
		changed = changed || panel.scroll != oldScroll || len(menu.levels) != oldCount
	}
	if menu.hoverPending && ui.AnimationTime >= menu.hoverAt {
		depth, index := menu.hoverDepth, menu.hoverIndex
		menu.hoverPending = false
		opened := ui.openSubmenu(depth, index, false)
		changed = changed || opened
	}
	return changed
}

func (ui *UI) hoverMenu(x, y float64) {
	menu := ui.selectMenu
	depth, index := ui.menuHit(x, y)
	if menu == nil {
		return
	}
	defer func() { menu.lastX, menu.lastY, menu.hasPointer = x, y, true }()
	// Preserve the highlighted trigger while moving diagonally into its child.
	// The grace triangle lasts 300ms, matching Radix's pointer grace interval.
	if depth >= 0 && depth < len(menu.levels) && index != menu.levels[depth].trigger && menu.hasPointer {
		child := ui.menuPanelBounds(depth + 1)
		parent := ui.menuPanelBounds(depth)
		right := child.X >= parent.X+parent.W/2
		toward := right && x > menu.lastX || !right && x < menu.lastX
		if toward {
			if menu.graceUntil == 0 {
				menu.graceX, menu.graceY, menu.graceUntil = menu.lastX, menu.lastY, ui.AnimationTime+.3
			}
			edge := child.X
			if !right {
				edge = child.X + child.W
			}
			if ui.AnimationTime < menu.graceUntil && pointInMenuTriangle(x, y, menu.graceX, menu.graceY, edge, child.Y-5, child.Y+child.H+5) {
				return
			}
		}
	}
	menu.graceUntil = 0
	if depth < 0 || index < 0 {
		menu.hoverPending = false
		return
	}
	menu.focusDepth = depth
	panel := menu.panel(depth)
	panel.active = index
	if depth < len(menu.levels) && menu.levels[depth].trigger != index {
		ui.trimAnimatedMenu(depth)
	}
	options := menu.options(ui.byID[menu.owner], depth)
	if len(options[index].Children) == 0 || depth < len(menu.levels) {
		menu.hoverPending = false
		return
	}
	if !menu.hoverPending || menu.hoverDepth != depth || menu.hoverIndex != index {
		menu.hoverDepth, menu.hoverIndex, menu.hoverAt, menu.hoverPending = depth, index, ui.AnimationTime+.1, true
	}
}

func pointInMenuTriangle(x, y, startX, startY, edgeX, top, bottom float64) bool {
	if edgeX == startX {
		return false
	}
	t := (x - startX) / (edgeX - startX)
	return t >= 0 && t <= 1 && y >= startY+(top-startY)*t && y <= startY+(bottom-startY)*t
}

func (r *Renderer) menuSubContent(b Rect) {
	// Tailwind shadow-lg: 0 10px 15px -3px /10%, 0 4px 6px -4px /10%.
	r.shadowClip(b, r.Theme.Corner(RadiusMD), true, func() {
		r.shadow(Rect{b.X + 4, b.Y + 8, b.W - 8, b.H - 8}, max(0, r.Theme.Corner(RadiusMD)-4), 6, alpha(rgb(0), .1))
		r.shadow(Rect{b.X + 3, b.Y + 13, b.W - 6, b.H - 6}, max(0, r.Theme.Corner(RadiusMD)-3), 15, alpha(rgb(0), .1))
	})
	r.box(b, r.Theme.Corner(RadiusMD), r.Theme.Popover, r.Theme.Border)
}
