package viewdoc

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeExpressions works out the few expressions these tests use, so viewdoc's tests
// need no expression language: "field op value" with = != < > and a trailing number,
// or "field", true when the field reads yes.
type fakeExpressions struct{}

func (fakeExpressions) Eval(expression string, field func(string) (string, bool)) (any, error) {
	for _, op := range []string{"!=", ">=", "<=", "=", "<", ">"} {
		left, right, found := strings.Cut(expression, " "+op+" ")
		if !found {
			continue
		}
		value, _ := field(FieldOf(left))
		right = strings.Trim(strings.TrimSpace(right), `'"`)
		if other, ok := field(FieldOf(right)); ok {
			right = other
		}
		a, errA := strconv.ParseFloat(value, 64)
		b, errB := strconv.ParseFloat(right, 64)
		if errA != nil || errB != nil {
			switch op {
			case "=":
				return value == right, nil
			case "!=":
				return value != right, nil
			}
			return nil, fmt.Errorf("not numbers")
		}
		return map[string]bool{"!=": a != b, ">=": a >= b, "<=": a <= b, "=": a == b, "<": a < b, ">": a > b}[op], nil
	}
	if strings.HasPrefix(expression, "'") {
		return strings.Trim(expression, "'"), nil
	}
	if number, err := strconv.ParseFloat(expression, 64); err == nil {
		return number, nil
	}
	value, ok := field(FieldOf(expression))
	if !ok {
		return nil, fmt.Errorf("no field %s", expression)
	}
	return value == "true", nil
}

func tableNode(t *testing.T, props string) *Node {
	t.Helper()
	var node Node
	text := `{"id": "stock", "type": "table", "props": ` + props + `, "bindings": {"rows": {"source": "products.rows"}}}`
	if err := json.Unmarshal([]byte(text), &node); err != nil {
		t.Fatal(err)
	}
	return &node
}

var stockRows = []map[string]string{
	{"name": "Cable", "qty": "12", "price": "4.5", "reorder": "20", "status": "Open"},
	{"name": "Mouse", "qty": "35", "price": "12", "reorder": "10", "status": "Done"},
	{"name": "Hub", "qty": "0", "price": "19.99", "reorder": "5", "status": "Open"},
	{"name": "adapter", "qty": "4", "price": "1234.5", "reorder": "8", "status": "Cancelled"},
}

func names(view TableView, rows []map[string]string, filter, search string) []string {
	var shown []string
	for _, at := range view.Rows(len(rows), func(row int, name string) (string, bool) { value, ok := rows[row][name]; return value, ok }, filter, search, fakeExpressions{}) {
		shown = append(shown, rows[at]["name"])
	}
	return shown
}

func TestTableViewSortsFiltersAndLimitsRows(t *testing.T) {
	for _, test := range []struct {
		props, filter, search, want string
	}{
		{`{"columns": ["Name"]}`, "", "", "Cable Mouse Hub adapter"},
		{`{"columns": ["Name"], "sortBy": "Name"}`, "", "", "adapter Cable Hub Mouse"},
		{`{"columns": ["Name"], "sortBy": "qty", "sortDesc": true}`, "", "", "Mouse Cable adapter Hub"},
		{`{"columns": ["Name"], "sortBy": "price", "rowLimit": 2}`, "", "", "Cable Mouse"},
		{`{"columns": ["Name"], "filterBy": "status", "filterValue": "open"}`, "", "", "Cable Hub"},
		{`{"columns": ["Name"], "filterBy": "qty", "filterOp": "atLeast", "filterValue": "12"}`, "", "", "Cable Mouse"},
		{`{"columns": ["Name"], "filterBy": "status", "filterOp": "notEquals", "filterValue": "Done"}`, "", "", "Cable Hub adapter"},
		{`{"columns": ["Name"], "where": "qty < reorder"}`, "", "", "Cable Hub adapter"},
		{`{"columns": ["Name"], "where": "qty < reorder", "sortBy": "qty"}`, "", "", "Hub adapter Cable"},
		// filterValueFrom follows a control; empty, it shows every row, or none.
		{`{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick"}`, "Done", "", "Mouse"},
		{`{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick"}`, "", "", "Cable Mouse Hub adapter"},
		{`{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick", "filterEmpty": "none"}`, "", "", ""},
		{`{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick", "filterEmpty": "none"}`, "Open", "", "Cable Hub"},
		// A search reads the columns the table shows.
		{`{"columns": ["Name", "Status"], "searchBox": "find"}`, "", "ca", "Cable adapter"},
		{`{"columns": ["Name"], "searchBox": "find"}`, "", "open", ""},
	} {
		view, issues := ReadTableView(tableNode(t, test.props))
		if len(issues) > 0 {
			t.Fatalf("%s: %v", test.props, issues)
		}
		if got := strings.Join(names(view, stockRows, test.filter, test.search), " "); got != test.want {
			t.Errorf("%s with %q, %q: %q, want %q", test.props, test.filter, test.search, got, test.want)
		}
	}
}

func TestTableViewSaysWhyItIsEmpty(t *testing.T) {
	view, _ := ReadTableView(tableNode(t, `{"columns": ["Name"], "filterBy": "invoice", "filterValueFrom": "pick", "filterEmpty": "none", "filterEmptyText": "Choose an invoice", "emptyText": "No lines"}`))
	if got := view.Empty(""); got != "Choose an invoice" {
		t.Errorf("empty control: %q", got)
	}
	if got := view.Empty("7"); got != "No lines" {
		t.Errorf("chosen: %q", got)
	}
}

func TestCellFormatsAreBritish(t *testing.T) {
	now := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	format := func(spec any) CellFormat {
		formats, err := ParseCellFormats(map[string]any{"value": spec})
		if err != nil {
			t.Fatal(err)
		}
		return formats["value"]
	}
	for _, test := range []struct {
		spec       any
		value, out string
	}{
		{"number", "1234.5", "1,234.5"},
		{"number", "1234567.891", "1,234,567.89"},
		{"number", "-0.004", "0"},
		{"number", "2.5", "2.5"},
		{map[string]any{"format": "number", "decimals": 0.0}, "2.5", "3"},
		{map[string]any{"format": "number", "decimals": 0.0}, "-2.5", "-3"},
		{"currency", "1234.5", "£1,234.50"},
		{"currency", "-3", "-£3.00"},
		{map[string]any{"format": "currency", "currency": "€"}, "9.999", "€10.00"},
		{"percent", "0.25", "25%"},
		{"percent", "0.1234", "12.3%"},
		{map[string]any{"format": "number", "suffix": " kg", "decimals": 1.0}, "3", "3.0 kg"},
		{"currency", "not a number", "not a number"},
		{"currency", "", ""},
		{"short", "2027-01-05", "5 Jan 2027"},
		{"short", "2027-01-05T09:00:00Z", "5 Jan 2027, 09:00"},
		{"long", "2027-01-05", "Tuesday 5 January 2027"},
		{"time", "2027-01-05 09:30", "09:30"},
		{"iso", "2027-01-05", "2027-01-05"},
		{"relative", "2027-01-05", "today"},
		{"relative", "2027-01-06", "tomorrow"},
		{"relative", "2027-01-02", "3 days ago"},
		{"relative", "2027-01-26", "in 3 weeks"},
		{"short", "soon", "soon"},
	} {
		if got := format(test.spec).Show(test.value, now); got != test.out {
			t.Errorf("%v of %q: %q, want %q", test.spec, test.value, got, test.out)
		}
	}
	for value, want := range map[string]string{
		`{"a": "money"}`: `"money" is not a format`,
		`{"a": {"format": "number", "decimals": 11}}`:  "decimals is a whole number from 0 to 10",
		`{"a": {"format": "date"}}`:                    `"date" is not a format`,
		`{"a": {"format": "number", "currency": "$"}}`: "currency is the symbol of the currency format",
		`["currency"]`: "columnFormats is an object",
	} {
		if _, err := ParseCellFormats(value); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", value, err, want)
		}
	}
}

// TestHighlightRulesReadAndRefuseByPath is the earlier editor's, ported: the property reads as
// rules, a tone is a warning unless it says, and what is wrong is named by its place.
func TestHighlightRulesReadAndRefuseByPath(t *testing.T) {
	rules, err := ParseHighlightRules([]any{map[string]any{"where": "quantity < 5"}, map[string]any{"where": "quantity = 0", "tone": "Danger", "label": " Out "}})
	if err != nil || len(rules) != 2 || rules[0].Tone != ToneWarning || rules[1].Tone != ToneDanger || rules[1].Label != "Out" || rules[0].Description() != "Warning" {
		t.Fatalf("rules %+v %v", rules, err)
	}
	for want, value := range map[string]any{
		"highlight is a list of rules":                                          7.0,
		`highlight[1].tone "red" is not one of warning, danger, success, muted`: []any{map[string]any{"where": "a"}, map[string]any{"where": "b", "tone": "red"}},
		"highlight[0].colour is not a rule field":                               []any{map[string]any{"where": "a", "colour": "red"}},
		"highlight[0] is not a rule":                                            []any{"quantity < 5"},
		"highlight[0] has no where":                                             []any{map[string]any{"tone": "danger"}},
	} {
		if _, err := ParseHighlightRules(value); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", value, err, want)
		}
	}
}

func TestRowButtonsReadFromTheTable(t *testing.T) {
	view, issues := ReadTableView(tableNode(t, `{"columns": ["Name"], "rowEdit": true, "rowDelete": true,
		"rowActions": ["Mark done", "cancel = Cancel"],
		"rowActionsSet": {"markDone": {"Status": "'Done'", "done_on": "'2027-01-05'"}},
		"rowActionsShowWhen": {"cancel": "status != 'Cancelled'", "delete": "qty = 0"}}`))
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	var got []string
	for _, b := range view.Buttons {
		got = append(got, fmt.Sprintf("%s:%s:%s:%v:%s", b.ID, b.Label, b.Kind, b.Set, b.ShowWhen))
	}
	want := []string{"edit:Edit:edit:map[]:", "delete:Delete:delete:map[]:qty = 0", "markDone:Mark done:custom:map[doneOn:'2027-01-05' status:'Done']:", "cancel:Cancel:custom:map[]:status != 'Cancelled'"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("buttons:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	read := func(row map[string]string) func(string) (string, bool) {
		return func(name string) (string, bool) { value, ok := row[name]; return value, ok }
	}
	if view.Buttons[3].Shows(read(stockRows[3]), fakeExpressions{}) || !view.Buttons[3].Shows(read(stockRows[0]), fakeExpressions{}) {
		t.Error("cancel shows on the wrong rows")
	}
	writes, err := view.Buttons[2].Writes(read(stockRows[0]), fakeExpressions{})
	if err != nil || writes["status"] != "Done" || writes["doneOn"] != "2027-01-05" {
		t.Fatalf("mark done writes %v, %v", writes, err)
	}
	for props, want := range map[string]string{
		`{"rowActionsSet": {"nope": {"a": "1"}}}`:                  "nope is not a row button",
		`{"rowActions": ["Open", "open = Again"]}`:                 "two row buttons are called open",
		`{"rowActions": ["Open"], "rowActionsShowWhen": "status"}`: "rowActionsShowWhen is an object",
		`{"columnFormats": {"a": "money"}}`:                        "is not a format",
	} {
		if _, issues := ReadTableView(tableNode(t, props)); len(issues) == 0 || !strings.Contains(issues[0].Message, want) {
			t.Errorf("%s: %v, want %q", props, issues, want)
		}
	}
}

// compileTable compiles a window holding one bound table, as the canvas shows it.
func compileTable(t *testing.T, props string, options RenderOptions) map[string]*fluidui.Widget {
	t.Helper()
	window := &Window{Width: 800, Height: 600, Root: &Node{ID: "root", Type: "column", Children: []*Node{tableNode(t, props)}}}
	options.Design = true
	if options.BoundRows == nil {
		options.BoundRows = map[string][]map[string]string{"products.rows": stockRows}
	}
	widgets, _, err := BuildWidgetsWithOptions(window, "", options)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*fluidui.Widget{}
	for _, w := range widgets {
		byID[w.ID] = w
	}
	return byID
}

func cellsOf(byID map[string]*fluidui.Widget, columns int) []string {
	var rows []string
	table := WidgetID("stock")
	for row := 1; ; row++ {
		if byID[fmt.Sprintf("%s::row%d", table, row)] == nil {
			return rows
		}
		var cells []string
		for col := range columns {
			if cell := byID[fmt.Sprintf("%s::row%d::cell%d", table, row, col)]; cell != nil {
				cells = append(cells, cell.Text)
			}
		}
		rows = append(rows, strings.Join(cells, " | "))
	}
}

func TestTheCanvasShowsABoundTableThroughItsView(t *testing.T) {
	byID := compileTable(t, `{"columns": ["Name", "Price"], "sortBy": "price", "sortDesc": true, "where": "qty > 0",
		"columnFormats": {"price": "currency"}, "rowDelete": true, "rowActionsShowWhen": {"delete": "qty < 10"},
		"highlight": [{"where": "qty < reorder", "tone": "warning", "label": "Low stock"}]}`, RenderOptions{Expressions: fakeExpressions{}})
	if got, want := strings.Join(cellsOf(byID, 2), "\n"), "adapter | £1,234.50\nMouse | £12.00\nCable | £4.50"; got != want {
		t.Fatalf("rows:\n%s\nwant:\n%s", got, want)
	}
	table := WidgetID("stock")
	if row := byID[table+"::row1"]; row.Accessibility == nil || row.Accessibility.Description != "Low stock" || byID[table+"::row1::bar"] == nil {
		t.Errorf("adapter is not highlighted: %+v", row.Accessibility)
	}
	if byID[table+"::row2::bar"] != nil || byID[table+"::row2"].Accessibility != nil {
		t.Error("Mouse has plenty, and is highlighted")
	}
	if b := byID[table+"::row1::button-delete"]; b == nil || b.Kind != fluidui.ButtonKind || b.Text != "Delete" {
		t.Errorf("adapter has no Delete: %+v", b)
	}
	if b := byID[table+"::row2::button-delete"]; b == nil || b.Kind == fluidui.ButtonKind {
		t.Errorf("Mouse shows Delete, or loses its room: %+v", b)
	}
	if byID[table+"::row0::button-delete"] == nil {
		t.Error("the heading keeps no room for Delete")
	}
	for _, id := range []string{table + "::row0::cell0", table + "::row1::cell1"} {
		if byID[id].Flex == nil || byID[id].Flex.Grow != 0 {
			t.Errorf("%s shares the width evenly, not by its column", id)
		}
	}
}

func TestTheCanvasSaysWhyAFilteredTableIsEmpty(t *testing.T) {
	props := `{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick", "filterEmpty": "none", "filterEmptyText": "Choose a status"}`
	byID := compileTable(t, props, RenderOptions{})
	if empty := byID[WidgetID("stock")+"::empty"]; empty == nil || empty.Text != "Choose a status" || len(cellsOf(byID, 1)) != 0 {
		t.Fatalf("empty: %+v, rows %v", empty, cellsOf(byID, 1))
	}
	byID = compileTable(t, props, RenderOptions{TableFilters: map[string]string{"pick": "Done"}})
	if got := cellsOf(byID, 1); strings.Join(got, ",") != "Mouse" {
		t.Fatalf("chosen Done: %v", got)
	}
}

func TestTableCatalogueHasItsViewProperties(t *testing.T) {
	spec, _ := Component("table")
	for _, key := range []string{"where", "columnFormats", "highlight", "rowActions", "rowActionsSet", "rowActionsShowWhen", "filterValueFrom", "filterEmpty", "filterEmptyText", "sortBy", "rowDelete", "rowEdit"} {
		found := false
		for _, field := range RuntimeProps(spec) {
			found = found || field.Key == key
		}
		if !found {
			t.Errorf("a view's table has no %s", key)
		}
	}
	if _, ignored := RuntimeIgnored("table", "source"); !ignored {
		t.Error("a table's database source is a view's")
	}
}

// TestAnUnboundTableSaysItsViewDoesNothing: sortBy and the other properties of a
// table's view work only on rows bound to a data-source's, so a table or list without
// them warns, and one with them, or a constructor.json table with a source, does not.
func TestAnUnboundTableSaysItsViewDoesNothing(t *testing.T) {
	notes := func(n *Node) []string {
		var said []string
		for _, issue := range ValidateNode(n) {
			if issue.Note && strings.Contains(issue.Message, "does nothing until") {
				said = append(said, issue.Property)
			}
		}
		return said
	}
	table := &Node{ID: "stock", Type: "table", Props: map[string]any{"columns": []any{"Name"}, "sortBy": "name", "rowDelete": true, "filterOp": "equals", "rowEdit": false}}
	if got := strings.Join(notes(table), ","); got != "sortBy,rowDelete" {
		t.Errorf("unbound table warns of %q, want sortBy,rowDelete", got)
	}
	list := &Node{ID: "names", Type: "list", Props: map[string]any{"itemColumn": "name", "sortDesc": true}}
	if got := strings.Join(notes(list), ","); got != "itemColumn,sortDesc" {
		t.Errorf("unbound list warns of %q, want itemColumn,sortDesc", got)
	}
	table.Extra = map[string]json.RawMessage{"bindings": json.RawMessage(`{"rows": {"source": "jobs.rows", "mode": "oneWay"}}`)}
	if got := notes(table); len(got) != 0 {
		t.Errorf("bound table warns of %v", got)
	}
	table.Extra, table.Props["source"] = nil, "stock"
	if got := notes(table); len(got) != 0 {
		t.Errorf("a table with a database source warns of %v", got)
	}
}

// TestBoundStatChartAndListReadTheirViews: what each reads of a node, and refuses.
func TestBoundStatChartAndListReadTheirViews(t *testing.T) {
	stat, issues := ReadStatView(&Node{ID: "s", Type: "stat", Props: map[string]any{"aggregate": "average", "column": "Unit price", "currency": "€"}})
	if len(issues) != 0 || stat.Aggregate != AggregateAvg || stat.Column != "unitPrice" || stat.Format.Format != FormatCurrency || stat.Format.Currency != "€" {
		t.Errorf("stat: %+v %v", stat, issues)
	}
	if _, issues := ReadStatView(&Node{ID: "s", Type: "stat", Props: map[string]any{"aggregate": "sum"}}); len(issues) != 1 || issues[0].Property != "column" {
		t.Errorf("a sum of nothing: %v", issues)
	}
	if _, issues := ReadStatView(&Node{ID: "s", Type: "stat", Props: map[string]any{"format": "short"}}); len(issues) != 1 || issues[0].Property != "format" {
		t.Errorf("a stat in a date's format: %v", issues)
	}
	chart, issues := ReadChartView(&Node{ID: "c", Type: "chart", Props: map[string]any{"x": "placed", "bucket": "month",
		"series": []any{"total", map[string]any{"aggregate": "max", "column": "total"}}}})
	if len(issues) != 0 || chart.X != "placed" || len(chart.Series) != 2 || chart.Series[0] != (ChartSeries{Label: "Total", Aggregate: AggregateSum, Column: "total"}) ||
		chart.Series[1].Label != "Largest total" {
		t.Errorf("chart: %+v %v", chart, issues)
	}
	for props, property := range map[string]string{`{"bucket": "year"}`: "bucket", `{"bucket": "day"}`: "bucket", `{"series": [{"aggregate": "sum"}]}`: "series",
		`{"series": [{"aggregate": "median", "column": "qty"}]}`: "series", `{"sort": "size"}`: "sort"} {
		var p map[string]any
		if err := json.Unmarshal([]byte(props), &p); err != nil {
			t.Fatal(err)
		}
		if _, issues := ReadChartView(&Node{ID: "c", Type: "chart", Props: p}); len(issues) == 0 || issues[0].Property != property {
			t.Errorf("%s: %v", props, issues)
		}
	}
	if _, _, issues := ReadListView(&Node{ID: "l", Type: "list"}); len(issues) != 1 || issues[0].Property != "itemColumn" {
		t.Errorf("a list with no field to show: %v", issues)
	}
}

// qtyOverOne is a where of qty > 1.
type qtyOverOne struct{}

func (qtyOverOne) Eval(expression string, field func(string) (string, bool)) (any, error) {
	if expression != "qty > 1" {
		return nil, fmt.Errorf("unknown expression %q", expression)
	}
	text, _ := field("qty")
	qty, err := strconv.ParseFloat(text, 64)
	return err == nil && qty > 1, nil
}

// TestACanvasListOfItsOwnSamplesSortsAndFiltersByFieldsItDoesNotShow: on the canvas a
// list bound to rows with only its own sampleRows to show orders and chooses them by
// fields other than the one it shows, as it does with a data file's rows.
func TestACanvasListOfItsOwnSamplesSortsAndFiltersByFieldsItDoesNotShow(t *testing.T) {
	samples := []any{
		map[string]any{"name": "B", "qty": 2, "state": "open"},
		map[string]any{"name": "A", "qty": 1, "state": "open"},
		map[string]any{"name": "C", "qty": 3, "state": "closed"},
	}
	theme := fluidui.NeutralLight()
	for _, c := range []struct {
		props map[string]any
		want  string
	}{
		{map[string]any{"sortBy": "qty"}, "A,B,C"},
		{map[string]any{"filterBy": "state", "filterValue": "open"}, "B,A"},
		{map[string]any{"where": "qty > 1"}, "B,C"},
	} {
		props := map[string]any{"itemColumn": "name", "sampleRows": samples}
		for key, value := range c.props {
			props[key] = value
		}
		list := &Node{ID: "names", Type: "list", Props: props,
			Extra: map[string]json.RawMessage{"bindings": json.RawMessage(`{"rows": {"source": "jobs.rows", "mode": "oneWay"}}`)}}
		window := &Window{ID: "main", Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
		widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, Theme: &theme, Expressions: qtyOverOne{}})
		if err != nil {
			t.Fatal(err)
		}
		var shown []string
		for i := 0; ; i++ {
			item := findWidget(widgets, fmt.Sprintf("%s::item%d", WidgetID("names"), i))
			if item == nil {
				break
			}
			shown = append(shown, item.Text)
		}
		if got := strings.Join(shown, ","); got != c.want {
			t.Errorf("%v shows %s, want %s", c.props, got, c.want)
		}
	}
}
