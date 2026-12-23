package view

import (
	"fmt"
	"reflect"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// rowSource makes the fluidui.List of a slice, which only something that knows T can do.
type rowSource interface {
	// list builds the element. key names the field that identifies a row, selected
	// is a fluidui.Ref[T], and onRow, if set, runs with a chosen row.
	list(id, key string, selected any, row func(any) fluidui.Element, onRow func(any) error) (fluidui.Element, error)
	// has reports whether a row has the field.
	has(field string) bool
}

type typedRows[T any] struct {
	rows fluidui.Ref[[]T]
	// shape is the struct of a row, which T does not say where it is any.
	shape reflect.Type
}

func (r typedRows[T]) list(id, key string, selected any, row func(any) fluidui.Element, onRow func(any) error) (fluidui.Element, error) {
	list := fluidui.List[T](r.rows, func(value T) fluidui.Element { return row(value) }).ID(id)
	if key != "" {
		list = list.Key(func(value T) string {
			text, _ := viewdoc.RowField(value, key)
			return text
		})
	}
	if selected != nil {
		ref, ok := selected.(fluidui.Ref[T])
		if !ok {
			return fluidui.Element{}, fmt.Errorf("the selected property does not hold a row of this list")
		}
		list = list.Select(ref)
	}
	if onRow != nil {
		list = list.OnRow(func(value T) error { return onRow(value) })
	}
	return list.Element, nil
}

func (r typedRows[T]) has(field string) bool {
	if r.shape.Kind() != reflect.Struct {
		return true // a tool's stand-in for a row
	}
	_, ok := viewdoc.RowField(reflect.New(r.shape).Elem().Interface(), field)
	return ok
}

// structKind names a type as the manifest does.
func structKind[T any]() valueKind { return valueKind(reflect.TypeFor[T]().Name()) }

// BindStruct registers a property holding a struct: what a list's selected row is
// kept in, and what an action can be given. Its string, bool, float64 and []string
// fields can be bound by name, as notes.current.title, and they write back to it.
// The generated Register calls it for a fluidui.Property[Note].
func BindStruct[T any](b *Bindings, name string, property *fluidui.Property[T]) {
	bindStruct(b, name, property, structKind[T](), reflect.TypeFor[T]())
}

func bindStruct[T any](b *Bindings, name string, property *fluidui.Property[T], kind valueKind, shape reflect.Type) {
	if b.trace.recording() {
		property.Named(name)
	}
	b.properties[name] = boundProperty{kind: kind, ref: fluidui.Ref[T](property), get: func() any { return property.Get() },
		set: func(value any) {
			if typed, ok := value.(T); ok {
				property.Set(typed)
			}
		}, markSecret: property.MarkSecret, secret: property.Secret}
	if shape.Kind() != reflect.Struct {
		return
	}
	for index := range shape.NumField() {
		field := shape.Field(index)
		if !field.IsExported() {
			continue
		}
		full := name + "." + viewdoc.FieldName(field.Name)
		switch field.Type {
		case reflect.TypeFor[string]():
			bindField[T, string](b, full, stringValue, property, shape, index)
		case reflect.TypeFor[bool]():
			bindField[T, bool](b, full, boolValue, property, shape, index)
		case reflect.TypeFor[float64]():
			bindField[T, float64](b, full, numberValue, property, shape, index)
		case reflect.TypeFor[[]string]():
			bindField[T, []string](b, full, listValue, property, shape, index)
		}
	}
}

// bindField presents one field of a struct property as a property of its own.
func bindField[T, F any](b *Bindings, name string, kind valueKind, property *fluidui.Property[T], shape reflect.Type, index int) {
	ref := fieldRefOf[T, F](property, shape, index)
	b.properties[name] = boundProperty{kind: kind, ref: ref, get: func() any { return ref.Get() },
		set: func(value any) {
			if typed, ok := value.(F); ok {
				ref.Set(typed)
			}
		}, markSecret: func() {}, secret: func() bool { return false }}
}

// BindRows registers the rows of a list: a view's list node makes a fluidui.List of them
// with the node's child as its row, and {row.title} reads each row's Title. The
// generated Register calls it for a fluidui.Property[[]Note]. rows can be any Ref, so a
// data.Rows binds as it is.
func BindRows[T any](b *Bindings, name string, rows fluidui.Ref[[]T]) {
	bindRows(b, name, rows, "[]"+structKind[T](), reflect.TypeFor[T]())
}

func bindRows[T any](b *Bindings, name string, rows fluidui.Ref[[]T], kind valueKind, shape reflect.Type) {
	markSecret, secret := func() {}, func() bool { return false }
	if property, ok := rows.(*fluidui.Property[[]T]); ok {
		markSecret, secret = property.MarkSecret, property.Secret
		if b.trace.recording() {
			property.Named(name)
		}
	}
	b.properties[name] = boundProperty{kind: kind, readOnly: true, ref: rows, rows: typedRows[T]{rows, shape},
		get: func() any { return rows.Get() }, set: func(any) {}, markSecret: markSecret, secret: secret}
}

// typedAction is an action that takes a value: a row, or the value of a property a
// node names.
type typedAction struct {
	kind valueKind
	call func(any) error
	// with is what the action becomes given a fluidui.Ref of its type. It reports false
	// for a Ref of another type.
	with func(ref any) (fluidui.Snapshot, bool)
}

// ActionOf registers an action that takes a value. In a row of a list it is given
// the row. Anywhere else the node says where the value comes from with
//
//	"with": {"click": "notes.current"}
//
// and it is captured when the event is raised, as fluidui.With does. The generated
// Register calls it for a method func(Note) error.
func ActionOf[T any](b *Bindings, name string, action func(T) error) {
	actionOf(b, name, action, structKind[T]())
}

func actionOf[T any](b *Bindings, name string, action func(T) error, kind valueKind) {
	b.typed[name] = typedAction{kind: kind,
		call: func(value any) error {
			typed, ok := value.(T)
			if !ok {
				return fmt.Errorf("action %s was given a %T", name, value)
			}
			return action(typed)
		},
		with: func(ref any) (fluidui.Snapshot, bool) {
			typed, ok := ref.(fluidui.Ref[T])
			if !ok {
				return fluidui.Snapshot{}, false
			}
			return fluidui.With(typed, action), true
		},
	}
}

// standInRows are the rows of a tool drawing a view without the application's code.
func standInRows(fields []manifestField) []map[string]string {
	rows := make([]map[string]string, 3)
	for i := range rows {
		rows[i] = map[string]string{}
		for _, field := range fields {
			rows[i][field.Name] = fmt.Sprintf("%s %d", field.Name, i+1)
		}
	}
	return rows
}

// rowEvent is what a node of a row template does when used.
type rowEvent struct {
	action fluidui.Action
	typed  *typedAction
}

// connect joins a row's control to what it does. A row is built for one value, so an
// action that takes one is given it.
func (e rowEvent) connect(control fluidui.Element, row any) {
	if control.Widget == nil {
		return
	}
	switch {
	case e.typed != nil:
		control.Do(func() error { return e.typed.call(row) })
	case e.action.Run != nil:
		control.Do(e.action.Run)
	default:
		control.DoWith(e.action.With)
	}
}

// inRowTemplate lists the nodes inside the templates of a window's lists.
func inRowTemplate(root *viewdoc.Node) map[string]bool {
	inside := map[string]bool{}
	root.Walk(func(node *viewdoc.Node) bool {
		if node.Type == "list" {
			for _, child := range node.Children {
				child.Walk(func(descendant *viewdoc.Node) bool {
					inside[descendant.ID] = true
					return true
				})
			}
		}
		return true
	})
	return inside
}

// mountLists puts each list's fluidui.List inside the widget its node compiled to, once
// that is registered.
func (v *View) mountLists() error {
	for _, binding := range v.bindings {
		if binding.target != "rows" {
			continue
		}
		element, err := v.listElement(binding)
		if err == nil {
			err = v.native.UI.AddChildTree(viewdoc.WidgetID(binding.node.ID), element)
		}
		if err != nil {
			return fmt.Errorf("list %s: %w", binding.node.ID, err)
		}
	}
	return nil
}

func (v *View) listElement(binding wiredBinding) (fluidui.Element, error) {
	node := binding.node
	template := node.Children[0]
	key, _ := viewdoc.NodeProps(node)["rowKey"].(string)
	var selected any
	for _, other := range v.bindings {
		if other.node == node && other.target == "selected" {
			selected = other.property.ref
		}
	}
	options := v.render
	options.StandInRows = v.source.bindings.standIns
	row := func(value any) fluidui.Element {
		compiled, issues, err := viewdoc.CompileRow(template, func(name string) (string, bool) { return viewdoc.RowField(value, name) }, options)
		if err != nil {
			v.report(err)
			return fluidui.Text("").ID("row")
		}
		for _, issue := range issues {
			v.reportOnce(issue)
		}
		for id, event := range v.rowEvents {
			event.connect(compiled.Control(id), value)
		}
		return compiled.Element
	}
	var onRow func(any) error
	if click, ok := v.rowClicks[node.ID]; ok {
		onRow = func(value any) error {
			if click.typed != nil {
				return click.typed.call(value)
			}
			if click.action.Run != nil {
				return click.action.Run()
			}
			return nil
		}
	}
	return binding.property.rows.list(viewdoc.WidgetID(node.ID)+"::rows", key, selected, row, onRow)
}

// readRowEvents reads the events of a row template's node. An action there may take
// the row.
func (v *View) readRowEvents(node *viewdoc.Node, bindings *Bindings, problem func(property, format string, args ...any)) {
	if _, bound := node.Extra["bindings"]; bound {
		problem("bindings", "a row is built from its value: use {row.name} in its properties, not a binding")
	}
	events, err := node.Events()
	if err != nil {
		problem("events", "must map events to action names")
		return
	}
	for _, event := range sortedKeys(events) {
		if !raisesEvent(event, node.Type) {
			problem(event, "a %s has no such event%s", node.Type, offered(event, eventNames(node.Type)))
			continue
		}
		if typed, ok := bindings.typed[events[event]]; ok {
			v.rowEvents[node.ID] = rowEvent{typed: &typed}
			continue
		}
		action, ok := bindings.actions[events[event]]
		if !ok {
			problem(event, "unknown action %q", events[event])
			continue
		}
		v.rowEvents[node.ID] = rowEvent{action: action}
	}
}
