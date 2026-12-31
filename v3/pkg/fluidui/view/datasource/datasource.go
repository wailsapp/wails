// Package datasource joins pkg/data to the views: a list, a form and Save and Delete
// buttons on a record type, with no Go in them. It imports both, so that neither has to
// import the other, and a project with no data does not contain SQLite.
//
// In Go, a Source is a store and what a view needs of it:
//
//	notes, err := data.Open[Note](db)
//	...
//	source, err := datasource.New(notes, data.OrderBy("Title"))
//	...
//	fluidui.List(source.Rows, row).Key(notes.Key).Select(source.Current)
//	fluidui.FormOf(source.Current, source.Save, fields...)
//	fluidui.Button("Delete").DoWith(fluidui.With(source.Current, source.Delete))
//
// and Bind gives its parts the names a view file can use, which are the names a
// hand-written model with the same fields and methods would have.
//
// A data-source node in a view is that with no Go written. A Project is what the
// generated Register makes: it connects each node to the struct generated from the data
// file. In a development build, a file that is ahead of the build runs on a type made
// from it, by the same path, so that a new field shows with no rebuild. What ships is
// always the generated struct: a production build refuses to start without it.
//
// Hooks are methods on the struct, in a file beside the generated one:
//
//	func (n *Note) BeforeSave() error { ... }
package datasource

import (
	"reflect"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Source is a store, the rows it shows, and the record being edited. T is the struct,
// or any on a store from data.OpenType.
type Source[T any] struct {
	Store *data.Store[T]
	// Rows follows the store, and is ready to bind.
	Rows *data.Rows[T]
	// Current is the record a form edits, a copy until it is saved. It starts as a new
	// record, which is what a form on an empty table needs: with no ID until Bind gives
	// it one, and Save numbers one that has none.
	Current *fluidui.Property[T]
}

// New makes a Source of the records a query selects. It reads the database, so call it
// before the window opens or in an action.
func New[T any](store *data.Store[T], queries ...data.Query) (*Source[T], error) {
	rows, err := store.Rows(queries...)
	if err != nil {
		return nil, err
	}
	return &Source[T]{Store: store, Rows: rows, Current: fluidui.NewProperty(blank(store))}, nil
}

// blank is the record Current starts as: a draft that has no ID yet. Bind names Current,
// and under wails3 dev naming it brings back the record that was being edited before a
// rebuild, but only if the code started it the same way in both builds. A new ID each
// time would stop that, so the ID comes after the name. A type made from a file, held
// as any, still needs a draft to give it its shape.
func blank[T any](store *data.Store[T]) T {
	if boxed[T]() {
		return store.Draft()
	}
	var value T
	return value
}

// empty reports the value a list gives a Ref when its row goes, where T is any.
func empty[T any](value T) bool { return !reflect.ValueOf(&value).Elem().Elem().IsValid() }

func boxed[T any]() bool { return reflect.TypeFor[T]().Kind() == reflect.Interface }

// NewRecord starts a new record in Current.
func (s *Source[T]) NewRecord() error {
	s.Current.Set(s.Store.Draft())
	return nil
}

// Save stores a record, new or not. Current becomes the record as stored, with its ID
// and whatever BeforeSave changed, unless someone has moved on from it meanwhile.
func (s *Source[T]) Save(value T) error {
	record := value
	if boxed[T]() && empty(value) {
		record = s.Store.Draft()
	}
	stored, err := s.Store.Save(record)
	if err != nil {
		return err
	}
	if reflect.DeepEqual(s.Current.Get(), value) {
		s.Current.Set(stored)
	}
	return nil
}

// Delete removes a record. If it is the one in Current, a new record takes its place,
// so what the form shows is not a thing that has gone.
func (s *Source[T]) Delete(value T) error {
	if boxed[T]() && empty(value) {
		return nil
	}
	if err := s.Store.Delete(value); err != nil {
		return err
	}
	if s.Store.Key(s.Current.Get()) == s.Store.Key(value) {
		s.Current.Set(s.Store.Draft())
	}
	return nil
}

// Bind gives a Source its names in b: for notes, those are notes.rows, notes.current
// and each of its fields, notes.new, notes.save, notes.delete and notes.remove. A view
// using them need not change when a model written in Go takes them over.
func Bind[T any](b *view.Bindings, name string, s *Source[T]) {
	bind(b, name, s.Store.RowType().Name(), s)
}

func bind[T any](b *view.Bindings, name, kind string, s *Source[T]) {
	view.BindSource(b, view.Source[T]{Name: name, Kind: kind, Shape: s.Store.RowType(), Rows: s.Rows, Current: s.Current,
		New: s.NewRecord, Save: s.Save, Delete: s.Delete})
	// Named now, Current has whatever a rebuild handed it. A blank record, which nothing
	// was, becomes a draft with its ID.
	if current := s.Current.Get(); reflect.ValueOf(&current).Elem().IsZero() {
		s.Current.Set(s.Store.Draft())
	}
}
