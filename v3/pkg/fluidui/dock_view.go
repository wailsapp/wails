package fluidui

import (
	"encoding/base64"
	"fmt"
	"image/color"
	"time"
)

// dockTabAccessibility says how to reach what a pointer finds by dragging a tab.
var dockTabAccessibility = &AccessibilityOptions{Description: "Shift+F10 opens the panel menu"}

// dockAutoHideAccessibility adds what an auto-hidden group does with the focus.
var dockAutoHideAccessibility = &AccessibilityOptions{Description: "Auto-hidden panel: it comes out while focus is in it, and Escape puts it away. Shift+F10 opens the panel menu"}

// DockMountOptions places a workspace inside an existing UI. An empty Parent
// makes it a root; Flex uses the same sizing rules as other retained components.
type DockMountOptions struct {
	ID, Parent string
	Flex       FlexStyle
	Chrome     *DockChrome
}

type dockPanelWidgets struct {
	trigger, content *Widget
}

type dockView struct {
	tools             map[string][]string // each group's toolbar, as shown: action IDs and "" for separators
	workspace         *DockWorkspace
	ui                *UI
	root              *Widget
	groups            map[string]*Widget
	panels            map[string]dockPanelWidgets
	arrangement       *dockArrangement
	landing           *dockLanding
	drag              *DockDrag
	preview           Rect
	tabInsertion      Rect
	geometryDrag      *dockGeometryDrag
	dividers          map[string]*Widget
	chrome            *DockChrome
	ghost             dockGhost
	motion            *dockMotion
	instant           bool
	transferPreview   *Widget
	windowMenuActions map[string]func() error
	pins              map[string][]string // the pin buttons each group has
	dropLabel         string
	flight            *dockFlight
	handedOff         bool // a native drag has taken over from v.drag
	lastPress         dockPress
	shapes            map[string]dockGroupShape
	reveals           map[string]*dockReveal // auto-hidden groups that have been out
	strips            map[string]*Widget     // what auto-hidden groups rest as
	placed            DockGeometry           // the last layout
	menuGroup         string                 // whose panel menu was opened last
	lastFocus         string                 // where focus was before an auto-hidden group
}

// dockGroupShape is what a group's inner layout depends on.
type dockGroupShape struct {
	width, height float64
	active        string
	stripHidden   bool
	revision      uint64
}

// dockPress is a press on a header, remembered for telling a double press.
type dockPress struct {
	group string
	at    time.Time
	x, y  float64
}

func (v *dockView) groupID(id string) string {
	return v.root.ID + "::group:" + base64.RawURLEncoding.EncodeToString([]byte(id))
}

func dockGroups(layout DockLayout) []*DockNode {
	var groups []*DockNode
	var visit func(*DockNode)
	visit = func(node *DockNode) {
		if node == nil {
			return
		}
		if node.Axis == "" {
			groups = append(groups, node)
			return
		}
		visit(node.First)
		visit(node.Second)
	}
	visit(layout.Root)
	for _, floating := range layout.Floating {
		groups = append(groups, floating.Group)
	}
	for _, hidden := range layout.Hidden {
		groups = append(groups, hidden.Group)
	}
	return groups
}

func (v *dockView) groupElement(group *DockNode, content bool) Element {
	return v.groupElementWithPanels(group, content, v.workspace.panels)
}

func (v *dockView) groupElementWithPanels(group *DockNode, content bool, panels map[string]DockPanel) Element {
	props := TabsProps{Variant: Line}
	if content {
		props.Value = group.Active
		for _, id := range group.Tabs {
			panel := panels[id]
			title := panel.Title
			if title == "" {
				title = panel.ID
			}
			children := []Element{}
			if panel.Content.Widget != nil {
				children = append(children, panel.Content)
			}
			if !panel.Fill {
				bodyID := v.groupID(group.ID) + "::body:" + id
				children = []Element{idScrollArea(bodyID, children...).WithFlex(FlexStyle{Grow: 1, Width: Percent(100), Height: Percent(100), MinHeight: Px(0)})}
			}
			props.Items = append(props.Items, TabItem{Value: id, Text: title, Icons: IconSlots{Leading: panel.Icon}, Children: children})
		}
	}
	props.OnChange = func(panel string) {
		if err := v.workspace.Select(panel); err != nil {
			// A callback can remove the workspace during the initiating event.
			// Keep its error observable through the normal UI event stream.
			v.ui.emit(v.root, DockError, err)
		}
	}
	e := idNewTabs(v.groupID(group.ID), props).WithFlex(FlexStyle{Position: Absolute, Direction: Column})
	e.Widget.Tabs.flush = true
	if v.chrome.TabBarHeight > 0 && len(e.Children) > 0 {
		list := &e.Children[0]
		list.Widget.Flex.Height = Px(v.chrome.TabBarHeight)
		height := v.chrome.TabBarHeight - 7
		if v.chrome.TabHeight > 0 {
			// Tabs that stand apart are in the strip's middle, not at its foot.
			height = v.chrome.TabHeight
			list.Widget.Flex.AlignItems = AlignCenter
		}
		for _, trigger := range list.Children {
			trigger.Widget.Flex.Height = Px(height)
		}
	}
	if len(e.Children) > 0 {
		// Triggers are not containers, so each close button is a sibling in the
		// tab list, positioned over its tab and reparented with it.
		list := &e.Children[0]
		for _, trigger := range append([]Element(nil), list.Children...) {
			panel := panels[trigger.Widget.Choice]
			list.Children = append(list.Children, v.tabCloseButton(trigger.Widget.ID, panel.ID, !panel.Unclosable))
			if panel.Header {
				list.Children = append(list.Children, v.headerSlot(trigger.Widget.ID))
			}
		}
	}
	if v.chrome.NewTab != nil && len(e.Children) > 0 {
		e.Children[0].Children = append(e.Children[0].Children, v.newTabButton(group.ID))
	}
	e.Widget.Parent = v.root.ID
	e.Widget.Paint = func(r *Renderer, b Rect) {
		if v.workspace.bare {
			return
		}
		if v.workspace.Floating(v.activeOf(group.ID)) || v.revealShown(group.ID) > 0 {
			r.Shadow(b, dockCardRadius, dockCardBlur, color.NRGBA{A: dockCardOpacity})
		}
		v.chrome.Frame(r, b)
	}
	e.Children[0].Widget.Paint = v.chrome.TabBar
	e.Widget.component = &componentHooks{clip: true}
	e.Children = append(e.Children, v.groupControls(group.ID)...)
	return e
}

// DockError carries an error from an interactive workspace command. Programmatic
// commands return errors directly; UI.OnEvent can report interactive failures.
const DockError EventType = "dock-error"

// Mount registers each panel's content exactly once. Moving or hiding panels
// subsequently reparents their retained widgets instead of remounting them.
func (w *DockWorkspace) Mount(ui *UI, options DockMountOptions) error {
	if ui == nil || options.ID == "" || w.view != nil {
		return fmt.Errorf("dock mount requires a UI, an ID and an unmounted workspace")
	}
	root := idNewFlex(options.ID, options.Flex)
	root.Widget.Parent = options.Parent
	v := &dockView{workspace: w, ui: ui, root: root.Widget, chrome: dockChrome(ui, options), groups: make(map[string]*Widget), panels: make(map[string]dockPanelWidgets), dividers: make(map[string]*Widget), pins: make(map[string][]string), tools: make(map[string][]string), shapes: make(map[string]dockGroupShape), reveals: make(map[string]*dockReveal), strips: make(map[string]*Widget)}
	w.titleHeight = dockTitleHeight
	if v.chrome.TabBarHeight > 0 {
		w.titleHeight = v.chrome.TabBarHeight
	}
	root.Children = append(root.Children, v.tabListMenu(), v.tabListButton(options.ID+"::tabs", "Reopen a tab…", false))
	preview := idNewFlex(options.ID+"::transfer-preview", FlexStyle{Position: Absolute, Order: 1000000})
	preview.Widget.Hidden, preview.Widget.Inert = true, true
	preview.Widget.Paint = func(r *Renderer, b Rect) {
		if v.flight != nil {
			v.paintFlight(r)
			return
		}
		r.Fill(b.Inset(2), 5, alpha(r.Theme.Ring, .10))
		r.Border(b.Inset(2), 5, 2, r.Theme.Ring)
		if v.tabInsertion.H > 0 {
			r.Fill(v.tabInsertion, 1, r.Theme.Ring)
		}
	}
	v.transferPreview = preview.Widget
	root.Children = append(root.Children, preview)
	for _, group := range dockGroups(w.layout) {
		root.Children = append(root.Children, v.groupElement(group, true))
	}
	for _, node := range dockSplits(w.layout.Root) {
		root.Children = append(root.Children, v.geometryControl(node.ID, "split", ""))
	}
	if err := ui.AddTree(root); err != nil {
		return err
	}
	for _, group := range dockGroups(w.layout) {
		id := v.groupID(group.ID)
		v.groups[group.ID] = ui.byID[id]
		for _, panel := range group.Tabs {
			v.panels[panel] = dockPanelWidgets{trigger: ui.byID[id+"::tab:"+panel], content: ui.byID[id+"::panel:"+panel]}
		}
	}
	for _, node := range dockSplits(w.layout.Root) {
		v.dividers[node.ID] = ui.byID[v.controlID(node.ID, "split")]
	}
	root.Widget.component = &componentHooks{
		state:       w,
		dropPaint:   func(r *Renderer, _ *Widget, _ DragEvent) { v.paintDropPreview(r) },
		afterLayout: func(*UI, *Widget) { v.layout() },
		step:        func(*UI, *Widget) bool { return v.stepMotion() },
		removed:     func(*UI, *Widget) { w.view = nil },
		key:         func(_ *UI, _ *Widget, key Key, mods Modifiers) bool { return v.key(key, mods) },
		pointer: func(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
			v.pressReveal(phase, x, y)
			return v.raiseAt(phase, x, y) || v.headerPress(phase, x, y)
		},
		contextMenu: func(_ *UI, target *Widget, x, y float64, keyboard bool) bool {
			return v.headerContextMenu(target, x, y, keyboard)
		},
		secondaryDrag: func(_ *UI, target *Widget, x, y float64) bool {
			return v.secondaryDrag(target, x, y)
		},
	}
	root.Widget.DropTypes = []string{root.Widget.ID + "::dock"}
	root.Widget.OnEvent = v.dropEvent
	w.view = v
	if err := v.addStrips(w.layout); err != nil {
		return err
	}
	v.sync()
	return nil
}

// PanelTabID is the UI widget ID of a mounted panel's tab button (its close
// button is that ID + "::tabx"), or "" before Mount. The ID is fixed when the
// panel is created and does not change as the tab moves between groups.
func (w *DockWorkspace) PanelTabID(panel string) string {
	if w.view == nil || w.view.panels[panel].trigger == nil {
		return ""
	}
	return w.view.panels[panel].trigger.ID
}

// mountGroup builds and registers the widgets for a group created after Mount.
func (v *dockView) mountGroup(group *DockNode) error {
	if err := v.ui.AddTree(v.groupElement(group, true)); err != nil {
		return err
	}
	id := v.groupID(group.ID)
	v.groups[group.ID] = v.ui.byID[id]
	for _, panel := range group.Tabs {
		v.panels[panel] = dockPanelWidgets{trigger: v.ui.byID[id+"::tab:"+panel], content: v.ui.byID[id+"::panel:"+panel]}
	}
	return nil
}

func (v *dockView) prepare(layout DockLayout) error {
	var additions []Element
	for _, group := range dockGroups(layout) {
		if v.groups[group.ID] == nil {
			additions = append(additions, v.groupElement(group, false))
		}
	}
	for _, node := range dockSplits(layout.Root) {
		if v.dividers[node.ID] == nil {
			control := v.geometryControl(node.ID, "split", "")
			control.Widget.Parent = v.root.ID
			additions = append(additions, control)
		}
	}
	if len(additions) > 0 {
		if err := v.ui.AddTree(additions...); err != nil {
			return err
		}
		for _, group := range dockGroups(layout) {
			v.groups[group.ID] = v.ui.byID[v.groupID(group.ID)]
		}
		for _, node := range dockSplits(layout.Root) {
			v.dividers[node.ID] = v.ui.byID[v.controlID(node.ID, "split")]
		}
	}
	return v.addStrips(layout)
}

func (v *dockView) suspend() {
	if drag := v.ui.drag; drag != nil && (v.ui.descendant(v.ui.byID[drag.event.Source], v.root.ID) || v.ui.descendant(v.ui.byID[drag.event.Target], v.root.ID)) {
		v.ui.CancelDrag()
	}
	for _, root := range v.groups {
		root.Tabs.Value = ""
		root.Tabs.revision++
		v.ui.dismissInactiveTabs(root, root.Tabs.revision)
	}
}

func (v *dockView) sync() {
	if v.drag != nil && v.drag.revision != v.workspace.revision {
		v.arrangement = nil
		v.ui.CancelDrag()
	}
	revision := v.workspace.revision
	current := func() bool { return v.workspace.revision == revision && v.workspace.view == v }
	hadFocus := v.ui.descendant(v.ui.byID[v.ui.focused], v.root.ID)
	groups := dockGroups(v.workspace.layout)
	retained := make(map[string]bool, len(groups))
	for _, group := range groups {
		retained[group.ID] = true
		root := v.groups[group.ID]
		root.Tabs.Value = group.Active
		root.Tabs.navigationOrder = &tabsNavigationOrder{choices: group.Tabs}
		root.Tabs.revision++
		list := v.ui.byID[root.ID+"::list"]
		list.Flex.Order = -1
		v.dragSource(list, "", group.ID)
		// An arrow until it is dragged, when the UI shows the grabbing hand: a strip is
		// mostly a panel's title and controls, and a hand over all of it read as a link.
		list.CursorOverride = nil
		if v.workspace.groupFixed(group) {
			list.Draggable = false // it stays where it is
		}
		root.component.clip = true
		for _, floating := range v.workspace.layout.Floating {
			if floating.Group.ID == group.ID {
				root.component.clip = false // a float's shadow falls outside it
			}
		}
		if err := v.syncPins(group); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		if err := v.syncToolbar(group); err != nil {
			v.ui.emit(v.root, DockError, err)
		}
		for index, id := range group.Tabs {
			panel := v.panels[id]
			panel.trigger.Parent, panel.trigger.parent, panel.trigger.Group = list.ID, list, root.ID
			if x := v.ui.byID[panel.trigger.ID+"::tabx"]; x != nil {
				x.Parent, x.parent = list.ID, list
			}
			if slot := v.ui.byID[panel.trigger.ID+dockHeaderSuffix]; slot != nil {
				slot.Parent, slot.parent = list.ID, list
			}
			panel.trigger.Checked = id == group.Active
			panel.trigger.Flex.Order = index
			if v.chrome.TabOverlap > 0 && id == group.Active {
				// Overlapping tabs: the active one paints above its neighbours.
				panel.trigger.Flex.Order = 1000 + index
			}
			panel.trigger.component = &componentHooks{clip: !v.chrome.TabOverflow}
			panel.trigger.Accessibility = dockTabAccessibility
			if group.AutoHide {
				panel.trigger.Accessibility = dockAutoHideAccessibility
			}
			v.dragSource(panel.trigger, id, "")
			panel.trigger.Draggable = !v.workspace.panels[id].Fixed
			panel.trigger.PaintControl = v.chrome.Tab
			if v.solo(group) {
				panel.trigger.PaintControl = v.chrome.Title
			}
			panel.content.Parent, panel.content.parent = root.ID, root
			padding := v.contentPadding(id)
			panel.content.Flex = &FlexStyle{Direction: Column, Grow: 1, MinHeight: Px(0), Padding: AllEdges(padding), Gap: 8}
		}
	}
	// Content has moved before obsolete chrome is removed, so Remove cannot
	// dispose a moved editor or cancel its own component lifecycle.
	for id, root := range v.groups {
		if !retained[id] {
			if err := v.ui.Remove(root.ID); err != nil {
				v.ui.emit(v.root, DockError, err)
			}
			if !current() {
				return
			}
			if strip := v.strips[id]; strip != nil {
				if err := v.ui.Remove(strip.ID); err != nil {
					v.ui.emit(v.root, DockError, err)
				}
				if !current() {
					return
				}
				delete(v.strips, id)
			}
			delete(v.groups, id)
			delete(v.pins, id)
			delete(v.shapes, id)
		}
	}
	v.layout()
	// An externally changed layout must not leave stale actions in an open list.
	if menu := v.ui.selectMenu; menu != nil && menu.owner == v.tabMenuID() {
		v.ui.CloseSelect()
		if !current() {
			return
		}
	}
	for _, group := range groups {
		root := v.groups[group.ID]
		v.ui.dismissInactiveTabs(root, root.Tabs.revision)
		if !current() {
			return
		}
	}
	if focused := v.ui.byID[v.ui.focused]; focused != nil && !v.ui.available(focused) {
		v.ui.setFocus(nil, v.ui.focusVisible)
		if !current() {
			return
		}
	}
	if hadFocus && v.ui.focused == "" {
		if empty := v.ui.byID[v.root.ID+"::tabs"]; !empty.Hidden {
			v.ui.setFocus(empty, true)
			return
		}
		for _, widget := range v.ui.focusOrder() {
			if widget.Kind == TabKind && widget.Checked && v.ui.descendant(widget, v.root.ID) && v.ui.available(widget) && !v.inFold(widget) {
				v.ui.setFocusWithTabs(widget, true, false)
				break
			}
		}
	}
}

// contentPadding keeps content off a panel's edges. Content that fills its panel
// clears only the frame's own line.
func (v *dockView) contentPadding(panel string) float64 {
	switch {
	case v.workspace.bare:
		return 0
	case v.workspace.panels[panel].Fill:
		return min(1, v.chrome.ContentPadding)
	}
	return v.chrome.ContentPadding
}

func (v *dockView) activeOf(id string) string {
	if group := dockGroup(&v.workspace.layout, id); group != nil {
		return group.Active
	}
	return ""
}

func (v *dockView) layout() {
	bounds := Rect{W: v.root.Bounds.W, H: v.root.Bounds.H}
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	v.workspace.shown = bounds
	g, err := v.workspace.with(v.presentedLayout()).Geometry(bounds)
	if drag := v.geometryDrag; drag != nil && drag.revision == v.workspace.revision {
		g, err = v.workspace.with(drag.next).Geometry(bounds)
	}
	if err != nil {
		v.ui.emit(v.root, DockError, err)
		return
	}
	empty := v.ui.byID[v.root.ID+"::tabs"]
	empty.Hidden = v.workspace.layout.Root != nil || len(v.workspace.layout.Floating) != 0
	empty.Disabled = len(v.workspace.layout.Hidden) == 0
	empty.Bounds = Rect{X: max(0, (bounds.W-160)/2), Y: max(0, (bounds.H-32)/2), W: min(160, bounds.W), H: min(32, bounds.H)}
	v.layoutArrangementPreview(g)
	progress := v.motionProgress()
	for id, root := range v.groups {
		b, visible := g.Nodes[id]
		strip, folded := g.Strips[id]
		v.layoutGroup(id, root, b, visible, strip, folded, progress)
	}
	for index, id := range g.Floating {
		if root := v.groups[id]; root != nil {
			root.Flex.Order = index + 1
			root.component.solid = true
		}
	}
	v.layoutFolds(g)
	v.layoutDividers(g)
	v.animateDividers(progress)
}

func (v *dockView) layoutGroup(id string, root *Widget, b Rect, visible bool, strip DockStrip, folded bool, progress float64) {
	if v.layoutDragSource(id, root) {
		return
	}
	root.Hidden = !visible
	if !visible {
		root.Tabs.Value = ""
		return
	}
	root.Tabs.Value = v.arrangementActive(id)
	root.component.clipArea = nil
	if folded {
		b = v.foldBounds(root, id, strip)
	} else {
		b = v.motionBounds(id, b, progress)
	}
	root.Flex.Width, root.Flex.Height = Px(b.W), Px(b.H)
	root.Bounds = b
	root.Flex.Order = 0
	root.component.solid = false
	if f := v.flight; f == nil || f.group != id {
		root.Opacity = nil
	}
	list := v.ui.byID[root.ID+"::list"]
	list.Hidden = v.workspace.WindowMode() == DockWindowContentOnly || v.workspace.bare
	// Only what changed shape needs laying out again: the frame's own layout pass
	// has done the rest, and a group's content can be large.
	shape := dockGroupShape{b.W, b.H, root.Tabs.Value, list.Hidden, v.workspace.revision}
	if v.shapes[id] != shape {
		v.shapes[id] = shape
		v.ui.layoutFlex(root)
	}
	v.layoutGroupControls(id, b)
	v.layoutArrangementTabs(id, progress)
	v.layoutWindowHeader(id, b)
	v.layoutFoldEdge(id, b, strip, folded)
}
