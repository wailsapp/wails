package viewdoc

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

// A table bound to rows shows them through its TableView: which rows, in what order,
// how each cell reads, which rows it tints and the buttons each row has. The canvas,
// Preview, a development run and a shipped application all go through it, and it
// reads a row only by the text of its fields, which is what each of them has the same
// of, so they cannot disagree about what a table shows.
//
// A property that names a field names it as a view does or as a heading does: unit
// price, unit_price and unitPrice are all the field unitPrice.

// Expressions works out an expression over a row, whose fields field reads as a view
// shows them. Views do not contain the expression language: an application with data
// files gets it from them, and Constructor from its own.
type Expressions interface {
	Eval(expression string, field func(name string) (string, bool)) (any, error)
}

// Filter-empty modes: what a table shows while the control its filter follows holds
// no value.
const (
	// FilterEmptyNone shows no rows, and the table's filterEmptyText.
	FilterEmptyNone = "none"
	// FilterEmptyAll shows every row, as if there were no filter.
	FilterEmptyAll = "all"
)

// TableView is what a table node does with its rows.
type TableView struct {
	// SortBy is the field the rows are sorted by, and SortDesc reverses it.
	SortBy   string
	SortDesc bool
	// FilterBy keeps the rows whose field passes FilterOp with FilterValue, or with
	// the value of the control FilterFrom names when it has one.
	FilterBy, FilterOp, FilterValue, FilterFrom string
	// FilterEmpty is FilterEmptyNone or FilterEmptyAll, for while FilterFrom's control
	// holds no value, and FilterEmptyText what the table says then.
	FilterEmpty, FilterEmptyText string
	// SearchBox names a Search or Input whose text keeps the rows with it in a column.
	SearchBox string
	// Where keeps the rows an expression holds for, such as qty < reorder_level.
	Where string
	// Limit is the most rows shown, after sorting. Zero is every row.
	Limit int
	// Formats shows a column's values in a number or date format, by field.
	Formats map[string]CellFormat
	// Highlights tint the rows a rule holds for, the first that holds.
	Highlights []HighlightRule
	// Buttons end every row.
	Buttons []RowButton
	// Toggle shows a yes or no field as a tick box that writes the row.
	Toggle bool
	// EmptyText is what the table says when it has no rows at all.
	EmptyText string
	// GroupBy shows the rows under a heading for each value of a field, or for each
	// GroupPeriod of a field of dates, with GroupTotal's total: see table_groups.go.
	GroupBy, GroupPeriod, GroupTotal string
	// searchFields are the fields a search reads: those the columns show.
	searchFields []string
}

// ReadTableView reads a table node's view of its rows, and what is wrong with it.
func ReadTableView(n *Node) (TableView, []Issue) {
	p := Props(NodeProps(n))
	view := TableView{
		SortBy: fieldOf(p.str("sortBy")), SortDesc: p.flag("sortDesc"),
		FilterBy: fieldOf(p.str("filterBy")), FilterOp: strings.TrimSpace(p.str("filterOp")), FilterValue: p.str("filterValue"),
		FilterFrom: strings.TrimSpace(p.str("filterValueFrom")), FilterEmptyText: p.str("filterEmptyText"),
		SearchBox: strings.TrimSpace(p.str("searchBox")), Where: strings.TrimSpace(p.str("where")),
		Limit: int(p.num("rowLimit", 0)), Toggle: p.flag("rowToggle"), EmptyText: p.str("emptyText"),
		searchFields: TableFields(n),
	}
	var issues []Issue
	report := func(property string, err error) {
		if err != nil {
			issues = append(issues, Issue{NodeID: n.ID, Property: property, Message: err.Error()})
		}
	}
	switch mode := strings.ToLower(strings.TrimSpace(p.str("filterEmpty"))); mode {
	case "", "auto":
	case FilterEmptyNone, FilterEmptyAll:
		view.FilterEmpty = mode
	default:
		report("filterEmpty", fmt.Errorf("filterEmpty is %s or %s", FilterEmptyNone, FilterEmptyAll))
	}
	var err error
	view.Formats, err = ParseCellFormats(p["columnFormats"])
	report("columnFormats", err)
	view.Highlights, err = ParseHighlightRules(p["highlight"])
	report("highlight", err)
	view.Buttons, err = ParseRowButtons(p)
	report("rowActions", err)
	issues = append(issues, view.readGroups(n, p)...)
	return view, issues
}

// FieldOf is the field a property or an expression names, as a view spells it:
// unit price, unit_price and unitPrice are all unitPrice.
func FieldOf(name string) string { return headingField(strings.TrimSpace(name)) }

func fieldOf(name string) string { return FieldOf(name) }

// Rows says which of count rows the table shows, and in what order. field reads a
// row's fields, filter is the value of the control FilterFrom names, and search the
// text in SearchBox. eval may be nil, when nothing can work out Where.
func (t TableView) Rows(count int, field func(row int, name string) (string, bool), filter, search string, eval Expressions) []int {
	if t.FilterFrom != "" && strings.TrimSpace(filter) == "" && t.FilterEmpty == FilterEmptyNone {
		return nil
	}
	kept := make([]int, 0, count)
	needle := strings.ToLower(strings.TrimSpace(search))
	for row := range count {
		read := func(name string) (string, bool) { return field(row, name) }
		if t.FilterBy != "" {
			value := t.FilterValue
			if t.FilterFrom != "" {
				value = filter
			}
			if (t.FilterFrom == "" || strings.TrimSpace(value) != "") && !cellPasses(text(read, t.FilterBy), t.FilterOp, value) {
				continue
			}
		}
		if t.Where != "" && eval != nil && !holds(eval, t.Where, read) {
			continue
		}
		if needle != "" && !t.searchFinds(read, needle) {
			continue
		}
		kept = append(kept, row)
	}
	if t.SortBy != "" {
		sort.SliceStable(kept, func(i, j int) bool {
			left, right, _ := databaseCompareValues(text(func(name string) (string, bool) { return field(kept[i], name) }, t.SortBy),
				text(func(name string) (string, bool) { return field(kept[j], name) }, t.SortBy))
			if t.SortDesc {
				return left > right
			}
			return left < right
		})
	}
	// A limit keeps the first rows once they are grouped, so every group is whole up
	// to it.
	kept = t.regroup(kept, field)
	if t.Limit > 0 && len(kept) > t.Limit {
		kept = kept[:t.Limit]
	}
	return kept
}

// searchFinds reports whether a row's shown fields hold the text searched for.
func (t TableView) searchFinds(read func(string) (string, bool), needle string) bool {
	for _, name := range t.searchFields {
		if strings.Contains(strings.ToLower(text(read, name)), needle) {
			return true
		}
	}
	return false
}

// Empty is what the table says in place of its rows, when it shows none: its filter
// prompt while the control it follows holds nothing, or its empty text.
func (t TableView) Empty(filter string) string {
	if t.FilterFrom != "" && strings.TrimSpace(filter) == "" && t.FilterEmpty == FilterEmptyNone && t.FilterEmptyText != "" {
		return t.FilterEmptyText
	}
	return t.EmptyText
}

// Cell is how a column shows a field's value.
func (t TableView) Cell(field, value string, now time.Time) string {
	if format, ok := t.Formats[field]; ok {
		return format.Show(value, now)
	}
	return value
}

// Highlight is the first rule that holds for a row.
func (t TableView) Highlight(read func(string) (string, bool), eval Expressions) (HighlightRule, bool) {
	for _, rule := range t.Highlights {
		if rule.Where != "" && eval != nil && holds(eval, rule.Where, read) {
			return rule, true
		}
	}
	return HighlightRule{}, false
}

// Shows reports whether a row shows a button. One it does not show keeps its place,
// so the columns of every row line up.
func (b RowButton) Shows(read func(string) (string, bool), eval Expressions) bool {
	if !b.movesOn(read) {
		return false
	}
	return b.ShowWhen == "" || eval == nil || holds(eval, b.ShowWhen, read)
}

// Writes works out what a button writes to its row, by field.
func (b RowButton) Writes(read func(string) (string, bool), eval Expressions) (map[string]any, error) {
	writes := map[string]any{}
	for _, name := range slices.Sorted(mapKeys(b.Set)) {
		if strings.TrimSpace(b.Set[name]) == NextStage {
			next, ok := b.nextStage(name, read)
			if !ok {
				return nil, fmt.Errorf("%s: %s has no stage after %q", b.LabelFor(read), name, text(read, name))
			}
			writes[name] = next
			continue
		}
		if eval == nil {
			return nil, fmt.Errorf("%s writes %s, which needs the project's data files", b.Label, name)
		}
		value, err := eval.Eval(b.Set[name], read)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", b.Label, name, err)
		}
		writes[name] = value
	}
	return writes, nil
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for key := range m {
			if !yield(key) {
				return
			}
		}
	}
}

// holds reports whether an expression is true of a row. One that cannot be worked
// out is not.
func holds(eval Expressions, expression string, read func(string) (string, bool)) bool {
	value, err := eval.Eval(expression, read)
	if err != nil {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case nil:
		return false
	case float64:
		return typed != 0
	case string:
		return typed != ""
	}
	return true
}

func text(read func(string) (string, bool), name string) string {
	value, _ := read(name)
	return value
}

// cellPasses compares a cell with a filter's value, as a table's filterOp says.
func cellPasses(cell, op, value string) bool {
	switch op {
	case "", "equals":
		return strings.EqualFold(strings.TrimSpace(cell), strings.TrimSpace(value))
	case "notEquals":
		return !strings.EqualFold(strings.TrimSpace(cell), strings.TrimSpace(value))
	case "contains":
		return strings.Contains(strings.ToLower(cell), strings.ToLower(value))
	case "greater", "less", "atLeast", "atMost":
		left, right, _ := databaseCompareValues(cell, value)
		switch op {
		case "greater":
			return left > right
		case "less":
			return left < right
		case "atLeast":
			return left >= right
		}
		return left <= right
	case "empty":
		return strings.TrimSpace(cell) == ""
	case "filled":
		return strings.TrimSpace(cell) != ""
	}
	return false
}

// Row buttons.

// Row button kinds.
const (
	// RowEdit puts the row in the form that edits its data-source's current record.
	RowEdit = "edit"
	// RowDelete deletes the row.
	RowDelete = "delete"
	// RowCustom writes Set to the row, or runs the data-source's action of its ID.
	RowCustom = "custom"
)

// RowButton is one of the buttons at the end of a table's rows.
type RowButton struct {
	ID, Label, Kind string
	// Set is what the button writes to its row, by field: an expression of the row's
	// fields each, such as now.date, or status = "Done".
	Set map[string]string
	// ShowWhen, if set, shows the button only on the rows it holds for.
	ShowWhen string
	// Icon is the Lucide icon the button shows before its label, from rowActionIcons.
	Icon string
	// Choices gives the choices of the rows' fields in order, by field, which a write
	// of NextStage moves along. A table bound to a data-source's rows has them from its
	// data file: BindChoices sets them.
	Choices func(field string) []string
}

// ParseRowButtons reads a table's row buttons: Edit and Delete when rowEdit and
// rowDelete are set, and then rowActions, one per line, "Open" or "archive = Archive"
// for an ID and a label. rowActionsSet gives what a button writes by its ID, and
// rowActionsShowWhen when it shows.
func ParseRowButtons(p Props) ([]RowButton, error) {
	var buttons []RowButton
	if p.flag("rowEdit") {
		buttons = append(buttons, RowButton{ID: RowEdit, Label: "Edit", Kind: RowEdit})
	}
	if p.flag("rowDelete") {
		buttons = append(buttons, RowButton{ID: RowDelete, Label: "Delete", Kind: RowDelete})
	}
	for _, line := range RenderList(p["rowActions"]) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, label, named := strings.Cut(line, "=")
		id, label = strings.TrimSpace(id), strings.TrimSpace(label)
		if !named {
			label, id = id, buttonID(id)
			if label == NextStage {
				id = "next"
			}
		}
		if id == "" || label == "" {
			return nil, fmt.Errorf("a row button is \"Open\", or \"archive = Archive\" for an ID and a label, not %q", line)
		}
		if slices.ContainsFunc(buttons, func(b RowButton) bool { return b.ID == id }) {
			return nil, fmt.Errorf("two row buttons are called %s", id)
		}
		buttons = append(buttons, RowButton{ID: id, Label: label, Kind: RowCustom})
	}
	sets, err := jsonObject(p["rowActionsSet"], "rowActionsSet", `{"done": {"status": "\"Done\""}}`)
	if err != nil {
		return nil, err
	}
	for id, raw := range sets {
		writes, ok := raw.(map[string]any)
		at := slices.IndexFunc(buttons, func(b RowButton) bool { return b.ID == id })
		if !ok || at < 0 {
			return nil, fmt.Errorf("rowActionsSet gives what a row button writes, by its ID: %s is not a row button", id)
		}
		buttons[at].Set = map[string]string{}
		for field, value := range writes {
			expression, isText := value.(string)
			if !isText {
				expression = fmt.Sprint(value)
			}
			buttons[at].Set[fieldOf(field)] = expression
		}
	}
	shows, err := jsonObject(p["rowActionsShowWhen"], "rowActionsShowWhen", `{"cancel": "status != 'Cancelled'"}`)
	if err != nil {
		return nil, err
	}
	for id, raw := range shows {
		condition, ok := raw.(string)
		at := slices.IndexFunc(buttons, func(b RowButton) bool { return b.ID == id })
		if !ok || at < 0 {
			return nil, fmt.Errorf("rowActionsShowWhen gives when a row button shows, by its ID: %s is not a row button", id)
		}
		buttons[at].ShowWhen = strings.TrimSpace(condition)
	}
	icons, err := jsonObject(p["rowActionIcons"], "rowActionIcons", `{"done": "check"}`)
	if err != nil {
		return nil, err
	}
	// A button whose icon is wrong keeps its label, and the table its buttons.
	var wrong error
	for _, id := range slices.Sorted(mapKeys(icons)) {
		name, ok := icons[id].(string)
		at := slices.IndexFunc(buttons, func(b RowButton) bool { return b.ID == id })
		if !ok || at < 0 {
			wrong = firstError(wrong, fmt.Errorf("rowActionIcons gives a row button's icon, by its ID: %s is not a row button", id))
			continue
		}
		if name = strings.TrimSpace(name); name != "" && !strings.EqualFold(name, "none") {
			if !renderIcon(name).Valid() {
				wrong = firstError(wrong, fmt.Errorf("rowActionIcons: %s's icon %q is not a Lucide icon", id, name))
				continue
			}
			buttons[at].Icon = name
		}
	}
	return buttons, wrong
}

// firstError is the first error that is not nil.
func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// buttonID is the ID of a button given only a label: Mark done is markDone.
func buttonID(label string) string { return headingField(strings.ToLower(label)) }

// jsonObject reads a property that is an object, or the object as JSON text.
func jsonObject(value any, property, example string) (map[string]any, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case map[string]any:
		return typed, nil
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil, nil
		}
		var object map[string]any
		if err := json.Unmarshal([]byte(typed), &object); err == nil && object != nil {
			return object, nil
		}
	}
	return nil, fmt.Errorf("%s is an object such as %s", property, example)
}

// tableViewProperties are what a table bound to rows takes beyond the catalogue's own.
func tableViewProperties(spec *ComponentSpec) {
	spec.Props = append(spec.Props,
		PropertySpec{Key: "rowKey", Label: "Row key", Type: "string", Group: "Behaviour", Default: "",
			Help: "The field that identifies a row, such as id. A bound selected needs it: pressing a row then chooses its record, which a data-source that follows this one's shows the records of."},
		PropertySpec{Key: "where", Label: "Where", Type: "string", Group: "Content", Default: "",
			Help: "Keep only the rows this holds for, an expression of the row's fields by name, such as qty < reorder_level."},
		PropertySpec{Key: "filterValueFrom", Label: "Filter value from", Type: "string", Group: "Content", Default: "",
			Help: "A Search, Input or Select of this window whose value the filter compares with, live, in place of Filter value."},
		PropertySpec{Key: "filterEmpty", Label: "While it is empty", Type: "select", Group: "Content", Default: "", Options: []string{FilterEmptyAll, FilterEmptyNone},
			Help: "What the table shows while the control the filter follows holds nothing: every row, or none and its prompt."},
		PropertySpec{Key: "filterEmptyText", Label: "Prompt while empty", Type: "string", Group: "Content", Default: "",
			Help: "What the table says while it shows no rows because the control its filter follows is empty, such as Choose an invoice."},
		PropertySpec{Key: "columnFormats", Label: "Column formats", Type: "json", Group: "Appearance", Default: nil,
			Help: `Show a column's values in a format, by field: {"price": "currency", "due": "short"}. Formats: ` + strings.Join(CellFormats, ", ") + "."},
		PropertySpec{Key: "highlight", Label: "Highlight rows", Type: "json", Group: "Appearance", Default: nil,
			Help: `Tint the rows a rule holds for, the first that holds: [{"where": "qty = 0", "tone": "danger", "label": "Out of stock"}]. Tones: ` + strings.Join(Tones, ", ") + "."},
		PropertySpec{Key: "rowActions", Label: "Row buttons", Type: "list", Group: "Behaviour", Default: nil,
			Help: "More buttons at the end of every row, one per line: Open, or archive = Archive for an ID and a label. One that writes nothing runs its data-source's action of that ID."},
		PropertySpec{Key: "rowActionsSet", Label: "Row buttons write", Type: "json", Group: "Behaviour", Default: nil,
			Help: `What a row button writes to its row, by the button's ID: {"done": {"status": "'Done'"}}. Each value is an expression of the row's fields, or @next for the field's next stage: a button labelled @next names it, as Qualified →.`},
		PropertySpec{Key: "rowActionsShowWhen", Label: "Show row buttons when", Type: "json", Group: "Behaviour", Default: nil,
			Help: `Show a row button only on the rows a condition holds for, by its ID: {"cancel": "status != 'Cancelled'"}, or edit or delete.`},
		PropertySpec{Key: "rowActionIcons", Label: "Row button icons", Type: "json", Group: "Behaviour", Default: nil,
			Help: `The Lucide icon a row button shows before its label, by its ID: {"approve": "badge-check"}, or edit or delete.`},
	)
}

// Arranges reports whether the view chooses or orders rows, so that the rows it is
// given are not simply the rows it shows.
func (t TableView) Arranges() bool {
	return t.SortBy != "" || t.FilterBy != "" || t.FilterFrom != "" || t.SearchBox != "" || t.Where != "" || t.Limit > 0 || t.GroupBy != ""
}

// tableViewProblem says what is wrong with one of a table's view properties that
// holds an object or rules, when key is one.
func tableViewProblem(typeName, key string, value any) (string, bool) {
	var err error
	switch {
	case (typeName == "stat" || typeName == "chart") && key == "format":
		_, err = ParseValueFormat(Props{"format": value}, "format")
	case typeName == "chart" && key == "series":
		_, err = ParseChartSeries(value)
	case typeName != "table":
		return "", false
	}
	if err != nil {
		return err.Error(), true
	}
	if typeName != "table" {
		return "", true
	}
	switch key {
	case "columnFormats":
		_, err = ParseCellFormats(value)
	case "highlight":
		_, err = ParseHighlightRules(value)
	case "rowActionsSet":
		_, err = jsonObject(value, key, `{"done": {"status": "'Done'"}}`)
	case "rowActionsShowWhen":
		_, err = jsonObject(value, key, `{"cancel": "status != 'Cancelled'"}`)
	case "rowActionIcons":
		_, err = ParseRowButtons(Props{"rowActions": []any{}, "rowActionIcons": value})
		if err != nil && strings.Contains(err.Error(), "is not a row button") {
			err = nil // the buttons are other properties, which the table's own read checks
		}
	default:
		return "", false
	}
	if err != nil {
		return err.Error(), true
	}
	return "", true
}

// TableViewProps are the properties a table bound to rows takes from a database
// table's: an importer carries them across once it binds the table's rows.
var TableViewProps = []string{"sortBy", "sortDesc", "filterBy", "filterOp", "filterValue", "filterValueFrom", "filterEmpty",
	"filterEmptyText", "searchBox", "rowLimit", "rowDelete", "rowEdit", "rowToggle", "where", "highlight", "columnFormats",
	"rowActions", "rowActionsSet", "rowActionsShowWhen", "rowActionIcons", "groupBy", "groupByPeriod", "groupTotal"}

// DataExpressions works out the expressions of a running view's tables. The package
// that connects data files sets it, so a view without them links no expression
// language, and its tables' where and highlight hold for every row.
var DataExpressions Expressions
