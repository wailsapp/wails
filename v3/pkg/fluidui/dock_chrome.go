package fluidui

import (
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// Geometry gestures stage a layout until release. Escape, focus loss and a
// conflicting model edit discard the staged geometry through UI.CancelDrag.
type dockGeometryDrag struct {
	node, kind     string
	revision       uint64
	startX, startY float64
	initial, next  DockLayout
	bounds         Rect
}

func dockSplits(node *DockNode) []*DockNode {
	if node == nil || node.Axis == "" {
		return nil
	}
	result := []*DockNode{node}
	result = append(result, dockSplits(node.First)...)
	return append(result, dockSplits(node.Second)...)
}

func (v *dockView) controlID(node, kind string) string { return v.groupID(node) + "::" + kind }

func (v *dockView) geometryControl(node, kind, text string) Element {
	e := idButton(v.controlID(node, kind), text).Variant(Ghost).WithFlex(FlexStyle{Position: Absolute, Order: 10})
	w := e.Widget
	if v.chrome != nil {
		w.PaintControl = v.chrome.Control
	}
	w.Draggable, w.DragType, w.DragWithin = true, v.root.ID+"::dock", v.root.ID
	w.dragResizes = true
	if kind == "resize" {
		cursor := CursorNWSEResize
		w.CursorOverride = &cursor
	}
	w.Tooltip = map[string]string{"split": "Resize split · arrow keys", "resize": "Resize floating panel · Alt, Shift and arrow keys"}[kind]
	w.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	w.DragBounds = func(DragEvent) Rect { return Rect{} }
	w.OnEvent = func(event Event) {
		switch event.Type {
		case DragStart:
			d := v.ui.drag
			if d == nil {
				return
			}
			layout := v.workspace.Layout()
			v.geometryDrag = &dockGeometryDrag{node: node, kind: kind, revision: v.workspace.revision, startX: d.startX, startY: d.startY, initial: layout, next: cloneDockLayout(layout), bounds: v.ui.worldBounds(v.root)}
			v.holdScrollbars()
		case DragEnd:
			v.geometryDrag = nil
			v.ui.heldScrollbars = nil
			v.layout()
		}
	}
	return e
}

// holdScrollbars keeps the bars of what fits now from showing while a panel's edge is
// dragged. A panel moves at once, but what is inside it may only be sized again when the
// layout is committed, and until then it overflows a panel it fits. A bar that was
// already there stays.
func (v *dockView) holdScrollbars() {
	held := make(map[*Widget][2]bool)
	for _, w := range v.ui.widgets {
		if w.Kind == ScrollAreaKind && v.ui.descendant(w, v.root.ID) {
			limits := v.ui.scrollLimits(w)
			held[w] = [2]bool{limits.Y == 0, limits.X == 0}
		}
	}
	v.ui.heldScrollbars = held
}

// dockResizeEdges are the invisible strips around a float that resize it. The
// corner grip is the one that shows.
var dockResizeEdges = []struct {
	kind   string
	cursor Cursor
}{
	{"resize:n", CursorNSResize}, {"resize:s", CursorNSResize}, {"resize:e", CursorEWResize}, {"resize:w", CursorEWResize},
	{"resize:ne", CursorNESWResize}, {"resize:nw", CursorNWSEResize}, {"resize:sw", CursorNESWResize},
}

const dockResizeBand = 6.

func (v *dockView) groupControls(node string) []Element {
	controls := []Element{v.menuButton(node), v.geometryControl(node, "resize", "◢")}
	for _, edge := range dockResizeEdges {
		e := v.geometryControl(node, edge.kind, "")
		cursor := edge.cursor
		e.Widget.CursorOverride = &cursor
		label := "Resize floating panel"
		e.Widget.Accessibility = &AccessibilityOptions{Label: &label, Description: "Alt, Shift and arrow keys, from the panel's header"}
		e.Widget.PaintControl = func(*Renderer, *Widget, ControlState) bool { return true }
		e.Widget.Tooltip = ""
		if e.Widget.component == nil {
			e.Widget.component = &componentHooks{}
		}
		e.Widget.component.tabStop = func(*UI, *Widget) bool { return false }
		controls = append(controls, e)
	}
	return append(controls, v.foldEdge(node))
}

// foldEdge resizes an auto-hidden group from its inner edge while it is out.
func (v *dockView) foldEdge(node string) Element {
	e := v.geometryControl(node, "edge", "")
	label := "Resize panel"
	e.Widget.Hidden = true
	e.Widget.Accessibility = &AccessibilityOptions{Label: &label, Hidden: true}
	e.Widget.PaintControl = func(*Renderer, *Widget, ControlState) bool { return true }
	if e.Widget.component == nil {
		e.Widget.component = &componentHooks{}
	}
	e.Widget.component.tabStop = func(*UI, *Widget) bool { return false }
	return e
}

// headerControls lists a group's menu button and pinned buttons, from the strip's end
// inwards: the menu is last in the strip, as in an IDE's tool window, with what has been
// pinned before it.
func (v *dockView) headerControls(id string) []*Widget {
	controls := []*Widget{v.ui.byID[v.controlID(id, "menu")]}
	pins := v.pins[id]
	for i := len(pins) - 1; i >= 0; i-- {
		controls = append(controls, v.ui.byID[v.controlID(id, "pin:"+pins[i])])
	}
	return controls
}

func (v *dockView) layoutGroupControls(id string, bounds Rect) {
	floating := false
	for _, f := range v.workspace.layout.Floating {
		if f.Group.ID == id {
			floating = true
			break
		}
	}
	unit := min(28, max(0, bounds.W)/6)
	controls := v.headerControls(id)
	// Pins give way first: they are all in the menu as well.
	room := max(1, int(bounds.W*.5/max(1, unit)))
	shown := min(room, len(controls))
	toolbar := v.toolbarWidth(id)
	controlsWidth := float64(shown)*unit + 4
	// The chosen panel's own header row keeps some room beside tabs: the tabs give way.
	slot := 0.
	if group := dockGroup(&v.workspace.layout, id); group != nil && !v.soloHeader(group) && v.workspace.panels[group.Active].Header {
		// What the tabs leave at their own widths, up to the row's room.
		natural := v.tabStart(v.ui.byID[v.groups[id].ID+"::list"]) + 3
		for _, panel := range group.Tabs {
			if trigger := v.panels[panel].trigger; trigger != nil {
				natural += v.tabWidth(trigger, math.Inf(1)) + v.chrome.TabGap
			}
		}
		slot = min(dockHeaderRoom, max(0, bounds.W-natural-toolbar-controlsWidth))
	}
	end := v.layoutGroupTabs(id, bounds, 0, toolbar+controlsWidth+slot)
	list := v.ui.byID[v.groups[id].ID+"::list"]
	// Level with the tabs as they are drawn, which can be shorter than the strip and
	// lower in it: the strip's own middle puts the controls above the tabs' labels.
	level := list.Bounds.H / 2
	if group := dockGroup(&v.workspace.layout, id); group != nil && len(group.Tabs) > 0 {
		if tab, ok := v.panels[group.Tabs[0]]; ok && v.chrome != nil && tab.trigger != nil && tab.trigger.Bounds.H > 0 {
			top := min(v.chrome.TabTop, tab.trigger.Bounds.H)
			level = tab.trigger.Bounds.Y + top + (tab.trigger.Bounds.H-top)/2
		}
	}
	y := list.Bounds.Y + level - 13
	for i, control := range controls {
		control.Hidden = i >= shown || v.workspace.bare || v.workspace.noControls
		control.Bounds = Rect{X: bounds.W - 4 - float64(i+1)*unit, Y: y, W: max(0, unit-2), H: 26}
	}
	v.layoutHeaderSlot(id, end, y, bounds.W-controlsWidth-toolbar)
	v.layoutToolbar(id, max(end, v.headerSlotEnd(id))+6, y, bounds.W-controlsWidth)
	resize := v.ui.byID[v.controlID(id, "resize")]
	resize.Hidden = !floating
	resize.Bounds = Rect{X: max(0, bounds.W-20), Y: max(0, bounds.H-20), W: 20, H: 20}
	band := dockResizeBand
	for _, edge := range dockResizeEdges {
		control := v.ui.byID[v.controlID(id, edge.kind)]
		control.Hidden = !floating
		control.Bounds = map[string]Rect{
			"resize:n": {X: band, W: max(0, bounds.W-2*band), H: band}, "resize:s": {X: band, Y: bounds.H - band, W: max(0, bounds.W-20-band), H: band},
			"resize:w": {Y: band, W: band, H: max(0, bounds.H-2*band)}, "resize:e": {X: bounds.W - band, Y: band, W: band, H: max(0, bounds.H-20-band)},
			"resize:ne": {X: bounds.W - band, W: band, H: band}, "resize:nw": {W: band, H: band}, "resize:sw": {Y: bounds.H - band, W: band, H: band},
		}[edge.kind]
	}
}

// layoutGroupTabs places a group's tabs, leaving trailing room after them for its
// toolbar, and says where the last tab ends.
func (v *dockView) layoutGroupTabs(id string, bounds Rect, reserved, trailing float64) float64 {
	root := v.groups[id]
	list := v.ui.byID[root.ID+"::list"]
	list.Flex.Padding.Left, list.Flex.Padding.Right = reserved, 0
	group := dockGroup(&v.workspace.layout, id)
	x := v.tabStart(list)
	width := max(0, (bounds.W-x-3-trailing)/float64(len(group.Tabs)))
	for i, panel := range group.Tabs {
		trigger := v.panels[panel].trigger
		tabWidth := v.tabWidth(trigger, width)
		if v.soloHeader(group) {
			tabWidth = 0 // its header row names it
		}
		trigger.Bounds.X, trigger.Bounds.W = x, tabWidth
		// The first tab meets the strip's edge only when nothing sits before it: with
		// the menu and pins there, it is shaped at both ends like any other.
		trigger.TabLeads = i == 0 && v.chrome != nil && v.chrome.TabFlush && reserved <= 2
		v.layoutTabClose(trigger)
		x += tabWidth - min(v.tabOverlap(), tabWidth/2)
		if v.chrome != nil && tabWidth > 0 {
			x += v.chrome.TabGap
		}
	}
	if add := v.ui.byID[v.controlID(id, "add")]; add != nil {
		width, barHeight := v.chrome.TabAddWidth, list.Bounds.H
		if width <= 0 {
			width = 26
		}
		height := 26.
		if v.chrome.TabBarHeight > 0 {
			height = barHeight - 7 // as tall as a tab
			if v.chrome.TabHeight > 0 {
				height = v.chrome.TabHeight
			}
		}
		// Tucked under the last tab: its left slope interleaves with that tab's right one.
		tuck := v.chrome.TabAddTuck
		add.Bounds = Rect{X: x - tuck, Y: barHeight/2 - height/2, W: width, H: height}
		add.Hidden = x-tuck+width > bounds.W
	}
	return x
}

// tabWidth is the width of one tab given the equal share the group offers.
func (v *dockView) tabWidth(trigger *Widget, share float64) float64 {
	room := 0.
	if v.workspace.TabClose && !v.workspace.panels[trigger.Choice].Unclosable {
		room = v.chrome.TabCloseSize + v.chrome.TabCloseInset/2
	}
	if v.chrome.TabWidth != nil {
		return min(share, v.chrome.TabWidth(trigger.Text)+room)
	}
	return min(share, max(76, float64(utf8.RuneCountInString(trigger.Text))*7+24)+room)
}

// tabStart is the x of the first tab in the strip: after the controls the strip's
// start keeps for its menu and pins.
func (v *dockView) tabStart(list *Widget) float64 {
	lead := 0.
	if list != nil && list.Flex != nil {
		lead = list.Flex.Padding.Left
	}
	if v.chrome != nil && v.chrome.TabFlush {
		return lead
	}
	if v.chrome != nil && v.chrome.TabInset > 0 {
		return lead + v.chrome.TabInset
	}
	return lead + 3
}

func (v *dockView) tabOverlap() float64 {
	if v.chrome == nil {
		return 0
	}
	return v.chrome.TabOverlap
}

// layoutTabClose places a tab's close button over the tab, in list coordinates.
func (v *dockView) layoutTabClose(trigger *Widget) {
	button := v.ui.byID[trigger.ID+"::tabx"]
	if button == nil {
		return
	}
	// It draws only "×", so it is read with the tab's title, which may change.
	if name := strings.TrimSpace("Close " + trigger.Text); button.Accessibility == nil || *button.Accessibility.Label != name {
		button.Accessibility = &AccessibilityOptions{Label: &name}
	}
	trigger.Flex.Padding.Right = 0
	if !v.workspace.TabClose {
		button.Hidden = true
		return
	}
	size := v.chrome.TabCloseSize
	if size <= 0 {
		size = 16
	}
	t := trigger.Bounds
	if v.solo(dockLocate(&v.workspace.layout, trigger.Choice)) {
		button.Hidden = true // a title, closed from the panel menu
		return
	}
	// Very narrow tabs use the panel menu; an oversized close target must never
	// cover another tab or an adjacent header action.
	button.Hidden = v.workspace.panels[trigger.Choice].Unclosable || t.W < size+v.chrome.TabCloseInset+36
	button.Bounds = Rect{X: t.X + max(0, t.W-v.chrome.TabCloseInset-size), Y: t.Y + (t.H-size)/2, W: min(size, t.W), H: size}
	if !button.Hidden {
		trigger.Flex.Padding.Right = size + v.chrome.TabCloseInset // the label's end stops short of it
	}
}

// newTabButton is the "+" control. It lives in the tab list at the lowest
// paint order, so it tucks behind the tabs it overlaps.
func (v *dockView) newTabButton(node string) Element {
	e := idButton(v.controlID(node, "add"), "+").Variant(Ghost).OnClick(func() { v.chrome.NewTab(node) }).WithFlex(FlexStyle{Position: Absolute, Order: -1})
	e.Widget.PaintControl = v.chrome.Control
	e.Widget.Tooltip = "New tab"
	e.Widget.component = &componentHooks{headerControl: true}
	e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	return e.AccessibleName("New tab")
}

// tabCloseButton builds the per-tab close control for a closable panel.
func (v *dockView) tabCloseButton(triggerID, panel string, closable bool) Element {
	e := idButton(triggerID+"::tabx", "×").Variant(Ghost).OnClick(func() {
		if err := v.workspace.Close(panel); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	}).WithFlex(FlexStyle{Position: Absolute, Order: 5000})
	e.Widget.PaintControl = v.chrome.Control
	e.Widget.Tooltip = "Close tab (content retained)"
	e.Widget.TooltipOptions = &TooltipOptions{CollisionPadding: 8, MaxWidth: 240, OpenDelay: dockTooltipDelay()}
	e.Widget.Hidden = !closable
	e.Widget.component = &componentHooks{headerControl: true}
	return e
}

func (v *dockView) layoutDividers(g DockGeometry) {
	for id, handle := range v.dividers {
		if dockFind(v.workspace.layout.Root, id) == nil {
			if err := v.ui.Remove(handle.ID); err != nil {
				v.ui.emit(v.root, DockError, err)
			}
			delete(v.dividers, id)
			continue
		}
		handle.Hidden = true
	}
	for _, divider := range g.Dividers {
		handle := v.dividers[divider.Node]
		if handle == nil {
			continue
		}
		handle.Hidden = false
		handle.Bounds = divider.Bounds
		handle.Flex.Order = 0
		cursor := CursorEWResize
		if divider.Bounds.W > divider.Bounds.H {
			cursor = CursorNSResize
		}
		handle.CursorOverride = &cursor
	}
}

func (v *dockView) geometryDrop(event Event) {
	d := v.geometryDrag
	if event.Type != DragOver && event.Type != Drop {
		return
	}
	if d.revision != v.workspace.revision {
		v.ui.CancelDrag()
		return
	}
	e := event.Value.(DragEvent)
	d.next = cloneDockLayout(d.initial)
	dx, dy := e.X-d.startX, e.Y-d.startY
	if d.kind == "edge" {
		v.edgeDrop(d, dx, dy)
	} else if d.kind == "split" {
		node := dockFind(d.next.Root, d.node)
		g, _ := v.workspace.with(d.initial).Geometry(d.bounds)
		b := g.Nodes[d.node]
		extent, position := b.W, e.X-b.X
		if node.Axis == DockVertical {
			extent, position = b.H, e.Y-b.Y
		}
		available := max(1, extent-dockDividerSize)
		node.Ratio = max(.001, min(.999, (position-dockDividerSize/2)/available))
		dockSizeSplit(node, available)
	} else {
		for i := range d.next.Floating {
			f := &d.next.Floating[i]
			if f.Group.ID != d.node {
				continue
			}
			f.Bounds = v.floatGestureBounds(*f, d.kind, dx/d.bounds.W, dy/d.bounds.H, d.bounds)
			f.PreviousBounds = nil
			// Moving or resizing brings the group above its floating siblings.
			front := *f
			d.next.Floating = append(append(d.next.Floating[:i:i], d.next.Floating[i+1:]...), front)
			break
		}
	}
	if event.Type == Drop {
		v.geometryDrag = nil
		if err := v.workspace.commit(d.next, DockResized, nil); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
	} else {
		v.layout()
	}
}

// dockSizeSplit carries a new ratio over to a split that keeps a size in pixels.
func dockSizeSplit(node *DockNode, available float64) {
	switch {
	case node.FirstSize > 0:
		node.FirstSize = max(1, available*node.Ratio)
	case node.SecondSize > 0:
		node.SecondSize = max(1, available*(1-node.Ratio))
	}
}

func (v *dockView) key(key Key, mods Modifiers) bool {
	if v.keyReveal(key) {
		return true
	}
	previous := v.instant
	v.instant = true
	defer func() { v.instant = previous }()
	focused := v.ui.byID[v.ui.focused]
	if !v.ui.descendant(focused, v.root.ID) || v.ui.drag != nil || v.ui.selectMenu != nil || len(v.ui.overlays) > 0 {
		return false
	}
	if (mods.Control || mods.Meta) && mods.Shift && key == KeyEnter {
		for id, group := range v.groups {
			if v.ui.descendant(focused, group.ID) {
				if err := v.workspace.ToggleMaximize(id); err != nil {
					v.ui.emit(v.root, DockError, err)
				}
				return true
			}
		}
	}
	if key == KeyEscape && v.workspace.layout.Frame != "" {
		if err := v.workspace.StepOut(); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		return true
	}
	step := .02
	if mods.Shift {
		step = .1
	}
	return v.splitKey(focused, key, step) || v.floatKey(focused, key, mods)
}

func (v *dockView) splitKey(focused *Widget, key Key, step float64) bool {
	for id, handle := range v.dividers {
		if focused != handle {
			continue
		}
		node := dockFind(v.workspace.layout.Root, id)
		dx, dy := dockKeyDelta(key, step)
		delta := dx
		if node.Axis == DockVertical {
			delta = dy
		}
		if delta == 0 {
			return false
		}
		if err := v.workspace.ResizeSplit(id, max(.001, min(.999, node.Ratio+delta))); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		return true
	}
	return false
}

func dockKeyDelta(key Key, step float64) (float64, float64) {
	switch key {
	case KeyLeft:
		return -step, 0
	case KeyRight:
		return step, 0
	case KeyUp:
		return 0, -step
	case KeyDown:
		return 0, step
	}
	return 0, 0
}

func (v *dockView) floatGestureBounds(floating DockFloat, kind string, dx, dy float64, viewport Rect) Rect {
	b := floating.Bounds
	if kind == "move" {
		b.X = max(0, min(1-b.W, b.X+dx))
		b.Y = max(0, min(1-b.H, b.Y+dy))
		return b
	}
	mw, mh := v.workspace.minimum(floating.Group)
	mw, mh = mw/max(1, viewport.W), mh/max(1, viewport.H)
	sides := strings.TrimPrefix(kind, "resize")
	if sides == "" {
		sides = ":se"
	}
	if strings.Contains(sides, "e") {
		b.W = min(1-b.X, max(min(1-b.X, mw), b.W+dx))
	}
	if strings.Contains(sides, "s") {
		b.H = min(1-b.Y, max(min(1-b.Y, mh), b.H+dy))
	}
	if strings.Contains(sides, "w") {
		right := b.X + b.W
		b.X = max(0, min(right-min(right, mw), b.X+dx))
		b.W = right - b.X
	}
	if strings.Contains(sides, "n") {
		bottom := b.Y + b.H
		b.Y = max(0, min(bottom-min(bottom, mh), b.Y+dy))
		b.H = bottom - b.Y
	}
	return b
}

func (v *dockView) raiseAt(phase pointerPhase, x, y float64) bool {
	if phase != pointerDown {
		return false
	}
	hit := v.ui.hit(x, y)
	for i, floating := range v.workspace.layout.Floating {
		if i == len(v.workspace.layout.Floating)-1 {
			break
		}
		if v.ui.descendant(hit, v.groupID(floating.Group.ID)) {
			layout := v.workspace.Layout()
			dockRaiseFloat(&layout, floating.Group.ID)
			if err := v.workspace.commit(layout, DockSelected, []string{floating.Group.Active}); err != nil {
				v.ui.emit(v.root, DockError, err)
			}
			break
		}
	}
	return false
}

func dockTooltipDelay() *time.Duration { d := 500 * time.Millisecond; return &d }
