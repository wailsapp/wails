package data_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const patience = 10 * time.Second

func noteKey(n note) string { return n.ID }

// shown mounts elements in a real UI with a renderer, and lays it out.
func shown(t *testing.T, elements ...fluidui.Element) *fluidui.UI {
	t.Helper()
	view := fluidui.NewUI()
	renderer, err := testrender.New(800, 600, 1, fluidui.NeutralLight())
	must(t, err)
	t.Cleanup(func() { renderer.Close() })
	t.Cleanup(view.Close)
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = fluidui.Rect{W: 800, H: 600}
	must(t, view.AddTree(fluidui.FlexColumn(elements...).ID("page").Size(800, 600)))
	settle(t, view, func() bool { return true })
	return view
}

func settle(t *testing.T, view *fluidui.UI, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		for range 2 {
			view.Flush()
			must(t, view.Layout(view.Viewport))
			view.Update(0)
		}
		if done() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(time.Millisecond)
	}
}

// rowsBuilt notes the titles a list has shown. Row functions run on the UI thread.
type rowsBuilt struct {
	mu    sync.Mutex
	shown []string
}

func (r *rowsBuilt) row(n note) fluidui.Element {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shown = append(r.shown, n.Title)
	return fluidui.Text(n.Title).ID("title")
}

func (r *rowsBuilt) showed(title string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.shown, title)
}

func TestAListBindsAndAPutReachesIt(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	must(t, store.Put(note{ID: "a", Title: "Before the window"}))
	all, err := store.Rows()
	must(t, err)
	current := fluidui.NewProperty(note{})
	count := fluidui.Computed(all, func(rows []note) string { return fmt.Sprint(len(rows), " notes") })
	built := &rowsBuilt{}
	view := shown(t,
		fluidui.List(all, built.row).ID("notes").Key(noteKey).Select(current).Height(fluidui.Px(200)),
		fluidui.TableOf(all).ID("table").Height(fluidui.Px(200)),
		fluidui.Text("").ID("count").BindText(count),
	)
	settle(t, view, func() bool { return built.showed("Before the window") })

	// A write off the UI thread, as an action makes, reaches the list on it.
	done := make(chan error, 1)
	view.Enqueue(fluidui.Action{Name: "save", With: fluidui.With(fluidui.NewProperty(note{ID: "b", Title: "Added"}), store.Put), Done: func(err error) { done <- err }})
	settle(t, view, func() bool { return built.showed("Added") })
	if count.Get() != "2 notes" {
		t.Fatal(count.Get())
	}
	must(t, finished(t, view, done))

	// Choosing a row, then deleting it, takes the selection with it.
	current.Set(all.Get()[1])
	settle(t, view, func() bool { return true })
	view.Enqueue(fluidui.Action{Name: "delete", With: fluidui.With(current, store.Delete), Done: func(err error) { done <- err }})
	settle(t, view, func() bool { return current.Get() == note{} })
	must(t, finished(t, view, done))
	if got := len(all.Get()); got != 1 {
		t.Fatal(got)
	}
}

// finished waits for an action's Done, which runs on the UI thread, so the wait
// has to keep flushing it.
func finished(t *testing.T, view *fluidui.UI, done <-chan error) error {
	t.Helper()
	var err error
	settle(t, view, func() bool {
		select {
		case err = <-done:
			return true
		default:
			return false
		}
	})
	return err
}

func TestAFailedWriteGoesThroughTheActionPath(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	view := shown(t, fluidui.Text("Hello").ID("label"))
	heard := make(chan *fluidui.ActionError, 1)
	view.OnActionError = func(failure *fluidui.ActionError) bool {
		heard <- failure
		return true
	}
	view.Enqueue(fluidui.Action{Name: "save", With: fluidui.With(fluidui.NewProperty(note{Title: "No ID"}), store.Put)})
	var failure *fluidui.ActionError
	settle(t, view, func() bool {
		select {
		case failure = <-heard:
			return true
		default:
			return false
		}
	})
	if failure.Action != "save" || !errors.Is(failure, data.ErrNoID) {
		t.Fatal(failure)
	}
}

// A form's submit and a With's function are a store's methods, with nothing between.
func TestFormAndActionTakeAStoreAsItIs(t *testing.T) {
	db, _ := testDB(t)
	store := storeOf[note](t, db)
	current := fluidui.NewProperty(note{ID: data.NewID(), Title: "Draft"})
	title := fluidui.FieldOf(current, func(n *note) *string { return &n.Title })
	var form fluidui.Element = fluidui.FormOf(current, store.Put,
		fluidui.Field(fluidui.Input().ID("title-input").BindValue(title)).ID("title").Label("Title").Required(),
		fluidui.Button("Save").ID("save"),
		fluidui.Button("Delete").ID("delete").DoWith(fluidui.With(current, store.Delete)),
	).ID("form")
	shown(t, form)
}
