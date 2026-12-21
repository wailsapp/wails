package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// InspectorRowKind is what a property list row is.
type InspectorRowKind uint8

const (
	InspectorValue  InspectorRowKind = iota // Name: Value
	InspectorHeader                         // a section title, with an optional muted Value and Trailing text
	InspectorNote                           // one muted line (Name)
	InspectorSpacer                         // an empty row
)

// InspectorRow is one row of a property list.
type InspectorRow struct {
	ID         string
	Kind       InspectorRowKind
	Name       string
	Value      string
	ValueSpans []TextSpan
	// Trailing is painted right-aligned and muted (a source, a count).
	Trailing string
	// Strike crosses the declaration out; Muted dims it; Important marks it.
	Strike, Muted, Important bool
	// Swatch paints a colour square before the value.
	Swatch *color.NRGBA
	// Checkable rows show a checkbox in the gutter on hover and selection, and
	// always when unchecked: a declaration that can be switched off.
	Checkable, Checked bool
	// Plain draws Name without the colon after it: a row that is not a property.
	Plain bool
	// FontFamily overrides the list's face for this row.
	FontFamily FontFamily
	// Color, when set, colours the row's text instead of the property colours.
	Color  *color.NRGBA
	Indent int
	// Action is a small button at the right end of the row (OnAction receives its press).
	Action string
	// Syntax colours Value as a JavaScript value would be: strings, numbers,
	// keywords, element tags and property names each in their own colour.
	Syntax bool
	// MutedName draws Name in the muted ink (an array index, a prototype).
	MutedName bool
	// Expandable rows show a disclosure triangle (Expanded: open).
	Expandable, Expanded bool
}

type InspectorListOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Rows       []InspectorRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	// FontFamily defaults to monospace for inspector compatibility.
	FontFamily FontFamily
	// NameWidth aligns values in a column when nonzero.
	NameWidth                     float64
	OnSelect, OnActivate, OnHover func(id string)
	// OnToggle reports a press on a row's checkbox, with the state it asks for;
	// OnSwatch a press on its colour swatch, with the swatch's rectangle.
	OnToggle func(id string, checked bool)
	OnSwatch func(id string, swatch Rect)
	// OnExpand reports a press on an expandable row's disclosure triangle.
	OnExpand func(id string)
	// OnAction reports a press on a row's Action button.
	OnAction func(id string)
	// OnKey sees keys for the selected row before the list's own navigation;
	// return true to consume one (Left and Right to close and open a row).
	OnKey func(id string, key Key, mods Modifiers) bool
}

// InspectorList is a virtualised list of name/value rows with section headers,
// disclosure, strike-through and colour swatches: the shape of a style or
// computed-value pane. All methods belong on the UI goroutine.
type InspectorList struct {
	list            *VirtualList
	rows            []InspectorRow
	size, nameWidth float64
	onToggle        func(string, bool)
	onSwatch        func(string, Rect)
	onExpand        func(string)
	onAction        func(string)
	hits            map[int]rowHit // where the last paint put each row's checkbox and swatch
}

type rowHit struct{ check, swatch, expand, action Rect }

// AddInspectorList adds an inspector list to the UI, as NewInspectorList and AddTree do.
func (ui *UI) AddInspectorList(o InspectorListOptions) (*InspectorList, error) {
	return addMounted[*InspectorList](ui, idNewInspectorList(o.ID, o))
}

// NewInspectorList is a list of names and values, as an inspector shows the properties of
// what is selected: rows that can be switched off, expanded, coloured or acted on.
// Options.ID is replaced by id. Use Into to reach its *InspectorList.
func NewInspectorList(o InspectorListOptions) Element {
	return idNewInspectorList(placeholderID(), o)
}

// idNewInspectorList is NewInspectorList with the ID it is given.
func idNewInspectorList(id string, o InspectorListOptions) Element {
	o.ID = id
	p := &InspectorList{rows: o.Rows, size: o.FontSize, nameWidth: o.NameWidth, onToggle: o.OnToggle, onSwatch: o.OnSwatch, onExpand: o.OnExpand, onAction: o.OnAction, hits: map[int]rowHit{}}
	if p.size == 0 {
		p.size = 12
	}
	height := o.RowHeight
	if height == 0 {
		height = 20
	}
	family := o.FontFamily
	if family == "" {
		family = MonospaceFont
	}
	rowID := func(i int) string {
		if i < 0 || i >= len(p.rows) {
			return ""
		}
		return p.rows[i].ID
	}
	call := func(f func(string)) func(int) {
		if f == nil {
			return nil
		}
		return func(i int) { f(rowID(i)) }
	}
	list := idNewVirtualList(o.ID, VirtualListOptions{Parent: o.Parent, Bounds: o.Bounds, Flex: o.Flex, RowHeight: height, Count: len(o.Rows),
		Paint: p.paintRow, FontFamily: family, OnSelect: call(o.OnSelect), OnActivate: call(o.OnActivate), OnHover: call(o.OnHover), OnPress: p.press, OnKey: p.key(o.OnKey)})
	if list.err != nil {
		return list
	}
	list.Into(&p.list)
	return builtOn(list, p, nil, nil)
}

// key passes a key to the host with the ID of the row it is for.
func (p *InspectorList) key(f func(string, Key, Modifiers) bool) func(int, Key, Modifiers) bool {
	if f == nil {
		return nil
	}
	return func(i int, k Key, m Modifiers) bool {
		if i < 0 || i >= len(p.rows) {
			return false
		}
		return f(p.rows[i].ID, k, m)
	}
}

// press handles a primary press on a row: its checkbox and its swatch.
func (p *InspectorList) press(i int, x, y float64) bool {
	if i < 0 || i >= len(p.rows) {
		return false
	}
	row, h := p.rows[i], p.hits[i]
	if row.Checkable && p.onToggle != nil && h.check.W > 0 && h.check.Inset(-4).Contains(x, y) {
		p.onToggle(row.ID, !row.Checked)
		return true
	}
	if row.Action != "" && p.onAction != nil && h.action.W > 0 && h.action.Contains(x, y) {
		p.onAction(row.ID)
		return true
	}
	if row.Expandable && p.onExpand != nil && h.expand.W > 0 && h.expand.Contains(x, y) {
		p.onExpand(row.ID)
		return true
	}
	if row.Swatch != nil && p.onSwatch != nil && h.swatch.W > 0 && h.swatch.Inset(-2).Contains(x, y) {
		p.onSwatch(row.ID, h.swatch)
		return true
	}
	return false
}

func (p *InspectorList) Root() *Widget        { return p.list.Root() }
func (p *InspectorList) Rows() []InspectorRow { return p.rows }

// SetRows replaces the rows, keeping the selection by ID.
func (p *InspectorList) SetRows(rows []InspectorRow) {
	selected := p.Selected()
	p.rows = rows
	p.list.SetCount(len(rows))
	p.list.Select(-1)
	if selected != "" {
		for i, r := range rows {
			if r.ID == selected {
				p.list.Select(i)
				break
			}
		}
	}
}

// Select selects a row by ID and scrolls it into view, without calling OnSelect.
func (p *InspectorList) Select(id string) {
	for i, r := range p.rows {
		if r.ID == id {
			p.list.Select(i)
			return
		}
	}
	p.list.Select(-1)
}

// Reveal scrolls a row into view.
func (p *InspectorList) Reveal(id string) {
	for i, r := range p.rows {
		if r.ID == id {
			p.list.Reveal(i)
			return
		}
	}
}

// RowBounds is the viewport rectangle of a row (empty when it is not shown).
func (p *InspectorList) RowBounds(id string) Rect {
	for i, r := range p.rows {
		if r.ID == id {
			return p.list.RowBounds(i)
		}
	}
	return Rect{}
}

func (p *InspectorList) Selected() string {
	if i := p.list.Selected(); i >= 0 && i < len(p.rows) {
		return p.rows[i].ID
	}
	return ""
}

func (p *InspectorList) Hovered() string {
	if i := p.list.Hovered(); i >= 0 && i < len(p.rows) {
		return p.rows[i].ID
	}
	return ""
}

func (p *InspectorList) paintRow(r *Renderer, i int, b Rect, s VirtualRowState) {
	if family := p.rows[i].FontFamily; family != "" {
		r.WithFontFamily(family, func() { p.paintRowContent(r, i, b, s) })
		return
	}
	p.paintRowContent(r, i, b, s)
}

func (p *InspectorList) paintRowContent(r *Renderer, i int, b Rect, s VirtualRowState) {
	row := p.rows[i]
	t := r.Theme
	pal := MarkupColors(t)
	switch row.Kind {
	case InspectorSpacer:
		return
	case InspectorHeader:
		r.Fill(b, 0, mixInk(t.Card, t.Background, .45))
		r.Fill(Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, t.Border)
	default:
		if s.Selected {
			r.Fill(b, 0, pal.Selection)
		} else if s.Hovered {
			r.Fill(b, 0, mixInk(t.Muted, t.Background, .35))
		}
	}
	x := b.X + 8 + float64(row.Indent)*12
	delete(p.hits, i)
	if row.Checkable && (s.Hovered || s.Selected || !row.Checked) && x-16 >= b.X {
		box := Rect{X: x - 16, Y: b.Y + (b.H-12)/2, W: 12, H: 12}
		if row.Checked {
			r.Fill(box, 3, t.Primary)
			_ = r.DrawIcon(box.Inset(1), lucide.Check, IconOptions{Color: t.PrimaryForeground, StrokeWidth: 3})
		} else {
			r.Border(box, 3, 1, mixInk(t.Foreground, t.Background, .55))
		}
		h := p.hits[i]
		h.check = box
		p.hits[i] = h
	}
	if row.Expandable {
		cx, cy := x+4, b.Y+b.H/2
		tri := [][2]float64{{cx - 2, cy - 4}, {cx + 3, cy}, {cx - 2, cy + 4}}
		if row.Expanded {
			tri = [][2]float64{{cx - 4, cy - 2}, {cx + 4, cy - 2}, {cx, cy + 3}}
		}
		r.Polygon(tri, t.MutedForeground)
		h := p.hits[i]
		h.expand = Rect{X: cx - 8, Y: b.Y, W: 18, H: b.H}
		p.hits[i] = h
		x += 12
	}
	right := b.X + b.W - 6
	if row.Action != "" {
		aw, _ := r.Measure(row.Action, p.size-1, 500)
		chip := Rect{X: right - aw - 14, Y: b.Y + 2, W: aw + 14, H: b.H - 4}
		if chip.X > x+40 {
			fill := mixInk(t.Primary, t.Background, .86)
			if s.Hovered || s.Selected {
				fill = mixInk(t.Primary, t.Background, .74)
			}
			r.Fill(chip, 4, fill)
			r.Border(chip, 4, 1, mixInk(t.Primary, t.Background, .55))
			r.Text(Rect{X: chip.X + 7, Y: chip.Y, W: aw + 2, H: chip.H}, row.Action, p.size-1, 500, pal.Tag, false)
			h := p.hits[i]
			h.action = chip
			p.hits[i] = h
			right = chip.X - 8
		}
	}
	if row.Trailing != "" {
		w, _ := r.Measure(row.Trailing, p.size-1, 400)
		r.Text(Rect{X: right - w, Y: b.Y, W: w, H: b.H}, row.Trailing, p.size-1, 400, pal.Muted, false)
		right -= w + 10
	}
	avail := max(0, right-x)
	switch row.Kind {
	case InspectorHeader:
		name := fitText(r, row.Name, avail, p.size, 600)
		w, _ := r.Measure(name, p.size, 600)
		r.Text(Rect{X: x, Y: b.Y, W: avail, H: b.H}, name, p.size, 600, t.Foreground, false)
		if row.Value != "" && w+8 < avail {
			r.Text(Rect{X: x + w + 8, Y: b.Y, W: avail - w - 8, H: b.H}, fitText(r, row.Value, avail-w-8, p.size, 400), p.size, 400, pal.Muted, false)
		}
		return
	case InspectorNote:
		ink := pal.Muted
		if row.Color != nil {
			ink = *row.Color
		}
		r.Text(Rect{X: x, Y: b.Y, W: avail, H: b.H}, fitText(r, row.Name, avail, p.size, 400), p.size, 400, ink, false)
		return
	}
	nameInk, valueInk := pal.Property, pal.Value
	if row.Muted {
		nameInk, valueInk = pal.Muted, pal.Muted
	}
	if row.Color != nil {
		nameInk, valueInk = *row.Color, *row.Color
	}
	if row.MutedName {
		nameInk = pal.Muted
	}
	name := row.Name + ":"
	if row.Plain {
		name = fitText(r, row.Name, avail, p.size, 400)
	}
	nw, _ := r.Measure(name, p.size, 400)
	r.Text(Rect{X: x, Y: b.Y, W: avail, H: b.H}, name, p.size, 400, nameInk, false)
	vx := x + nw + 6
	if p.nameWidth > 0 {
		vx = max(vx, x+p.nameWidth)
	}
	if row.Swatch != nil {
		sw := Rect{X: vx, Y: b.Y + (b.H-10)/2, W: 10, H: 10}
		r.Fill(sw, 2, *row.Swatch)
		r.Border(sw, 2, 1, mixInk(t.Foreground, t.Background, .5))
		h := p.hits[i]
		h.swatch = sw
		p.hits[i] = h
		vx += 15
	}
	value := row.Value
	if row.Important {
		value += " !important"
	}
	vb := Rect{X: vx, Y: b.Y, W: max(0, right-vx), H: b.H}
	// a value that does not fit ends in an ellipsis rather than running under what follows
	if fitted := fitText(r, value, vb.W, p.size, 400); fitted != value {
		value = fitted
		row.ValueSpans = clipSpans(row.ValueSpans, len(value))
	}
	spans := row.ValueSpans
	if row.Syntax && row.Color == nil && !row.Muted {
		spans = syntaxSpans(value, pal)
	}
	r.TextSpans(vb, value, p.size, 400, valueInk, spans)
	if row.Strike {
		vw, _ := r.Measure(value, p.size, 400)
		r.Fill(Rect{X: x, Y: b.Y + b.H/2, W: min(vx-x+vw, right-x), H: 1}, 0, pal.Muted)
	}
}

// clipSpans keeps the parts of spans that lie within the first n bytes of the text.
func clipSpans(spans []TextSpan, n int) []TextSpan {
	var out []TextSpan
	for _, s := range spans {
		if s.Start >= n {
			break
		}
		s.End = min(s.End, n)
		out = append(out, s)
	}
	return out
}
