package fluidui

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testNote struct {
	ID, Title, Body string
	Tags            []string
}

func noteTitle(n *testNote) *string { return &n.Title }
func noteBody(n *testNote) *string  { return &n.Body }

func TestComputedFollowsItsSource(t *testing.T) {
	count := NewProperty(2)
	double := Computed[int, int](count, func(n int) int { return n * 2 })
	if double.Get() != 4 {
		t.Fatal(double.Get())
	}
	count.Set(3)
	if double.Get() != 6 {
		t.Fatal("unwatched, it did not recompute")
	}
	var heard []int
	cancel := double.Watch(func(n int) { heard = append(heard, n) })
	count.Set(4)
	cancel()
	cancel()
	count.Set(5)
	if len(heard) != 1 || heard[0] != 8 {
		t.Fatal(heard)
	}
	if double.Get() != 10 {
		t.Fatal("after cancelling it did not recompute")
	}
	double.Set(99)
	if count.Get() != 5 {
		t.Fatal("a computed value wrote back")
	}
}

func TestComputedCostsNothingUntilWatched(t *testing.T) {
	source := NewProperty(1)
	derived := Computed[int, int](source, func(n int) int { return n })
	if len(source.watchers) != 0 {
		t.Fatal("watched its source with nobody watching it")
	}
	cancel := derived.Watch(func(int) {})
	second := derived.Watch(func(int) {})
	if len(source.watchers) != 1 {
		t.Fatal("two watchers watched the source twice")
	}
	cancel()
	second()
	if len(source.watchers) != 0 {
		t.Fatal("a cancelled Computed still watched its source")
	}
}

func TestComputed2WatchesBothAndHoldsEquality(t *testing.T) {
	a, b := NewProperty(1), NewProperty(2)
	computes := 0
	sum := Computed2[int, int, int](a, b, func(x, y int) int { computes++; return x + y })
	var heard []int
	sum.Watch(func(n int) { heard = append(heard, n) })
	a.Set(2)
	b.Set(3)
	a.Set(3)
	b.Set(2) // 3+3=6, then 3+2=5
	if strings.Join(intStrings(heard), ",") != "4,5,6,5" {
		t.Fatal(heard)
	}
	before := computes
	if sum.Get() != 5 || computes != before {
		t.Fatal("a watched value computed again on Get")
	}
	a.Set(4)
	b.Set(1) // 4+2=6, then 4+1=5
	if len(heard) != 6 {
		t.Fatal(heard)
	}
	same := Computed2[int, int, int](a, b, func(x, y int) int { return 1 })
	var heardSame int
	same.Watch(func(int) { heardSame++ })
	a.Set(9)
	if heardSame != 0 {
		t.Fatal("an equal result notified")
	}
}

func intStrings(numbers []int) []string {
	text := make([]string, len(numbers))
	for i, n := range numbers {
		text[i] = string(rune('0' + n))
	}
	return text
}

func TestComputedReachesAControl(t *testing.T) {
	notes := NewProperty([]string{"a"})
	label := Computed[[]string, string](notes, func(n []string) string { return strings.Join(n, "+") })
	view := mountTree(t, idText("t", "").BindText(label))
	if widget(t, view, "t").Text != "a" {
		t.Fatal(widget(t, view, "t").Text)
	}
	notes.Set([]string{"a", "b"})
	view.Flush()
	if widget(t, view, "t").Text != "a+b" {
		t.Fatal(widget(t, view, "t").Text)
	}
}

func TestComputedConcurrentChangesEndOnTheLatest(t *testing.T) {
	a, b := NewProperty(0), NewProperty(0)
	sum := Computed2[int, int, int](a, b, func(x, y int) int { return x + y })
	sum.Watch(func(int) {})
	var group sync.WaitGroup
	for i := range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			for n := 1; n <= 500; n++ {
				if i == 0 {
					a.Set(n)
				} else {
					b.Set(n)
				}
			}
		}()
	}
	group.Wait()
	if sum.Get() != 1000 {
		t.Fatal(sum.Get())
	}
}

func TestFieldOfEditsAStruct(t *testing.T) {
	note := NewProperty(testNote{ID: "1", Title: "One", Body: "body"})
	title := FieldOf[testNote, string](note, noteTitle)
	if title.Get() != "One" {
		t.Fatal(title.Get())
	}
	view := mountTree(t, idInput("title").BindValue(title), idText("shown", "").BindText(FieldOf[testNote, string](note, noteBody)))
	laidOut(t, view)
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	view.TextInput("!")
	if got := note.Get(); got.Title != "!One" || got.Body != "body" || got.ID != "1" {
		t.Fatalf("%+v", got)
	}
	note.Set(testNote{Title: "Two", Body: "other"})
	view.Flush()
	if widget(t, view, "shown").Text != "other" {
		t.Fatal(widget(t, view, "shown").Text)
	}
	if widget(t, view, "title").Text != "!One" {
		t.Fatal("a focused field lost what was typed")
	}
	view.Blur()
	view.Flush()
	if widget(t, view, "title").Text != "Two" {
		t.Fatal(widget(t, view, "title").Text)
	}
}

func TestFieldOfHearsOnlyItsField(t *testing.T) {
	note := NewProperty(testNote{Title: "One", Body: "body"})
	var heard []string
	cancel := FieldOf[testNote, string](note, noteTitle).Watch(func(v string) { heard = append(heard, v) })
	FieldOf[testNote, string](note, noteBody).Set("changed")
	note.Set(testNote{Title: "Two", Body: "changed"})
	cancel()
	note.Set(testNote{Title: "Three"})
	if len(heard) != 1 || heard[0] != "Two" {
		t.Fatal(heard)
	}
}

func TestFieldOfSetsDoNotUndoEachOther(t *testing.T) {
	note := NewProperty(testNote{})
	title, body := FieldOf[testNote, string](note, noteTitle), FieldOf[testNote, string](note, noteBody)
	var group sync.WaitGroup
	for i := range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			for n := range 2000 {
				if i == 0 {
					title.Set(string(rune('a' + n%26)))
				} else {
					body.Set(string(rune('a' + n%26)))
				}
			}
		}()
	}
	group.Wait()
	got := note.Get()
	if got.Title != string(rune('a'+1999%26)) || got.Body != got.Title {
		t.Fatalf("a set was undone: %+v", got)
	}
}

func TestFieldOfNestsAndCopiesSlices(t *testing.T) {
	type holder struct{ Note testNote }
	root := NewProperty(holder{Note: testNote{Tags: []string{"x"}}})
	tags := FieldOf[testNote, []string](FieldOf[holder, testNote](root, func(h *holder) *testNote { return &h.Note }),
		func(n *testNote) *[]string { return &n.Tags })
	got := tags.Get()
	got[0] = "changed"
	if tags.Get()[0] != "x" {
		t.Fatal("Get shared the slice")
	}
	mine := []string{"y"}
	tags.Set(mine)
	mine[0] = "changed"
	if root.Get().Note.Tags[0] != "y" {
		t.Fatal("Set kept the caller's slice")
	}
}

func TestFieldOfOnARefWithoutUpdate(t *testing.T) {
	note := NewProperty(testNote{Title: "a"})
	plain := Mapped[testNote, testNote](note, func(n testNote) testNote { return n }, func(n testNote) testNote { return n })
	FieldOf[testNote, string](plain, noteBody).Set("b")
	if got := note.Get(); got.Title != "a" || got.Body != "b" {
		t.Fatalf("%+v", got)
	}
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for ", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestKeepSavesTheLatestOffTheUIThread(t *testing.T) {
	value := NewProperty(0)
	release := make(chan struct{})
	entered := make(chan struct{}, 16)
	var saved []int
	var mu sync.Mutex
	Keep[int](value, func(n int) error {
		entered <- struct{}{}
		<-release
		mu.Lock()
		saved = append(saved, n)
		mu.Unlock()
		return nil
	})
	value.Set(1) // Set must not wait for the save
	<-entered
	for n := 2; n <= 50; n++ {
		value.Set(n)
	}
	close(release)
	if !settleKeeps(5 * time.Second) {
		t.Fatal("did not settle")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(saved) != 2 || saved[0] != 1 || saved[1] != 50 {
		t.Fatalf("saved %v; want the first and the latest", saved)
	}
}

func TestKeepReportsThroughTheActionPath(t *testing.T) {
	value := NewProperty(0)
	view := NewUI()
	view.noteUsed()
	view.shared()
	defer view.Close()
	failures := make(chan *ActionError, 4)
	view.OnActionError = func(failure *ActionError) bool {
		failures <- failure
		return true
	}
	wrong := errors.New("disk full")
	Keep[int](value, func(n int) error {
		if n == 2 {
			panic("worse")
		}
		return wrong
	})
	value.Set(1)
	var failure *ActionError
	for failure == nil {
		view.Flush()
		select {
		case failure = <-failures:
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if failure.Action != "keep" || !errors.Is(failure, wrong) {
		t.Fatalf("%v", failure)
	}
	value.Set(2)
	failure = nil
	for failure == nil {
		view.Flush()
		select {
		case failure = <-failures:
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if failure.Panic != "worse" {
		t.Fatalf("%v", failure)
	}
}

func TestKeepReportsInAWindowShowingTheValue(t *testing.T) {
	for name, showing := range map[string]func(*Property[string]) Element{
		"the value itself": func(value *Property[string]) Element { return idInput("field").BindValue(value) },
		"a mapping of it": func(value *Property[string]) Element {
			return idInput("field").BindValue(Mapped[string, string](value, strings.ToUpper, strings.ToLower))
		},
		"a computation from it": func(value *Property[string]) Element {
			return idText("field", "").BindText(Computed[string, string](value, strings.ToUpper))
		},
	} {
		t.Run(name, func(t *testing.T) {
			value := NewProperty("")
			owner, other := mountTree(t, showing(value)), mountTree(t, idText("other", "x"))
			defer owner.Close()
			defer other.Close()
			failures := make(chan string, 2)
			listen := func(view *UI, name string) {
				view.OnActionError = func(*ActionError) bool {
					failures <- name
					return true
				}
			}
			listen(owner, "owner")
			listen(other, "other")
			other.noteUsed()
			Keep[string](value, func(string) error { return errors.New("no") })
			value.Set("changed")
			var heard string
			waitFor(t, "the failure", func() bool {
				owner.Flush()
				other.Flush()
				select {
				case heard = <-failures:
					return true
				default:
					return false
				}
			})
			if heard != "owner" {
				t.Fatal("reported in the window that was used last, not the one showing the value")
			}
		})
	}
}

func TestKeepPrefersTheWindowLastUsedOfThoseShowingTheValue(t *testing.T) {
	value := NewProperty("")
	first, second := mountTree(t, idInput("field").BindValue(value)), mountTree(t, idInput("field").BindValue(value))
	defer first.Close()
	defer second.Close()
	second.noteUsed()
	if got := reportingUI(windowsShowing[string](value)); got != second {
		t.Fatal("two windows show it, and the one last used should hear")
	}
	first.noteUsed()
	if got := reportingUI(windowsShowing[string](value)); got != first {
		t.Fatal("two windows show it, and the one last used should hear")
	}
	first.Close()
	if got := reportingUI(windowsShowing[string](value)); got != second {
		t.Fatal("a closed window cannot hear")
	}
}

func TestKeepToastsWhenNoHandlerTakesIt(t *testing.T) {
	value := NewProperty(0)
	view := mountTree(t, idText("t", "x"))
	view.noteUsed()
	defer view.Close()
	Keep[int](value, func(int) error { return errors.New("no") })
	value.Set(1)
	waitFor(t, "a toast", func() bool {
		view.Flush()
		return view.errorToaster != nil
	})
}

func TestKeepAFailureReplacedByANewerSaveIsNotReported(t *testing.T) {
	value := NewProperty(0)
	view := NewUI()
	view.noteUsed()
	defer view.Close()
	var reported atomic.Int32
	view.OnActionError = func(*ActionError) bool { reported.Add(1); return true }
	entered, release := make(chan struct{}, 1), make(chan struct{})
	Keep[int](value, func(n int) error {
		if n == 1 {
			entered <- struct{}{}
			<-release
			return errors.New("old")
		}
		return nil
	})
	value.Set(1)
	<-entered
	value.Set(2)
	close(release)
	if !settleKeeps(5 * time.Second) {
		t.Fatal("did not settle")
	}
	view.Flush()
	time.Sleep(10 * time.Millisecond)
	if reported.Load() != 0 {
		t.Fatal("a replaced failure was reported")
	}
}
