package fluidui

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// rowOverscan is how many rows are mounted beyond each end of the viewport, so a
	// scroll shows rows that are already there.
	rowOverscan = 4
	// rowHeightFloor is the height of a row that measures as nothing.
	rowHeightFloor = 20
	// rowInset keeps a row's backing clear of the edges of a list.
	rowInset = 1
)

// ListElement is a list or table from List or TableOf: an Element, with what only
// a list of T can take. Go has no generic methods, so Key and Select cannot be on
// Element itself. Call them first: any Element modifier gives a plain Element.
//
//	fluidui.List(notes, row).Key(noteID).Select(current).Width(fluidui.Px(260))
//
// Where a plain Element is needed with no modifier, use its Element field.
type ListElement[T any] struct {
	Element
	list *typedList[T]
}

// Key says what identifies a row, so that an update follows rows rather than
// positions: a row that moves keeps its focus, its state and the widgets showing
// it. Without Key a row is its position, and Select cannot be used. Keys must be
// unique and not empty, and must not change as a record is edited.
func (l ListElement[T]) Key(key func(T) string) ListElement[T] {
	l.list.key = key
	return l
}

// Select keeps the chosen row's whole value in r. Choosing a row by pointer or
// keyboard writes its value to r, and setting r chooses the row with that key and
// brings it into view. The value in r is a copy, which is what makes it a draft a
// form can edit: a change to the rows leaves it alone, unless its row is removed,
// when r becomes T's zero value. A value whose key no row has chooses nothing,
// which is how to start a new record that is not in the rows yet.
//
// Select needs Key. To hold only a key, Mapped presents a Ref[string] as a Ref[T].
func (l ListElement[T]) Select(r Ref[T]) ListElement[T] {
	l.list.selected = r
	return l
}

// Choosable says which rows can be chosen, such as a table's rows and not the
// headings of the groups among them. The arrow keys, Page Up and Down, Home, End
// and typing pass over a row it reports false for, a press on one chooses nothing,
// and it is not announced as a row that can be selected. Without it every row can be.
func (l ListElement[T]) Choosable(choosable func(T) bool) ListElement[T] {
	l.list.choosable = choosable
	return l
}

// OnRow runs action with a row when it is chosen by pointer or keyboard. It runs on
// the window's action queue, off the UI thread, with the row as it was when chosen.
func (l ListElement[T]) OnRow(action func(T) error) ListElement[T] {
	l.list.onRow = action
	return l
}

// RowPadding sets the room between the edges of each row and what its row function
// built, in place of a List's 4 above and below and 10 at the sides. Rows that keep
// their own padding and dividers, as a table's do, take none, so that they line up
// with a heading outside the list and are as far apart as they are tall.
func (l ListElement[T]) RowPadding(padding Edges) ListElement[T] {
	if pool := l.list.pool; pool != nil {
		pool.options.padding = padding
		for _, slot := range pool.slots {
			slot.root.Flex.Padding = padding
		}
	}
	return l
}

// FitColumns sizes a table's columns by their content, as an HTML table does,
// instead of sharing its width evenly: sizing says how each column, in order,
// takes its width (see Columns and ColumnSizing). A value that does not fit ends
// in "…", unless its column wraps (Words, Yield or BreakAfterComma). Columns with
// a Fold leave a table too narrow for them, and its heading counts them, "+2",
// while a menu on each row shows their values. A List ignores it.
func (l ListElement[T]) FitColumns(sizing ...ColumnSizing) ListElement[T] {
	if l.list.fit != nil {
		l.list.fit(l.Element, sizing)
	}
	return l
}

// List shows a slice as a scrolling column of rows, one Element per row:
//
//	fluidui.List(notes, func(n Note) fluidui.Element {
//		return fluidui.FlexRow(fluidui.Text(n.Title).Grow(1), fluidui.Button("Delete").Do(remove(n)))
//	})
//
// Rows are real widgets, however long the slice: only those in view exist, in slots
// that are reused as it scrolls, so setting a slice of ten thousand costs what the
// visible rows cost. row runs on the UI thread for each row that comes into view or
// changes, and should build from its argument alone. IDs in a row need only be
// unique within the row. Rows are all one height, that of the tallest yet shown at
// the list's width: a list measures its rows again when its width changes.
// The events of a
// control in a row carry an ID made from the slot and the row's own ID, so act on
// the value row was given rather than on Event.ID.
//
// The list fills its parent unless given a height. Inside something that scrolls there
// is no height to fill, so it is as tall as its rows, up to the height of the window,
// and scrolls the rest itself. It takes focus one row at a time: up, down,
// page up, page down, home and end move through the rows, enter or space chooses
// one, and typing finds one by its String method, or else by the first string field
// of T that is not its key. Tab moves through the controls of the focused row.
//
// Use it inside a tree with AddTree. There is no UI.AddList, because a method cannot
// be generic.
func List[T any](rows Ref[[]T], row func(T) Element) ListElement[T] {
	return idList[T](placeholderID(), rows, row)
}

// idList is List with the ID it is given.
func idList[T any](id string, rows Ref[[]T], row func(T) Element) ListElement[T] {
	list := &typedList[T]{rows: rows, row: row}
	if rows == nil || row == nil || id == "" {
		return ListElement[T]{failedElement(id, errors.New("a list needs an ID, a Ref and a row function")), list}
	}
	list.pool = newRowPool(id, list, rowPoolOptions{part: PartTreeRow, role: AccessibilityList, rowRole: AccessibilityListItem, padding: Edges{Top: 4, Right: 10, Bottom: 4, Left: 10}})
	return ListElement[T]{list.pool.element(list.connect), list}
}

// typedList is the rows of a List or TableOf, on the UI thread.
type typedList[T any] struct {
	rows     Ref[[]T]
	row      func(T) Element
	key      func(T) string
	selected Ref[T]
	onRow    func(T) error
	// choosable, if set, says which rows can be chosen: see Choosable.
	choosable func(T) bool
	pool      *rowPool
	values    []T
	keys      []string
	arrange   func([]T) []T                 // a table's order, if it has one
	fit       func(Element, []ColumnSizing) // a table's FitColumns, if it has one
	label     func(T) string
	source    []T // the values before arrange
}

func (l *typedList[T]) connect(view *UI, id string) error {
	if l.selected != nil && l.key == nil {
		return errors.New("Select needs Key: a position does not identify a row")
	}
	if _, err := Bind(view, id, l.rows, Target[[]T]{Name: "rows", OneWay: true, Apply: func(_ *UI, _ *Widget, rows []T) error {
		l.apply(rows)
		return nil
	}}); err != nil {
		return err
	}
	if l.selected == nil {
		return nil
	}
	_, err := Bind(view, id, l.selected, Target[T]{Name: "selection", OneWay: true, Apply: func(_ *UI, _ *Widget, value T) error {
		l.pool.showSelection(l.key(value))
		return nil
	}})
	return err
}

func (l *typedList[T]) apply(rows []T) { l.update(rows, true) }

// update shows rows. Anchored keeps the row at the top of the view there.
func (l *typedList[T]) update(rows []T, anchored bool) {
	before := l.pool.beforeChange()
	before.anchored = before.anchored && anchored
	l.source = rows
	l.values = rows
	if l.arrange != nil {
		l.values = l.arrange(rows)
	}
	l.keys = l.keys[:0]
	if l.key != nil {
		for i := range l.values {
			l.keys = append(l.keys, l.key(l.values[i]))
		}
	}
	l.pool.afterChange(before)
}

// rearrange applies a changed order to the rows already held, leaving the view
// where it is.
func (l *typedList[T]) rearrange() {
	if l.pool.view != nil {
		l.update(l.source, false)
	}
}

func (l *typedList[T]) rowCount() int { return len(l.values) }

func (l *typedList[T]) keyed() bool { return l.key != nil }

func (l *typedList[T]) rowKey(i int) string {
	if l.key != nil {
		return l.keys[i]
	}
	return strconv.Itoa(i)
}

func (l *typedList[T]) rowValue(i int) any { return l.values[i] }

func (l *typedList[T]) rowElement(i int) Element { return l.row(l.values[i]) }

func (l *typedList[T]) findRow(key string) int {
	if l.key == nil {
		if i, err := strconv.Atoi(key); err == nil && i >= 0 && i < len(l.values) {
			return i
		}
		return -1
	}
	for i := range l.keys {
		if l.keys[i] == key {
			return i
		}
	}
	return -1
}

func (l *typedList[T]) choose(i int, cause uint64) {
	if l.selected != nil {
		setFrom(l.selected, l.values[i], cause)
	}
	if l.onRow != nil {
		value, run := l.values[i], l.onRow
		l.pool.view.Enqueue(Action{Run: func() error { return run(value) }})
	}
}

func (l *typedList[T]) clearChoice() {
	if l.selected != nil {
		var zero T
		l.selected.Set(zero)
	}
}

func (l *typedList[T]) selectable() bool { return l.selected != nil || l.onRow != nil }

func (l *typedList[T]) rowChoosable(i int) bool {
	return l.choosable == nil || l.choosable(l.values[i])
}

func (l *typedList[T]) rowLabel(i int) string {
	value := l.values[i]
	if l.label != nil {
		return l.label(value)
	}
	if text, ok := any(value).(fmt.Stringer); ok {
		return text.String()
	}
	key := ""
	if l.key != nil {
		key = l.keys[i]
	}
	return firstText(reflect.ValueOf(value), key)
}

// firstText finds the text that names a value: itself, or its first string field
// that is not its key.
func firstText(value reflect.Value, key string) string {
	if value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.String:
		return value.String()
	case reflect.Struct:
		for i := range value.NumField() {
			if field := value.Field(i); field.Kind() == reflect.String && value.Type().Field(i).IsExported() && field.String() != key {
				return field.String()
			}
		}
	}
	return ""
}

// rowSource is what the row pool asks of a typed list.
type rowSource interface {
	keyed() bool
	selectable() bool
	rowCount() int
	rowKey(i int) string
	rowValue(i int) any
	rowElement(i int) Element
	rowLabel(i int) string
	// rowChoosable reports whether row i can be chosen and moved to (Choosable).
	rowChoosable(i int) bool
	findRow(key string) int
	choose(i int, cause uint64)
	clearChoice()
}

type rowPoolOptions struct {
	part          PartKind
	role, rowRole AccessibilityRole
	padding       Edges
	separator     bool
}

// rowPool shows the rows in view in a set of reused slots. It knows rows by index
// and key, not by type, so a List and a TableOf are one pool.
type rowPool struct {
	options       rowPoolOptions
	view          *UI
	id            string
	source        rowSource
	root, content *Widget
	outer         *Widget // what is sized in the page: the root, or a table around it
	slots         []*rowSlot
	rowHeight     float64
	measuredWidth float64 // the list's width when rowHeight was measured
	laidOut       bool
	sized         bool // given a height of its own
	scale         float64
	metrics       Metrics
	first, last   int  // the rows the slots were last matched to
	stale         bool // the rows changed since then
	arranging     bool // moving the scroll offset here, not following it
	relayout      bool // rows changed with no layout to follow
	selected      string
	// selectionKnown means something is selected, and selectedShown that a row has
	// its key.
	selectionKnown, selectedShown bool
	active                        string // the row a Tab into the list lands on
	search                        typeaheadSearch
	byKey                         map[string]*rowSlot
	wanted                        []int
	mounts                        []rowMount
	rebuilt                       []*rowSlot // what to measure
}

// rowSlot is a row-sized widget that shows one row, and is reused for another.
type rowSlot struct {
	root *Widget
	// index is the row shown, or -1. key and value are what it was built from.
	index int
	key   string
	value any
	// live is the row's widgets in tree order, and parents the position of each
	// one's parent. built is what built each, for telling what has changed since.
	live     []*Widget
	parents  []int
	built    []rowProps
	next     int // where the slot goes in the pass under way
	selected bool
	// touched says that a finger is down on the row whose key is touchedKey.
	touched    bool
	touchedKey string
}

// rowProps is what a row's function said of a widget's own state, for telling a new
// value from one the user has changed since.
type rowProps struct {
	text, choice string
	checked      bool
	value        float64
}

type rowMount struct {
	slot    *rowSlot
	element Element
}

func newRowPool(id string, source rowSource, options rowPoolOptions) *rowPool {
	return &rowPool{options: options, view: nil, id: id, source: source, byKey: map[string]*rowSlot{}}
}

// element builds the pool's widgets. connect runs when they are registered.
func (p *rowPool) element(connect func(*UI, string) error) Element {
	content := idFlexColumn(p.id + "::rows").Width(Percent(100)).Height(Px(0))
	root := idScrollArea(p.id, content).WithFlex(FlexStyle{Width: Percent(100), Grow: 1, Basis: Px(0), MinHeight: Px(0), MinWidth: Px(0)}).handle(func(event Event) {
		if event.Type == Scroll {
			p.scrolled()
		}
	})
	p.root, p.content = root.Widget, content.Widget
	p.root.Accessibility = &AccessibilityOptions{Role: p.options.role}
	p.root.component = &componentHooks{
		tabStop:      func(*UI, *Widget) bool { return false },
		beforeLayout: func(*UI, *Widget) { p.prepare() },
		afterLayout:  func(*UI, *Widget) { p.afterLayout() },
		step:         func(*UI, *Widget) bool { return p.step() },
		scrollContent: func() float64 {
			return float64(p.source.rowCount()) * max(p.rowHeight, rowHeightFloor)
		},
		// A relayout still to come, such as one to measure the rows again at a new
		// width, keeps an idle window stepping until it has been laid out.
		stepPending: func(*UI, *Widget) bool { return p.relayout },
		accessible: func(_ *UI, _ *Widget, n *AccessibilityNode) {
			n.SetSize, n.RowCount = p.source.rowCount(), p.source.rowCount()
		},
	}
	p.content.component = &componentHooks{childOrder: p.inRowOrder}
	if p.outer == nil {
		p.outer = p.root
	}
	return mounted(root, p, func(view *UI) {
		p.view = view
		// A list fills its parent, unless it was given a height.
		if style := p.outer.Flex; style.Height.Unit != AutoLength {
			style.Grow, style.Basis = 0, Length{}
			p.sized = true
		}
	}, func(view *UI) error { return connect(view, p.id) })
}

// measured reports whether the rows have a height yet, which needs a laid-out UI.
func (p *rowPool) measured() bool { return p.rowHeight > 0 }

// prepare runs before each layout, on the UI thread.
func (p *rowPool) prepare() {
	view := p.view
	if scale := view.TextScale(); scale != p.scale || view.metrics != p.metrics {
		p.scale, p.metrics = scale, view.metrics
		p.rowHeight, p.stale = 0, true
	}
	if p.source.rowCount() > 0 && !p.measured() {
		p.measure()
		if i := p.source.findRow(p.selected); i >= 0 && p.selectionKnown {
			p.reveal(i) // chosen before there was a height to scroll by
		}
	} else if p.measured() && p.laidOut && p.root.Bounds.W != p.measuredWidth {
		p.remeasure()
	}
	p.hug()
	if p.measured() && (p.stale || p.windowMoved()) {
		p.refresh()
	}
}

// hug gives a list a height of its own when nothing around it has one. Growing into
// a scrolling parent's content would leave it nothing: that content is as tall as what
// is in it, and a list that fills it starts from no height at all.
func (p *rowPool) hug() {
	if p.sized || !p.view.scrollsAround(p.outer) {
		return
	}
	height := min(float64(p.source.rowCount())*p.rowHeight, p.view.Viewport.H)
	root := p.root.Flex
	root.Grow, root.Basis, root.Height = 0, Length{}, Px(height)
	if outer := p.outer.Flex; outer != root {
		outer.Grow, outer.Basis = 0, Length{}
	}
}

// scrollsAround reports a widget whose nearest ancestor with a say in its height is
// a scroll area.
func (ui *UI) scrollsAround(w *Widget) bool {
	for parent, depth := ui.byID[w.Parent], 0; parent != nil && depth <= len(ui.widgets); parent, depth = ui.byID[parent.Parent], depth+1 {
		if parent.Kind == ScrollAreaKind {
			return true
		}
		if parent.Flex != nil && parent.Flex.Height.Unit != AutoLength {
			return false
		}
	}
	return false
}

// scrolled shows the rows a scroll has reached, in the frame it reached them: an
// animated scroll draws with no layout. Their contents are laid out on the next
// update.
func (p *rowPool) scrolled() {
	if p.view == nil || p.view.inLayout || p.arranging || !p.measured() || !p.windowMoved() {
		return
	}
	p.refresh()
	p.relayout = true
}

// step runs on each update, and catches what scrolled could not act on.
func (p *rowPool) step() bool {
	relayout := p.relayout
	p.relayout = false
	if !p.measured() || !p.stale && !p.windowMoved() {
		return relayout
	}
	p.refresh()
	return true
}

func (p *rowPool) windowMoved() bool {
	first, last := p.window()
	return first != p.first || last != p.last
}

// measure takes the row height from the first row in a slot.
func (p *rowPool) measure() {
	p.ensureSlots(1)
	slot := p.slots[0]
	if slot.index < 0 {
		p.show(slot, min(p.first, p.source.rowCount()-1))
	}
	p.flushMounts()
	p.rebuilt = p.rebuilt[:0]
	p.rowHeight, p.measuredWidth = max(p.naturalHeight(slot), rowHeightFloor), p.root.Bounds.W
	p.setExtent()
}

// afterLayout notes that the list has a width of its own. A width other than the one
// its rows were measured at takes another layout, which measures them again.
func (p *rowPool) afterLayout() {
	p.laidOut = true
	if p.measured() && p.root.Bounds.W != p.measuredWidth {
		p.relayout = true
	}
}

// remeasure takes the row height again from the rows in slots, at the width the list
// has now. A row whose text wraps is taller in a narrower list and shorter in a wider
// one, and before its first layout a list has only a stand-in width, so the height
// rows had at another width, however tall, is not kept.
func (p *rowPool) remeasure() {
	p.flushMounts()
	p.rebuilt = p.rebuilt[:0]
	tallest := 0.0
	for _, slot := range p.slots {
		if slot.index >= 0 {
			tallest = max(tallest, p.naturalHeight(slot))
		}
	}
	p.measuredWidth = p.root.Bounds.W
	p.resize(max(tallest, rowHeightFloor))
}

// naturalHeight measures the row in a slot, whatever height the slot has been given.
func (p *rowPool) naturalHeight(slot *rowSlot) float64 {
	style := *slot.root.Flex
	slot.root.Flex.Height = Length{}
	_, height := p.view.intrinsic(slot.root, p.root.Bounds.W, p.view.Viewport.H)
	*slot.root.Flex = style
	return math.Ceil(height)
}

// growRows makes room for a row taller than any before it. The list holds its place
// in the slice, so the rows in view stay in view.
func (p *rowPool) growRows() {
	tallest := p.rowHeight
	for _, slot := range p.rebuilt {
		tallest = max(tallest, p.naturalHeight(slot))
	}
	p.rebuilt = p.rebuilt[:0]
	p.resize(tallest)
}

// resize gives every row a new height. The list holds its place in the slice, so the
// rows in view stay in view.
func (p *rowPool) resize(height float64) {
	if height == p.rowHeight {
		return
	}
	offset := p.root.ScrollY * height / p.rowHeight
	p.rowHeight = height
	p.setExtent()
	p.scrollAnchored(offset)
	for _, slot := range p.slots {
		if slot.index >= 0 {
			p.place(slot, slot.index)
		}
	}
}

func (p *rowPool) viewportHeight() float64 {
	if p.laidOut {
		return p.view.scrollViewport(p.root).H
	}
	return max(p.root.Bounds.H, p.view.Viewport.H)
}

// window is the range of rows to have in slots.
func (p *rowPool) window() (first, last int) {
	count := p.source.rowCount()
	if count == 0 || p.rowHeight <= 0 {
		return 0, 0
	}
	top := p.root.ScrollY
	first = max(0, int(top/p.rowHeight)-rowOverscan)
	last = min(count, int(math.Ceil((top+p.viewportHeight())/p.rowHeight))+rowOverscan)
	return min(first, last), last
}

func (p *rowPool) setExtent() {
	total := float64(p.source.rowCount()) * p.rowHeight
	p.content.Flex.Height = Px(total)
	p.content.Bounds.H = total
	p.root.ContentHeight = total
}

// refresh matches slots to the rows in the window. A row already in a slot stays in
// it, so its focus and state stay too. Slots of rows that left take the rows that
// arrived. A focused row stays in its slot wherever it scrolls to.
func (p *rowPool) refresh() {
	if !p.measured() {
		return
	}
	p.arranging = true
	defer func() { p.arranging = false }()
	first, last := p.window()
	p.first, p.last, p.stale = first, last, false
	clear(p.byKey)
	for _, slot := range p.slots {
		slot.next = -1
		if slot.index >= 0 {
			p.byKey[slot.key] = slot
		}
	}
	wanted := p.wanted[:0]
	duplicate := ""
	for i := first; i < last; i++ {
		key := p.source.rowKey(i)
		slot := p.byKey[key]
		switch {
		case slot == nil:
			wanted = append(wanted, i)
		case slot.next < 0:
			slot.next = i
		default:
			wanted, duplicate = append(wanted, i), key
		}
	}
	if slot := p.focusedSlot(); slot != nil && slot.next < 0 {
		slot.next = p.source.findRow(slot.key)
	}
	p.wanted = wanted
	free := 0
	for _, slot := range p.slots {
		if slot.next < 0 {
			free++
		}
	}
	p.ensureSlots(len(p.slots) + len(wanted) - free)
	position := 0
	for _, slot := range p.slots {
		if slot.next >= 0 {
			p.show(slot, slot.next)
			continue
		}
		if position < len(wanted) {
			p.show(slot, wanted[position])
			position++
			continue
		}
		slot.index, slot.key, slot.value, slot.root.Hidden = -1, "", nil, true
		slot.root.parked = true
	}
	p.flushMounts()
	p.growRows()
	if duplicate != "" {
		p.view.failed(p.id+".rows", fmt.Errorf("two rows have the key %q", duplicate))
	}
}

// ensureSlots adds empty slots until there are count.
func (p *rowPool) ensureSlots(count int) {
	for len(p.slots) < count {
		slot := p.newSlot(len(p.slots))
		if err := p.view.Add(slot.root); err != nil {
			p.view.failed(p.id, err)
			return
		}
		p.slots = append(p.slots, slot)
	}
}

func (p *rowPool) newSlot(n int) *rowSlot {
	slot := &rowSlot{index: -1, next: -1}
	id := p.id + ":row:" + strconv.Itoa(n)
	slot.root = &Widget{ID: id, Parent: p.content.ID, Kind: FlexKind, Hidden: true, parked: true,
		Flex:          &FlexStyle{Position: Absolute, Left: Px(0), Right: Px(0), Top: Px(0), Direction: Column, Justify: JustifyCenter, Padding: p.options.padding},
		Accessibility: &AccessibilityOptions{Role: p.options.rowRole},
		OnKey:         func(key Key, mods Modifiers) bool { return p.rowKeyDown(slot, key, mods) },
		OnPointer: func(event PointerEvent) bool {
			// A mouse chooses as it presses. A finger may be about to scroll, so it
			// chooses as it lifts, if it is still on the row that it touched.
			switch {
			case event.Phase == PointerPress && event.Target == id && p.view.fingerPressing:
				slot.touched = true
				slot.touchedKey = slot.key
			case event.Phase == PointerPress && event.Target == id:
				p.pick(slot.index)
			case event.Phase == PointerRelease || event.Phase == PointerCancel:
				if slot.touched && event.Phase == PointerRelease && slot.key == slot.touchedKey && event.Bounds.Contains(event.X, event.Y) {
					p.pick(slot.index)
				}
				slot.touched, slot.touchedKey = false, ""
			}
			return false
		},
		OnEvent: func(event Event) {
			if event.Type == Focus {
				p.active = slot.key
			}
		},
	}
	slot.root.component = &componentHooks{
		state:   rowTabs(func() { p.active = slot.key }),
		paint:   func(r *Renderer, w *Widget, b Rect) { p.paintRow(r, slot, w, b) },
		tabStop: func(*UI, *Widget) bool { return p.tabRow() == slot },
		text:    func(_ *UI, _ *Widget, text string, _ Modifiers) { p.typed(slot, text) },
		accessible: func(_ *UI, _ *Widget, n *AccessibilityNode) {
			n.PositionInSet, n.SetSize, n.RowIndex = slot.index+1, p.source.rowCount(), slot.index
			if p.source.selectable() && slot.index >= 0 && slot.index < p.source.rowCount() && p.source.rowChoosable(slot.index) {
				n.Selected = accessibilityBoolean(slot.selected)
				n.Actions |= AccessibilitySelect
			}
		},
	}
	return slot
}

// rowTabs is a slot's component state: it makes the slot's row the one Tab reaches.
type rowTabs func()

// chooseRowOf makes the row holding w, if it is in one, the row whose controls can
// take focus by Tab. A label needs that to pass focus to a control in another row.
func (ui *UI) chooseRowOf(w *Widget) {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.component != nil {
			if choose, ok := w.component.state.(rowTabs); ok {
				choose()
				return
			}
		}
		w = ui.parentOf(w)
	}
}

// show puts row i in a slot, building it only if it is another row or has changed.
func (p *rowPool) show(slot *rowSlot, i int) {
	key, value := p.source.rowKey(i), p.source.rowValue(i)
	sameRow := slot.index >= 0 && slot.key == key
	if !sameRow || !same(slot.value, value) {
		p.build(slot, i, sameRow)
		p.rebuilt = append(p.rebuilt, slot)
	}
	slot.index, slot.key, slot.value = i, key, value
	p.place(slot, i)
}

// place sets a slot's position and the marks on its row.
func (p *rowPool) place(slot *rowSlot, i int) {
	slot.selected = p.selectionKnown && slot.key == p.selected
	slot.root.surface = defaultSurface
	if slot.selected {
		slot.root.surface = selectedRowSurface
	}
	top := float64(i) * p.rowHeight
	slot.root.Hidden, slot.root.parked = false, false
	slot.root.Flex.Top, slot.root.Bounds.Y = Px(top), top
	if effects := slot.root.effects; effects != nil {
		effects.layout = rectTween{} // a row does not fly to where its slot is needed
	}
	if p.measured() {
		slot.root.Flex.Height = Px(p.rowHeight)
		slot.root.Bounds.H = p.rowHeight
	}
}

// build makes what a slot shows match row i. Where the row has the shape of what is
// mounted, the widgets take on its properties in place. Otherwise, as for a row of a
// stateful widget, its widgets are replaced.
func (p *rowPool) build(slot *rowSlot, i int, sameRow bool) {
	var fresh []*Widget
	var parentOf []int
	element, err := scopeRowIDs(p.source.rowElement(i), slot.root.ID+":", &fresh, &parentOf)
	if err == nil && element.Widget == nil {
		err = errors.New("a row returned no element")
	}
	if err != nil {
		p.view.failed(p.id, err)
		return
	}
	if patchableRow(slot, fresh, parentOf) {
		for n, next := range fresh {
			p.patch(slot, slot.live[n], next, &slot.built[n], sameRow)
		}
		return
	}
	focus := ""
	if slot.mounted() {
		if p.focusedSlot() == slot {
			focus = p.view.focused
		}
		if err := p.view.Remove(slot.live[0].ID); err != nil {
			p.view.failed(p.id, err)
		}
	}
	element.Widget.Parent = slot.root.ID
	slot.live, slot.parents, slot.built = fresh, parentOf, make([]rowProps, len(fresh))
	for n, w := range fresh {
		slot.built[n] = propsOf(w)
		p.limitTabStops(slot, w)
	}
	p.mounts = append(p.mounts, rowMount{slot, element})
	if focus != "" {
		p.view.Post(func() { p.view.RestoreFocus(focus) })
	}
}

func (s *rowSlot) mounted() bool { return len(s.live) > 0 }

// flushMounts registers what build could not patch, in one tree edit.
func (p *rowPool) flushMounts() {
	if len(p.mounts) == 0 {
		return
	}
	elements := make([]Element, len(p.mounts))
	for i, mount := range p.mounts {
		elements[i] = mount.element
	}
	p.mounts = p.mounts[:0]
	if err := p.view.AddTree(elements...); err != nil {
		p.view.failed(p.id, err)
	}
}

// scopeRow resolves a row's element, and makes its IDs unique to its slot.
// scopeRowIDs is scopeRow for a whole row. An element of the row without an ID is
// named by its place in the row, so a row's widgets have the same IDs each time it
// is built, and IDs in the row that name others of its widgets are scoped with them.
// What a controller holds is scoped only if it names a widget of the row: it may be the
// application's, such as the ID of a card.
func scopeRowIDs(e Element, prefix string, widgets *[]*Widget, parents *[]int) (Element, error) {
	r := newIDResolver(nil)
	start := len(*widgets)
	e, err := scopeRow(r, e, prefix, "", map[string]int{}, -1, widgets, parents)
	if err != nil {
		return e, err
	}
	row := (*widgets)[start:]
	local := make(map[string]bool, len(row))
	for _, w := range row {
		local[strings.TrimPrefix(w.ID, prefix)] = true
	}
	scope := func(reference string) string { return prefix + r.apply(reference) }
	scopeHeld := func(held string) string {
		id := r.apply(held)
		if owner, _, _ := strings.Cut(id, "::"); local[id] || local[owner] {
			return prefix + id
		}
		return held
	}
	for _, w := range row {
		// The row's widgets have their IDs already, and where focus returns to is not
		// scoped. Neither is the parent of the row's root, which goes in the slot.
		id, parent, returnFocus := w.ID, w.Parent, w.returnFocus
		if w != e.Widget && parent != "" {
			parent = scope(parent)
		}
		renameLinks(w, scope)
		renameController(w, scopeHeld)
		w.ID, w.Parent, w.returnFocus = id, parent, returnFocus
	}
	return e, nil
}

func scopeRow(r *idResolver, e Element, prefix, local string, counts map[string]int, parent int, widgets *[]*Widget, parents *[]int) (Element, error) {
	if e.Widget != nil {
		r.name(e.Widget, local, counts)
	}
	e = e.built()
	w := e.Widget
	if w == nil {
		return e, nil
	}
	if e.err != nil {
		return e, fmt.Errorf("element %q: %w", w.ID, e.err)
	}
	w.ID = r.apply(w.ID)
	local = w.ID
	w.ID = prefix + w.ID
	own := len(*widgets)
	*widgets, *parents = append(*widgets, w), append(*parents, parent)
	children := make([]Element, len(e.Children))
	childCounts := map[string]int{}
	for i, child := range e.Children {
		scoped, err := scopeRow(r, child, prefix, local, childCounts, own, widgets, parents)
		if err != nil {
			return e, err
		}
		if scoped.Widget == nil {
			return e, fmt.Errorf("element %q has an empty child", w.ID)
		}
		children[i] = scoped
	}
	e.Children = children
	return e, nil
}

// patchableKinds hold nothing beyond their widget, so another widget of the same
// kind can take their place. Other kinds are set up as they are added, and add parts
// of their own.
var patchableKinds = map[Kind]bool{
	FlexKind: true, TextKind: true, LabelKind: true, ButtonKind: true, BadgeKind: true, CheckboxKind: true, SwitchKind: true,
	ToggleKind: true, InputKind: true, TextareaKind: true, SeparatorKind: true, ProgressKind: true, SkeletonKind: true, AvatarKind: true,
	KbdKind: true, SpinnerKind: true, ItemKind: true, ImageKind: true, IconKind: true, CardKind: true, CustomKind: true, SliderKind: true,
}

func patchableRow(slot *rowSlot, fresh []*Widget, parents []int) bool {
	if len(fresh) != len(slot.live) {
		return false
	}
	for i, next := range fresh {
		live := slot.live[i]
		if parents[i] != slot.parents[i] || next.Kind != live.Kind || !patchableKinds[next.Kind] || next.mount != nil || next.custom != nil || live.mount != nil {
			return false
		}
	}
	return true
}

func propsOf(w *Widget) rowProps {
	return rowProps{text: w.Text, choice: w.Choice, checked: w.Checked, value: w.Value}
}

// patch gives a mounted widget the properties of a new one. Everything exported is
// a property unless it is kept below; everything unexported belongs to the mounted
// widget unless the row says otherwise. TestRowPatchKeepsWhatIsLive fails on a new
// field that has not been sorted into one or the other.
//
// A row that stays keeps what the user did to it: a value the row's function has
// not changed stays as it is, and a focused field keeps its text. A slot taking
// another row keeps only its identity.
func (p *rowPool) patch(slot *rowSlot, live, next *Widget, built *rowProps, sameRow bool) {
	view := p.view
	keep := *live
	before := *built
	*built = propsOf(next)
	binds := next.pendingBinds
	next.pendingBinds = nil
	*live = *next
	live.ID, live.Parent, live.Bounds, live.PopupBounds, live.TooltipBounds = keep.ID, keep.Parent, keep.Bounds, keep.PopupBounds, keep.TooltipBounds
	live.textScale, live.metrics, live.surface, live.accessibilityID = keep.textScale, keep.metrics, keep.surface, keep.accessibilityID
	live.preferred, live.parent, live.parentLookup = keep.preferred, keep.parent, keep.parentLookup
	live.componentVisual, live.componentMorph, live.inputGroup, live.buttonGroup = keep.componentVisual, keep.componentMorph, keep.inputGroup, keep.buttonGroup
	live.scrollMotion, live.scrollbar, live.scrollTail, live.carouselMotion = keep.scrollMotion, keep.scrollbar, keep.scrollTail, keep.carouselMotion
	live.textPresentation, live.textBoundaries, live.syntaxPaint, live.selectSearch = keep.textPresentation, keep.textBoundaries, keep.syntaxPaint, keep.selectSearch
	live.noCaret, live.textWrap, live.shimmerPhase, live.svgPlay = keep.noCaret, keep.textWrap, keep.shimmerPhase, keep.svgPlay
	live.returnFocus, live.preferredColumn, live.clipShape, live.panelSkin = keep.returnFocus, keep.preferredColumn, keep.clipShape, keep.panelSkin
	live.ScrollX, live.ScrollY, live.scene = keep.ScrollX, keep.ScrollY, keep.scene
	if sameRow {
		live.effects, live.editHistory, live.cursor, live.selectionAnchor, live.Open = keep.effects, keep.editHistory, keep.cursor, keep.selectionAnchor, keep.Open
		if next.Text == before.text {
			live.Text = keep.Text
		}
		if next.Choice == before.choice {
			live.Choice = keep.Choice
		}
		if next.Checked == before.checked {
			live.Checked = keep.Checked
		}
		if next.Value == before.value {
			live.Value = keep.Value
		}
		if view.focused == live.ID && isTextEntry(live) {
			live.Text = keep.Text
		}
	} else {
		live.ScrollX, live.ScrollY = 0, 0
		live.cursor = utf8.RuneCountInString(live.Text)
		live.selectionAnchor = live.cursor
	}
	live.cursor, live.selectionAnchor = min(live.cursor, utf8.RuneCountInString(live.Text)), min(live.selectionAnchor, utf8.RuneCountInString(live.Text))
	// The row's picture stays until its new one has loaded. Another row's is not shown.
	if sameRow && live.Image == nil && live.ImageSource != "" && keep.ImageSource != "" {
		live.Image = keep.Image
	}
	view.showImageSource(live)
	p.limitTabStops(slot, live)
	view.localizeWidget(live, defaultLocale)
	for _, entry := range append([]boundEntry(nil), view.bound[live.ID]...) {
		entry.close()
	}
	live.pendingBinds = binds
	view.startBindsOf(live)
}

// limitTabStops keeps Tab to the controls of one row.
func (p *rowPool) limitTabStops(slot *rowSlot, w *Widget) {
	if !w.acceptsInput() {
		return
	}
	hooks := componentHooks{}
	if w.component != nil {
		hooks = *w.component
	}
	allowed := hooks.tabStop
	hooks.tabStop = func(ui *UI, w *Widget) bool {
		return (allowed == nil || allowed(ui, w)) && p.tabRow() == slot
	}
	w.component = &hooks
}

// tabRow is the slot a Tab into the list lands on: the active row, or else the
// first in view that can be chosen, or else the first in view.
func (p *rowPool) tabRow() *rowSlot {
	var first, firstChoosable *rowSlot
	for _, slot := range p.slots {
		if slot.index < 0 {
			continue
		}
		if slot.key == p.active {
			return slot
		}
		if first == nil || slot.index < first.index {
			first = slot
		}
		if slot.index < p.source.rowCount() && p.source.rowChoosable(slot.index) && (firstChoosable == nil || slot.index < firstChoosable.index) {
			firstChoosable = slot
		}
	}
	if firstChoosable != nil {
		return firstChoosable
	}
	return first
}

// focusedSlot is the slot holding focus, on its row or inside it.
func (p *rowPool) focusedSlot() *rowSlot {
	view := p.view
	w := view.byID[view.focused]
	for depth := 0; w != nil && depth <= len(view.widgets); depth++ {
		parent := view.parentOf(w)
		if parent == p.content {
			for _, slot := range p.slots {
				if slot.root == w {
					return slot
				}
			}
			return nil
		}
		w = parent
	}
	return nil
}

// slotAt is the slot showing row i.
func (p *rowPool) slotAt(i int) *rowSlot {
	for _, slot := range p.slots {
		if slot.index == i {
			return slot
		}
	}
	return nil
}

// reveal scrolls the least that brings row i into view.
func (p *rowPool) reveal(i int) {
	if !p.measured() {
		return
	}
	top, height := float64(i)*p.rowHeight, p.view.scrollViewport(p.root).H
	y := p.root.ScrollY
	if top < y {
		y = top
	} else if top+p.rowHeight > y+height {
		y = top + p.rowHeight - height
	}
	if y != p.root.ScrollY {
		_ = p.view.ScrollTo(p.id, 0, y)
	}
}

// rowChange is what an update of the rows must put back.
type rowChange struct {
	anchorKey   string
	anchorInset float64
	anchored    bool
	focusKey    string
	focusIndex  int
	focused     bool
}

func (p *rowPool) beforeChange() rowChange {
	var change rowChange
	if p.view == nil || !p.measured() {
		return change
	}
	if count := p.source.rowCount(); p.source.keyed() && p.root.ScrollY > 0 && count > 0 {
		top := min(int(p.root.ScrollY/p.rowHeight), count-1)
		change.anchorKey, change.anchored = p.source.rowKey(top), true
		change.anchorInset = p.root.ScrollY - float64(top)*p.rowHeight
	}
	if slot := p.focusedSlot(); slot != nil {
		change.focusKey, change.focusIndex, change.focused = slot.key, slot.index, true
	}
	return change
}

// afterChange shows new rows: the row at the top of the view stays there, and focus
// stays with its row or, if that row went, moves to the row that took its place.
func (p *rowPool) afterChange(change rowChange) {
	view := p.view
	count := p.source.rowCount()
	p.stale = true
	if !p.measured() {
		return
	}
	p.setExtent()
	p.arranging = true
	defer func() { p.arranging = false }()
	if change.anchored {
		if i := p.source.findRow(change.anchorKey); i >= 0 {
			p.scrollAnchored(float64(i)*p.rowHeight + change.anchorInset)
		}
	}
	view.clampScroll(p.root)
	if p.selectionKnown {
		found := p.source.findRow(p.selected) >= 0
		if p.selectedShown && !found {
			p.source.clearChoice()
		}
		p.selectedShown = found
	}
	moved := change.focused && p.source.findRow(change.focusKey) < 0
	keyboard := view.focusVisible
	if moved {
		view.setFocus(nil, keyboard)
	}
	p.refresh()
	if moved && count > 0 {
		i := min(change.focusIndex, count-1)
		p.reveal(i)
		p.refresh()
		if slot := p.slotAt(i); slot != nil {
			view.setFocus(slot.root, keyboard)
		}
	}
}

func (p *rowPool) scrollAnchored(y float64) {
	view, root := p.view, p.root
	previous := ScrollOffset{root.ScrollX, root.ScrollY}
	root.ScrollY = clamp(y, 0, view.scrollLimits(root).Y)
	if m := root.scrollMotion; m != nil {
		m.y.target += root.ScrollY - previous.Y
	}
	view.publishScroll(root, previous)
}

// showSelection marks the row with the given key, on the UI thread. A new choice is
// brought into view. An edit of the value in the same row moves nothing.
func (p *rowPool) showSelection(key string) {
	changed := key != p.selected || !p.selectionKnown
	p.markSelected(key)
	if !p.source.selectable() || !changed {
		return
	}
	i := p.source.findRow(key)
	p.selectedShown = i >= 0
	if i >= 0 {
		p.active = key
		p.reveal(i)
		p.stale = true
		p.refresh()
	}
}

func (p *rowPool) markSelected(key string) {
	p.selected, p.selectionKnown = key, key != ""
	for _, slot := range p.slots {
		slot.selected = p.selectionKnown && slot.index >= 0 && slot.key == key
		slot.root.surface = defaultSurface
		if slot.selected {
			slot.root.surface = selectedRowSurface
		}
	}
}

// pick chooses row i, as the user's doing.
func (p *rowPool) pick(i int) {
	if i < 0 || i >= p.source.rowCount() {
		return
	}
	key := p.source.rowKey(i)
	if !p.source.selectable() || !p.source.rowChoosable(i) || key == p.selected && p.selectionKnown {
		return
	}
	p.markSelected(key)
	p.selectedShown = true
	p.source.choose(i, p.view.trace.current())
	p.view.emit(p.root, Change, key)
}

// moveTo takes focus to row i, and chooses it. A row that cannot be chosen is passed
// over in the direction of step, the way the move was going.
func (p *rowPool) moveTo(i, step int) {
	count := p.source.rowCount()
	if count == 0 {
		return
	}
	if i = p.choosableFrom(max(0, min(count-1, i)), step); i < 0 {
		return
	}
	p.reveal(i)
	p.refresh()
	slot := p.slotAt(i)
	if slot == nil {
		return
	}
	p.active = slot.key
	p.view.setFocus(slot.root, true)
	p.pick(i)
}

// choosableFrom is the first row from i, going by step, that can be chosen, or else
// the nearest going back the other way, as at the end of the rows. It is -1 when no
// row can be.
func (p *rowPool) choosableFrom(i, step int) int {
	count := p.source.rowCount()
	for j := i; j >= 0 && j < count; j += step {
		if p.source.rowChoosable(j) {
			return j
		}
	}
	for j := i - step; j >= 0 && j < count; j -= step {
		if p.source.rowChoosable(j) {
			return j
		}
	}
	return -1
}

func (p *rowPool) rowKeyDown(slot *rowSlot, key Key, mods Modifiers) bool {
	if p.view.focused != slot.root.ID || mods.Control || mods.Meta || mods.Alt {
		return false
	}
	page := max(1, int(p.view.scrollViewport(p.root).H/p.rowHeight)-1)
	switch key {
	case KeyDown:
		p.moveTo(slot.index+1, 1)
	case KeyUp:
		p.moveTo(slot.index-1, -1)
	case KeyPageDown:
		p.moveTo(slot.index+page, 1)
	case KeyPageUp:
		p.moveTo(slot.index-page, -1)
	case KeyHome:
		p.moveTo(0, 1)
	case KeyEnd:
		p.moveTo(p.source.rowCount()-1, -1)
	case KeyEnter:
		p.pick(slot.index)
	case KeySpace:
		if !p.search.active(time.Now()) {
			p.pick(slot.index)
		}
	default:
		return false
	}
	return true
}

// typed finds the next row whose label starts with what has been typed.
func (p *rowPool) typed(slot *rowSlot, text string) {
	now := time.Now()
	if !p.search.active(now) {
		p.search.search = ""
	}
	if text == " " && p.search.search == "" {
		return
	}
	p.search.search += strings.ToLower(text)
	p.search.typed = now
	search := p.search.search
	count := p.source.rowCount()
	from := slot.index
	if utf8.RuneCountInString(search) == 1 {
		from++ // one letter again steps through the rows that start with it
	}
	for step := range count {
		i := (from + step) % count
		if p.source.rowChoosable(i) && strings.HasPrefix(strings.ToLower(p.source.rowLabel(i)), search) {
			p.moveTo(i, 1)
			return
		}
	}
}

func (p *rowPool) paintRow(r *Renderer, slot *rowSlot, w *Widget, b Rect) {
	view := p.view
	hover := view.byID[view.hover]
	hovered := hover != nil && view.descendant(hover, w.ID)
	bounds := Rect{b.X + rowInset, b.Y + rowInset, max(0, b.W-2*rowInset), max(0, b.H-2*rowInset)}
	part := PartPaint{Kind: p.options.part, Bounds: bounds, Selected: slot.selected,
		State: State{Hovered: hovered, Focused: view.focused == w.ID && view.focusVisible, Disabled: !view.enabled(w)}}
	if !view.skinPart(r, &part) {
		radius := r.Theme.Corner(RadiusSM)
		switch {
		case slot.selected:
			r.Fill(bounds, radius, r.Theme.Selected())
		case hovered:
			r.Fill(bounds, radius, alpha(r.Theme.Accent, .5))
		}
		if part.State.Focused {
			r.Border(bounds.Inset(1), radius, 1, r.Theme.Ring)
		}
	}
	if p.options.separator {
		r.Separator(Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1})
	}
}

// inRowOrder lists a list's rows as they read, not as their slots were made.
func (p *rowPool) inRowOrder([]*Widget) []*Widget {
	shown := make([]*rowSlot, 0, len(p.slots))
	for _, slot := range p.slots {
		if slot.index >= 0 {
			shown = append(shown, slot)
		}
	}
	slices.SortFunc(shown, func(a, b *rowSlot) int { return a.index - b.index })
	ordered := make([]*Widget, len(shown))
	for i, slot := range shown {
		ordered[i] = slot.root
	}
	return ordered
}
