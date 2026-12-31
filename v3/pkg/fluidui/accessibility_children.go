package fluidui

import (
	"fmt"
	"strconv"
)

// AccessibilityChild describes one controller-owned part. Keys remain stable
// while present and are scoped to the owner widget's incarnation. ParentKey may
// reference an earlier child; an empty key attaches to the owner.
type AccessibilityChild struct {
	Key, ParentKey string
	// A nonzero Node.VisibleBounds narrows the owner's clip for painted parts.
	// A zero rectangle uses the ordinary owner/viewport clipping.
	Node AccessibilityNode
}

// AccessibilityChildrenSource lets custom painted tables, lists and composite
// controls expose semantic parts without manufacturing retained visual widgets.
// Both methods run on the UI goroutine. Publish a bounded visible range for
// virtual collections and provide navigable controls for adjacent ranges.
type AccessibilityChildrenSource interface {
	AccessibilityChildren() []AccessibilityChild
	PerformAccessibilityChildRequest(key string, request AccessibilityRequest) bool
}

type accessibilityChildKey struct {
	owner AccessibilityID
	key   string
}
type accessibilityChildEntry struct {
	id     AccessibilityID
	owner  *Widget
	node   AccessibilityNode
	invoke func(AccessibilityRequest) bool
}
type semanticPart struct {
	AccessibilityChild
	invoke func(AccessibilityRequest) bool
}

func (ui *UI) appendAccessibilityChildren(w *Widget, parent AccessibilityNode, parentIndex int, nodes *[]AccessibilityNode) {
	parts := ui.accessibilityParts(w)
	ids := map[string]AccessibilityID{}
	for _, part := range parts {
		if part.Key == "" || ids[part.Key] != 0 {
			continue
		}
		key := accessibilityChildKey{w.accessibilityID, part.Key}
		entry, ok := ui.accessibility.children[key]
		if !ok {
			entry.id = AccessibilityID(accessibilitySequence.Add(1))
		}
		n := part.Node.Clone()
		n.ID = entry.id
		n.Parent = parent.ID
		n.WidgetID = w.ID + "::a11y:" + part.Key
		if part.ParentKey != "" {
			id, ok := ids[part.ParentKey]
			if !ok {
				continue
			}
			n.Parent = id
		}
		ids[part.Key] = n.ID
		n.Disabled = n.Disabled || parent.Disabled
		if n.Disabled {
			n.Actions = 0
		}
		// Popup parts intentionally live outside the owner's trigger rectangle.
		clip := ui.Viewport
		if ui.selectMenu == nil || ui.selectMenu.owner != w.ID {
			clip = parent.VisibleBounds
		}
		// A provider may supply a narrower painted viewport within its owner.
		if part.Node.VisibleBounds != (Rect{}) {
			clip = intersectAccessibilityBounds(clip, part.Node.VisibleBounds)
		}
		n.VisibleBounds = intersectAccessibilityBounds(n.Bounds, clip)
		n.Offscreen = n.VisibleBounds.W <= 0 || n.VisibleBounds.H <= 0
		if parentIndex >= 0 {
			(*nodes)[parentIndex].RowCount = max((*nodes)[parentIndex].RowCount, n.RowCount)
			(*nodes)[parentIndex].ColumnCount = max((*nodes)[parentIndex].ColumnCount, n.ColumnCount)
		}
		if n.Focused && parentIndex >= 0 {
			(*nodes)[parentIndex].Focused = false
		}
		entry.owner, entry.node, entry.invoke = w, n, part.invoke
		ui.accessibility.building[key] = entry
		*nodes = append(*nodes, n)
	}
}
func (ui *UI) performAccessibilityChildRequest(r AccessibilityRequest) (bool, bool) {
	if ui.accessibility == nil {
		return false, false
	}
	var found bool
	for _, entry := range ui.accessibility.children {
		if entry.id == r.ID {
			found = true
			break
		}
	}
	if !found {
		return false, false
	}
	// Regenerate on the UI goroutine: removed data, closed menus and disabled
	// owners must invalidate queued requests even before the next native publish.
	ui.AccessibilityTree()
	for _, entry := range ui.accessibility.children {
		if entry.id != r.ID {
			continue
		}
		if entry.node.Disabled || entry.node.Actions&r.Action == 0 || entry.invoke == nil || !ui.available(entry.owner) {
			return true, false
		}
		if r.Action == AccessibilityActivate {
			return true, ui.runAccessibilityInvocation(r.ID, entry.owner.accessibilityID, func() bool { return entry.invoke(r) })
		}
		return true, entry.invoke(r)
	}
	return true, false
}
func (ui *UI) accessibilityParts(w *Widget) []semanticPart {
	if w.Accessibility != nil && w.Accessibility.Children != nil {
		source := w.Accessibility.Children
		children := source.AccessibilityChildren()
		parts := make([]semanticPart, 0, len(children))
		for _, child := range children {
			key := child.Key
			parts = append(parts, semanticPart{child, func(r AccessibilityRequest) bool { return source.PerformAccessibilityChildRequest(key, r) }})
		}
		return parts
	}
	switch c := w.StateProvider.(type) {
	case *VirtualList:
		return c.accessibilityParts()
	case *TreeView:
		return c.accessibilityParts()
	case *VirtualGrid:
		return c.accessibilityParts()
	}
	if w.Kind == CalendarKind && w.Calendar != nil {
		return ui.calendarAccessibilityParts(w)
	}
	if w.Kind == CommandKind && w.Command != nil {
		return ui.commandAccessibilityParts(w)
	}
	if ui.selectMenu != nil && ui.selectMenu.owner == w.ID {
		return ui.menuAccessibilityParts(w)
	}
	return nil
}

// A viewport plus one neighbour at each edge keeps semantic cost independent
// of collection size. Page controls let assistive technology reach every item.
func accessibleWindow(count int, offset, height, rowHeight float64) (int, int) {
	start := max(0, min(count, int(offset/rowHeight)-1))
	end := min(count, max(start, int((offset+height)/rowHeight)+2))
	return start, end
}
func pagePart(key, name string, bounds Rect, choose func()) semanticPart {
	return semanticPart{AccessibilityChild{Key: key, Node: AccessibilityNode{Role: AccessibilityButton, Name: name, Bounds: bounds, Actions: AccessibilityActivate | AccessibilityFocus}}, func(AccessibilityRequest) bool { choose(); return true }}
}
func (l *VirtualList) accessibilityParts() []semanticPart {
	view := l.ui.scrollViewport(l.root)
	start, end := accessibleWindow(l.count, l.root.ScrollY, view.H, l.rowHeight())
	parts := make([]semanticPart, 0, end-start+2)
	if start > 0 {
		parts = append(parts, pagePart("previous", l.ui.Locale().Text("previous-items"), Rect{view.X, view.Y, view.W, 1}, func() { l.focused = max(0, start-1); l.ui.FocusWidget(l.root.ID); l.reveal(l.focused) }))
	}
	for index := start; index < end; index++ {
		label := fmt.Sprintf("Item %d", index+1)
		if l.accessibleLabel != nil {
			label = l.accessibleLabel(index)
		}
		b := Rect{view.X, view.Y + float64(index)*l.rowHeight() - l.root.ScrollY, view.W, l.rowHeight()}
		n := AccessibilityNode{Role: AccessibilityListItem, Name: label, Bounds: b, PositionInSet: index + 1, SetSize: l.count, Selected: accessibilityBoolean(l.selected == index), Focused: l.ui.focused == l.root.ID && l.focused == index, Actions: AccessibilitySelect | AccessibilityDeselect | AccessibilityActivate | AccessibilityFocus | AccessibilityScrollIntoView}
		parts = append(parts, semanticPart{AccessibilityChild{Key: "row:" + strconv.Itoa(index), Node: n}, func(r AccessibilityRequest) bool {
			if r.Action == AccessibilityDeselect {
				if l.selected == index {
					l.Select(-1)
					if l.onSelect != nil {
						l.onSelect(-1)
					}
				}
				return true
			}
			l.focused = index
			l.ui.FocusWidget(l.root.ID)
			l.reveal(index)
			if r.Action == AccessibilitySelect || r.Action == AccessibilityActivate {
				l.choose(index)
			}
			if r.Action == AccessibilityActivate && l.onActivate != nil && l.registered() {
				l.onActivate(index)
			}
			return true
		}})
	}
	if end < l.count {
		parts = append(parts, pagePart("next", l.ui.Locale().Text("next-items"), Rect{view.X, view.Y + view.H - 1, view.W, 1}, func() { l.focused = end; l.ui.FocusWidget(l.root.ID); l.reveal(end) }))
	}
	return parts
}
func (t *TreeView) accessibilityParts() []semanticPart {
	view := t.ui.scrollViewport(t.root)
	start, end := accessibleWindow(len(t.rows), t.root.ScrollY, view.H, t.rowHeight())
	parts := make([]semanticPart, 0, end-start+2)
	page := func(index int) { t.focused = t.rows[index].id; t.ui.FocusWidget(t.root.ID); t.reveal() }
	if start > 0 {
		parts = append(parts, pagePart("previous", t.ui.Locale().Text("previous-items"), Rect{view.X, view.Y, view.W, 1}, func() { page(start - 1) }))
	}
	for index := start; index < end; index++ {
		row := t.rows[index]
		node := t.nodes[row.id]
		position := 1
		for i, id := range t.children[node.Parent] {
			if id == row.id {
				position = i + 1
				break
			}
		}
		n := AccessibilityNode{Role: AccessibilityTreeItem, Name: node.Text, Bounds: Rect{view.X, view.Y + float64(index)*t.rowHeight() - t.root.ScrollY, view.W, t.rowHeight()}, Level: row.depth + 1, PositionInSet: position, SetSize: len(t.children[node.Parent]), RowIndex: index, RowCount: len(t.rows), Disabled: node.Disabled, Selected: accessibilityBoolean(t.selected == row.id), Focused: t.ui.focused == t.root.ID && t.focused == row.id, Actions: AccessibilitySelect | AccessibilityDeselect | AccessibilityActivate | AccessibilityFocus | AccessibilityScrollIntoView}
		if t.branch(row.id) {
			n.Expanded = accessibilityBoolean(t.expanded[row.id])
			n.Actions |= AccessibilityExpand | AccessibilityCollapse
		}
		parts = append(parts, semanticPart{AccessibilityChild{Key: "node:" + row.id, Node: n}, func(r AccessibilityRequest) bool {
			if r.Action == AccessibilityDeselect {
				if t.selected == row.id {
					_ = t.Select("")
					if t.onSelect != nil {
						t.onSelect("")
					}
				}
				return true
			}
			t.focused = row.id
			t.ui.FocusWidget(t.root.ID)
			switch r.Action {
			case AccessibilitySelect, AccessibilityActivate:
				t.choose(row.id)
			case AccessibilityExpand, AccessibilityCollapse:
				t.expand(row.id, r.Action == AccessibilityExpand)
			}
			t.reveal()
			if r.Action == AccessibilityActivate && t.onActivate != nil && t.registered() {
				t.onActivate(row.id)
			}
			return true
		}})
	}
	if end < len(t.rows) {
		parts = append(parts, pagePart("next", t.ui.Locale().Text("next-items"), Rect{view.X, view.Y + view.H - 1, view.W, 1}, func() { page(end) }))
	}
	return parts
}
func (g *VirtualGrid) accessibilityParts() []semanticPart {
	if g.columns <= 0 {
		return nil
	}
	view := g.ui.scrollViewport(g.root)
	first, last := accessibleWindow((len(g.items)+g.columns-1)/g.columns, g.root.ScrollY, view.H, g.itemHeight()+g.gap)
	start, end := first*g.columns, min(len(g.items), last*g.columns)
	parts := make([]semanticPart, 0, end-start+2)
	page := func(index int) { g.focused = g.items[index].ID; g.ui.FocusWidget(g.root.ID); g.reveal(index) }
	if start > 0 {
		parts = append(parts, pagePart("previous", g.ui.Locale().Text("previous-items"), Rect{view.X, view.Y, view.W, 1}, func() { page(max(0, start-g.columns)) }))
	}
	for index := start; index < end; index++ {
		item := g.items[index]
		label := item.ID
		if g.accessibleLabel != nil {
			label = g.accessibleLabel(item, index)
		}
		n := AccessibilityNode{Role: AccessibilityCell, Name: label, Bounds: g.itemScreenBounds(index), PositionInSet: index + 1, SetSize: len(g.items), RowIndex: index / g.columns, ColumnIndex: index % g.columns, RowCount: (len(g.items) + g.columns - 1) / g.columns, ColumnCount: g.columns, Selected: accessibilityBoolean(g.selected == item.ID), Focused: g.ui.focused == g.root.ID && g.focused == item.ID, Actions: AccessibilitySelect | AccessibilityDeselect | AccessibilityActivate | AccessibilityFocus | AccessibilityScrollIntoView}
		parts = append(parts, semanticPart{AccessibilityChild{Key: "item:" + item.ID, Node: n}, func(r AccessibilityRequest) bool {
			if r.Action == AccessibilityDeselect {
				if g.selected == item.ID {
					g.Select("")
					if g.onSelect != nil {
						g.onSelect("")
					}
				}
				return true
			}
			page(index)
			if r.Action == AccessibilitySelect || r.Action == AccessibilityActivate {
				g.choose(index)
			}
			if r.Action == AccessibilityActivate && g.onActivate != nil && g.registered() {
				g.onActivate(item.ID)
			}
			return true
		}})
	}
	if end < len(g.items) {
		parts = append(parts, pagePart("next", g.ui.Locale().Text("next-items"), Rect{view.X, view.Y + view.H - 1, view.W, 1}, func() { page(end) }))
	}
	return parts
}
func (ui *UI) calendarAccessibilityParts(w *Widget) []semanticPart {
	c := w.Calendar
	start, rows := c.grid()
	parts := make([]semanticPart, 0, rows*7)
	for index := 0; index < rows*7; index++ {
		if index%7 == 0 {
			b := ui.calendarDayBounds(w, ui.worldBounds(w), index)
			b.W *= 7
			parts = append(parts, semanticPart{AccessibilityChild: AccessibilityChild{Key: fmt.Sprintf("week:%d", index/7), Node: AccessibilityNode{Role: AccessibilityRow, Bounds: b, RowIndex: index / 7, RowCount: rows, ColumnCount: 7}}})
		}

		date := start.AddDate(0, 0, index)
		if c.hidden(date) {
			continue
		}
		selected, _, _, _ := c.selected(date)
		name := date.Format("Monday, 2 January 2006")
		if c.locale != nil {
			name = c.locale.Date(date)
		}
		n := AccessibilityNode{Role: AccessibilityCell, Name: name, Bounds: ui.calendarDayBounds(w, ui.worldBounds(w), index), Disabled: c.disabled(date), Selected: accessibilityBoolean(selected), Focused: ui.focused == w.ID && c.focusedDate.Equal(date), RowIndex: index / 7, ColumnIndex: index % 7, RowCount: rows, ColumnCount: 7, Actions: AccessibilitySelect | AccessibilityActivate | AccessibilityFocus}
		if !c.Required {
			n.Actions |= AccessibilityDeselect
		}
		parts = append(parts, semanticPart{AccessibilityChild{Key: date.Format("2006-01-02"), ParentKey: fmt.Sprintf("week:%d", index/7), Node: n}, func(r AccessibilityRequest) bool {
			c.focusedDate = date
			ui.FocusWidget(w.ID)
			if r.Action == AccessibilityDeselect {
				if selected {
					ui.selectCalendarDate(w, date)
				}
				return true
			}
			if r.Action == AccessibilityActivate || r.Action == AccessibilitySelect && !selected {
				ui.selectCalendarDate(w, date)
			}
			return true
		}})
	}
	return parts
}
func (ui *UI) menuAccessibilityParts(w *Widget) []semanticPart {
	menu := ui.selectMenu
	listBox := selectListBox(w)
	var parts []semanticPart
	for depth := 0; depth <= len(menu.levels); depth++ {
		options := menu.options(w, depth)
		panel := menu.panel(depth)
		bounds := ui.menuPanelBounds(depth)
		parent := "menu:" + strconv.Itoa(depth)
		menuRole := AccessibilityMenu
		if listBox {
			menuRole = AccessibilityListBox
		}
		parts = append(parts, semanticPart{AccessibilityChild: AccessibilityChild{Key: parent, Node: AccessibilityNode{Role: menuRole, Bounds: bounds, Name: w.Text}}})
		for index, option := range options {
			role := menuRowRole(w, option, listBox) // accessibility_roles.go
			n := AccessibilityNode{Role: role, Name: option.Label, Bounds: ui.menuOptionRow(bounds, options, index, panel.scroll), Disabled: option.Disabled, Focused: menu.focusDepth == depth && panel.active == index, Selected: accessibilityBoolean(w.Kind == SelectKind && option.Value == w.Choice)}
			if optionSelectable(option) {
				n.Actions = AccessibilityActivate | AccessibilityFocus
			}
			if option.Kind == MenuCheckbox || option.Kind == MenuRadio {
				n.Checked = accessibilityBoolean(option.Checked)
			}
			if role == AccessibilityMenuItemRadio && option.Kind != MenuRadio {
				n.Checked = accessibilityBoolean(option.Value == w.Choice) // a nested select's committed choice
			}
			if len(option.Children) > 0 {
				n.Expanded = accessibilityBoolean(depth < len(menu.levels) && menu.levels[depth].trigger == index)
				n.Actions |= AccessibilityExpand | AccessibilityCollapse
			}
			key := menuAccessibilityKey(depth, index, option)
			parts = append(parts, semanticPart{AccessibilityChild{Key: key, ParentKey: parent, Node: n}, func(r AccessibilityRequest) bool {
				menu.focusDepth = depth
				menu.panel(depth).active = index
				ui.revealSelectOption()
				switch r.Action {
				case AccessibilityActivate:
					ui.chooseSelect(index)
				case AccessibilityExpand:
					ui.openSubmenu(depth, index, true)
				case AccessibilityCollapse:
					if len(menu.levels) > depth {
						menu.levels = menu.levels[:depth]
					}
				}
				return true
			}})
		}
	}
	return parts
}

func menuAccessibilityKey(depth, index int, option SelectOption) string {
	parent := "menu:" + strconv.Itoa(depth)
	if option.Value == "" {
		return parent + ":static:" + strconv.Itoa(index)
	}
	return parent + ":" + option.Value
}
