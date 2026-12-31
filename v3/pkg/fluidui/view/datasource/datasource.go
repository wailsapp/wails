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

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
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

	// logic is a data file's computed values and rules, which a Project gives the
	// sources it makes, notify shows what a rule says, and records is where its rules
	// create records.
	logic   *datalogic.Logic
	notify  func(view.Toast)
	records *records
	// name is what Bind named it, which a refusal names its field by.
	name string
	// definition is the data file the records are of, which a CSV file's columns are
	// read and written by. Without one there is no exportCSV or importCSV.
	definition *dataobject.Object
	// shown is the rows a view shows when Go picks or orders them, not the database.
	shown fluidui.Ref[[]T]
	// related is the other objects' records the logic reads, version changes with
	// them, and options are the choices of the references. See Project.reading.
	related datalogic.Related
	version fluidui.Ref[uint64]
	options map[string]fluidui.Ref[[]string]
	// waiting is what its views say while the source it follows has nothing chosen.
	waiting fluidui.Ref[string]
	// picking is what its records pick through links, and what the record being
	// edited picks: see links.go. It is nil for an object with no links.
	picking *picking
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

// NewRecord starts a new record in Current, which picks nothing through its links.
func (s *Source[T]) NewRecord() error {
	draft := s.draft()
	// Drafts of an object with a number key all have the key 0 until they are saved,
	// so the draft this replaces may have its key and what it picked.
	s.picking.fresh(s.Store.Key(draft))
	s.Current.Set(draft)
	return nil
}

// Save stores a record, new or not. Current becomes the record as stored, with its ID
// and whatever BeforeSave changed, unless someone has moved on from it meanwhile.
func (s *Source[T]) Save(value T) error {
	record := value
	if boxed[T]() && empty(value) {
		record = s.Store.Draft()
	}
	var stored T
	var effects datalogic.Effects
	var err error
	held := s.picking.held()
	if s.logic == nil {
		stored, err = s.Store.Save(record)
	} else {
		stored, effects, err = s.write(record, held)
	}
	if err != nil {
		return err
	}
	if reflect.DeepEqual(s.Current.Get(), value) {
		s.picking.saved(s.Store.Key(stored), held)
		s.Current.Set(stored)
	}
	s.tell(effects)
	return nil
}

// write saves a record through its data file, step by step as datalogic.Memory writes
// one for Preview: a new record takes its defaults, the rules before the write run and
// may change or refuse it, the checks judge it, it is stored, and the rules that
// follow it run, and then the links the person picked, as held has them, are written.
// Every step reads and writes inside the one transaction, so a rule before the write
// reads the records as the write will land among them.
func (s *Source[T]) write(record T, held map[string]string) (T, datalogic.Effects, error) {
	var linking func(T, *records) (datalogic.Effects, error)
	if picks := s.picking.changed(held); len(picks) > 0 {
		linking = func(stored T, records *records) (datalogic.Effects, error) {
			return datalogic.SaveLinks(s.picking.links, s.keyOf(stored), picks, records, datalogic.Now())
		}
	}
	var stored T
	var effects datalogic.Effects
	err := s.inside(func(store *data.Store[T], records *records) error {
		write, before := s.prior(store, record)
		values := record
		var err error
		if write == "create" {
			// Defaults first, so the rules read the record as it will be stored.
			if values, err = setValues(values, s.logic.Fill(values, datalogic.Now())); err != nil {
				return err
			}
		}
		values, w, err := s.begin(write, values, before, s.reading(records))
		if err != nil {
			return err
		}
		// The checks read the record after the rules set its fields.
		if values, err = s.checked(values, write); err != nil {
			return err
		}
		if stored, err = store.Save(values); err != nil {
			return s.takenRefusal(err)
		}
		effects, err = s.landed(write, w, stored, records, linking)
		return err
	})
	if err != nil {
		return stored, datalogic.Effects{}, err
	}
	return stored, effects, nil
}

// computed reads a data file's computed value of a row, by its name in a view.
func (s *Source[T]) computed(row T, name string) (string, bool) {
	return s.logic.ValueWith(row, name, s.related)
}

// Delete removes a record. If it is the one in Current, a new record takes its place,
// so what the form shows is not a thing that has gone.
func (s *Source[T]) Delete(value T) error {
	if boxed[T]() && empty(value) {
		return nil
	}
	var effects datalogic.Effects
	if s.logic == nil {
		if err := s.Store.Delete(value); err != nil {
			return err
		}
	} else if err := s.inside(func(store *data.Store[T], records *records) error {
		// The rules read the record as it is stored, not as the row that was pressed.
		before := any(value)
		if stored, err := store.Get(storedKey(store, value)); err == nil {
			before, value = stored, stored
		}
		_, w, err := s.begin("delete", value, before, s.reading(records))
		if err != nil {
			return err
		}
		if err := store.Delete(value); err != nil {
			return err
		}
		effects, err = s.landed("delete", w, value, records, nil)
		return err
	}); err != nil {
		return err
	}
	if s.Store.Key(s.Current.Get()) == s.Store.Key(value) {
		s.NewRecord()
	}
	s.tell(effects)
	return nil
}

// Bind gives a Source its names in b: for notes, those are notes.rows, notes.current
// and each of its fields, notes.new, notes.save, notes.delete and notes.remove. A view
// using them need not change when a model written in Go takes them over.
func Bind[T any](b *view.Bindings, name string, s *Source[T]) {
	bind(b, name, s.Store.RowType().Name(), s)
}

func bind[T any](b *view.Bindings, name, kind string, s *Source[T]) {
	source := view.Source[T]{Name: name, Kind: kind, Shape: s.Store.RowType(), Rows: s.Rows, Current: s.Current,
		New: s.NewRecord, Save: s.Save, Delete: s.Delete}
	if s.shown != nil {
		source.Rows = s.shown
	}
	if s.logic != nil {
		source.Computed = s.computed
		source.Choices = s.logic.Choices()
		source.Money, source.Locale = s.logic.Money(), s.logic.Locale()
	}
	if s.definition != nil {
		source.ExportCSV, source.ImportCSV = s.exportCSV, s.importCSV
	}
	s.name = name
	source.Version, source.Options, source.Waiting = s.version, s.options, s.waiting
	if s.picking != nil {
		source.Picks = map[string]view.Picks{}
		for _, link := range s.picking.links {
			source.Picks[link.Name] = view.Picks{Picked: s.picking.picks[link.Name], Options: s.picking.options[link.Name]}
		}
	}
	view.BindSource(b, source)
	// Named now, Current has whatever a rebuild handed it. A blank record, which nothing
	// was, becomes a draft with its ID.
	if current := s.Current.Get(); reflect.ValueOf(&current).Elem().IsZero() {
		s.Current.Set(s.draft())
	} else if s.logic != nil && untouched(current) {
		// A draft nobody has typed into takes the file's defaults, which may have come
		// with the file since it was made.
		if record, err := setValues(current, s.logic.Defaults(datalogic.Now())); err == nil {
			s.Current.Set(record)
		}
	}
}

// keyOf is a record's key, as its fields by ID hold it.
func (s *Source[T]) keyOf(record T) any {
	if s.definition == nil {
		return s.Store.Key(record)
	}
	return datalogic.Values(record)[s.definition.Key().ID]
}

// showPicks shows what the record a form now edits picks through each link: what it
// was saved with, or nothing for a new one.
func (s *Source[T]) showPicks(record T) {
	if s.picking != nil {
		s.picking.load(s.Store.Key(record), s.keyOf(record))
	}
}
