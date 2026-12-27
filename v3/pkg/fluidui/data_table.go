package fluidui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// DataTableColumn identifies a column independently of its label or position.
// Width is its minimum logical width; visible columns share extra space.
// Compare overrides lexical ordering, for example to sort formatted numbers.
// If any column is Filterable, global search uses only those columns; otherwise
// it searches all columns. SetColumnFilter can filter any column individually.
type DataTableColumn struct {
	ID, Label                   string
	Width                       float64
	Right, Sortable, Filterable bool
	Compare                     func(a, b string) int
}

type DataTableRow struct {
	ID    string
	Cells map[string]string
}

type DataTableSort struct {
	Column     string
	Descending bool
}

// DataTableState is a detached snapshot. Page is zero-based, and selection
// survives filtering and paging because it belongs to stable row IDs.
type DataTableState struct {
	Filter                                             string
	ColumnFilters                                      map[string]string
	Sort                                               DataTableSort
	Page, PageSize, TotalRows, FilteredRows, PageCount int
	SelectedIDs, HiddenColumns                         []string
}

type DataTableOptions struct {
	ID, Parent        string
	Bounds            Rect
	Flex              *FlexStyle
	Columns           []DataTableColumn
	Rows              []DataTableRow
	PageSize          int // Defaults to 10; supported range is 1..1000.
	Selectable        bool
	FilterPlaceholder string
	OnChange          func(DataTableState)
}

// DataTable owns a retained tree of native inputs, buttons, checkboxes and
// cells. Sorting and filtering reuse page slots instead of recreating widgets.
type DataTable struct {
	ui                                                *UI
	root, viewport, content, header                   *Widget
	filter, columnsMenu, summary                      *Widget
	previous, next, pageSizeControl, selectAll, empty *Widget

	columns           []DataTableColumn
	rows              []DataTableRow
	view              []int
	slots             []*dataTableSlot
	headers           []*Widget
	selected, hidden  map[string]bool
	filters           map[string]string
	query             string
	sort              DataTableSort
	page, pageSize    int
	selectable, plain bool
	onChange          func(DataTableState)
}

type dataTableSlot struct {
	row, selection *Widget
	cells          []*Widget
	rowID          string
}

func (ui *UI) AddDataTable(options DataTableOptions) (*DataTable, error) {
	return addMounted[*DataTable](ui, idNewDataTable(options.ID, options))
}

// NewDataTable is a table with filtering, sorting, selection and paging. Options.ID
// is replaced by id. Use Into to reach its *DataTable.
func NewDataTable(options DataTableOptions) Element {
	return idNewDataTable(placeholderID(), options)
}

// idNewDataTable is NewDataTable with the ID it is given.
func idNewDataTable(id string, options DataTableOptions) Element {
	return newDataTable(id, options, false)
}

func newDataTable(id string, options DataTableOptions, plain bool) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("data table requires an ID"))
	}
	if options.PageSize == 0 {
		options.PageSize = 10
	}
	if options.PageSize < 1 || options.PageSize > 1000 {
		return failedElement(id, fmt.Errorf("page size must be between 1 and 1000"))
	}
	columns, err := validateDataTableColumns(options.Columns)
	if err != nil {
		return failedElement(id, err)
	}
	rows, err := cloneDataTableRows(options.Rows, columns)
	if err != nil {
		return failedElement(id, err)
	}
	t := &DataTable{ui: unmounted, columns: columns, rows: rows, pageSize: options.PageSize, selectable: options.Selectable,
		plain: plain, onChange: options.OnChange, selected: map[string]bool{}, hidden: map[string]bool{}, filters: map[string]string{}}
	style := FlexStyle{Direction: Column, Gap: 12, Width: Percent(100)}
	if options.Flex != nil {
		style = *options.Flex
		style.Direction = Column
	}
	if style.Gap == 0 && !plain {
		style.Gap = 12
	}
	t.root = &Widget{ID: id, Parent: options.Parent, Kind: FlexKind, Bounds: options.Bounds, Flex: &style}
	return mounted(Element{Widget: t.root}, t, func(ui *UI) { t.ui = ui }, func(*UI) error { return t.mount(options.FilterPlaceholder, len(rows)) })
}

// mount adds what lies beneath the root. The rows it can show grow later, in the
// same way, so these children are not part of the element.
func (t *DataTable) mount(filterPlaceholder string, rows int) error {
	ui, plain := t.ui, t.plain
	var err error
	if !plain {
		if err = t.addToolbar(filterPlaceholder); err != nil {
			return err
		}
	}
	height := float64(40 + t.pageSize*37)
	t.viewport = &Widget{ID: t.id("viewport"), Parent: t.root.ID, Kind: ScrollAreaKind, Bounds: Rect{W: 320, H: height}, Flex: &FlexStyle{Width: Percent(100), Height: Px(height), NoShrink: true}}
	if err = ui.Add(t.viewport); err != nil {
		return err
	}
	t.content = &Widget{ID: t.id("content"), Parent: t.viewport.ID, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100)}}
	if err = ui.Add(t.content); err != nil {
		return err
	}
	t.header = &Widget{ID: t.id("header"), Parent: t.content.ID, Kind: FlexKind, Flex: tableRowStyle(40)}
	if err = ui.Add(t.header); err != nil {
		return err
	}
	if err = t.addHeader(); err != nil {
		return err
	}
	if err = t.ensureSlots(min(t.pageSize, max(1, rows))); err != nil {
		return err
	}
	t.empty = &Widget{ID: t.id("empty"), Parent: t.content.ID, Kind: CustomKind, Flex: &FlexStyle{Width: Percent(100), Height: Px(74), NoShrink: true}, Paint: func(r *Renderer, b Rect) { r.Text(b, "No results.", 14, 400, r.Theme.MutedForeground, true) }}
	if err = ui.Add(t.empty); err != nil {
		return err
	}
	if !plain {
		if err = t.addFooter(); err != nil {
			return err
		}
	}
	t.refresh()
	return nil
}

func validateDataTableColumns(input []DataTableColumn) ([]DataTableColumn, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("table requires at least one column")
	}
	columns := append([]DataTableColumn(nil), input...)
	ids := map[string]bool{}
	for i := range columns {
		c := &columns[i]
		if c.ID == "" || ids[c.ID] {
			return nil, fmt.Errorf("table column IDs must be nonempty and unique: %q", c.ID)
		}
		if !finite(c.Width) || c.Width < 0 {
			return nil, fmt.Errorf("column %q has invalid width", c.ID)
		}
		ids[c.ID] = true
		if c.Label == "" {
			c.Label = c.ID
		}
		if c.Width == 0 {
			c.Width = 140
		}
	}
	return columns, nil
}

func cloneDataTableRows(input []DataTableRow, columns []DataTableColumn) ([]DataTableRow, error) {
	known := map[string]bool{}
	for _, c := range columns {
		known[c.ID] = true
	}
	ids := map[string]bool{}
	rows := make([]DataTableRow, len(input))
	for i, row := range input {
		if row.ID == "" || ids[row.ID] {
			return nil, fmt.Errorf("table row IDs must be nonempty and unique: %q", row.ID)
		}
		ids[row.ID] = true
		rows[i] = DataTableRow{ID: row.ID, Cells: map[string]string{}}
		for key, value := range row.Cells {
			if !known[key] {
				return nil, fmt.Errorf("row %q contains unknown column %q", row.ID, key)
			}
			rows[i].Cells[key] = value
		}
	}
	return rows, nil
}

func (t *DataTable) id(part string) string { return t.root.ID + "::" + part }
func (t *DataTable) Root() *Widget         { return t.root }

func (t *DataTable) alive() error {
	if t.ui.byID[t.root.ID] != t.root || t.ui.byID[t.content.ID] != t.content || t.ui.byID[t.viewport.ID] != t.viewport {
		return fmt.Errorf("data table %q has been removed or replaced", t.root.ID)
	}
	return nil
}

func tableRowStyle(height float64) *FlexStyle {
	return &FlexStyle{Width: Percent(100), Height: Px(height), NoShrink: true, AlignItems: AlignCenter}
}

func (t *DataTable) addToolbar(placeholder string) error {
	if placeholder == "" {
		placeholder = "Filter rows…"
	}
	bar := &Widget{ID: t.id("toolbar"), Parent: t.root.ID, Kind: FlexKind, Flex: &FlexStyle{Width: Percent(100), Gap: 12, Height: Px(36), NoShrink: true}}
	if err := t.ui.Add(bar); err != nil {
		return err
	}
	t.filter = &Widget{ID: t.id("filter"), Parent: bar.ID, Kind: InputKind, Placeholder: placeholder, Flex: &FlexStyle{Grow: 1, Basis: Px(160), MinWidth: Px(80), Height: Px(36)}, OnEvent: func(e Event) {
		if e.Type == Change {
			t.SetFilter(e.Value.(string))
		}
	}}
	if err := t.ui.Add(t.filter); err != nil {
		return err
	}
	t.columnsMenu = &Widget{ID: t.id("columns"), Parent: bar.ID, Kind: DropdownKind, Text: "Columns", Variant: Outline, Flex: &FlexStyle{Width: Px(104), Height: Px(36), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Change {
			if change, ok := e.Value.(MenuChange); ok {
				_ = t.SetColumnVisible(change.Value, change.Checked)
				t.refresh()
			}
		}
	}}
	for _, c := range t.columns {
		t.columnsMenu.Options = append(t.columnsMenu.Options, SelectOption{Value: c.ID, Label: c.Label, Kind: MenuCheckbox, Checked: true})
	}
	return t.ui.Add(t.columnsMenu)
}

func (t *DataTable) addHeader() error {
	if t.selectable {
		cell := &Widget{ID: t.id("header-selection"), Parent: t.header.ID, Kind: FlexKind, Flex: &FlexStyle{Width: Px(44), Height: Px(40), NoShrink: true, AlignItems: AlignCenter, Justify: JustifyCenter}}
		if err := t.ui.Add(cell); err != nil {
			return err
		}
		t.selectAll = &Widget{ID: t.id("select-page"), Parent: cell.ID, Kind: CheckboxKind, Flex: &FlexStyle{Width: Px(16), Height: Px(16), NoShrink: true}, Tooltip: "Select rows on this page", OnEvent: func(e Event) {
			if e.Type == Change {
				t.SelectPage(e.Value.(bool))
			}
		}}
		if err := t.ui.Add(t.selectAll); err != nil {
			return err
		}
	}
	for i, c := range t.columns {
		column := c
		w := t.makeCell(t.id(fmt.Sprintf("heading-%d", i)), t.header.ID, column, 500)
		w.Text = column.Label
		if column.Sortable && !t.plain {
			w.Kind, w.Variant, w.Paint = ButtonKind, Ghost, nil
			w.Tooltip = "Sort by " + column.Label
			w.OnEvent = func(e Event) {
				if e.Type == Click {
					t.cycleSort(column.ID)
				}
			}
		}
		if err := t.ui.Add(w); err != nil {
			return err
		}
		t.headers = append(t.headers, w)
	}
	return nil
}

func (t *DataTable) makeCell(id, parent string, column DataTableColumn, weight int) *Widget {
	w := &Widget{ID: id, Parent: parent, Kind: CustomKind, Flex: &FlexStyle{Basis: Px(column.Width), MinWidth: Px(column.Width), Grow: 1, Height: Percent(100), NoShrink: true}}
	w.Paint = func(r *Renderer, b Rect) {
		r.clip(b, 0, func() {
			text := Rect{X: b.X + 8, Y: b.Y, W: max(0, b.W-16), H: b.H}
			// A value wider than its cell ends in "…", never cut off mid-character.
			label := w.Text
			width, _ := r.Measure(label, 14, weight)
			if width > text.W {
				label = r.ellipsize(label, 14, weight, text.W)
				width, _ = r.Measure(label, 14, weight)
			}
			if column.Right {
				text.X = b.X + b.W - 8 - width
			}
			r.Text(text, label, 14, weight, r.Theme.Foreground, false)
		})
	}
	return w
}

func (t *DataTable) ensureSlots(count int) (err error) {
	previous := len(t.slots)
	var added []string
	defer func() {
		if err != nil {
			for _, id := range added {
				_ = t.ui.Remove(id)
			}
			t.slots = t.slots[:previous]
		}
	}()
	for len(t.slots) < count {
		index := len(t.slots)
		slot := &dataTableSlot{}
		slot.row = &Widget{ID: t.id(fmt.Sprintf("row-%d", index)), Parent: t.content.ID, Kind: FlexKind, Flex: tableRowStyle(37)}
		if err := t.ui.Add(slot.row); err != nil {
			return err
		}
		added = append(added, slot.row.ID)
		background := &Widget{ID: slot.row.ID + "::background", Parent: slot.row.ID, Kind: CustomKind, Flex: &FlexStyle{Position: Absolute, Left: Px(0), Top: Px(0), Right: Px(0), Bottom: Px(0)}, Paint: func(r *Renderer, b Rect) {
			if t.ui.skinPart(r, &PartPaint{Kind: PartTableRow, Bounds: b, Selected: t.selected[slot.rowID]}) {
				return
			}
			if t.selected[slot.rowID] {
				r.Fill(b, 0, r.Theme.Muted)
			}
			r.Separator(Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1})
		}}
		if err := t.ui.Add(background); err != nil {
			return err
		}
		if t.selectable {
			cell := &Widget{ID: slot.row.ID + "::selection", Parent: slot.row.ID, Kind: FlexKind, Flex: &FlexStyle{Width: Px(44), Height: Px(37), NoShrink: true, AlignItems: AlignCenter, Justify: JustifyCenter}}
			if err := t.ui.Add(cell); err != nil {
				return err
			}
			slot.selection = &Widget{ID: cell.ID + "::check", Parent: cell.ID, Kind: CheckboxKind, Flex: &FlexStyle{Width: Px(16), Height: Px(16), NoShrink: true}, OnEvent: func(e Event) {
				if e.Type == Change && slot.rowID != "" {
					_ = t.SetRowSelected(slot.rowID, e.Value.(bool))
				}
			}}
			if err := t.ui.Add(slot.selection); err != nil {
				return err
			}
		}
		for j, column := range t.columns {
			cell := t.makeCell(slot.row.ID+fmt.Sprintf("::cell-%d", j), slot.row.ID, column, 400)
			if err := t.ui.Add(cell); err != nil {
				return err
			}
			slot.cells = append(slot.cells, cell)
		}
		t.slots = append(t.slots, slot)
	}
	return nil
}

func (t *DataTable) addFooter() error {
	footer := &Widget{ID: t.id("footer"), Parent: t.root.ID, Kind: FlexKind, Flex: &FlexStyle{Width: Percent(100), Gap: 8, Wrap: Wrap, AlignItems: AlignCenter, NoShrink: true}}
	if err := t.ui.Add(footer); err != nil {
		return err
	}
	t.summary = &Widget{ID: t.id("summary"), Parent: footer.ID, Kind: TextKind, Size: 12, Flex: &FlexStyle{Grow: 1, Basis: Px(140), MinWidth: Px(140), Height: Px(36)}}
	if err := t.ui.Add(t.summary); err != nil {
		return err
	}
	t.pageSizeControl = &Widget{ID: t.id("page-size"), Parent: footer.ID, Kind: SelectKind, Choice: strconv.Itoa(t.pageSize), Flex: &FlexStyle{Width: Px(80), Height: Px(36), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Change {
			size, _ := strconv.Atoi(e.Value.(string))
			_ = t.SetPageSize(size)
		}
	}}
	for _, size := range []int{5, 10, 20, 50, 100} {
		t.pageSizeControl.Options = append(t.pageSizeControl.Options, SelectOption{Value: strconv.Itoa(size), Label: strconv.Itoa(size)})
	}
	t.ensurePageSizeOption()
	if err := t.ui.Add(t.pageSizeControl); err != nil {
		return err
	}
	t.previous = &Widget{ID: t.id("previous"), Parent: footer.ID, Kind: ButtonKind, Text: "Previous", Variant: Outline, Flex: &FlexStyle{Width: Px(84), Height: Px(36), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Click {
			_ = t.SetPage(t.page - 1)
		}
	}}
	if err := t.ui.Add(t.previous); err != nil {
		return err
	}
	t.next = &Widget{ID: t.id("next"), Parent: footer.ID, Kind: ButtonKind, Text: "Next", Variant: Outline, Flex: &FlexStyle{Width: Px(64), Height: Px(36), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Click {
			_ = t.SetPage(t.page + 1)
		}
	}}
	return t.ui.Add(t.next)
}

func (t *DataTable) ensurePageSizeOption() {
	if t.pageSizeControl == nil {
		return
	}
	value := strconv.Itoa(t.pageSize)
	for _, option := range t.pageSizeControl.Options {
		if option.Value == value {
			return
		}
	}
	t.pageSizeControl.Options = append(t.pageSizeControl.Options, SelectOption{Value: value, Label: value})
}

func (t *DataTable) column(id string) *DataTableColumn {
	for i := range t.columns {
		if t.columns[i].ID == id {
			return &t.columns[i]
		}
	}
	return nil
}

func (t *DataTable) matches(row DataTableRow) bool {
	for column, filter := range t.filters {
		if !strings.Contains(strings.ToLower(row.Cells[column]), strings.ToLower(filter)) {
			return false
		}
	}
	if t.query == "" {
		return true
	}
	query := strings.ToLower(t.query)
	hasFilterable := false
	for _, c := range t.columns {
		hasFilterable = hasFilterable || c.Filterable
	}
	for _, c := range t.columns {
		if (!hasFilterable || c.Filterable) && strings.Contains(strings.ToLower(row.Cells[c.ID]), query) {
			return true
		}
	}
	return false
}

func (t *DataTable) refresh() {
	t.rebuildView()
	t.refreshColumns()
	t.refreshPage()
}

func (t *DataTable) rebuildView() {
	t.view = t.view[:0]
	for i, row := range t.rows {
		if t.matches(row) {
			t.view = append(t.view, i)
		}
	}
	if c := t.column(t.sort.Column); c != nil {
		sort.SliceStable(t.view, func(i, j int) bool {
			a, b := t.rows[t.view[i]].Cells[c.ID], t.rows[t.view[j]].Cells[c.ID]
			compare := strings.Compare(a, b)
			if c.Compare != nil {
				compare = c.Compare(a, b)
			}
			if t.sort.Descending {
				return compare > 0
			}
			return compare < 0
		})
	}
	t.page = min(t.page, max(0, t.pageCount()-1))
}

func (t *DataTable) refreshColumns() {
	width := 0.0
	if t.selectable {
		width = 44
	}
	for i, c := range t.columns {
		hidden := t.hidden[c.ID]
		t.headers[i].Hidden = hidden
		t.headers[i].Text = c.Label
		if t.sort.Column == c.ID {
			if t.sort.Descending {
				t.headers[i].Text += " ↓"
			} else {
				t.headers[i].Text += " ↑"
			}
		}
		if !hidden {
			width += c.Width
		}
		if t.columnsMenu != nil {
			t.columnsMenu.Options[i].Checked = !hidden
			t.columnsMenu.Options[i].Disabled = !hidden && t.visibleColumns() == 1
		}
	}
	t.content.Flex.MinWidth = Px(width)
	t.viewport.ContentWidth = width
}

func (t *DataTable) refreshPage() {
	start := t.page * t.pageSize
	end := min(start+t.pageSize, len(t.view))
	for i, slot := range t.slots {
		slot.row.Hidden = start+i >= end
		slot.rowID = ""
		if slot.row.Hidden {
			continue
		}
		row := t.rows[t.view[start+i]]
		slot.rowID = row.ID
		if slot.selection != nil {
			slot.selection.Checked = t.selected[row.ID]
			slot.selection.Tooltip = "Select row " + row.ID
		}
		for j, c := range t.columns {
			slot.cells[j].Text = row.Cells[c.ID]
			slot.cells[j].Hidden = t.hidden[c.ID]
		}
	}
	t.empty.Hidden = len(t.view) > 0
	if t.selectAll != nil {
		t.selectAll.Checked = end > start
		for _, index := range t.view[start:end] {
			t.selectAll.Checked = t.selectAll.Checked && t.selected[t.rows[index].ID]
		}
		t.selectAll.Disabled = end == start
	}
	if t.filter != nil {
		t.filter.Text = t.query
	}
	if t.summary != nil {
		t.summary.Text = fmt.Sprintf("%d rows · %d / %d", len(t.view), t.page+1, max(1, t.pageCount()))
		if t.selectable {
			t.summary.Text = fmt.Sprintf("%d selected · %d / %d", len(t.selected), t.page+1, max(1, t.pageCount()))
		}
		t.previous.Disabled = t.page == 0
		t.next.Disabled = t.page+1 >= t.pageCount()
		t.ensurePageSizeOption()
		t.pageSizeControl.Choice = strconv.Itoa(t.pageSize)
	}
	visibleRows := max(2, end-start)
	t.viewport.Flex.Height = Px(float64(40 + visibleRows*37))
}

func (t *DataTable) pageCount() int      { return (len(t.view) + t.pageSize - 1) / t.pageSize }
func (t *DataTable) visibleColumns() int { return len(t.columns) - len(t.hidden) }
func (t *DataTable) changed() {
	t.refresh()
	if t.onChange != nil {
		t.onChange(t.State())
	}
}

func (t *DataTable) State() DataTableState {
	s := DataTableState{Filter: t.query, ColumnFilters: map[string]string{}, Sort: t.sort, Page: t.page, PageSize: t.pageSize, TotalRows: len(t.rows), FilteredRows: len(t.view), PageCount: t.pageCount()}
	for key, value := range t.filters {
		s.ColumnFilters[key] = value
	}
	for _, row := range t.rows {
		if t.selected[row.ID] {
			s.SelectedIDs = append(s.SelectedIDs, row.ID)
		}
	}
	for _, c := range t.columns {
		if t.hidden[c.ID] {
			s.HiddenColumns = append(s.HiddenColumns, c.ID)
		}
	}
	return s
}

// VisibleRows returns copied rows in the current filtered/sorted page order.
func (t *DataTable) VisibleRows() []DataTableRow {
	start := t.page * t.pageSize
	rows := make([]DataTableRow, 0, min(t.pageSize, len(t.view)-start))
	for _, index := range t.view[start:min(start+t.pageSize, len(t.view))] {
		rows = append(rows, t.rows[index])
	}
	copy, _ := cloneDataTableRows(rows, t.columns)
	return copy
}

func (t *DataTable) SetFilter(query string) {
	if t.alive() != nil {
		return
	}
	t.query, t.page = query, 0
	t.changed()
}
func (t *DataTable) SetColumnFilter(id, query string) error {
	if err := t.alive(); err != nil {
		return err
	}
	if t.column(id) == nil {
		return fmt.Errorf("unknown table column %q", id)
	}
	if query == "" {
		delete(t.filters, id)
	} else {
		t.filters[id] = query
	}
	t.page = 0
	t.changed()
	return nil
}

func (t *DataTable) SetSort(order DataTableSort) error {
	if err := t.alive(); err != nil {
		return err
	}
	if order.Column != "" {
		c := t.column(order.Column)
		if c == nil || !c.Sortable {
			return fmt.Errorf("column %q is not sortable", order.Column)
		}
	}
	t.sort = order
	t.page = 0
	t.changed()
	return nil
}

func (t *DataTable) cycleSort(id string) {
	order := DataTableSort{Column: id}
	if t.sort.Column == id {
		if t.sort.Descending {
			order = DataTableSort{}
		} else {
			order.Descending = true
		}
	}
	_ = t.SetSort(order)
}

func (t *DataTable) SetPage(page int) error {
	if err := t.alive(); err != nil {
		return err
	}
	if page < 0 || page >= max(1, t.pageCount()) {
		return fmt.Errorf("table page %d out of range", page)
	}
	t.page = page
	t.changed()
	return nil
}

func (t *DataTable) SetPageSize(size int) error {
	if err := t.alive(); err != nil {
		return err
	}
	if size < 1 || size > 1000 {
		return fmt.Errorf("page size must be between 1 and 1000")
	}
	if err := t.ensureSlots(min(size, max(1, len(t.rows)))); err != nil {
		return err
	}
	t.pageSize = size
	t.page = 0
	t.changed()
	return nil
}

func (t *DataTable) SetColumnVisible(id string, visible bool) error {
	if err := t.alive(); err != nil {
		return err
	}
	if t.column(id) == nil {
		return fmt.Errorf("unknown table column %q", id)
	}
	if !visible && !t.hidden[id] && t.visibleColumns() == 1 {
		return fmt.Errorf("at least one table column must remain visible")
	}
	if visible {
		delete(t.hidden, id)
	} else {
		t.hidden[id] = true
	}
	t.changed()
	return nil
}

func (t *DataTable) SetRowSelected(id string, selected bool) error {
	if err := t.alive(); err != nil {
		return err
	}
	if !t.selectable {
		return fmt.Errorf("row selection is disabled")
	}
	found := false
	for _, row := range t.rows {
		if row.ID == id {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("unknown table row %q", id)
	}
	if selected {
		t.selected[id] = true
	} else {
		delete(t.selected, id)
	}
	t.changed()
	return nil
}

func (t *DataTable) SelectPage(selected bool) {
	if t.alive() != nil {
		return
	}
	if !t.selectable {
		return
	}
	start := t.page * t.pageSize
	for _, i := range t.view[start:min(start+t.pageSize, len(t.view))] {
		id := t.rows[i].ID
		if selected {
			t.selected[id] = true
		} else {
			delete(t.selected, id)
		}
	}
	t.changed()
}

func (t *DataTable) SetRows(rows []DataTableRow) error {
	if err := t.alive(); err != nil {
		return err
	}
	copy, err := cloneDataTableRows(rows, t.columns)
	if err != nil {
		return err
	}
	if err = t.ensureSlots(min(t.pageSize, max(1, len(rows)))); err != nil {
		return err
	}
	valid := map[string]bool{}
	for _, row := range copy {
		valid[row.ID] = true
	}
	for id := range t.selected {
		if !valid[id] {
			delete(t.selected, id)
		}
	}
	t.rows = copy
	t.changed()
	return nil
}

// TableOptions is the retained counterpart of Renderer.Table. The table grows
// naturally and scrolls horizontally when its column minima exceed the viewport.
// Plain tables support up to 1000 rows; DataTable paginates larger datasets.
type TableOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    []TableColumn
	Rows       [][]string
}

type Table struct{ table *DataTable }

func (ui *UI) AddTable(options TableOptions) (*Table, error) {
	return addMounted[*Table](ui, idNewTable(options.ID, options))
}

// NewTable is a plain table of text. Options.ID is replaced by id. Use Into to
// reach its *Table.
func NewTable(options TableOptions) Element {
	return idNewTable(placeholderID(), options)
}

// idNewTable is NewTable with the ID it is given.
func idNewTable(id string, options TableOptions) Element {
	columns := make([]DataTableColumn, len(options.Columns))
	for i, c := range options.Columns {
		columns[i] = DataTableColumn{ID: strconv.Itoa(i), Label: c.Label, Width: c.Width, Right: c.Right}
	}
	rows, err := plainTableRows(options.Rows, len(columns))
	if err != nil {
		return failedElement(id, err)
	}
	e := newDataTable(id, DataTableOptions{Parent: options.Parent, Bounds: options.Bounds, Flex: options.Flex, Columns: columns, Rows: rows, PageSize: max(1, len(rows))}, true)
	if e.err != nil {
		return e
	}
	e.Widget.mount.controller = &Table{table: e.Widget.mount.controller.(*DataTable)}
	return e
}

func plainTableRows(input [][]string, columns int) ([]DataTableRow, error) {
	rows := make([]DataTableRow, len(input))
	for i, cells := range input {
		if len(cells) > columns {
			return nil, fmt.Errorf("table row %d has more cells than columns", i)
		}
		rows[i] = DataTableRow{ID: strconv.Itoa(i), Cells: map[string]string{}}
		for j, text := range cells {
			rows[i].Cells[strconv.Itoa(j)] = text
		}
	}
	return rows, nil
}

func (t *Table) Root() *Widget { return t.table.Root() }
func (t *Table) SetRows(rows [][]string) error {
	if err := t.table.alive(); err != nil {
		return err
	}
	values, err := plainTableRows(rows, len(t.table.columns))
	if err != nil {
		return err
	}
	if len(rows) > 1000 {
		return fmt.Errorf("plain table supports up to 1000 rows; use DataTable pagination for larger datasets")
	}
	if err = t.table.ensureSlots(max(1, len(rows))); err != nil {
		return err
	}
	t.table.pageSize = max(1, len(rows))
	return t.table.SetRows(values)
}
