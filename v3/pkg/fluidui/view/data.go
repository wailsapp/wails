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
	// Computed reads a value a row shows that its struct does not hold, such as a
	// data file's computed values, by its name in a view. known is false for a name
	// it does not have. It is asked before the row's fields, so it can show a field
	// another way, as a reference shows the record it points at. It may be nil.
	Computed func(row T, name string) (text string, known bool)
	// Choices are the values a field may take, by the field's name in a view, which
	// BindSource registers for a select's items: notes.choices.status. It may be nil.
	Choices map[string][]string
	// Money are the fields and computed values that hold money, by their names in a
	// view, and the ISO 4217 code of each one's currency: price is GBP. A table, a stat
	// and a chart bound to the rows show them as money, £82.60, unless the view gives
	// a format, and a form's field shows and reads them with the currency's decimals.
	// It may be nil.
	Money map[string]string
	// Locale writes the records' numbers and money in a locale's separators, such as
	// de-DE: 1.234,50 €. Empty is English's, 1,234.50.
	Locale string
	// ExportCSV writes the rows to a CSV file the person chooses, as a view shows them,
	// and ImportCSV adds rows from one. Either may be nil. See csv.go.
	ExportCSV func(CSVExport) error
	ImportCSV func() error
	// Version, if set, changes when what Computed reads beyond a row has changed, such
	// as the records a total adds up: a row is made again when its value or Version
	// changes, so it shows the total as it is now. It may be nil.
	Version fluidui.Ref[uint64]
	// Options are the choices of a field that follow something else, by its name in
	// a view, each value|label as a select's items are: a reference's records, by what
	// shows for each. They are registered as notes.options.customer.
	Options map[string]fluidui.Ref[[]string]
	// Waiting, for a source that follows another's chosen record, is what a view of it
	// says while nothing is chosen, Choose an invoice, and is empty once something is.
	// It is registered as lines.waiting. It may be nil.
	Waiting fluidui.Ref[string]
	// Picks are the links through which its records pick many records of another, by
	// the link's name in a view: a student picks courses through enrolment. Each is
	// registered as notes.picks.<link>, what the record being edited picks, and
	// notes.picks.<link>.options, the records it can pick, for a multiple
	// toggle-group's value and items. Saving the record saves what it picks. It may
	// be nil.
	Picks map[string]Picks
}

// Picks are what a record picks through one link: the keys of the records picked,
// comma-separated as a multiple toggle-group holds them, and the records there are
// to pick, each value|label as a select's items are.
type Picks struct {
	Picked  *fluidui.Property[string]
	Options fluidui.Ref[[]string]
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
//	notes.choices.status   the choices of a field that has them
//	notes.put              saves the row it is given, as a table's row buttons do
//	notes.exportCSV        writes the rows to a CSV file, as the view shows them
//	notes.importCSV        adds rows from a CSV file
//	notes.options.customer the records a reference can point at, for a select
//	notes.waiting          what a source following another says while nothing is chosen
//	notes.picks.tags       what the record being edited picks through a link
//	notes.picks.tags.options the records it can pick
//
// Go comes first: a name already registered from Go is left as it is, so an action of
// a hand-written model replaces the source's own. Called again, as it is when a file
// changes in a development run, it replaces what it registered before.
func BindSource[T any](b *Bindings, source Source[T]) {
	name, kind := source.Name, valueKind(source.Kind)
	if b.claim(name + ".rows") {
		bindRows(b, name+".rows", source.Rows, "[]"+kind, source.Shape, source.Computed)
		if source.Version != nil {
			bound := b.properties[name+".rows"]
			rows := bound.rows.(typedRows[T])
			rows.version = source.Version
			bound.rows = rows
			b.properties[name+".rows"] = bound
		}
	}
	for _, field := range sortedKeys(source.Options) {
		if options := name + ".options." + field; b.claim(options) {
			bindOptions(b, options, source.Options[field])
		}
	}
	if source.Waiting != nil && b.claim(name+".waiting") {
		bindWaiting(b, name+".waiting", source.Waiting)
	}
	for _, link := range sortedKeys(source.Picks) {
		picks, picked := source.Picks[link], name+".picks."+link
		if picks.Picked != nil && b.claim(picked) {
			Bind(b, picked, picks.Picked)
		}
		if picks.Options != nil && b.claim(picked+".options") {
			bindOptions(b, picked+".options", picks.Options)
		}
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
	for _, field := range sortedKeys(source.Choices) {
		if full := name + ".choices." + field; b.claim(full) {
			BindReadOnly(b, full, fluidui.NewProperty(slices.Clone(source.Choices[field])))
		}
	}
	if b.claim(name + ".put") {
		actionOf(b, name+".put", source.Save, kind)
	}
	b.bindFormats(name, source.Shape, source.Money, source.Locale)
	b.bindCSV(name, source.ExportCSV, source.ImportCSV)
}

// bindOptions registers a list of choices that a view can only read.
func bindOptions(b *Bindings, name string, options fluidui.Ref[[]string]) {
	b.properties[name] = boundProperty{kind: listValue, readOnly: true, ref: options,
		get: func() any { return options.Get() }, set: func(any) {}, markSecret: func() {}, secret: func() bool { return false }}
}

// bindWaiting registers what a following source says while nothing is chosen, which
// a view can only read.
func bindWaiting(b *Bindings, name string, waiting fluidui.Ref[string]) {
	b.properties[name] = boundProperty{kind: stringValue, readOnly: true, ref: waiting,
		get: func() any { return waiting.Get() }, set: func(any) {}, markSecret: func() {}, secret: func() bool { return false }}
}

// waiting is what the source whose rows a view binds, products.rows, says while it
// waits for another's record to be chosen, or nil when it follows none.
func (b *Bindings) waiting(rows string) fluidui.Ref[string] {
	bound, ok := b.properties[strings.TrimSuffix(rows, ".rows")+".waiting"]
	if !ok {
		return nil
	}
	ref, _ := bound.ref.(fluidui.Ref[string])
	return ref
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
	// Order is field and computed value names as a view spells them, each with a
	// leading - to reverse it.
	Order []string
	// Limit is the most rows to show. Zero is no limit.
	Limit int
	// Where is an expression a row must make true to be shown. Empty shows them all.
	Where string
	// Follows names another data-source of the view: this one shows only the records
	// whose reference points at that one's current record, an invoice's lines, and
	// none while nothing is chosen. FollowsBy names the reference, when the object
	// has more than one to that source's object.
	Follows, FollowsBy string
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
		where, _ := props["where"].(string)
		source.Where = strings.TrimSpace(where)
		follows, _ := props["follows"].(string)
		by, _ := props["followsBy"].(string)
		source.Follows, source.FollowsBy = strings.TrimSpace(follows), strings.TrimSpace(by)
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
