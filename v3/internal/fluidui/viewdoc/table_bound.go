package viewdoc

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A stat, a chart and a list without a row of its own can be bound to rows, as a
// table is: they show what the rows add up to, a total, the bars of a chart or one
// field of each row. Each is compiled from a RowReader. The canvas and Preview read
// the data-source's samples, from BoundRows, and a running view the rows it has,
// through ShowRows, which compiles the node again in place each time they change. The
// compiler is the same, so the four cannot disagree about what a node shows.

// RowReader is the rows a node bound to rows is shown with: how many there are, and
// a field of each, by its name in a view.
type RowReader struct {
	Count int
	Field func(row int, name string) (string, bool)
}

// mapRows reads rows that are maps of fields to their text.
func mapRows(rows []map[string]string) RowReader {
	return RowReader{Count: len(rows), Field: func(row int, name string) (string, bool) {
		value, ok := rows[row][name]
		return value, ok
	}}
}

// read is one row's fields.
func (r RowReader) read(row int) func(string) (string, bool) {
	return func(name string) (string, bool) { return r.Field(row, name) }
}

// ShowsRows reports whether a node shows what the rows it is bound to add up to: a
// stat, a chart, or a list with no row of its own. ShowRows puts its rows in.
func ShowsRows(n *Node) bool {
	if n == nil || n.Type != "stat" && n.Type != "chart" && (n.Type != "list" || len(n.Children) > 0) {
		return false
	}
	bindings, _ := n.Bindings()
	return bindings["rows"].Source != ""
}

// rowsSource is the name of the rows a node is bound to, as notes.rows.
func rowsSource(n *Node) string {
	bindings, _ := n.Bindings()
	return bindings["rows"].Source
}

// boundRowsOf is what a node bound to rows is compiled with: a running view's rows,
// given to ShowRows, or on the canvas and in Preview the data-source's samples, or
// else the node's sampleRows or stand-ins for the fields it reads. ok is false for a
// running view whose rows have not been put in yet.
func (b *widgetCompiler) boundRowsOf(n *Node, p Props, fields []string) (RowReader, bool) {
	if b.liveRows != nil {
		return *b.liveRows, true
	}
	if !b.design && !b.options.SampleRows {
		return RowReader{}, false
	}
	if rows := b.options.BoundRows[rowsSource(n)]; rows != nil {
		return mapRows(rows), true
	}
	return mapRows(sampleTableRows(p, fields)), true
}

// ShowRows shows a node that ShowsRows with the rows a running view has now. It
// compiles the node again in place, from them, as the canvas compiled it from the
// samples, keeping the layout and state of the widget that is there.
func ShowRows(view *fluidui.UI, n *Node, rows RowReader, options RenderOptions) error {
	live, ok := view.Lookup(WidgetID(n.ID))
	if !ok {
		return fmt.Errorf("node %q has no widget", n.ID)
	}
	options.Design = false
	b := widgetCompiler{options: options, seen: make(map[string]bool), databaseForms: NewDatabaseForms(), liveRows: &rows}
	root, err := b.node(n, live.Parent)
	if err != nil {
		return err
	}
	root.Flex, root.Hidden, root.Disabled = live.Flex, live.Hidden, live.Disabled
	chosen := live.Choice
	b.orderParents()
	if err := view.Replace(root.ID, b.widgets...); err != nil {
		return err
	}
	if n.Type == "list" {
		setListChoice(view, root.ID, chosen)
	}
	return nil
}

// RowsFields lists the fields of its rows a node that ShowsRows reads by name, so a
// running view can say which of them its rows do not have. An expression may read
// others, which it reports itself.
func RowsFields(n *Node) []string {
	p := NodeProps(n)
	var fields []string
	add := func(names ...string) {
		for _, name := range names {
			if name = fieldOf(name); name != "" {
				fields = append(fields, name)
			}
		}
	}
	switch n.Type {
	case "stat":
		add(p.str("column"), p.str("filterBy"))
	case "list":
		add(p.str("itemColumn"), p.str("sortBy"), p.str("filterBy"), p.str("groupBy"), p.str("groupTotal"))
	case "chart":
		view, _ := ReadChartView(n)
		add(view.X)
		for _, series := range view.Series {
			add(series.Column)
		}
	}
	return fields
}

// unboundRowProps are the properties that choose, order or act on rows, which only a
// table or list bound to rows has, by component.
var unboundRowProps = map[string][]string{
	"table": TableViewProps,
	"list":  ListViewProps,
}

// UnboundRowsIssues warns of a table or list that sorts, filters or has row buttons
// but is bound to no rows, where those properties do nothing.
func UnboundRowsIssues(n *Node) []Issue {
	keys := unboundRowProps[n.Type]
	if keys == nil || rowsSource(n) != "" {
		return nil
	}
	if source, _ := n.Props["source"].(string); strings.TrimSpace(source) != "" {
		return nil // a constructor.json project's table, which its database fills
	}
	spec, _ := Component(n.Type)
	var issues []Issue
	for _, key := range keys {
		value, set := n.Props[key]
		if !set || empty(value) || sameValue(value, spec.Defaults[key]) || value == false {
			continue
		}
		issues = append(issues, Issue{NodeID: n.ID, Property: key, Note: true,
			Message: fmt.Sprintf("%s does nothing until the %s's rows are bound to a data-source's rows", key, n.Type)})
	}
	return issues
}
