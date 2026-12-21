package fluidui

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func mountTree(t *testing.T, elements ...Element) *UI {
	t.Helper()
	view := NewUI()
	if err := view.AddTree(elements...); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.Close)
	return view
}

func widget(t *testing.T, view *UI, id string) *Widget {
	t.Helper()
	w, ok := view.Lookup(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	return w
}

func TestAValueReachesItsControlAndComesBack(t *testing.T) {
	title := NewProperty("first")
	view := mountTree(t, idInput("title").BindValue(title))
	input := widget(t, view, "title")
	if input.Text != "first" {
		t.Fatalf("the first value did not show: %q", input.Text)
	}
	title.Set("second")
	if input.Text != "first" {
		t.Fatal("a Set reached a widget off the UI thread")
	}
	if !view.Flush() || input.Text != "second" {
		t.Fatalf("after a flush: %q", input.Text)
	}
	view.Dispatch(Event{Type: Change, ID: "title", Value: "typed"})
	if title.Get() != "typed" {
		t.Fatalf("the control did not write back: %q", title.Get())
	}
}

func TestEveryTargetReachesItsControl(t *testing.T) {
	value, picked, tab := NewProperty("a"), NewProperty("two"), NewProperty("b")
	checked, on, shown := NewProperty(false), NewProperty(true), NewProperty(true)
	number, progress := NewProperty(10.0), NewProperty(0.25)
	text, items := NewProperty("hello"), NewProperty([]string{"x", "y"})
	view := mountTree(t,
		idInput("input").BindValue(value),
		idSelect("select").BindItems(items).BindEnabled(on),
		idNewRadioGroup("radio", RadioGroupProps{Options: []Choice{{Value: "one", Text: "One"}, {Value: "two", Text: "Two"}}}).BindValue(picked),
		idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}}).BindValue(tab),
		idCheckbox("check").BindChecked(checked),
		idSlider("slider").BindNumber(number),
		idNewProgress("progress", 0).BindNumber(progress),
		idText("text", "").BindText(text).BindVisible(shown),
		idButton("button", "Go").BindText(text),
	)
	view.Flush()
	if got := widget(t, view, "radio::two"); !got.Checked {
		t.Fatal("the radio group did not pick its value")
	}
	if got := widget(t, view, "tabs").Tabs.Value; got != "b" {
		t.Fatalf("tabs show %q", got)
	}
	if got := widget(t, view, "select"); got.Choice != "x" || len(got.Options) != 2 {
		t.Fatalf("select %q %+v", got.Choice, got.Options)
	}
	if widget(t, view, "slider").Value != 10 || widget(t, view, "progress").Value != .25 || widget(t, view, "text").Text != "hello" || widget(t, view, "button").Text != "hello" {
		t.Fatal("a one-way value did not show")
	}

	number.Set(1000)
	progress.Set(2)
	on.Set(false)
	shown.Set(false)
	items.Set([]string{"y"})
	view.Flush()
	if widget(t, view, "slider").Value != 100 || widget(t, view, "progress").Value != 1 {
		t.Fatal("a number was not kept in range")
	}
	if !widget(t, view, "select").Disabled || !widget(t, view, "text").Hidden {
		t.Fatal("enabled or visible did not apply")
	}
	if got := widget(t, view, "select").Choice; got != "y" {
		t.Fatalf("a select kept a choice it no longer offers: %q", got)
	}

	view.Dispatch(Event{Type: Change, ID: "check", Value: true})
	view.Dispatch(Event{Type: Change, ID: "slider", Value: 7.0})
	if !checked.Get() || number.Get() != 7 {
		t.Fatalf("checked %v, number %v", checked.Get(), number.Get())
	}
	widget(t, view, "radio::one").Checked, widget(t, view, "radio::two").Checked = true, false
	view.Dispatch(Event{Type: Change, ID: "radio::one", Group: "radio", Value: "one"})
	if picked.Get() != "one" {
		t.Fatalf("radio wrote %q", picked.Get())
	}
	if err := view.SetTabsValue("tabs", "a"); err != nil {
		t.Fatal(err)
	}
	if tab.Get() != "a" {
		t.Fatalf("tabs wrote %q", tab.Get())
	}
}

func TestOpenIsTwoWay(t *testing.T) {
	open := NewProperty(false)
	view := mountTree(t, idDialog("dialog").Title("Hello").BindOpen(open))
	view.Viewport = Rect{W: 800, H: 600}
	open.Set(true)
	view.Flush()
	if !widget(t, view, "dialog").Open {
		t.Fatal("the dialog did not open")
	}
	if err := view.CloseOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if open.Get() {
		t.Fatal("closing did not reach the property")
	}
}

func TestAnElementThatCannotBindSaysSo(t *testing.T) {
	view := NewUI()
	err := view.AddTree(idText("text", "").BindChecked(NewProperty(false)))
	if err == nil || !strings.Contains(err.Error(), "cannot bind checked") {
		t.Fatalf("got %v", err)
	}
	if _, ok := view.Lookup("text"); ok {
		t.Fatal("a tree that cannot bind was registered")
	}
	if err := view.AddTree(idInput("input").BindValue(nil)); err == nil {
		t.Fatal("a nil Ref was accepted")
	}
}

func TestAFocusedFieldKeepsWhatIsBeingTyped(t *testing.T) {
	title := NewProperty("a")
	view := mountTree(t, idInput("title").BindValue(title))
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	title.Set("from Go")
	view.Flush()
	if got := widget(t, view, "title").Text; got != "a" {
		t.Fatalf("a focused field was replaced: %q", got)
	}
	view.Blur()
	if got := widget(t, view, "title").Text; got != "from Go" {
		t.Fatalf("the value did not land on blur: %q", got)
	}
}

// loudRef notifies on every Set, even of an equal value, as a careless Ref might.
type loudRef struct {
	*Property[bool]
	sets     atomic.Int32
	watchers []func(bool)
}

func (r *loudRef) Set(value bool) {
	r.sets.Add(1)
	r.Property.Set(value)
	for _, watch := range r.watchers {
		watch(value)
	}
}

func (r *loudRef) Watch(fn func(bool)) func() {
	r.watchers = append(r.watchers, fn)
	return func() {}
}

func TestSettingAControlDoesNotEcho(t *testing.T) {
	ref := &loudRef{Property: NewProperty(false)}
	var plain Ref[bool] = struct{ Ref[bool] }{ref}
	view := mountTree(t, idDialog("dialog").Title("Hello").BindOpen(plain))
	view.Viewport = Rect{W: 800, H: 600}
	view.Flush()
	ref.Set(true)
	for range 4 {
		view.Flush()
	}
	if got := ref.sets.Load(); got != 1 {
		t.Fatalf("the control wrote back: %d sets", got)
	}
}

func TestABindingEndsWithItsWidget(t *testing.T) {
	removal := []struct {
		name   string
		remove func(*UI) error
	}{
		{"RemoveTree", func(view *UI) error { return view.RemoveTree("box") }},
		{"Remove", func(view *UI) error { return view.Remove("box") }},
		{"Replace", func(view *UI) error { return view.Replace("box", &Widget{ID: "box", Kind: FlexKind}) }},
	}
	for _, test := range removal {
		t.Run(test.name, func(t *testing.T) {
			title := NewProperty("a")
			view := mountTree(t, idFlexColumn("box", idInput("title").BindValue(title)))
			if err := test.remove(view); err != nil {
				t.Fatal(err)
			}
			if len(title.watchers) != 0 || len(view.bound) != 0 {
				t.Fatalf("%d watchers, %d bound", len(title.watchers), len(view.bound))
			}
			title.Set("b")
			if view.Flush() {
				t.Fatal("a removed binding still posted work")
			}
		})
	}
}

func TestAPendingChangeDiesWithItsWidget(t *testing.T) {
	title := NewProperty("a")
	view := mountTree(t, idInput("title").BindValue(title))
	input := widget(t, view, "title")
	title.Set("b")
	if err := view.RemoveTree("title"); err != nil {
		t.Fatal(err)
	}
	view.Flush()
	if input.Text != "a" {
		t.Fatalf("a removed widget changed: %q", input.Text)
	}
}

func TestReplacingAWidgetDoesNotBindTheNewOne(t *testing.T) {
	first, second := NewProperty("a"), NewProperty("b")
	view := mountTree(t, idInput("title").BindValue(first))
	replacement := idInput("title").BindValue(second)
	if err := view.Replace("title", replacement.Widget); err != nil {
		t.Fatal(err)
	}
	view.Flush()
	if got := widget(t, view, "title").Text; got != "b" {
		t.Fatalf("the new definition's binding did not start: %q", got)
	}
	if len(first.watchers) != 0 || len(second.watchers) != 1 {
		t.Fatalf("%d and %d watchers", len(first.watchers), len(second.watchers))
	}
}

func TestABindingFollowsAControlItRebuilds(t *testing.T) {
	items := NewProperty([]string{"a"})
	view := mountTree(t, idFlexColumn("list"))
	builds := 0
	unbind, err := Bind(view, "list", items, Target[[]string]{Name: "items", Apply: func(view *UI, w *Widget, value []string) error {
		builds++
		return view.Replace(w.ID, &Widget{ID: w.ID, Kind: FlexKind})
	}})
	if err != nil {
		t.Fatal(err)
	}
	items.Set([]string{"b"})
	view.Flush()
	items.Set([]string{"c"})
	view.Flush()
	if builds != 3 {
		t.Fatalf("%d builds", builds)
	}
	unbind()
	unbind()
	if len(items.watchers) != 0 {
		t.Fatalf("%d watchers after unbinding", len(items.watchers))
	}
}

func TestClosingEndsEveryBinding(t *testing.T) {
	title := NewProperty("a")
	view := NewUI()
	if err := view.AddTree(idInput("title").BindValue(title)); err != nil {
		t.Fatal(err)
	}
	view.Close()
	if len(title.watchers) != 0 {
		t.Fatalf("%d watchers", len(title.watchers))
	}
	if view.Post(func() {}) {
		t.Fatal("a closed UI took work")
	}
}

func TestACompoundElementBinds(t *testing.T) {
	open := NewProperty(false)
	view := mountTree(t, idSheet("sheet").BindOpen(open))
	view.Viewport = Rect{W: 800, H: 600}
	open.Set(true)
	view.Flush()
	if !widget(t, view, "sheet").Open {
		t.Fatal("a shell lost its binding when built")
	}
}

func TestWidgetsAddedDirectlyBindToo(t *testing.T) {
	title := NewProperty("a")
	element := idInput("title").BindValue(title)
	view := NewUI()
	if err := view.AddWidgets(element.Widget); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.Close)
	if got := widget(t, view, "title").Text; got != "a" {
		t.Fatalf("got %q", got)
	}
	single := idInput("single").BindValue(title)
	if err := view.Add(single.Widget); err != nil {
		t.Fatal(err)
	}
	title.Set("b")
	view.Flush()
	if widget(t, view, "title").Text != "b" || widget(t, view, "single").Text != "b" {
		t.Fatal("a directly added widget did not follow")
	}
}

func TestPostWakesTheHostAndRunsInOrder(t *testing.T) {
	view := NewUI()
	wakes := 0
	view.SetWake(func() { wakes++ })
	var order []int
	view.Post(func() { order = append(order, 1) })
	view.Post(func() {
		order = append(order, 2)
		view.Post(func() { order = append(order, 3) })
	})
	view.Flush()
	if !slices.Equal(order, []int{1, 2}) || wakes != 3 {
		t.Fatalf("%v, %d wakes", order, wakes)
	}
	view.Flush()
	if !slices.Equal(order, []int{1, 2, 3}) {
		t.Fatalf("%v", order)
	}
	if view.Post(nil) {
		t.Fatal("nil was posted")
	}
}

// The control must end on the last value however Sets from other goroutines
// interleave with its frames, and no widget may be touched off the UI thread.
func TestWritesFromAnyGoroutineReachTheUIThread(t *testing.T) {
	title := NewProperty("start")
	view := mountTree(t, idInput("title").BindValue(title), idText("copy", "").BindText(title))
	var writers sync.WaitGroup
	for writer := range 8 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for i := range 200 {
				title.Set(fmt.Sprint(writer, "-", i))
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		writers.Wait()
		close(done)
	}()
	input := widget(t, view, "title")
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
			view.Flush()
			_ = input.Text
			time.Sleep(50 * time.Microsecond)
		}
	}
	title.Set("last")
	for view.Flush() {
	}
	if input.Text != "last" || widget(t, view, "copy").Text != "last" {
		t.Fatalf("%q %q", input.Text, widget(t, view, "copy").Text)
	}
}

func TestUnbindingWhileAnotherGoroutineSets(t *testing.T) {
	title := NewProperty("a")
	view := mountTree(t)
	stop := make(chan struct{})
	var writer sync.WaitGroup
	writer.Add(1)
	go func() {
		defer writer.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
				title.Set(fmt.Sprint(i))
			}
		}
	}()
	for i := range 200 {
		if err := view.AddTree(idInput("title").BindValue(title)); err != nil {
			t.Fatal(i, err)
		}
		view.Flush()
		if err := view.RemoveTree("title"); err != nil {
			t.Fatal(err)
		}
		view.Flush()
	}
	close(stop)
	writer.Wait()
	if len(title.watchers) != 0 {
		t.Fatalf("%d watchers leaked", len(title.watchers))
	}
}
