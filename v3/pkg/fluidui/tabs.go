package fluidui

import (
	"fmt"
	"sort"
)

const (
	// TabsKind owns a selection, a TabsListKind and keyed TabsContentKind panels.
	TabsKind        Kind = "tabs"
	TabsListKind    Kind = "tabs-list"
	TabsContentKind Kind = "tabs-content"
)

type TabsOrientation string

const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)

type TabsActivationMode string

const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)

// TabsOptions configures a managed tab set. Value is the initial choice; use
// SetTabsValue after Add. Empty Value leaves every panel inactive. Orientation
// defaults to horizontal and ActivationMode to automatic. Manual activation
// moves focus with arrows and selects with Space/Enter. Each root is independent,
// including roots nested inside another root's content.
type TabsOptions struct {
	Value          string
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	revision       uint64
	roving         string
	// Retained workspaces can paint selected tabs above their neighbours while
	// keyboard navigation follows the committed document order.
	navigationOrder *tabsNavigationOrder
	// flush seats the panel directly under the tab strip, as a tab's own surface.
	flush bool
}

type tabsNavigationOrder struct{ choices []string }

func (ui *UI) managedTabs(w *Widget) *Widget {
	if w == nil || w.Kind != TabKind {
		return nil
	}
	list := ui.byID[w.Parent]
	if list == nil || list.Kind != TabsListKind {
		return nil
	}
	root := ui.byID[list.Parent]
	if root == nil || root.Kind != TabsKind {
		return nil
	}
	return root
}

func tabsVertical(root *Widget) bool {
	return root != nil && root.Tabs != nil && root.Tabs.Orientation == TabsVertical
}

func (ui *UI) validateTabs(w *Widget) error {
	switch w.Kind {
	case TabsKind:
		if w.Tabs == nil {
			w.Tabs = &TabsOptions{}
		}
		switch w.Tabs.Orientation {
		case "", TabsHorizontal, TabsVertical:
		default:
			return fmt.Errorf("invalid tabs orientation %q", w.Tabs.Orientation)
		}
		switch w.Tabs.ActivationMode {
		case "", TabsAutomatic, TabsManual:
		default:
			return fmt.Errorf("invalid tabs activation mode %q", w.Tabs.ActivationMode)
		}
		// A caller may reuse an options template for independent roots.
		options := *w.Tabs
		options.revision, options.roving = 0, ""
		w.Tabs = &options
		w.Group = w.ID
	case TabsListKind, TabsContentKind:
		parent := ui.byID[w.Parent]
		if parent == nil || parent.Kind != TabsKind {
			return fmt.Errorf("%s requires a tabs parent", w.Kind)
		}
		if w.Kind == TabsListKind {
			if w.Variant != "" && w.Variant != Default && w.Variant != Line {
				return fmt.Errorf("tabs list variant must be default or line")
			}
		}
		if w.Kind == TabsContentKind && w.Choice == "" {
			return fmt.Errorf("tabs content requires a choice")
		}
		for _, other := range ui.children(parent.ID) {
			if other.Kind == w.Kind && (w.Kind == TabsListKind || other.Choice == w.Choice) {
				return fmt.Errorf("duplicate %s in tabs %q", w.Kind, parent.ID)
			}
		}
	case TabKind:
		root := ui.managedTabs(w)
		if root == nil {
			return ui.validateGroup(w)
		}
		if w.Multiple {
			return fmt.Errorf("tabs allow one selected choice")
		}
		if w.Group != "" && w.Group != root.ID {
			return fmt.Errorf("managed tab group must match its tabs root")
		}
		w.Group = root.ID
		if w.Choice == "" {
			w.Choice = w.ID
		}
		for _, other := range ui.widgets {
			if ui.managedTabs(other) == root && other.Choice == w.Choice {
				return fmt.Errorf("duplicate tab choice %q", w.Choice)
			}
		}
		if w.Checked && root.Tabs.Value != "" && root.Tabs.Value != w.Choice {
			return fmt.Errorf("checked tab conflicts with tabs value")
		}
		if w.Checked {
			root.Tabs.Value = w.Choice
		}
		w.Checked = root.Tabs.Value == w.Choice
	}
	return nil
}

func (ui *UI) inactiveTabsContent(w *Widget) bool {
	if w == nil || w.Kind != TabsContentKind {
		return false
	}
	root := ui.byID[w.Parent]
	return root == nil || root.Tabs == nil || root.Tabs.Value != w.Choice
}

// TabsValue reads the selected choice. An empty value represents no selection.
func (ui *UI) TabsValue(id string) (string, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != TabsKind {
		return "", fmt.Errorf("%q is not a tabs root", id)
	}
	return w.Tabs.Value, nil
}

// SetTabsValue selects a registered trigger choice, or clears selection with "".
// Programmatic selection may target a disabled trigger. All matching panels and
// trigger states update before callbacks. Inactive content retains its values
// and caller-owned Hidden flags, but leaves layout, painting and interaction.
// Change is emitted once on the root, with Group=root.ID and Value=choice.
func (ui *UI) SetTabsValue(id, value string) error {
	root := ui.byID[id]
	if root == nil || root.Kind != TabsKind {
		return fmt.Errorf("%q is not a tabs root", id)
	}
	if value != "" && ui.tabsTrigger(root, value) == nil {
		return fmt.Errorf("tabs %q has no trigger for %q", id, value)
	}
	return ui.setTabsValue(root, value)
}

func (ui *UI) tabsTrigger(root *Widget, value string) *Widget {
	for _, w := range ui.widgets {
		if ui.managedTabs(w) == root && w.Choice == value {
			return w
		}
	}
	return nil
}

func (ui *UI) setTabsValue(root *Widget, value string) error {
	if root.Tabs.Value == value {
		return nil
	}
	root.Tabs.Value = value
	root.Tabs.revision++
	revision := root.Tabs.revision
	root.Tabs.roving = ""
	for _, w := range ui.widgets {
		if ui.managedTabs(w) == root {
			w.Checked = w.Choice == value
		}
	}
	ui.dismissInactiveTabs(root, revision)
	if !ui.currentTabs(root, revision) {
		return nil
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		if err := ui.Layout(ui.Viewport); err != nil {
			return err
		}
	}
	if ui.currentTabs(root, revision) {
		// Avoid forwarding a stale value to the global callback when the root
		// callback selects another tab synchronously.
		e := Event{ID: root.ID, Group: root.ID, Type: Change, Value: value}
		ui.deliver(root, e, func() bool { return ui.currentTabs(root, revision) })
	}
	return nil
}

func (ui *UI) currentTabs(root *Widget, revision uint64) bool {
	return ui.byID[root.ID] == root && root.Tabs.revision == revision
}

// Explicit focus can reach any tab without adding every trigger to Tab order.
func (ui *UI) explicitTabFocusAvailable(w *Widget) bool {
	return w != nil && w.Kind == TabKind && ui.focusAvailable(w) && !ui.inHoverCard(w)
}

func (ui *UI) tabsTabStop(root *Widget) *Widget {
	var first, selected *Widget
	for _, w := range ui.widgets {
		if ui.managedTabs(w) != root || !ui.focusAvailable(w) {
			continue
		}
		if w.ID == root.Tabs.roving {
			return w
		}
		if first == nil {
			first = w
		}
		if w.Choice == root.Tabs.Value {
			selected = w
		}
	}
	if selected != nil {
		return selected
	}
	return first
}

// Managed tabs select on press, including manual mode. A callback that redirects
// selection or replaces the tree owns the final state; release only emits Click.
func (ui *UI) tabsPointerDown(w *Widget, x, y float64, mods Modifiers) bool {
	root := ui.managedTabs(w)
	if root == nil {
		return false
	}
	ui.captured, ui.resizing = "", false
	if mods.Control {
		return true
	}
	revision := root.Tabs.revision
	ui.setFocus(w, false)
	if ui.byID[root.ID] != root || ui.byID[w.ID] != w || ui.focused != w.ID || !ui.available(w) {
		return true
	}
	if root.Tabs.revision != revision && root.Tabs.Value != w.Choice {
		return true
	}
	_ = ui.setTabsValue(root, w.Choice)
	if ui.byID[root.ID] == root && ui.byID[w.ID] == w && ui.available(w) {
		ui.captured = w.ID
		ui.prepareDrag(w, x, y)
	}
	return true
}

func (ui *UI) tabsKey(w, root *Widget, key Key) bool {
	vertical := tabsVertical(root)
	if vertical && (key == KeyLeft || key == KeyRight) || !vertical && (key == KeyUp || key == KeyDown) {
		return false
	}
	delta := 0
	switch key {
	case KeyLeft, KeyUp:
		delta = -1
	case KeyRight, KeyDown:
		delta = 1
	case KeyHome, KeyEnd:
	default:
		return false
	}
	if !vertical && widgetDirection(root) == RightToLeft {
		delta = -delta
	}
	var members []*Widget
	for _, member := range ui.paintOrder() {
		if ui.managedTabs(member) == root && ui.focusAvailable(member) {
			members = append(members, member)
		}
	}
	if len(members) == 0 {
		return true
	}
	if navigation := root.Tabs.navigationOrder; navigation != nil {
		order := make(map[string]int, len(navigation.choices))
		for index, choice := range navigation.choices {
			order[choice] = index
		}
		sort.SliceStable(members, func(i, j int) bool { return order[members[i].Choice] < order[members[j].Choice] })
	}
	index := 0
	for i, member := range members {
		if member == w {
			index = i
			break
		}
	}
	next := (index + delta + len(members)) % len(members)
	if key == KeyHome {
		next = 0
	} else if key == KeyEnd {
		next = len(members) - 1
	}
	target := members[next]
	revision := root.Tabs.revision
	root.Tabs.roving = target.ID
	ui.setFocus(target, true)
	if ui.currentTabs(root, revision) && ui.byID[target.ID] == target && ui.focused == target.ID && ui.focusAvailable(target) && root.Tabs.ActivationMode != TabsManual {
		_ = ui.setTabsValue(root, target.Choice)
	}
	return true
}

// Portal ownership follows both ancestry and return-focus links. A root-level
// popup launched from a panel belongs to that panel even though it paints outside.
func (ui *UI) inInactiveTabs(w, root *Widget) bool {
	queue := []*Widget{w}
	seen := make(map[*Widget]bool)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == nil || seen[current] {
			continue
		}
		seen[current] = true
		if current.Kind == TabsContentKind && current.Parent == root.ID && ui.inactiveTabsContent(current) {
			return true
		}
		queue = append(queue, ui.byID[current.Parent])
		if isOverlay(current) && current.Open {
			queue = append(queue, ui.byID[current.returnFocus])
		}
		if anchoredPopover(current) {
			queue = append(queue, ui.byID[current.Popover.AnchorID])
		}
		if current.Kind == HoverCardKind && current.HoverCard != nil {
			queue = append(queue, ui.byID[current.HoverCard.AnchorID])
		}
	}
	return false
}

func (ui *UI) dismissInactiveTabs(root *Widget, revision uint64) {
	keyboard := ui.focusVisible
	restore := ui.inInactiveTabs(ui.byID[ui.focused], root)
	current := func() bool { return ui.currentTabs(root, revision) }
	if ui.textInput != nil && ui.inInactiveTabs(ui.textInput.widget, root) {
		ui.textInput.Cancel()
	}
	if !current() {
		return
	}
	ids := []string{ui.captured, ui.textSelecting}
	if ui.scrollDrag != nil {
		ids = append(ids, ui.scrollDrag.owner)
	}
	if ui.carouselDrag != nil {
		ids = append(ids, ui.carouselDrag.owner)
	}
	if ui.resizableDrag != nil {
		ids = append(ids, ui.resizableDrag.owner)
	}
	for _, id := range ids {
		if ui.inInactiveTabs(ui.byID[id], root) {
			ui.CancelPointer()
			break
		}
	}
	if !current() {
		return
	}
	if ui.drag != nil && (ui.inInactiveTabs(ui.byID[ui.drag.event.Source], root) || ui.inInactiveTabs(ui.byID[ui.drag.event.Target], root)) {
		ui.CancelDrag()
	}
	if !current() {
		return
	}
	if ui.selectMenu != nil && ui.inInactiveTabs(ui.byID[ui.selectMenu.owner], root) {
		ui.CloseSelect()
	}
	closing := append([]string(nil), ui.overlays...)
	for i := len(closing) - 1; i >= 0 && current(); i-- {
		if popup := ui.byID[closing[i]]; popup != nil && popup.Open && ui.inInactiveTabs(popup, root) {
			_ = ui.CloseOverlay(popup.ID)
		}
	}
	if !restore || !current() {
		return
	}
	if focus := ui.byID[ui.focused]; focus != nil && ui.available(focus) {
		return // Preserve focus deliberately redirected by a callback.
	}
	// Restore focus without changing an explicit empty or disabled selection.
	ui.setFocusWithTabs(ui.tabsTabStop(root), keyboard, false)
}

func tabListGap(variant Variant) float64 {
	if variant == Line {
		return 4
	}
	return 0
}

func tabsFlexStyle(w *Widget, style *FlexStyle) {
	switch w.Kind {
	case TabsKind:
		style.Direction = Column
		if tabsVertical(w) {
			style.Direction = Row
		}
		if style.Gap == 0 && !w.Tabs.flush {
			style.Gap = 8
		}
	case TabsListKind:
		style.Direction = Row
		style.AlignItems = AlignCenter
		if tabsVertical(w.parent) {
			style.Direction = Column
			style.AlignItems = AlignStretch
		} else if style.Height.Unit == AutoLength && w.preferred.H <= 0 {
			style.Height = TextPx(w.skinSize(func(m Metrics) float64 { return m.TabListHeight }, 36))
		}
		if style.Gap == 0 {
			style.Gap = w.skinSize(func(m Metrics) float64 { return m.TabListGap }, tabListGap(w.Variant))
		}
		style.NoShrink = true
		if style.AlignSelf == AlignAuto {
			style.AlignSelf = AlignStart
		}
		if style.Padding == (Edges{}) {
			style.Padding = AllEdges(3)
		}
	case TabsContentKind:
		if w.Flex == nil {
			style.Direction = Column
		}
		if tabsVertical(w.parent) && style.Grow == 0 {
			style.Grow = 1
		}
	case TabKind:
		if w.parent != nil && w.parent.Kind == TabsListKind {
			style.NoShrink = true
			if style.Height.Unit == AutoLength && w.preferred.H <= 0 {
				builtin := 29.
				if tabsVertical(w.parent.parent) {
					builtin = 30
				}
				style.Height = TextPx(w.skinSize(func(m Metrics) float64 { return m.TabHeight }, builtin))
			}
		}
	}
}

func (ui *UI) drawTabTrigger(r *Renderer, w *Widget, s State) {
	root := ui.managedTabs(w)
	if root == nil {
		r.TabTriggerWithIcons(w.Bounds, w.Text, w.Variant, s, w.componentIcons())
		return
	}
	r.tabTriggerIcons(w.Bounds, w.Text, ui.byID[w.Parent].Variant, s, tabsVertical(root), w.componentIcons())
}
