package view

import (
	"io/fs"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dataFolder holds a project's data files, inside its views folder.
const dataFolder = "data"

// Source is what a view needs of a record type: the rows, the record being edited, and
// what to do with it. BindSource gives it the names a hand-written model would have.
//
// This package must not import pkg/data, or every application with a window would
// contain SQLite, so it asks only for what a Ref and a function can say.
// pkg/fluidui/view/datasource fills one in from a data.Store.
type Source[T any] struct {
	// Name begins the names it registers: notes gives notes.rows.
	Name string
	// Kind names the struct, as a manifest does. Its Go type may not say, as T is any
	// for a struct made as the program runs.
	Kind string
	// Shape is the struct each record is.
	Shape reflect.Type
	// Rows are the records, and Current is the one a form edits.
	Rows    fluidui.Ref[[]T]
	Current *fluidui.Property[T]
	// New starts a new record in Current.
	New func() error
	// Save and Delete are given a record.
	Save, Delete func(T) error
}

// BindSource registers a source, with the names a model holding the same things has:
//
//	notes.rows             a list's rows
//	notes.current          a list's selected row, and what a form edits
//	notes.current.title    one of its fields
//	notes.new              starts a new record
//	notes.save             saves current, as it was when the event was raised
//	notes.delete           deletes current
//	notes.remove           deletes the row it is used in
//
// Go comes first: a name already registered from Go is left as it is, so an action of
// a hand-written model replaces the source's own. Called again, as it is when a file
// changes in a development run, it replaces what it registered before.
func BindSource[T any](b *Bindings, source Source[T]) {
	name, kind := source.Name, valueKind(source.Kind)
	if b.claim(name + ".rows") {
		bindRows(b, name+".rows", source.Rows, "[]"+kind, source.Shape)
	}
	if b.claim(name + ".current") {
		bindStruct(b, name+".current", source.Current, kind, source.Shape)
	}
	if b.claim(name + ".new") {
		b.Action(name+".new", source.New)
	}
	if b.claim(name + ".save") {
		b.ActionWith(name+".save", fluidui.With[T](source.Current, source.Save))
	}
	if b.claim(name + ".delete") {
		b.ActionWith(name+".delete", fluidui.With[T](source.Current, source.Delete))
	}
	if b.claim(name + ".remove") {
		actionOf(b, name+".remove", source.Delete, kind)
	}
}

// claim reports whether a source may have a name: Go may have got there first.
func (b *Bindings) claim(name string) bool {
	if b.fromGo(name) {
		return false
	}
	if b.fromSources == nil {
		b.fromSources = map[string]bool{}
	}
	b.fromSources[name] = true
	return true
}

// fromGo reports a name registered by anything but a source.
func (b *Bindings) fromGo(name string) bool {
	if b.fromSources[name] {
		return false
	}
	_, property := b.properties[name]
	_, typed := b.typed[name]
	return property || typed || b.has(name)
}

// DataSource is a data-source node of a view.
type DataSource struct {
	// Node is the node's ID, and Name what its names begin with.
	Node, Name string
	// Object is the name of a file in views/data.
	Object string
	// Order is field names as a view spells them, each with a leading - to reverse it.
	Order []string
	// Limit is the most rows to show. Zero is no limit.
	Limit int
}

// DataProvider connects a project's data files. A view has it Prepare before reading
// anything else, so that every name a data-source gives is registered by then.
type DataProvider interface {
	// Prepare is given where the view is being read from, which has the data files in
	// it, and the view's data-source nodes. It is called for each view that loads, and
	// each reload, so that a file that changed can change what is bound. Registering is
	// safe: a Bindings lets one view load at a time. production means no stand-in for a
	// struct is allowed. What it returns goes with the view's own diagnostics.
	Prepare(files fs.FS, folder string, sources []DataSource, production bool) []Diagnostic
}

// UseData makes provider responsible for the view's data-source nodes and data files.
// The Register of a project with data files calls it, through datasource.Open.
func (b *Bindings) UseData(provider DataProvider) { b.data = provider }

// readDataSources reads a view's data-source nodes.
func readDataSources(root *viewdoc.Node) []DataSource {
	var sources []DataSource
	root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != viewdoc.DataSourceType {
			return true
		}
		props := viewdoc.NodeProps(node)
		source := DataSource{Node: node.ID}
		source.Name, _ = props["name"].(string)
		source.Object, _ = props["object"].(string)
		if source.Object == "" {
			return true // just added from the Library, so it connects nothing yet
		}
		if source.Name == "" {
			source.Name = source.Object + "s"
		}
		if order, _ := props["order"].(string); order != "" {
			for _, name := range strings.Split(order, ",") {
				if name = strings.TrimSpace(name); name != "" {
					source.Order = append(source.Order, name)
				}
			}
		}
		if limit, ok := props["limit"].(float64); ok {
			source.Limit = int(limit)
		}
		sources = append(sources, source)
		return true
	})
	return sources
}

// prepareData connects what a view needs before its names are read. A project with
// data whose build has no Go for it cannot do anything with it: a production build
// says so, and a rebuild that is on its way is left to arrive.
func (b *Bindings) prepareData(files fs.FS, folder string, sources []DataSource, rebuilding bool) []Diagnostic {
	if b.standIns {
		return nil
	}
	// A model that holds a source's rows has taken it over, and the node does nothing.
	sources = slices.DeleteFunc(sources, func(source DataSource) bool { return b.fromGo(source.Name + ".rows") })
	if b.data != nil {
		return b.data.Prepare(files, folder, sources, !liveViewsAllowed)
	}
	// Go that bound a source itself, with no project, has nothing left to connect.
	sources = slices.DeleteFunc(sources, func(source DataSource) bool { return b.fromSources[source.Name+".rows"] })
	objects, _ := fs.Glob(files, path.Join(folder, dataFolder, "*.data.json"))
	if len(objects) == 0 && len(sources) == 0 {
		return nil
	}
	return []Diagnostic{{Property: dataFolder, pending: rebuilding,
		Message: "this build has no Go for the project's data files, which is what wails3 edit sync writes: run it and build again"}}
}

// fieldRefOf presents one field of a struct property as a Ref. Where T is any, the
// struct is held in the any, so a change copies it: nothing in an any can be written
// to. A list sets a Ref to T's zero value when its row goes, which here is nil, and
// that reads as an empty record of the shape.
func fieldRefOf[T, F any](property *fluidui.Property[T], shape reflect.Type, index int) fluidui.Ref[F] {
	if reflect.TypeFor[T]().Kind() != reflect.Interface {
		return fluidui.FieldOf[T, F](property, func(value *T) *F { return reflect.ValueOf(value).Elem().Field(index).Addr().Interface().(*F) })
	}
	return fluidui.Lens[T, F](property, func(value T) F {
		var field F
		if held := reflect.ValueOf(value); held.IsValid() {
			field, _ = held.Field(index).Interface().(F)
		}
		return field
	}, func(value T, field F) T {
		changed := reflect.New(shape).Elem()
		if held := reflect.ValueOf(value); held.IsValid() {
			changed.Set(held)
		}
		changed.Field(index).Set(reflect.ValueOf(&field).Elem())
		return changed.Interface().(T)
	})
}
