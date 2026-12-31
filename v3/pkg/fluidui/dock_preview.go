package fluidui

import (
	"image/color"
	"math"
)

// Drag timing, measured from the panel moves the design is aiming at. A compact
// card is at most this size, in logical pixels, and keeps the grabbed point.
const (
	dockCardShrink  = .265 // seconds to shrink or grow
	dockFlightTime  = .3   // seconds for a card to land or fly back
	dockCardWidth   = 380.
	dockCardHeight  = 260.
	dockCardRadius  = 8.
	dockCardBlur    = 24.
	dockCardOpacity = 96 // of the shadow, out of 255
)

// One GPU texture is reused across drags. It belongs to the renderer and is
// retired with it on display-density changes; no framebuffer readback occurs.
type dockGhost struct {
	ready          bool
	group, panel   string
	origin         Rect
	startX, startY float64
	owner, layer   *Renderer
	// floating is a whole float moving itself; strip is a tab in its own strip.
	// Neither needs a card.
	floating, strip bool
	tabGrab         float64 // pointer's distance from the tab's left edge
	compact         float64 // the card's scale when clear of its slot
	shrink          float64 // 0 at full size, 1 compact, linear in time
	stepped         float64 // AnimationTime of the last step
}

func (v *dockView) startGhost(panel, group string) {
	if panel != "" {
		group = dockLocate(&v.workspace.layout, panel).ID
	}
	root := v.groups[group]
	if root == nil || v.ui.drag == nil {
		return
	}
	origin := v.ui.worldBounds(root)
	v.ghost = dockGhost{group: group, panel: panel, origin: origin, startX: v.ui.drag.startX, startY: v.ui.drag.startY, stepped: v.ui.AnimationTime,
		compact: min(1, dockCardWidth/max(1, origin.W), dockCardHeight/max(1, origin.H))}
	if panel != "" {
		v.ghost.tabGrab = v.ui.drag.startX - v.ui.worldBounds(v.panels[panel].trigger).X
	}
}

func (v *dockView) cardScale() float64 {
	g := &v.ghost
	remaining := 1 - g.shrink
	return 1 + (g.compact-1)*(1-remaining*remaining*remaining)
}

// stepGhost eases the card towards compact outside its slot and back inside it.
func (v *dockView) stepGhost() bool {
	g := &v.ghost
	event, active := v.ui.DragState()
	if g.group == "" || !active || g.floating {
		return false
	}
	want := 1.
	if g.strip || g.origin.Contains(event.X, event.Y) {
		want = 0
	}
	elapsed := min(1./30, max(0, v.ui.AnimationTime-g.stepped))
	g.stepped = v.ui.AnimationTime
	if g.shrink == want {
		return !g.strip // the card shows live content
	}
	if v.ui.ReducedMotion || v.workspace.ReducedMotion {
		g.shrink = want
		return true
	}
	step := elapsed / dockCardShrink
	if want > g.shrink {
		g.shrink = min(want, g.shrink+step)
	} else {
		g.shrink = max(want, g.shrink-step)
	}
	return true
}

func (v *dockView) ghostBounds(e DragEvent) Rect {
	g := &v.ghost
	if g.floating || g.strip {
		return Rect{}
	}
	return v.cardRect(e)
}

// cardRect is the card under the pointer: the panel cut down to the card's size, not
// shrunk to it, so that what it shows stays legible however tall or narrow the panel.
// The pointer keeps its place on it, within the card.
func (v *dockView) cardRect(e DragEvent) Rect {
	g := &v.ghost
	remaining := 1 - g.shrink
	t := 1 - remaining*remaining*remaining
	w := g.origin.W + (min(g.origin.W, dockCardWidth)-g.origin.W)*t
	h := g.origin.H + (min(g.origin.H, dockCardHeight)-g.origin.H)*t
	grabX := min(g.startX-g.origin.X, max(0, w-24))
	grabY := min(g.startY-g.origin.Y, max(0, h-12))
	return Rect{X: e.X - grabX, Y: e.Y - grabY, W: w, H: h}
}

// cardBounds is where a card is now, in workspace coordinates.
func (v *dockView) cardBounds(e DragEvent) Rect {
	b, root := v.cardRect(e), v.ui.worldBounds(v.root)
	b.X, b.Y = b.X-root.X, b.Y-root.Y
	return b
}

// captureGhost paints the panel into the card's texture, every frame, so that
// what it shows stays live. A scaled card costs one texture draw however deep the
// panel's content, and the content never lays out at the card's size.
func (v *dockView) captureGhost(r *Renderer) {
	g := &v.ghost
	if g.group == "" {
		return
	}
	if g.floating || g.strip {
		g.ready = true
		return
	}
	b := g.origin
	if b.W <= 0 || b.H <= 0 {
		return
	}
	layer, err := r.layer("dock-drag", int(math.Ceil(b.W*r.scale)), int(math.Ceil(b.H*r.scale)))
	if err != nil {
		v.ui.emit(v.root, DockError, err)
		return
	}
	layer.Clear()
	root := v.groups[g.group]
	if root == nil {
		return
	}
	v.renderGhost(layer, root)
	layer.Flush()
	g.owner, g.layer, g.ready = r, layer, true
}

func (v *dockView) paintGhost(r *Renderer, b Rect) {
	if v.ghost.owner != r || !v.ghost.layer.open() {
		return
	}
	// The panel at its own size, cut to the card: its tabs and the top of its content.
	r.Shadow(b, dockCardRadius, dockCardBlur, color.NRGBA{A: dockCardOpacity})
	r.clip(b, dockCardRadius, func() {
		if err := r.drawLayer(Rect{X: b.X, Y: b.Y, W: v.ghost.origin.W, H: v.ghost.origin.H}, v.ghost.layer, ImageFill, 0); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	})
	r.Border(b, dockCardRadius, 1, alpha(r.Theme.Ring, .6))
}

func (v *dockView) paintCard(r *Renderer, b Rect, layer *Renderer) {
	r.Shadow(b, dockCardRadius, dockCardBlur, color.NRGBA{A: dockCardOpacity})
	if err := r.drawLayer(b, layer, ImageFill, dockCardRadius); err != nil {
		v.ui.emit(v.root, DockError, err)
	}
}

// paintDropPreview marks where the panel will land. The layout has already made
// room: this only says so, and dims a panel that the drop would join.
func (v *dockView) paintDropPreview(r *Renderer) {
	b := v.preview
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if v.dropLabel != "" {
		dim := r.Theme.Background
		dim.A = 150
		if v.dropLabel == "Add as tab" {
			r.Fill(b.Inset(1), dockCardRadius, dim)
		}
		r.Border(b.Inset(1), dockCardRadius, 2, r.Theme.Ring)
		r.Text(Rect{X: b.X + 16, Y: b.Y + b.H/2 - 12, W: max(0, b.W-32), H: 24}, v.dropLabel, 13, 500, r.Theme.MutedForeground, false)
	} else {
		r.Fill(b.Inset(2), dockCardRadius, alpha(r.Theme.Ring, .08))
		r.Border(b.Inset(2), dockCardRadius, 1, alpha(r.Theme.Ring, .55))
	}
	if v.tabInsertion.H > 0 {
		r.Fill(v.tabInsertion, 1, r.Theme.Ring)
	}
}

// renderGhost lays out and paints a group's retained controls away from the
// screen, then restores the visible selection and geometry without events.
func (v *dockView) renderGhost(layer *Renderer, root *Widget) {
	bounds, active, opacity := root.Bounds, root.Tabs.Value, root.Opacity
	partial, track := v.ui.repaint.partial, v.ui.repaint.track
	area := root.component.clipArea
	root.component.clipArea = nil
	defer func() { root.component.clipArea = area }()
	v.ui.repaint.partial, v.ui.repaint.track = nil, false
	b := v.ghost.origin
	// The layer's origin is the group's corner, wherever its parent is: its own
	// parent's place, not the dock's, which a split or a float puts it inside.
	parent := v.ui.worldBounds(v.root)
	if up := v.ui.byID[root.Parent]; up != nil {
		parent = v.ui.worldBounds(up)
	}
	root.Bounds, root.Opacity = Rect{X: -parent.X, Y: -parent.Y, W: b.W, H: b.H}, nil
	// Where the group is easing to on screen is no place in the card: it is drawn
	// where its bounds say, at the layer's corner.
	presented, effects := root.PresentationBounds, root.effects
	root.PresentationBounds, root.effects = nil, nil // nor where a layout transition has it
	defer func() { root.PresentationBounds, root.effects = presented, effects }()
	// Whatever else its ancestors add, the group lands at the layer's corner.
	if at := v.ui.worldBounds(root); at.X != 0 || at.Y != 0 {
		root.Bounds.X, root.Bounds.Y = root.Bounds.X-at.X, root.Bounds.Y-at.Y
	}
	if v.ghost.panel != "" {
		root.Tabs.Value = v.ghost.panel
	}
	// A whole group that kept its size is laid out already.
	unchanged := bounds.W == b.W && bounds.H == b.H && root.Tabs.Value == active
	if unchanged {
		shown := v.showOnlyDraggedTab(root)
		defer func() {
			root.Bounds, root.Opacity = bounds, opacity
			v.ui.repaint.partial, v.ui.repaint.track = partial, track
			shown()
		}()
		v.ui.drawNode(layer, root)
		return
	}
	checked := map[*Widget]bool{}
	for _, panel := range v.panels {
		if panel.trigger.Group == root.ID {
			checked[panel.trigger] = panel.trigger.Checked
			panel.trigger.Checked = panel.trigger.Choice == root.Tabs.Value
		}
	}
	v.ui.layoutFlex(root)
	v.layoutGroupControls(v.ghost.group, b)
	shown := v.showOnlyDraggedTab(root)
	defer func() {
		root.Bounds, root.Tabs.Value, root.Opacity = bounds, active, opacity
		v.ui.repaint.partial, v.ui.repaint.track = partial, track
		shown()
		for w, value := range checked {
			w.Checked = value
		}
		v.ui.layoutFlex(root)
		v.layoutGroupControls(v.ghost.group, bounds)
	}()
	v.ui.drawNode(layer, root)
}

// showOnlyDraggedTab makes a card's header that of the one tab it carries, and
// returns how to put the strip back.
func (v *dockView) showOnlyDraggedTab(root *Widget) func() {
	tab := v.panels[v.ghost.panel].trigger
	if tab == nil {
		return func() {}
	}
	type saved struct {
		hidden  bool
		opacity *float64
		bounds  Rect
	}
	before := map[*Widget]saved{}
	for _, panel := range v.panels {
		if w := panel.trigger; w.Group == root.ID {
			before[w] = saved{w.Hidden, w.Opacity, w.Bounds}
			w.Hidden = w != tab
		}
	}
	tab.Opacity, tab.Bounds.X = nil, v.tabStart(v.ui.byID[root.ID+"::list"])
	presented := tab.PresentationBounds
	tab.PresentationBounds = func() Rect { return tab.Bounds } // not where it was easing to
	return func() {
		tab.PresentationBounds = presented
		for w, was := range before {
			w.Hidden, w.Opacity, w.Bounds = was.hidden, was.opacity, was.bounds
		}
	}
}

// dockFlight is a card on its way to where the panel is going, or back to where
// it came from. The panel itself is already there, and shows when the card lands.
type dockFlight struct {
	from, to     Rect // in workspace coordinates
	start        float64
	group        string // hidden until the card lands; empty leaves it showing
	fade         bool   // the card fades out on the way
	owner, layer *Renderer
}

func (v *dockView) instantMotion() bool {
	return v.ui.ReducedMotion || v.workspace.ReducedMotion || v.workspace.AnimationDuration <= 0
}

func (v *dockView) startFlight(from, to Rect, group string, fade bool) {
	g := &v.ghost
	if v.instantMotion() || g.layer == nil || !g.layer.open() || from.W <= 0 || to.W <= 0 {
		return
	}
	v.flight = &dockFlight{from: from, to: to, start: v.ui.AnimationTime, group: group, fade: fade, owner: g.owner, layer: g.layer}
	v.ui.accessibilityHold = max(v.ui.accessibilityHold, v.ui.AnimationTime+dockFlightTime)
	v.transferPreview.Hidden = false
	v.transferPreview.Bounds = Rect{W: v.root.Bounds.W, H: v.root.Bounds.H}
	v.transferPreview.Flex.Left, v.transferPreview.Flex.Top = Px(0), Px(0)
	v.transferPreview.Flex.Width, v.transferPreview.Flex.Height = Px(v.root.Bounds.W), Px(v.root.Bounds.H)
	v.showFlightGroup(0)
}

func (v *dockView) showFlightGroup(amount float64) {
	if f := v.flight; f != nil && f.group != "" {
		if root := v.groups[f.group]; root != nil {
			value := amount
			root.Opacity = &value
		}
	}
}

// flyBack returns a drag that came to nothing to where it started, so that it is
// plain nothing happened. A tab goes home to its strip.
func (v *dockView) flyBack(card Rect, session *DockDrag) {
	g := &v.ghost
	if g.floating || g.strip || g.group == "" {
		return
	}
	root := v.ui.worldBounds(v.root)
	home := Rect{X: g.origin.X - root.X, Y: g.origin.Y - root.Y, W: g.origin.W, H: g.origin.H}
	group := dockGroup(&v.workspace.layout, g.group)
	if group != nil && len(group.Tabs) != len(session.panels) {
		tab := v.ui.worldBounds(v.panels[session.panels[0]].trigger)
		v.startFlight(card, Rect{X: tab.X - root.X, Y: tab.Y - root.Y, W: tab.W, H: tab.H}, "", true)
		return
	}
	v.startFlight(card, home, g.group, false)
}

func (v *dockView) stepFlight() bool {
	f := v.flight
	if f == nil {
		return false
	}
	progress := (v.ui.AnimationTime - f.start) / dockFlightTime
	if progress >= 1 || v.instantMotion() {
		v.endFlight()
		return true
	}
	// The real panel takes over from the card over the last stretch.
	v.showFlightGroup(max(0, (progress-.6)/.4))
	return true
}

func (v *dockView) endFlight() {
	if v.flight == nil {
		return
	}
	v.showFlightGroup(1)
	if root := v.groups[v.flight.group]; root != nil {
		root.Opacity = nil
	}
	v.flight = nil
	v.transferPreview.Hidden = true
}

func (v *dockView) paintFlight(r *Renderer) {
	f := v.flight
	if f == nil || f.owner != r || !f.layer.open() {
		return
	}
	progress := max(0, min(1, (v.ui.AnimationTime-f.start)/dockFlightTime))
	b := dockBlendRect(f.from, f.to, dockEase(progress))
	root := v.ui.worldBounds(v.root)
	b.X, b.Y = b.X+root.X, b.Y+root.Y
	opacity := 1 - max(0, (progress-.6)/.4)
	if f.fade {
		opacity = 1 - progress
	}
	r.WithOpacity(opacity, func() { v.paintCard(r, b, f.layer) })
}
