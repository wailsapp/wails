package data_test

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

// A table has one struct at a time, so each step of these tests closes the database
// and opens it again, as an application does between versions.

// open opens the file at path as a struct of the next version. All versions share
// the table "item".
func open[T any](t *testing.T, path string) *data.Store[T] {
	t.Helper()
	store, err := tryOpen[T](t, path)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func tryOpen[T any](t *testing.T, path string) (*data.Store[T], error) {
	t.Helper()
	db, err := data.OpenFile(path)
	must(t, err)
	t.Cleanup(func() { db.Close() })
	return data.OpenTable[T](db, "item")
}

// raw opens the file with plain SQL, as something else would.
func raw(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

func columns(t *testing.T, path string) []string {
	t.Helper()
	rows, err := raw(t, path).Query(`SELECT "name" FROM pragma_table_info('item') ORDER BY "cid"`)
	must(t, err)
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		must(t, rows.Scan(&name))
		names = append(names, name)
	}
	return names
}

// fields lists _wails_fields, one line per field.
func fields(t *testing.T, path string) []string {
	t.Helper()
	rows, err := raw(t, path).Query(`SELECT "id", "name", "column", "kind", "type", "key", "retired", "former" FROM _wails_fields WHERE "object" = 'item' ORDER BY "id"`)
	must(t, err)
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var id, name, column, kind, goType, former string
		var key, retired bool
		must(t, rows.Scan(&id, &name, &column, &kind, &goType, &key, &retired, &former))
		lines = append(lines, fmt.Sprint(id, " ", name, " ", column, " ", kind, " ", goType, " key=", key, " retired=", retired, " former=", former))
	}
	return lines
}

func schemaFailure(t *testing.T, err error, want string) {
	t.Helper()
	var schema *data.SchemaError
	if !errors.As(err, &schema) {
		t.Fatalf("not a SchemaError: %v", err)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("%v\nwant it to say %q", err, want)
	}
}

func unchanged(t *testing.T, path string, before []string, columnsBefore []string) {
	t.Helper()
	if after := fields(t, path); !slices.Equal(after, before) {
		t.Fatalf("_wails_fields changed:\n%q\n%q", before, after)
	}
	if after := columns(t, path); !slices.Equal(after, columnsBefore) {
		t.Fatalf("columns changed: %q, %q", columnsBefore, after)
	}
}

type itemV1 struct {
	ID    string
	Title string
}

func firstVersion(t *testing.T) string {
	t.Helper()
	db, path := testDB(t)
	store, err := data.OpenTable[itemV1](db, "item")
	must(t, err)
	must(t, store.Put(itemV1{ID: "a", Title: "Kept"}))
	must(t, db.Close())
	return path
}

func TestFirstOpenRecordsTheSchema(t *testing.T) {
	path := firstVersion(t)
	got := fields(t, path)
	want := []string{
		`ID ID ID text string key=true retired=false former=null`,
		`Title Title Title text string key=false retired=false former=null`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestOpeningWithNoChangeWritesNothing(t *testing.T) {
	path := firstVersion(t)
	before := raw(t, path)
	var version int
	must(t, before.QueryRow("PRAGMA data_version").Scan(&version))
	var changes int
	store := open[itemV1](t, path)
	if count, err := store.Count(); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	must(t, before.QueryRow("PRAGMA data_version").Scan(&changes))
	if changes != version {
		t.Fatalf("opening an unchanged struct wrote to the file: %d to %d", version, changes)
	}
}

type itemAdded struct {
	ID       string
	Title    string
	Done     bool
	Priority int
	Score    float64
	Tags     []string
}

func TestAddingFields(t *testing.T) {
	path := firstVersion(t)
	store := open[itemAdded](t, path)
	got, err := store.Get("a")
	must(t, err)
	if got.Title != "Kept" || got.Done || got.Priority != 0 || got.Score != 0 || got.Tags != nil {
		t.Fatalf("%+v", got)
	}
	// A row from before the column has the zero value, so a filter finds it.
	found, err := store.List(data.Where("Done", "=", false), data.Where("Priority", "=", 0))
	must(t, err)
	if len(found) != 1 {
		t.Fatal(found)
	}
	must(t, store.Put(itemAdded{ID: "b", Done: true, Tags: []string{"x"}}))
	if want := []string{"ID", "Title", "Done", "Priority", "Score", "Tags"}; !slices.Equal(columns(t, path), want) {
		t.Fatal(columns(t, path))
	}
}

type itemRenamed struct {
	ID      string
	Heading string `data:"Title"`
}

func TestRenameKeepsTheColumnAndItsValues(t *testing.T) {
	path := firstVersion(t)
	store := open[itemRenamed](t, path)
	got, err := store.Get("a")
	must(t, err)
	if got.Heading != "Kept" {
		t.Fatalf("%+v", got)
	}
	if want := []string{"ID", "Title"}; !slices.Equal(columns(t, path), want) {
		t.Fatalf("a rename changed the columns: %q", columns(t, path))
	}
	if got := fields(t, path)[1]; got != `Title Heading Title text string key=false retired=false former=["Title"]` {
		t.Fatal(got)
	}
	// The new name works in a query.
	found, err := store.List(data.Where("Heading", "=", "Kept"), data.OrderBy("Heading"))
	must(t, err)
	if len(found) != 1 {
		t.Fatal(found)
	}
	// A name the field used to have is an error that says what it is called now.
	_, err = store.List(data.Where("Title", "=", "Kept"))
	schemaFailure(t, err, "old name: the field is called Heading now")
	_, err = store.List(data.OrderBy("-Title"))
	schemaFailure(t, err, "old name")
	_, err = store.Rows(data.OrderBy("Title"))
	schemaFailure(t, err, "old name")
}

type itemRenamedTwice struct {
	ID    string
	Label string `data:"Title"`
}

type itemOpaque struct {
	ID    string
	Title string `data:"f_title"`
}

type itemOpaqueRenamed struct {
	ID      string
	Heading string `data:"f_title"`
}

type itemOpaqueStale struct {
	ID    string
	Title string
}

type itemOpaqueNewField struct {
	ID      string
	Heading string `data:"f_title"`
	Title   string `data:"f_new"`
}

func TestOldNameInGoFailsLoudly(t *testing.T) {
	path := firstVersion(t)
	// Give the field an opaque ID and rename it, as a generated struct would.
	store := open[itemOpaque](t, path)
	if got, err := store.Get("a"); err != nil || got.Title != "Kept" {
		t.Fatal(got, err)
	}
	store2 := open[itemOpaqueRenamed](t, path)
	if got, err := store2.Get("a"); err != nil || got.Heading != "Kept" {
		t.Fatal(got, err)
	}
	before, columnsBefore := fields(t, path), columns(t, path)
	_, err := tryOpen[itemOpaqueStale](t, path)
	schemaFailure(t, err, "this is an old name: field f_title is called Heading now")
	unchanged(t, path, before, columnsBefore)
	// A new field may take the name, by having an ID of its own.
	fresh := open[itemOpaqueNewField](t, path)
	got, err := fresh.Get("a")
	must(t, err)
	if got.Heading != "Kept" || got.Title != "" {
		t.Fatalf("%+v", got)
	}
}

func TestRenamingTwiceRemembersEveryName(t *testing.T) {
	path := firstVersion(t)
	open[itemRenamed](t, path)
	store := open[itemRenamedTwice](t, path)
	if got := fields(t, path)[1]; got != `Title Label Title text string key=false retired=false former=["Title","Heading"]` {
		t.Fatal(got)
	}
	_, err := store.List(data.OrderBy("Heading"))
	schemaFailure(t, err, "called Label now")
	// Going back is a rename too.
	back := open[itemV1](t, path)
	if got, err := back.Get("a"); err != nil || got.Title != "Kept" {
		t.Fatal(got, err)
	}
	if got := fields(t, path)[1]; got != `Title Title Title text string key=false retired=false former=["Heading","Label"]` {
		t.Fatal(got)
	}
}

type itemTagGained struct {
	ID    string `data:",key"`
	Title string `data:"f_title"`
}

func TestGainingATagKeepsTheField(t *testing.T) {
	path := firstVersion(t)
	store := open[itemTagGained](t, path)
	if got, err := store.Get("a"); err != nil || got.Title != "Kept" {
		t.Fatal(got, err)
	}
	if want := []string{"ID", "Title"}; !slices.Equal(columns(t, path), want) {
		t.Fatal(columns(t, path))
	}
	if got := fields(t, path)[1]; got != `f_title Title Title text string key=false retired=false former=null` {
		t.Fatalf("%q", fields(t, path))
	}
}

type itemShort struct {
	ID string
}

func TestRemovingAFieldKeepsItsColumnAndValues(t *testing.T) {
	path := firstVersion(t)
	store := open[itemShort](t, path)
	if want := []string{"ID", "Title"}; !slices.Equal(columns(t, path), want) {
		t.Fatalf("a column went: %q", columns(t, path))
	}
	if got := fields(t, path)[1]; got != `Title Title Title text string key=false retired=true former=null` {
		t.Fatal(got)
	}
	// Writes leave what they do not know about alone, and new rows still work.
	must(t, store.Put(itemShort{ID: "a"}))
	must(t, store.Put(itemShort{ID: "b"}))
	_, err := store.List(data.OrderBy("Title"))
	schemaFailure(t, err, "no such field")
	// Coming back finds the values.
	back := open[itemV1](t, path)
	if got, err := back.Get("a"); err != nil || got.Title != "Kept" {
		t.Fatal(got, err)
	}
	if got, err := back.Get("b"); err != nil || got.Title != "" {
		t.Fatal(got, err)
	}
	if got := fields(t, path)[1]; !strings.Contains(got, "retired=false") {
		t.Fatal(got)
	}
}

type (
	itemTitleIsInt struct {
		ID    string
		Title int
		Added bool
	}
	itemNumber struct {
		ID    string
		Value int
	}
	itemNarrow struct {
		ID    string
		Value int8
	}
	itemUnsigned struct {
		ID    string
		Value uint16
	}
	itemFloat struct {
		ID    string
		Value float64
	}
	itemText struct {
		ID    string
		Value string
	}
	itemBool struct {
		ID    string
		Value bool
	}
)

func TestUnsafeTypeChangeFailsAndChangesNothing(t *testing.T) {
	path := firstVersion(t)
	before, columnsBefore := fields(t, path), columns(t, path)
	_, err := tryOpen[itemTitleIsInt](t, path)
	schemaFailure(t, err, "it was string and is now int, and text values cannot be read as int. Nothing was changed")
	unchanged(t, path, before, columnsBefore) // nor was Added
	if got, err := open[itemV1](t, path).Get("a"); err != nil || got.Title != "Kept" {
		t.Fatal(got, err)
	}
}

func numbers(t *testing.T, values ...int) string {
	t.Helper()
	db, path := testDB(t)
	store, err := data.OpenTable[itemNumber](db, "item")
	must(t, err)
	for i, value := range values {
		must(t, store.Put(itemNumber{ID: fmt.Sprint("n", i), Value: value}))
	}
	must(t, db.Close())
	return path
}

func TestChangingNumbers(t *testing.T) {
	path := numbers(t, 1, -100)
	store := open[itemNarrow](t, path)
	if got, err := store.Get("n1"); err != nil || got.Value != -100 {
		t.Fatal(got, err)
	}
	_, err := tryOpen[itemUnsigned](t, path)
	schemaFailure(t, err, "1 stored values do not fit")

	path = numbers(t, 1, 300)
	_, err = tryOpen[itemNarrow](t, path)
	schemaFailure(t, err, "it was int and is now int8, and 1 stored values do not fit")

	path = numbers(t, 3)
	floats := open[itemFloat](t, path)
	if got, err := floats.Get("n0"); err != nil || got.Value != 3 {
		t.Fatal(got, err)
	}
	must(t, floats.Put(itemFloat{ID: "half", Value: 0.5}))
	if got, err := floats.Get("half"); err != nil || got.Value != 0.5 {
		t.Fatal(got, err)
	}

	path = numbers(t, 1<<53+1)
	_, err = tryOpen[itemFloat](t, path)
	schemaFailure(t, err, "too large to stay exact")

	path = numbers(t, 1)
	_, err = tryOpen[itemText](t, path)
	schemaFailure(t, err, "int values cannot be read as text")
	_, err = tryOpen[itemBool](t, path)
	schemaFailure(t, err, "int values cannot be read as bool")

	flags := firstVersionOf(t, itemBool{ID: "a", Value: true})
	if got, err := open[itemNumber](t, flags).Get("a"); err != nil || got.Value != 1 {
		t.Fatal(got, err)
	}
}

func firstVersionOf[T any](t *testing.T, values ...T) string {
	t.Helper()
	db, path := testDB(t)
	store, err := data.OpenTable[T](db, "item")
	must(t, err)
	must(t, store.PutAll(values))
	must(t, db.Close())
	return path
}

type (
	itemList struct {
		ID    string
		Value []string
	}
	itemWiderList struct {
		ID    string
		Value []any
	}
	itemMap struct {
		ID    string
		Value map[string]int
	}
)

func TestChangingJSONIsCheckedAgainstTheRows(t *testing.T) {
	path := firstVersionOf(t, itemList{ID: "a", Value: []string{"x"}})
	if got, err := open[itemWiderList](t, path).Get("a"); err != nil || len(got.Value) != 1 {
		t.Fatal(got, err)
	}
	before, columnsBefore := fields(t, path), columns(t, path)
	_, err := tryOpen[itemMap](t, path)
	schemaFailure(t, err, "cannot be read that way")
	unchanged(t, path, before, columnsBefore)
	empty := firstVersionOf(t, itemList{ID: "a"})
	if got, err := open[itemMap](t, empty).Get("a"); err != nil || got.Value != nil {
		t.Fatal(got, err)
	}
}

type (
	itemNewKey struct {
		ID    string
		Title string `data:",key"`
	}
	itemKeyGone struct {
		Slug  string `data:",key"`
		Title string
	}
	itemKeyRenamed struct {
		Slug  string `data:"ID,key"`
		Title string
	}
	itemKeyToInt struct {
		ID    int
		Title string
	}
)

func TestChangingTheKey(t *testing.T) {
	path := firstVersion(t)
	before, columnsBefore := fields(t, path), columns(t, path)
	_, err := tryOpen[itemNewKey](t, path)
	schemaFailure(t, err, "Changing a table's key is not supported")
	_, err = tryOpen[itemKeyGone](t, path)
	schemaFailure(t, err, "was the key")
	_, err = tryOpen[itemKeyToInt](t, path)
	schemaFailure(t, err, "text values cannot be read as int")
	unchanged(t, path, before, columnsBefore)
	store := open[itemKeyRenamed](t, path)
	if got, err := store.Get("a"); err != nil || got.Slug != "a" || got.Title != "Kept" {
		t.Fatal(got, err)
	}
}

func TestATableMadeBySomethingElse(t *testing.T) {
	_, path := testDB(t)
	db := raw(t, path)
	_, err := db.Exec(`CREATE TABLE item ("id" VARCHAR(20) PRIMARY KEY, "value" INT, "extra" TEXT);
		INSERT INTO item VALUES ('a', NULL, 'stays');`)
	must(t, err)
	must(t, db.Close())
	type made struct {
		ID    string `data:"id,key"`
		Value int    `data:"value"`
		New   string
	}
	store := open[made](t, path)
	got, err := store.Get("a")
	must(t, err)
	if got != (made{ID: "a"}) {
		t.Fatalf("%+v", got)
	}
	must(t, store.Put(made{ID: "a", Value: 2, New: "x"}))
	if extra, err := read(t, path, "extra"); err != nil || extra != "stays" {
		t.Fatal(extra, err)
	}
	type wrong struct {
		ID    string `data:"id,key"`
		Extra int    `data:"extra"`
	}
	otherPath := func() string {
		_, path := testDB(t)
		db := raw(t, path)
		_, err := db.Exec(`CREATE TABLE item ("id" TEXT PRIMARY KEY, "extra" TEXT)`)
		must(t, err)
		must(t, db.Close())
		return path
	}()
	_, err = tryOpen[wrong](t, otherPath)
	schemaFailure(t, err, "of type TEXT, which cannot hold int")
	type noKeyThere struct {
		ID string `data:"slug,key"`
	}
	_, err = tryOpen[noKeyThere](t, otherPath)
	schemaFailure(t, err, "no such key")
}

func read(t *testing.T, path, column string) (value string, err error) {
	t.Helper()
	err = raw(t, path).QueryRow(fmt.Sprintf(`SELECT %q FROM item LIMIT 1`, column)).Scan(&value)
	return value, err
}

func TestATableRemovedByHandIsMadeAgain(t *testing.T) {
	path := firstVersion(t)
	db := raw(t, path)
	_, err := db.Exec(`DROP TABLE item`)
	must(t, err)
	must(t, db.Close())
	store := open[itemV1](t, path)
	if count, err := store.Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestAColumnRemovedByHandFailsLoudly(t *testing.T) {
	path := firstVersion(t)
	db := raw(t, path)
	_, err := db.Exec(`ALTER TABLE item DROP COLUMN Title`)
	must(t, err)
	must(t, db.Close())
	_, err = tryOpen[itemV1](t, path)
	schemaFailure(t, err, "has gone from the table")
}
