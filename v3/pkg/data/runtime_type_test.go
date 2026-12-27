package data_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// runtimeNote is the note a tool would make from a data file, with more fields given
// by extra.
func runtimeNote(extra ...reflect.StructField) reflect.Type {
	return reflect.StructOf(append([]reflect.StructField{
		{Name: "ID", Type: reflect.TypeFor[string](), Tag: `data:"id,key"`},
		{Name: "Title", Type: reflect.TypeFor[string](), Tag: `data:"title"`},
		{Name: "Made", Type: reflect.TypeFor[time.Time](), Tag: `data:"made"`},
		{Name: "Tags", Type: reflect.TypeFor[[]string](), Tag: `data:"tags"`},
	}, extra...))
}

var moodField = reflect.StructField{Name: "Mood", Type: reflect.TypeFor[string](), Tag: `data:"mood"`}

func record(shape reflect.Type, values map[string]any) any {
	row := reflect.New(shape).Elem()
	for name, value := range values {
		row.FieldByName(name).Set(reflect.ValueOf(value))
	}
	return row.Interface()
}

func field(row any, name string) any { return reflect.ValueOf(row).FieldByName(name).Interface() }

func TestARuntimeTypeIsAStore(t *testing.T) {
	db, _ := testDB(t)
	shape := runtimeNote()
	notes, err := data.OpenType(db, "note", shape)
	must(t, err)
	if notes.RowType() != shape {
		t.Fatal(notes.RowType())
	}
	again, err := data.OpenType(db, "note", shape)
	must(t, err)
	if again != notes {
		t.Fatal("a second open of one shape made a second store")
	}
	made := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	must(t, notes.Put(record(shape, map[string]any{"ID": "a", "Title": "One", "Made": made, "Tags": []string{"x"}})))
	got, err := notes.Get("a")
	must(t, err)
	if reflect.TypeOf(got) != shape || field(got, "Title") != "One" || !field(got, "Made").(time.Time).Equal(made) || !slices.Equal(field(got, "Tags").([]string), []string{"x"}) {
		t.Fatalf("%#v", got)
	}
	found, err := notes.List(data.Where("Title", "contains", "on"), data.OrderBy("-Title"))
	must(t, err)
	if len(found) != 1 {
		t.Fatal(found)
	}
	added, err := notes.Add(record(shape, map[string]any{"Title": "Two"}))
	must(t, err)
	if field(added, "ID") == "" {
		t.Fatal("Add gave no ID")
	}
	count, err := notes.Count()
	must(t, err)
	if count != 2 {
		t.Fatal(count)
	}
	must(t, notes.Delete(added))
	if count, _ := notes.Count(); count != 1 {
		t.Fatal(count)
	}
	if notes.Key(got) != "a" {
		t.Fatal(notes.Key(got))
	}
}

func TestARuntimeStoreRefusesAnotherType(t *testing.T) {
	db, _ := testDB(t)
	notes, err := data.OpenType(db, "note", runtimeNote())
	must(t, err)
	if err := notes.Put(note{ID: "a"}); err == nil || !strings.Contains(err.Error(), "data_test.note") {
		t.Fatal(err)
	}
	if err := notes.Put(nil); err == nil {
		t.Fatal("nil was stored")
	}
	if _, err := notes.Add(note{}); err == nil {
		t.Fatal("Add took the wrong type")
	}
	if err := notes.Delete(1); err == nil {
		t.Fatal("Delete took the wrong type")
	}
}

func TestARuntimeTypeWithNoNameNeedsATableAndGivesAShortError(t *testing.T) {
	db, _ := testDB(t)
	_, err := data.OpenType(db, "", runtimeNote())
	if err == nil || !strings.Contains(err.Error(), "made at run time") || strings.Contains(err.Error(), `data:\"`) {
		t.Fatal(err)
	}
	if _, err := data.OpenType(db, "x", nil); err == nil {
		t.Fatal("nil was opened")
	}
	if _, err := data.Open[any](db); err == nil || !strings.Contains(err.Error(), "OpenType") {
		t.Fatal(err)
	}
}

// A compiled struct and a type made at run time are the same to the database.
func TestARuntimeTypeSharesATableWithItsStruct(t *testing.T) {
	type Note struct {
		ID    string    `data:"id,key"`
		Title string    `data:"title"`
		Made  time.Time `data:"made"`
		Tags  []string  `data:"tags"`
	}
	db, path := testDB(t)
	compiled, err := data.OpenTable[Note](db, "note")
	must(t, err)
	must(t, compiled.Put(Note{ID: "a", Title: "Compiled"}))
	must(t, db.Close())

	db = openAt(t, path)
	shape := runtimeNote(moodField)
	notes, err := data.OpenType(db, "note", shape)
	must(t, err)
	found, err := notes.List()
	must(t, err)
	if len(found) != 1 || field(found[0], "Title") != "Compiled" || field(found[0], "Mood") != "" {
		t.Fatalf("%#v", found)
	}
	must(t, notes.Put(record(shape, map[string]any{"ID": "a", "Title": "Run time", "Mood": "fine"})))
	must(t, db.Close())

	db = openAt(t, path)
	compiled, err = data.OpenTable[Note](db, "note")
	must(t, err)
	if got, err := compiled.Get("a"); err != nil || got.Title != "Run time" {
		t.Fatal(got, err)
	}
}

// The shape can change as a program runs, which is all that lets a field appear with
// no rebuild. The new store has the rows, and its column stays for the next one.
func TestOpenTypeTakesOverATableOpenWithAnotherShape(t *testing.T) {
	db, _ := testDB(t)
	before, err := data.OpenType(db, "note", runtimeNote())
	must(t, err)
	must(t, before.Put(record(runtimeNote(), map[string]any{"ID": "a", "Title": "One"})))
	list, err := before.Rows()
	must(t, err)

	shape := runtimeNote(moodField)
	after, err := data.OpenType(db, "note", shape)
	must(t, err)
	if after == (*data.Store[any])(nil) || after.RowType() != shape {
		t.Fatal("not taken over")
	}
	found, err := after.List()
	must(t, err)
	if len(found) != 1 || field(found[0], "Mood") != "" {
		t.Fatalf("%#v", found)
	}
	must(t, after.Put(record(shape, map[string]any{"ID": "a", "Title": "One", "Mood": "fine"})))
	// The earlier store still reads what it knows of, and has stopped being told.
	if got, err := before.Get("a"); err != nil || field(got, "Title") != "One" {
		t.Fatal(got, err)
	}
	if len(list.Get()) != 1 {
		t.Fatal(list.Get())
	}

	// A field that goes keeps its column, for coming back to.
	again, err := data.OpenType(db, "note", runtimeNote())
	must(t, err)
	_, err = data.OpenType(db, "note", shape)
	must(t, err)
	if got, err := again.Get("a"); err != nil || field(got, "Title") != "One" {
		t.Fatal(got, err)
	}
}

func TestACompiledStructStillRefusesATableOpenAsAnother(t *testing.T) {
	type Note struct {
		ID string `data:"id,key"`
	}
	db, _ := testDB(t)
	_, err := data.OpenType(db, "note", runtimeNote())
	must(t, err)
	if _, err := data.OpenTable[Note](db, "note"); err == nil || !strings.Contains(err.Error(), "made at run time") {
		t.Fatal(err)
	}
}

func TestARuntimeListFollowsWritesAcrossGoroutines(t *testing.T) {
	db, _ := testDB(t)
	shape := runtimeNote()
	notes, err := data.OpenType(db, "note", shape)
	must(t, err)
	list, err := notes.Rows(data.OrderBy("Title"))
	must(t, err)
	var ref fluidui.Ref[[]any] = list
	if list.RowType() != shape {
		t.Fatal(list.RowType())
	}
	var wait sync.WaitGroup
	for i := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			must(t, notes.Put(record(shape, map[string]any{"ID": string(rune('a' + i)), "Title": "T"})))
			ref.Get()
		}()
	}
	wait.Wait()
	if len(ref.Get()) != 8 {
		t.Fatal(ref.Get())
	}
}

type hooked struct {
	ID      string
	Title   string
	Stamped bool
}

var errNoTitle = errors.New("a record needs a title")

func (h *hooked) BeforeSave() error {
	if h.Title == "" {
		return errNoTitle
	}
	h.Stamped = true
	return nil
}

func (h *hooked) BeforeDelete() error {
	if h.ID == "kept" {
		return errors.New("that one stays")
	}
	return nil
}

func TestHooksSeeEveryWrite(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[hooked](t, db)
	if err := store.Put(hooked{ID: "a"}); !errors.Is(err, errNoTitle) {
		t.Fatal(err)
	}
	if _, err := store.Add(hooked{}); !errors.Is(err, errNoTitle) {
		t.Fatal(err)
	}
	if err := store.PutAll([]hooked{{ID: "a", Title: "One"}, {ID: "b"}}); !errors.Is(err, errNoTitle) {
		t.Fatal(err)
	}
	if count, _ := store.Count(); count != 0 {
		t.Fatal("a refused write landed", count)
	}
	must(t, store.Put(hooked{ID: "a", Title: "One"}))
	if got, _ := store.Get("a"); !got.Stamped {
		t.Fatal(got)
	}
	values := []hooked{{ID: "b", Title: "Two"}}
	must(t, store.PutAll(values))
	if values[0].Stamped {
		t.Fatal("PutAll wrote to the caller's slice")
	}
	if got, _ := store.Get("b"); !got.Stamped {
		t.Fatal(got)
	}
	must(t, store.Put(hooked{ID: "kept", Title: "Three"}))
	if err := store.Delete(hooked{ID: "kept"}); err == nil {
		t.Fatal("the hook did not stop it")
	}
	if _, err := store.Get("kept"); err != nil {
		t.Fatal(err)
	}
	must(t, store.Delete(hooked{ID: "a"}))
}

func TestSaveReturnsTheRecordAsStored(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[hooked](t, db)
	saved, err := store.Save(hooked{Title: "New"})
	must(t, err)
	if saved.ID == "" || !saved.Stamped {
		t.Fatal(saved)
	}
	saved.Title = "Changed"
	again, err := store.Save(saved)
	must(t, err)
	if again.ID != saved.ID || again.Title != "Changed" {
		t.Fatal(again)
	}
	if count, _ := store.Count(); count != 1 {
		t.Fatal(count)
	}

	type counted struct {
		ID    int
		Title string
	}
	numbered := storeOf[counted](t, db)
	first, err := numbered.Save(counted{Title: "One"})
	must(t, err)
	if first.ID == 0 {
		t.Fatal(first)
	}
}

func TestHeldCountsTheRecordsWithAValue(t *testing.T) {
	type full struct {
		ID    string
		Title string
		Done  bool
		Count int
		Score float64
		Made  time.Time
		Tags  []string
		Raw   []byte
	}
	db, _ := testDB(t)
	store := storeOf[full](t, db)
	must(t, store.Put(full{ID: "empty"}))
	must(t, store.Put(full{ID: "empty-list", Tags: []string{}}))
	must(t, store.Put(full{ID: "a", Title: "x", Done: true, Count: 1, Score: 1.5, Made: time.Now(), Tags: []string{"x"}, Raw: []byte("x")}))
	for _, id := range []string{"Title", "Done", "Count", "Score", "Made", "Tags", "Raw"} {
		count, err := db.Held("full", id)
		must(t, err)
		if count != 1 {
			t.Errorf("%s: %d", id, count)
		}
	}
	if count, err := db.Held("full", "Nope"); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if count, err := db.Held("nope", "Nope"); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	fresh, _ := testDB(t)
	if count, err := fresh.Held("note", "title"); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestDraftIsANewRecord(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	if draft := store.Draft(); draft.ID == "" || draft.Title != "" {
		t.Fatal(draft)
	}
	if first, second := store.Draft(), store.Draft(); first.ID == second.ID {
		t.Fatal("two drafts share an ID")
	}
	runtime, err := data.OpenType(db, "runtime_note", runtimeNote())
	must(t, err)
	draft := runtime.Draft()
	if reflect.TypeOf(draft) != runtimeNote() || field(draft, "ID") == "" {
		t.Fatalf("%#v", draft)
	}
	if store.Key(note{ID: "x"}) != "x" {
		t.Fatal("Key")
	}
	type counted struct {
		ID int
	}
	numbered := storeOf[counted](t, db)
	if numbered.Draft().ID != 0 {
		t.Fatal("a numbered draft has a number")
	}
	if numbered.Key(counted{ID: 7}) != "7" {
		t.Fatal(numbered.Key(counted{ID: 7}))
	}
}

// A runtime type has no methods, so its hooks do not run. A test states it, because
// it is the difference a person will meet.
func TestARuntimeTypeHasNoHooks(t *testing.T) {
	if reflect.PointerTo(runtimeNote()).NumMethod() != 0 {
		t.Fatal("reflect.StructOf gained methods: BeforeSave could run on a dev-time type")
	}
}

func TestATableOfRowsFromARuntimeStore(t *testing.T) {
	db, _ := testDB(t)
	shape := runtimeNote()
	notes, err := data.OpenType(db, "note", shape)
	must(t, err)
	must(t, notes.Put(record(shape, map[string]any{"ID": "a", "Title": "One"})))
	list, err := notes.Rows()
	must(t, err)
	table := fluidui.TableOf[any](list).ID("notes")
	if err := table.Err(); err != nil {
		t.Fatal(err)
	}
	view := shown(t, table.Key(notes.Key).Element)
	settle(t, view, func() bool {
		_, ok := view.Lookup("notes::body")
		return ok
	})
	if bare := fluidui.TableOf[any](fluidui.NewProperty([]any{})).ID("bare"); bare.Err() == nil {
		t.Fatal("a table of any with nothing to say what it holds was accepted")
	}
}

// Has tells a table that was never made from one that is empty.
func TestHasTellsANewTableFromAnEmptyOne(t *testing.T) {
	type kept struct {
		ID    string
		Title string
	}
	db, _ := testDB(t)
	if has, err := db.Has("kept"); err != nil || has {
		t.Fatalf("a new database has kept: %v, %v", has, err)
	}
	store := storeOf[kept](t, db)
	if has, err := db.Has("Kept"); err != nil || !has {
		t.Fatalf("once opened, the table is not there: %v, %v", has, err)
	}
	record, err := store.Save(kept{Title: "One"})
	must(t, err)
	must(t, store.Delete(record))
	if has, err := db.Has("kept"); err != nil || !has {
		t.Fatalf("an emptied table is not there: %v, %v", has, err)
	}
}
