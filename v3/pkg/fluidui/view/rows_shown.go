package view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A stat, a chart or a list with no row of its own, bound to rows, shows what they add
// up to. It is compiled again in place from the rows each time they change, by
// viewdoc.ShowRows, which is the compiler the canvas shows it with from the samples:
// the total, the bars or the items cannot differ between them.

// showRows keeps a node that viewdoc.ShowsRows showing its rows.
func (v *View) showRows(binding wiredBinding) error {
	node := binding.node
	eval := v.source.bindings.expressions()
	if eval == nil && usesExpressions(node) {
		v.reportOnce(viewdoc.Issue{NodeID: node.ID, Property: "where", Message: "a where or an expression is worked out by a project's data files, and this view has none"})
	}
	_, list, _ := viewdoc.ReadListView(node)
	search := v.controlText(list.SearchBox)
	var watch []fluidui.Ref[string]
	if node.Type == "list" && search != nil {
		watch = append(watch, search)
	}
	// Rows that follow a record nothing has chosen say what to choose, as the
	// canvas's do.
	waiting := v.source.bindings.waiting(binding.source)
	if waiting != nil {
		watch = append(watch, waiting)
	}
	options := v.render
	options.Expressions = eval
	// A chart of a field of choices orders its bars by them, as the canvas does.
	options.BoundLists = v.boundChoices(binding.source)
	unbind, err := binding.property.rows.show(v.native.UI, viewdoc.WidgetID(node.ID), node.ID, func(rows viewdoc.RowReader) error {
		shown := options
		if waiting != nil {
			shown.Waiting = map[string]string{binding.source: waiting.Get()}
		}
		if search != nil {
			shown.TableFilters = map[string]string{list.SearchBox: search.Get()}
		}
		return viewdoc.ShowRows(v.native.UI, node, rows, shown)
	}, watch...)
	if err != nil {
		return err
	}
	v.scope.Cleanup(unbind)
	return nil
}

// usesExpressions reports whether a node bound to rows reads an expression.
func usesExpressions(node *viewdoc.Node) bool {
	props := viewdoc.NodeProps(node)
	for _, key := range []string{"where", "expression"} {
		if text, _ := props[key].(string); text != "" {
			return true
		}
	}
	if node.Type == "chart" {
		view, _ := viewdoc.ReadChartView(node)
		for _, series := range view.Series {
			if series.Expression != "" || series.Where != "" {
				return true
			}
		}
	}
	return false
}

// readShownRows checks that a node that viewdoc.ShowsRows reads fields its rows have.
func (v *View) readShownRows(node *viewdoc.Node, rows bindingSpec, bindings *Bindings) []Diagnostic {
	var diagnostics []Diagnostic
	var issues []viewdoc.Issue
	switch node.Type {
	case "stat":
		_, issues = viewdoc.ReadStatView(node)
	case "chart":
		_, issues = viewdoc.ReadChartView(node)
	case "list":
		_, _, issues = viewdoc.ReadListView(node)
	}
	for _, issue := range issues {
		diagnostics = append(diagnostics, Diagnostic{Node: issue.NodeID, Property: issue.Property, Message: issue.Message})
	}
	source, ok := bindings.properties[rows.Source]
	if !ok || source.rows == nil {
		return diagnostics
	}
	for _, name := range viewdoc.RowsFields(node) {
		if !source.rows.has(name) {
			diagnostics = append(diagnostics, Diagnostic{Node: node.ID, Property: "rows",
				Message: fmt.Sprintf("a row of %q has no field %q", rows.Source, name)})
		}
	}
	return diagnostics
}

// show calls apply with the rows now, and again on the UI thread each time they, a
// Ref in watch, or the version of what they read beyond themselves change: a stat of
// the orders' totals adds them up again when a line of one changes, though no order
// does.
func (r typedRows[T]) show(ui *fluidui.UI, id, node string, apply func(viewdoc.RowReader) error, watch ...fluidui.Ref[string]) (func(), error) {
	var rows fluidui.Ref[rowsShown[T]]
	if every := following(watch, r.version); every == nil {
		rows = fluidui.Computed(r.rows, func(all []T) rowsShown[T] { return rowsShown[T]{rows: all} })
	} else {
		// What every holds is part of what is shown, so that a change to it alone
		// shows the rows again.
		rows = fluidui.Computed2(r.rows, every, func(all []T, text string) rowsShown[T] { return rowsShown[T]{rows: all, with: text} })
	}
	return fluidui.Bind(ui, id, rows, fluidui.Target[rowsShown[T]]{Name: "rows", Node: node, OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, shown rowsShown[T]) error {
			all := shown.rows
			return apply(viewdoc.RowReader{Count: len(all), Field: func(row int, name string) (string, bool) { return r.field(all[row], name) }})
		}})
}

// rowsShown are the rows a node shows, with what it follows besides: the text of the
// controls it follows and the version of what the rows read.
type rowsShown[T any] struct {
	rows []T
	with string
}

// boundChoices are the choices of the fields of the data-source whose rows a node
// binds, by the names they bind by (tickets.choices.priority), as the canvas has them.
func (v *View) boundChoices(rows string) map[string][]string {
	source, found := strings.CutSuffix(rows, ".rows")
	if !found {
		return nil
	}
	lists := map[string][]string{}
	for name, property := range v.source.bindings.properties {
		if !strings.HasPrefix(name, source+".choices.") {
			continue
		}
		if choices, ok := property.get().([]string); ok {
			lists[name] = choices
		}
	}
	return lists
}

// following is one Ref of every Ref in watch and of version, which changes when any of
// them does, so that what reads rows follows them all, not only the first. It is nil
// when there is nothing to follow.
func following(watch []fluidui.Ref[string], version fluidui.Ref[uint64]) fluidui.Ref[string] {
	if version != nil {
		watch = append(slices.Clip(watch), fluidui.Computed(version, func(version uint64) string { return strconv.FormatUint(version, 10) }))
	}
	if len(watch) == 0 {
		return nil
	}
	every := watch[0]
	for _, next := range watch[1:] {
		every = fluidui.Computed2(every, next, func(a, b string) string { return a + "\x00" + b })
	}
	return every
}
