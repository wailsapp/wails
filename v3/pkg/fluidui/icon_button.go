package fluidui

// iconOnly makes a button or toggle show only its icon (the leading one, or else the
// trailing one) on a square, with its label as its tooltip. The label stays its text, so
// it is still its accessible name. A toggle's icon takes the ring colour as it turns on.
func iconOnly(e Element, icons IconSlots, toggle bool) Element {
	e.Widget.Icons = icons
	e = e.WithTooltip(e.Widget.Text).WithFlex(FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true})
	e.Widget.PaintControl = func(r *Renderer, w *Widget, s ControlState) bool {
		r.paintButtonBody(w, s)
		// The icon is read as it draws, so a button that changes what it does, such as
		// a sidebar's collapse and expand, can change its icon.
		icon := w.Icons.Leading
		if !icon.Valid() {
			icon = w.Icons.Trailing
		}
		_, ink := actionInk(r.Theme, w.Variant)
		if toggle {
			ink = mixInk(r.Theme.Foreground, r.Theme.Ring, presentation(s).Checked)
		}
		r.WithOpacity(s.DisabledOpacity(.45), func() { _ = r.DrawIcon(w.Bounds.Inset(8), icon, IconOptions{Color: ink}) })
		return true
	}
	return e
}
