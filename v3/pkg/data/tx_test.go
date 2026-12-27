package data_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/data"
)

type ticket struct {
	ID     string
	Title  string
	Status string
}

type movement struct {
	ID     int
	Ticket string
	Code   string
}

// openTwo opens two stores on one database, with movement codes kept unique.
func openTwo(t *testing.T) (*data.DB, *data.Store[ticket], *data.Store[movement]) {
	t.Helper()
	db, _ := testDB(t)
	tickets := storeOf[ticket](t, db)
	movements := storeOf[movement](t, db)
	must(t, movements.Unique("Code"))
	return db, tickets, movements
}

func TestATransactionLandsWritesToSeveralStoresTogether(t *testing.T) {
	db, tickets, movements := openTwo(t)
	ticketList, err := tickets.Rows()
	must(t, err)
	movementList, err := movements.Rows()
	must(t, err)
	err = db.Transaction(func(tx *data.Tx) error {
		if err := tickets.In(tx).Put(ticket{ID: "t1", Title: "Printer", Status: "open"}); err != nil {
			return err
		}
		added, err := movements.In(tx).Add(movement{Ticket: "t1", Code: "M1"})
		if err != nil {
			return err
		}
		if added.ID == 0 {
			t.Error("Add in a transaction did not number the record")
		}
		// Reads in the transaction see its writes.
		if count, err := movements.In(tx).Count(); err != nil || count != 1 {
			t.Errorf("Count in the transaction = %d, %v; want 1", count, err)
		}
		if got, err := tickets.In(tx).Get("t1"); err != nil || got.Title != "Printer" {
			t.Errorf("Get in the transaction = %+v, %v", got, err)
		}
		// Until it lands, no list shows them.
		if len(ticketList.Get()) != 0 || len(movementList.Get()) != 0 {
			t.Error("a list showed a write before the transaction landed")
		}
		return nil
	})
	must(t, err)
	if len(ticketList.Get()) != 1 || len(movementList.Get()) != 1 {
		t.Fatalf("after the transaction the lists hold %d tickets and %d movements; want 1 and 1", len(ticketList.Get()), len(movementList.Get()))
	}
}

func TestAFailingSecondWriteKeepsNeither(t *testing.T) {
	db, tickets, movements := openTwo(t)
	must(t, movements.Put(movement{ID: 1, Ticket: "old", Code: "M1"}))
	ticketList, err := tickets.Rows()
	must(t, err)
	watched := 0
	cancel := ticketList.Watch(func([]ticket) { watched++ })
	defer cancel()
	err = db.Transaction(func(tx *data.Tx) error {
		if err := tickets.In(tx).Put(ticket{ID: "t1", Title: "Printer"}); err != nil {
			return err
		}
		// M1 is taken, so the second write is refused.
		_, err := movements.In(tx).Add(movement{Ticket: "t1", Code: "M1"})
		return err
	})
	var taken *data.TakenError
	if !errors.As(err, &taken) || taken.Field != "Code" {
		t.Fatalf("Transaction = %v; want the taken code", err)
	}
	if _, err := tickets.Get("t1"); !errors.Is(err, data.ErrNotFound) {
		t.Errorf("the first write landed though the second was refused: %v", err)
	}
	if count, err := movements.Count(); err != nil || count != 1 {
		t.Errorf("movements = %d; want the 1 there was", count)
	}
	if len(ticketList.Get()) != 0 || watched != 0 {
		t.Errorf("a list heard of a write that did not land: %d rows, told %d times", len(ticketList.Get()), watched)
	}
}

func TestAUniqueCheckInATransactionSeesItsOwnWrites(t *testing.T) {
	db, _, movements := openTwo(t)
	err := db.Transaction(func(tx *data.Tx) error {
		if _, err := movements.In(tx).Add(movement{Ticket: "t1", Code: "M7"}); err != nil {
			return err
		}
		_, err := movements.In(tx).Add(movement{Ticket: "t2", Code: "M7"})
		return err
	})
	var taken *data.TakenError
	if !errors.As(err, &taken) {
		t.Fatalf("two records with one code in a transaction = %v; want the second refused", err)
	}
	if count, err := movements.Count(); err != nil || count != 0 {
		t.Errorf("movements = %d; want none, as the transaction did not land", count)
	}
}

func TestAnErrorOrAPanicInATransactionKeepsNothing(t *testing.T) {
	db, tickets, _ := openTwo(t)
	stop := errors.New("stop")
	err := db.Transaction(func(tx *data.Tx) error {
		must(t, tickets.In(tx).Put(ticket{ID: "t1"}))
		return stop
	})
	if !errors.Is(err, stop) {
		t.Fatalf("Transaction = %v; want fn's error", err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("a panic in a transaction did not reach the caller")
			}
		}()
		db.Transaction(func(tx *data.Tx) error {
			must(t, tickets.In(tx).Put(ticket{ID: "t2"}))
			panic("boom")
		})
	}()
	if all, err := tickets.List(); err != nil || len(all) != 0 {
		t.Errorf("tickets = %v; want none", all)
	}
	// The database is still usable, so the panic let go of the writer.
	must(t, tickets.Put(ticket{ID: "t3"}))
}

func TestOthersSeeATransactionOnlyWhenItLands(t *testing.T) {
	db, tickets, _ := openTwo(t)
	type read struct {
		n   int
		err error
	}
	seen := make(chan read)
	err := db.Transaction(func(tx *data.Tx) error {
		must(t, tickets.In(tx).Put(ticket{ID: "t1"}))
		// A read outside the transaction, on another connection.
		go func() {
			all, err := tickets.List()
			seen <- read{len(all), err}
		}()
		if got := <-seen; got.err != nil || got.n != 0 {
			t.Errorf("a read outside the transaction saw %d tickets (%v) before it landed", got.n, got.err)
		}
		return nil
	})
	must(t, err)
	if all, err := tickets.List(); err != nil || len(all) != 1 {
		t.Errorf("after the transaction landed, tickets = %d; want 1", len(all))
	}
}

func TestAStoreInAFinishedTransactionRefusesWork(t *testing.T) {
	db, tickets, _ := openTwo(t)
	var kept *data.Tx
	must(t, db.Transaction(func(tx *data.Tx) error {
		kept = tx
		return nil
	}))
	if err := tickets.In(kept).Put(ticket{ID: "late"}); !errors.Is(err, data.ErrTxDone) {
		t.Errorf("Put after the transaction = %v; want ErrTxDone", err)
	}
	if _, err := tickets.In(kept).List(); !errors.Is(err, data.ErrTxDone) {
		t.Errorf("List after the transaction = %v; want ErrTxDone", err)
	}
	if _, err := tickets.In(kept).Rows(); err == nil {
		t.Error("Rows of a store in a transaction made a list")
	}
}

func TestATransactionDeletesAndUpdates(t *testing.T) {
	db, tickets, movements := openTwo(t)
	must(t, tickets.PutAll([]ticket{{ID: "t1", Status: "open"}, {ID: "t2", Status: "open"}}))
	must(t, db.Transaction(func(tx *data.Tx) error {
		if err := tickets.In(tx).Delete(ticket{ID: "t1"}); err != nil {
			return err
		}
		if _, err := tickets.In(tx).Save(ticket{ID: "t2", Status: "closed"}); err != nil {
			return err
		}
		_, err := movements.In(tx).Add(movement{Ticket: "t2", Code: "closed"})
		return err
	}))
	all, _ := tickets.List()
	if len(all) != 1 || all[0].ID != "t2" || all[0].Status != "closed" {
		t.Errorf("tickets = %+v; want t2 closed alone", all)
	}
	codes := []string{}
	moves, _ := movements.List()
	for _, m := range moves {
		codes = append(codes, m.Code)
	}
	if !slices.Equal(codes, []string{"closed"}) {
		t.Errorf("movements = %v", codes)
	}
}

// A PutAll that fails part-way keeps none of its records, even when the function goes
// on and the transaction lands, as a PutAll by itself does.
func TestAFailedWriteInATransactionKeepsNoneOfItself(t *testing.T) {
	db, tickets, movements := openTwo(t)
	_, err := movements.Add(movement{Ticket: "t0", Code: "M1"})
	must(t, err)
	err = db.Transaction(func(tx *data.Tx) error {
		must(t, tickets.In(tx).Put(ticket{ID: "t1", Title: "Printer"}))
		if err := movements.In(tx).PutAll([]movement{{ID: 10, Ticket: "t1", Code: "M2"}, {ID: 11, Ticket: "t1", Code: "M1"}}); err == nil {
			t.Error("PutAll with a taken code succeeded")
		}
		return nil
	})
	must(t, err)
	moves, err := movements.List()
	must(t, err)
	if len(moves) != 1 || moves[0].Code != "M1" {
		t.Errorf("movements = %+v, want the first alone", moves)
	}
	if all, err := tickets.List(); err != nil || len(all) != 1 {
		t.Errorf("the ticket written beside it = %v, %v; want it kept", all, err)
	}
}

// A store refuses a transaction of another database.
func TestAStoreRefusesATransactionOfAnotherDatabase(t *testing.T) {
	db, _, _ := openTwo(t)
	_, other, _ := openTwo(t)
	err := db.Transaction(func(tx *data.Tx) error {
		if err := other.In(tx).Put(ticket{ID: "t1"}); err == nil {
			t.Error("a store wrote in a transaction of another database")
		}
		if _, err := other.In(tx).Count(); err == nil {
			t.Error("a store read in a transaction of another database")
		}
		return nil
	})
	must(t, err)
}

type counter struct {
	ID    string
	Count int
}

// Two handles on one file, as two windows of an app or two of its processes have,
// each read a count and write it one more, in transactions at the same moment. A
// transaction takes the write lock as it begins, so they take turns: none fails with
// the database locked part-way through, upgrading from its read, and no count is lost.
func TestTransactionsOfTwoHandlesOnOneFileTakeTurns(t *testing.T) {
	first, path := testDB(t)
	second := openAt(t, path)
	counts := []*data.Store[counter]{storeOf[counter](t, first), storeOf[counter](t, second)}
	must(t, counts[0].Put(counter{ID: "c"}))
	dbs := []*data.DB{first, second}
	const each = 25
	start := make(chan struct{})
	failed := make(chan error, 2*each)
	var done sync.WaitGroup
	for i := range dbs {
		done.Add(1)
		go func() {
			defer done.Done()
			<-start
			for range each {
				failed <- dbs[i].Transaction(func(tx *data.Tx) error {
					held, err := counts[i].In(tx).Get("c")
					if err != nil {
						return err
					}
					// A moment between the read and the write, for the other to read too.
					time.Sleep(time.Millisecond)
					held.Count++
					return counts[i].In(tx).Put(held)
				})
			}
		}()
	}
	close(start)
	done.Wait()
	close(failed)
	for err := range failed {
		if err != nil {
			t.Fatalf("a transaction failed: %v", err)
		}
	}
	got, err := counts[0].Get("c")
	must(t, err)
	if got.Count != 2*each {
		t.Fatalf("the count is %d after %d transactions, so some were lost", got.Count, 2*each)
	}
}

// An AddAll refused part-way keeps none of its records, even when the function handles
// the refusal and the transaction lands: the record it added before the refusal goes
// too, as AddAll by itself is all or none.
func TestARefusedAddAllInATransactionKeepsNoneOfItself(t *testing.T) {
	db, tickets, movements := openTwo(t)
	_, err := movements.Add(movement{Ticket: "t0", Code: "A"})
	must(t, err)
	err = db.Transaction(func(tx *data.Tx) error {
		must(t, tickets.In(tx).Put(ticket{ID: "t1", Title: "Printer"}))
		_, err := movements.In(tx).AddAll([]movement{{Ticket: "t1", Code: "B"}, {Ticket: "t1", Code: "A"}})
		var taken *data.TakenError
		if !errors.As(err, &taken) {
			t.Errorf("AddAll with a taken code = %v; want it refused", err)
		}
		return nil
	})
	must(t, err)
	moves, err := movements.List()
	must(t, err)
	if len(moves) != 1 || moves[0].Code != "A" {
		t.Errorf("movements = %+v, want the first alone", moves)
	}
	if all, err := tickets.List(); err != nil || len(all) != 1 {
		t.Errorf("the ticket written beside it = %v, %v; want it kept", all, err)
	}
}

// Stores In one transaction write from goroutines at once, as a Store may be used, and
// each write keeps its own outcome: a PutAll that fails part-way keeps none of itself,
// and takes none of the writes made beside it with it.
func TestWritesAtOnceInATransactionKeepTheirOwnOutcomes(t *testing.T) {
	db, tickets, movements := openTwo(t)
	_, err := movements.Add(movement{Ticket: "t0", Code: "taken"})
	must(t, err)
	batch := make([]movement, 200)
	for i := range batch {
		batch[i] = movement{ID: 100 + i, Ticket: "t1", Code: fmt.Sprint("M", i)}
	}
	batch[len(batch)-1].Code = "taken"
	var landed []string
	err = db.Transaction(func(tx *data.Tx) error {
		start, finished := make(chan struct{}), make(chan error, 1)
		go func() {
			<-start
			finished <- movements.In(tx).PutAll(batch)
		}()
		for n := 0; ; n++ {
			id := fmt.Sprint("t", n)
			if err := tickets.In(tx).Put(ticket{ID: id}); err != nil {
				t.Errorf("Put of %s beside the PutAll: %v", id, err)
			} else {
				landed = append(landed, id)
			}
			if n == 0 {
				// The PutAll starts once the first ticket is written, however the
				// goroutines are scheduled, and the tickets go on being written beside it.
				close(start)
			}
			select {
			case err := <-finished:
				if err == nil {
					t.Error("a PutAll with a taken code succeeded")
				}
				return nil
			default:
			}
		}
	})
	must(t, err)
	if len(landed) == 0 {
		t.Fatal("no Put landed beside the PutAll")
	}
	for _, id := range landed {
		if _, err := tickets.Get(id); err != nil {
			t.Fatalf("ticket %s, whose Put succeeded beside the failed PutAll, is gone: %v", id, err)
		}
	}
	if count, err := movements.Count(); err != nil || count != 1 {
		t.Errorf("movements = %d, %v; want the 1 there was", count, err)
	}
}
