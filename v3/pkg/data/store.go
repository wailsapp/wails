package data

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"weak"
)

// Store reads and writes records of type T. It is safe to use from any goroutine.
//
// Its methods wait for the database, so call them in an action, as Element.Do,
// Element.DoWith and FormOf do, and not in a callback on the UI thread. Put and
// Delete have the shape those take:
//
//	fluidui.FormOf(current, notes.Put, fields...).ID("note")
//	fluidui.Button("Delete").ID("delete").DoWith(fluidui.With(current, notes.Delete))
type Store[T any] struct {
	db    *DB
	table *table
	// boxed means T is an interface, so each value holds a struct of table.row. See
	// OpenType.
	boxed bool

	// version counts writes that have landed.
	version atomic.Uint64
	mu      sync.Mutex
	lists   []weak.Pointer[Rows[T]]
	// unique are the fields Unique keeps unique, by their place in table.fields.
	unique []int

	// tx is the transaction a store from In takes part in, and root the store it is
	// of, whose lists and count of writes it keeps.
	tx   *Tx
	root *Store[T]
}

// Open opens the store of T, named after the struct: a Note is in table note,
// and an OrderLine in order_line. Fields map to columns:
//
//	type Note struct {
//		ID    string    // the key, by its name
//		Title string
//		Made  time.Time
//		Tags  []string  // held as JSON
//	}
//
// T must be a struct. Strings, bools, ints, floats, time.Time and []byte are held as
// such, and slices, maps, structs and pointers as JSON. Times are held in UTC and
// read back in local time. Unexported fields are left out, and so is a field tagged
// `data:"-"`.
//
// The key is the field called ID, or the one tagged `data:",key"`, and is a string or
// an integer. Each Open of a T on a DB returns the same store.
//
// Open compares the struct with the table in one transaction, adding what is new. A
// field is known by its ID: its Go name, or a tag such as `data:"title"`. To rename a
// field, keep its ID, which is a tag holding the old name if it has no tag yet:
//
//	Heading string `data:"Title"` // was Title
//
// The column stays, with its values, and the old name is remembered as old. A field
// with no tag that has a name another field used to have makes Open fail, as a query
// with that name does, because that is Go that missed the rename. A field left out
// of the struct leaves its column and values in place, for it to come back to. A
// column is never dropped.
//
// A change of type works if what is stored reads as the new type, which is checked
// against the rows: ints of another size, int to float, bool to int, and JSON the new
// type can parse. Anything else fails with a *SchemaError and changes nothing.
func Open[T any](db *DB) (*Store[T], error) { return OpenTable[T](db, "") }

// OpenTable is Open with the table's name given, so that a struct can be renamed and
// keep its table. A struct with no name of its own needs it.
func OpenTable[T any](db *DB, name string) (*Store[T], error) {
	return openStoreOf[T](db, name, reflect.TypeFor[T](), false)
}

// OpenType is OpenTable for a struct type that is only known when the program runs,
// such as one from reflect.StructOf, which no type parameter can name. It is the same
// store in every way but that: the same table, migration, lists and field tags, with
// each record a value of row held in an any. Its methods refuse a value of another
// type.
//
//	row := reflect.StructOf(fields)
//	notes, err := data.OpenType(db, "note", row)
//	...
//	found, err := notes.List(data.OrderBy("Title"))
//	first := found[0] // a value of row
//
// A type made at run time has no methods, so BeforeSave and BeforeDelete do not run.
// A struct written in Go is what an application ships: this is how a tool, or a
// development run, works with one that has not been compiled yet.
//
// Unlike OpenTable, it takes over a table already open with another type, so that the
// shape can change while a program runs. The earlier store keeps working on its own
// columns, but neither hears of the other's writes, so stop using it.
func OpenType(db *DB, name string, row reflect.Type) (*Store[any], error) {
	if row == nil {
		return nil, errors.New("data: OpenType needs a struct type")
	}
	return openStoreOf[any](db, name, row, true)
}

func openStoreOf[T any](db *DB, name string, row reflect.Type, takeOver bool) (*Store[T], error) {
	t, err := describe(name, row)
	if err != nil {
		return nil, err
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return nil, ErrClosed
	}
	if open, ok := db.stores[t.name]; ok {
		if store, same := open.store.(*Store[T]); same && open.row == row {
			return store, nil
		}
		if !takeOver {
			return nil, fmt.Errorf("data: table %s is already open as %s, so it cannot be opened as %s", t.name, typeName(open.row), typeName(row))
		}
	}
	db.writer.Lock()
	defer db.writer.Unlock()
	tx, err := db.sql.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := t.migrate(tx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	store := &Store[T]{db: db, table: t, boxed: reflect.TypeFor[T]().Kind() == reflect.Interface}
	db.stores[t.name] = openStore{row: row, store: store}
	return store, nil
}

// RowType returns the struct each record is. Where T is that struct it says nothing
// new; on a store from OpenType it is what T cannot say.
func (s *Store[T]) RowType() reflect.Type { return s.table.row }

// row returns a struct that can be written to, holding value.
func (s *Store[T]) row(value *T) (reflect.Value, error) {
	if !s.boxed {
		return reflect.ValueOf(value).Elem(), nil
	}
	given := reflect.ValueOf(value).Elem().Elem()
	if !given.IsValid() || given.Type() != s.table.row {
		return reflect.Value{}, fmt.Errorf("data: a record of %s cannot be a %T", s.table.name, *value)
	}
	row := reflect.New(s.table.row).Elem()
	row.Set(given)
	return row, nil
}

func (s *Store[T]) value(row reflect.Value) T { return row.Interface().(T) }

// Draft returns a new record that is not stored yet: every field empty, and a string
// key filled in with NewID. An integer key stays zero, and Save numbers the record.
func (s *Store[T]) Draft() T {
	row := reflect.New(s.table.row).Elem()
	if s.table.key.kind == kindText {
		row.Field(s.table.key.index).SetString(NewID())
	}
	return s.value(row)
}

// Key returns value's ID as text, which is what a list's Key takes:
//
//	fluidui.List(all, row).ID("notes").Key(notes.Key)
func (s *Store[T]) Key(value T) string {
	row, err := s.row(&value)
	if err != nil {
		return ""
	}
	return fmt.Sprint(row.Field(s.table.key.index).Interface())
}

// Get returns the record with the given ID, or ErrNotFound.
func (s *Store[T]) Get(id any) (T, error) {
	var value T
	key, err := s.table.key.comparable(id)
	if err != nil {
		return value, err
	}
	found, err := s.read(fmt.Sprintf(" WHERE %s = ? LIMIT 1", quote(s.table.key.column)), []any{key})
	if err != nil {
		return value, err
	}
	if len(found) == 0 {
		return value, fmt.Errorf("%w: %s %v", ErrNotFound, s.table.name, id)
	}
	return found[0], nil
}

// List returns the records a Query selects, or all of them, in the order they were
// added unless it says otherwise.
func (s *Store[T]) List(queries ...Query) ([]T, error) {
	plan, err := s.table.plan(queries)
	if err != nil {
		return nil, err
	}
	return s.read(plan.where+plan.order, plan.args)
}

// Count returns how many records a Query's conditions select, or how many there are,
// without reading them.
func (s *Store[T]) Count(queries ...Query) (int, error) {
	plan, err := s.table.plan(queries)
	if err != nil {
		return 0, err
	}
	through, done, err := s.reading()
	if err != nil {
		return 0, err
	}
	defer done()
	var count int
	err = through.QueryRow("SELECT count(*) FROM "+quote(s.table.name)+plan.where, plan.args...).Scan(&count)
	return count, err
}

func (s *Store[T]) read(clause string, args []any) ([]T, error) {
	through, done, err := s.reading()
	if err != nil {
		return nil, err
	}
	defer done()
	rows, err := through.Query("SELECT "+s.table.columns+" FROM "+quote(s.table.name)+clause, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	fields := s.table.fields
	held := make([]any, len(fields))
	targets := make([]any, len(fields))
	for i := range held {
		targets[i] = &held[i]
	}
	var values []T
	for rows.Next() {
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		row := reflect.New(s.table.row).Elem()
		for i, f := range fields {
			if err := f.decode(row.Field(f.index), held[i]); err != nil {
				return nil, err
			}
		}
		values = append(values, s.value(row))
	}
	return values, rows.Err()
}

// BeforeSaver is a struct that has a say in being written. A hook is a method on the
// pointer, so that it can change the record, and it runs in Put, PutAll, Add and Save
// before anything is written. An error stops the write and is what the write returns:
//
//	func (n *Note) BeforeSave() error {
//		if n.Title == "" {
//			return errors.New("a note needs a title")
//		}
//		n.Changed = time.Now()
//		return nil
//	}
type BeforeSaver interface{ BeforeSave() error }

// BeforeDeleter is a struct that has a say in being deleted. It is called on the value
// given to Delete, of which only the ID may be set.
type BeforeDeleter interface{ BeforeDelete() error }

func beforeSave(row reflect.Value) error {
	if hook, ok := row.Addr().Interface().(BeforeSaver); ok {
		return hook.BeforeSave()
	}
	return nil
}

// Put stores value: it adds a record if none has its ID, and otherwise updates that
// record. Its ID must be set, or Put returns ErrNoID. When Put returns, every list
// from Rows shows the change.
//
// It takes a value and returns only an error, so that it is the submit of a form or
// the function of a With as it stands. Reading the lists is part of the call, so to
// store many records use PutAll, which does that once.
func (s *Store[T]) Put(value T) error { return s.PutAll([]T{value}) }

// Save stores value and returns it as stored, for a record that may be new: with no
// ID it is an Add, and otherwise a Put. What comes back can differ from what went in,
// by its new ID and whatever BeforeSave changed, so it is what a draft should become.
func (s *Store[T]) Save(value T) (T, error) {
	row, err := s.row(&value)
	if err != nil {
		return value, err
	}
	if row.Field(s.table.key.index).IsZero() {
		return s.Add(value)
	}
	if err := s.putRows([]reflect.Value{row}); err != nil {
		return value, err
	}
	return s.value(row), nil
}

// PutAll is Put for many records, in one transaction: all land or none do.
func (s *Store[T]) PutAll(values []T) error {
	// BeforeSave writes to what it is given, and these are the caller's.
	values = slices.Clone(values)
	rows := make([]reflect.Value, len(values))
	for i := range values {
		row, err := s.row(&values[i])
		if err != nil {
			return err
		}
		rows[i] = row
	}
	return s.putRows(rows)
}

func (s *Store[T]) putRows(given []reflect.Value) error {
	if len(given) == 0 {
		return nil
	}
	rows := make([][]any, len(given))
	for i, row := range given {
		if err := beforeSave(row); err != nil {
			return err
		}
		if err := s.table.checkKey(row); err != nil {
			return err
		}
		written, err := s.table.values(row)
		if err != nil {
			return err
		}
		rows[i] = written
	}
	unique := s.uniqueFields()
	keyAt := slices.Index(s.table.fields, s.table.key)
	return s.write(func(tx *sql.Tx) error {
		statement, err := tx.Prepare(s.table.upsert)
		if err != nil {
			return err
		}
		defer statement.Close()
		for _, row := range rows {
			// Each row is checked against what the rows before it wrote.
			if err := s.taken(tx, unique, row, row[keyAt]); err != nil {
				return err
			}
			if _, err := statement.Exec(row...); err != nil {
				return err
			}
		}
		return nil
	})
}

// Add stores value as a new record, and returns it as stored. If its ID is unset it
// gets one: NewID for a string, the next number for an integer. It is for records
// made in code. A form that can save twice wants an ID from the start, and Put.
func (s *Store[T]) Add(value T) (T, error) {
	row, err := s.row(&value)
	if err != nil {
		return value, err
	}
	key := row.Field(s.table.key.index)
	if key.IsZero() && s.table.key.kind == kindText {
		key.SetString(NewID())
	}
	if err := beforeSave(row); err != nil {
		return value, err
	}
	numbered := key.IsZero() && s.table.key.kind == kindInt
	values, err := s.table.values(row)
	if err != nil {
		return value, err
	}
	statement, inserted := s.table.insert, values
	if numbered {
		statement, inserted = s.table.insertWithoutKey(values)
	}
	unique := s.uniqueFields()
	err = s.write(func(tx *sql.Tx) error {
		var written any
		if !numbered {
			written = values[slices.Index(s.table.fields, s.table.key)]
		}
		if err := s.taken(tx, unique, values, written); err != nil {
			return err
		}
		result, err := tx.Exec(statement, inserted...)
		if err != nil || !numbered {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		if key.CanInt() {
			key.SetInt(id)
		} else {
			key.SetUint(uint64(id))
		}
		return nil
	})
	return s.value(row), err
}

// Delete removes the record with value's ID, if there is one. Only the ID is read,
// and deleting what is not there is not an error, as with a draft never saved. When
// Delete returns, every list from Rows shows the change.
func (s *Store[T]) Delete(value T) error {
	row, err := s.row(&value)
	if err != nil {
		return err
	}
	if hook, ok := row.Addr().Interface().(BeforeDeleter); ok {
		if err := hook.BeforeDelete(); err != nil {
			return err
		}
	}
	key := s.table.key
	id, err := key.encode(row.Field(key.index))
	if err != nil {
		return err
	}
	return s.write(func(tx *sql.Tx) error {
		_, err := tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s = ?", quote(s.table.name), quote(key.column)), id)
		return err
	})
}

// write runs a change and brings the lists up to date, on the caller's goroutine, so
// that a list that cannot be read fails the action that wrote. The error tells that
// from a write that failed, and writing again does no harm.
func (s *Store[T]) write(change func(*sql.Tx) error) error {
	if s.tx != nil {
		return s.inTx(change)
	}
	if err := s.db.update(change, func() { s.version.Add(1) }); err != nil {
		if errors.Is(err, ErrClosed) {
			return err
		}
		return fmt.Errorf("data: write to %s: %w", s.table.name, err)
	}
	if err := s.refreshLists(); err != nil {
		return &landedError{fmt.Errorf("data: the write to %s landed, but a list of it could not be read: %w", s.table.name, err)}
	}
	return nil
}

// landedError is a write that landed although a list of it could not be read after,
// so that a write that gives its records IDs can still return them.
type landedError struct{ err error }

func (e *landedError) Error() string { return e.err.Error() }
func (e *landedError) Unwrap() error { return e.err }

func (s *Store[T]) refreshLists() error {
	s.mu.Lock()
	lists := make([]*Rows[T], 0, len(s.lists))
	live := s.lists[:0]
	for _, pointer := range s.lists {
		if list := pointer.Value(); list != nil {
			lists = append(lists, list)
			live = append(live, pointer)
		}
	}
	clear(s.lists[len(live):])
	s.lists = live
	s.mu.Unlock()
	var failure error
	for _, list := range lists {
		failure = errors.Join(failure, list.refresh())
	}
	return failure
}

// NewID returns a new string ID, unique without asking the database. IDs sort by
// when they were made. Give a draft its ID when making it:
//
//	current.Set(Note{ID: data.NewID()})
func NewID() string {
	var random [8]byte
	rand.Read(random[:])
	return fmt.Sprintf("%012x", time.Now().UnixMilli()) + hex.EncodeToString(random[:])
}
