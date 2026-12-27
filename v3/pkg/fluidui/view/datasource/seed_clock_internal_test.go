package datasource

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
)

type seededVisit struct {
	ID      string    `data:"id,key"`
	Name    string    `data:"name"`
	Arrived time.Time `data:"arrived"`
}

// A project's samples are seeded at the samples' clock: a default of now fills
// with it, so seeded records agree with the dates their samples were made with.
func TestSeedingFillsDefaultsAtTheSampleClock(t *testing.T) {
	at := time.Date(2031, time.May, 6, 9, 30, 0, 0, time.Local)
	defer dataobject.SetClock(func() time.Time { return at })()
	object := &dataobject.Object{Version: 1, File: "visit", Name: "Visit", Table: "visit", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true},
		{ID: "name", Name: "Name", Type: "string"},
		{ID: "arrived", Name: "Arrived", Type: "time", Default: "now"},
	}, Samples: []map[string]any{{"Name": "Ada"}}}
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "visits.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := data.OpenTable[seededVisit](db, "visit")
	if err != nil {
		t.Fatal(err)
	}
	if err := seed(store, object, logic); err != nil {
		t.Fatal(err)
	}
	rows, err := store.List()
	if err != nil || len(rows) != 1 {
		t.Fatalf("seeded %v (%v), want one record", rows, err)
	}
	if !rows[0].Arrived.Equal(at) {
		t.Fatalf("the seeded sample arrived %v, want the clock's %v", rows[0].Arrived, at)
	}
}
