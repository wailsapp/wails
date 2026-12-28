package fluidui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// DataGridCellEditor builds the control placed over a cell for in-place
// editing. id is unique to the edit session and value the cell's current text.
// DataGridTextEditor and DataGridNumberEditor are ready-made factories.
type DataGridCellEditor func(id, value string) Element

// DataGridColumn is one column of a grid.
type DataGridColumn struct {
	ID, Title string
	// Width seeds the column width (80 by default) and Grow shares the rest of
	// the width between the columns (1 by default). A user resize updates the
	// live width without changing the identity of the column.
	Width, Grow float64
	// MinWidth and MaxWidth bound pointer and keyboard resizing. MinWidth
	// defaults to 32 logical pixels; zero MaxWidth means the available width.
	// The grid still shrinks columns proportionally in a window too narrow for
	// all of their minimums.
	MinWidth, MaxWidth float64
	// Right aligns the cells to the trailing edge (numbers).
	Right bool
	// Muted de-emphasizes metadata such as a row number. Content columns use
	// the normal foreground, including the first column.
	Muted bool
	// FontFamily overrides the grid's typeface for this column's cells.
	FontFamily FontFamily
	// Editor opts the column into in-place editing. Enter or F2 starts an edit
	// on the current cell and a double-click starts one under the pointer.
	Editor DataGridCellEditor
	// Validate checks a committed value. A non-nil error keeps the editor open,
	// marks it invalid, and shows the error until the next commit attempt or
	// until the edit is cancelled. Nil accepts every value.
	Validate func(value string) error
}

// DataGridColumnLayout is the persisted presentation of one column. ID owns the
// column's identity, so sorting and filtering stay attached to it when the
// host stores and restores a layout. Width is the current rendered width.
type DataGridColumnLayout struct {
	ID    string
	Width float64
}

// DataGridRow is one row; Cells are in the order of the columns.
type DataGridRow struct {
	ID    string
	Cells []string
	// SortKeys, when given, are what a column sorts by in place of its cell's
	// text (a byte count shown as "12.3 kB" sorts by 12300).
	SortKeys []string
	// Link marks the row as something that can be revealed elsewhere.
	Link bool
}

// DataGridOptions configure a grid.
type DataGridOptions struct {
	ID, Parent string
	Flex       *FlexStyle
	Columns    []DataGridColumn
	Rows       []DataGridRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	FixedRowHeight      bool // preserve intentional fixed row and header heights
	// FontFamily defaults to the UI face. Code grids can choose MonospaceFont;
	// individual numeric columns can override it without affecting prose.
	FontFamily FontFamily
	// PageSize (25) is how many rows a page shows; PageSizes (10, 25, 50, 100)
	// are the choices the footer cycles through.
	PageSize  int
	PageSizes []int
	// Empty is shown when there are no rows ("No rows").
	Empty string
	// ColumnLayout restores a host-owned column order and widths. Missing
	// columns keep their original position and width; unknown IDs are ignored.
	ColumnLayout []DataGridColumnLayout
	// OnColumnsChange receives the display order and widths after a resize or
	// reorder. The slice is detached; the host owns its persistence.
	OnColumnsChange func([]DataGridColumnLayout)
	// Direction defaults to LeftToRight. RightToLeft mirrors the visual column
	// order and flips pointer and keyboard reorder directions while IDs, sort
	// and cell data stay in their logical order.
	Direction Direction

	OnSelect, OnActivate, OnHover func(id string)
	// OnCellCommit reports a validated edit. Rows stay application-owned: the
	// grid updates its own row copy and the application can persist the value,
	// for example by calling SetRows with its updated model.
	OnCellCommit func(rowID, columnID, value string)
}

// DataGridState is a snapshot of what a grid shows. Page is zero-based.
type DataGridState struct {
	Filter, SortColumn    string
	Descending            bool
	Page, Pages, PageSize int
	Total, Matching       int
	Selected              string
}

// DataGrid is a dense table: sortable by its headers, filtered by a query, and
// paged, over rows painted on demand. All methods belong on the UI goroutine.
type DataGrid struct {
	app    *UI
	id     string
	root   *Widget
	list   *VirtualList
	header *Widget

	cols  []DataGridColumn
	all   []DataGridRow
	view  []int // the rows that match the filter, in sort order (indexes into all)
	shown []int // the current page of view

	filter         string
	sortCol        int // -1: the order given
	descending     bool
	page           int
	pageSize       int
	sizes          []int
	size, rowH     float64
	fixedRowHeight bool
	defaultEmpty   bool
	empty          string
	cursor         int // column the keyboard/cell highlight is on

	summary, pages, sizeButton, prev, next *Widget
	onSelect, onActivate, onHover          func(string)
	onCellCommit                           func(rowID, columnID, value string)
	editing                                *dataGridEdit
	onColumnsChange                        func([]DataGridColumnLayout)
	edges                                  []float64 // right edges of the display columns at the last paint

	// order maps visual positions to indexes in cols. Widths are indexed by
	// column identity, not by position, so reordering never changes row cells.
	order       []int
	widths      []float64
	layoutWidth float64 // the table width the current widths were resolved for

	focusCol      int
	dragMode      gridDragMode
	dragCol       int
	pressCol      int
	dragStart     float64
	dragFrom      []float64
	dragMoved     bool
	pointerCursor Cursor
}

type gridDragMode uint8

const (
	gridDragNone gridDragMode = iota
	gridDragResize
	gridDragReorder
)

const (
	gridScrollbar      = 10
	gridResizeSlop     = 5
	gridResizeStep     = 16
	gridDragThreshold  = 4
	gridMinColumnWidth = 32
	gridGripWidth      = 14
)

// AddDataGrid adds a data grid to the UI, as NewDataGrid and AddTree do.
func (ui *UI) AddDataGrid(o DataGridOptions) (*DataGrid, error) {
	return addMounted[*DataGrid](ui, idNewDataGrid(o.ID, o))
}

// NewDataGrid is a grid of rows and columns, sorted, filtered and paged, whose columns
// can be resized and reordered and whose cells can be edited. Options.ID is replaced
// by id. Use Into to reach its *DataGrid.
func NewDataGrid(o DataGridOptions) Element {
	return idNewDataGrid(placeholderID(), o)
}

// idNewDataGrid is NewDataGrid with the ID it is given.
func idNewDataGrid(id string, o DataGridOptions) Element {
	o.ID = id
	if o.ID == "" || len(o.Columns) == 0 {
		return failedElement(id, fmt.Errorf("grid needs an ID and columns"))
	}
	g := &DataGrid{app: unmounted, id: o.ID, cols: slices.Clone(o.Columns), all: slices.Clone(o.Rows), sortCol: -1, pageSize: o.PageSize, sizes: o.PageSizes,
		size: o.FontSize, rowH: o.RowHeight, fixedRowHeight: o.FixedRowHeight, defaultEmpty: o.Empty == "", empty: o.Empty, onSelect: o.OnSelect, onActivate: o.OnActivate, onHover: o.OnHover,
		onCellCommit: o.OnCellCommit, onColumnsChange: o.OnColumnsChange, pointerCursor: CursorEWResize}
	if g.pageSize <= 0 {
		g.pageSize = 25
	}
	if len(g.sizes) == 0 {
		g.sizes = []int{10, 25, 50, 100}
	}
	if !slices.Contains(g.sizes, g.pageSize) {
		g.sizes = append(g.sizes, g.pageSize)
		slices.Sort(g.sizes)
	}
	if g.size == 0 {
		g.size = 12
	}
	if g.rowH == 0 {
		g.rowH = 20
	}
	if g.empty == "" {
		g.empty = "No rows"
	}
	g.order = make([]int, len(g.cols))
	for i := range g.cols {
		if g.cols[i].Width == 0 {
			g.cols[i].Width = 80
		}
		if g.cols[i].Grow == 0 {
			g.cols[i].Grow = 1
		}
		g.order[i] = i
	}
	if len(o.ColumnLayout) > 0 {
		g.applyColumnLayout(o.ColumnLayout)
	}

	headerHeight := TextPx(g.rowH + 4)
	if g.fixedRowHeight {
		headerHeight = Px(g.rowH + 4)
	}
	head := idNewCustom(o.ID+"::header", g.paintHeader).WithFlex(FlexStyle{Height: headerHeight, NoShrink: true, Width: Percent(100)})
	// A button kind supplies the standard focus and Tab-stop contract for the
	// header without using its default appearance; PaintControl owns the paint.
	head.Widget.Kind = ButtonKind
	head.Widget.PaintControl = func(r *Renderer, w *Widget, _ ControlState) bool {
		g.paintHeader(r, w.Bounds)
		return true
	}
	head.Widget.OnPointer = g.headerPointer
	head.Widget.OnKey = g.headerKey
	label := "Data grid columns"
	head.Widget.Accessibility = &AccessibilityOptions{
		Role:        AccessibilityGroup,
		Label:       &label,
		Description: "Use Left and Right to choose a column. Shift with the arrow keys resizes it; Alt with the arrow keys reorders it; Enter or Space changes the sort.",
	}
	g.header = head.Widget
	style := FlexStyle{Direction: Column, Grow: 1, MinWidth: Px(0), MinHeight: Px(0), Width: Percent(100)}
	if o.Flex != nil {
		style = *o.Flex
		style.Direction = Column
	}
	grow := FlexStyle{Grow: 1, MinHeight: Px(0), MinWidth: Px(0), Width: Percent(100)}
	rows := idNewVirtualList(o.ID+"::rows", VirtualListOptions{Flex: &grow, RowHeight: g.rowH, FixedRowHeight: g.fixedRowHeight, Count: 0,
		Paint: g.paintRow, FontFamily: o.FontFamily, OnSelect: g.selected(g.onSelect), OnActivate: g.activateInput,
		OnHover: g.selected(g.onHover), OnKey: g.cellKey, OnPress: g.cellPress})
	if rows.err != nil {
		return failedElement(id, rows.err)
	}
	rows.Into(&g.list)
	root := idNewFlex(o.ID, style, head, rows, g.footer())
	root.Widget.Parent = o.Parent
	root.Widget.OnStep = g.step
	// The editor follows layout changes; it owns no clock-driven work.
	root.Widget.OnStepPending = func() bool { return false }
	root.Widget.Direction = o.Direction
	g.root = root.Widget
	g.root.StateProvider = g
	g.root.Accessibility = &AccessibilityOptions{Role: AccessibilityTable, Children: g}
	g.list.Root().Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	g.header.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	return mounted(root, g, func(ui *UI) { g.app = ui }, func(*UI) error {
		g.rebuild()
		return nil
	})
}

// footer is the grid's summary, page size and page controls.
func (g *DataGrid) footer() Element {
	g.summary = caption(g.id+"::summary", "").WithFlex(FlexStyle{Grow: 1, MinWidth: Px(0)}).Widget
	g.sizeButton = idButton(g.id+"::size", "").Variant(Ghost).OnClick(g.cycleSize).WithFlex(FlexStyle{Width: TextPx(84), Height: TextPx(24), NoShrink: true}).Widget
	g.prev = idNewButton(g.id+"::prev", "Previous page", ButtonProps{Variant: Ghost, OnClick: func() { g.SetPage(g.page - 1) }, Icons: IconSlots{Leading: lucide.ChevronLeft}, IconOnly: true}).Widget
	g.pages = caption(g.id+"::pages", "").WithFlex(FlexStyle{NoShrink: true, MinWidth: Px(64)}).Widget
	g.next = idNewButton(g.id+"::next", "Next page", ButtonProps{Variant: Ghost, OnClick: func() { g.SetPage(g.page + 1) }, Icons: IconSlots{Leading: lucide.ChevronRight}, IconOnly: true}).Widget
	navigation := idNewFlex(g.id+"::page-controls", FlexStyle{AlignItems: AlignCenter, Gap: 4, NoShrink: true}, Element{Widget: g.prev}, Element{Widget: g.pages}, Element{Widget: g.next})
	footer := idNewFlex(g.id+"::footer", FlexStyle{AlignItems: AlignCenter, Wrap: Wrap, Gap: 4, MinHeight: TextPx(30), NoShrink: true, Width: Percent(100), Padding: Edges{Left: 8, Right: 4}},
		Element{Widget: g.summary}, Element{Widget: g.sizeButton}, navigation)
	footer.Widget.Paint = func(r *Renderer, b Rect) {
		r.Fill(Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}
	return footer
}

// Root is the grid's widget (headers, rows and footer).
func (g *DataGrid) Root() *Widget { return g.root }

// ColumnLayout returns the current display order and widths. The slice is
// detached and safe for the host to persist. IDs are the stable column IDs.
func (g *DataGrid) ColumnLayout() []DataGridColumnLayout {
	out := make([]DataGridColumnLayout, 0, len(g.order))
	for _, idx := range g.order {
		width := g.cols[idx].Width
		if idx < len(g.widths) {
			width = g.widths[idx]
		}
		out = append(out, DataGridColumnLayout{ID: g.cols[idx].ID, Width: width})
	}
	return out
}

// SetColumnLayout restores a host-owned order and widths. Missing columns keep
// their original relative position and width; unknown or duplicate IDs are
// ignored. Passing an empty layout restores the columns and widths declared in
// DataGridOptions. SetColumnLayout does not call OnColumnsChange.
func (g *DataGrid) SetColumnLayout(layout []DataGridColumnLayout) {
	if len(layout) == 0 {
		g.order = g.order[:0]
		g.widths = nil
		g.layoutWidth = 0
		for i := range g.cols {
			g.order = append(g.order, i)
		}
		g.focusCol = min(g.focusCol, len(g.order)-1)
		return
	}
	g.applyColumnLayout(layout)
}

func (g *DataGrid) applyColumnLayout(layout []DataGridColumnLayout) {
	if len(g.cols) == 0 {
		return
	}
	index := make(map[string]int, len(g.cols))
	for i, c := range g.cols {
		if _, exists := index[c.ID]; !exists {
			index[c.ID] = i
		}
	}
	order := make([]int, 0, len(g.cols))
	seen := make([]bool, len(g.cols))
	widths := make([]float64, len(g.cols))
	for i := range widths {
		widths[i] = g.cols[i].Width
	}
	for _, item := range layout {
		idx, ok := index[item.ID]
		if !ok || seen[idx] {
			continue
		}
		seen[idx] = true
		order = append(order, idx)
		if item.Width > 0 {
			widths[idx] = g.clampWidth(idx, item.Width)
		}
	}
	for i := range g.cols {
		if !seen[i] {
			order = append(order, i)
		}
	}
	g.order = order
	g.widths = widths
	g.layoutWidth = 0
	g.focusCol = min(g.focusCol, len(g.order)-1)
}

// ResetColumnLayout restores the order and widths declared in DataGridOptions.
func (g *DataGrid) ResetColumnLayout() { g.SetColumnLayout(nil) }

func (g *DataGrid) notifyColumns() {
	if g.onColumnsChange != nil {
		g.onColumnsChange(g.ColumnLayout())
	}
}

// ------------------------------------------------------------------ data

// SetRows replaces the rows, keeping the filter, the sort and the selection by ID.
func (g *DataGrid) SetRows(rows []DataGridRow) {
	selected := g.Selected()
	g.all = slices.Clone(rows)
	g.rebuild()
	if selected != "" {
		g.Select(selected)
	}
}

// SetFilter keeps the rows with a cell that contains q (ignoring case).
func (g *DataGrid) SetFilter(q string) {
	g.filter = strings.ToLower(strings.TrimSpace(q))
	g.page = 0
	g.rebuild()
}

// SetSort orders the rows by a column ("" restores the given order).
func (g *DataGrid) SetSort(column string, descending bool) {
	g.sortCol = -1
	for i, c := range g.cols {
		if c.ID == column {
			g.sortCol = i
		}
	}
	g.descending = descending && g.sortCol >= 0
	g.rebuild()
}

// SetPageSize sets how many rows a page shows.
func (g *DataGrid) SetPageSize(n int) {
	if n < 1 {
		return
	}
	first := g.page * g.pageSize
	g.pageSize = n
	g.page = first / n
	g.rebuild()
}

// SetPage shows a page (zero-based), clamped to the pages there are.
func (g *DataGrid) SetPage(p int) {
	g.page = p
	g.rebuild()
}

// Select selects a row by ID, showing the page that holds it.
func (g *DataGrid) Select(id string) {
	for pos, i := range g.view {
		if g.all[i].ID == id {
			g.page = pos / g.pageSize
			g.rebuild()
			for j, k := range g.shown {
				if g.all[k].ID == id {
					g.list.Select(j)
					return
				}
			}
		}
	}
	g.list.Select(-1)
}

// Selected is the ID of the selected row ("" for none).
func (g *DataGrid) Selected() string {
	if i := g.list.Selected(); i >= 0 && i < len(g.shown) {
		return g.all[g.shown[i]].ID
	}
	return ""
}

// Visible are the rows of the current page.
func (g *DataGrid) Visible() []DataGridRow {
	out := make([]DataGridRow, len(g.shown))
	for i, k := range g.shown {
		out[i] = g.all[k]
	}
	return out
}

// State is a snapshot of what the grid shows.
func (g *DataGrid) State() DataGridState {
	s := DataGridState{Filter: g.filter, Descending: g.descending, Page: g.page, Pages: g.pageCount(), PageSize: g.pageSize, Total: len(g.all), Matching: len(g.view), Selected: g.Selected()}
	if g.sortCol >= 0 {
		s.SortColumn = g.cols[g.sortCol].ID
	}
	return s
}

func (g *DataGrid) pageCount() int { return max(1, (len(g.view)+g.pageSize-1)/g.pageSize) }

// rebuild recomputes the matching rows, their order and the page.
func (g *DataGrid) rebuild() {
	selected := g.Selected()
	g.view = g.view[:0]
	for i, row := range g.all {
		if g.matches(row) {
			g.view = append(g.view, i)
		}
	}
	if g.sortCol >= 0 {
		col := g.sortCol
		slices.SortStableFunc(g.view, func(a, b int) int {
			c := compareCells(gridSortKey(g.all[a], col), gridSortKey(g.all[b], col))
			if g.descending {
				return -c
			}
			return c
		})
	}
	g.page = min(max(g.page, 0), g.pageCount()-1)
	lo := g.page * g.pageSize
	hi := min(len(g.view), lo+g.pageSize)
	g.shown = g.view[lo:hi]
	g.list.SetCount(len(g.shown))
	g.list.Select(-1)
	if selected != "" {
		for j, k := range g.shown {
			if g.all[k].ID == selected {
				g.list.Select(j)
			}
		}
	}
	g.updateFooter()
	if g.editing != nil {
		if index := g.shownIndex(g.editing.rowID); index >= 0 {
			g.positionEditor(index)
		} else {
			g.cancelEdit(false)
		}
	}
}

func (g *DataGrid) matches(row DataGridRow) bool {
	if g.filter == "" {
		return true
	}
	for _, c := range row.Cells {
		if strings.Contains(strings.ToLower(c), g.filter) {
			return true
		}
	}
	return false
}

func cell(r DataGridRow, col int) string {
	if col < len(r.Cells) {
		return r.Cells[col]
	}
	return ""
}

// sortKey is what a row is ordered by in a column.
func gridSortKey(r DataGridRow, col int) string {
	if col < len(r.SortKeys) && r.SortKeys[col] != "" {
		return r.SortKeys[col]
	}
	return cell(r, col)
}

// compareCells orders numbers as numbers and the rest as text without regard to case.
func compareCells(a, b string) int {
	fa, ea := strconv.ParseFloat(strings.TrimSpace(a), 64)
	fb, eb := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if ea == nil && eb == nil {
		return cmp.Compare(fa, fb)
	}
	if ea == nil != (eb == nil) {
		if ea == nil {
			return -1 // numbers before text
		}
		return 1
	}
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

func (g *DataGrid) updateFooter() {
	locale := g.app.Locale()
	if g.defaultEmpty {
		g.empty = locale.Text("no-rows")
	}
	total, matching := len(g.all), len(g.view)
	lo := g.page*g.pageSize + 1
	hi := min(matching, (g.page+1)*g.pageSize)
	switch {
	case matching == 0 && total == 0:
		g.summary.Text = g.empty
	case matching == 0:
		g.summary.Text = fmt.Sprintf(locale.Text("no-matching-rows"), locale.Number(total))
	case matching == total:
		g.summary.Text = fmt.Sprintf(locale.Text("rows-range"), locale.Number(lo), locale.Number(hi), locale.Number(total))
	default:
		g.summary.Text = fmt.Sprintf(locale.Text("matching-range"), locale.Number(lo), locale.Number(hi), locale.Number(matching), locale.Number(total))
	}
	g.pages.Text = fmt.Sprintf("%d / %d", g.page+1, g.pageCount())
	g.sizeButton.Text = fmt.Sprintf(locale.Text("rows-per-page"), locale.Number(g.pageSize))
	g.prev.Text, g.prev.Tooltip = locale.Text("previous-page"), locale.Text("previous-page")
	g.next.Text, g.next.Tooltip = locale.Text("next-page"), locale.Text("next-page")
	g.prev.Disabled = g.page == 0
	g.next.Disabled = g.page >= g.pageCount()-1
}

func (g *DataGrid) cycleSize() {
	i := slices.Index(g.sizes, g.pageSize)
	g.SetPageSize(g.sizes[(i+1)%len(g.sizes)])
}

func (g *DataGrid) selected(f func(string)) func(int) {
	if f == nil {
		return nil
	}
	return func(i int) {
		if i >= 0 && i < len(g.shown) {
			f(g.all[g.shown[i]].ID)
		} else if i < 0 {
			f("")
		}
	}
}

// ------------------------------------------------------------------ columns

func (g *DataGrid) minWidth(idx int) float64 {
	if idx < 0 || idx >= len(g.cols) {
		return gridMinColumnWidth
	}
	if g.cols[idx].MinWidth > 0 {
		return g.cols[idx].MinWidth
	}
	return gridMinColumnWidth
}

func (g *DataGrid) maxWidth(idx int) float64 {
	if idx < 0 || idx >= len(g.cols) || g.cols[idx].MaxWidth <= 0 {
		return math.Inf(1)
	}
	return max(g.minWidth(idx), g.cols[idx].MaxWidth)
}

func (g *DataGrid) clampWidth(idx int, width float64) float64 {
	return max(g.minWidth(idx), min(g.maxWidth(idx), width))
}

// ensureWidths resolves column widths for a table width. The first resolution
// follows the declared widths and Grow weights. Later width changes scale the
// resolved widths proportionally, which gives narrow windows and split views a
// stable, predictable layout instead of dropping columns.
func (g *DataGrid) ensureWidths(width float64) {
	if len(g.cols) == 0 || width <= 0 {
		return
	}
	if len(g.widths) != len(g.cols) {
		g.widths = make([]float64, len(g.cols))
		minSum, growSum := 0.0, 0.0
		for i, c := range g.cols {
			g.widths[i] = c.Width
			minSum += c.Width
			growSum += c.Grow
		}
		if minSum > 0 {
			for i, c := range g.cols {
				if width >= minSum && growSum > 0 {
					g.widths[i] += (width - minSum) * c.Grow / growSum
				} else if width < minSum {
					g.widths[i] = max(28, c.Width*width/minSum)
				}
			}
		}
		g.layoutWidth = width
		return
	}
	if g.layoutWidth <= 0 {
		// A host-supplied layout: fit it to the current width without losing
		// the relative widths it asked for.
		sum := 0.0
		for _, w := range g.widths {
			sum += w
		}
		if sum > 0 {
			scale := width / sum
			for i := range g.widths {
				g.widths[i] *= scale
			}
		}
		g.layoutWidth = width
		return
	}
	if width != g.layoutWidth {
		scale := width / g.layoutWidth
		for i := range g.widths {
			g.widths[i] *= scale
		}
		g.layoutWidth = width
	}
}

// columnEdges are the trailing edges of the display columns.
func (g *DataGrid) columnEdges(width float64) []float64 {
	g.ensureWidths(width)
	edges := make([]float64, len(g.order))
	x := 0.0
	for pos, idx := range g.order {
		x += g.widths[idx]
		edges[pos] = x
	}
	return edges
}

func (g *DataGrid) rtl() bool { return g.root != nil && g.root.Direction == RightToLeft }

// logicalX converts a header-local pointer x into the leading-to-trailing
// coordinate used by order and widths, so pointer behaviour mirrors in RTL.
func (g *DataGrid) logicalX(x, width float64) float64 {
	if g.rtl() {
		return width - x
	}
	return x
}

func (g *DataGrid) columnAt(x float64) int {
	if len(g.edges) == 0 {
		return -1
	}
	for pos, edge := range g.edges {
		if x < edge {
			return pos
		}
	}
	return len(g.edges) - 1
}

func (g *DataGrid) edgeAt(x float64) int {
	for pos := 0; pos < len(g.edges)-1; pos++ {
		if math.Abs(x-g.edges[pos]) <= gridResizeSlop {
			return pos
		}
	}
	return -1
}

// resizeAt changes the width of the column at a display position and takes the
// difference from its adjacent display column, keeping the table width fixed.
// The last column borrows from the previous one. Widths stop at MinWidth and
// MaxWidth for both columns.
func (g *DataGrid) resizeAt(pos int, delta float64) bool {
	if len(g.order) < 2 || len(g.widths) != len(g.cols) || pos < 0 || pos >= len(g.order) || delta == 0 {
		return false
	}
	col, neighbor := g.order[pos], 0
	if pos < len(g.order)-1 {
		neighbor = g.order[pos+1]
	} else {
		neighbor = g.order[pos-1]
	}
	oldCol, oldNeighbor := g.widths[col], g.widths[neighbor]
	target := g.clampWidth(col, oldCol+delta)
	delta = target - oldCol
	if delta > 0 {
		delta = min(delta, oldNeighbor-g.minWidth(neighbor), g.maxWidth(col)-oldCol)
	} else if delta < 0 {
		delta = max(delta, -(g.maxWidth(neighbor) - oldNeighbor), -(oldCol - g.minWidth(col)))
	}
	if delta == 0 {
		return false
	}
	g.widths[col] = oldCol + delta
	g.widths[neighbor] = oldNeighbor - delta
	return true
}

// moveColumn reorders the display position from to to. Column identity, widths,
// row cells and the sort target all stay with their original index.
func (g *DataGrid) moveColumn(from, to int) bool {
	if from < 0 || from >= len(g.order) || to < 0 || to >= len(g.order) || from == to {
		return false
	}
	idx := g.order[from]
	g.order = append(g.order[:from], g.order[from+1:]...)
	g.order = slices.Insert(g.order, to, idx)
	g.focusCol = to
	return true
}

func (g *DataGrid) toggleSort(pos int) {
	if pos < 0 || pos >= len(g.order) {
		return
	}
	col := g.order[pos]
	switch {
	case g.sortCol != col:
		g.sortCol, g.descending = col, false
	case !g.descending:
		g.descending = true
	default:
		g.sortCol, g.descending = -1, false
	}
	g.rebuild()
}

func (g *DataGrid) tableWidth(fallback float64) float64 {
	if g.header != nil && g.header.Bounds.W > 0 {
		return max(0, g.header.Bounds.W-gridScrollbar)
	}
	return max(0, fallback-gridScrollbar)
}

func (g *DataGrid) paintHeader(r *Renderer, b Rect) {
	t := r.Theme
	pal := MarkupColors(t)
	r.Fill(b, 0, mixInk(t.Card, t.Background, .45))
	r.Fill(Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, t.Border)
	contentW := max(0, b.W-gridScrollbar)
	g.edges = g.columnEdges(contentW)
	rtl := g.rtl()
	focused := g.app != nil && g.app.Focused() == g.header.ID
	left := 0.0
	for pos, idx := range g.order {
		c := g.cols[idx]
		right := g.edges[pos]
		w := right - left
		x := b.X + left
		if rtl {
			x = b.X + contentW - right
		}
		if focused && g.focusCol == pos {
			r.Border(Rect{X: x + 1, Y: b.Y + 1, W: max(0, w-2), H: max(0, b.H-2)}, 3, 1, t.Ring)
		}
		grip := mixInk(pal.Muted, t.Background, .25)
		if focused && g.focusCol == pos {
			grip = t.Foreground
		}
		gx := x + 5
		if rtl {
			gx = x + w - 10
		}
		for row := 0; row < 3; row++ {
			gy := b.Y + b.H/2 - 5 + float64(row)*4
			r.Fill(Rect{X: gx, Y: gy, W: 2, H: 2}, 1, grip)
			r.Fill(Rect{X: gx + 3, Y: gy, W: 2, H: 2}, 1, grip)
		}
		title := fitText(r, c.Title, max(0, w-2*gridGripWidth), g.size-.5, 600)
		tw, _ := r.Measure(title, g.size-.5, 600)
		tx := x + 8 + gridGripWidth - 6
		if c.Right {
			tx = x + w - 8 - tw - 10
		}
		if rtl {
			if c.Right {
				tx = x + 8 + 10
			} else {
				tx = x + w - 8 - gridGripWidth + 6 - tw
			}
		}
		ink := t.Foreground
		if g.sortCol != idx {
			ink = pal.Muted
		}
		r.Text(Rect{X: tx, Y: b.Y, W: w, H: b.H}, title, g.size-.5, 600, ink, false)
		if g.sortCol == idx {
			cx, cy := tx+tw+8, b.Y+b.H/2
			if rtl {
				cx = tx - 8
			}
			tri := [][2]float64{{cx - 3, cy + 2}, {cx + 3, cy + 2}, {cx, cy - 3}}
			if g.descending {
				tri = [][2]float64{{cx - 3, cy - 2}, {cx + 3, cy - 2}, {cx, cy + 3}}
			}
			r.Polygon(tri, t.Foreground)
		}
		if pos < len(g.order)-1 {
			sx := b.X + right - 1
			if rtl {
				sx = b.X + contentW - right
			}
			sep := mixInk(t.Border, t.Background, .35)
			if g.dragMode == gridDragResize && g.dragCol == pos {
				sep = t.Ring
			}
			r.Fill(Rect{X: sx, Y: b.Y + 4, W: 1, H: b.H - 8}, 0, sep)
		}
		left = right
	}
}

// headerPointer resizes from a column separator, reorders from a header grip,
// and sorts on a click that neither resizes nor reorders. Pointer capture keeps
// the gesture intact across the header's bounds.
func (g *DataGrid) headerPointer(p PointerEvent) bool {
	width := max(0, p.Bounds.W-gridScrollbar)
	g.edges = g.columnEdges(width)
	x := g.logicalX(p.X, width)
	switch p.Phase {
	case PointerPress:
		g.dragMoved = false
		g.dragFrom = slices.Clone(g.widths)
		g.dragStart = x
		if pos := g.edgeAt(x); pos >= 0 {
			g.dragMode, g.dragCol = gridDragResize, pos
			g.focusCol = pos
			g.header.CursorOverride = &g.pointerCursor
			return true
		}
		if pos := g.columnAt(x); pos >= 0 {
			g.dragMode, g.dragCol, g.pressCol = gridDragReorder, pos, pos
			g.focusCol = pos
			return true
		}
	case PointerMove:
		switch g.dragMode {
		case gridDragResize:
			if len(g.dragFrom) == len(g.widths) {
				copy(g.widths, g.dragFrom)
			}
			g.resizeAt(g.dragCol, x-g.dragStart)
			return true
		case gridDragReorder:
			if math.Abs(x-g.dragStart) >= gridDragThreshold {
				g.dragMoved = true
			}
			if g.dragMoved {
				if target := g.columnAt(x); target >= 0 {
					g.moveColumn(g.dragCol, target)
				}
			}
			return true
		}
	case PointerRelease:
		mode := g.dragMode
		g.dragMode = gridDragNone
		g.header.CursorOverride = nil
		switch mode {
		case gridDragResize:
			if len(g.dragFrom) == len(g.widths) && !slices.Equal(g.widths, g.dragFrom) {
				g.notifyColumns()
			}
		case gridDragReorder:
			if g.dragMoved {
				g.notifyColumns()
			} else {
				g.sortInput(g.pressCol)
			}
		}
		return true
	case PointerCancel:
		g.dragMode = gridDragNone
		g.header.CursorOverride = nil
		return true
	}
	return false
}

// headerKey offers the same operations as the pointer. Arrows choose a column;
// Shift resizes, Alt reorders and Enter or Space sorts. Home and End jump to
// the first or last visual column, and RTL mirrors horizontal directions.
func (g *DataGrid) headerKey(key Key, mods Modifiers) bool {
	if len(g.order) == 0 {
		return false
	}
	if key == KeyHome {
		g.focusCol = 0
		return true
	}
	if key == KeyEnd {
		g.focusCol = len(g.order) - 1
		return true
	}
	if key == KeyEnter || key == KeySpace {
		g.sortInput(g.focusCol)
		return true
	}
	dir := 0
	switch key {
	case KeyLeft:
		dir = -1
	case KeyRight:
		dir = 1
	default:
		return false
	}
	if g.rtl() {
		dir = -dir
	}
	switch {
	case mods.Alt:
		if g.moveColumn(g.focusCol, g.focusCol+dir) {
			g.notifyColumns()
		}
	case mods.Shift:
		if g.header != nil {
			g.ensureWidths(g.tableWidth(0))
		}
		if g.resizeAt(g.focusCol, float64(dir)*gridResizeStep) {
			g.notifyColumns()
		}
	default:
		g.focusCol = max(0, min(len(g.order)-1, g.focusCol+dir))
	}
	return true
}

func (g *DataGrid) paintRow(r *Renderer, i int, b Rect, s VirtualRowState) {
	if i < 0 || i >= len(g.shown) {
		return
	}
	t := r.Theme
	row := g.all[g.shown[i]]
	switch {
	case s.Selected:
		r.Fill(b, 0, t.Accent)
	case s.Hovered:
		r.Fill(b, 0, mixInk(t.Muted, t.Background, .35))
	case i%2 == 1:
		r.Fill(b, 0, mixInk(t.Muted, t.Background, .8))
	}
	contentW := g.tableWidth(b.W)
	edges := g.columnEdges(contentW)
	rtl := g.rtl()
	left := 0.0
	for pos, idx := range g.order {
		c := g.cols[idx]
		right := edges[pos]
		text := cell(row, idx)
		w := max(0, right-left-14)
		ink := t.Foreground
		switch {
		case c.Muted:
			ink = t.MutedForeground
		case row.Link && idx == 1:
			ink = t.Primary
		}
		x := b.X + left
		if rtl {
			x = b.X + contentW - right
		}
		draw := func() {
			text = fitText(r, text, w, g.size, 400)
			tw, _ := r.Measure(text, g.size, 400)
			tx := x + 8
			if c.Right {
				tx = x + right - left - 6 - tw
			}
			if rtl {
				if c.Right {
					tx = x + 8
				} else {
					tx = x + right - left - 6 - tw
				}
			}
			r.Text(Rect{X: tx, Y: b.Y, W: w + 6, H: b.H}, text, g.size, 400, ink, false)
		}
		if c.FontFamily != "" {
			r.WithFontFamily(c.FontFamily, draw)
		} else {
			draw()
		}
		left = right
	}
	if s.Focused && len(g.cols) > 0 {
		c := min(max(g.cursor, 0), len(g.cols)-1)
		left := 0.0
		if c > 0 {
			left = edges[c-1]
		}
		r.Border(Rect{X: b.X + left + 1, Y: b.Y + 1, W: max(0, edges[c]-left-2), H: max(0, b.H-2)}, 3, 1, r.Theme.Ring)
	}
}

func (g *DataGrid) effectiveRowHeight() float64 {
	if g.fixedRowHeight {
		return g.rowH
	}
	return g.rowH * g.app.TextScale()
}

func (g *DataGrid) LocaleChanged(Locale) {
	if g.summary != nil {
		g.updateFooter()
	}
}
