package fluidui

// Words beside a Badge: Widget.Aside, and the pill width a Badge set to a width
// keeps beside them, Widget.PillWidth.
//
// A bound Badge reads "—" while its total waits for a row to be chosen, and says
// why ("Choose a project") in muted words after the pill, in the same row. The
// pill keeps the size its text gives it, or its PillWidth: layout makes the Badge
// wider by the words and a gap, and the pill is drawn at the start of its bounds
// (the end in right-to-left text), the words in the rest. A Badge stretched wider
// than that draws its pill wider, as one without words does; one narrower clips
// the words first.

// badgeAsideGap is the room between a Badge's pill and its Aside.
const badgeAsideGap = 8

// badgeAsideWeight is the Aside's font weight; its size is the pill's.
const badgeAsideWeight = 400

// badgeOwnPill is w's own pill width, when w is a Badge given one.
func badgeOwnPill(w *Widget) (float64, bool) {
	if w == nil || w.Kind != BadgeKind || w.PillWidth <= 0 {
		return 0, false
	}
	return w.PillWidth, true
}

// badgeAsideRoom is the width w's Aside and its gap take beside the pill; 0
// unless w is a Badge with an Aside.
func (r *Renderer) badgeAsideRoom(w *Widget) float64 {
	if w == nil || w.Kind != BadgeKind || w.Aside == "" {
		return 0
	}
	width, _ := r.Measure(w.Aside, badgeLabelStyle.fontSize, badgeAsideWeight)
	return badgeAsideGap + width
}

// badgePill is where w's pill is drawn in b, its bounds, beside its Aside.
func (r *Renderer) badgePill(w *Widget, b Rect) Rect {
	room := r.badgeAsideRoom(w)
	if room == 0 {
		return b
	}
	natural, _ := r.measureLabelWidget(w) // the pill and the room
	pill := b
	pill.W = max(min(natural-room, b.W), b.W-room)
	if widgetDirection(w) == RightToLeft {
		pill.X = b.X + b.W - pill.W
	}
	return pill
}

// badgeWidget draws w's pill in b, its bounds, and its Aside, muted, in the room
// beside it.
func (r *Renderer) badgeWidget(w *Widget, b Rect) {
	pill := r.badgePill(w, b)
	r.BadgeWithIcons(pill, w.Text, w.Variant, w.componentIcons())
	if pill == b {
		return
	}
	aside := Rect{X: pill.X + pill.W + badgeAsideGap, Y: b.Y, H: b.H}
	aside.W = b.X + b.W - aside.X
	rtl := widgetDirection(w) == RightToLeft
	if rtl {
		aside.X, aside.W = b.X, pill.X-badgeAsideGap-b.X
	}
	if aside.W < 1 {
		return
	}
	size := badgeLabelStyle.fontSize
	text := w.Aside
	width, _ := r.Measure(text, size, badgeAsideWeight)
	if width > aside.W+.5 {
		text = r.ellipsize(text, size, badgeAsideWeight, aside.W)
		width, _ = r.Measure(text, size, badgeAsideWeight)
	}
	if rtl {
		aside.X, aside.W = aside.X+aside.W-width, width
	}
	r.Text(aside, text, size, badgeAsideWeight, r.Theme.MutedForeground, false)
}
