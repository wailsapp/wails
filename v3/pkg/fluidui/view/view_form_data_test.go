package view

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dataNote is a record of a data-source a form edits.
type dataNote struct {
	ID, Title, Body string
}

// noteSource is a data-source over records held in memory, as datasource keeps them
// in a table: New starts a record in Current, and Save stores the one it is given and
// makes it Current, with its ID, so that a second Save of it changes it. refuse, when
// it is set, is what Save says of a record instead of storing it.
type noteSource struct {
	mu      sync.Mutex
	rows    *fluidui.Property[[]dataNote]
	current *fluidui.Property[dataNote]
	next    int
	refuse  func(dataNote) error
}

func newNoteSource(b *Bindings) *noteSource {
	s := &noteSource{rows: fluidui.NewProperty[[]dataNote](nil), current: fluidui.NewProperty(dataNote{})}
	BindSource(b, Source[dataNote]{Name: "notes", Kind: "dataNote", Shape: reflect.TypeFor[dataNote](), Rows: s.rows, Current: s.current,
		New: func() error {
			s.current.Set(dataNote{})
			return nil
		},
		Save: func(note dataNote) error {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.refuse != nil {
				if err := s.refuse(note); err != nil {
					return err
				}
			}
			rows := s.rows.Get()
			if note.ID == "" {
				s.next++
				note.ID = string(rune('a' - 1 + s.next))
				rows = append(append([]dataNote(nil), rows...), note)
			} else {
				rows = append([]dataNote(nil), rows...)
				for i := range rows {
					if rows[i].ID == note.ID {
						rows[i] = note
					}
				}
			}
			s.rows.Set(rows)
			s.current.Set(note)
			return nil
		},
		Delete: func(dataNote) error { return nil }})
	return s
}

func (s *noteSource) titles() []string {
	var titles []string
	for _, row := range s.rows.Get() {
		titles = append(titles, row.Title)
	}
	return titles
}

// dataForm is a form on the notes data-source, as the importer and wails3 edit data
// scaffold write one.
func dataForm(props string) string {
	return `{"id": "form", "type": "form", "props": ` + props + `, "events": {"submit": "notes.save"}, "children": [
	  {"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
	  {"id": "body", "type": "textarea", "props": {"label": "Body"}, "bindings": {"value": {"source": "notes.current.body", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Add", "buttonType": "submit"}}]}`
}

// until settles the view until done holds, for what an action does off the UI thread.
func (h *harness) until(what string, done func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out waiting for %s", what)
		}
		h.settle()
		time.Sleep(time.Millisecond)
	}
	h.settle()
}

// A form that saves a data-source's record and resets starts a new record once it
// has saved one, so the next submit adds a second record rather than changing the
// first, as a Constructor Database form went back to adding a row.
func TestADataFormThatResetsAddsARecordEachTime(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	h := mountNodes(t, b, dataForm(`{"reset": true}`))
	for _, title := range []string{"First", "Second"} {
		h.typeInto("title", title)
		h.press(viewdoc.WidgetID("save"))
		h.until("the save of "+title, func() bool { return len(notes.titles()) > 0 && notes.titles()[len(notes.titles())-1] == title })
		h.until("the form to start a new record", func() bool { return notes.current.Get() == dataNote{} && h.view.control("title").Text == "" })
	}
	if got := notes.titles(); !reflect.DeepEqual(got, []string{"First", "Second"}) {
		t.Fatalf("rows %v", got)
	}
}

// Without reset the form keeps the record it saved, so the next submit saves the
// changes to it, as a Database form set to keep its record after a save did.
func TestADataFormThatKeepsItsRecordChangesItOnTheNextSave(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	h := mountNodes(t, b, dataForm(`{}`))
	h.typeInto("title", "Draft")
	h.press(viewdoc.WidgetID("save"))
	// The button is pressable again only once the save's end has reached the view,
	// which comes after the record is stored.
	h.until("the first save", func() bool {
		return len(notes.titles()) == 1 && notes.current.Get().ID != "" && !h.view.control("save").Disabled
	})
	if got := h.view.control("title").Text; got != "Draft" {
		t.Fatalf("the form shows %q after the save", got)
	}
	h.typeInto("title", "Draft two")
	h.press(viewdoc.WidgetID("save"))
	h.until("the second save", func() bool { return reflect.DeepEqual(notes.titles(), []string{"Draft two"}) })
}

// A save that refuses a field's value says why under the field, and in the form's
// summary when it has one, and not as a failed action, which a view toasts. The
// values stay, to be put right.
func TestARefusedSaveShowsItsReasonBesideTheFieldAndInTheSummary(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	notes.refuse = func(note dataNote) error {
		if note.Title == "Taken" {
			return &fluidui.FieldError{Field: "title", Message: "Another note has this title"}
		}
		return nil
	}
	h := mountNodes(t, b, dataForm(`{"reset": true, "summary": true}`))
	failed := make(chan error, 4)
	h.view.onError = func(err error) { failed <- err }
	summary := viewdoc.FormSummaryID(viewdoc.WidgetID("form"))
	if !h.widget(summary).Hidden {
		t.Fatal("the summary shows before a save")
	}
	h.typeInto("title", "Taken")
	h.typeInto("body", "Words")
	h.press(viewdoc.WidgetID("save"))
	h.until("the refusal", func() bool { return h.fieldError("title") != "" })
	if got := h.fieldError("title"); got != "Another note has this title" {
		t.Fatalf("the field says %q", got)
	}
	if got := h.widget(summary); got.Hidden || got.Text != "Fix this to save: Another note has this title" {
		t.Fatalf("the summary is %q, hidden %v", got.Text, got.Hidden)
	}
	if h.view.control("title").Text != "Taken" || h.view.control("body").Text != "Words" || len(notes.titles()) != 0 {
		t.Fatal("a refused save cleared the form or stored the record")
	}
	select {
	case err := <-failed:
		t.Fatalf("the refusal was reported as a failed action too: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	h.typeInto("title", "Free")
	h.press(viewdoc.WidgetID("save"))
	h.until("the save", func() bool { return len(notes.titles()) == 1 })
	h.until("the summary to clear", func() bool { return h.widget(summary).Hidden })
	if got := h.fieldError("title"); got != "" {
		t.Fatalf("the field still says %q", got)
	}
}

// A save that refuses two fields says so beside each, and the summary lists both. A
// field is found by the name a save gives it, whichever way it is written.
func TestARefusalOfTwoFieldsShowsOnEach(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	notes.refuse = func(dataNote) error {
		return errors.Join(&fluidui.FieldError{Field: "Title", Message: "Give it a title"}, &fluidui.FieldError{Field: "body", Message: "Say something"})
	}
	h := mountNodes(t, b, dataForm(`{"summary": true}`))
	h.press(viewdoc.WidgetID("save"))
	h.until("the refusal", func() bool { return h.fieldError("body") != "" })
	if title, body := h.fieldError("title"), h.fieldError("body"); title != "Give it a title" || body != "Say something" {
		t.Fatalf("title says %q, body %q", title, body)
	}
	if got := h.widget(viewdoc.FormSummaryID(viewdoc.WidgetID("form"))).Text; got != "Fix these to save: Give it a title; Say something" {
		t.Fatalf("the summary is %q", got)
	}
}

// A data-source's checks name a field by what binds it, and the form puts that
// refusal on its field and in its summary in the same way.
func TestARefusalNamedByItsBindingShowsOnTheField(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	notes.refuse = func(dataNote) error {
		return &fluidui.FieldError{Field: "notes.current.title", Message: "Title is required"}
	}
	h := mountNodes(t, b, dataForm(`{"reset": true, "summary": true}`))
	h.press(viewdoc.WidgetID("save"))
	h.until("the refusal", func() bool { return h.fieldError("title") != "" })
	if got := h.widget(viewdoc.FormSummaryID(viewdoc.WidgetID("form"))).Text; got != "Fix this to save: Title is required" {
		t.Fatalf("the summary is %q", got)
	}
}

// A refusal that names no field of the form is reported as any failed action is, and
// the form keeps its values.
func TestARefusalOfAnotherFieldIsReportedAsAnError(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	notes.refuse = func(dataNote) error { return &fluidui.FieldError{Field: "owner", Message: "Choose an owner"} }
	failed := make(chan error, 1)
	h := mountNodes(t, b, dataForm(`{"reset": true, "summary": true}`))
	h.view.onError = func(err error) { failed <- err }
	h.typeInto("title", "Kept")
	h.press(viewdoc.WidgetID("save"))
	var reported error
	h.until("the refusal to be reported", func() bool {
		select {
		case reported = <-failed:
			return true
		default:
			return false
		}
	})
	var field *fluidui.FieldError
	if !errors.As(reported, &field) || field.Field != "owner" {
		t.Fatalf("reported %v", reported)
	}
	h.waitForButton(viewdoc.WidgetID("save"), false)
	if h.view.control("title").Text != "Kept" {
		t.Fatal("the form was cleared")
	}
}

// A New button that starts another record takes away what the form said of the last
// one: a save's refusal beside its field and in the summary, and a required field's
// message, since a field left empty is not wrong before it is filled in. A New button
// on another data-source leaves the form as it is.
func TestANewRecordClearsWhatTheFormSaidOfTheLast(t *testing.T) {
	b := NewBindings()
	notes := newNoteSource(b)
	notes.refuse = func(note dataNote) error {
		return &fluidui.FieldError{Field: "title", Message: "Another note has this title"}
	}
	BindSource(b, Source[dataNote]{Name: "drafts", Kind: "dataNote", Shape: reflect.TypeFor[dataNote](), Rows: fluidui.NewProperty[[]dataNote](nil),
		Current: fluidui.NewProperty(dataNote{}), New: func() error { return nil }, Save: func(dataNote) error { return nil }, Delete: func(dataNote) error { return nil }})
	form := `{"id": "form", "type": "form", "props": {"summary": true}, "events": {"submit": "notes.save"}, "children": [
	  {"id": "title", "type": "input", "props": {"label": "Title"}, "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}},
	  {"id": "body", "type": "input", "props": {"label": "Body", "required": true}, "bindings": {"value": {"source": "notes.current.body", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Add", "buttonType": "submit"}}]}`
	h := mountNodes(t, b, form,
		`{"id": "new", "type": "button", "props": {"label": "New"}, "events": {"click": "notes.new"}}`,
		`{"id": "other", "type": "button", "props": {"label": "Other"}, "events": {"click": "drafts.new"}}`)
	summary := viewdoc.FormSummaryID(viewdoc.WidgetID("form"))
	h.press(viewdoc.WidgetID("save"))
	h.until("the required message", func() bool { return h.fieldError("body") != "" })
	h.press(viewdoc.WidgetID("new"))
	h.until("the required message to go", func() bool { return h.fieldError("body") == "" })

	h.typeInto("title", "Taken")
	h.typeInto("body", "Words")
	h.press(viewdoc.WidgetID("save"))
	h.until("the refusal", func() bool { return h.fieldError("title") != "" && !h.widget(summary).Hidden })
	h.press(viewdoc.WidgetID("other"))
	time.Sleep(20 * time.Millisecond)
	h.settle()
	if h.fieldError("title") == "" || h.widget(summary).Hidden {
		t.Fatal("another data-source's New cleared the form")
	}
	h.press(viewdoc.WidgetID("new"))
	h.until("the refusal to go", func() bool { return h.fieldError("title") == "" && h.widget(summary).Hidden })
	if notes.current.Get() != (dataNote{}) {
		t.Fatalf("New left %+v", notes.current.Get())
	}
}
