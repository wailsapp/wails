package datasource

import (
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// racer is a member whose BeforeSave waits at a barrier, so that two saves are in
// flight together after the rules and checks and before either writes.
type racer struct {
	ID    string `data:"id,key"`
	Email string `data:"email"`
}

// barrier is where two saves meet. A save waits there for the other, for a while: a
// Save that lets one write at a time keeps the other from coming, and the test then
// fails, saying so, rather than hanging until the test binary's own timeout.
type barrier struct {
	arrived atomic.Int32
	met     chan struct{}
	missed  atomic.Bool
}

// meetingLimit is how long a save waits at the barrier for the other.
const meetingLimit = 10 * time.Second

var racers *barrier

func (r *racer) BeforeSave() error {
	if b := racers; b != nil {
		if b.arrived.Add(1) == 2 {
			close(b.met)
		}
		select {
		case <-b.met:
		case <-time.After(meetingLimit):
			b.missed.Store(true)
		}
	}
	return nil
}

// Two people saving one email at the same moment do not both get it: the second is
// refused by the email field, as the unique check refuses a value already stored.
func TestTwoSavesOfAUniqueValueAtOnceDoNotBothLand(t *testing.T) {
	object, err := dataobject.Parse("member", []byte(`{"version": 1, "name": "Member", "table": "member", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "email", "name": "Email", "type": "string", "unique": true}]}`))
	if err != nil {
		t.Fatal(err)
	}
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := data.OpenTable[racer](db, "member")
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
	source.logic, source.name = logic, "members"

	racers = &barrier{met: make(chan struct{})}
	errs := make([]error, 2)
	var done sync.WaitGroup
	for i := range 2 {
		done.Go(func() { errs[i] = source.Save(racer{ID: data.NewID(), Email: "ada@example.com"}) })
	}
	done.Wait()
	met := !racers.missed.Load()
	racers = nil
	if !met {
		t.Fatalf("the two saves were never in flight together within %v: Save lets one write at a time, so nothing raced (%v)", meetingLimit, errs)
	}
	landed := 0
	for _, err := range errs {
		var refusal *fluidui.FieldError
		switch {
		case err == nil:
			landed++
		case errors.As(err, &refusal) && refusal.Field == "members.current.email" && refusal.Message == "Email must be unique; that value is already in use":
		default:
			t.Fatalf("a save failed with %v", err)
		}
	}
	if stored, _ := store.List(); landed != 1 || len(stored) != 1 {
		t.Fatalf("%d of two saves landed, and %d members are stored", landed, len(stored))
	}
}
