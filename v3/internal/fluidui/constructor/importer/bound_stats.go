package importer

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A Stat or a Chart that reads a table binds its rows to its data object's
// data-source, and keeps what it worked out of them as the view's props of the same
// names, which the canvas and a running view work out alike:
//
//	Constructor stat binding              view stat
//	source                                bindings rows: <data-source>.rows
//	aggregate, column, expression, where  the same
//	filterBy, filterOp, filterValue       the same
//	format                                the same, in the project's currency
//
//	Constructor chart                     view chart
//	source                                bindings rows: <data-source>.rows
//	x, bucket, where, sort, limit         the same
//	series [{label, aggregate, ...}]      the same
//	format, showTable                     the same
//
// One that reads what a view cannot work out keeps its data-source and a note, and
// shows a dash or no bars, rather than a total of the wrong rows: a value of another
// table or component (invoice.status, node.table_1.value), a total of another
// table's rows, a computed value that stayed behind, a filter that follows a control
// (filterValueFrom), or a stat worked out of other stats (compute).

// statKeys are the keys of a Constructor stat's binding that a view's stat takes.
var statKeys = []string{"source", "aggregate", "column", "expression", "where", "filterBy", "filterOp", "filterValue", "format"}

// chartKeys are a Constructor chart's properties that a chart bound to rows takes,
// beside its own.
var chartKeys = []string{"x", "bucket", "where", "sort", "limit", "series", "format", "showTable"}

// boundStat binds a Stat that reads a table to its data object's rows.
func (o *Objects) boundStat(view string, n *viewdoc.Node) []Note {
	binding, _ := n.Props["binding"].(map[string]any)
	t := o.table(binding["source"])
	if t == nil || t.object == nil {
		return nil
	}
	o.use(view, t)
	if reason := t.statProblem(binding); reason != "" {
		return []Note{{Kind: NeedsData, View: view, Node: n.ID, Component: n.Type, Property: "binding",
			Reason: fmt.Sprintf("%s, so it shows a dash: the view has the data-source %s it would read", reason, t.source)}}
	}
	delete(n.Props, "binding")
	delete(n.Props, "value") // the catalogue's sample number
	for _, key := range statKeys[1:] {
		if value, set := binding[key]; set && !emptyValue(value) {
			n.Props[key] = value
		}
	}
	if aggregate, ok := n.Props["aggregate"].(string); ok {
		n.Props["aggregate"] = strings.ToLower(strings.TrimSpace(aggregate))
	}
	if format, ok := t.formats[t.fieldID(text(n.Props["column"]))]; ok && emptyValue(n.Props["format"]) && n.Props["aggregate"] != viewdoc.AggregateCount {
		// The column's own format, as the project's stat showed it: a share as a
		// percentage.
		if format == moneyFormat {
			format = viewdoc.FormatCurrency
		}
		n.Props["format"] = format
	}
	o.currencyOf(n)
	bind(n, "rows", t.source+".rows")
	return []Note{{Kind: Converted, View: view, Node: n.ID, Component: n.Type, Property: "binding",
		Reason: fmt.Sprintf("it shows the %s of the rows of the data-source %s", statWords(n), t.source)}}
}

// statWords says what a bound stat works out, for its note.
func statWords(n *viewdoc.Node) string {
	aggregate := cmp(text(n.Props["aggregate"]), viewdoc.AggregateCount)
	of := cmp(text(n.Props["column"]), text(n.Props["expression"]))
	if of == "" {
		return aggregate
	}
	return aggregate + " of " + of
}

// statProblem is why a stat's binding cannot be worked out over its data object's
// rows, or nothing.
func (t *table) statProblem(binding map[string]any) string {
	for _, key := range slices.Sorted(maps.Keys(binding)) {
		switch {
		case key == "compute":
			return fmt.Sprintf("it is worked out from other stats, %s, which a view's stat does not read", text(binding[key]))
		case key == "filterValueFrom" || key == "filterEmpty":
			if !emptyValue(binding[key]) {
				return fmt.Sprintf("its filter follows %s, and a view's stat does not follow a control yet", text(binding["filterValueFrom"]))
			}
		case !slices.Contains(statKeys, key):
			if !emptyValue(binding[key]) {
				return fmt.Sprintf("its %s is not something a view's stat has", key)
			}
		}
	}
	switch aggregate := strings.ToLower(text(binding["aggregate"])); aggregate {
	case "", "count", "sum", "avg", "average", "min", "max":
	default:
		return fmt.Sprintf("its %s aggregate is not one a view's stat has", aggregate)
	}
	for _, key := range []string{"column", "filterBy"} {
		if name := text(binding[key]); name != "" {
			if _, _, found := t.heading(name, name); !found {
				return fmt.Sprintf("its %s, %s", key, t.missing(name))
			}
		}
	}
	for _, key := range []string{"expression", "where"} {
		if reason := t.unreadable(text(binding[key])); reason != "" {
			return fmt.Sprintf("its %s %s", key, reason)
		}
	}
	return ""
}

// boundChart binds a Chart that reads a table to its data object's rows.
func (o *Objects) boundChart(view string, n *viewdoc.Node) []Note {
	t := o.table(n.Props["source"])
	if t == nil || t.object == nil {
		return nil
	}
	o.use(view, t)
	note := func(kind Kind, property, reason string) Note {
		return Note{Kind: kind, View: view, Node: n.ID, Component: n.Type, Property: property, Reason: reason}
	}
	if reason := t.chartProblem(n.Props); reason != "" {
		return []Note{note(NeedsData, "source", fmt.Sprintf("%s, so it draws no bars: the view has the data-source %s it would read", reason, t.source))}
	}
	notes := []Note{note(Converted, "source", "it draws the rows of the data-source "+t.source)}
	delete(n.Props, "source")
	for _, key := range []string{"labels", "values", "seriesLabel"} {
		delete(n.Props, key) // the catalogue's sample bars
	}
	if order, set := n.Props["order"]; set {
		delete(n.Props, "order")
		if !emptyValue(order) {
			wanted := strings.Join(listOf(order), ", ")
			kind, reason := NoEquivalent, fmt.Sprintf("its bars went %s; a chart's go in the order of its x field's choices, or by label or value: give the field its choices in this order", wanted)
			if field, ok := t.object.Field(t.fieldID(text(n.Props["x"]))); ok && len(field.Choices) > 0 {
				choices := strings.Join(field.Choices, ", ")
				if choices == wanted {
					kind, reason = Converted, "its bars go in the order of "+text(n.Props["x"])+"'s choices: "+choices
				} else {
					reason = fmt.Sprintf("its bars went %s, and a chart's go in the order of %s's choices, %s: put the choices in the order the bars go", wanted, text(n.Props["x"]), choices)
				}
			}
			notes = append(notes, note(kind, "order", reason))
		}
	}
	o.currencyOf(n)
	bind(n, "rows", t.source+".rows")
	return notes
}

// chartProblem is why a chart's rows cannot be drawn from its data object's, or
// nothing.
func (t *table) chartProblem(props map[string]any) string {
	if x := text(props["x"]); x != "" {
		if _, _, found := t.heading(x, x); !found {
			return "its x, " + t.missing(x)
		}
	}
	if reason := t.unreadable(text(props["where"])); reason != "" {
		return "its where " + reason
	}
	series, _ := props["series"].([]any)
	for i, item := range series {
		switch typed := item.(type) {
		case string:
			if _, _, found := t.heading(typed, typed); !found {
				return "its series " + t.missing(typed)
			}
		case map[string]any:
			// A series is a stat's binding with a label of its own.
			adds := maps.Clone(typed)
			delete(adds, "label")
			if reason := t.statProblem(adds); reason != "" {
				return fmt.Sprintf("its series %d: %s", i+1, strings.TrimPrefix(reason, "its "))
			}
		default:
			return fmt.Sprintf("its series %d is not a series", i+1)
		}
	}
	return ""
}

// unreadable says why an expression reads what a view's Expressions cannot, or
// nothing: they read the row's fields and computed values, by name or as row.name,
// and now and its parts.
func (t *table) unreadable(src string) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	parsed, err := expr.Parse(src)
	if err != nil {
		return fmt.Sprintf("%s does not read: %v", src, err)
	}
	if parsed.HasTotals() {
		return fmt.Sprintf("%s totals another table's rows, which a view works out from its own rows only", src)
	}
	for _, path := range parsed.Names() {
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		switch {
		case strings.EqualFold(path[0], "now") && (len(path) == 1 || len(path) == 2 && slices.Contains(nowParts, path[1])):
		case len(path) == 1:
			if _, _, found := t.heading(path[0], path[0]); !found {
				return "reads " + t.missing(path[0])
			}
		default:
			return fmt.Sprintf("reads %s, which a view's expression cannot: it reads the row's own fields", strings.Join(path, "."))
		}
	}
	return ""
}

// nowParts are the parts of now a view's expression reads (datalogic.Expressions).
var nowParts = []string{"date", "time", "weekStart", "monthStart", "monthEnd"}

// missing says why a name finds no field or computed value of t's object: a computed
// value that stayed behind, or no such column.
func (t *table) missing(name string) string {
	for _, c := range t.Computed {
		if strings.EqualFold(c.Name, name) || strings.EqualFold(c.Label, name) {
			return fmt.Sprintf("%s, a computed value worked out as %s, which a data file cannot work out yet", name, c.Computed)
		}
	}
	return fmt.Sprintf("%s, which is no field or computed value of %s", name, t.object.File)
}

// fieldID is the ID of the field or computed value a name names, or "".
func (t *table) fieldID(name string) string {
	id, _, _ := t.heading(name, name)
	return id
}

// currencyOf gives a bound stat or chart shown as money the project's currency,
// where its money fields do not say it: an expression's total, or a project whose
// currency a data file does not have.
func (o *Objects) currencyOf(n *viewdoc.Node) {
	format := n.Props["format"]
	if object, ok := format.(map[string]any); ok {
		format = object["format"]
	}
	if text(format) != viewdoc.FormatCurrency || !emptyValue(n.Props["currency"]) {
		return
	}
	if o.currency != "" && o.currency != "£" {
		n.Props["currency"] = strings.TrimSpace(o.currency)
	}
}
