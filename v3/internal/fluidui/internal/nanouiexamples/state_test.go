package nanouiexamples

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCounterStateActions(t *testing.T) {
	var state CounterState
	if got := state.Add(1); got != 1 {
		t.Fatalf("increment = %d, want 1", got)
	}
	if got := state.Add(-1); got != 0 {
		t.Fatalf("decrement = %d, want 0", got)
	}
	state.Add(4)
	state.Reset()
	if state.Value != 0 {
		t.Fatalf("reset value = %d, want 0", state.Value)
	}
}

func TestHelloStateGreetingTodosAndHeartbeat(t *testing.T) {
	state := NewHelloState()
	if got := state.Greeting(); got != "Hello, stranger!" {
		t.Fatalf("empty-name greeting = %q", got)
	}
	state.Name = "  Ada  "
	if got := state.Greeting(); got != "Hello, Ada!" {
		t.Fatalf("trimmed greeting = %q", got)
	}
	if _, ok := state.Add("   "); ok {
		t.Fatal("accepted an empty todo")
	}
	todo, ok := state.Add("  Review  ")
	if !ok || todo.Title != "Review" {
		t.Fatalf("Add = %#v, %v", todo, ok)
	}
	if !state.Toggle(todo.ID) || !state.Todos[len(state.Todos)-1].Done {
		t.Fatal("todo did not toggle")
	}
	if !state.Remove(todo.ID) {
		t.Fatal("todo was not removed")
	}

	base := state.last
	if state.Tick(base.Add(999 * time.Millisecond)) {
		t.Fatal("heartbeat advanced before one second")
	}
	if !state.Tick(base.Add(2*time.Second + 250*time.Millisecond)) {
		t.Fatal("heartbeat did not advance")
	}
	if state.Uptime != 2 {
		t.Fatalf("uptime = %d, want 2", state.Uptime)
	}
}

func TestHelloStateTodoLimit(t *testing.T) {
	state := &HelloState{}
	for i := 0; i < helloTodoLimit; i++ {
		if _, ok := state.Add("task"); !ok {
			t.Fatalf("todo %d was rejected", i)
		}
	}
	if _, ok := state.Add("one too many"); ok {
		t.Fatal("accepted a todo beyond the row capacity")
	}
}

func TestGalleryMountsVirtualListAndButtonAction(t *testing.T) {
	app := Gallery()
	view := fluidui.NewUI()
	view.SetSkin(nanoui.Skin())
	if err := view.AddTree(app.View()); err != nil {
		t.Fatal(err)
	}
	if err := app.Mount(view); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: float64(app.Width), H: float64(app.Height)}); err != nil {
		t.Fatal(err)
	}
	list, ok := view.Lookup(galleryListID)
	if !ok || list.Kind != fluidui.ScrollAreaKind {
		t.Fatalf("large gallery list = %+v, present=%t", list, ok)
	}
	if err := view.Focus("gallery-primary"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	count, _ := view.Lookup("gallery-click-count")
	if count.Text != "1 clicks" {
		t.Fatalf("gallery click count = %q, want 1 clicks", count.Text)
	}
	if err := view.Focus("gallery-task-check-0"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeySpace, false)
	left, _ := view.Lookup("gallery-task-count")
	if left.Text != "1 of 3 left" {
		t.Fatalf("remaining gallery tasks = %q, want 1 of 3 left", left.Text)
	}
	input, _ := view.Lookup("gallery-task-input")
	input.Text = "Add a task"
	if err := view.Focus("gallery-task-add"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	row, _ := view.Lookup("gallery-task-row-3")
	check, _ := view.Lookup("gallery-task-check-3")
	if row.Hidden || check.Text != "Add a task" {
		t.Fatalf("added gallery row hidden=%t text=%q", row.Hidden, check.Text)
	}
}
