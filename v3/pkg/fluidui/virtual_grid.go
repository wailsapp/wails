package fluidui

import (
	"fmt"
	"math"
	"time"
)

// GridItem is one card in a VirtualGrid. ID must be unique and non-empty: it
// is the item's stable identity across updates, so replacing or reordering the
// collection keeps the selection and focus on the same card. Data is opaque to
// the grid; the application's Paint callback can use it to render the card.
type GridItem struct {
	ID   string
	Data any
}

// GridItemState is what a card painter is told about its card.
type GridItemState struct {
	Selected, Hovered, Focused bool
}

// VirtualGridOptions configure a responsive grid that paints only the rows in
// its viewport. Cards are equal-sized, wrap into columns as the viewport
// resizes, and are addressed by stable item ID. The application keeps the data
// and paints one card at a time, so a collection of a hundred thousand cards
// costs no more than its viewport.
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}

// VirtualGrid is a single-select, keyboard-navigable grid of uniform cards
// painted on demand. Columns reflow with the viewport. All methods belong on
// the UI goroutine.
//
// Keyboard: the arrow keys move through the grid (Left/Right by one card,
// Up/Down by one row), Home/End jump to the first and last card, Page Up/Down
// move by a viewport of rows, Enter activates and Space selects.
type VirtualGrid struct {
	accessibleLabel                   func(GridItem, int) string
	ui                                *UI
	root, content                     *Widget
	items                             []GridItem
	ids                               map[string]int
	columns                           int
	itemWidth                         float64
	baseMinWidth, baseItemHeight, gap float64
	fixedItemSize                     bool
	layoutScale                       float64
	selected, hovered, focused        string
	paint                             func(*Renderer, GridItem, int, Rect, GridItemState)
	background                        func(*Renderer, Rect)
	onSelect, onActivate, onHover     func(string)
	onKey                             func(string, Key, Modifiers) bool
	onPress                           func(string, float64, float64) bool
	empty                             string
	family                            FontFamily
	lastPress                         time.Time
	lastPressItem                     string
}

// AddVirtualGrid adds a responsive, virtualised card grid.
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error) {
	return addMounted[*VirtualGrid](ui, idNewVirtualGrid(o.ID, o))
}

// NewVirtualGrid is a responsive grid that paints only the visible cards.
// Options.ID is replaced by id. Use Into to reach its *VirtualGrid.
func NewVirtualGrid(o VirtualGridOptions) Element {
	return idNewVirtualGrid(placeholderID(), o)
}

// idNewVirtualGrid is NewVirtualGrid with the ID it is given.
func idNewVirtualGrid(id string, o VirtualGridOptions) Element {
	minWidth, itemHeight, gap := o.MinItemWidth, o.ItemHeight, o.Gap
	if minWidth == 0 {
		minWidth = 180
	}
	if itemHeight == 0 {
		itemHeight = 140
	}
	if gap == 0 {
		gap = 12
	}
	if !finite(minWidth) || minWidth < 24 || !finite(itemHeight) || itemHeight < 12 {
		return failedElement(id, fmt.Errorf("virtual grid item width must be at least 24 and height at least 12"))
	}
	if !finite(gap) || gap < 0 {
		return failedElement(id, fmt.Errorf("virtual grid gap must be finite and nonnegative"))
	}
	if o.Paint == nil {
		return failedElement(id, fmt.Errorf("virtual grid needs a card painter"))
	}
	items, ids, err := indexGridItems(o.Items)
	if err != nil {
		return failedElement(id, err)
	}
	empty := o.Empty
	if empty == "" {
		empty = "No items"
	}
	g := &VirtualGrid{accessibleLabel: o.AccessibleLabel, ui: unmounted, items: items, ids: ids, columns: 1, baseMinWidth: minWidth, baseItemHeight: itemHeight, fixedItemSize: o.FixedItemSize, gap: gap,
		paint: o.Paint, background: o.Background, onSelect: o.OnSelect, onActivate: o.OnActivate, onHover: o.OnHover,
		onKey: o.OnKey, onPress: o.OnPress, empty: empty, family: o.FontFamily}
	content := idNewCustom(id+"::items", g.paintItems)
	g.content = content.Widget
	root := idScrollArea(id, content)
	g.root = root.Widget
	g.root.StateProvider = g
	g.root.Parent = o.Parent
	if o.Bounds != (Rect{}) {
		g.root.Bounds = o.Bounds
	}
	if o.Flex != nil {
		root = root.WithFlex(*o.Flex)
	}
	if o.Label != "" {
		label := o.Label
		g.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label}
	}
	g.root.OnEvent = func(e Event) {
		if e.Type == Focus {
			if g.focused == "" && len(g.items) > 0 {
				g.focused = g.fallbackID()
				if i, ok := g.ids[g.focused]; ok {
					g.reveal(i)
				}
			}
		}
	}
	g.root.component = &componentHooks{key: g.key, pointer: g.pointer, afterLayout: func(*UI, *Widget) { g.layout() }}
	return mounted(root, g, func(ui *UI) { g.ui = ui }, func(*UI) error {
		g.layout()
		return nil
	})
}

func indexGridItems(items []GridItem) ([]GridItem, map[string]int, error) {
	ids := make(map[string]int, len(items))
	for i, item := range items {
		if item.ID == "" {
			return nil, nil, fmt.Errorf("virtual grid item %d needs a non-empty ID", i)
		}
		if _, exists := ids[item.ID]; exists {
			return nil, nil, fmt.Errorf("virtual grid item ID %q is repeated", item.ID)
		}
		ids[item.ID] = i
	}
	return append([]GridItem(nil), items...), ids, nil
}

func (g *VirtualGrid) Root() *Widget    { return g.root }
func (g *VirtualGrid) Count() int       { return len(g.items) }
func (g *VirtualGrid) Columns() int     { return g.columns }
func (g *VirtualGrid) Selected() string { return g.selected }
func (g *VirtualGrid) Hovered() string  { return g.hovered }
func (g *VirtualGrid) Focused() string  { return g.focused }

func (g *VirtualGrid) registered() bool { return g.ui.byID[g.root.ID] == g.root }

// virtualGridScrollbar reserves the same vertical scrollbar gutter as the
// virtual list, so reflow does not change when a scrollbar appears.
const virtualGridScrollbar = 10

func (g *VirtualGrid) rows() int {
	if len(g.items) == 0 || g.columns <= 0 {
		return 0
	}
	return (len(g.items) + g.columns - 1) / g.columns
}

func gridColumnCount(width, minWidth, gap float64) int {
	if width <= 0 {
		return 1
	}
	return max(1, int(math.Floor((width+gap)/(minWidth+gap))))
}

// layout reflows the columns and sizes the painted content. It also keeps the
// scroll offset clamped after a resize.
func (g *VirtualGrid) layout() {
	scale := g.itemScale()
	oldColumns := g.columns
	anchor := 0
	if g.layoutScale != 0 && g.layoutScale != scale && oldColumns > 0 {
		anchor = int(g.root.ScrollY/(g.baseItemHeight*g.layoutScale+g.gap)) * oldColumns
	}

	width, height := g.root.Bounds.W, g.root.Bounds.H
	if g.registered() {
		if view := g.ui.scrollViewport(g.root); view.W > 0 {
			width, height = view.W, view.H
		}
	}
	width = max(0, width-virtualGridScrollbar)
	g.columns = gridColumnCount(width, g.minWidth(), g.gap)
	if g.layoutScale != 0 && g.layoutScale != scale && g.columns > 0 {
		g.root.ScrollY = float64(anchor/g.columns) * (g.itemHeight() + g.gap)
	}
	g.layoutScale = scale
	if g.columns > 0 {
		g.itemWidth = max(0, (width-g.gap*float64(g.columns-1))/float64(g.columns))
	} else {
		g.itemWidth = 0
	}
	contentHeight := height
	if rows := g.rows(); rows > 0 {
		contentHeight = max(contentHeight, float64(rows)*(g.itemHeight()+g.gap)-g.gap)
	}
	g.content.Bounds.W, g.content.Bounds.H = width, contentHeight
	g.root.ContentWidth, g.root.ContentHeight = width, contentHeight
	if g.registered() {
		g.ui.clampScroll(g.root)
	}
}

// SetItems replaces the collection, keeping the selection, focus and hover when
// their IDs still exist. It does not invoke callbacks. Invalid or duplicate IDs
// leave the grid unchanged and return an error.
func (g *VirtualGrid) SetItems(items []GridItem) error {
	next, ids, err := indexGridItems(items)
	if err != nil {
		return err
	}
	keep := func(id string) string {
		if _, ok := ids[id]; ok {
			return id
		}
		return ""
	}
	g.items, g.ids = next, ids
	g.selected, g.focused, g.hovered = keep(g.selected), keep(g.focused), keep(g.hovered)
	g.layout()
	return nil
}

// Select selects a card by ID and reveals it; "" clears the selection. It does
// not invoke OnSelect.
func (g *VirtualGrid) Select(id string) {
	i, ok := g.ids[id]
	if id == "" || !ok {
		g.selected = ""
		return
	}
	g.selected, g.focused = id, id
	g.reveal(i)
}

// Reveal scrolls a card into the viewport.
func (g *VirtualGrid) Reveal(id string) {
	if i, ok := g.ids[id]; ok {
		g.reveal(i)
	}
}

func (g *VirtualGrid) reveal(index int) {
	if index < 0 || index >= len(g.items) || !g.registered() || g.columns <= 0 || g.itemWidth <= 0 {
		return
	}
	view := g.ui.scrollViewport(g.root)
	row := index / g.columns
	rowHeight := g.itemHeight() + g.gap
	top := float64(row) * rowHeight
	offset := g.root.ScrollY
	if top < offset || top+g.itemHeight() > offset+view.H {
		// a card out of view comes to the middle, where its neighbours show too
		offset = top - (view.H-g.itemHeight())/2
	}
	_ = g.ui.ScrollTo(g.root.ID, 0, max(0, offset))
}

// ItemBounds is the viewport rectangle of a card (empty for a card outside it).
func (g *VirtualGrid) ItemBounds(id string) Rect {
	i, ok := g.ids[id]
	if !ok || g.columns <= 0 || g.itemWidth <= 0 {
		return Rect{}
	}
	b := g.itemScreenBounds(i)
	view := g.ui.scrollViewport(g.root)
	if b.X+b.W <= view.X || b.X >= view.X+view.W || b.Y+b.H <= view.Y || b.Y >= view.Y+view.H {
		return Rect{}
	}
	return b
}

func (g *VirtualGrid) itemScreenBounds(index int) Rect {
	view := g.ui.scrollViewport(g.root)
	row, col := index/g.columns, index%g.columns
	rowHeight := g.itemHeight() + g.gap
	return Rect{
		X: view.X + float64(col)*(g.itemWidth+g.gap),
		Y: view.Y + float64(row)*rowHeight - g.root.ScrollY,
		W: g.itemWidth,
		H: g.itemHeight(),
	}
}

// IDAt is the card under a point in window coordinates ("" for none).
func (g *VirtualGrid) IDAt(x, y float64) string { return g.itemAt(x, y) }

func (g *VirtualGrid) itemAt(x, y float64) string {
	if !g.registered() || g.columns <= 0 || g.itemWidth <= 0 {
		return ""
	}
	screenX, screenY := x, y
	x, y = g.ui.inputPoint(g.root, x, y)
	view := g.ui.scrollViewport(g.root)
	if !view.Contains(x, y) || g.ui.hit(screenX, screenY) != g.root {
		return ""
	}
	for _, horizontal := range []bool{false, true} {
		if bar, _, visible := g.ui.scrollBar(g.root, horizontal); visible && bar.Contains(x, y) {
			return ""
		}
	}
	rowHeight := g.itemHeight() + g.gap
	row := int(math.Floor((y - view.Y + g.root.ScrollY) / rowHeight))
	col := int(math.Floor((x - view.X) / (g.itemWidth + g.gap)))
	if row < 0 || col < 0 || col >= g.columns {
		return ""
	}
	index := row*g.columns + col
	if index < 0 || index >= len(g.items) {
		return ""
	}
	b := g.itemScreenBounds(index)
	if !b.Contains(x, y) {
		return "" // the gap between cards
	}
	return g.items[index].ID
}

func (g *VirtualGrid) paintItems(r *Renderer, bounds Rect) {
	view := g.ui.scrollViewport(g.root)
	if g.background != nil {
		g.background(r, view)
	}
	if len(g.items) == 0 {
		g.paintEmpty(r, view)
		return
	}
	rowHeight := g.itemHeight() + g.gap
	start := max(0, int(math.Floor(g.root.ScrollY/rowHeight)))
	end := min(g.rows(), int(math.Ceil((g.root.ScrollY+g.root.Bounds.H)/rowHeight)))
	focused := g.ui.focused == g.root.ID && g.ui.focusVisible
	draw := func() {
		for row := start; row < end; row++ {
			for col := 0; col < g.columns; col++ {
				index := row*g.columns + col
				if index >= len(g.items) {
					break
				}
				item := g.items[index]
				b := Rect{
					X: bounds.X + float64(col)*(g.itemWidth+g.gap),
					Y: bounds.Y + float64(row)*rowHeight,
					W: g.itemWidth,
					H: g.itemHeight(),
				}
				s := GridItemState{Selected: item.ID == g.selected, Hovered: item.ID == g.hovered, Focused: focused && item.ID == g.focused}
				r.clip(b, 0, func() { g.paint(r, item, index, b, s) })
				if s.Focused {
					r.Border(b.Inset(1), r.Theme.Corner(RadiusSM), 2, r.Theme.Ring)
				}
			}
		}
	}
	if g.family != "" {
		r.WithFontFamily(g.family, draw)
	} else {
		draw()
	}
}

func (g *VirtualGrid) paintEmpty(r *Renderer, view Rect) {
	if g.empty == "" || view.W <= 0 || view.H <= 0 {
		return
	}
	width, height := r.Measure(g.empty, 13, 400)
	r.Text(Rect{X: view.X + max(0, (view.W-width)/2), Y: view.Y + max(0, (view.H-height)/2), W: width, H: height},
		g.empty, 13, 400, r.Theme.MutedForeground, false)
}

func (g *VirtualGrid) setHover(id string) {
	if id == g.hovered {
		return
	}
	g.hovered = id
	if g.onHover != nil {
		g.ui.scrollHeard = true
		g.onHover(id)
	}
}

func (g *VirtualGrid) fallbackID() string {
	if _, ok := g.ids[g.selected]; ok {
		return g.selected
	}
	if _, ok := g.ids[g.focused]; ok {
		return g.focused
	}
	if len(g.items) > 0 {
		return g.items[0].ID
	}
	return ""
}

// currentID is the card keyboard navigation starts from; unlike fallbackID it
// stays empty until something is selected or focused, so the first arrow lands
// on the first card instead of skipping a row.
func (g *VirtualGrid) currentID() string {
	if _, ok := g.ids[g.selected]; ok {
		return g.selected
	}
	if _, ok := g.ids[g.focused]; ok {
		return g.focused
	}
	return ""
}

func (g *VirtualGrid) choose(index int) {
	if index < 0 || index >= len(g.items) {
		return
	}
	id := g.items[index].ID
	changed := g.selected != id
	g.selected, g.focused = id, id
	g.reveal(index)
	if changed && g.onSelect != nil && g.registered() {
		g.onSelect(id)
	}
}

func (g *VirtualGrid) pointer(_ *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	ui := g.ui
	if ui.selectMenu != nil || ui.scrollDrag != nil || ui.drag != nil {
		return false
	}
	id := g.itemAt(x, y)
	switch phase {
	case pointerMove:
		g.setHover(id)
		return false
	case pointerDown:
		if id == "" {
			return false
		}
		index, ok := g.ids[id]
		if !ok {
			return false
		}
		ui.setFocus(g.root, false)
		if ui.focused != g.root.ID {
			return true
		}
		ui.captured = ""
		if g.onPress != nil {
			b := g.itemScreenBounds(index)
			if g.onPress(id, x-b.X, y-b.Y) {
				return true
			}
		}
		now := time.Now()
		double := g.lastPressItem == id && now.Sub(g.lastPress) < 400*time.Millisecond
		g.lastPress, g.lastPressItem = now, id
		g.choose(index)
		if double && g.onActivate != nil && g.registered() {
			g.ui.invokeAccessibilityPart(g.root, "item:"+id, func() bool { g.onActivate(id); return true })
		}
		return true
	}
	return false
}

func (g *VirtualGrid) key(_ *UI, _ *Widget, key Key, mods Modifiers) bool {
	ui := g.ui
	if !g.registered() || ui.focused != g.root.ID || !ui.available(g.root) || ui.selectMenu != nil || key == KeyTab {
		return false
	}
	current := g.currentID()
	if g.onKey != nil && g.onKey(current, key, mods) {
		ui.focusVisible = true
		return true
	}
	if mods.Control || mods.Meta || mods.Alt || len(g.items) == 0 {
		return false
	}
	index, ok := g.ids[current]
	ui.focusVisible = true
	if !ok {
		if key == KeyEnd {
			g.choose(len(g.items) - 1)
		} else if key != KeyEnter {
			g.choose(0)
		}
		return true
	}
	if g.selected == "" && key != KeyEnter && key != KeySpace {
		// Nothing is selected yet: the first navigation key lands on the
		// focused card rather than skipping a row from it.
		if key == KeyEnd {
			g.choose(len(g.items) - 1)
		} else {
			g.choose(index)
		}
		return true
	}
	pageRows := max(1, int(g.root.Bounds.H/(g.itemHeight()+g.gap)))
	switch key {
	case KeyRight:
		g.choose(min(len(g.items)-1, index+1))
	case KeyLeft:
		g.choose(max(0, index-1))
	case KeyDown:
		if next := index + g.columns; next < len(g.items) {
			g.choose(next)
		}
	case KeyUp:
		if index-g.columns >= 0 {
			g.choose(index - g.columns)
		}
	case KeyHome:
		g.choose(0)
	case KeyEnd:
		g.choose(len(g.items) - 1)
	case KeyPageDown:
		g.choose(min(len(g.items)-1, index+pageRows*g.columns))
	case KeyPageUp:
		g.choose(max(0, index-pageRows*g.columns))
	case KeyEnter:
		if g.onActivate != nil {
			g.ui.invokeAccessibilityPart(g.root, "item:"+current, func() bool { g.onActivate(current); return true })
		}
	case KeySpace:
		g.choose(index)
	default:
		return false
	}
	return true
}

func (g *VirtualGrid) itemScale() float64 {
	if g.fixedItemSize {
		return 1
	}
	return g.ui.TextScale()
}
func (g *VirtualGrid) itemHeight() float64 { return g.baseItemHeight * g.itemScale() }
func (g *VirtualGrid) minWidth() float64   { return g.baseMinWidth * g.itemScale() }
