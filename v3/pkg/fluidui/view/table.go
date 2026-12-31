package view

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A table bound to rows shows them through its viewdoc.TableView, as the canvas does:
// the rows it keeps, in its order, each cell in its format, the rows it highlights and
// the buttons each row has. Only the rows change here, so a row is made from its value
// alone, and a table whose view keeps every row in its order shows the bound rows as
// they are.

// expressions is what works out the expressions of a view's tables: the project's
// data files give it, and a view without them has none.
func (b *Bindings) expressions() viewdoc.Expressions {
	if b.data == nil {
		return nil
	}
	return viewdoc.DataExpressions
}

// tableElement is the list of a table's rows, each made as the table makes one.
func (v *View) tableElement(binding wiredBinding) (fluidui.Element, error) {
	node := binding.node
	view, issues := viewdoc.ReadTableView(node)
	for _, issue := range issues {
		v.reportOnce(issue)
	}
	bindings := v.source.bindings
	if specs, _ := node.Bindings(); bindings.formats != nil {
		view = view.WithDefaults(bindings.formats[specs["rows"].Source])
	}
	eval := bindings.expressions()
	if eval == nil && (view.Where != "" || len(view.Highlights) > 0) {
		v.reportOnce(viewdoc.Issue{NodeID: node.ID, Property: "where", Message: "a table's where and highlight are worked out by a project's data files, and this view has none"})
	}
	specs, _ := node.Bindings()
	source := strings.TrimSuffix(specs["rows"].Source, ".rows")
	// The stages a row button moves along are the data-source's choices, which a select
	// binds by the same names.
	view.BindChoices(func(field string) []string {
		choices, _ := bindings.properties[source+".choices."+field]
		if choices.get == nil {
			return nil
		}
		list, _ := choices.get().([]string)
		return list
	})
	rows := binding.property.rows
	var watch []fluidui.Ref[string]
	filter, search := v.controlText(view.FilterFrom), v.controlText(view.SearchBox)
	v.keepTable(shownTable{source: source, node: node, view: view, filter: filter, search: search, eval: eval})
	for _, ref := range []fluidui.Ref[string]{filter, search} {
		if ref != nil {
			watch = append(watch, ref)
		}
	}
	if view.Arranges() {
		rows = rows.arranged(func(count int, field func(int, string) (string, bool)) []int {
			return view.Rows(count, field, refText(filter), refText(search), eval)
		}, watch...)
	}
	options := viewdoc.TableRowOptions{View: view, Columns: viewdoc.TableColumnsOf(v.render, node), Expressions: eval}
	// A row is made again whenever it changes, on its own, so it cannot know its place
	// to take a stripe from.
	row := func(value any) fluidui.Element {
		read := func(name string) (string, bool) { return rows.field(value, name) }
		made := options
		made.Now = time.Now()
		made.Press = func(button viewdoc.RowButton) func() error {
			return v.rowButton(node, source, button, value, read, eval)
		}
		made.Toggle = func(field string, checked bool) func() error {
			return func() error { return v.writeRow(source, value, map[string]any{field: checked}) }
		}
		return viewdoc.TableRow(node, 1, read, made)
	}
	key, _ := viewdoc.NodeProps(node)["rowKey"].(string)
	// A table whose selected row is bound chooses the record a row is pressed on, which
	// a form edits and a data-source following this one's shows the records of.
	var selected any
	for _, other := range v.bindings {
		if other.node == node && other.target == "selected" {
			selected = other.property.ref
		}
	}
	// A table's rows keep their own padding and dividers, as on the canvas, so the list
	// adds none: they line up with the heading and are as far apart as they are tall.
	var list fluidui.Element
	var err error
	if view.GroupBy != "" {
		list, err = rows.groupedList(viewdoc.WidgetID(node.ID)+"::rows", key, selected, view.GroupsOf, specs["rows"].Source, row) // table_groups.go
	} else {
		list, err = rows.list(viewdoc.WidgetID(node.ID)+"::rows", key, selected, row, nil, &fluidui.Edges{})
	}
	if err != nil {
		return list, err
	}
	empty := v.tableEmpty(node, view, rows, filter, bindings.waiting(specs["rows"].Source))
	if empty.Widget == nil {
		return list, nil
	}
	return fluidui.FlexColumn(list, empty).ID(viewdoc.WidgetID(node.ID) + "::body"), nil
}

// tableEmpty is what a table says in place of its rows while it has none, as the
// canvas says it. waiting, for rows that follow another source's chosen record, says
// what to choose while nothing is: Choose an invoice, in place of the empty text.
func (v *View) tableEmpty(node *viewdoc.Node, view viewdoc.TableView, rows rowSource, filter, waiting fluidui.Ref[string]) fluidui.Element {
	if view.Empty("") == "" && view.Empty("x") == "" && waiting == nil {
		return fluidui.Element{}
	}
	none := rows.empty()
	var text fluidui.Ref[string]
	if filter == nil {
		// No control to follow is an empty filter, as Rows reads it and the canvas
		// shows it: the table says its filter prompt, not its empty text.
		text = fluidui.Computed(none, func(bool) string { return view.Empty("") })
	} else {
		text = fluidui.Computed(filter, view.Empty)
	}
	if waiting != nil {
		text = fluidui.Computed2(text, waiting, func(said, prompt string) string { return cmp.Or(prompt, said) })
	}
	shown := fluidui.Computed2(none, text, func(empty bool, said string) bool { return empty && said != "" })
	element := fluidui.Text("").ID(viewdoc.WidgetID(node.ID) + "::empty").BindText(text).BindVisible(shown)
	if element.Widget.Flex == nil {
		element.Widget.Flex = &fluidui.FlexStyle{}
	}
	element.Widget.Flex.Padding = fluidui.Edges{Left: 12, Right: 12, Top: 12, Bottom: 12}
	return element
}

func refText(ref fluidui.Ref[string]) string {
	if ref == nil {
		return ""
	}
	return ref.Get()
}

// controlText is the text of a control a table's filter or search follows: what its
// value is bound to, or else what is typed or chosen in it.
func (v *View) controlText(id string) fluidui.Ref[string] {
	if id == "" {
		return nil
	}
	for _, binding := range v.bindings {
		if binding.node.ID == id && binding.target == "value" {
			if ref, ok := binding.property.ref.(fluidui.Ref[string]); ok {
				return ref
			}
		}
	}
	text := fluidui.NewProperty("")
	for _, widget := range []string{viewdoc.WidgetID(id) + "::control", viewdoc.WidgetID(id)} {
		if _, found := v.native.UI.Lookup(widget); !found {
			continue
		}
		if _, err := fluidui.Bind[string](v.native.UI, widget, text, fluidui.Target[string]{Name: "value"}); err == nil {
			return text
		}
	}
	v.reportOnce(viewdoc.Issue{NodeID: id, Message: "a table's filter follows this control, which has no value to follow"})
	return nil
}

// rowButton is what a row button does on a row.
func (v *View) rowButton(node *viewdoc.Node, source string, button viewdoc.RowButton, row any, read func(string) (string, bool), eval viewdoc.Expressions) func() error {
	bindings := v.source.bindings
	switch {
	case button.Kind == viewdoc.RowEdit:
		current, ok := bindings.properties[source+".current"]
		if !ok {
			return v.missingAction(node, button, source+".current")
		}
		return func() error { current.set(row); return nil }
	case button.Kind == viewdoc.RowDelete:
		return v.typedCall(node, button, source+".remove", row)
	case len(button.Set) > 0:
		return func() error {
			writes, err := button.Writes(read, eval)
			if err != nil {
				return err
			}
			return v.writeRow(source, row, writes)
		}
	}
	return v.typedCall(node, button, source+"."+button.ID, row)
}

func (v *View) typedCall(node *viewdoc.Node, button viewdoc.RowButton, name string, row any) func() error {
	if typed, ok := v.source.bindings.typed[name]; ok {
		return func() error { return typed.call(row) }
	}
	return v.missingAction(node, button, name)
}

func (v *View) missingAction(node *viewdoc.Node, button viewdoc.RowButton, name string) func() error {
	v.reportOnce(viewdoc.Issue{NodeID: node.ID, Property: "rowActions", Message: fmt.Sprintf("the row button %s runs %s, which nothing registers", button.Label, name)})
	return nil
}

// writeRow saves a row with some of its fields changed, by their names in a view,
// through its data-source, so that the data file's checks and rules run as they do
// for a form.
func (v *View) writeRow(source string, row any, writes map[string]any) error {
	put, ok := v.source.bindings.typed[source+".put"]
	if !ok {
		return fmt.Errorf("%s has no data-source to write a row through", source)
	}
	changed, err := withFields(row, writes)
	if err != nil {
		return err
	}
	return put.call(changed)
}

// withFields is a copy of a struct with fields set by their names in a view.
func withFields(row any, writes map[string]any) (any, error) {
	value := reflect.ValueOf(row)
	pointer := value.Kind() == reflect.Pointer
	if pointer {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil, fmt.Errorf("a row button can write only to a row that is a struct, not %T", row)
	}
	changed := reflect.New(value.Type()).Elem()
	changed.Set(value)
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for key := range writes {
			if !yield(key) {
				return
			}
		}
	}) {
		field := changed.FieldByNameFunc(func(candidate string) bool { return strings.EqualFold(viewdoc.FieldName(candidate), name) })
		if !field.IsValid() || !field.CanSet() {
			return nil, fmt.Errorf("a row has no field %s to write", name)
		}
		if err := setField(field, writes[name]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if pointer {
		return changed.Addr().Interface(), nil
	}
	return changed.Interface(), nil
}

// setField writes an expression's value to a field of its type.
func setField(field reflect.Value, value any) error {
	text := fmt.Sprint(value)
	if value == nil {
		text = ""
	}
	switch field.Kind() {
	case reflect.String:
		field.SetString(text)
		return nil
	case reflect.Bool:
		switch typed := value.(type) {
		case bool:
			field.SetBool(typed)
			return nil
		}
		switch strings.ToLower(strings.TrimSpace(text)) {
		case "yes":
			field.SetBool(true)
			return nil
		case "no":
			field.SetBool(false)
			return nil
		}
		parsed, err := strconv.ParseBool(text)
		if err != nil {
			return fmt.Errorf("%q is not yes or no", text)
		}
		field.SetBool(parsed)
		return nil
	case reflect.Float32, reflect.Float64, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, ok := value.(float64)
		if !ok {
			parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if err != nil {
				return fmt.Errorf("%q is not a number", text)
			}
			number = parsed
		}
		if field.CanFloat() {
			field.SetFloat(number)
		} else {
			field.SetInt(int64(number))
		}
		return nil
	}
	if field.Type() == reflect.TypeFor[time.Time]() {
		if when, ok := value.(time.Time); ok {
			field.Set(reflect.ValueOf(when))
			return nil
		}
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
			if when, err := time.Parse(layout, text); err == nil {
				field.Set(reflect.ValueOf(when))
				return nil
			}
		}
		return fmt.Errorf("%q is not a date", text)
	}
	return fmt.Errorf("a row button cannot write a %s", field.Type())
}

// arranged are the rows pick keeps, in its order, chosen again when the rows or a Ref
// in watch change. What pick reads of a row may be what the row reads beyond itself,
// such as a total of other records, so they are chosen again when the version
// changes too, and keep it: a sorted, filtered or grouped table's rows follow it as
// the rows of a table that keeps them all do.
func (r typedRows[T]) arranged(pick func(count int, field func(int, string) (string, bool)) []int, watch ...fluidui.Ref[string]) rowSource {
	choose := func(all []T) []T {
		kept := pick(len(all), func(row int, name string) (string, bool) { return r.field(all[row], name) })
		shown := make([]T, len(kept))
		for i, at := range kept {
			shown[i] = all[at]
		}
		return shown
	}
	every := following(watch, r.version)
	if every == nil {
		return typedRows[T]{rows: fluidui.Computed(r.rows, choose), shape: r.shape, computed: r.computed}
	}
	rows := fluidui.Computed2(r.rows, every, func(all []T, _ string) []T { return choose(all) })
	return typedRows[T]{rows: rows, shape: r.shape, computed: r.computed, version: r.version}
}

func (r typedRows[T]) empty() fluidui.Ref[bool] {
	return fluidui.Computed(r.rows, func(all []T) bool { return len(all) == 0 })
}
