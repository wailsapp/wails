package datasource_test

import (
	"strings"
	"testing"
	"time"
)

const loanData = `{"version": 1, "name": "Loan", "table": "loan", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "title", "name": "Title", "type": "string"},
  {"id": "out_on", "name": "OutOn", "type": "time", "label": "Out on", "default": "today"},
  {"id": "due", "name": "Due", "type": "time", "required": true, "default": "out_on + 14d"}],
  "samples": [{"title": "Dune", "out_on": "2026-12-03"}], "seed": true}`

// A loan saved from a form that leaves Due empty is due 14 days after it went out, in
// the app as on the canvas, and the required Due does not refuse it: Save fills the
// date before its checks run.
func TestALoanIsDueTwoWeeksAfterItGoesOutEverywhere(t *testing.T) {
	today := pinToday(t)
	files := viewFiles(`{"version": 1, "name": "Loans", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Loans", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "loans", "type": "data-source", "props": {"object": "loan", "order": "title"}},
    {"id": "list", "type": "table", "props": {"columns": ["Title", "OutOn", "Due"]}, "bindings": {"rows": {"source": "loans.rows", "mode": "oneWay"}}},
    {"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "loans.save"}, "children": [
      {"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "loans.current.title", "mode": "twoWay"}}},
      {"id": "lend", "type": "button", "props": {"label": "Lend", "buttonType": "submit"}}
    ]}
  ]}}]}`, map[string]string{"loan": loanData})
	sameTable(t, "the sample", tableInApp(t, files, "app.view.json").table("list"), tableOnCanvas(t, files, "app.view.json", "list", nil), "Dune | 2026-12-03 | 2026-12-17\n")

	w := tableInApp(t, files, "app.view.json")
	w.typeInto("title", "Emma")
	w.press("lend")
	want := "Dune | 2026-12-03 | 2026-12-17\nEmma | " + today.Format(time.DateOnly) + " | " + today.AddDate(0, 0, 14).Format(time.DateOnly) + "\n"
	w.until("the loan to be saved", func() bool { return strings.Contains(w.table("list").String(), "Emma") })
	if got := w.table("list").String(); got != want {
		t.Fatalf("after lending Emma:\n%s\nwant:\n%s\nerrors %v", got, want, w.actionErrors())
	}
}
