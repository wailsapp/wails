//go:build !production

package fluidui_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

type keptRecord struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
}

// A data source's record being edited is a named property, and it starts as a new
// record with an ID of its own in every build: that ID is not what the code chose, so
// it must not stop the record coming back.
func TestADataSourceKeepsTheRecordBeingEditedAcrossARebuild(t *testing.T) {
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := data.Open[keptRecord](db)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(keptRecord{ID: "stored", Title: "Shopping"}); err != nil {
		t.Fatal(err)
	}
	build := func() *datasource.Source[keptRecord] {
		t.Helper()
		source, err := datasource.New(store)
		if err != nil {
			t.Fatal(err)
		}
		datasource.Bind(view.NewBindings(), "notes", source)
		return source
	}
	next, _ := fluidui.RebuildForTest(t)
	// Bindings name what they bind while a development run is being recorded.
	t.Cleanup(viewtrace.Use(viewtrace.NewSession(1000)))

	// A new record, typed into and not saved.
	next()
	first := build()
	draft := first.Current.Get()
	if draft.ID == "" {
		t.Fatal("a new record has no ID")
	}
	draft.Title = "half typed"
	first.Current.Set(draft)
	next()
	second := build()
	if got := second.Current.Get(); got != draft {
		t.Fatalf("the new record came back as %+v, want %+v", got, draft)
	}

	// A stored record, chosen and changed.
	edited := keptRecord{ID: "stored", Title: "Shopping, and milk"}
	second.Current.Set(edited)
	next()
	third := build()
	if got := third.Current.Get(); got != edited {
		t.Fatalf("the stored record came back as %+v, want %+v", got, edited)
	}
	runtime.KeepAlive([]any{first, second, third})
}

// Without wails3 dev, a data source starts on a new record with an ID, as before.
func TestADataSourceStartsWithANewRecord(t *testing.T) {
	db, err := data.OpenFile(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := data.Open[keptRecord](db)
	if err != nil {
		t.Fatal(err)
	}
	source, err := datasource.New(store)
	if err != nil {
		t.Fatal(err)
	}
	datasource.Bind(view.NewBindings(), "notes", source)
	if source.Current.Get().ID == "" {
		t.Fatal("a bound source's new record has no ID")
	}
}
