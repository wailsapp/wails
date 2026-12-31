package view

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A data-source exports its rows to a CSV file and imports rows from one:
//
//	"events": {"click": "products.exportCSV"}
//	"events": {"click": "products.importCSV"}
//
// An export from a view that shows the source in one table writes what that table
// shows: its columns, under its headings, and the rows its where, filter and search
// keep, in its order. Anywhere else it writes every row the data-source shows, with
// all of the object's fields and computed values. pkg/fluidui/view/datasource does the
// writing; this file says what the view shows.

// The verbs of a data-source's CSV actions.
const (
	exportCSVVerb = "exportCSV"
	importCSVVerb = "importCSV"
)

// CSVExport is what an export writes, as the view shows it.
type CSVExport struct {
	// Columns are the fields and computed values to write, in order, by their names in
	// a view, each under its heading. None is every field and computed value.
	Columns []CSVColumn
	// Pick, if set, chooses and orders the rows to write from those the source shows,
	// given how many there are and how to read a row's field, as a table does.
	Pick func(count int, field func(row int, name string) (string, bool)) []int
}

// CSVColumn is a column of an export: a field or computed value by its name in a view,
// and the heading it has.
type CSVColumn struct {
	Field, Label string
}

// bindCSV registers a source's CSV actions.
func (b *Bindings) bindCSV(name string, export func(CSVExport) error, load func() error) {
	if export != nil && b.claim(name+"."+exportCSVVerb) {
		b.Action(name+"."+exportCSVVerb, func() error { return export(CSVExport{}) })
		b.exports.Store(name+"."+exportCSVVerb, export)
	}
	if load != nil && b.claim(name+"."+importCSVVerb) {
		b.Action(name+"."+importCSVVerb, load)
	}
}

// shownTable is a table of a view that shows a source's rows, as an export reads it.
type shownTable struct {
	source         string
	node           *viewdoc.Node
	view           viewdoc.TableView
	filter, search fluidui.Ref[string]
	eval           viewdoc.Expressions
}

// keepTable notes a table of the view, so an export of its source writes what it shows.
func (v *View) keepTable(table shownTable) {
	v.tablesMu.Lock()
	defer v.tablesMu.Unlock()
	if v.tables == nil {
		v.tables = map[string]shownTable{}
	}
	v.tables[table.node.ID] = table
}

// exporting is an event's action, which for a source's export writes what the view
// shows of it. The export is looked up as it runs, so a source connected again
// exports its new rows.
func (v *View) exporting(name string, action fluidui.Action, bindings *Bindings) fluidui.Action {
	source, isExport := strings.CutSuffix(name, "."+exportCSVVerb)
	if !isExport || action.Run == nil {
		return action
	}
	given := action.Run
	action.Run = func() error {
		found, ok := bindings.exports.Load(name)
		if !ok {
			return given() // an export the application wrote itself
		}
		return found.(func(CSVExport) error)(v.exportOf(source))
	}
	return action
}

// exportOf is what the view shows of a source: the table that shows it, when exactly
// one does, and otherwise the whole of it.
func (v *View) exportOf(source string) CSVExport {
	var found []shownTable
	v.tablesMu.Lock()
	defer v.tablesMu.Unlock()
	for _, table := range v.tables {
		if table.source == source {
			found = append(found, table)
		}
	}
	if len(found) != 1 {
		return CSVExport{}
	}
	table := found[0]
	headings := viewdoc.RenderList(viewdoc.NodeProps(table.node)["columns"])
	var export CSVExport
	for i, field := range viewdoc.TableFields(table.node) {
		export.Columns = append(export.Columns, CSVColumn{Field: field, Label: strings.TrimSpace(headings[i])})
	}
	if table.view.Arranges() {
		filter, search := refText(table.filter), refText(table.search)
		export.Pick = func(count int, field func(int, string) (string, bool)) []int {
			return table.view.Rows(count, field, filter, search, table.eval)
		}
	}
	return export
}
