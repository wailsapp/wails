package data_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/data"
)

type note struct {
	ID    string
	Title string
	Body  string
}

// testDB is a database in a temporary folder, closed when the test ends.
func testDB(t testing.TB) (*data.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	return openAt(t, path), path
}

func openAt(t testing.TB, path string) *data.DB {
	t.Helper()
	db, err := data.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func storeOf[T any](t testing.TB, db *data.DB) *data.Store[T] {
	t.Helper()
	store, err := data.Open[T](db)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func titles(notes []note) []string {
	out := make([]string, len(notes))
	for i, n := range notes {
		out[i] = n.Title
	}
	return out
}

type mode string

type address struct {
	City string
	Tags []string
}

// everything has a field of each kind a store holds.
type everything struct {
	ID       string
	Text     string
	Named    mode
	Yes      bool
	Number   int
	Small    int8
	Unsigned uint32
	Ratio    float64
	Single   float32
	When     time.Time
	Bytes    []byte
	List     []string
	Lookup   map[string]int
	Nested   address
	Pointer  *address
	Number2  *int
	Fixed    [2]int
	Anything any
}

func TestEveryKindRoundTrips(t *testing.T) {
	db, path := testDB(t)
	store := storeOf[everything](t, db)
	made := time.Date(2026, 3, 4, 5, 6, 7, 123456789, time.FixedZone("somewhere", 3*3600))
	seven := 7
	full := everything{
		ID: "full", Text: "héllo 'quoted' \"double\" \x00 nul", Named: "fast", Yes: true,
		Number: -5, Small: -128, Unsigned: math.MaxUint32, Ratio: 0.1, Single: 1.5, When: made,
		Bytes: []byte{0, 1, 2, 0xff}, List: []string{"a", "b"}, Lookup: map[string]int{"x": 1},
		Nested: address{City: "Cardiff", Tags: []string{"wales"}}, Pointer: &address{City: "Bangor"},
		Number2: &seven, Fixed: [2]int{3, 4}, Anything: "text",
	}
	must(t, store.Put(full))
	must(t, store.Put(everything{ID: "empty"}))
	check := func(store *data.Store[everything]) {
		t.Helper()
		got, err := store.Get("full")
		must(t, err)
		if !got.When.Equal(made) {
			t.Fatalf("time changed: %v, want %v", got.When, made)
		}
		if got.When.Location() != time.Local {
			t.Fatalf("a time should come back local, not %v", got.When.Location())
		}
		got.When, full.When = time.Time{}, time.Time{}
		if !reflect.DeepEqual(got, full) {
			t.Fatalf("\n got %#v\nwant %#v", got, full)
		}
		full.When = made
		empty, err := store.Get("empty")
		must(t, err)
		if !empty.When.IsZero() {
			t.Fatalf("a zero time came back as %v", empty.When)
		}
		empty.When = time.Time{}
		if !reflect.DeepEqual(empty, everything{ID: "empty"}) {
			t.Fatalf("zero values changed: %#v", empty)
		}
	}
	check(store)
	must(t, db.Close())
	check(storeOf[everything](t, openAt(t, path)))
}

func TestPutAddsThenUpdatesAndKeepsItsPlace(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "b", Title: "First"}))
	must(t, store.Put(note{ID: "a", Title: "Second"}))
	must(t, store.Put(note{ID: "b", Title: "First again"}))
	all, err := store.List()
	must(t, err)
	if got := titles(all); !slices.Equal(got, []string{"First again", "Second"}) {
		t.Fatal(got)
	}
}

func TestPutRefusesAValueWithNoID(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	if err := store.Put(note{Title: "No ID"}); !errors.Is(err, data.ErrNoID) {
		t.Fatal(err)
	}
	if err := store.PutAll([]note{{ID: "fine"}, {}}); !errors.Is(err, data.ErrNoID) {
		t.Fatal(err)
	}
	if count, err := store.Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestPutAllIsOneTransaction(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[everything](t, db)
	// The second cannot be encoded, and that is found before anything is written.
	if err := store.PutAll([]everything{{ID: "one"}, {ID: "two", Ratio: math.NaN()}}); err == nil {
		t.Fatal("NaN was stored")
	}
	if count, err := store.Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

type counted struct {
	ID   int
	Name string
}

type unsignedKey struct {
	Serial uint16 `data:",key"`
}

func TestAddGivesAnID(t *testing.T) {
	db, _ := testDB(t)
	text := storeOf[note](t, db)
	first, err := text.Add(note{Title: "One"})
	must(t, err)
	second, err := text.Add(note{Title: "Two"})
	must(t, err)
	if first.ID == "" || first.ID == second.ID {
		t.Fatalf("%q, %q", first.ID, second.ID)
	}
	if got, err := text.Get(first.ID); err != nil || got != first {
		t.Fatal(got, err)
	}
	if _, err := text.Add(first); err == nil {
		t.Fatal("Add replaced a record")
	}
	mine, err := text.Add(note{ID: "chosen"})
	must(t, err)
	if mine.ID != "chosen" {
		t.Fatal(mine)
	}

	numbers := storeOf[counted](t, db)
	one, err := numbers.Add(counted{Name: "one"})
	must(t, err)
	two, err := numbers.Add(counted{Name: "two"})
	must(t, err)
	if one.ID != 1 || two.ID != 2 {
		t.Fatal(one, two)
	}
	must(t, numbers.Delete(two))
	three, err := numbers.Add(counted{Name: "three"})
	must(t, err)
	if three.ID != 3 {
		t.Fatalf("a deleted ID came back: %d", three.ID)
	}
	if got, err := numbers.Get(int64(3)); err != nil || got != three {
		t.Fatal(got, err)
	}

	keyOnly := storeOf[unsignedKey](t, db)
	serial, err := keyOnly.Add(unsignedKey{})
	must(t, err)
	if serial.Serial != 1 {
		t.Fatal(serial)
	}
}

func TestGetAndDelete(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "a", Title: "Here"}))
	if _, err := store.Get("missing"); !errors.Is(err, data.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := store.Get(5); err == nil {
		t.Fatal("a number found a string key")
	}
	must(t, store.Delete(note{ID: "never saved"}))
	must(t, store.Delete(note{ID: "a", Title: "the title is not read"}))
	if count, err := store.Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

type order struct {
	ID       string
	Customer string
	Total    float64
	Quantity int8
	Paid     bool
	Made     time.Time
	Items    []string
}

func orders(t *testing.T) *data.Store[order] {
	t.Helper()
	db, _ := testDB(t)
	store := storeOf[order](t, db)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	must(t, store.PutAll([]order{
		{ID: "1", Customer: "alice", Total: 10, Quantity: 1, Paid: true, Made: base},
		{ID: "2", Customer: "Bob", Total: 20.5, Quantity: 2, Made: base.AddDate(0, 0, 1)},
		{ID: "3", Customer: "carol_100%", Total: 30, Quantity: 3, Paid: true, Made: base.AddDate(0, 0, 2)},
		{ID: "4", Customer: "Dave", Total: 20.5, Quantity: 4, Made: base.AddDate(0, 0, 3)},
	}))
	return store
}

func ids(t *testing.T, store *data.Store[order], queries ...data.Query) string {
	t.Helper()
	found, err := store.List(queries...)
	must(t, err)
	var out strings.Builder
	for _, o := range found {
		out.WriteString(o.ID)
	}
	return out.String()
}

func TestQueries(t *testing.T) {
	store := orders(t)
	midway := time.Date(2026, 1, 2, 12, 0, 0, 0, time.FixedZone("east", 3600))
	cases := []struct {
		name    string
		queries []data.Query
		want    string
	}{
		{"everything, as added", nil, "1234"},
		{"equal", []data.Query{data.Where("Paid", "=", true)}, "13"},
		{"not equal", []data.Query{data.Where("Customer", "!=", "Bob")}, "134"},
		{"less", []data.Query{data.Where("Total", "<", 20.5)}, "1"},
		{"at most", []data.Query{data.Where("Total", "<=", 20.5)}, "124"},
		{"more", []data.Query{data.Where("Quantity", ">", 3)}, "4"},
		{"at least", []data.Query{data.Where("Quantity", ">=", 3)}, "34"},
		{"a number for a float", []data.Query{data.Where("Total", "=", 30)}, "3"},
		{"a number too large for the field is not wrapped", []data.Query{data.Where("Quantity", "=", 257)}, ""},
		{"times", []data.Query{data.Where("Made", ">", midway)}, "34"},
		{"contains ignores case", []data.Query{data.Where("Customer", "contains", "BO")}, "2"},
		{"contains takes % as itself", []data.Query{data.Where("Customer", "contains", "%")}, "3"},
		{"contains takes _ as itself", []data.Query{data.Where("Customer", "contains", "l_1")}, "3"},
		{"all conditions", []data.Query{data.Where("Paid", "=", false), data.Where("Quantity", ">", 2)}, "4"},
		{"order", []data.Query{data.OrderBy("-Quantity")}, "4321"},
		{"text ignores case", []data.Query{data.OrderBy("Customer")}, "1234"},
		{"a tie keeps its order", []data.Query{data.OrderBy("Total")}, "1243"},
		{"a tie, reversed", []data.Query{data.OrderBy("-Total")}, "3241"},
		{"second key", []data.Query{data.OrderBy("-Total", "-Quantity")}, "3421"},
		{"limit", []data.Query{data.OrderBy("-Made"), data.Limit(2)}, "43"},
		{"a later order replaces", []data.Query{data.OrderBy("Made"), data.OrderBy("-Made")}, "4321"},
		{"as a struct", []data.Query{{Where: []data.Condition{{Field: "Paid", Op: "=", Value: true}}, Order: []string{"-Made"}, Limit: 1}}, "3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ids(t, store, c.queries...); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
	if count, err := store.Count(data.Where("Paid", "=", true), data.Limit(1)); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}

func TestBadQueries(t *testing.T) {
	store := orders(t)
	cases := []struct {
		query data.Query
		want  string
	}{
		{data.Where("Nope", "=", 1), "no such field"},
		{data.Where("Paid", "like", true), "not a comparison"},
		{data.Where("Paid", "=", "yes"), "cannot be compared"},
		{data.Where("Quantity", "=", 1.5), "cannot be compared"},
		{data.Where("Customer", "=", nil), "nil"},
		{data.Where("Items", "=", "x"), "cannot be compared"},
		{data.Where("Quantity", "contains", "1"), "contains compares text"},
		{data.OrderBy("Items"), "cannot be sorted"},
		{data.OrderBy("-Nope"), "no such field"},
		{data.Limit(-1), "not a limit"},
	}
	for _, c := range cases {
		_, list := store.List(c.query)
		_, count := store.Rows(c.query)
		if list == nil || !strings.Contains(list.Error(), c.want) || count == nil {
			t.Errorf("%+v: %v, %v", c.query, list, count)
		}
	}
}

type tagged struct {
	Slug    string `data:"slug,key"`
	ID      string // not the key: a tag wins
	Hidden  string `data:"-"`
	private string
	Title   string `data:"f_title"`
}

type reserved struct {
	ID     int
	Order  string
	Group  string
	Select bool
}

type (
	noKey   struct{ Name string }
	boolKey struct{ ID bool }
	twoKeys struct {
		A string `data:",key"`
		B string `data:",key"`
	}
	sameID struct {
		ID string
		A  string `data:"x"`
		B  string `data:"X"`
	}
	badOption struct {
		ID string `data:",index"`
	}
	badID struct {
		ID string `data:"a b"`
	}
	cannotStore struct {
		ID   string
		Done chan bool
	}
	generic[T any] struct{ ID string }
)

func openError[T any](t *testing.T, db *data.DB, want string) {
	t.Helper()
	_, err := data.Open[T](db)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("%T: %v, want %q", *new(T), err, want)
	}
}

func TestTagsAndWhatCannotBeOpened(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[tagged](t, db)
	must(t, store.Put(tagged{Slug: "a", ID: "x", Hidden: "gone", private: "gone", Title: "kept"}))
	got, err := store.Get("a")
	must(t, err)
	if got != (tagged{Slug: "a", ID: "x", Title: "kept"}) {
		t.Fatalf("%+v", got)
	}
	found, err := store.List(data.Where("Title", "=", "kept"))
	must(t, err)
	if len(found) != 1 {
		t.Fatal(found)
	}
	words := storeOf[reserved](t, db)
	_, err = words.Add(reserved{Order: "o", Group: "g", Select: true})
	must(t, err)
	if rows, err := words.List(data.Where("Select", "=", true), data.OrderBy("Order")); err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}

	openError[noKey](t, db, "needs an ID field")
	openError[boolKey](t, db, "cannot be a key")
	openError[twoKeys](t, db, "two key fields")
	openError[sameID](t, db, "the same ID")
	openError[badOption](t, db, "no option")
	openError[badID](t, db, "not a usable field ID")
	openError[cannotStore](t, db, "cannot be stored")
	openError[int](t, db, "not a struct")
	openError[struct{ ID string }](t, db, "use OpenTable")
	openError[generic[int]](t, db, "use OpenTable")
	if _, err := data.OpenTable[note](db, "_wails_fields"); err == nil {
		t.Error("a store took the schema table")
	}
	if _, err := data.OpenTable[note](db, "a;b"); err == nil {
		t.Error("a table name took SQL")
	}
	anonymous, err := data.OpenTable[struct{ ID string }](db, "anonymous")
	must(t, err)
	must(t, anonymous.Put(struct{ ID string }{"a"}))
}

func TestOneTableHasOneStruct(t *testing.T) {
	db, _ := testDB(t)
	first := storeOf[note](t, db)
	if second := storeOf[note](t, db); first != second {
		t.Fatal("a second Open made another store, whose lists would not follow the first")
	}
	type other struct{ ID string }
	if _, err := data.OpenTable[other](db, "note"); err == nil {
		t.Fatal("two structs opened one table")
	}
}

func TestOpenAppUsesTheConfigFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	config, err := os.UserConfigDir()
	must(t, err)
	db, err := data.OpenApp("my-app")
	must(t, err)
	defer db.Close()
	must(t, storeOf[note](t, db).Put(note{ID: "a"}))
	if _, err := os.Stat(filepath.Join(config, "my-app", "data.db")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "a/b", `a\b`} {
		if _, err := data.OpenApp(name); err == nil {
			t.Errorf("OpenApp(%q) worked", name)
		}
	}
}

func TestOpenFileTakesAnyPath(t *testing.T) {
	names := []string{"plain.db", "with space.db", "hash#1.db", "100%.db", "ünï-code.db", "new/folders/data.db"}
	if runtime.GOOS != "windows" { // Windows has no files with a ? in their name
		names = append(names, "what?.db")
	}
	for _, name := range names {
		path := filepath.Join(t.TempDir(), name)
		db := openAt(t, path)
		must(t, storeOf[note](t, db).Put(note{ID: "a", Title: name}))
		must(t, db.Close())
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		again := openAt(t, path)
		got, err := storeOf[note](t, again).Get("a")
		must(t, err)
		if got.Title != name {
			t.Fatal(got)
		}
	}
	if _, err := data.OpenFile(""); err == nil {
		t.Fatal("an empty path opened")
	}
}

func TestOpenFailsOnWhatIsNotADatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	must(t, os.WriteFile(path, []byte(strings.Repeat("this is not a database\n", 100)), 0o600))
	db, err := data.OpenFile(path)
	if err != nil {
		return // that is one place to find out
	}
	defer db.Close()
	if _, err := data.Open[note](db); err == nil {
		t.Fatal("a text file opened as a database")
	}
}

func TestMemoryDatabasesAreSeparate(t *testing.T) {
	one := openAt(t, ":memory:")
	two := openAt(t, ":memory:")
	must(t, storeOf[note](t, one).Put(note{ID: "a"}))
	if count, err := storeOf[note](t, two).Count(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if count, err := storeOf[note](t, one).Count(); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}

func TestClosedDatabase(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	list, err := store.Rows()
	must(t, err)
	must(t, db.Close())
	must(t, db.Close())
	if err := store.Put(note{ID: "a"}); !errors.Is(err, data.ErrClosed) {
		t.Fatal(err)
	}
	if _, err := store.List(); !errors.Is(err, data.ErrClosed) {
		t.Fatal(err)
	}
	if _, err := store.Count(); !errors.Is(err, data.ErrClosed) {
		t.Fatal(err)
	}
	if _, err := store.Rows(); !errors.Is(err, data.ErrClosed) {
		t.Fatal(err)
	}
	if _, err := data.Open[note](db); !errors.Is(err, data.ErrClosed) {
		t.Fatal(err)
	}
	if got := list.Get(); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestNewIDsDiffer(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		id := data.NewID()
		if seen[id] {
			t.Fatal("repeated", id)
		}
		seen[id] = true
	}
	early := data.NewID()
	time.Sleep(2 * time.Millisecond)
	if late := data.NewID(); late <= early {
		t.Fatal(early, late)
	}
}
