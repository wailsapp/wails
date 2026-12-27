package datasource_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// dialogFormView is formView's form in a dialog whose open the application binds,
// with what the form's props say added to them.
func dialogFormView(formProps string) string {
	return strings.Replace(strings.Replace(formView,
		`{"id": "form", "type": "form", "props": {"reset": true, "summary": true}`,
		`{"id": "adding", "type": "dialog", "props": {"title": "New note"}, "bindings": {"open": {"source": "adding", "mode": "twoWay"}}, "children": [
		{"id": "form", "type": "form", "props": {"reset": true, "summary": true`+formProps+`}`, 1),
		`{"id": "add", "type": "button", "props": {"label": "Add note", "buttonType": "submit"}}
	]}`, `{"id": "add", "type": "button", "props": {"label": "Add note", "buttonType": "submit"}}
	]}]}`, 1)
}

// dialogForm opens a dialog form view over a fresh store, with its dialog open.
func dialogForm(t *testing.T, formProps string) (*window, *fluidui.Property[bool]) {
	t.Helper()
	b := view.NewBindings()
	datasource.Open(b, "dialogs", database(t, filepath.Join(t.TempDir(), "test.db")))
	adding := fluidui.NewProperty(true)
	view.Bind(b, "adding", adding)
	v, err := view.LoadView(filesWith(dialogFormView(formProps), beforeObject(t)), "notes.view.json", b)
	must(t, err)
	w := show(t, v)
	w.settle()
	return w, adding
}

// A form on a data-source in a dialog closes the dialog once its save stores the
// record, as a person adding one expects: the dialog stayed open, to be closed
// with Escape each time. A save the data file refuses keeps it open, with the
// message on its field, and a form with closeDialogOnSubmit off keeps it open for
// the next record.
func TestAFormInADialogClosesItOnceTheSaveWorks(t *testing.T) {
	w, adding := dialogForm(t, "")
	dialog := func() bool {
		found, _ := w.host.Lookup(viewdoc.WidgetID("adding"))
		return found != nil && found.Open
	}
	if !dialog() {
		t.Fatal("the dialog is not open to begin with")
	}
	w.press("add") // the title is required
	w.settle()
	if !dialog() || !adding.Get() {
		t.Fatal("a refused save closed the dialog")
	}
	w.typeInto("title", "Alpha")
	w.press("add")
	w.until("Alpha in the list", func() bool { return slices.Contains(w.rows(), "Alpha") })
	w.until("the dialog closed", func() bool { return !dialog() })
	if adding.Get() {
		t.Fatal("the dialog closed and what opens it still says it is open")
	}
	// Opened again, it is ready for the next record.
	adding.Set(true)
	w.settle()
	if !dialog() || w.value("title") != "" {
		t.Fatalf("reopened, the dialog is open %v with the title %q", dialog(), w.value("title"))
	}

	kept, _ := dialogForm(t, `, "closeDialogOnSubmit": false`)
	kept.typeInto("title", "Beta")
	kept.press("add")
	kept.until("Beta in the list", func() bool { return slices.Contains(kept.rows(), "Beta") })
	kept.settle()
	if found, _ := kept.host.Lookup(viewdoc.WidgetID("adding")); found == nil || !found.Open {
		t.Fatal("a form with closeDialogOnSubmit off closed its dialog")
	}
}
