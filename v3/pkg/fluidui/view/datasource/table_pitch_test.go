package datasource_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// What a team spent, seven times over. A row fits on one line in a window as wide as
// the test's, but wraps in a table as narrow as a list is before its first layout.
const spendData = `{
  "version": 1, "name": "Spend", "table": "spend",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "day", "name": "Day", "type": "string"},
    {"id": "description", "name": "Description", "type": "string"},
    {"id": "category", "name": "Category", "type": "string"},
    {"id": "amount", "name": "Amount", "type": "float64"},
    {"id": "paidWith", "name": "PaidWith", "label": "Paid with", "type": "string"},
    {"id": "back", "name": "Back", "type": "bool"}
  ],
  "samples": [
    {"day": "01 Dec", "description": "Station taxi", "category": "Travel", "amount": 18.6, "paidWith": "Cash", "back": false},
    {"day": "02 Dec", "description": "Team lunch", "category": "Meals", "amount": 42, "paidWith": "Company card", "back": false},
    {"day": "03 Dec", "description": "Train fare", "category": "Travel", "amount": 64.2, "paidWith": "Own card", "back": true},
    {"day": "04 Dec", "description": "Printer paper", "category": "Office", "amount": 31.99, "paidWith": "Cash", "back": false},
    {"day": "05 Dec", "description": "Hotel room", "category": "Travel", "amount": 129, "paidWith": "Company card", "back": false},
    {"day": "06 Dec", "description": "Coffee", "category": "Meals", "amount": 12.4, "paidWith": "Own card", "back": false},
    {"day": "07 Dec", "description": "Parking", "category": "Travel", "amount": 22, "paidWith": "Cash", "back": false}
  ],
  "seed": true
}`

// spendView is a window holding a table of what was spent, with a row action that
// only some rows show and a highlight on others.
const spendView = `{"version": 1, "name": "Spend", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Spend", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
    {"id": "spends", "type": "data-source", "props": {"object": "spend", "order": "day"}},
    {"id": "ledger", "type": "table", "props": {
      "columns": ["Day", "Description", "Amount", "Paid with"],
      "highlight": [{"label": "To be paid back", "tone": "warning", "where": "paidWith != 'Company card' and not back"}],
      "rowActions": ["back = Paid back"], "rowActionsSet": {"back": {"back": "true"}},
      "rowActionsShowWhen": {"back": "paidWith != 'Company card' and not back"},
      "rowEdit": true}, "bindings": {"rows": {"source": "spends.rows", "mode": "oneWay"}}}
  ]}}]}`

// rowTops is where each row of a table starts, from the top, and how tall the rows
// are drawn.
type rowTops struct {
	Tops   []float64
	Height float64
}

// pitch is the distance from one row to the next, which a table keeps the same for
// every row. It fails the test when the rows are not evenly spaced.
func (r rowTops) pitch(t *testing.T, where string) float64 {
	t.Helper()
	if len(r.Tops) < 6 {
		t.Fatalf("%s: %d rows shown, want at least 6", where, len(r.Tops))
	}
	pitch := r.Tops[1] - r.Tops[0]
	for i := 2; i < len(r.Tops); i++ {
		if gap := r.Tops[i] - r.Tops[i-1]; math.Abs(gap-pitch) > 0.5 {
			t.Errorf("%s: row %d starts %.1f px below row %d, the rows before it %.1f px apart: %v", where, i+1, gap, i, pitch, r.Tops)
		}
	}
	return pitch
}

// rowsInApp is where the running view draws a table's rows.
func (w *window) rowsInApp(id string) rowTops {
	w.t.Helper()
	list := viewdoc.WidgetID(id) + "::rows"
	var shown rowTops
	for n := 0; ; n++ {
		row, found := w.host.Lookup(fmt.Sprintf("%s:row:%d:row", list, n))
		if !found {
			break
		}
		if !w.host.Visible(row.ID) {
			continue
		}
		bounds, _ := w.host.Bounds(row.ID)
		shown.Tops, shown.Height = append(shown.Tops, bounds.Y), bounds.H
	}
	slices.SortFunc(shown.Tops, cmp.Compare)
	return shown
}

// rowsOnCanvas is where Constructor's canvas draws a table's rows, in a window as wide
// as the running view's.
func rowsOnCanvas(t *testing.T, files fs.FS, name, id string) rowTops {
	t.Helper()
	content, err := fs.ReadFile(files, name)
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	window := project.Windows[0]
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", window.Root), Expressions: datalogic.Expressions{}, Now: time.Now}
	widgets, _, err := viewdoc.BuildWidgetsWithOptions(window, "", options)
	must(t, err)
	canvas := fluidui.NewUI()
	t.Cleanup(canvas.Close)
	renderer, err := testrender.New(600, 560, 1, fluidui.NeutralLight())
	must(t, err)
	t.Cleanup(func() { renderer.Close() })
	canvas.MeasureWidget = renderer.MeasureWidget
	must(t, canvas.AddWidgets(widgets...))
	must(t, canvas.Layout(fluidui.Rect{W: 600, H: 560}))
	var shown rowTops
	table := viewdoc.WidgetID(id)
	for row := 1; ; row++ {
		w, found := canvas.Lookup(fmt.Sprintf("%s::row%d", table, row))
		if !found {
			break
		}
		bounds, _ := canvas.Bounds(w.ID)
		shown.Tops, shown.Height = append(shown.Tops, bounds.Y), bounds.H
	}
	return shown
}

// A running view draws a table's rows one row apart, as far apart as a row and its
// divider are tall, however many rows there are and however narrow the list was
// before its first layout. Rows measured at that stand-in width wrapped, and kept the
// height they had there.
func TestTableRowsSitOneRowApartInTheApp(t *testing.T) {
	files := viewFiles(spendView, map[string]string{"spend": spendData})
	w := tableInApp(t, files, "app.view.json")
	w.until("six rows", func() bool { return len(w.rowsInApp("ledger").Tops) >= 6 })
	rows := w.rowsInApp("ledger")
	if pitch := rows.pitch(t, "in the app"); pitch > rows.Height+1.5 {
		t.Errorf("rows %.1f px tall are drawn %.1f px apart: %v", rows.Height, pitch, rows.Tops)
	}
}

// The canvas and the running view draw a table's rows at the same places. They do
// for rows on one line: where a cell wraps, the canvas gives its row a height of its
// own, while a List draws every row as tall as the tallest in view.
func TestTableRowsKeepThePitchOfTheCanvas(t *testing.T) {
	files := viewFiles(spendView, map[string]string{"spend": spendData})
	w := tableInApp(t, files, "app.view.json")
	w.until("six rows", func() bool { return len(w.rowsInApp("ledger").Tops) >= 6 })
	app, canvas := w.rowsInApp("ledger"), rowsOnCanvas(t, files, "app.view.json", "ledger")
	if a, c := app.pitch(t, "in the app"), canvas.pitch(t, "on the canvas"); math.Abs(a-c) > 0.5 || math.Abs(app.Height-canvas.Height) > 0.5 {
		t.Errorf("rows %.1f px tall %.1f px apart in the app, %.1f px tall %.1f px apart on the canvas", app.Height, a, canvas.Height, c)
	}
	for i := range min(len(app.Tops), len(canvas.Tops)) {
		if math.Abs(app.Tops[i]-canvas.Tops[i]) > 0.5 {
			t.Errorf("row %d starts at %.1f in the app and %.1f on the canvas", i+1, app.Tops[i], canvas.Tops[i])
		}
	}
}

// A grouped table's rows and the headings between them sit where the canvas draws
// them, one row apart: a heading is a line of the list as tall as a row, and the list
// adds no padding of its own around either.
func TestGroupedTableRowsKeepThePitchOfTheCanvas(t *testing.T) {
	grouped := strings.Replace(spendView, `"rowEdit": true}`, `"rowEdit": true, "groupBy": "category"}`, 1)
	files := viewFiles(grouped, map[string]string{"spend": spendData})
	w := tableInApp(t, files, "app.view.json")
	// Seven rows under three headings.
	w.until("ten lines", func() bool { return len(w.rowsInApp("ledger").Tops) >= 10 })
	app, canvas := w.rowsInApp("ledger"), rowsOnCanvas(t, files, "app.view.json", "ledger")
	if len(app.Tops) != len(canvas.Tops) {
		t.Fatalf("the app draws %d lines and the canvas %d: %v, %v", len(app.Tops), len(canvas.Tops), app.Tops, canvas.Tops)
	}
	if a, c := app.pitch(t, "in the app"), canvas.pitch(t, "on the canvas"); math.Abs(a-c) > 0.5 || math.Abs(app.Height-canvas.Height) > 0.5 {
		t.Errorf("lines %.1f px tall %.1f px apart in the app, %.1f px tall %.1f px apart on the canvas", app.Height, a, canvas.Height, c)
	}
	for i := range app.Tops {
		if math.Abs(app.Tops[i]-canvas.Tops[i]) > 0.5 {
			t.Errorf("line %d starts at %.1f in the app and %.1f on the canvas", i+1, app.Tops[i], canvas.Tops[i])
		}
	}
}
