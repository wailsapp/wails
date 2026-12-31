package data_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

// AddAll numbers the records an integer key leaves at zero, gives a string key its ID,
// and lands them all in one transaction, so the lists change once.
func TestAddAllNumbersAndLandsEveryRecordAtOnce(t *testing.T) {
	db, _ := testDB(t)
	numbered := storeOf[counted](t, db)
	_, err := numbered.Add(counted{Name: "First"})
	must(t, err)
	rows, err := numbered.Rows()
	must(t, err)
	changes := 0
	stop := rows.Watch(func([]counted) { changes++ })
	defer stop()
	stored, err := numbered.AddAll([]counted{{Name: "Second"}, {Name: "Third"}})
	must(t, err)
	if len(stored) != 2 || stored[0].ID != 2 || stored[1].ID != 3 || stored[1].Name != "Third" {
		t.Fatalf("stored %+v", stored)
	}
	if got := rows.Get(); len(got) != 3 || changes != 1 {
		t.Fatalf("the list holds %d after %d changes, want 3 after 1", len(got), changes)
	}
	text := storeOf[note](t, db)
	notes, err := text.AddAll([]note{{Title: "One"}, {Title: "Two"}})
	must(t, err)
	if notes[0].ID == "" || notes[0].ID == notes[1].ID {
		t.Fatalf("IDs %q and %q", notes[0].ID, notes[1].ID)
	}
}

// A value a unique field already has refuses the whole of AddAll, and so does one an
// earlier record of the same call has: nothing lands.
func TestAddAllIsOneTransactionForUniqueFields(t *testing.T) {
	db, _ := testDB(t)
	badges, err := data.Open[badge](db)
	must(t, err)
	must(t, badges.Unique("Code"))
	_, err = badges.Add(badge{Code: "A"})
	must(t, err)
	var taken *data.TakenError
	if _, err := badges.AddAll([]badge{{Code: "B"}, {Code: "A"}}); !errors.As(err, &taken) {
		t.Fatalf("a taken code: %v", err)
	}
	if _, err := badges.AddAll([]badge{{Code: "C"}, {Code: "C"}}); !errors.As(err, &taken) {
		t.Fatalf("a code twice in one call: %v", err)
	}
	if count, err := badges.Count(); err != nil || count != 1 {
		t.Fatalf("%d badges (%v), want the one added first", count, err)
	}
}

type seating struct {
	ID   int
	Seat int
	Row  float64
}

// AddAll compares a number as the database does, from one reading of the records: a
// seat taken is taken whether the record numbering it is old or new to the call, and
// so is a whole number held as a real.
func TestAddAllComparesNumbersAsTheDatabaseDoes(t *testing.T) {
	db, _ := testDB(t)
	tickets, err := data.Open[seating](db)
	must(t, err)
	must(t, tickets.Unique("Seat", "Row"))
	_, err = tickets.Add(seating{Seat: 3, Row: 2})
	must(t, err)
	var taken *data.TakenError
	for _, refused := range [][]seating{{{Seat: 4, Row: 1}, {Seat: 3, Row: 5}}, {{Seat: 5, Row: 2}}, {{Seat: 6, Row: 7}, {Seat: 6, Row: 8}}} {
		if _, err := tickets.AddAll(refused); !errors.As(err, &taken) {
			t.Fatalf("AddAll(%v): %v", refused, err)
		}
	}
	stored, err := tickets.AddAll([]seating{{Seat: 4, Row: 1.5}, {Seat: 5, Row: 3}})
	must(t, err)
	if len(stored) != 2 || stored[0].ID != 2 || stored[1].ID != 3 {
		t.Fatalf("stored %+v", stored)
	}
}

type (
	rankWhole struct {
		ID   int
		Rank int
	}
	rankReal struct {
		ID   int
		Rank float64
	}
)

// A whole number field that becomes a float keeps its integer column, so the records
// hold integers, the old ones and the new, while AddAll is given floats. It compares
// them as the database does, as Add does, at 2^53, which the change of type allows,
// and above it.
func TestAddAllComparesWholeFloatsWithAnIntegerColumn(t *testing.T) {
	db, path := testDB(t)
	whole, err := data.OpenTable[rankWhole](db, "rank")
	must(t, err)
	_, err = whole.Add(rankWhole{Rank: 1 << 53})
	must(t, err)
	must(t, db.Close())
	floats, err := data.OpenTable[rankReal](openAt(t, path), "rank")
	must(t, err)
	must(t, floats.Unique("Rank"))
	var taken *data.TakenError
	if _, err := floats.Add(rankReal{Rank: 1 << 53}); !errors.As(err, &taken) {
		t.Fatalf("Add of the rank there was: %v; want it refused", err)
	}
	if _, err := floats.AddAll([]rankReal{{Rank: 1 << 53}}); !errors.As(err, &taken) {
		t.Fatalf("AddAll of the rank there was: %v; want it refused", err)
	}
	_, err = floats.AddAll([]rankReal{{Rank: 1e16}})
	must(t, err)
	if _, err := floats.AddAll([]rankReal{{Rank: 1e16}}); !errors.As(err, &taken) {
		t.Fatalf("AddAll of a rank an AddAll gave: %v; want it refused", err)
	}
	// An integer no float holds is not the float nearest it.
	_, err = raw(t, path).Exec(`INSERT INTO "rank" ("ID", "Rank") VALUES (100, ?)`, int64(1<<54+1))
	must(t, err)
	_, err = floats.AddAll([]rankReal{{Rank: 1 << 54}})
	must(t, err)
	if count, err := floats.Count(); err != nil || count != 4 {
		t.Fatalf("%d ranks (%v), want 4", count, err)
	}
}

type entry struct {
	ID   int
	Tags []string
}

// An AddAll that lands, but after which a list cannot be read, returns the records as
// stored beside the error, with the numbers the database gave them, as Add returns
// its record: they are stored, and adding them again would add them twice.
func TestAddAllReturnsWhatLandedWhenAListCannotBeRead(t *testing.T) {
	db, path := testDB(t)
	entries := storeOf[entry](t, db)
	_, err := entries.Add(entry{})
	must(t, err)
	list, err := entries.Rows()
	must(t, err)
	// Damage a row behind the store's back, so the list cannot be read again.
	damage, err := sql.Open("sqlite", "file:"+path)
	must(t, err)
	defer damage.Close()
	_, err = damage.Exec(`UPDATE "entry" SET "Tags" = '{' WHERE "ID" = 1`)
	must(t, err)
	stored, err := entries.AddAll([]entry{{Tags: []string{"new"}}, {}})
	if err == nil || !strings.Contains(err.Error(), "landed, but a list") {
		t.Fatalf("AddAll = %v; want the list that could not be read", err)
	}
	if len(stored) != 2 || stored[0].ID != 2 || stored[1].ID != 3 || stored[0].Tags[0] != "new" {
		t.Fatalf("AddAll returned %+v; want the two records as stored", stored)
	}
	if count, err := entries.Count(); err != nil || count != 3 {
		t.Fatalf("%d entries (%v); want 3", count, err)
	}
	if len(list.Get()) != 1 {
		t.Fatal("a failed read changed the list")
	}
}
