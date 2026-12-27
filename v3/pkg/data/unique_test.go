package data_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/data"
)

// badge holds a code no two badges share. Its BeforeSave waits at a barrier, so two
// saves are in flight at once before either writes.
type badge struct {
	ID   string
	Code string
	Seq  int
}

var badgeBarrier *sync.WaitGroup

func (b *badge) BeforeSave() error {
	if badgeBarrier != nil {
		badgeBarrier.Done()
		badgeBarrier.Wait()
	}
	return nil
}

// Two saves of one code at the same moment cannot both land: the store checks inside
// the write, under the database's write lock, whichever way the record is written.
func TestUniqueHoldsForTwoSavesAtOnce(t *testing.T) {
	db, _ := testDB(t)
	badges, err := data.Open[badge](db)
	if err != nil {
		t.Fatal(err)
	}
	if err := badges.Unique("Code"); err != nil {
		t.Fatal(err)
	}
	if err := badges.Unique("Nothing"); err == nil {
		t.Fatal("a field the struct does not have was kept unique")
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(badges.Unique("Code"))
	for _, write := range []struct {
		name string
		save func(badge) error
	}{
		{"Put", badges.Put},
		{"Add", func(b badge) error { _, err := badges.Add(b); return err }},
		{"Save", func(b badge) error { _, err := badges.Save(b); return err }},
	} {
		t.Run(write.name, func(t *testing.T) {
			code := "code-" + write.name
			badgeBarrier = &sync.WaitGroup{}
			badgeBarrier.Add(2)
			errs := make([]error, 2)
			var done sync.WaitGroup
			for i := range 2 {
				done.Go(func() { errs[i] = write.save(badge{ID: data.NewID(), Code: code, Seq: i}) })
			}
			done.Wait()
			badgeBarrier = nil
			var taken *data.TakenError
			landed := 0
			for _, err := range errs {
				switch {
				case err == nil:
					landed++
				case errors.As(err, &taken) && taken.Field == "Code":
				default:
					t.Fatalf("a save failed with %v", err)
				}
			}
			if landed != 1 {
				t.Fatalf("%d of two saves of one code landed", landed)
			}
			held, err := badges.List(data.Where("Code", "=", code))
			must(err)
			if len(held) != 1 {
				t.Fatalf("%d badges have one code", len(held))
			}
			// A record keeps its own value, and empty text is no one's.
			held[0].Seq = 9
			must(badges.Put(held[0]))
			must(badges.Put(badge{ID: data.NewID()}))
			must(badges.Put(badge{ID: data.NewID()}))
		})
	}
}
