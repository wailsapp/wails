package datasource

import (
	"errors"
	"fmt"
	"log"
	"reflect"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A data file's rules run in internal/datalogic, as they do in Constructor's
// Preview: what comes before a write changes or refuses the record, and what follows
// it tells the person, logs, and creates records of other objects, here in the
// project's database. This file is how a Source hands its writes to them.

// prior says which write a save is, and finds the record as it was for an update, in
// store: the source's, in the save's transaction.
func (s *Source[T]) prior(store *data.Store[T], record T) (write string, before any) {
	// A record that cannot be found is new, as is one whose integer key is still 0,
	// which Save numbers. Get compares the key as the struct holds it: an integer key
	// as text is no key of the table's, and every save of one would be a create.
	old, err := store.Get(storedKey(store, record))
	if err != nil {
		return "create", nil
	}
	return "update", old
}

// begin runs the rules before a write, which read the other records through related,
// and gives the record to store.
func (s *Source[T]) begin(write string, record T, before any, related datalogic.Related) (T, *datalogic.Write, error) {
	if s.logic == nil {
		return record, nil, nil
	}
	w, err := s.logic.BeginWith(write, record, before, related)
	if err != nil {
		return record, nil, s.refusedByRule(err)
	}
	if len(w.Set) > 0 {
		if record, err = withValues(record, w.Set); err != nil {
			return record, nil, err
		}
	}
	return record, w, nil
}

// refusedByRule is a rule's refusal as a form shows it: by the field it names, as a
// field's own check is, or else as the action's error.
func (s *Source[T]) refusedByRule(err error) error {
	var refusal *datalogic.RuleRefusal
	if !errors.As(err, &refusal) || refusal.Field == "" {
		return err
	}
	field, found := s.logic.Field(refusal.Field)
	if !found {
		return err
	}
	return &fluidui.FieldError{Field: s.fieldName(field), Message: refusal.Message}
}

// inside runs a write's steps, from the rules before it to those after it, in one
// transaction of the project's database, on the source's store in it, and with
// records that create and read in it. So the rules before a write read the records as
// the transaction has them: two saves at one moment take turns, and the second reads
// what the first wrote, as a capacity rule needs. What steps writes lands when it
// returns nil, and none of it does otherwise, a refusal included. The stores the
// rules and the links may write or read are opened first: opening one waits for the
// database's writer, which the transaction is. A source with no project has no
// database to give a transaction, and runs steps on its store, with no records.
func (s *Source[T]) inside(steps func(store *data.Store[T], records *records) error) error {
	if s.records == nil {
		return steps(s.Store, nil)
	}
	var files []string
	if s.logic != nil {
		files = s.picking.files(s.logic)
	}
	ready, err := s.records.prepareFor(files)
	if err != nil {
		return err
	}
	ready.readable(s.logic)
	return ready.db.Transaction(func(tx *data.Tx) error {
		return steps(s.Store.In(tx), ready.in(tx))
	})
}

// reading is what the rules before a write read of the other records: inside the
// write's transaction, the records as it has them; with no project, the lists the
// source holds, which show what has landed.
func (s *Source[T]) reading(records *records) datalogic.Related {
	if records == nil {
		return s.related
	}
	return records.Reading()
}

// landed runs the rules that follow a write of stored, and then what then does with
// it, a save's links. In the write's transaction, with records, what they cannot do
// keeps the write from landing, and landed returns a *datalogic.Unlanded; with no
// records the write has landed whatever they do. What the rules say is in the
// effects, for tell once the write has landed.
func (s *Source[T]) landed(write string, w *datalogic.Write, stored T, records *records, then func(stored T, records *records) (datalogic.Effects, error)) (datalogic.Effects, error) {
	if records == nil {
		effects := w.Landed(stored, nil)
		if len(effects.Problems) > 0 {
			done := map[string]string{"create": "saved", "update": "saved", "delete": "deleted"}[write]
			return datalogic.Effects{}, fmt.Errorf("%s, but %w", done, errors.Join(effects.Problems...))
		}
		return effects, nil
	}
	// What the rules before the write read of its own object is one record out.
	records.wrote(s.definition)
	effects := w.Landed(stored, records)
	if err := effects.Unlanded(write); err != nil || then == nil {
		return effects, err
	}
	// What the save picks lands with it, or keeps it out.
	linked, err := then(stored, records)
	if err != nil {
		return effects, err
	}
	effects = datalogic.JoinEffects(effects, linked)
	return effects, effects.Unlanded(write)
}

// tell shows what a write's rules say, and logs what they log.
func (s *Source[T]) tell(effects datalogic.Effects) {
	for _, notice := range effects.Notices {
		if s.notify != nil {
			s.notify(view.Toast{Title: notice.Title, Description: notice.Body})
		}
	}
	for _, line := range effects.Logs {
		log.Printf("%s: %s", line.Rule, line.Message)
	}
}

// withValues sets fields of a record by ID, from values as a sample gives them.
// Nothing empties a field.
func withValues[T any](record T, values map[string]any) (T, error) {
	held := reflect.ValueOf(&record).Elem()
	boxed := held.Kind() == reflect.Interface
	if boxed {
		copied := reflect.New(held.Elem().Type()).Elem()
		copied.Set(held.Elem())
		held = copied
	}
	for i := range held.NumField() {
		value, given := values[fieldID(held.Type().Field(i))]
		if !given {
			continue
		}
		if value == nil {
			held.Field(i).SetZero()
			continue
		}
		if err := setSample(held.Field(i), value); err != nil {
			return record, fmt.Errorf("%s: %w", held.Type().Field(i).Name, err)
		}
	}
	if boxed {
		if typed, ok := held.Interface().(T); ok {
			record = typed
		}
	}
	return record, nil
}

// records is where a project's rules create records: its database, on the store of
// each object, which every data-source of that object shares, so their lists show
// what a rule created. Those from prepare create in a transaction, given by in, on
// stores opened beforehand.
type records struct {
	p     *Project
	db    *data.DB
	tx    *data.Tx
	ready map[string]opened
	// lists read every record of the objects the rules read, in a transaction or, with
	// none, by itself.
	lists map[string]lister
	// failed are the objects whose stores could not be opened, and why.
	failed map[string]error
	// read is what Reading has read of each object since it last created one.
	read map[string]*datalogic.Index
	// defined and logics are the data file and logic of each object that is ready or
	// readable, as they were when the write began. Inside its transaction they are
	// read from here, not from the project behind its lock, which a rebuild can hold
	// while it waits for the transaction.
	defined map[string]*dataobject.Object
	logics  map[string]*datalogic.Logic
}

// lister reads every record of an object, by field ID.
type lister func(tx *data.Tx) ([]map[string]any, error)

// creator stores a record a rule makes, in a transaction or, with none, by itself.
type creator func(tx *data.Tx, values map[string]any) (map[string]any, error)

// prepare opens the store of every object a write of logic's object may create
// records of, through its rules and theirs, and keeps each one's creator.
func (r *records) prepare(logic *datalogic.Logic) (*records, error) {
	ready, err := r.prepareFor(logic.Creates())
	if err == nil {
		ready.readable(logic)
	}
	return ready, err
}

// prepareFor opens the store of each object of files, and of every object their
// rules may create records of, and keeps each one's creator, and what lists the
// records their rules read.
func (r *records) prepareFor(files []string) (*records, error) {
	ready := &records{p: r.p, ready: map[string]opened{}, lists: map[string]lister{}, failed: map[string]error{},
		defined: map[string]*dataobject.Object{}, logics: map[string]*datalogic.Logic{}}
	pending := slices.Clone(files)
	for len(pending) > 0 {
		file := pending[0]
		pending = pending[1:]
		if _, done := ready.ready[file]; done || ready.failed[file] != nil {
			continue
		}
		store, err := r.open(file)
		if err != nil {
			// The rule that creates one says so when it runs.
			ready.failed[file] = err
			continue
		}
		ready.ready[file], ready.lists[file] = store, store.list
		ready.know(file)
		if made, err := r.Logic(file); err == nil {
			pending = append(pending, made.Creates()...)
			ready.readable(made)
		}
	}
	r.p.mu.Lock()
	defer r.p.mu.Unlock()
	if err := r.p.database(); err != nil {
		return nil, err
	}
	ready.db = r.p.db
	return ready, nil
}

// Together runs do in one transaction of the project's database, on the stores of
// objects and of what their rules create, opened beforehand: what do creates lands
// when it returns nil, and none of it does otherwise. A schedule's run is written
// this way, as a save and the records its rules create are.
func (r *records) Together(objects []string, do func(datalogic.Records) error) error {
	ready, err := r.prepareFor(objects)
	if err != nil {
		return err
	}
	return ready.db.Transaction(func(tx *data.Tx) error {
		return do(ready.in(tx))
	})
}

// readable opens the stores of what logic reads of other records, so that its rules
// can read them inside a transaction, which could not wait to open one.
func (r *records) readable(logic *datalogic.Logic) {
	for _, file := range logic.Reaches() {
		if _, done := r.lists[file]; done {
			continue
		}
		if store, err := r.open(file); err == nil {
			r.lists[file] = store.list
			r.know(file)
		}
	}
}

// know keeps the data file and logic of an object, as the project has them now.
func (r *records) know(file string) {
	r.p.mu.Lock()
	defer r.p.mu.Unlock()
	if known := r.p.objects[file]; known != nil && r.defined != nil {
		r.defined[file], r.logics[file] = known.definition, known.logic
	}
}

// wrote forgets what Reading has read of the object of definition, which a source
// has just written itself, so that what reads it next reads the write; with no
// definition to say which, it forgets them all.
func (r *records) wrote(definition *dataobject.Object) {
	if definition == nil {
		clear(r.read)
		return
	}
	delete(r.read, definition.File)
}

// in is the same records, creating in tx.
func (r *records) in(tx *data.Tx) *records {
	return &records{p: r.p, db: r.db, tx: tx, ready: r.ready, lists: r.lists, failed: r.failed, read: map[string]*datalogic.Index{},
		defined: r.defined, logics: r.logics}
}

// Reading is what the rules that follow a write read of the other records: the
// database as the write's transaction has it, with what the rules have created a
// moment before, which the lists a view holds show only once it lands.
func (r *records) Reading() datalogic.Related {
	return datalogic.Indexes(r.index)
}

// index is every record of the object in file, as the transaction has them.
func (r *records) index(file string) *datalogic.Index {
	if index := r.read[file]; index != nil {
		return index
	}
	list := r.lists[file]
	if list == nil {
		if r.tx != nil {
			return nil // opening it now would wait for the transaction
		}
		store, err := r.open(file)
		if err != nil {
			return nil
		}
		list = store.list
	}
	definition, kept := r.defined[file]
	if !kept {
		r.p.mu.Lock()
		if known := r.p.objects[file]; known != nil {
			definition = known.definition
		}
		r.p.mu.Unlock()
	}
	if definition == nil {
		return nil
	}
	found, err := list(r.tx)
	if err != nil {
		return nil
	}
	index := datalogic.NewIndex(definition, found)
	if r.read != nil {
		r.read[file] = index
	}
	return index
}

func (r *records) Logic(file string) (*datalogic.Logic, error) {
	if logic := r.logics[file]; logic != nil {
		return logic, nil
	}
	r.p.mu.Lock()
	defer r.p.mu.Unlock()
	known := r.p.objects[file]
	if known == nil || known.logic == nil {
		return nil, fmt.Errorf("there is no data file %s%s", file, dataobject.Extension)
	}
	return known.logic, nil
}

func (r *records) Create(file string, values map[string]any) (map[string]any, error) {
	store, err := r.store(file)
	if err != nil {
		return nil, err
	}
	delete(r.read, file) // what Reading read of it has one more record
	return store.create(r.tx, values)
}

// Linked lists the records of an object whose field, by ID, holds value, as the write
// they are part of sees them.
func (r *records) Linked(file, field string, value any) ([]map[string]any, error) {
	store, err := r.store(file)
	if err != nil {
		return nil, err
	}
	return store.linked(r.tx, field, value)
}

// Remove deletes the record of an object with a key, in the write it is part of.
func (r *records) Remove(file string, key any) error {
	store, err := r.store(file)
	if err != nil {
		return err
	}
	delete(r.read, file) // what Reading read of it has one record fewer
	return store.remove(r.tx, key)
}

// store is an object's store, made ready for the write, or opened now if there is no
// transaction to wait for.
func (r *records) store(file string) (opened, error) {
	store, ready := r.ready[file]
	if ready {
		return store, nil
	}
	if err := r.failed[file]; err != nil {
		return opened{}, err
	}
	if r.tx != nil {
		// Opening it now would wait for the transaction this write is part of.
		return opened{}, fmt.Errorf("%s%s was not ready for the write", file, dataobject.Extension)
	}
	return r.open(file)
}

// open opens the store of an object, on the generated struct where the build has it
// and else on a type made from its file, and returns what creates and lists its
// records.
func (r *records) open(file string) (opened, error) {
	r.p.mu.Lock()
	known := r.p.objects[file]
	if known == nil || known.shape == nil {
		r.p.mu.Unlock()
		return opened{}, fmt.Errorf("there is no data file %s%s", file, dataobject.Extension)
	}
	if err := r.p.database(); err != nil {
		r.p.mu.Unlock()
		return opened{}, err
	}
	compiled := known.shape == known.compiled && !known.takenOver && known.open != nil
	if !compiled {
		known.takenOver = true
	}
	var unique []dataobject.Field
	if known.logic != nil {
		unique = known.logic.Unique()
	}
	db, table, shape, open := r.p.db, known.table, known.shape, known.open
	r.p.mu.Unlock()
	if compiled {
		return open(db, unique)
	}
	store, err := data.OpenType(db, table, shape)
	if err != nil {
		return opened{}, err
	}
	return openedOf(store, unique)
}

// opened is an object's store as rules and schedules reach it: create stores a record
// a rule makes, and list reads every record, by field ID, for a schedule to look
// through and a rule to read, in a transaction or by itself.
type opened struct {
	create creator
	list   lister
	// linked lists the records whose field, by ID, holds a value, and remove deletes
	// one by its key, in a transaction or, with none, by themselves: a save's links.
	linked func(tx *data.Tx, field string, value any) ([]map[string]any, error)
	remove func(tx *data.Tx, key any) error
}

// openedOf keeps a store's unique fields unique, which a data-source of it does too,
// and returns what creates and lists its records.
func openedOf[T any](store *data.Store[T], unique []dataobject.Field) (opened, error) {
	if err := store.Unique(goNames(store.RowType(), unique)...); err != nil {
		return opened{}, err
	}
	create := func(tx *data.Tx, values map[string]any) (map[string]any, error) {
		in := store
		if tx != nil {
			in = store.In(tx)
		}
		created, err := createIn(in, values)
		var taken *data.TakenError
		if errors.As(err, &taken) {
			// Said as the data file's unique check says it, by its field.
			for _, field := range unique {
				if names := goNames(store.RowType(), []dataobject.Field{field}); len(names) == 1 && names[0] == taken.Field {
					return nil, datalogic.UniqueRefusal(field)
				}
			}
		}
		return created, err
	}
	in := func(tx *data.Tx) *data.Store[T] {
		if tx != nil {
			return store.In(tx)
		}
		return store
	}
	linked := func(tx *data.Tx, field string, value any) ([]map[string]any, error) {
		names := goNames(store.RowType(), []dataobject.Field{{ID: field}})
		if len(names) != 1 {
			return nil, fmt.Errorf("%s has no field %s", store.RowType().Name(), field)
		}
		found, err := in(tx).List(data.Where(names[0], "=", asField(store.RowType(), names[0], value)))
		if err != nil {
			return nil, err
		}
		records := make([]map[string]any, len(found))
		for i, record := range found {
			records[i] = datalogic.Values(record)
		}
		return records, nil
	}
	remove := func(tx *data.Tx, key any) error {
		record, err := in(tx).Get(asField(store.RowType(), keyName(store.RowType()), key))
		if errors.Is(err, data.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return in(tx).Delete(record)
	}
	list := func(tx *data.Tx) ([]map[string]any, error) { return listIn(in(tx)) }
	return opened{create: create, list: list, linked: linked, remove: remove}, nil
}

// createIn stores a new record made from values, and returns it as stored.
func createIn[T any](store *data.Store[T], values map[string]any) (map[string]any, error) {
	record, err := withValues(store.Draft(), values)
	if err != nil {
		return nil, err
	}
	// Save puts a record with a key over the one with that key: a create adds one, so
	// a key a record already has is refused, as memory refuses it.
	if key := keyIn(store.RowType(), record); key.IsValid() && !key.IsZero() {
		if _, err := store.Get(key.Interface()); err == nil {
			return nil, datalogic.KeyTaken(key.Interface())
		} else if !errors.Is(err, data.ErrNotFound) {
			return nil, err
		}
	}
	stored, err := store.Save(record)
	if err != nil {
		return nil, err
	}
	return datalogic.Values(stored), nil
}

// asField is value as the struct field called name holds it: the record values give
// numbers as float64, which a query of an int field refuses.
func asField(shape reflect.Type, name string, value any) any {
	field, ok := shape.FieldByName(name)
	given := reflect.ValueOf(value)
	if !ok || !given.IsValid() || given.Type() == field.Type {
		return value
	}
	if isNumber(given.Kind()) && isNumber(field.Type.Kind()) {
		return given.Convert(field.Type).Interface()
	}
	return value
}

// storedKey is a record's key as Get compares it.
func storedKey[T any](store *data.Store[T], record T) any {
	if key := keyIn(store.RowType(), record); key.IsValid() {
		return key.Interface()
	}
	return store.Key(record)
}

// keyIn is a record's key as its struct holds it, which Get compares, or no value for
// a record that is no struct.
func keyIn(shape reflect.Type, record any) reflect.Value {
	held := reflect.ValueOf(record)
	for held.Kind() == reflect.Interface || held.Kind() == reflect.Pointer {
		if held.IsNil() {
			return reflect.Value{}
		}
		held = held.Elem()
	}
	if held.Kind() != reflect.Struct {
		return reflect.Value{}
	}
	return held.FieldByName(keyName(shape))
}

// keyName is the name of a record's key field, as the store picks it: the field
// tagged key, or else the one called ID.
func keyName(shape reflect.Type) string {
	named := ""
	for i := range shape.NumField() {
		if _, options, _ := strings.Cut(shape.Field(i).Tag.Get("data"), ","); slices.Contains(strings.Split(options, ","), "key") {
			return shape.Field(i).Name
		}
		if shape.Field(i).Name == "ID" {
			named = "ID"
		}
	}
	return named
}
