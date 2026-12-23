package fluidui

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

const patience = 5 * time.Second

func receive[T any](t *testing.T, channel <-chan T) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-time.After(patience):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

// settle flushes until the queue is empty and nothing is left to post.
func settle(t *testing.T, view *UI) {
	t.Helper()
	deadline := time.Now().Add(patience)
	shared := view.shared()
	for time.Now().Before(deadline) {
		view.Flush()
		shared.mu.Lock()
		idle := !shared.working && len(shared.work) == 0
		shared.mu.Unlock()
		if idle {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the queue never settled")
}

func TestActionsRunInOrderOneAtATime(t *testing.T) {
	var (
		mu      sync.Mutex
		order   []int
		running int
		overlap bool
	)
	view := mountTree(t)
	for i := range 50 {
		view.Enqueue(Action{Name: "step", Run: func() error {
			mu.Lock()
			running++
			overlap = overlap || running > 1
			order = append(order, i)
			mu.Unlock()
			time.Sleep(50 * time.Microsecond)
			mu.Lock()
			running--
			mu.Unlock()
			return nil
		}})
	}
	settle(t, view)
	if overlap {
		t.Fatal("two actions ran at once")
	}
	if !slices.IsSorted(order) || len(order) != 50 {
		t.Fatalf("%v", order)
	}
}

func TestAClickQueuesTheAction(t *testing.T) {
	ran := make(chan struct{}, 2)
	view := mountTree(t, idButton("save", "Save").Do(func() error { ran <- struct{}{}; return nil }))
	view.Dispatch(Event{Type: Click, ID: "save"})
	view.Dispatch(Event{Type: Change, ID: "save"})
	view.Dispatch(Event{Type: Click, ID: "save"})
	receive(t, ran)
	receive(t, ran)
}

func TestWithSnapshotsWhereItIsQueued(t *testing.T) {
	title := NewProperty("first")
	release := make(chan struct{})
	saved := make(chan string, 2)
	var uiGoroutine, actionGoroutine string
	view := mountTree(t, idInput("title").BindValue(title), idButton("save", "Save").DoWith(With(title, func(value string) error {
		actionGoroutine = goroutineID()
		<-release
		saved <- value
		return nil
	})))
	uiGoroutine = goroutineID()
	view.Dispatch(Event{Type: Click, ID: "save"})
	view.Dispatch(Event{Type: Change, ID: "title", Value: "second"})
	view.Dispatch(Event{Type: Click, ID: "save"})
	title.Set("third")
	close(release)
	if first, second := receive(t, saved), receive(t, saved); first != "first" || second != "second" {
		t.Fatalf("saved %q then %q", first, second)
	}
	if actionGoroutine == uiGoroutine {
		t.Fatal("the action ran on the UI thread")
	}
}

func goroutineID() string {
	buffer := make([]byte, 32)
	return strings.Fields(string(buffer[:runtime.Stack(buffer, false)]))[1]
}

func TestAPlainActionIsNeverCalledOnTheUIThread(t *testing.T) {
	here := goroutineID()
	where := make(chan string, 1)
	view := mountTree(t)
	view.Enqueue(Action{Run: func() error { where <- goroutineID(); return nil }})
	if receive(t, where) == here {
		t.Fatal("the action ran on the UI thread")
	}
}

func TestCaptureRunsOnTheUIThreadAndTheActionOffIt(t *testing.T) {
	here := goroutineID()
	var captured, ran string
	ref := &goroutineRef{Property: NewProperty("a"), read: func() { captured = goroutineID() }}
	view := mountTree(t)
	done := make(chan struct{})
	view.Enqueue(Action{With: With[string](ref, func(string) error { ran = goroutineID(); close(done); return nil })})
	receive(t, done)
	if captured != here {
		t.Fatal("the value was read off the UI thread")
	}
	if ran == here {
		t.Fatal("the action ran on the UI thread")
	}
}

// goroutineRef notes which goroutine reads it.
type goroutineRef struct {
	*Property[string]
	read func()
}

func (r *goroutineRef) Get() string {
	r.read()
	return r.Property.Get()
}

func TestWithIsGivenWhatWasThereWhenQueued(t *testing.T) {
	title := NewProperty("a")
	view := mountTree(t)
	done := make(chan string, 1)
	view.Enqueue(Action{With: With(title, func(value string) error { done <- value; return nil })})
	title.Set("b")
	if got := receive(t, done); got != "a" {
		t.Fatalf("got %q", got)
	}
}

func TestDoAndDoWithRunInTheOrderTheyWereAdded(t *testing.T) {
	title := NewProperty("a")
	order := make(chan string, 2)
	view := mountTree(t, idButton("save", "Save").
		Do(func() error { order <- "do"; return nil }).
		DoWith(With(title, func(value string) error { order <- value; return nil })))
	view.Dispatch(Event{Type: Click, ID: "save"})
	if first, second := receive(t, order), receive(t, order); first != "do" || second != "a" {
		t.Fatalf("%q then %q", first, second)
	}
}

func TestACompoundElementActs(t *testing.T) {
	tab := NewProperty("a")
	saved := make(chan string, 1)
	view := mountTree(t, idTabs("tabs").Tab("a", "A").Tab("b", "B").BindValue(tab).
		DoWith(With(tab, func(value string) error { saved <- value; return nil })))
	if err := view.SetTabsValue("tabs", "b"); err != nil {
		t.Fatal(err)
	}
	if got := receive(t, saved); got != "b" {
		t.Fatalf("got %q", got)
	}
	if err := NewUI().AddTree(idTabs("empty").Tab("a", "A").Do(nil)); err == nil {
		t.Fatal("a compound element lost the complaint about its action")
	}
}

func TestABoundValueIsWrittenBeforeTheAction(t *testing.T) {
	choice := NewProperty("a")
	saved := make(chan string, 1)
	save := With(choice, func(value string) error { saved <- value; return nil })
	view := mountTree(t, idSelect("pick").Options([]SelectOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}).DoWith(save).BindValue(choice))
	view.Dispatch(Event{Type: Change, ID: "pick", Value: "b"})
	if got := receive(t, saved); got != "b" {
		t.Fatalf("the action saw %q", got)
	}
}

func TestAnElementThatCannotActSaysSo(t *testing.T) {
	view := NewUI()
	if err := view.AddTree(idText("text", "").Do(func() error { return nil })); err == nil {
		t.Fatal("text took an action")
	}
	if err := view.AddTree(idButton("b", "").Do(nil)); err == nil {
		t.Fatal("a nil action was accepted")
	}
	if err := view.AddTree(idButton("c", "").DoWith(Snapshot{})); err == nil {
		t.Fatal("an empty Snapshot was accepted")
	}
	if err := view.AddTree(idText("d", "").DoWith(With(NewProperty(""), func(string) error { return nil }))); err == nil {
		t.Fatal("text took an action")
	}
}

func TestErrorsAreShownByDefault(t *testing.T) {
	view := mountTree(t, idButton("save", "Save").Do(func() error { return errors.New("the disk is full") }))
	view.Dispatch(Event{Type: Click, ID: "save"})
	settle(t, view)
	toasts := view.errorToaster.State()
	if len(toasts) != 1 || toasts[0].Description != "the disk is full" || toasts[0].Title == "" {
		t.Fatalf("%+v", toasts)
	}
}

func TestAHandlerCanTakeOverAnError(t *testing.T) {
	heard := make(chan *ActionError, 2)
	view := mountTree(t, idButton("save", "Save").Do(func() error { return errors.New("no") }))
	view.OnActionError = func(failure *ActionError) bool { heard <- failure; return true }
	view.Dispatch(Event{Type: Click, ID: "save"})
	settle(t, view)
	failure := receive(t, heard)
	if failure.Action != "save" || failure.Err.Error() != "no" || view.errorToaster != nil {
		t.Fatalf("%+v, %v", failure, view.errorToaster)
	}
}

func TestAHandlerThatDeclinesLeavesTheToast(t *testing.T) {
	view := mountTree(t, idButton("save", "Save").Do(func() error { return errors.New("no") }))
	view.OnActionError = func(*ActionError) bool { panic("a bad handler") }
	view.Dispatch(Event{Type: Click, ID: "save"})
	settle(t, view)
	if toasts := view.errorToaster.State(); len(toasts) != 1 {
		t.Fatalf("%+v", toasts)
	}
}

func TestAPanicIsAnError(t *testing.T) {
	view := mountTree(t)
	heard := make(chan *ActionError, 1)
	view.OnActionError = func(failure *ActionError) bool { heard <- failure; return true }
	done := make(chan error, 2)
	view.Enqueue(Action{Name: "bad", Run: func() error { panic("off the end") }, Done: func(err error) { done <- err }})
	view.Enqueue(Action{Name: "good", Run: func() error { return nil }, Done: func(err error) { done <- err }})
	settle(t, view)
	failure := receive(t, heard)
	if failure.Panic != "off the end" || !strings.Contains(failure.Error(), "off the end") {
		t.Fatalf("%+v", failure)
	}
	if err := receive(t, done); err == nil {
		t.Fatal("Done did not hear the panic")
	}
	if err := receive(t, done); err != nil {
		t.Fatalf("the next action failed: %v", err)
	}
}

func TestGoexitDoesNotStopTheQueue(t *testing.T) {
	view := mountTree(t)
	heard := make(chan *ActionError, 1)
	view.OnActionError = func(failure *ActionError) bool { heard <- failure; return true }
	ran := make(chan struct{}, 1)
	view.Enqueue(Action{Name: "gone", Run: func() error { runtime.Goexit(); return nil }})
	view.Enqueue(Action{Name: "next", Run: func() error { ran <- struct{}{}; return nil }})
	receive(t, ran)
	if failure := receive(t, heard); failure.Action != "gone" {
		t.Fatalf("%+v", failure)
	}
}

func TestAStuckActionHoldsTheQueueNotTheUI(t *testing.T) {
	view := mountTree(t, idText("status", ""))
	view.actionStall = time.Millisecond
	heard := make(chan *ActionError, 4)
	view.OnActionError = func(failure *ActionError) bool { heard <- failure; return true }
	release := make(chan struct{})
	var order []string
	var mu sync.Mutex
	note := func(name string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, name)
	}
	view.Enqueue(Action{Name: "stuck", Run: func() error { <-release; note("stuck"); return nil }})
	view.Enqueue(Action{Name: "later", Run: func() error { note("later"); return nil }})

	failure := receive(t, heard)
	if failure.Action != "stuck" || !errors.Is(failure, ErrActionStalled) || !strings.Contains(failure.Error(), "1 later") {
		t.Fatalf("%+v", failure)
	}
	flushed := make(chan bool, 1)
	view.Post(func() { flushed <- true })
	view.Flush() // The UI thread goes on working, and this returns at once.
	receive(t, flushed)
	mu.Lock()
	if len(order) != 0 {
		t.Fatalf("%v overtook the stuck action", order)
	}
	mu.Unlock()

	close(release)
	settle(t, view)
	if !slices.Equal(order, []string{"stuck", "later"}) {
		t.Fatalf("%v", order)
	}
	select {
	case again := <-heard:
		t.Fatalf("reported twice: %+v", again)
	default:
	}
}

func TestAFullQueueRefusesAndSaysSo(t *testing.T) {
	view := mountTree(t)
	heard := make(chan *ActionError, actionLimit)
	view.OnActionError = func(failure *ActionError) bool { heard <- failure; return true }
	release, started := make(chan struct{}), make(chan struct{})
	view.Enqueue(Action{Name: "stuck", Run: func() error { close(started); <-release; return nil }})
	<-started
	ran := 0
	for range actionLimit {
		view.Enqueue(Action{Name: "waits", Run: func() error { ran++; return nil }})
	}
	var refused []error
	for range 3 {
		view.Enqueue(Action{Name: "refused", Run: func() error { t.Error("a refused action ran"); return nil }, Done: func(err error) { refused = append(refused, err) }})
	}
	view.Flush()
	if len(refused) != 3 || !errors.Is(refused[0], ErrActionQueueFull) {
		t.Fatalf("%v", refused)
	}
	if failure := receive(t, heard); !errors.Is(failure, ErrActionQueueFull) {
		t.Fatalf("%+v", failure)
	}
	if len(heard) != 0 {
		t.Fatal("told more than once for one full queue")
	}
	close(release)
	settle(t, view)
	if ran != actionLimit {
		t.Fatalf("%d ran", ran)
	}
}

func TestDoneFollowsWhatTheActionPosted(t *testing.T) {
	status := NewProperty("")
	view := mountTree(t, idText("status", "").BindText(status))
	seen := make(chan string, 1)
	view.Enqueue(Action{Run: func() error { status.Set("saved"); return nil }, Done: func(error) {
		w, _ := view.Lookup("status")
		seen <- w.Text
	}})
	settle(t, view)
	if got := receive(t, seen); got != "saved" {
		t.Fatalf("Done ran before the value reached its control: %q", got)
	}
}

func TestANilRunOnlyMarksAPlace(t *testing.T) {
	view := mountTree(t)
	done := make(chan error, 1)
	view.Enqueue(Action{Done: func(err error) { done <- err }})
	settle(t, view)
	if err := receive(t, done); err != nil {
		t.Fatal(err)
	}
}

func TestAnIdleQueueHoldsNoGoroutine(t *testing.T) {
	view := mountTree(t)
	before := runtime.NumGoroutine()
	for range 20 {
		view.Enqueue(Action{Run: func() error { return nil }})
		settle(t, view)
	}
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Fatalf("%d goroutines became %d", before, after)
	}
}

func TestActionsQueuedBeforeCloseStillRun(t *testing.T) {
	view := NewUI()
	saved := make(chan struct{}, 1)
	view.Enqueue(Action{Run: func() error { saved <- struct{}{}; return nil }})
	view.Close()
	receive(t, saved)
}

func TestActionsOfManyWindowsDoNotMixTheirSnapshots(t *testing.T) {
	var windows sync.WaitGroup
	for window := range 8 {
		windows.Add(1)
		go func() {
			defer windows.Done()
			view := NewUI()
			defer view.Close()
			value := NewProperty(0)
			var got []int
			record := With(value, func(v int) error { got = append(got, v); return nil })
			for i := range 100 {
				value.Set(i)
				view.Enqueue(Action{Name: fmt.Sprint(window), With: record})
			}
			deadline := time.Now().Add(patience)
			for time.Now().Before(deadline) {
				shared := view.shared()
				shared.mu.Lock()
				idle := !shared.working
				shared.mu.Unlock()
				if idle {
					break
				}
				time.Sleep(time.Millisecond)
			}
			if len(got) != 100 || !slices.IsSorted(got) {
				t.Errorf("window %d: %v", window, got)
			}
		}()
	}
	windows.Wait()
}

func TestSettlingWaitsForQueuedActions(t *testing.T) {
	view := mountTree(t, idText("label", ""))
	release := make(chan struct{})
	done := make(chan struct{})
	view.Enqueue(Action{Name: "save", Run: func() error {
		<-release
		close(done)
		return nil
	}})
	if settleKeeps(10 * time.Millisecond) {
		t.Fatal("an action is still running")
	}
	close(release)
	if !settleKeeps(patience) {
		t.Fatal("the action should have finished")
	}
	select {
	case <-done:
	default:
		t.Fatal("settled before the action finished")
	}
}

func TestActionsBusyCoversARunningAction(t *testing.T) {
	view := NewUI()
	defer view.Close()
	if view.ActionsBusy(uihost.Key{}) {
		t.Fatal("busy before anything was queued")
	}
	release := make(chan struct{})
	view.Enqueue(Action{Run: func() error { <-release; return nil }})
	if !view.ActionsBusy(uihost.Key{}) {
		t.Fatal("not busy with an action running")
	}
	close(release)
	for deadline := time.Now().Add(5 * time.Second); view.ActionsBusy(uihost.Key{}); {
		if time.Now().After(deadline) {
			t.Fatal("still busy after the action ended")
		}
		time.Sleep(time.Millisecond)
	}
}
