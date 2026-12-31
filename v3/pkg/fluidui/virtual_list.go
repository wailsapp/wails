package fluidui

import (
	"fmt"
	"math"
	"time"
)

// VirtualRowState is what a row painter is told about its row.
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}

// VirtualListOptions configure a list that paints only its visible rows. The
// rows are addressed by index; the application keeps the data and the painter
// draws one row at a time, so a list of a hundred thousand rows costs no more
// than its viewport.
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}

// VirtualList is a single-select, keyboard-navigable list of uniform rows
// painted on demand. All methods belong on the UI goroutine.
type VirtualList struct {
	accessibleLabel               func(int) string
	ui                            *UI
	root, content                 *Widget
	count                         int
	baseRowHeight                 float64
	fixedRowHeight                bool
	layoutScale                   float64
	selected, hovered, focused    int
	paint                         func(*Renderer, int, Rect, VirtualRowState)
	background                    func(*Renderer, Rect)
	onSelect, onActivate, onHover func(int)
	onKey                         func(int, Key, Modifiers) bool
	onPress                       func(int, float64, float64) bool
	family                        FontFamily
	lastPress                     time.Time
	lastPressRow                  int
}

func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error) {
	return addMounted[*VirtualList](ui, idNewVirtualList(o.ID, o))
}

// NewVirtualList paints only the visible rows of a long list. Options.ID is
// replaced by id. Use Into to reach its *VirtualList.
func NewVirtualList(o VirtualListOptions) Element {
	return idNewVirtualList(placeholderID(), o)
}

// idNewVirtualList is NewVirtualList with the ID it is given.
func idNewVirtualList(id string, o VirtualListOptions) Element {
	height := o.RowHeight
	if height == 0 {
		height = 22
	}
	if !finite(height) || height < 12 {
		return failedElement(id, fmt.Errorf("virtual list row height must be finite and at least 12"))
	}
	if o.Paint == nil || o.Count < 0 {
		return failedElement(id, fmt.Errorf("virtual list needs a row painter and a nonnegative count"))
	}
	l := &VirtualList{accessibleLabel: o.AccessibleLabel, ui: unmounted, count: o.Count, baseRowHeight: height, fixedRowHeight: o.FixedRowHeight, selected: -1, hovered: -1, focused: -1, lastPressRow: -1,
		paint: o.Paint, background: o.Background, onSelect: o.OnSelect, onActivate: o.OnActivate, onHover: o.OnHover, onKey: o.OnKey, onPress: o.OnPress, family: o.FontFamily}
	content := idNewCustom(id+"::rows", l.paintRows)
	l.content = content.Widget
	root := idScrollArea(id, content)
	l.root = root.Widget
	l.root.StateProvider = l
	l.root.Parent = o.Parent
	if o.Bounds != (Rect{}) {
		l.root.Bounds = o.Bounds
	}
	if o.Flex != nil {
		root = root.WithFlex(*o.Flex)
	}
	l.root.component = &componentHooks{key: l.key, pointer: l.pointer, afterLayout: func(*UI, *Widget) { l.layout() }}
	l.root.OnEvent = func(e Event) {
		if e.Type == Focus {
			if l.focused < 0 && l.count > 0 {
				l.focused = max(0, l.selected)
			}
			l.reveal(l.focused)
		}
	}
	return mounted(root, l, func(ui *UI) {
		l.ui = ui
		l.layoutScale = l.rowScale()
		l.resize()
	}, nil)
}

func (l *VirtualList) Root() *Widget { return l.root }
func (l *VirtualList) Count() int    { return l.count }
func (l *VirtualList) Selected() int { return l.selected }
func (l *VirtualList) Hovered() int  { return l.hovered }
func (l *VirtualList) Focused() int  { return l.focused }

func (l *VirtualList) registered() bool { return l.ui.byID[l.root.ID] == l.root }

func (l *VirtualList) resize() {
	l.content.Bounds.H = float64(l.count) * l.rowHeight()
	l.root.ContentHeight = l.content.Bounds.H
}

func (l *VirtualList) layout() {
	scale := l.rowScale()
	if l.layoutScale != 0 && l.layoutScale != scale {
		l.root.ScrollY *= scale / l.layoutScale
	}
	l.layoutScale = scale
	l.resize()

	l.content.Bounds.W = max(0, l.ui.scrollViewport(l.root).W-10)
	if l.registered() {
		l.ui.clampScroll(l.root)
	}
}

// SetCount changes the number of rows, keeping the selection when it still
// exists. It does not invoke callbacks.
func (l *VirtualList) SetCount(count int) {
	if count < 0 {
		count = 0
	}
	l.count = count
	clamp := func(v *int) {
		if *v >= count {
			*v = -1
		}
	}
	clamp(&l.selected)
	clamp(&l.focused)
	clamp(&l.hovered)
	l.resize()
	l.layout()
}

// Select selects and reveals a row (-1 clears) without invoking OnSelect.
func (l *VirtualList) Select(index int) {
	if index < 0 || index >= l.count {
		l.selected = -1
		return
	}
	l.selected, l.focused = index, index
	l.reveal(index)
}

// Reveal scrolls a row into the viewport.
func (l *VirtualList) Reveal(index int) { l.reveal(index) }

func (l *VirtualList) reveal(index int) {
	if index < 0 || index >= l.count || !l.registered() {
		return
	}
	top, height := float64(index)*l.rowHeight(), l.ui.scrollViewport(l.root).H
	offset := l.root.ScrollY
	if top < offset || top+l.rowHeight() > offset+height {
		// a row out of view comes to the middle, where its neighbours show too
		offset = top - (height-l.rowHeight())/2
	}
	_ = l.ui.ScrollTo(l.root.ID, 0, max(0, offset))
}

// RowBounds is the viewport rectangle of a row (empty for a row outside it).
func (l *VirtualList) RowBounds(index int) Rect {
	if index < 0 || index >= l.count {
		return Rect{}
	}
	view := l.ui.scrollViewport(l.root)
	b := Rect{view.X, view.Y + float64(index)*l.rowHeight() - l.root.ScrollY, max(0, view.W-10), l.rowHeight()}
	if b.Y+b.H < view.Y || b.Y > view.Y+view.H {
		return Rect{}
	}
	return b
}

// RowAt is the row under a point in window coordinates, -1 for none.
func (l *VirtualList) RowAt(x, y float64) int { return l.rowAt(x, y) }

func (l *VirtualList) rowAt(x, y float64) int {
	if !l.registered() {
		return -1
	}
	screenX, screenY := x, y
	x, y = l.ui.inputPoint(l.root, x, y)
	view := l.ui.scrollViewport(l.root)
	if !view.Contains(x, y) || l.ui.hit(screenX, screenY) != l.root {
		return -1
	}
	for _, horizontal := range []bool{false, true} {
		if bar, _, visible := l.ui.scrollBar(l.root, horizontal); visible && bar.Contains(x, y) {
			return -1
		}
	}
	index := int(math.Floor((y - view.Y + l.root.ScrollY) / l.rowHeight()))
	if index < 0 || index >= l.count {
		return -1
	}
	return index
}

func (l *VirtualList) paintRows(r *Renderer, bounds Rect) {
	view := l.ui.scrollViewport(l.root)
	if l.background != nil {
		l.background(r, view)
	}
	start := max(0, int(math.Floor(l.root.ScrollY/l.rowHeight())))
	end := min(l.count, int(math.Ceil((l.root.ScrollY+l.root.Bounds.H)/l.rowHeight())))
	focused := l.ui.focused == l.root.ID && l.ui.focusVisible
	draw := func() {
		for i := start; i < end; i++ {
			b := Rect{bounds.X, bounds.Y + float64(i)*l.rowHeight(), bounds.W, l.rowHeight()}
			s := VirtualRowState{Selected: i == l.selected, Hovered: i == l.hovered, Focused: focused && i == l.focused}
			r.clip(b, 0, func() { l.paint(r, i, b, s) })
			if s.Focused {
				r.Border(b.Inset(1), r.Theme.Corner(RadiusSM), 1, r.Theme.Ring)
			}
		}
	}
	if l.family != "" {
		r.WithFontFamily(l.family, draw)
	} else {
		draw()
	}
}

func (l *VirtualList) setHover(index int) {
	if index == l.hovered {
		return
	}
	l.hovered = index
	if l.onHover != nil {
		l.ui.scrollHeard = true
		l.onHover(index)
	}
}

func (l *VirtualList) choose(index int) {
	if index < 0 || index >= l.count {
		return
	}
	changed := l.selected != index
	l.selected, l.focused = index, index
	l.reveal(index)
	if changed && l.onSelect != nil && l.registered() {
		l.onSelect(index)
	}
}

func (l *VirtualList) pointer(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	ui := l.ui
	if ui.selectMenu != nil || ui.scrollDrag != nil || ui.drag != nil {
		return false
	}
	index := l.rowAt(x, y)
	switch phase {
	case pointerMove:
		l.setHover(index)
		return false
	case pointerDown:
		if index < 0 {
			return false
		}
		ui.setFocus(l.root, false)
		if ui.focused != l.root.ID {
			return true
		}
		ui.captured = ""
		if l.onPress != nil && l.onPress(index, x, y) {
			return true
		}
		now := time.Now()
		double := l.lastPressRow == index && now.Sub(l.lastPress) < 400*time.Millisecond
		l.lastPress, l.lastPressRow = now, index
		l.choose(index)
		if double && l.onActivate != nil && l.registered() {
			l.ui.invokeAccessibilityPart(l.root, fmt.Sprintf("row:%d", index), func() bool { l.onActivate(index); return true })
		}
		return true
	}
	return false
}

func (l *VirtualList) key(_ *UI, _ *Widget, key Key, mods Modifiers) bool {
	ui := l.ui
	if !l.registered() || ui.focused != l.root.ID || !ui.available(l.root) || ui.selectMenu != nil || key == KeyTab {
		return false
	}
	if l.onKey != nil && l.onKey(l.focused, key, mods) {
		ui.focusVisible = true
		return true
	}
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	index := l.focused
	page := max(1, int(l.root.Bounds.H/l.rowHeight()))
	ui.focusVisible = true
	switch key {
	case KeyDown, KeyUp:
		if l.selected < 0 {
			// nothing selected yet: the first arrow lands on the focused row
			l.choose(max(0, index))
			return true
		}
		if key == KeyDown {
			l.choose(min(l.count-1, index+1))
		} else {
			l.choose(max(0, index-1))
		}
	case KeyHome:
		l.choose(0)
	case KeyEnd:
		l.choose(l.count - 1)
	case KeyPageDown:
		l.choose(min(l.count-1, index+page))
	case KeyPageUp:
		l.choose(max(0, index-page))
	case KeyEnter:
		if index >= 0 && l.onActivate != nil {
			l.ui.invokeAccessibilityPart(l.root, fmt.Sprintf("row:%d", index), func() bool { l.onActivate(index); return true })
		}
	case KeySpace:
		l.choose(index)
	default:
		return false
	}
	return true
}

func (l *VirtualList) rowScale() float64 {
	if l.fixedRowHeight {
		return 1
	}
	return l.ui.TextScale()
}
func (l *VirtualList) rowHeight() float64 { return l.baseRowHeight * l.rowScale() }
