package fluidui

import (
	"time"
	"unicode"
)

func (t *TreeView) interactive() bool {
	return t.registered() && t.ui.focused == t.root.ID && t.ui.available(t.root) && t.ui.selectMenu == nil
}

func (t *TreeView) choose(id string) {
	if node, ok := t.nodes[id]; !ok || node.Disabled {
		return
	}
	changed := t.selected != id
	t.focused, t.selected = id, id
	revision := t.revision
	t.reveal()
	if changed && t.registered() && t.revision == revision && t.selected == id && t.onSelect != nil {
		t.onSelect(id)
	}
	if changed && t.registered() && t.revision == revision && t.selected == id {
		t.ui.emit(t.root, Change, id)
	}
}

func (t *TreeView) expand(id string, expanded bool) {
	if err := t.SetExpanded(id, expanded); err == nil && t.registered() && t.expanded[id] == expanded && t.onExpand != nil {
		t.onExpand(TreeExpansion{id, expanded})
	}
}

func (t *TreeView) move(index, step int) {
	for index >= 0 && index < len(t.rows) {
		id := t.rows[index].id
		if !t.nodes[id].Disabled {
			t.choose(id)
			return
		}
		index += step
	}
}

func (t *TreeView) key(_ *UI, _ *Widget, key Key, mods Modifiers) bool {
	if !t.interactive() || mods.Control || mods.Meta || mods.Alt || key == KeyTab || key == KeyEscape {
		return false
	}
	index, ok := t.positions[t.focused]
	if !ok {
		return false
	}
	id := t.focused
	t.ui.focusVisible = true
	switch key {
	case KeyDown:
		t.move(index+1, 1)
	case KeyUp:
		t.move(index-1, -1)
	case KeyHome:
		t.move(0, 1)
	case KeyEnd:
		t.move(len(t.rows)-1, -1)
	case KeyPageDown:
		t.move(min(len(t.rows)-1, index+max(1, int(t.root.Bounds.H/t.rowHeight()))), 1)
	case KeyPageUp:
		t.move(max(0, index-max(1, int(t.root.Bounds.H/t.rowHeight()))), -1)
	case KeyRight:
		if t.branch(id) {
			if !t.expanded[id] {
				t.expand(id, true)
			} else {
				for _, child := range t.children[id] {
					if !t.nodes[child].Disabled {
						t.choose(child)
						break
					}
				}
			}
		}
	case KeyLeft:
		if t.expanded[id] {
			t.expand(id, false)
		} else {
			t.choose(t.nodes[id].Parent)
		}
	case KeyEnter:
		if t.branch(id) {
			t.expand(id, !t.expanded[id])
		} else if t.onActivate != nil {
			t.ui.invokeAccessibilityPart(t.root, "node:"+id, func() bool { t.onActivate(id); return true })
		}
	case KeySpace:
		t.choose(id)
	default:
		return false
	}
	return true
}

func (t *TreeView) text(_ *UI, _ *Widget, text string, mods Modifiers) {
	if !t.interactive() || mods.Control || mods.Meta || mods.Alt {
		return
	}
	for _, char := range text {
		if !t.interactive() {
			return
		}
		if unicode.IsControl(char) {
			continue
		}
		options := make([]SelectOption, len(t.rows))
		for i, row := range t.rows {
			node := t.nodes[row.id]
			options[i] = SelectOption{Value: row.id, Label: node.Text, Disabled: node.Disabled}
		}
		if index := t.search.match(options, t.positions[t.focused], string(char), time.Now()); index >= 0 {
			t.choose(t.rows[index].id)
		}
	}
}

// hover keeps the widget's tooltip on the row under the pointer.
func (t *TreeView) hover(_ *UI, _ *Widget, x, y float64) {
	if t.rowTooltip == nil {
		return
	}
	id, _ := t.RowAt(x, y)
	if id == t.hovered {
		return
	}
	t.hovered = id
	t.root.Tooltip = ""
	if id != "" {
		t.ui.scrollHeard = true
		t.root.Tooltip = t.rowTooltip(id)
	}
	if t.ui.tooltip.owner == t.root.ID {
		t.ui.closeTooltip()
	}
}

func (t *TreeView) pointer(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	if phase != pointerDown || t.ui.selectMenu != nil || t.ui.scrollDrag != nil {
		return false
	}
	screenX, screenY := x, y
	x, y = t.ui.inputPoint(t.root, x, y)
	view := t.ui.scrollViewport(t.root)
	if !view.Contains(x, y) || t.ui.hit(screenX, screenY) != t.root {
		return false
	}
	for _, horizontal := range []bool{false, true} {
		if bar, _, visible := t.ui.scrollBar(t.root, horizontal); visible && bar.Contains(x, y) {
			return false
		}
	}
	index := int((y - view.Y + t.root.ScrollY) / t.rowHeight())
	if index < 0 || index >= len(t.rows) {
		return false
	}
	row := t.rows[index]
	if t.nodes[row.id].Disabled {
		return true
	}
	revision := t.revision
	t.ui.setFocus(t.root, false)
	if !t.interactive() || t.revision != revision {
		return true
	}
	t.ui.captured = ""
	if t.branch(row.id) && x < view.X+float64(row.depth)*t.indent+28 {
		t.focused = row.id
		t.expand(row.id, !t.expanded[row.id])
		return true
	}
	if t.manualPress {
		t.focused = row.id
		return false // the press goes on to Widget.OnPointer, and can start a drag
	}
	t.choose(row.id)
	return true
}
