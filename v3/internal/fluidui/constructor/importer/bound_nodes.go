package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A Table, List, Stat or Chart that reads a table reads its data object's
// data-source instead, which Root puts first in the view:
//
//	Constructor                       view
//	table source: invoices            bindings rows: invoices.rows, oneWay
//	columns ["Due = due_on"]          columns ["Due on"]: a heading names its field
//	columns []                        a heading for each field and computed value
//	columns ["Late = days(due, now)"] left out with a note: a computed value can show it
//	a money column                    columnFormats {"amount": "currency"}
//	a date or datetime column         columnFormats {"due": "short"}: 5 Jan 2027, 09:00
//	sortBy, where, highlight, ...     as they are: the Table's view reads them
//	list source, itemColumn           bindings rows, a row of {row.<field>}
//	stat binding, chart source        bindings rows, and what they work out (bound_stats.go)
//
// A Table's other properties are CE-07a's TableViewProps, which the converter keeps
// for a table bound here (table_nodes.go).

// boundTable binds a Table that reads a table to its data object's rows.
func (o *Objects) boundTable(view string, n *viewdoc.Node) []Note {
	t := o.table(n.Props["source"])
	if t == nil || t.object == nil {
		return nil
	}
	note := func(kind Kind, property, reason string) Note {
		return Note{Kind: kind, View: view, Node: n.ID, Component: n.Type, Property: property, Reason: reason}
	}
	o.use(view, t)
	delete(n.Props, "source")
	bind(n, "rows", t.source+".rows")
	notes := []Note{note(Converted, "source", "it shows the rows of the data-source "+t.source+", of "+t.object.File+dataobject.Extension)}
	headings := listOf(n.Props["columns"])
	if len(headings) == 0 {
		for _, field := range t.object.Fields[1:] {
			headings = append(headings, field.ID)
		}
		for _, value := range t.object.Computed {
			headings = append(headings, value.ID)
		}
	}
	var columns []any
	var shown []string
	for _, heading := range headings {
		label, name, named := strings.Cut(heading, "=")
		label, name = strings.TrimSpace(label), strings.TrimSpace(name)
		if !named {
			name = label
		}
		id, text, found := t.heading(name, label)
		if !found {
			notes = append(notes, note(NeedsData, "columns", fmt.Sprintf("the column %q is worked out from %s, which no field or computed value of %s is: "+
				"add a computed value that works it out, and a heading that names it", heading, name, t.object.File+dataobject.Extension)))
			continue
		}
		if named && label != "" && label != text {
			notes = append(notes, note(Converted, "columns", fmt.Sprintf("the heading %q is %q: a view's heading names the field it shows", label, text)))
		}
		columns = append(columns, text)
		shown = append(shown, id)
	}
	n.Props["columns"] = columns
	for _, key := range []string{"sortBy", "filterBy"} {
		if name := text(n.Props[key]); name != "" {
			if id, _, found := t.heading(name, name); found {
				n.Props[key] = id
			}
		}
	}
	o.formats(n, t, shown)
	return append(notes, unwritten(view, n)...)
}

// unwritten takes from a Table the row buttons that write nothing to their row,
// which ran a rule of the project's in Constructor: in a view, a row button that
// writes nothing runs the data-source's action of its ID, which a view's Go
// registers.
func unwritten(view string, n *viewdoc.Node) []Note {
	buttons, err := viewdoc.ParseRowButtons(viewdoc.NodeProps(n))
	if err != nil {
		return nil // the converted view's check reports it
	}
	lines := listOf(n.Props["rowActions"])
	var kept []any
	var notes []Note
	for _, line := range lines {
		id, label, named := strings.Cut(line, "=")
		id = strings.TrimSpace(id)
		if !named {
			label = id
		}
		at := slices.IndexFunc(buttons, func(b viewdoc.RowButton) bool {
			return b.Kind == viewdoc.RowCustom && strings.TrimSpace(b.Label) == strings.TrimSpace(label)
		})
		if at >= 0 && len(buttons[at].Set) == 0 {
			for _, key := range []string{"rowActionsShowWhen", "rowActionIcons"} {
				if byButton, ok := n.Props[key].(map[string]any); ok {
					delete(byButton, buttons[at].ID)
					if len(byButton) == 0 {
						delete(n.Props, key)
					}
				}
			}
			notes = append(notes, Note{Kind: InGo, View: view, Node: n.ID, Component: n.Type, Property: "rowActions",
				Reason: fmt.Sprintf("the row button %s ran a rule of the project's, which is a Go action: register it on the data-source as %s, and give the button back", strings.TrimSpace(label), buttons[at].ID)})
			continue
		}
		kept = append(kept, line)
	}
	if len(notes) == 0 {
		return nil
	}
	if len(kept) == 0 {
		delete(n.Props, "rowActions")
	} else {
		n.Props["rowActions"] = kept
	}
	return notes
}

// formats gives a table's columnFormats the project's currency, a money field a table
// shows the currency format, and a date the short format Constructor showed it in,
// where the table does not format them already.
func (o *Objects) formats(n *viewdoc.Node, t *table, shown []string) {
	formats := map[string]any{}
	if given, ok := n.Props["columnFormats"].(map[string]any); ok {
		for column, format := range given {
			formats[column] = format
		}
	}
	has := func(id string) bool {
		for column := range formats {
			if viewdoc.FieldOf(column) == viewdoc.FieldOf(id) {
				return true
			}
		}
		return false
	}
	for _, id := range shown {
		if has(id) {
			continue
		}
		if format, money := t.formats[id]; money {
			formats[id] = format
		} else if c := t.column(id); c != nil && (c.Type == "date" || c.Type == "datetime") && t.fieldIndex(c.Name) >= 0 {
			// Constructor showed a date with no format as short, 5 Jan 2027, and a
			// date and time as 5 Jan 2027, 09:00, where a view shows it as stored.
			formats[id] = viewdoc.FormatShort
		}
	}
	for _, column := range slices.Sorted(maps.Keys(formats)) {
		format := formats[column]
		if format == moneyFormat {
			format = viewdoc.FormatCurrency
		}
		if format == viewdoc.FormatCurrency && o.currency != "" && o.currency != "£" {
			format = map[string]any{"format": viewdoc.FormatCurrency, "currency": o.currency}
		}
		formats[column] = format
	}
	if len(formats) > 0 {
		n.Props["columnFormats"] = formats
	}
}

// heading finds the field or computed value a column names, by its name, its label
// or its words, and the heading that names it in a view: label if it does, or else
// the field's own words.
func (t *table) heading(name, label string) (id, heading string, found bool) {
	matches := func(candidate string) bool {
		return strings.EqualFold(candidate, name) || strings.EqualFold(strings.ReplaceAll(candidate, " ", "_"), strings.ReplaceAll(name, " ", "_"))
	}
	pick := func(id, goName, ownLabel string, exact bool) (string, string, bool) {
		names := func(text string) bool {
			field := viewdoc.FieldOf(text)
			if exact {
				return field == dataobject.ViewName(goName)
			}
			return strings.EqualFold(field, goName)
		}
		for _, candidate := range []string{label, ownLabel, dataobject.Words(goName)} {
			if candidate != "" && names(candidate) {
				return id, candidate, true
			}
		}
		return id, dataobject.Words(goName), true
	}
	for _, field := range t.object.Fields {
		if matches(field.ID) || field.Label != "" && strings.EqualFold(field.Label, name) {
			return pick(field.ID, field.Name, field.Label, false)
		}
	}
	for _, value := range t.object.Computed {
		if matches(value.ID) || value.Label != "" && strings.EqualFold(value.Label, name) {
			return pick(value.ID, value.Name, value.Label, true)
		}
	}
	return "", "", false
}

// boundList binds a List that reads a table to its data object's rows, each row
// showing the column the list showed.
func (o *Objects) boundList(view string, n *viewdoc.Node) []Note {
	t := o.table(n.Props["source"])
	if t == nil || t.object == nil {
		return nil
	}
	o.use(view, t)
	delete(n.Props, "source")
	shows := text(n.Props["itemColumn"])
	delete(n.Props, "itemColumn")
	id, _, found := t.heading(shows, shows)
	if !found {
		for _, field := range t.object.Fields[1:] {
			if field.IsText() {
				id = field.ID
				break
			}
		}
	}
	field := dataobject.ViewName(t.object.Key().Name)
	if f, ok := t.object.Field(id); ok {
		field = dataobject.ViewName(f.Name)
	}
	bind(n, "rows", t.source+".rows")
	n.Props["rowKey"] = dataobject.ViewName(t.object.Key().Name)
	n.Children = append([]*viewdoc.Node{o.add(&viewdoc.Node{ID: n.ID + "-row", Type: "text", Props: map[string]any{"text": "{row." + field + "}"}})}, n.Children...)
	return []Note{{Kind: Converted, View: view, Node: n.ID, Component: n.Type, Property: "source",
		Reason: fmt.Sprintf("it lists the rows of the data-source %s, each showing its %s", t.source, field)}}
}

// bind binds a node's property to a source, beside its other bindings.
func bind(n *viewdoc.Node, property, source string) {
	bindings := map[string]json.RawMessage{}
	if raw, ok := n.Extra["bindings"]; ok {
		_ = json.Unmarshal(raw, &bindings)
	}
	bindings[property], _ = json.Marshal(map[string]string{"source": source, "mode": "oneWay"})
	encoded, _ := json.Marshal(bindings)
	if n.Extra == nil {
		n.Extra = map[string]json.RawMessage{}
	}
	n.Extra["bindings"] = encoded
}

// filterKeys are a Table's properties that filter it by what another node holds.
var filterKeys = []string{"filterValueFrom", "filterBy", "filterOp", "filterEmpty", "filterEmptyText"}

// unfollowed takes from each bound Table the filter that follows the row chosen in
// another Table or List, which a view's filter cannot follow yet: it follows what a
// search, an input or a select holds.
func unfollowed(view string, root *viewdoc.Node) []Note {
	lists := map[string]bool{}
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type == "table" || n.Type == "list" {
			lists[n.ID] = true
		}
		return true
	})
	var notes []Note
	root.Walk(func(n *viewdoc.Node) bool {
		if n.Type != "table" || !lists[text(n.Props["filterValueFrom"])] {
			return true
		}
		from := text(n.Props["filterValueFrom"])
		for _, key := range filterKeys {
			delete(n.Props, key)
		}
		notes = append(notes, Note{Kind: NeedsData, View: view, Node: n.ID, Component: n.Type, Property: "filterValueFrom",
			Reason: fmt.Sprintf("it shows the rows of the row chosen in %s, and a view's filter follows a search, an input or a select: it shows every row until it does", from)})
		return true
	})
	return notes
}
