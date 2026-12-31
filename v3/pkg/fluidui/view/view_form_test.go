package view

import (
	"context"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A note form: the one action and its two fields are all the Go a form needs.
const noteForm = `{"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "t.fire"}, "children": [
  {"id": "title", "type": "input", "props": {"label": "Title", "required": true, "minlength": 3},
   "bindings": {"value": {"source": "t.title", "mode": "twoWay"}, "error": {"source": "t.titleError", "mode": "oneWay"}}},
  {"id": "body", "type": "textarea", "props": {"label": "Body"}, "bindings": {"value": {"source": "t.body", "mode": "twoWay"}}},
  {"id": "cancel", "type": "button", "props": {"label": "Cancel", "variant": "outline"}},
  {"id": "save", "type": "button", "props": {"label": "Save"}}
]}`

type noteModel struct{ title, body, titleError *fluidui.Property[string] }

func mountNote(t *testing.T) (*harness, noteModel) {
	t.Helper()
	model := noteModel{fluidui.NewProperty(""), fluidui.NewProperty(""), fluidui.NewProperty("")}
	bindings := NewBindings()
	Bind(bindings, "t.title", model.title)
	Bind(bindings, "t.body", model.body)
	Bind(bindings, "t.titleError", model.titleError)
	return mountNodes(t, bindings, noteForm), model
}

func (h *harness) typeInto(node, text string) {
	h.t.Helper()
	if err := h.input.Type(context.Background(), h.view.control(node).ID, text); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) key(key string) {
	h.t.Helper()
	if err := h.input.Driver.Input(context.Background(), automation.InputEvent{Type: "key", Key: key}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) typed(text string) {
	h.t.Helper()
	if err := h.input.Driver.Input(context.Background(), automation.InputEvent{Type: "text", Text: text}); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) fieldError(node string) string {
	h.t.Helper()
	label := h.widget(viewdoc.WidgetID(node) + "::error")
	if label.Hidden {
		return ""
	}
	return label.Text
}

// waitForButton settles until the save button is in the state wanted, because an
// action finishes on another goroutine.
func (h *harness) waitForButton(id string, disabled bool) {
	h.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		h.settle()
		if !h.native.UI.Enabled(id) == disabled {
			return
		}
		time.Sleep(time.Millisecond)
	}
	h.t.Fatalf("%s disabled never became %v", id, disabled)
}

func TestEnterSubmitsAndATextareaDoesNot(t *testing.T) {
	h, model := mountNote(t)
	h.typeInto("title", "Shopping")
	h.typeInto("body", "Milk")
	h.key("enter")
	h.expectQuiet()
	if got := model.body.Get(); got != "Milk\n" {
		t.Fatalf("Enter in a textarea gave %q", got)
	}
	h.press(h.view.control("title").ID)
	h.key("enter")
	h.expectFired("t.fire")
}

func TestClickingTheSubmitButtonSubmits(t *testing.T) {
	h, _ := mountNote(t)
	h.typeInto("title", "Shopping")
	h.press(viewdoc.WidgetID("cancel"))
	h.expectQuiet()
	h.press(viewdoc.WidgetID("save"))
	h.expectFired("t.fire")
}

func TestInvalidBlocksSubmitAndFocusesTheFirstBadField(t *testing.T) {
	h, _ := mountNote(t)
	h.typeInto("body", "Words")
	h.press(viewdoc.WidgetID("save"))
	h.expectQuiet()
	control := h.view.control("title")
	if got := h.fieldError("title"); got != "Title is required." {
		t.Fatalf("message %q", got)
	}
	if !control.Invalid {
		t.Fatal("not marked invalid")
	}
	if h.native.UI.Focused() != control.ID {
		t.Fatalf("focus on %q", h.native.UI.Focused())
	}
	h.typed("Ab")
	if got := h.fieldError("title"); !strings.Contains(got, "at least 3") {
		t.Fatalf("while still bad: %q", got)
	}
	h.key("enter")
	h.expectQuiet()
	h.typed("c")
	if got := h.fieldError("title"); got != "" || control.Invalid {
		t.Fatalf("fixing it left %q, invalid %v", got, control.Invalid)
	}
	h.key("enter")
	h.expectFired("t.fire")
}

func TestLeavingAFieldChecksIt(t *testing.T) {
	h, _ := mountNote(t)
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("a new form shows %q", got)
	}
	h.typeInto("title", "Ab")
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("typing shows %q before the field is left", got)
	}
	h.key("tab")
	if got := h.fieldError("title"); !strings.Contains(got, "at least 3") {
		t.Fatalf("leaving shows %q", got)
	}
}

func TestDoubleSubmitIsBlocked(t *testing.T) {
	release := make(chan struct{})
	calls := make(chan struct{}, 8)
	title := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "t.title", title)
	bindings.Action("t.save", func() error {
		calls <- struct{}{}
		<-release
		return nil
	})
	h := mountNodes(t, bindings, `{"id": "form", "type": "form", "events": {"submit": "t.save"}, "children": [
	  {"id": "title", "type": "input", "props": {"required": true}, "bindings": {"value": {"source": "t.title", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Save"}}]}`)
	save := viewdoc.WidgetID("save")
	h.typeInto("title", "Hello")
	h.press(save)
	<-calls
	if h.native.UI.Enabled(save) {
		t.Fatal("the button is enabled while the action runs")
	}
	h.press(h.view.control("title").ID)
	h.key("enter")
	h.key("enter")
	h.settle()
	select {
	case <-calls:
		t.Fatal("submitted twice")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)
	h.waitForButton(save, false)
	if len(calls) != 0 {
		t.Fatal("submitted twice")
	}
}

func TestResetClearsBoundFieldsAfterSuccess(t *testing.T) {
	h, model := mountNote(t)
	h.typeInto("body", "Words")
	h.typeInto("title", "Shopping")
	h.key("enter")
	h.expectFired("t.fire")
	deadline := time.Now().Add(5 * time.Second)
	for model.title.Get() != "" && time.Now().Before(deadline) {
		h.settle()
		time.Sleep(time.Millisecond)
	}
	h.settle()
	if model.title.Get() != "" || model.body.Get() != "" {
		t.Fatalf("model kept %q and %q", model.title.Get(), model.body.Get())
	}
	// Enter leaves focus in the title, where a bound value would not land.
	if control := h.view.control("title"); control.Text != "" {
		t.Fatalf("the focused field kept %q", control.Text)
	}
	if control := h.view.control("body"); control.Text != "" {
		t.Fatalf("the textarea kept %q", control.Text)
	}
	h.key("tab")
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("leaving the emptied field shows %q", got)
	}
}

func TestAFailedActionKeepsTheForm(t *testing.T) {
	failed := make(chan error, 1)
	title := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "t.title", title)
	bindings.Action("t.save", func() error { return errors.New("disk full") })
	h := mountNodes(t, bindings, `{"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "t.save"}, "children": [
	  {"id": "title", "type": "input", "bindings": {"value": {"source": "t.title", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Save"}}]}`)
	h.view.onError = func(err error) { failed <- err }
	h.typeInto("title", "Hello")
	h.press(viewdoc.WidgetID("save"))
	<-failed
	h.waitForButton(viewdoc.WidgetID("save"), false)
	if title.Get() != "Hello" || h.view.control("title").Text != "Hello" {
		t.Fatal("a failed submit cleared the form")
	}
}

func TestGoCanShowAnErrorOnAField(t *testing.T) {
	titleError := fluidui.NewProperty("")
	title := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "t.title", title)
	Bind(bindings, "t.titleError", titleError)
	saves := make(chan struct{}, 4)
	bindings.Action("t.save", func() error {
		titleError.Set("Already taken")
		saves <- struct{}{}
		return nil
	})
	h := mountNodes(t, bindings, `{"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "t.save"}, "children": [
	  {"id": "title", "type": "input", "bindings": {"value": {"source": "t.title", "mode": "twoWay"}, "error": {"source": "t.titleError", "mode": "oneWay"}}},
	  {"id": "other", "type": "input"},
	  {"id": "save", "type": "button", "props": {"label": "Save"}}]}`)
	save := viewdoc.WidgetID("save")
	h.typeInto("title", "Hello")
	h.press(viewdoc.WidgetID("other"))
	h.press(save)
	<-saves
	h.waitForButton(save, false)
	control := h.view.control("title")
	if got := h.fieldError("title"); got != "Already taken" || !control.Invalid {
		t.Fatalf("message %q, invalid %v", got, control.Invalid)
	}
	if control.Text != "Hello" || title.Get() != "Hello" {
		t.Fatal("an error from Go counted as success and cleared the form")
	}
	if h.native.UI.Focused() != control.ID {
		t.Fatalf("focus on %q", h.native.UI.Focused())
	}
	h.typed("!")
	if got := h.fieldError("title"); got != "" || control.Invalid {
		t.Fatalf("editing left %q", got)
	}
	// The same error, set again, shows again. A property ignores an equal value.
	h.press(save)
	<-saves
	h.waitForButton(save, false)
	if got := h.fieldError("title"); got != "Already taken" {
		t.Fatalf("the repeated error shows %q", got)
	}
	titleError.Set("")
	h.settle()
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("an empty error left %q", got)
	}
}

func TestSubmittingGivesEnabledBackToTheApplication(t *testing.T) {
	enabled := fluidui.NewProperty(false)
	bindings := NewBindings()
	Bind(bindings, "t.enabled", enabled)
	h := mountNodes(t, bindings, `{"id": "form", "type": "form", "events": {"submit": "t.fire"}, "children": [
	  {"id": "title", "type": "input"},
	  {"id": "save", "type": "button", "props": {"label": "Save"}, "bindings": {"enabled": {"source": "t.enabled", "mode": "oneWay"}}}]}`)
	save := viewdoc.WidgetID("save")
	h.press(h.view.control("title").ID)
	h.key("enter")
	h.expectQuiet() // Enter does not get around a disabled button.
	enabled.Set(true)
	h.settle()
	h.key("enter")
	h.expectFired("t.fire")
	h.waitForButton(save, false)
	enabled.Set(false)
	h.settle()
	if h.native.UI.Enabled(save) {
		t.Fatal("the binding lost the button")
	}
}

func TestNoteFormHasNoWarnings(t *testing.T) {
	h, _ := mountNote(t)
	if warnings := h.view.Warnings(); len(warnings) != 0 {
		t.Fatalf("%v", warnings)
	}
}

func TestStandInsShowNoError(t *testing.T) {
	bindings, err := ManifestBindings([]byte(`{"version": 1, "properties": [{"name": "t.titleError", "type": "string"}], "actions": []}`))
	if err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, bindings, `{"id": "title", "type": "input", "bindings": {"error": {"source": "t.titleError", "mode": "oneWay"}}}`)
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("a stand-in shows %q", got)
	}
}

func TestAComponentCanRaiseItsFormsSubmit(t *testing.T) {
	bindings := NewBindings()
	err := bindings.RegisterComponent("note-box", []byte(`{"version": 1, "events": ["saved"], "root": {"id": "form", "type": "form",
	  "events": {"submit": "{saved}"}, "children": [{"id": "title", "type": "input", "props": {"required": true}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, bindings, `{"id": "n", "type": "note-box"}`)
	raised := make(chan ComponentEvent, 1)
	h.view.OnComponentEvent(func(event ComponentEvent) { raised <- event })
	h.press(h.view.control("n/title").ID)
	h.key("enter")
	select {
	case event := <-raised:
		t.Fatalf("an invalid form raised %+v", event)
	case <-time.After(30 * time.Millisecond):
	}
	h.typed("Hello")
	h.key("enter")
	select {
	case event := <-raised:
		if event != (ComponentEvent{Component: "note-box", Node: "n", Event: "saved"}) {
			t.Fatalf("event = %+v", event)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the event did not fire")
	}
}

func TestSubmitConnectsThroughTheEventsMap(t *testing.T) {
	_, err := load(t, wrap(`{"id": "t", "type": "text", "events": {"submit": "t.fire"}}`), func() *Bindings {
		b := NewBindings()
		b.Action("t.fire", func() error { return nil })
		return b
	}())
	if err == nil || !strings.Contains(err.Error(), "no such event") {
		t.Fatalf("submit on a text: %v", err)
	}
}

// A view with two Go elements draws in a tool: each stand-in has its own ID.
func TestTwoGoElementsHaveStandInsOfTheirOwn(t *testing.T) {
	bindings, err := ManifestBindings([]byte(`{"version": 1, "properties": [], "actions": [], "slots": ["t.first", "t.second"]}`))
	if err != nil {
		t.Fatal(err)
	}
	mountNodes(t, bindings,
		`{"id": "first", "type": "go-element", "props": {"slot": "t.first"}}`,
		`{"id": "second", "type": "go-element", "props": {"slot": "t.second"}}`)
}

// An action's *fluidui.FieldError shows by the field whose value binds the name it
// gives, as a data-source's Save refuses notes.current.title, and the form is kept.
// One naming no field of the form is shown as any failure is.
func TestAFieldErrorShowsOnTheFieldItNames(t *testing.T) {
	failed := make(chan error, 4)
	title := fluidui.NewProperty("")
	field := "t.title"
	saves := make(chan struct{}, 4)
	bindings := NewBindings()
	Bind(bindings, "t.title", title)
	bindings.Action("t.save", func() error {
		defer func() { saves <- struct{}{} }()
		return &fluidui.FieldError{Field: field, Message: "Title must be unique; that value is already in use"}
	})
	h := mountNodes(t, bindings, `{"id": "form", "type": "form", "props": {"reset": true}, "events": {"submit": "t.save"}, "children": [
	  {"id": "title", "type": "input", "props": {"label": "Title", "required": true}, "bindings": {"value": {"source": "t.title", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Save"}}]}`)
	h.view.onError = func(err error) { failed <- err }
	save := viewdoc.WidgetID("save")
	h.typeInto("title", "Hello")
	h.press(save)
	<-saves
	h.waitForButton(save, false)
	if got := h.fieldError("title"); got != "Title must be unique; that value is already in use" || !h.view.control("title").Invalid {
		t.Fatalf("the field says %q", got)
	}
	if title.Get() != "Hello" {
		t.Fatal("a refused submit cleared the form")
	}
	select {
	case err := <-failed:
		t.Fatalf("a refusal shown on its field was reported as well: %v", err)
	default:
	}

	field = "t.nothing"
	h.typed("!")
	h.press(save)
	<-saves
	for deadline := time.Now().Add(5 * time.Second); ; {
		select {
		case err := <-failed:
			if !strings.Contains(err.Error(), "t.nothing") {
				t.Fatalf("reported %v", err)
			}
			return
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("a refusal of a field the form does not have was not reported")
		}
		h.settle()
		time.Sleep(time.Millisecond)
	}
}
