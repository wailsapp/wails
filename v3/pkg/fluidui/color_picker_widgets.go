package fluidui

// Widgets returns parent-before-child definitions for AddTree or Replace. The
// first widget is a flex container whose position/width may be changed by the
// caller. Bind each ColorPicker instance to only one mounted tree at a time.
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget {
	p.app, p.id = app, id
	root := &Widget{ID: id, Parent: parent, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(260), Height: Px(p.height()), Padding: AllEdges(12), Gap: 8}}
	if !p.options.Compact {
		return append([]*Widget{root}, p.body(id, ":hex")...)
	}
	root.Flex = &FlexStyle{Direction: Row, Width: Px(260), Height: Px(32), Gap: 8}
	swatch := &Widget{ID: id + ":swatch", Parent: id, Kind: CustomKind, Flex: &FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}, Tooltip: "Choose colour", Paint: p.paintSwatch, OnPointer: func(e PointerEvent) bool {
		if e.Phase == PointerRelease && e.Bounds.Contains(e.X, e.Y) {
			p.open()
		}
		return true
	}, OnKey: func(key Key, mods Modifiers) bool {
		if key == KeyEnter || key == KeySpace {
			p.open()
			return true
		}
		return false
	}}
	cursor := CursorPointer
	swatch.CursorOverride = &cursor
	hex := p.hexField(id, ":hex")
	hex.Flex.Grow, hex.Flex.NoShrink = 1, false // the row is narrower than a field's own width
	popup := &Widget{ID: id + ":popover", Parent: id, Kind: PopoverKind, Bounds: Rect{W: 260, H: p.height() + 2}}
	viewport := &Widget{ID: id + ":viewport", Parent: popup.ID, Kind: ScrollAreaKind, Bounds: Rect{X: 1, Y: 1, W: 258, H: p.height()}}
	body := &Widget{ID: id + ":body", Parent: viewport.ID, Kind: FlexKind, Bounds: Rect{W: 258, H: p.height()}, Flex: &FlexStyle{Direction: Column, Width: Percent(100), Height: Px(p.height()), Padding: AllEdges(12), Gap: 8}}
	return append([]*Widget{root, swatch, hex, popup, viewport, body}, p.body(body.ID, ":popup-hex")...)
}

func (p *ColorPicker) height() float64 {
	if p.options.Alpha {
		return 276
	}
	return 242
}

func (p *ColorPicker) body(parent, hexSuffix string) []*Widget {
	var widgets []*Widget
	for _, field := range []struct {
		name, tooltip string
		height        float64
	}{
		{"sv", "Saturation and brightness · arrow keys adjust, Shift for larger steps", 144},
		{"hue", "Hue · arrow keys adjust, Home/End select range endpoints", 26},
		{"alpha", "Opacity · arrow keys adjust, Home/End select transparent/opaque", 26},
	} {
		if field.name == "alpha" && !p.options.Alpha {
			continue
		}
		cursor := CursorCrosshair
		widgets = append(widgets, &Widget{ID: p.id + ":" + field.name, Parent: parent, Kind: CustomKind, CursorOverride: &cursor, Tooltip: field.tooltip, Flex: &FlexStyle{Height: Px(field.height), NoShrink: true}, Paint: func(r *Renderer, b Rect) { p.paintField(r, b, field.name) }, OnPointer: func(e PointerEvent) bool { return p.pointer(field.name, e) }, OnKey: func(key Key, mods Modifiers) bool { return p.key(field.name, key, mods) }})
	}
	return append(widgets, p.hexField(parent, hexSuffix))
}

func (p *ColorPicker) hexField(parent, suffix string) *Widget {
	id := p.id + suffix
	label := "Hex colour" // a tooltip is never an accessible name
	return &Widget{ID: id, Parent: parent, Kind: InputKind, Text: FormatHexColor(p.color, p.options.Alpha), Tooltip: label, Placeholder: "#rrggbb", Accessibility: &AccessibilityOptions{Label: &label}, Flex: &FlexStyle{Height: Px(32), NoShrink: true}, OnEvent: func(e Event) {
		switch e.Type {
		case Focus:
			p.hexEditing = id
		case Change:
			p.editHex(id, e.Value.(string))
		case Commit:
			p.commitHex()
		case Blur:
			p.commitHex()
			p.hexEditing = ""
			p.syncHex()
		}
	}}
}

func (p *ColorPicker) editHex(id, text string) {
	value, valid := ParseHexColor(text)
	p.hexInvalid = !valid
	if p.app != nil {
		if w := p.app.byID[id]; w != nil {
			w.Invalid = !valid
		}
	}
	if !valid {
		return
	}
	if !p.options.Alpha {
		value.A = 255
	}
	h, s, v := colorHSV(value)
	if s > 0 {
		p.hue = h
	}
	p.sat, p.val = s, v
	p.change(value)
}

func (p *ColorPicker) commitHex() {
	if !p.hexInvalid {
		p.commit()
		return
	}
	h, s, v := colorHSV(p.committed)
	p.hue, p.sat, p.val = h, s, v
	p.change(p.committed)
}

// Open shows a Compact picker's popover below its swatch (or closes it).
func (p *ColorPicker) Open() { p.open() }

func (p *ColorPicker) open() {
	if p.app == nil {
		return
	}
	popup := p.app.byID[p.id+":popover"]
	anchor := p.app.byID[p.id]
	if popup == nil || anchor == nil || !p.app.available(anchor) {
		return
	}
	if popup.Open {
		_ = p.app.CloseOverlay(popup.ID)
		return
	}
	// It floats over what is around it, its right edge on the row's, so that in a
	// narrow panel at the window's edge it opens inward and never out of view.
	row := p.app.screenBounds(anchor)
	b := Rect{X: row.X + row.W - 260, Y: row.Y + row.H + 4, W: 260, H: p.height() + 2}
	view := p.app.Viewport
	if view.W > 0 && view.H > 0 {
		b.W, b.H = min(b.W, max(0, view.W-16)), min(b.H, max(0, view.H-16))
		b.X = clamp(b.X, view.X+8, view.X+view.W-8-b.W)
		if b.Y+b.H > view.Y+view.H-8 {
			b.Y = max(view.Y+8, row.Y-4-b.H)
		}
	}
	origin := p.app.worldBounds(anchor)
	popup.Bounds = Rect{X: b.X - origin.X, Y: b.Y - origin.Y, W: b.W, H: b.H}
	popup.preferred = popup.Bounds // layout places an overlay where it was asked to be
	p.app.byID[p.id+":viewport"].Bounds = Rect{X: 1, Y: 1, W: max(0, b.W-2), H: max(0, b.H-2)}
	_ = p.app.Layout(p.app.Viewport)
	_ = p.app.OpenOverlay(popup.ID)
	p.app.FocusWidget(p.id + ":sv")
}

// Element is the picker as an element to place in a tree like any other, with id as its
// ID; the picker binds to the UI the tree is added to. Like Widgets, it is for one
// mounted tree at a time.
func (p *ColorPicker) Element(id string) Element {
	widgets := p.Widgets(nil, id, "")
	elements := make(map[string]*Element, len(widgets))
	for _, w := range widgets {
		elements[w.ID] = &Element{Widget: w}
	}
	// Parents come before their children, so each child is complete before it is added.
	for i := len(widgets) - 1; i > 0; i-- {
		w := widgets[i]
		parent := elements[w.Parent]
		parent.Children = append([]Element{*elements[w.ID]}, parent.Children...)
	}
	root := *elements[id]
	root.Widget.Parent = ""
	return mounted(root, p, func(ui *UI) { p.app = ui }, nil)
}
