package datasource_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// The invoices a business sends, each due on a day of a month and paid or not.
// Their due dates are this year's, so the quarters and months they fall in read
// the same whenever the test runs.
func invoiceData(year int) string {
	return fmt.Sprintf(`{
  "version": 1, "name": "Invoice", "table": "invoice",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "customer", "name": "Customer", "type": "string"},
    {"id": "amount", "name": "Amount", "type": "float64"},
    {"id": "status", "name": "Status", "type": "string"},
    {"id": "due", "name": "Due", "type": "time"}
  ],
  "samples": [
    {"customer": "Acme", "amount": 120, "status": "Paid", "due": "%[1]d-01-15"},
    {"customer": "Birch", "amount": 80.5, "status": "Open", "due": "%[1]d-02-03"},
    {"customer": "Cedar", "amount": 300, "status": "Open", "due": "%[1]d-04-20"},
    {"customer": "Delta", "amount": 45, "status": "Paid", "due": "%[1]d-05-02"},
    {"customer": "Elm", "amount": 10, "status": "Open"}
  ],
  "seed": true
}`, year)
}

// invoiceView is a window with the invoices' data-source around a table whose
// properties are given.
func invoiceView(table string) string {
	return `{"version": 1, "name": "Invoices", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Invoices", "width": 600, "height": 720,
  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
    {"id": "invoices", "type": "data-source", "props": {"object": "invoice", "order": "customer"}},
    {"id": "find", "type": "search", "props": {"placeholder": "Find"}},
    {"id": "book", "type": "table", "props": ` + table + `, "bindings": {"rows": {"source": "invoices.rows", "mode": "oneWay"}}}
  ]}}]}`
}

// groupCase checks that a grouped table shows want both in the app and on the canvas.
func groupCase(t *testing.T, table string, filters map[string]string, want string) {
	t.Helper()
	files := viewFiles(invoiceView(table), map[string]string{"invoice": invoiceData(time.Now().Year())})
	w := tableInApp(t, files, "app.view.json")
	for id, value := range filters {
		w.choose(id, value)
	}
	sameTable(t, table, w.table("book"), tableOnCanvas(t, files, "app.view.json", "book", filters), want)
}

func TestATableGroupsItsRowsByAFieldAlikeEverywhere(t *testing.T) {
	groupCase(t, `{"columns": ["Customer", "Amount"], "groupBy": "status"}`, nil,
		"## Paid · 2 invoices\nAcme | 120\nDelta | 45\n## Open · 3 invoices\nBirch | 80.5\nCedar | 300\nElm | 10\n")
}

func TestAGroupTotalsAFieldInItsFormatAlikeEverywhere(t *testing.T) {
	groupCase(t, `{"columns": ["Customer"], "groupBy": "status", "groupTotal": "amount", "columnFormats": {"amount": "currency"}}`, nil,
		"## Paid · 2 invoices · £165.00\nAcme\nDelta\n## Open · 3 invoices · £390.50\nBirch\nCedar\nElm\n")
}

func TestATableGroupsDatesByMonthAndQuarterAlikeEverywhere(t *testing.T) {
	year := time.Now().Year()
	groupCase(t, `{"columns": ["Customer"], "sortBy": "due", "groupBy": "due", "groupByPeriod": "quarter"}`, nil,
		fmt.Sprintf("## Q1 %[1]d · 2 invoices\nAcme\nBirch\n## Q2 %[1]d · 2 invoices\nCedar\nDelta\n## No date · 1 invoice\nElm\n", year))
	groupCase(t, `{"columns": ["Customer"], "sortBy": "due", "groupBy": "due", "groupByPeriod": "month"}`, nil,
		fmt.Sprintf("## January %[1]d · 1 invoice\nAcme\n## February %[1]d · 1 invoice\nBirch\n## April %[1]d · 1 invoice\nCedar\n## May %[1]d · 1 invoice\nDelta\n## No date · 1 invoice\nElm\n", year))
}

func TestAGroupCountsOnlyTheRowsASearchKeepsAlikeEverywhere(t *testing.T) {
	groupCase(t, `{"columns": ["Customer"], "groupBy": "status", "searchBox": "find"}`, map[string]string{"find": "l"},
		"## Paid · 1 invoice\nDelta\n## Open · 1 invoice\nElm\n")
}

func TestARowLimitKeepsTheFirstRowsOnceGroupedAlikeEverywhere(t *testing.T) {
	groupCase(t, `{"columns": ["Customer"], "groupBy": "status", "rowLimit": 3}`, nil,
		"## Paid · 2 invoices\nAcme\nDelta\n## Open · 1 invoice\nBirch\n")
}

func TestAListGroupsItsRowsAlikeEverywhere(t *testing.T) {
	files := viewFiles(jobsWith(bound("names", "list", `{"itemColumn": "name", "sortBy": "name", "groupBy": "status", "groupTotal": "qty"}`)), map[string]string{"job": jobData})
	shownCase(t, files, "list", "names", "## Cancelled · 1 job · 4\nadapter\n## Open · 2 jobs · 12\nCable\nHub\n## Done · 1 job · 35\nMouse\n")
}

func TestARowButtonShowsItsIconAlikeEverywhere(t *testing.T) {
	table := `{"columns": ["Name"], "rowActions": ["markDone = Done"], "rowActionsSet": {"markDone": {"status": "'Done'"}}, "rowActionIcons": {"markDone": "check"}}`
	files := viewFiles(jobView(table), map[string]string{"job": jobData})
	w := tableInApp(t, files, "app.view.json")
	app, canvas := iconsOf(t, w, files)
	if app != "check check check check" || canvas != app {
		t.Errorf("the Done buttons' icons: %q in the app, %q on the canvas", app, canvas)
	}
}

// iconsOf names the leading icon of each row's Done button, in the app and on the canvas.
func iconsOf(t *testing.T, w *window, files fs.FS) (app, canvas string) {
	t.Helper()
	var inApp, onCanvas []string
	for n := 0; ; n++ {
		button, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:button-markDone", viewdoc.WidgetID("stock"), n))
		if !found {
			break
		}
		inApp = append(inApp, button.Icons.Leading.Name())
	}
	content, err := fs.ReadFile(files, "app.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", project.Windows[0].Root), Expressions: datalogic.Expressions{}}
	byID := canvasWidgets(t, project.Windows[0], options, "stock")
	for row := 1; byID[fmt.Sprintf("%s::row%d", viewdoc.WidgetID("stock"), row)] != nil; row++ {
		if button := byID[fmt.Sprintf("%s::row%d::button-markDone", viewdoc.WidgetID("stock"), row)]; button != nil {
			onCanvas = append(onCanvas, button.Icons.Leading.Name())
		}
	}
	return strings.Join(inApp, " "), strings.Join(onCanvas, " ")
}

// checkinView is a habit tracker's window: its check-ins, on days counted back from
// today, and a stat of them with props.
func checkinView(props string, daysAgo ...int) fstest.MapFS {
	var samples []string
	for _, ago := range daysAgo {
		samples = append(samples, fmt.Sprintf(`{"day": %q, "done": true}`, time.Now().AddDate(0, 0, -ago).Format(time.DateOnly)))
	}
	samples = append(samples, fmt.Sprintf(`{"day": %q, "done": false}`, time.Now().AddDate(0, 0, -30).Format(time.DateOnly)))
	data := `{"version": 1, "name": "Checkin", "table": "checkin", "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "day", "name": "Day", "type": "time"}, {"id": "done", "name": "Done", "type": "bool"}],
  "samples": [` + strings.Join(samples, ", ") + `], "seed": true}`
	view := `{"version": 1, "name": "Habits", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Habits", "width": 480, "height": 320,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "checkins", "type": "data-source", "props": {"object": "checkin"}},
    {"id": "streak", "type": "stat", "props": ` + props + `, "bindings": {"rows": {"source": "checkins.rows", "mode": "oneWay"}}}
  ]}}]}`
	return viewFiles(view, map[string]string{"checkin": data})
}

func TestAStatCountsAStreakOfDaysAlikeEverywhere(t *testing.T) {
	props := `{"label": "Streak", "aggregate": "streak", "column": "day", "where": "done"}`
	shownCase(t, checkinView(props, 0, 1, 2, 4), "stat", "streak", "label: Streak\nvalue: 3\n")
	// Today has no check-in yet, so the streak still counts up to yesterday.
	shownCase(t, checkinView(props, 1, 2, 4), "stat", "streak", "label: Streak\nvalue: 2\n")
	shownCase(t, checkinView(props, 2, 3), "stat", "streak", "label: Streak\nvalue: 0\n")
}

func TestTheOverdueHighlightMarksTheSameRowsEverywhere(t *testing.T) {
	// Last year's invoices are all past due: only those not paid are overdue.
	table := `{"columns": ["Customer"], "highlight": [{"where": "days(due, now.date) > 0 and status != 'Paid'", "tone": "danger", "label": "Overdue"}]}`
	files := viewFiles(invoiceView(table), map[string]string{"invoice": invoiceData(time.Now().Year() - 1)})
	w := tableInApp(t, files, "app.view.json")
	sameTable(t, table, w.table("book"), tableOnCanvas(t, files, "app.view.json", "book", nil),
		"Acme\nBirch (Overdue)\nCedar (Overdue)\nDelta\nElm\n")
}
