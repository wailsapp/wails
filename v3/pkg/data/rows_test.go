package data_test

import (
	"database/sql"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A list is a Ref by shape alone: this package does not import the toolkit.
var _ fluidui.Ref[[]note] = (*data.Rows[note])(nil)

func TestPackageLeavesTheToolkitOut(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skip("go list: ", err)
	}
	for _, dependency := range strings.Fields(string(output)) {
		if strings.Contains(dependency, "wails/v3/pkg/fluidui") || strings.HasSuffix(dependency, "wails/v3/pkg/application") {
			t.Fatalf("pkg/data imports %s", dependency)
		}
	}
}

func TestListFollowsWrites(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "a", Title: "One"}))
	list, err := store.Rows(data.OrderBy("-Title"))
	must(t, err)
	if got := titles(list.Get()); !slices.Equal(got, []string{"One"}) {
		t.Fatal(got)
	}
	must(t, store.Put(note{ID: "b", Title: "Two"}))
	if got := titles(list.Get()); !slices.Equal(got, []string{"Two", "One"}) {
		t.Fatal(got)
	}
	must(t, store.Put(note{ID: "a", Title: "Zero"}))
	if got := titles(list.Get()); !slices.Equal(got, []string{"Zero", "Two"}) {
		t.Fatal(got)
	}
	must(t, store.Delete(note{ID: "b"}))
	if got := titles(list.Get()); !slices.Equal(got, []string{"Zero"}) {
		t.Fatal(got)
	}
	added, err := store.Add(note{Title: "Added"})
	must(t, err)
	if got := list.Get(); !slices.Contains(got, added) {
		t.Fatal(got)
	}
	must(t, store.PutAll([]note{{ID: "c", Title: "C"}, {ID: "d", Title: "D"}}))
	if got := len(list.Get()); got != 4 {
		t.Fatal(got)
	}
}

func TestAFilteredListFollowsItsFilter(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[order](t, db)
	paid, err := store.Rows(data.Where("Paid", "=", true), data.OrderBy("Customer"), data.Limit(2))
	must(t, err)
	must(t, store.Put(order{ID: "1", Customer: "a"}))
	if got := paid.Get(); len(got) != 0 {
		t.Fatal(got)
	}
	must(t, store.Put(order{ID: "1", Customer: "a", Paid: true}))
	must(t, store.Put(order{ID: "2", Customer: "b", Paid: true}))
	must(t, store.Put(order{ID: "3", Customer: "c", Paid: true}))
	if got := paid.Get(); len(got) != 2 || got[1].ID != "2" {
		t.Fatal(got)
	}
	must(t, store.Put(order{ID: "1", Customer: "a"}))
	if got := paid.Get(); len(got) != 2 || got[1].ID != "3" {
		t.Fatal(got)
	}
}

func TestSeveralListsAndStoresOnOneDatabase(t *testing.T) {
	db, _ := testDB(t)
	notes := storeOf[note](t, db)
	people := storeOf[order](t, db)
	first, err := notes.Rows()
	must(t, err)
	second, err := notes.Rows(data.Limit(1))
	must(t, err)
	others, err := people.Rows()
	must(t, err)
	must(t, notes.PutAll([]note{{ID: "a"}, {ID: "b"}}))
	if len(first.Get()) != 2 || len(second.Get()) != 1 || len(others.Get()) != 0 {
		t.Fatal(first.Get(), second.Get(), others.Get())
	}
}

func TestWatchHearsChangesOnly(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	list, err := store.Rows()
	must(t, err)
	var heard [][]string
	cancel := list.Watch(func(rows []note) { heard = append(heard, titles(rows)) })
	must(t, store.Put(note{ID: "a", Title: "One"}))
	must(t, store.Put(note{ID: "a", Title: "One"})) // no change
	must(t, store.Delete(note{ID: "not there"}))
	must(t, store.Put(note{ID: "a", Title: "Two"}))
	cancel()
	must(t, store.Put(note{ID: "a", Title: "Three"}))
	want := [][]string{{"One"}, {"Two"}}
	if !slices.EqualFunc(heard, want, slices.Equal) {
		t.Fatal(heard)
	}
}

func TestAWatcherCanWrite(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	list, err := store.Rows()
	must(t, err)
	var wrote atomic.Bool
	list.Watch(func([]note) {
		if !wrote.Swap(true) {
			if err := store.Put(note{ID: "second"}); err != nil {
				t.Error(err)
			}
		}
	})
	done := make(chan error)
	go func() { done <- store.Put(note{ID: "first"}) }()
	select {
	case err := <-done:
		must(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("a write from a watcher deadlocked")
	}
	if got := len(list.Get()); got != 2 {
		t.Fatal(got)
	}
}

func TestListsCannotBeChangedFromOutside(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "a", Title: "One"}))
	list, err := store.Rows()
	must(t, err)
	list.Set(nil)
	got := list.Get()
	if len(got) != 1 {
		t.Fatal("Set changed a list")
	}
	got[0].Title = "Changed"
	if list.Get()[0].Title != "One" {
		t.Fatal("Get gave out the list's own slice")
	}
}

func TestAListThatCannotBeReadFailsTheWrite(t *testing.T) {
	db, path := testDB(t)
	store := storeOf[order](t, db)
	must(t, store.Put(order{ID: "1"}))
	list, err := store.Rows()
	must(t, err)
	// Damage a row behind the store's back.
	damage, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer damage.Close()
	_, err = damage.Exec(`UPDATE "order" SET "Items" = '{' WHERE "ID" = '1'`)
	must(t, err)
	err = store.Put(order{ID: "2"})
	if err == nil || !strings.Contains(err.Error(), "landed, but a list") {
		t.Fatal(err)
	}
	if len(list.Get()) != 1 {
		t.Fatal("a failed read changed the list")
	}
	if _, err := damage.Exec(`UPDATE "order" SET "Items" = 'null' WHERE "ID" = '1'`); err != nil {
		t.Fatal(err)
	}
	must(t, store.Put(order{ID: "3"}))
	if len(list.Get()) != 3 {
		t.Fatal("the list did not recover")
	}
}

func TestReadingAListDoesNotWaitForTheDatabase(t *testing.T) {
	db, path := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "a"}))
	list, err := store.Rows()
	must(t, err)
	// Another connection holds the write lock, so a write here has to wait.
	blocker, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer blocker.Close()
	blocker.SetMaxOpenConns(1)
	_, err = blocker.Exec("BEGIN IMMEDIATE")
	must(t, err)
	written := make(chan error, 1)
	go func() { written <- store.Put(note{ID: "b"}) }()
	time.Sleep(50 * time.Millisecond)
	select {
	case err := <-written:
		t.Fatalf("the write did not wait: %v", err)
	default:
	}
	start := time.Now()
	for range 100 {
		list.Get()
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("100 reads of a list took %v, so they waited with the write", took)
	}
	_, err = blocker.Exec("ROLLBACK")
	must(t, err)
	must(t, <-written)
	if got := len(list.Get()); got != 2 {
		t.Fatal(got)
	}
}

func TestConcurrentUse(t *testing.T) {
	for name, path := range map[string]string{"file": "", "memory": ":memory:"} {
		t.Run(name, func(t *testing.T) {
			var db *data.DB
			if path == "" {
				db, _ = testDB(t)
			} else {
				db = openAt(t, path)
			}
			store := storeOf[note](t, db)
			list, err := store.Rows(data.OrderBy("ID"))
			must(t, err)
			var heard atomic.Int64
			list.Watch(func([]note) { heard.Add(1) })
			const writers, each = 8, 40
			var group sync.WaitGroup
			stop := make(chan struct{})
			for w := range writers {
				group.Go(func() {
					for i := range each {
						id := fmt.Sprintf("%d-%d", w, i)
						if err := store.Put(note{ID: id, Title: "first"}); err != nil {
							t.Error(err)
							return
						}
						if err := store.Put(note{ID: id, Title: "second"}); err != nil {
							t.Error(err)
							return
						}
						if i%2 == 0 {
							if err := store.Delete(note{ID: id}); err != nil {
								t.Error(err)
								return
							}
						}
					}
				})
			}
			var readers sync.WaitGroup
			for range 4 {
				readers.Go(func() {
					for {
						select {
						case <-stop:
							return
						default:
						}
						if _, err := store.List(data.Limit(10)); err != nil {
							t.Error(err)
							return
						}
						if _, err := store.Count(); err != nil {
							t.Error(err)
							return
						}
						list.Get()
					}
				})
			}
			group.Wait()
			close(stop)
			readers.Wait()
			want := writers * each / 2
			if count, err := store.Count(); err != nil || count != want {
				t.Fatal(count, err)
			}
			stored, err := store.List(data.OrderBy("ID"))
			must(t, err)
			if got := list.Get(); !slices.Equal(got, stored) {
				t.Fatalf("the list ended with %d rows, and the table has %d", len(got), len(stored))
			}
			if heard.Load() == 0 {
				t.Fatal("no watcher heard anything")
			}
		})
	}
}

func TestTwoHandlesOnOneFile(t *testing.T) {
	first, path := testDB(t)
	second := openAt(t, path)
	stores := []*data.Store[note]{storeOf[note](t, first), storeOf[note](t, second)}
	var group sync.WaitGroup
	for s, store := range stores {
		group.Go(func() {
			for i := range 100 {
				if err := store.Put(note{ID: fmt.Sprint(s, "-", i)}); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	group.Wait()
	if count, err := stores[0].Count(); err != nil || count != 200 {
		t.Fatal(count, err)
	}
}

func TestCloseWaitsForAWrite(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	var group sync.WaitGroup
	for w := range 4 {
		group.Go(func() {
			for i := 0; ; i++ {
				err := store.Put(note{ID: fmt.Sprint(w, "-", i)})
				if errors.Is(err, data.ErrClosed) {
					return
				}
				if err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	time.Sleep(20 * time.Millisecond)
	must(t, db.Close())
	group.Wait()
}

type row struct {
	ID    string
	Title string
	Body  string
	Done  bool
	Rank  int
	Made  time.Time
	Tags  []string
}

func manyRows(count int) []row {
	rows := make([]row, count)
	made := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range rows {
		rows[i] = row{ID: fmt.Sprintf("%06d", i), Title: fmt.Sprint("Title ", i), Body: strings.Repeat("body ", 20), Rank: i % 100,
			Made: made.Add(time.Duration(i) * time.Minute), Tags: []string{"a", "b"}}
	}
	return rows
}

func TestTenThousandRows(t *testing.T) {
	const count = 10_000
	db, _ := testDB(t)
	store := storeOf[row](t, db)
	rows := manyRows(count)
	timed := func(name string, limit time.Duration, work func()) {
		t.Helper()
		start := time.Now()
		work()
		took := time.Since(start)
		t.Logf("%-46s %v", name, took.Round(100*time.Microsecond))
		if took > limit {
			t.Errorf("%s took %v, over %v", name, took, limit)
		}
	}
	// The limits are for a loaded machine under -race: the log is the measurement.
	timed("PutAll, 10k rows in one transaction", 30*time.Second, func() { must(t, store.PutAll(rows)) })
	var list *data.Rows[row]
	timed("Rows, first load of 10k", 10*time.Second, func() {
		var err error
		list, err = store.Rows(data.OrderBy("Title"))
		must(t, err)
	})
	timed("List, 10k by the key's order", 10*time.Second, func() {
		found, err := store.List()
		must(t, err)
		if len(found) != count {
			t.Fatal(len(found))
		}
	})
	timed("List, a filter finding 100, unindexed", 5*time.Second, func() {
		found, err := store.List(data.Where("Rank", "=", 7))
		must(t, err)
		if len(found) != 100 {
			t.Fatal(len(found))
		}
	})
	timed("Count", time.Second, func() { must(t, err2(store.Count())) })
	timed("Get by ID", time.Second, func() { must(t, err2(store.Get("005000"))) })
	timed("Put, one row, with a 10k list following", 10*time.Second, func() {
		changed := rows[5000]
		changed.Title = "Changed"
		must(t, store.Put(changed))
	})
	timed("Rows.Get, 10k", 100*time.Millisecond, func() {
		if got := list.Get(); len(got) != count {
			t.Fatal(len(got))
		}
	})
	timed("Delete, one row, with a 10k list following", 10*time.Second, func() { must(t, store.Delete(rows[0])) })
}

func err2[T any](_ T, err error) error { return err }

func BenchmarkPut(b *testing.B) {
	db, _ := testDB(b)
	store := storeOf[note](b, db)
	for i := 0; b.Loop(); i++ {
		if err := store.Put(note{ID: fmt.Sprint(i), Title: "A note"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPutWithAListOfTenThousand(b *testing.B) {
	db, _ := testDB(b)
	store := storeOf[row](b, db)
	rows := manyRows(10_000)
	must(b, store.PutAll(rows))
	list, err := store.Rows()
	must(b, err)
	for i := 0; b.Loop(); i++ {
		rows[i%len(rows)].Rank = i
		if err := store.Put(rows[i%len(rows)]); err != nil {
			b.Fatal(err)
		}
	}
	_ = list.Get()
}

func BenchmarkListTenThousand(b *testing.B) {
	db, _ := testDB(b)
	store := storeOf[row](b, db)
	must(b, store.PutAll(manyRows(10_000)))
	for b.Loop() {
		if _, err := store.List(); err != nil {
			b.Fatal(err)
		}
	}
}
