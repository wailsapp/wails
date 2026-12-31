//go:build !production

package view

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// embeddedRefusing is a view inside Go whose Save refuses by a field it names, and a
// UI around it whose own handler hears what the view leaves to it.
func embeddedRefusing(t *testing.T, field string) (*fluidui.UI, *View, chan *fluidui.ActionError) {
	t.Helper()
	b := NewBindings()
	Bind(b, "t.title", fluidui.NewProperty(""))
	b.Action("t.save", func() error { return &fluidui.FieldError{Field: field, Message: "Title is taken"} })
	page, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(
		`{"id": "title", "type": "input", "props": {"label": "Title", "required": true}, "bindings": {"value": {"source": "t.title", "mode": "twoWay"}}}`,
		`{"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "t.save"}}`))}}, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	host := fluidui.NewUI()
	t.Cleanup(host.Close)
	heard := make(chan *fluidui.ActionError, 4)
	host.OnActionError = func(failure *fluidui.ActionError) bool {
		heard <- failure
		return false
	}
	if err := host.AddTree(fluidui.FlexColumn(page.Element("embedded")).ID("root")); err != nil {
		t.Fatal(err)
	}
	return host, page, heard
}

// A refusal no field of an embedded view can show is the UI around it's to show, as
// its other failures are: the handler it had hears it, and its toaster shows it.
func TestAnEmbeddedViewLeavesAnUnshownRefusalToTheUIAroundIt(t *testing.T) {
	host, _, heard := embeddedRefusing(t, "t.nothing")
	host.Dispatch(fluidui.Event{Type: fluidui.Click, ID: viewdoc.WidgetID("save")})
	failure := hear(t, host, heard)
	deadline := time.Now().Add(5 * time.Second)
	var refusal *fluidui.FieldError
	if !errors.As(failure.Err, &refusal) || refusal.Field != "t.nothing" {
		t.Fatalf("the UI around the view heard %v", failure.Err)
	}
	for {
		if toast, found := host.Lookup("wails:action-errors::toast:1::description"); found {
			if !strings.Contains(toast.Text, "Title is taken") {
				t.Fatalf("the toast says %q", toast.Text)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the UI around the view shows no toast")
		}
		host.Flush()
		time.Sleep(time.Millisecond)
	}
	if _, found := host.Lookup(viewdoc.WidgetID("toasts")); found {
		t.Fatal("the view made a toaster of its own")
	}
}

// A view taken out of the UI around it lets go of the handlers it added there: a view
// shown in its place, with the same node IDs, is the only one its clicks reach, and
// the UI's own handler still hears what fails.
func TestAnEmbeddedViewUnhooksWhenItGoes(t *testing.T) {
	saving := func(saves *atomic.Int32) *View {
		b := NewBindings()
		b.Action("t.save", func() error {
			saves.Add(1)
			return nil
		})
		page, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(
			`{"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "t.save"}}`))}}, "a.view.json", b)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	var first, second atomic.Int32
	host := fluidui.NewUI()
	t.Cleanup(host.Close)
	heard := make(chan *fluidui.ActionError, 4)
	host.OnActionError = func(failure *fluidui.ActionError) bool {
		heard <- failure
		return true
	}
	if err := host.AddTree(fluidui.FlexColumn(saving(&first).Element("first")).ID("root")); err != nil {
		t.Fatal(err)
	}
	if err := host.RemoveTree("first"); err != nil {
		t.Fatal(err)
	}
	host.Flush()
	if err := host.AddChildTree("root", saving(&second).Element("second")); err != nil {
		t.Fatal(err)
	}
	host.Flush()
	host.Dispatch(fluidui.Event{Type: fluidui.Click, ID: viewdoc.WidgetID("save")})
	for deadline := time.Now().Add(5 * time.Second); second.Load() == 0; {
		if time.Now().After(deadline) {
			t.Fatal("the view shown now did not save")
		}
		host.Flush()
		time.Sleep(time.Millisecond)
	}
	for range 20 {
		host.Flush()
		time.Sleep(time.Millisecond)
	}
	if got := first.Load(); got != 0 {
		t.Fatalf("the view that left the UI saved %d times", got)
	}
	host.ReportError("go", errors.New("from Go"))
	if failure := hear(t, host, heard); !strings.Contains(failure.Err.Error(), "from Go") {
		t.Fatalf("heard %v", failure.Err)
	}
}

// hear waits for the UI's own handler to hear a failure.
func hear(t *testing.T, host *fluidui.UI, heard chan *fluidui.ActionError) *fluidui.ActionError {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		select {
		case failure := <-heard:
			return failure
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the UI's own handler heard nothing")
		}
		host.Flush()
		time.Sleep(time.Millisecond)
	}
}

// A refusal whose field has no line to show it on is toasted as the person reads it:
// by the field's label, not the name it binds, and once where its message already
// starts with the label. A tick box has no line: a text field of a data-source's
// record always has one.
func TestAnUnshownRefusalReadsAsTheFieldsLabel(t *testing.T) {
	message := make(chan string, 4)
	bindings := NewBindings()
	Bind(bindings, "members.current.active", fluidui.NewProperty(false))
	bindings.Action("t.save", func() error {
		return &fluidui.FieldError{Field: "members.current.active", Message: <-message}
	})
	h := mountNodes(t, bindings,
		`{"id": "active", "type": "checkbox", "props": {"label": "Active member"}, "bindings": {"checked": {"source": "members.current.active", "mode": "twoWay"}}}`,
		`{"id": "save", "type": "button", "props": {"label": "Save"}, "events": {"click": "t.save"}}`,
		`{"id": "toasts", "type": "toaster"}`)
	toast := func(n int) string {
		id := fmt.Sprintf("%s::toasts::toast:%d::description", viewdoc.WidgetID("toasts"), n)
		for deadline := time.Now().Add(5 * time.Second); ; {
			if shown, found := h.native.UI.Lookup(id); found {
				return shown.Text
			}
			if time.Now().After(deadline) {
				t.Fatalf("no toast %d", n)
			}
			h.settle()
			time.Sleep(time.Millisecond)
		}
	}
	message <- "A member with no visits cannot be active."
	h.press(viewdoc.WidgetID("save"))
	if got := toast(1); got != "Active member: A member with no visits cannot be active." {
		t.Fatalf("the toast says %q", got)
	}
	message <- "Active member is required"
	h.press(viewdoc.WidgetID("save"))
	if got := toast(2); got != "Active member is required" {
		t.Fatalf("the toast says %q", got)
	}
}
