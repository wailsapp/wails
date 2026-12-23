package fluidui

import (
	"fmt"
)

// OutlineRow is what an outline paints for one node.
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}

// OutlineSource supplies an outline's nodes on demand, by stable ID. Children
// are asked for when a node is expanded, so a large tree costs what is open.
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}

type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}

type outlineRow struct {
	id    string
	depth int
	close bool
}

// OutlineView is a virtualised tree whose rows are coloured spans of monospace
// text, with closing rows and collapsed summaries, as a markup inspector
// shows a document. All methods belong on the UI goroutine.
type OutlineView struct {
	app                  *UI
	list                 *VirtualList
	source               OutlineSource
	rows                 []outlineRow
	index                map[string]int
	expanded, highlights map[string]bool
	cache                map[string]OutlineRow
	indent, size         float64
	onSelect, onActivate func(string)
	onHover              func(string)
	onExpand             func(string, bool)
}

// AddOutlineView adds an outline view to the UI, as NewOutlineView and AddTree do.
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error) {
	return addMounted[*OutlineView](ui, idNewOutlineView(o.ID, o))
}

// NewOutlineView is a tree of a document's nodes, read from its Source as rows come into
// view, so it stays quick with any number of them. Options.ID is replaced by id. Use
// Into to reach its *OutlineView.
func NewOutlineView(o OutlineViewOptions) Element {
	return idNewOutlineView(placeholderID(), o)
}

// idNewOutlineView is NewOutlineView with the ID it is given.
func idNewOutlineView(id string, o OutlineViewOptions) Element {
	o.ID = id
	if o.Source == nil {
		return failedElement(id, fmt.Errorf("outline needs a source"))
	}
	t := &OutlineView{app: unmounted, source: o.Source, expanded: map[string]bool{}, highlights: map[string]bool{}, cache: map[string]OutlineRow{},
		indent: o.Indent, size: o.FontSize, onSelect: o.OnSelect, onActivate: o.OnActivate, onHover: o.OnHover, onExpand: o.OnExpand}
	if t.indent == 0 {
		t.indent = 14
	}
	if t.size == 0 {
		t.size = 12
	}
	for _, id := range o.Expanded {
		t.expanded[id] = true
	}
	t.flatten()
	height := o.RowHeight
	if height == 0 {
		height = 20
	}
	list := idNewVirtualList(o.ID, VirtualListOptions{Parent: o.Parent, Bounds: o.Bounds, Flex: o.Flex, RowHeight: height, Count: len(t.rows),
		Paint: t.paintRow, FontFamily: MonospaceFont,
		OnSelect: func(i int) {
			if t.onSelect != nil {
				t.onSelect(t.rows[i].id)
			}
		},
		OnActivate: func(i int) { t.activate(i) },
		OnHover: func(i int) {
			if t.onHover == nil {
				return
			}
			if i < 0 {
				t.onHover("")
			} else {
				t.onHover(t.rows[i].id)
			}
		},
		OnKey: t.key,
	})
	if list.err != nil {
		return list
	}
	list.Into(&t.list)
	return builtOn(list, t, func(ui *UI) { t.app = ui }, nil)
}

func (t *OutlineView) Root() *Widget { return t.list.Root() }

func (t *OutlineView) row(id string) OutlineRow {
	if r, ok := t.cache[id]; ok {
		return r
	}
	r := t.source.Row(id)
	t.cache[id] = r
	return r
}

// flatten lists the open rows: a node, its children while it is expanded,
// then its closing row.
func (t *OutlineView) flatten() {
	t.rows = t.rows[:0]
	type frame struct {
		id    string
		depth int
		close bool
	}
	roots := t.source.Children("")
	stack := make([]frame, 0, len(roots))
	for i := len(roots) - 1; i >= 0; i-- {
		stack = append(stack, frame{id: roots[i]})
	}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		t.rows = append(t.rows, outlineRow{f.id, f.depth, f.close})
		if f.close || !t.expanded[f.id] {
			continue
		}
		kids := t.source.Children(f.id)
		if len(kids) == 0 {
			continue
		}
		if t.row(f.id).Close != "" {
			stack = append(stack, frame{id: f.id, depth: f.depth, close: true})
		}
		for i := len(kids) - 1; i >= 0; i-- {
			stack = append(stack, frame{id: kids[i], depth: f.depth + 1})
		}
	}
	t.index = make(map[string]int, len(t.rows))
	for i, r := range t.rows {
		if !r.close {
			t.index[r.id] = i
		}
	}
}

// Refresh re-reads the source, keeping the expansion and the selection by ID.
func (t *OutlineView) Refresh() {
	selected := t.Selected()
	t.cache = map[string]OutlineRow{}
	t.flatten()
	t.list.SetCount(len(t.rows))
	if i, ok := t.index[selected]; ok {
		t.list.Select(i)
	} else {
		t.list.Select(-1)
	}
}

// SetSource replaces the node source and rebuilds the rows; the expansion and
// the selection of IDs the new source still has are kept.
func (t *OutlineView) SetSource(src OutlineSource) {
	t.source = src
	t.Refresh()
}

// Selected is the ID of the selected node ("" for none); Hovered the one
// under the pointer.
func (t *OutlineView) Selected() string { return t.id(t.list.Selected()) }
func (t *OutlineView) Hovered() string  { return t.id(t.list.Hovered()) }

func (t *OutlineView) id(i int) string {
	if i < 0 || i >= len(t.rows) {
		return ""
	}
	return t.rows[i].id
}

// RowID is the node of row index (a closing row answers its node).
func (t *OutlineView) RowID(index int) string { return t.id(index) }

// RowBounds is the viewport rectangle of a node's row.
func (t *OutlineView) RowBounds(id string) Rect {
	if i, ok := t.index[id]; ok {
		return t.list.RowBounds(i)
	}
	return Rect{}
}

func (t *OutlineView) IsExpanded(id string) bool { return t.expanded[id] }

// Expanded lists the open nodes, in no particular order.
func (t *OutlineView) Expanded() []string {
	out := make([]string, 0, len(t.expanded))
	for id, open := range t.expanded {
		if open {
			out = append(out, id)
		}
	}
	return out
}

// Select reveals a node (opening its ancestors) and selects it without
// invoking OnSelect; "" clears the selection.
func (t *OutlineView) Select(id string) {
	if id == "" {
		t.list.Select(-1)
		return
	}
	changed := false
	for p := t.source.Parent(id); p != ""; p = t.source.Parent(p) {
		if !t.expanded[p] {
			t.expanded[p] = true
			changed = true
		}
	}
	if changed {
		t.flatten()
		t.list.SetCount(len(t.rows))
	}
	if i, ok := t.index[id]; ok {
		t.list.Select(i)
	}
}

// Reveal opens a node's ancestors and scrolls its row into view, leaving the
// selection alone.
func (t *OutlineView) Reveal(id string) {
	if id == "" {
		return
	}
	changed := false
	for p := t.source.Parent(id); p != ""; p = t.source.Parent(p) {
		if !t.expanded[p] {
			t.expanded[p] = true
			changed = true
		}
	}
	if changed {
		selected := t.Selected()
		t.flatten()
		t.list.SetCount(len(t.rows))
		if i, ok := t.index[selected]; ok {
			t.list.Select(i)
		}
	}
	if i, ok := t.index[id]; ok {
		t.list.Reveal(i)
	}
}

// SetExpanded opens or closes a node without invoking OnExpand.
func (t *OutlineView) SetExpanded(id string, expanded bool) {
	if t.expanded[id] == expanded {
		return
	}
	if expanded {
		t.expanded[id] = true
	} else {
		delete(t.expanded, id)
	}
	selected := t.Selected()
	t.flatten()
	t.list.SetCount(len(t.rows))
	if i, ok := t.index[selected]; ok {
		t.list.Select(i)
	} else if selected != "" {
		// the selection collapsed into an ancestor: keep the ancestor's row
		for p := t.source.Parent(selected); p != ""; p = t.source.Parent(p) {
			if i, ok := t.index[p]; ok {
				t.list.Select(i)
				break
			}
		}
	}
}

// ExpandAll opens a node and its descendants down to depth levels (0: only
// the node), without invoking OnExpand.
func (t *OutlineView) ExpandAll(id string, depth int) {
	var open func(id string, depth int)
	open = func(id string, depth int) {
		t.expanded[id] = true
		if depth <= 0 {
			return
		}
		for _, c := range t.source.Children(id) {
			if t.row(c).Expandable {
				open(c, depth-1)
			}
		}
	}
	open(id, depth)
	selected := t.Selected()
	t.flatten()
	t.list.SetCount(len(t.rows))
	if i, ok := t.index[selected]; ok {
		t.list.Select(i)
	}
}

// SetHighlights marks nodes (search matches) with a tinted row.
func (t *OutlineView) SetHighlights(ids []string) {
	t.highlights = make(map[string]bool, len(ids))
	for _, id := range ids {
		t.highlights[id] = true
	}
}

func (t *OutlineView) toggle(id string) {
	expanded := !t.expanded[id]
	t.SetExpanded(id, expanded)
	if t.onExpand != nil {
		t.onExpand(id, expanded)
	}
}

func (t *OutlineView) activate(i int) {
	if i < 0 || i >= len(t.rows) {
		return
	}
	id := t.rows[i].id
	if t.row(id).Expandable {
		t.toggle(id)
		return
	}
	if t.onActivate != nil {
		t.onActivate(id)
	}
}

func (t *OutlineView) key(i int, key Key, mods Modifiers) bool {
	if i < 0 || i >= len(t.rows) || mods.Control || mods.Meta || mods.Alt {
		return false
	}
	id := t.rows[i].id
	switch key {
	case KeyLeft:
		if t.expanded[id] {
			t.toggle(id)
		} else if p := t.source.Parent(id); p != "" {
			if pi, ok := t.index[p]; ok {
				t.list.Select(pi)
				if t.onSelect != nil {
					t.onSelect(p)
				}
			}
		}
		return true
	case KeyRight:
		if !t.row(id).Expandable {
			return true
		}
		if !t.expanded[id] {
			t.toggle(id)
		} else if kids := t.source.Children(id); len(kids) > 0 {
			if ki, ok := t.index[kids[0]]; ok {
				t.list.Select(ki)
				if t.onSelect != nil {
					t.onSelect(kids[0])
				}
			}
		}
		return true
	}
	return false
}

func (t *OutlineView) paintRow(r *Renderer, i int, b Rect, s VirtualRowState) {
	row := t.rows[i]
	data := t.row(row.id)
	p := MarkupColors(r.Theme)
	ink := r.Theme.Foreground
	switch {
	case s.Selected:
		r.Fill(b, 0, p.Selection)
	case t.highlights[row.id]:
		r.Fill(b, 0, p.Highlight)
	case s.Hovered:
		r.Fill(b, 0, mixInk(r.Theme.Muted, r.Theme.Background, .35))
	}
	x := b.X + 6 + float64(row.depth)*t.indent
	if data.Expandable && !row.close {
		cx, cy := x+5, b.Y+b.H/2
		tri := [][2]float64{{cx - 2, cy - 4}, {cx + 3, cy}, {cx - 2, cy + 4}}
		if t.expanded[row.id] {
			tri = [][2]float64{{cx - 4, cy - 2}, {cx + 4, cy - 2}, {cx, cy + 3}}
		}
		r.Polygon(tri, r.Theme.MutedForeground)
	}
	text, spans := data.Text, data.Spans
	if row.close {
		text, spans = data.Close, data.CloseSpans
	}
	tb := Rect{X: x + 14, Y: b.Y, W: max(0, b.X+b.W-(x+14)-4), H: b.H}
	r.TextSpans(tb, text, t.size, 400, ink, spans)
	if !row.close && data.Expandable && !t.expanded[row.id] && data.Summary != "" {
		w, _ := r.Measure(text, t.size, 400)
		r.Text(Rect{X: tb.X + w, Y: b.Y, W: max(0, tb.W-w), H: b.H}, data.Summary, t.size, 400, p.Muted, false)
	}
}
