package datasource

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Constructor's Preview and wails3 edit data simulate write records held in memory,
// through datalogic.Memory. What they show is only worth trusting if it is what the
// built app stores, so the same writes go through both here, and what each stored
// and what each refused must be the same.

// loanObject is a library loan with a unique code, defaults of text and of a number, a
// number and a yes or no with none, a required field, a rule that sets a field and one
// that refuses by a field.
const loanObject = `{"version": 1, "name": "Loan", "table": "loan", "fields": [
	{"id": "id", "name": "ID", "type": "string", "key": true},
	{"id": "code", "name": "Code", "type": "string", "unique": true},
	{"id": "borrower", "name": "Borrower", "type": "string", "required": true},
	{"id": "status", "name": "Status", "type": "string", "choices": ["Out", "Back", "Lost"], "default": "Out"},
	{"id": "copies", "name": "Copies", "type": "int", "default": "1", "min": 1},
	{"id": "renewals", "name": "Renewals", "type": "int"},
	{"id": "overdue", "name": "Overdue", "type": "bool"},
	{"id": "out_on", "name": "OutOn", "type": "time", "label": "Out on"},
	{"id": "due", "name": "Due", "type": "time", "required": true, "default": "out_on + 14d"},
	{"id": "fine", "name": "Fine", "type": "money"},
	{"id": "note", "name": "Note", "type": "string"}
], "rules": [
	{"id": "chase", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.status}", "right": "Lost"}],
	 "actions": [{"type": "record.set", "params": {"field": "note", "value": "Chase it"}}]},
	{"id": "no-test", "on": ["create", "update"], "conditions": [{"type": "equals", "left": "${event.borrower}", "right": "Test"}],
	 "actions": [{"type": "record.refuse", "params": {"field": "borrower", "message": "Lend to a person, not ${event.borrower}."}}]}
]}`

// loanWrite is one write, of the record called name in the test: a create, or an
// update naming only what changes. want is what the write must come to on both sides:
// the refusal, as field and message, or nothing.
type loanWrite struct {
	write, name string
	values      map[string]any
	refused     string
}

var loanWrites = []loanWrite{
	// Defaults: the status and the number of copies the write leaves out.
	{write: "create", name: "ada", values: map[string]any{"code": "A1", "borrower": "Ada", "out_on": "2027-01-04"}},
	// A unique clash with Ada's loan.
	{write: "create", name: "bob", values: map[string]any{"out_on": "2027-01-10", "code": "A1", "borrower": "Bob"},
		refused: "code: Code must be unique; that value is already in use"},
	// A rule's refusal, by its field.
	{write: "create", name: "bob", values: map[string]any{"out_on": "2027-01-10", "code": "B2", "borrower": "Test"},
		refused: "borrower: Lend to a person, not Test."},
	// A field's own checks.
	{write: "create", name: "bob", values: map[string]any{"out_on": "2027-01-10", "code": "B2"},
		refused: "borrower: Borrower is required"},
	{write: "create", name: "bob", values: map[string]any{"out_on": "2027-01-10", "code": "B2", "borrower": "Bob", "copies": 0},
		refused: "copies: Copies must be 1 or more"},
	// A rule that sets a field, on a create and on an update.
	{write: "create", name: "bob", values: map[string]any{"code": "B2", "borrower": "Bob", "status": "Lost", "copies": 2, "out_on": "2027-01-10", "fine": 2.345}},
	{write: "update", name: "ada", values: map[string]any{"status": "Lost"}},
	// A unique clash on an update, which leaves the record as it was.
	{write: "update", name: "bob", values: map[string]any{"code": "A1"},
		refused: "code: Code must be unique; that value is already in use"},
	// An update that keeps its own unique value is no clash.
	{write: "update", name: "bob", values: map[string]any{"code": "B2", "status": "Back", "note": "Returned"}},
}

// What memory and the app stored after each write, for the test's own checks.
var loanStored = map[string]map[string]string{
	"ada": {"code": "A1", "borrower": "Ada", "status": "Lost", "copies": "1", "note": "Chase it", "due": "2027-01-18"},
	"bob": {"code": "B2", "borrower": "Bob", "status": "Back", "copies": "2", "note": "Returned", "due": "2027-01-24", "fine": "2.35"},
}

func TestMemoryWritesWhatTheAppStores(t *testing.T) {
	object, err := dataobject.Parse("loan", []byte(loanObject))
	if err != nil {
		t.Fatal(err)
	}
	memory, err := datalogic.NewMemory(object)
	if err != nil {
		t.Fatal(err)
	}
	app := newAppSide(t, object, "loans")
	inMemory := map[string]any{} // the test's names of records, to their keys in memory
	for i, step := range loanWrites {
		said := fmt.Sprintf("write %d, a %s of %s %v", i+1, step.write, step.name, step.values)
		values := maps.Clone(step.values)
		if step.write == "update" {
			values["id"] = inMemory[step.name]
		}
		outcome, memoryErr := memory.Write("loan", step.write, values)
		appErr := app.write(step.write, step.name, step.values)
		if got := memoryRefusal(memoryErr); got != step.refused {
			t.Fatalf("%s: memory said %q, and the app %q, which was to be %q", said, got, appErr, step.refused)
		}
		if appErr != step.refused {
			t.Fatalf("%s: the app said %q, and memory %q, which was to be %q", said, appErr, memoryErr, step.refused)
		}
		if memoryErr == nil && step.write == "create" {
			inMemory[step.name] = outcome.Stored["id"]
		}
		if got, want := memoryRows(memory, object), app.rows(); !slices.Equal(got, want) {
			t.Fatalf("%s: memory holds\n%s\nand the app stored\n%s", said, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	for name, want := range loanStored {
		stored := memory.Find("loan", inMemory[name])
		for id, value := range want {
			if got := datalogic.Text(stored[id]); got != value {
				t.Errorf("%s's %s is %q, not %q", name, id, got, value)
			}
		}
	}
}

// appSide is a data-source as a built app makes one for a data file: a SQLite table
// of a struct made from the file, unique as the file says, with its logic. It writes
// as a form does: a create starts from a draft and an update from the record stored,
// and the person changes what the write names.
type appSide struct {
	t      *testing.T
	object *dataobject.Object
	source *Source[any]
	logic  *datalogic.Logic
	keys   map[string]string
}

func newAppSide(t *testing.T, object *dataobject.Object, name string) *appSide {
	t.Helper()
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	shape, err := object.StructType()
	if err != nil {
		t.Fatal(err)
	}
	store, err := data.OpenType(db, object.Table, shape)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Unique(goNames(store.RowType(), logic.Unique())...); err != nil {
		t.Fatal(err)
	}
	source, err := New(store)
	if err != nil {
		t.Fatal(err)
	}
	source.logic, source.name = logic, name
	return &appSide{t: t, object: object, source: source, logic: logic, keys: map[string]string{}}
}

// write saves a record as its form does, and says a refusal as its field and message.
func (a *appSide) write(write, name string, values map[string]any) string {
	a.t.Helper()
	record := a.source.draft()
	if write == "update" {
		stored, err := a.source.Store.Get(a.keys[name])
		if err != nil {
			a.t.Fatalf("the app has no record %s: %v", name, err)
		}
		record = stored
	}
	record, err := setValues(record, values)
	if err != nil {
		a.t.Fatal(err)
	}
	err = a.source.Save(record)
	var refusal *fluidui.FieldError
	switch {
	case err == nil:
		if write == "create" {
			a.keys[name] = a.source.Store.Key(record)
		}
		return ""
	case errors.As(err, &refusal):
		field := strings.TrimPrefix(refusal.Field, a.source.name+".current.")
		if known, ok := a.logic.Field(field); ok {
			field = known.ID
		}
		return field + ": " + refusal.Message
	}
	return err.Error()
}

// rows are what the app stored, each record's fields but its key, sorted.
func (a *appSide) rows() []string {
	a.t.Helper()
	stored, err := a.source.Store.List()
	if err != nil {
		a.t.Fatal(err)
	}
	var rows []string
	for _, record := range stored {
		rows = append(rows, rowText(a.object, datalogic.Values(record)))
	}
	slices.Sort(rows)
	return rows
}

func memoryRows(memory *datalogic.Memory, object *dataobject.Object) []string {
	var rows []string
	for _, record := range memory.Rows(object.File) {
		rows = append(rows, rowText(object, record))
	}
	slices.Sort(rows)
	return rows
}

// rowText is a record's fields, but its key, as text.
func rowText(object *dataobject.Object, record map[string]any) string {
	var fields []string
	for _, field := range object.Fields {
		if !field.Key {
			fields = append(fields, field.ID+"="+datalogic.Text(record[field.ID]))
		}
	}
	return strings.Join(fields, " ")
}

// memoryRefusal says a refusal of memory's as its field and message.
func memoryRefusal(err error) string {
	var refusal *datalogic.Refusal
	var ruled *datalogic.RuleRefusal
	switch {
	case err == nil:
		return ""
	case errors.As(err, &refusal):
		return refusal.Field.ID + ": " + refusal.Error()
	case errors.As(err, &ruled):
		return ruled.Field + ": " + ruled.Message
	}
	return err.Error()
}

// Preview and simulate write in memory what the built app writes in its database, and
// that holds for rules reading other records: the same saves are refused, by the same
// words, and leave the same records.
func TestMemoryReadsOtherRecordsAsTheAppDoes(t *testing.T) {
	project := classProject(t)
	var objects []*dataobject.Object
	for _, file := range slices.Sorted(func(yield func(string) bool) {
		for file := range classFiles {
			if !yield(file) {
				return
			}
		}
	}) {
		object, err := dataobject.Parse(file, []byte(classFiles[file]))
		if err != nil {
			t.Fatal(err)
		}
		objects = append(objects, object)
	}
	memory, err := datalogic.NewMemory(objects...)
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]*Source[any]{"group": sourceOf(t, project, "group"), "booking": sourceOf(t, project, "booking")}
	for i, step := range []struct {
		object  string
		values  map[string]any
		refused bool
	}{
		{"booking", map[string]any{"class": "yoga", "who": "Ada"}, false},
		{"booking", map[string]any{"class": "yoga", "who": "Lin"}, true},
		{"group", map[string]any{"name": "Pair", "class": "pilates"}, false},
		{"group", map[string]any{"name": "Trio", "class": "pilates"}, true},
		{"booking", map[string]any{"class": "pilates", "who": "Sam"}, true},
	} {
		said := fmt.Sprintf("save %d, a %s %v", i+1, step.object, step.values)
		_, _, memoryErr := memory.Save(step.object, step.values)
		appSaid := saved(t, sources[step.object], step.values)
		if (memoryErr != nil) != step.refused || (appSaid != "") != step.refused {
			t.Fatalf("%s: memory said %v and the app %q, refused to be %v", said, memoryErr, appSaid, step.refused)
		}
		if step.refused && (!strings.Contains(memoryErr.Error(), "is full: it has") || !strings.Contains(appSaid, memoryErr.Error())) {
			t.Fatalf("%s: memory said %q and the app %q", said, memoryErr, appSaid)
		}
		for _, file := range []string{"group", "booking"} {
			object := objects[slices.IndexFunc(objects, func(o *dataobject.Object) bool { return o.File == file })]
			if got, want := memoryRows(memory, object), stored(t, project, file); !slices.Equal(got, want) {
				t.Fatalf("%s: memory holds\n%s\nand the app stored\n%s", said, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		}
	}
}
