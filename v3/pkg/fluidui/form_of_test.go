package fluidui

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type formNote struct{ ID, Title, Body string }

func formTitle(n *formNote) *string { return &n.Title }
func formBody(n *formNote) *string  { return &n.Body }

func noteForm(note Ref[formNote], save func(formNote) error) Element {
	return idFormOf("form", note, save,
		idField("title-field", idInput("title").BindValue(FieldOf(note, formTitle))).Label("Title").Required(),
		idTextarea("body").BindValue(FieldOf(note, formBody)),
		idFlexRow("actions", idButton("save", "Save"), idButton("delete", "Delete").Variant(Destructive)))
}

// drain lets queued actions finish and shows what they did.
func drain(t *testing.T, view *UI, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		view.Flush()
		time.Sleep(time.Millisecond)
	}
	view.Flush()
}

// hearFailures takes view's action errors, which arrive off the UI thread.
func hearFailures(view *UI) <-chan *ActionError {
	heard := make(chan *ActionError, 16)
	view.OnActionError = func(failure *ActionError) bool {
		select {
		case heard <- failure:
		default:
		}
		return true
	}
	return heard
}

func TestFormOfSubmitsTheStruct(t *testing.T) {
	note := NewProperty(formNote{ID: "1", Title: "One", Body: "text"})
	saved := make(chan formNote, 2)
	view := mountTree(t, noteForm(note, func(n formNote) error {
		saved <- n
		return nil
	}))
	laidOut(t, view)
	clickWidget(t, view, "save")
	var got formNote
	drain(t, view, func() bool {
		select {
		case got = <-saved:
			return true
		default:
			return false
		}
	})
	if got != (formNote{ID: "1", Title: "One", Body: "text"}) {
		t.Fatalf("%+v", got)
	}
	drain(t, view, func() bool { return !widget(t, view, "save").Disabled })
}

func TestFormOfTakesTheValueWhenSubmitted(t *testing.T) {
	note := NewProperty(formNote{Title: "Before"})
	release, saved := make(chan struct{}), make(chan formNote, 1)
	view := mountTree(t, noteForm(note, func(n formNote) error {
		<-release
		saved <- n
		return nil
	}))
	laidOut(t, view)
	clickWidget(t, view, "save")
	note.Set(formNote{Title: "After"})
	if !widget(t, view, "save").Disabled {
		t.Fatal("the button was not held")
	}
	close(release)
	if got := <-saved; got.Title != "Before" {
		t.Fatalf("%+v", got)
	}
}

func TestFormOfRequiresAField(t *testing.T) {
	note := NewProperty(formNote{})
	calls := 0
	view := mountTree(t, noteForm(note, func(formNote) error { calls++; return nil }))
	laidOut(t, view)
	clickWidget(t, view, "save")
	view.Flush()
	message := widget(t, view, "title-field::error")
	if message.Hidden || !strings.Contains(message.Text, "required") || !widget(t, view, "title").Invalid {
		t.Fatalf("%q", message.Text)
	}
	if view.Focused() != "title" || calls != 0 {
		t.Fatalf("focus %q calls %d", view.Focused(), calls)
	}
	view.TextInput("x")
	view.Flush()
	if !message.Hidden || widget(t, view, "title").Invalid {
		t.Fatalf("typing left %q", message.Text)
	}
	if note.Get().Title != "x" {
		t.Fatalf("%+v", note.Get())
	}
}

func TestFormOfRevalidatesWhenTheValueIsReplaced(t *testing.T) {
	note := NewProperty(formNote{})
	view := mountTree(t, noteForm(note, func(formNote) error { return nil }))
	laidOut(t, view)
	clickWidget(t, view, "save")
	view.Flush()
	message := widget(t, view, "title-field::error")
	if message.Hidden {
		t.Fatal("no message")
	}
	view.Blur()
	note.Set(formNote{Title: "Another record"})
	view.Flush()
	view.Flush()
	if !message.Hidden {
		t.Fatalf("another record kept %q", message.Text)
	}
}

func TestFormOfEnterSubmitsAndOnlyTheLastPrimaryButtonDoes(t *testing.T) {
	note := NewProperty(formNote{Title: "One"})
	saved := make(chan formNote, 4)
	view := mountTree(t, noteForm(note, func(n formNote) error {
		saved <- n
		return nil
	}))
	laidOut(t, view)
	clickWidget(t, view, "delete")
	select {
	case <-saved:
		t.Fatal("a destructive button submitted")
	case <-time.After(10 * time.Millisecond):
	}
	if err := view.Focus("title"); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if got := <-saved; got.Title != "One" {
		t.Fatalf("%+v", got)
	}
}

func TestFormOfShowsAFieldError(t *testing.T) {
	note := NewProperty(formNote{Title: "Taken"})
	view := mountTree(t, noteForm(note, func(formNote) error {
		return &FieldError{Field: "title-field", Message: "That title is taken."}
	}))
	var failed *ActionError
	view.OnActionError = func(failure *ActionError) bool { failed = failure; return true }
	laidOut(t, view)
	clickWidget(t, view, "save")
	message := widget(t, view, "title-field::error")
	drain(t, view, func() bool { return !message.Hidden })
	if message.Text != "That title is taken." || view.Focused() != "title" || failed != nil {
		t.Fatalf("%q focus %q failed %v", message.Text, view.Focused(), failed)
	}
	drain(t, view, func() bool { return !widget(t, view, "save").Disabled })
	view.TextInput("!")
	if !message.Hidden {
		t.Fatal("editing kept the message")
	}
}

func TestFormOfReportsAnErrorAsAFailedAction(t *testing.T) {
	note := NewProperty(formNote{Title: "One"})
	wrong := errors.New("disk full")
	view := mountTree(t, noteForm(note, func(formNote) error { return wrong }))
	failed := make(chan *ActionError, 1)
	view.OnActionError = func(failure *ActionError) bool { failed <- failure; return true }
	laidOut(t, view)
	clickWidget(t, view, "save")
	failure := <-failed
	if !errors.Is(failure, wrong) || failure.Action != "form" {
		t.Fatalf("%v", failure)
	}
	drain(t, view, func() bool { return !widget(t, view, "save").Disabled })
}

func TestFormOfGivesItsFormsToInto(t *testing.T) {
	var forms *Forms
	note := NewProperty(formNote{Title: "One"})
	view := mountTree(t, noteForm(note, func(formNote) error { return nil }).Into(&forms))
	laidOut(t, view)
	forms.SetFieldMessage("title", "From elsewhere")
	if message := widget(t, view, "title-field::error"); message.Text != "From elsewhere" {
		t.Fatal(message.Text)
	}
}

func TestNavHistory(t *testing.T) {
	nav := NewNav("a")
	var heard []string
	cancel := nav.Watch(func(place string) { heard = append(heard, place) })
	if nav.CanBack() || nav.CanForward() {
		t.Fatal("history at the start")
	}
	nav.Set("a")
	nav.Set("b")
	nav.Set("c")
	nav.Back()
	if nav.Get() != "b" || !nav.CanBack() || !nav.CanForward() {
		t.Fatal(nav.Get())
	}
	nav.Back()
	nav.Back()
	if nav.Get() != "a" {
		t.Fatal(nav.Get())
	}
	nav.Forward()
	nav.Set("d")
	if nav.CanForward() {
		t.Fatal("a new place kept what was ahead")
	}
	nav.Forward()
	nav.Back()
	if nav.Get() != "b" {
		t.Fatal(nav.Get())
	}
	cancel()
	nav.Set("e")
	if got := strings.Join(heard, ""); got != "bcbabdb" {
		t.Fatal(got)
	}
}

func TestPagesKeepTheirStateAndFocus(t *testing.T) {
	nav := NewNav("one")
	view := mountTree(t, idPages("p", nav).
		Page("one", idInput("name"), idScrollArea("area", idFlexColumn("tall").Height(Px(2000))).Size(200, 100)).
		Page("two", idButton("press", "Press")))
	laidOut(t, view)
	if !view.Visible("name") || view.Visible("press") {
		t.Fatal("the wrong page shows")
	}
	if err := view.Focus("name"); err != nil {
		t.Fatal(err)
	}
	view.TextInput("typed")
	if err := view.ScrollTo("area", 0, 500); err != nil {
		t.Fatal(err)
	}
	name := widget(t, view, "name")
	nav.Set("two")
	view.Flush()
	if view.Visible("name") || !view.Visible("press") {
		t.Fatal("the page did not change")
	}
	if view.Focused() != "" {
		t.Fatalf("focus stayed on a hidden page: %q", view.Focused())
	}
	if len(view.Inspect()) == 0 || widget(t, view, "name") != name {
		t.Fatal("the hidden page was unmounted")
	}
	nav.Back()
	view.Flush()
	if !view.Visible("name") || name.Text != "typed" || widget(t, view, "area").ScrollY != 500 {
		t.Fatalf("%q at %v", name.Text, widget(t, view, "area").ScrollY)
	}
	if view.Focused() != "name" {
		t.Fatalf("focus %q", view.Focused())
	}
}

func TestPagesFollowAnyRef(t *testing.T) {
	page := NewProperty("")
	view := mountTree(t, idPages("p", page).Page("a", idText("in-a", "A")).Page("b", idText("in-b", "B")))
	failed := hearFailures(view)
	if !view.Visible("in-a") {
		t.Fatal("an empty value shows the first page")
	}
	page.Set("nowhere")
	drain(t, view, func() bool { return len(failed) > 0 })
	if !view.Visible("in-a") {
		t.Fatal("a value naming no page changed the page shown")
	}
	page.Set("b")
	view.Flush()
	if !view.Visible("in-b") {
		t.Fatal("no change")
	}
}

func TestAListInAPage(t *testing.T) {
	nav := NewNav("other")
	notes := NewProperty(someNotes(100))
	view := listView(t, idPages("p", nav).Page("other", idText("t", "x")).Page("notes", idList("l", notes, noteRow).Key(noteKey).Element))
	notes.Set(someNotes(50))
	layoutTwice(t, view)
	nav.Set("notes")
	layoutTwice(t, view)
	if titles := shownTitles(view, "l"); len(titles) == 0 || titles[0] != "Note 0" {
		t.Fatalf("%v", titles)
	}
}

// A form written as the tutorials write it names nothing: its button is found by
// where it is, once the form is added, and pressing it still submits.
func TestFormOfSubmitsFromAnUnnamedButton(t *testing.T) {
	note := NewProperty(formNote{ID: "1", Title: "One"})
	saved := make(chan formNote, 2)
	view := mountTree(t, FlexRow(FormOf(note, func(n formNote) error {
		saved <- n
		return nil
	},
		Field(Input().BindValue(FieldOf(note, formTitle))).Label("Title").Required(),
		FlexRow(Button("Save"), Button("Delete").Variant(Destructive)))))
	laidOut(t, view)
	var save string
	for id, w := range view.byID {
		if w.Kind == ButtonKind && w.Text == "Save" {
			save = id
		}
	}
	if save == "" {
		t.Fatal("no Save button")
	}
	clickWidget(t, view, save)
	drain(t, view, func() bool {
		select {
		case <-saved:
			return true
		default:
			return false
		}
	})
}

// An unnamed required field still stops the form and says why.
func TestFormOfChecksAnUnnamedField(t *testing.T) {
	note := NewProperty(formNote{ID: "1"})
	saved := 0
	view := mountTree(t, FormOf(note, func(formNote) error { saved++; return nil },
		Field(Input().BindValue(FieldOf(note, formTitle))).Label("Title").Required(),
		Button("Save")))
	laidOut(t, view)
	var save, title string
	for id, w := range view.byID {
		switch {
		case w.Kind == ButtonKind && w.Text == "Save":
			save = id
		case w.Kind == InputKind:
			title = id
		}
	}
	clickWidget(t, view, save)
	view.Flush()
	if saved != 0 || !widget(t, view, title).Invalid {
		t.Fatalf("saved %d times, invalid %v", saved, widget(t, view, title).Invalid)
	}
	if label := widget(t, view, title[:strings.LastIndex(title, "::body/")]+"::error"); label.Hidden || label.Text == "" {
		t.Fatalf("no message: %+v", label.Text)
	}
}
