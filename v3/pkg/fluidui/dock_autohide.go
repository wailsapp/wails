package fluidui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// How an auto-hidden group answers the pointer, in seconds. A pointer passing over
// a strip opens nothing, and one that slips off a panel has time to come back.
const (
	dockRevealIntent = .15
	dockRevealGrace  = .35
	// dockRevealLinger is how long a panel stays out with no pointer in it, when
	// the application rather than the person asked for it.
	dockRevealLinger = 2.
	// dockRevealSlack is how far outside a panel, in logical pixels, is still in it.
	dockRevealSlack = 6.
	// dockRevealShadow leaves a panel's shadow room to fall on its neighbours.
	dockRevealShadow = 2 * dockCardBlur
)

// dockReveal is how far out an auto-hidden group is. It is presentation, like
// dockMotion: nothing here is saved, and a group coming out changes no layout.
type dockReveal struct {
	open             bool
	kept             bool    // the person asked for it to stay out
	quiet            bool    // Escape sent it away: the pointer has to leave before it may return
	from, to, start  float64 // the slide: how far out, 0 to 1, and when that began
	intent, leaving  float64 // when the pointer reached the strip, and left the panel
	pointing, abroad bool    // whether intent and leaving have started
	settled          bool    // the slide has been drawn to its end
}

func (r *dockReveal) shown(now, duration float64) float64 {
	if duration <= 0 || now-r.start >= duration {
		return r.to
	}
	return r.from + (r.to-r.from)*dockEase(max(0, now-r.start)/duration)
}

func (v *dockView) revealDuration() float64 {
	if v.ui.ReducedMotion || v.workspace.ReducedMotion {
		return 0
	}
	return v.workspace.AnimationDuration.Seconds()
}

func (v *dockView) reveal(id string) *dockReveal {
	r := v.reveals[id]
	if r == nil {
		r = &dockReveal{}
		v.reveals[id] = r
	}
	return r
}

// revealShown is how far out a group is now.
func (v *dockView) revealShown(id string) float64 {
	if r := v.reveals[id]; r != nil {
		return r.shown(v.ui.AnimationTime, v.revealDuration())
	}
	return 0
}

func (v *dockView) slide(r *dockReveal, open bool) {
	now := v.ui.AnimationTime
	r.from, r.to, r.start, r.open = r.shown(now, v.revealDuration()), 0, now, open
	r.pointing, r.abroad, r.settled = false, false, false
	if open {
		r.to = 1
	}
}

// bringOut opens a group, and puts away any other that nothing is keeping out.
func (v *dockView) bringOut(id string) {
	r := v.reveal(id)
	if !r.open {
		v.slide(r, true)
	}
	for other, reveal := range v.reveals {
		if other != id && reveal.open && !reveal.kept && !v.holdsOpen(other) {
			v.putAway(other, reveal)
		}
	}
}

// putAway slides a group back. Focus cannot stay on what is no longer there.
func (v *dockView) putAway(id string, r *dockReveal) {
	v.slide(r, false)
	r.kept = false
	if root := v.groups[id]; root != nil && v.ui.descendant(v.ui.byID[v.ui.focused], root.ID) {
		if back := v.ui.byID[v.lastFocus]; back != nil && v.ui.available(back) && !v.inFold(back) {
			v.ui.setFocus(back, v.ui.focusVisible)
		} else {
			v.ui.setFocus(nil, false)
		}
	}
}

// inFold reports a widget in an auto-hidden group.
func (v *dockView) inFold(w *Widget) bool {
	for id := range v.placed.Strips {
		if root := v.groups[id]; root != nil && v.ui.descendant(w, root.ID) {
			return true
		}
	}
	return false
}

// holdsOpen reports what keeps a group out with the pointer gone: a menu, select or
// popup of its own, the keyboard in it, or something being dragged or pressed from it.
func (v *dockView) holdsOpen(id string) bool {
	root, ui := v.groups[id], v.ui
	if root == nil {
		return false
	}
	in := func(w *Widget) bool { return w != nil && ui.descendant(w, root.ID) }
	if focused := ui.byID[ui.focused]; in(focused) && (ui.focusVisible || isTextEditor(focused)) {
		return true
	}
	if ui.textInput != nil && in(ui.textInput.widget) {
		return true
	}
	if menu := ui.selectMenu; menu != nil && (menu.owner == v.tabMenuID() && v.menuGroup == id || in(ui.byID[menu.owner])) {
		return true
	}
	for _, overlay := range ui.overlays {
		if popup := ui.byID[overlay]; popup != nil && popup.Open && (in(popup) || in(ui.byID[popup.returnFocus])) {
			return true
		}
	}
	if d := ui.drag; d != nil && (in(ui.byID[d.event.Source]) || v.drag != nil && v.drag.group == id) {
		return true
	}
	return ui.captured != "" && in(ui.byID[ui.captured]) || ui.scrollDrag != nil && in(ui.byID[ui.scrollDrag.owner])
}

// onStrip reports the pointer on a group's strip, with nothing over it or under way
// that makes that mean anything else. A panel being dragged may open one.
func (v *dockView) onStrip(id string, x, y float64) bool {
	ui := v.ui
	if ui.selectMenu != nil || ui.drag != nil && v.drag == nil || ui.pointerPressed && v.drag == nil {
		return false
	}
	return v.stripAt(id, x, y)
}

// stripAt reports a strip under a point with nothing in front of it.
func (v *dockView) stripAt(id string, x, y float64) bool {
	ui := v.ui
	strip, dots := v.strips[id], ui.byID[v.controlID(id, "dots")]
	if strip == nil || dots == nil || !ui.available(dots) || !ui.worldBounds(strip).Contains(x, y) {
		return false
	}
	under := ui.hit(x, y)
	return under == nil || under == dots || ui.descendant(v.root, under.ID)
}

// dockShowing is what is out of a group now, on the workspace's own coordinates.
func dockShowing(strip DockStrip, shown float64) Rect {
	b := strip.Panel
	switch strip.Edge {
	case DockLeft:
		b.W *= shown
	case DockRight:
		b.X += b.W * (1 - shown)
		b.W *= shown
	case DockTop:
		b.H *= shown
	case DockBottom:
		b.Y += b.H * (1 - shown)
		b.H *= shown
	}
	return b
}

// overReveal reports the pointer in the part of a group that is out, or on its strip.
func (v *dockView) overReveal(id string, strip DockStrip, shown, x, y float64) bool {
	origin := v.ui.worldBounds(v.root)
	x, y = x-origin.X, y-origin.Y
	if v.placed.Nodes[id].Inset(-dockRevealSlack).Contains(x, y) {
		return true
	}
	return shown > 0 && dockShowing(strip, shown).Inset(-dockRevealSlack).Contains(x, y)
}

// stepReveal runs each auto-hidden group's timers. It asks for frames only while a
// timer is running or a panel is moving, so that a resting workspace stays idle.
func (v *dockView) stepReveal() bool {
	if len(v.placed.Strips) == 0 {
		return false
	}
	ui, now, duration := v.ui, v.ui.AnimationTime, v.revealDuration()
	if focused := ui.byID[ui.focused]; focused != nil && !v.inFold(focused) {
		v.lastFocus = focused.ID
	}
	x, y := ui.pointerX, ui.pointerY
	busy := false
	for id, strip := range v.placed.Strips {
		r := v.reveal(id)
		shown := r.shown(now, duration)
		over := ui.hasPointer && v.overReveal(id, strip, shown, x, y)
		if !over {
			r.quiet = false
		}
		held := r.kept || v.holdsOpen(id)
		switch {
		case r.open && (held || over):
			r.abroad = false
		case r.open:
			if !r.abroad {
				r.abroad, r.leaving = true, now
			}
			if now-r.leaving >= dockRevealGrace {
				v.putAway(id, r)
			} else {
				busy = true
			}
		case held, over && shown > 0 && !r.quiet:
			v.bringOut(id)
		case !r.quiet && ui.hasPointer && v.onStrip(id, x, y):
			if !r.pointing {
				r.pointing, r.intent = true, now
			}
			if now-r.intent >= dockRevealIntent {
				v.bringOut(id)
			} else {
				busy = true
			}
		default:
			r.pointing = false
		}
	}
	moved := false
	for _, r := range v.reveals {
		if !r.settled {
			moved = true
			r.settled = r.shown(now, duration) == r.to
		}
	}
	if moved {
		v.layout()
	}
	return busy || moved
}

// revealedAt is the group out at a point, which is above the layout under it.
func (v *dockView) revealedAt(x, y float64) string {
	origin := v.ui.worldBounds(v.root)
	for id, strip := range v.placed.Strips {
		if dockShowing(strip, v.revealShown(id)).Contains(x-origin.X, y-origin.Y) {
			return id
		}
	}
	return ""
}

// tabsShowing reports whether a group has a tab strip on screen to drop into.
func (v *dockView) tabsShowing(id string) bool {
	_, folded := v.placed.Strips[id]
	return !folded || v.revealShown(id) >= 1
}

// keyReveal puts away what is out when Escape is pressed.
func (v *dockView) keyReveal(key Key) bool {
	if key != KeyEscape || v.ui.drag != nil || v.ui.selectMenu != nil || len(v.ui.overlays) > 0 {
		return false
	}
	handled := false
	for id, r := range v.reveals {
		if r.open {
			v.putAway(id, r)
			r.quiet, handled = true, true
		}
	}
	return handled
}

// pressReveal answers a press on a strip at once: it asks for what hovering does.
func (v *dockView) pressReveal(phase pointerPhase, x, y float64) {
	if phase != pointerDown {
		return
	}
	for id := range v.placed.Strips {
		if v.stripAt(id, x, y) {
			v.reveal(id).quiet = false
			v.bringOut(id)
		}
	}
}

// foldBounds is where an auto-hidden group's panel is now. It keeps its size whether
// it is out or not, so that nothing in it is laid out for moving; only a clip says how
// much of it shows, and at rest none does. It stays in the tree all the while, where
// the keyboard and screen readers can reach it.
func (v *dockView) foldBounds(root *Widget, id string, strip DockStrip) Rect {
	shown := v.revealShown(id)
	b, area := strip.Panel, Rect{}
	if shown > 0 {
		area = b.Inset(-dockRevealShadow)
		hidden := 1 - shown
		switch strip.Edge {
		case DockLeft:
			b.X -= b.W * hidden
			area.W, area.X = area.X+area.W-strip.Panel.X, strip.Panel.X
		case DockRight:
			b.X += b.W * hidden
			area.W = strip.Panel.X + strip.Panel.W - area.X
		case DockTop:
			b.Y -= b.H * hidden
			area.H, area.Y = area.Y+area.H-strip.Panel.Y, strip.Panel.Y
		case DockBottom:
			b.Y += b.H * hidden
			area.H = strip.Panel.Y + strip.Panel.H - area.Y
		}
	}
	root.component.clipArea = &area
	return b
}

// layoutFolds places the strips, and lifts what is out over its neighbours and floats.
func (v *dockView) layoutFolds(g DockGeometry) {
	v.placed = g
	for id := range v.reveals {
		if _, folded := g.Strips[id]; !folded {
			delete(v.reveals, id)
		}
	}
	for id, widget := range v.strips {
		strip, folded := g.Strips[id]
		widget.Hidden = !folded
		if !folded {
			continue
		}
		b := g.Nodes[id]
		widget.Bounds = b
		widget.Flex.Width, widget.Flex.Height = Px(b.W), Px(b.H)
		dots := v.ui.byID[v.controlID(id, "dots")]
		widget.Tooltip, dots.Tooltip = v.stripTitle(id), v.stripTitle(id)+" menu"
		size := min(dockStripSize-2, b.W, b.H)
		if strip.Edge == DockLeft || strip.Edge == DockRight {
			dots.Bounds = Rect{X: (b.W - size) / 2, Y: max(0, (v.workspace.title()-size)/2), W: size, H: size}
		} else {
			dots.Bounds = Rect{X: min(1, b.W), Y: (b.H - size) / 2, W: size, H: size} // at the start, as in a group's header
		}
		if root := v.groups[id]; root != nil && v.revealShown(id) > 0 {
			root.Flex.Order = len(g.Floating) + 1
			root.component.solid = true
		}
	}
}

// layoutFoldEdge puts the handle that resizes a panel on its inner edge.
func (v *dockView) layoutFoldEdge(id string, b Rect, strip DockStrip, folded bool) {
	edge := v.ui.byID[v.controlID(id, "edge")]
	if edge == nil {
		return
	}
	edge.Hidden = !folded || v.revealShown(id) <= 0
	if edge.Hidden {
		return
	}
	band := dockResizeBand
	cursor := CursorEWResize
	switch strip.Edge {
	case DockLeft:
		edge.Bounds = Rect{X: b.W - band, W: band, H: b.H}
	case DockRight:
		edge.Bounds = Rect{W: band, H: b.H}
	case DockTop:
		edge.Bounds, cursor = Rect{Y: b.H - band, W: b.W, H: band}, CursorNSResize
	case DockBottom:
		edge.Bounds, cursor = Rect{W: b.W, H: band}, CursorNSResize
	}
	edge.CursorOverride = &cursor
}

// edgeDrop sizes the split that a panel takes its size from, as dragging its divider
// would, by how far the panel's inner edge has come.
func (v *dockView) edgeDrop(d *dockGeometryDrag, dx, dy float64) {
	start := v.workspace.with(d.initial)
	g, err := start.Geometry(d.bounds)
	if err != nil {
		return
	}
	strip, folded := g.Strips[d.node]
	node := dockFind(d.next.Root, strip.split)
	if !folded || node == nil {
		return
	}
	full := start.unfolded(d.bounds)
	whole, child := full.Nodes[node.ID], node.Second
	if strip.first {
		child = node.First
	}
	extent, size, delta := whole.W, full.Nodes[child.ID].W, dx
	if node.Axis == DockVertical {
		extent, size, delta = whole.H, full.Nodes[child.ID].H, dy
	}
	if strip.Edge == DockRight || strip.Edge == DockBottom {
		delta = -delta
	}
	available := max(1, extent-min(dockDividerSize, extent*.1))
	share := size + delta
	if !strip.first {
		share = available - share
	}
	node.Ratio = max(.001, min(.999, share/available))
	dockSizeSplit(node, available)
}

// autoHideChanged leaves a group the person has just hidden out until they have left
// it, rather than taking it from under them. One they have shown needs no reveal.
func (v *dockView) autoHideChanged(id string, on bool) {
	if !on {
		return
	}
	r := v.reveal(id)
	r.open, r.from, r.to, r.start, r.settled = true, 1, 1, v.ui.AnimationTime, true
	r.abroad = false
}

// stripElement builds the strip an auto-hidden group rests as. Its dots stand for the
// ones in the group's header: the panel is in the tree at rest, so those are what the
// keyboard and screen readers reach, and these are for the pointer.
func (v *dockView) stripElement(id string) Element {
	e := idNewFlex(v.controlID(id, "strip"), FlexStyle{Position: Absolute})
	e.Widget.Parent = v.root.ID
	e.Widget.Paint = func(r *Renderer, b Rect) {
		v.chrome.Frame(r, b)
		v.paintStripTitle(r, id, b)
	}
	dots := idButton(v.controlID(id, "dots"), "").Variant(Ghost).OnClick(func() { v.stripMenu(id) }).WithFlex(FlexStyle{Position: Absolute})
	dots.Widget.PaintControl = v.chrome.Control
	dots.Widget.Icons = IconSlots{Leading: lucide.Ellipsis}
	dots.Widget.component = &componentHooks{headerControl: true, tabStop: func(*UI, *Widget) bool { return false }}
	dots.Widget.Accessibility = &AccessibilityOptions{Hidden: true}
	dots.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	e.Children = append(e.Children, dots)
	return e
}

// stripTitle names what a strip stands for: the panel on top of its group.
func (v *dockView) stripTitle(id string) string {
	group := dockGroup(&v.workspace.layout, id)
	if group == nil {
		return ""
	}
	panel := v.workspace.panels[group.Active]
	if panel.Title != "" {
		return panel.Title
	}
	return panel.ID
}

// paintStripTitle says what is folded away, along the strip. Text cannot be turned, so
// on a strip standing upright the letters go one under another.
func (v *dockView) paintStripTitle(r *Renderer, id string, b Rect) {
	const size, weight, line = 10., 500, 13.
	title := v.stripTitle(id)
	if edge := v.placed.Strips[id].Edge; edge != DockLeft && edge != DockRight {
		r.Text(Rect{X: b.X + dockStripSize + 4, Y: b.Y, W: max(0, b.W-dockStripSize-8), H: b.H}, r.ellipsize(title, size+1, weight, max(0, b.W-dockStripSize-8)), size+1, weight, r.Theme.MutedForeground, false)
		return
	}
	y := b.Y + max(dockStripSize, v.workspace.title()) + 4
	for _, letter := range strings.ToUpper(title) {
		if y+line > b.Y+b.H {
			return
		}
		r.Text(Rect{X: b.X, Y: y, W: b.W, H: line}, string(letter), size, weight, r.Theme.MutedForeground, true)
		y += line
	}
}

// addStrips gives each auto-hidden group of a layout its strip.
func (v *dockView) addStrips(layout DockLayout) error {
	var additions []Element
	var added []string
	for _, group := range dockGroups(layout) {
		if group.AutoHide && v.strips[group.ID] == nil {
			additions = append(additions, v.stripElement(group.ID))
			added = append(added, group.ID)
		}
	}
	if len(additions) == 0 {
		return nil
	}
	if err := v.ui.AddTree(additions...); err != nil {
		return err
	}
	for _, id := range added {
		v.strips[id] = v.ui.byID[v.controlID(id, "strip")]
	}
	return nil
}

func (v *dockView) stripMenu(id string) {
	group := dockGroup(&v.workspace.layout, id)
	dots := v.ui.byID[v.controlID(id, "dots")]
	if group == nil || dots == nil {
		return
	}
	v.bringOut(id)
	b := v.ui.screenBounds(dots)
	v.menuGroup = id
	if err := v.openMenu(v.panelMenuOptions(group), b.X, b.Y+b.H+4, v.ui.focused); err != nil {
		v.ui.emit(v.root, DockError, err)
	}
}

// keepOpen holds a group out until the person says otherwise or presses Escape.
func (v *dockView) keepOpen(id string) error {
	r := v.reveal(id)
	r.kept = !r.kept
	if r.kept {
		v.bringOut(id)
	}
	return nil
}

// SetAutoHide turns auto-hide on or off for the group a docked panel is in. The group
// keeps its size for when it comes out. A floating group has nothing to give up.
func (w *DockWorkspace) SetAutoHide(panel string, on bool) error {
	layout := w.Layout()
	group := dockPanelGroup(layout.Root, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not docked", panel)
	}
	if group.AutoHide == on {
		return nil
	}
	group.AutoHide = on
	if w.view != nil {
		w.view.autoHideChanged(group.ID, on)
	}
	return w.commit(layout, DockAutoHidden, group.Tabs)
}

// AutoHide reports whether a panel's group is set to auto-hide.
func (w *DockWorkspace) AutoHide(panel string) bool {
	group := dockPanelGroup(w.layout.Root, panel)
	return group != nil && group.AutoHide
}

// Reveal brings an auto-hidden panel's group out for a moment, for an application that
// has something to show there. It does nothing to a panel that is showing anyway. Moving
// keyboard focus into the panel brings it out as well, for as long as the focus is there.
func (w *DockWorkspace) Reveal(panel string) error {
	group := dockPanelGroup(w.layout.Root, panel)
	if group == nil {
		return fmt.Errorf("dock panel %q is not docked", panel)
	}
	// Not asked of the last layout: there may not have been one yet.
	if v := w.view; v != nil && group.AutoHide && dockParent(w.layout.Root, group.ID) != nil {
		v.bringOut(group.ID)
		r := v.reveal(group.ID)
		r.abroad, r.leaving = true, v.ui.AnimationTime+dockRevealLinger-dockRevealGrace
		v.layout()
	}
	return nil
}
