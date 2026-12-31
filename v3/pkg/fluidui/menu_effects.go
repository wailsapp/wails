package fluidui

import "slices"

type menuExit struct {
	owner   string
	box     Rect
	panel   menuPanel
	options []SelectOption
	choice  string
	kind    Kind
	sub     bool
	style   PopupAnimation
	side    popupSide
}

func (ui *UI) startMenuPresence(w *Widget, menu *selectMenu) {
	timing := ui.popupTransition(w)
	menu.presence.step(0, ui.AnimationTime, Transition{})
	// Reopening the same trigger reverses its root fade at its current value.
	for _, exit := range ui.menuExits {
		if exit.owner == w.ID && !exit.sub {
			menu.presence = exit.panel.presence
			break
		}
	}
	ui.menuExits = slices.DeleteFunc(ui.menuExits, func(e menuExit) bool { return e.owner == w.ID })
	menu.presence.step(1, ui.AnimationTime, timing)
}

func (ui *UI) stepMenuEffects() bool {
	changed := false
	if menu := ui.selectMenu; menu != nil {
		w := ui.byID[menu.owner]
		for depth := 0; depth <= len(menu.levels); depth++ {
			p := menu.panel(depth)
			if !p.presence.initialized {
				p.presence.step(0, ui.AnimationTime, Transition{})
			}
			if p.presence.step(1, ui.AnimationTime, ui.popupTransition(w)) {
				changed = true
			}
		}
	}
	for i := range ui.menuExits {
		e := &ui.menuExits[i]
		w := ui.byID[e.owner]
		if w == nil || !ui.available(w) {
			e.panel.presence.value = 0
			changed = true
			continue
		}
		if e.panel.presence.step(0, ui.AnimationTime, ui.popupTransition(w)) {
			changed = true
		}
	}
	ui.menuExits = slices.DeleteFunc(ui.menuExits, func(e menuExit) bool { return e.panel.presence.value <= 0 })
	return changed
}

// keep is the number of submenu levels to retain; -1 also captures the root.
func (ui *UI) captureMenuExits(keep int) {
	menu := ui.selectMenu
	if menu == nil {
		return
	}
	w := ui.byID[menu.owner]
	if ui.popupTransition(w).Duration <= 0 {
		return
	}
	ui.stepMenuEffects()
	for depth := keep + 1; depth <= len(menu.levels); depth++ {
		p := *menu.panel(depth)
		p.presence.step(0, ui.AnimationTime, ui.popupTransition(w))
		if p.presence.value <= 0 {
			continue
		}
		box := ui.menuPanelBounds(depth)
		e := menuExit{owner: menu.owner, box: box, panel: p, options: slices.Clone(menu.options(w, depth)), choice: w.Choice, kind: w.Kind, sub: depth > 0, style: ui.popupStyle(w), side: ui.popupSideFor(w, depth, box)}
		ui.menuExits = append(ui.menuExits, e)
	}
	// A rapid sequence of menus cannot retain an unbounded number of snapshots.
	if len(ui.menuExits) > 32 {
		ui.menuExits = ui.menuExits[len(ui.menuExits)-32:]
	}
}

func (ui *UI) trimAnimatedMenu(keep int) {
	if keep < len(ui.selectMenu.levels) {
		ui.captureMenuExits(keep)
	}
	ui.selectMenu.levels = ui.selectMenu.levels[:keep]
}

func (ui *UI) drawMenuExits(r *Renderer) {
	if len(ui.menuExits) == 0 {
		return
	}
	previousTheme := r.Theme
	defer func() { r.Theme = previousTheme }()
	r.portal(func() {
		for _, e := range ui.menuExits {
			r.Theme = ui.widgetTheme(ui.byID[e.owner], previousTheme)
			if w := ui.byID[e.owner]; w != nil && ui.available(w) {
				r.drawMenuPanel(ui.skin, e.box, e.panel, e.options, e.kind, e.choice, e.sub, -1, ui.menuFontSize(w), e.style, e.side)
			}
		}
	})
}

func (r *Renderer) drawMenuPanel(skin Skin, b Rect, panel menuPanel, options []SelectOption, kind Kind, choice string, sub bool, openIndex int, fontSize float64, entrance PopupAnimation, side popupSide) {
	amount := 1.0
	if panel.presence.initialized {
		amount = panel.presence.value
	}
	if amount <= 0 || b.W <= 0 || b.H <= 0 {
		return
	}
	style := menuLabelStyle
	style.fontSize = fontSize
	// The group's area starts at the viewport origin and reaches 48 px past the
	// panel (headroom for slides). A GPU composition group whose area starts
	// elsewhere drops the text and icons drawn inside it (#441), so the area is
	// anchored at (0, 0) instead of hugging the panel; it is only composed while
	// the panel animates. The grow origin is given relative to this area.
	region := Rect{W: min(16384, b.X+b.W+48), H: min(16384, b.Y+b.H+48)}
	opacity, transform, wipe := popupPose(entrance, side, amount)
	if transform != (Transform{}) {
		transform.OriginX = (b.X + b.W*transform.OriginX) / region.W
		transform.OriginY = (b.Y + b.H*transform.OriginY) / region.H
	}
	if wipe != nil {
		// A wipe sweeps the whole area; start it at the panel's edge nearest
		// the trigger and carry it across the panel as the amount grows.
		var from, extent, across float64 // revealed length / area length
		switch wipe.Angle {
		case 90: // top to bottom
			from, extent, across = b.Y, b.H, region.H
		case 270: // bottom to top
			from, extent, across = 48, b.H, region.H
		case 0: // left to right
			from, extent, across = b.X, b.W, region.W
		default: // 180: right to left
			from, extent, across = 48, b.W, region.W
		}
		wipe.Progress = clamp((from+amount*extent)/across, 0, 1)
	}
	_ = r.WithComposition(region, Composition{Opacity: opacity, Transform: transform, Wipe: wipe}, func() {
		if skin == nil || !skin.PaintMenuSurface(r, b, sub) {
			if sub {
				r.menuSubContent(b)
			} else {
				r.SelectContent(b)
			}
		}
		r.clip(b.Inset(1), max(0, r.Theme.Corner(RadiusMD)-1), func() {
			for i, option := range options {
				state := State{Checked: option.Value == choice, Focused: i == panel.active || i == openIndex, Disabled: option.Disabled}
				row := scaledMenuOptionRow(b, options, i, panel.scroll, r.TextScale())
				if skin != nil && skin.PaintMenuItem(r, MenuItemPaint{Bounds: row, Option: option, State: state, Owner: kind, FontSize: fontSize}) {
					continue
				}
				if kind != SelectKind {
					r.dropdownItem(row, option, state, style)
				} else if len(option.Children) > 0 {
					r.selectSubmenuItem(row, option, state, style) // select_nested.go
				} else {
					r.selectItemWithIcons(row, option.Label, state, option.Icons, style)
				}
			}
		})
	})
}
