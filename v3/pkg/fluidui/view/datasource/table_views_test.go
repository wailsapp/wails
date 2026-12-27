package datasource_test

import (
	"fmt"
	"strings"
	"testing"
)

// The jobs a team keeps: a name, how many are in stock against when to reorder, a
// price, a status and when each was last done. Hub has none, adapter and Cable are
// below their reorder level and Mouse has plenty.
const jobData = `{
  "version": 1, "name": "Job", "table": "job",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true},
    {"id": "qty", "name": "Qty", "type": "float64"},
    {"id": "reorder", "name": "Reorder", "type": "float64"},
    {"id": "price", "name": "Price", "type": "float64"},
    {"id": "status", "name": "Status", "type": "string"},
    {"id": "times", "name": "Times", "type": "int"},
    {"id": "urgent", "name": "Urgent", "type": "bool"}
  ],
  "computed": [{"id": "value", "name": "Value", "expr": "round(qty * price, 2)"}],
  "samples": [
    {"name": "Cable", "qty": 12, "reorder": 20, "price": 4.5, "status": "Open", "times": 1, "urgent": true},
    {"name": "Mouse", "qty": 35, "reorder": 10, "price": 12, "status": "Done", "times": 0, "urgent": false},
    {"name": "Hub", "qty": 0, "reorder": 5, "price": 19.99, "status": "Open", "times": 4, "urgent": false},
    {"name": "adapter", "qty": 4, "reorder": 8, "price": 1234.5, "status": "Cancelled", "times": 2, "urgent": false}
  ],
  "seed": true
}`

// jobView is a window with the jobs' data-source, a search field, a status select
// and a toaster, around a table whose properties are given.
func jobView(table string) string {
	return `{"version": 1, "name": "Jobs", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Jobs", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
    {"id": "jobs", "type": "data-source", "props": {"object": "job", "order": "name"}},
    {"id": "find", "type": "search", "props": {"placeholder": "Find"}},
    {"id": "pick", "type": "input", "props": {"placeholder": "Status"}},
    {"id": "stock", "type": "table", "props": ` + table + `, "bindings": {"rows": {"source": "jobs.rows", "mode": "oneWay"}}},
    {"id": "toasts", "type": "toaster"}
  ]}}]}`
}

// tableCase checks that a table shows want both in the app and on the canvas.
func tableCase(t *testing.T, table string, filters map[string]string, want string) *window {
	t.Helper()
	files := viewFiles(jobView(table), map[string]string{"job": jobData})
	w := tableInApp(t, files, "app.view.json")
	for id, value := range filters {
		w.choose(id, value)
	}
	sameTable(t, table, w.table("stock"), tableOnCanvas(t, files, "app.view.json", "stock", filters), want)
	return w
}

func TestATableShowsItsDataSourcesRowsAlikeEverywhere(t *testing.T) {
	tableCase(t, `{"columns": ["Name", "Qty", "Price", "Value"]}`, nil,
		"adapter | 4 | 1234.5 | 4938\nCable | 12 | 4.5 | 54\nHub | 0 | 19.99 | 0\nMouse | 35 | 12 | 420\n")
}

func TestATableSortsAlikeEverywhere(t *testing.T) {
	tableCase(t, `{"columns": ["Name", "Qty"], "sortBy": "qty", "sortDesc": true}`, nil,
		"Mouse | 35\nCable | 12\nadapter | 4\nHub | 0\n")
	tableCase(t, `{"columns": ["Name", "Value"], "sortBy": "Value"}`, nil,
		"Hub | 0\nCable | 54\nMouse | 420\nadapter | 4938\n")
}

func TestATableFiltersAlikeEverywhere(t *testing.T) {
	tableCase(t, `{"columns": ["Name"], "filterBy": "status", "filterValue": "Open"}`, nil, "Cable\nHub\n")
	tableCase(t, `{"columns": ["Name"], "where": "qty < reorder and status != 'Cancelled'"}`, nil, "Cable\nHub\n")
	tableCase(t, `{"columns": ["Name"], "where": "value > 100"}`, nil, "adapter\nMouse\n")
}

func TestATableFollowsAControlAlikeEverywhere(t *testing.T) {
	props := `{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick", "filterEmpty": "none", "filterEmptyText": "Choose a status"}`
	tableCase(t, props, nil, "empty: Choose a status\n")
	w := tableCase(t, props, map[string]string{"pick": "Done"}, "Mouse\n")
	w.choose("pick", "open")
	if got := w.table("stock").String(); got != "Cable\nHub\n" {
		t.Errorf("chose open: %s", got)
	}
	tableCase(t, `{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick"}`, nil, "adapter\nCable\nHub\nMouse\n")
	tableCase(t, `{"columns": ["Name", "Status"], "searchBox": "find"}`, map[string]string{"find": "ca"}, "adapter | Cancelled\nCable | Open\n")
}

func TestATableFormatsAndHighlightsAlikeEverywhere(t *testing.T) {
	tableCase(t, `{"columns": ["Name", "Price", "Value"], "columnFormats": {"price": "currency", "value": {"format": "number", "decimals": 0}},
		"highlight": [{"where": "qty = 0", "tone": "danger", "label": "Out of stock"}, {"where": "qty < reorder", "label": "Low stock"}]}`, nil,
		"adapter | £1,234.50 | 4,938 (Low stock)\nCable | £4.50 | 54 (Low stock)\nHub | £19.99 | 0 (Out of stock)\nMouse | £12.00 | 420\n")
}

func TestRowButtonsShowAlikeEverywhere(t *testing.T) {
	tableCase(t, `{"columns": ["Name"], "rowEdit": true, "rowDelete": true, "rowActions": ["Mark done", "cancel = Cancel"],
		"rowActionsSet": {"markDone": {"status": "'Done'"}, "cancel": {"status": "'Cancelled'"}},
		"rowActionsShowWhen": {"markDone": "status = 'Open'", "cancel": "status != 'Cancelled'", "delete": "qty = 0"}}`, nil,
		"adapter [Edit]\nCable [Edit, Mark done, Cancel]\nHub [Edit, Delete, Mark done, Cancel]\nMouse [Edit, Cancel]\n")
}

// TestRowButtonsWriteThroughTheDataSource: a button that sets a field saves the row
// through its data-source, so the table shows the change, and the buttons it shows
// follow; delete removes the row.
func TestRowButtonsWriteThroughTheDataSource(t *testing.T) {
	w := tableCase(t, `{"columns": ["Name", "Status", "Times"], "rowDelete": true, "rowActions": ["Mark done"],
		"rowActionsSet": {"markDone": {"status": "'Done'", "times": "times + 1"}}, "rowActionsShowWhen": {"markDone": "status = 'Open'"}}`, nil,
		"adapter | Cancelled | 2 [Delete]\nCable | Open | 1 [Delete, Mark done]\nHub | Open | 4 [Delete, Mark done]\nMouse | Done | 0 [Delete]\n")
	w.pressRow("stock", 1, "markDone")
	w.until("Cable done", func() bool { return strings.Contains(w.table("stock").String(), "\nCable | Done | 2 [Delete]\n") })
	w.pressRow("stock", 2, "delete")
	w.until("Hub deleted", func() bool {
		return w.table("stock").String() == "adapter | Cancelled | 2 [Delete]\nCable | Done | 2 [Delete]\nMouse | Done | 0 [Delete]\n"
	})
}

// TestRowToggleWritesTheRow: rowToggle shows a yes or no field as a tick box, which
// writes the row when pressed.
func TestRowToggleWritesTheRow(t *testing.T) {
	w := tableCase(t, `{"columns": ["Name", "Urgent"], "rowToggle": true, "sortBy": "name"}`, nil,
		"adapter | [ ]\nCable | [x]\nHub | [ ]\nMouse | [ ]\n")
	w.pressCell("stock", 0, 1)
	w.until("adapter urgent", func() bool { return strings.HasPrefix(w.table("stock").String(), "adapter | [x]\n") })
}

// TestRowEditPutsTheRowInTheForm: Edit makes the row the data-source's current
// record, which a form edits.
func TestRowEditPutsTheRowInTheForm(t *testing.T) {
	files := viewFiles(strings.Replace(jobView(`{"columns": ["Name"], "rowEdit": true}`), `{"id": "toasts", "type": "toaster"}`,
		`{"id": "name", "type": "input", "bindings": {"value": {"source": "jobs.current.name", "mode": "twoWay"}}}, {"id": "toasts", "type": "toaster"}`, 1),
		map[string]string{"job": jobData})
	w := tableInApp(t, files, "app.view.json")
	w.pressRow("stock", 3, "edit")
	w.until("Mouse in the form", func() bool { return w.text("name") == "Mouse" })
}

// The names a team keeps, some starting with a capital and some without, which a
// data-source orders as the database does, ignoring case, both by a field and by a
// value computed from one.
const nameData = `{
  "version": 1, "name": "Tag", "table": "tag",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string"}
  ],
  "computed": [{"id": "shown", "name": "Shown", "expr": "name"}],
  "samples": [{"name": "banana"}, {"name": "Apple"}, {"name": "cherry"}, {"name": "Date"}, {"name": "apricot"}],
  "seed": true
}`

func TestADataSourceOrdersTextIgnoringCaseAlikeEverywhere(t *testing.T) {
	for _, order := range []string{"name", "shown", "-name", "-shown"} {
		files := viewFiles(fmt.Sprintf(`{"version": 1, "name": "Tags", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Tags", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "tags", "type": "data-source", "props": {"object": "tag", "order": %q}},
    {"id": "stock", "type": "table", "props": {"columns": ["Name"]}, "bindings": {"rows": {"source": "tags.rows", "mode": "oneWay"}}}
  ]}}]}`, order), map[string]string{"tag": nameData})
		want := "Apple\napricot\nbanana\ncherry\nDate\n"
		if strings.HasPrefix(order, "-") {
			want = "Date\ncherry\nbanana\napricot\nApple\n"
		}
		sameTable(t, "order "+order, tableInApp(t, files, "app.view.json").table("stock"), tableOnCanvas(t, files, "app.view.json", "stock", nil), want)
	}
}

// A table whose filter follows a control with no value to follow, such as another
// table, shows no rows while filterEmpty is none, as its filter is empty. The app
// said its emptyText then, as if the filter held something, where the canvas said
// its filterEmptyText: both say the prompt, as they do for an empty control, and
// the empty text once a control's filter keeps nothing.
func TestATableWithAnEmptyFilterSaysItsPromptAlikeEverywhere(t *testing.T) {
	props := `{"columns": ["Name"], "filterBy": "status", "filterValueFrom": "pick", "filterEmpty": "none", "filterEmptyText": "Choose a status", "emptyText": "No jobs"}`
	view := strings.Replace(jobView(props), `{"id": "pick", "type": "input", "props": {"placeholder": "Status"}}`, `{"id": "pick", "type": "heading", "props": {"text": "Status"}}`, 1)
	files := viewFiles(view, map[string]string{"job": jobData})
	sameTable(t, "a filter with nothing to follow", tableInApp(t, files, "app.view.json").table("stock"), tableOnCanvas(t, files, "app.view.json", "stock", nil), "empty: Choose a status\n")
	w := tableCase(t, props, nil, "empty: Choose a status\n")
	w.choose("pick", "Nothing")
	if got := w.table("stock").String(); got != "empty: No jobs\n" {
		t.Errorf("a filter that keeps nothing: %s", got)
	}
	tableCase(t, props, map[string]string{"pick": "Nothing"}, "empty: No jobs\n")
}
