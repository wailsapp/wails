//go:build !production

package view

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type rowNote struct {
	ID, Title string
	Words     float64
}

type rowModel struct {
	items    *fluidui.Property[[]rowNote]
	current  *fluidui.Property[rowNote]
	removed  chan string
	chosen   chan string
	bindings *Bindings
}

func newRowModel() *rowModel {
	m := &rowModel{items: fluidui.NewProperty([]rowNote{{"a", "First", 1}, {"b", "Second", 2}, {"c", "Third", 3}}),
		current: fluidui.NewProperty(rowNote{}), removed: make(chan string, 8), chosen: make(chan string, 8), bindings: NewBindings()}
	BindRows(m.bindings, "notes.items", m.items)
	BindStruct(m.bindings, "notes.current", m.current)
	ActionOf(m.bindings, "notes.remove", func(note rowNote) error {
		m.removed <- note.ID
		return nil
	})
	ActionOf(m.bindings, "notes.open", func(note rowNote) error {
		m.chosen <- note.ID
		return nil
	})
	return m
}

const rowsView = `{"id": "notes", "type": "list",
  "props": {"rowKey": "id"},
  "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}},
  "events": {"click": "notes.open"},
  "children": [{"id": "row", "type": "row", "children": [
    {"id": "title", "type": "text", "props": {"text": "{row.title} ({row.words})"}},
    {"id": "remove", "type": "button", "props": {"label": "Delete {row.title}"}, "events": {"click": "notes.remove"}}
  ]}]}`

func rowHarness(t *testing.T, m *rowModel, nodes ...string) (*View, *window.View) {
	t.Helper()
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(nodes...))}}, "a.view.json", m.bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	return view, native
}

// rowWidget finds a node's widget in slot i of a list.
func rowWidget(view *fluidui.UI, list string, i int, node string) *fluidui.Widget {
	w, _ := view.Lookup(fmt.Sprintf("%s::rows:row:%d:%s", viewdoc.WidgetID(list), i, viewdoc.WidgetID(node)))
	return w
}

// shownRows lists what each row shows of a node, in slot order.
func shownRows(view *fluidui.UI, list, node string) []string {
	var rows []string
	for i := 0; ; i++ {
		w := rowWidget(view, list, i, node)
		if w == nil {
			return rows
		}
		if view.Visible(w.ID) {
			rows = append(rows, w.Text)
		}
	}
}

func TestAListShowsItsRowsThroughTheTemplate(t *testing.T) {
	m := newRowModel()
	_, native := rowHarness(t, m, rowsView)
	got := strings.Join(append(shownRows(native.UI, "notes", "title"), shownRows(native.UI, "notes", "remove")...), " ")
	for _, want := range []string{"First (1)", "Delete Second", "Third (3)"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	m.items.Set([]rowNote{{"a", "Renamed", 1}})
	native.Update()
	layOut(t, native)
	native.Update()
	got = strings.Join(shownRows(native.UI, "notes", "title"), " ")
	if !strings.Contains(got, "Renamed (1)") || strings.Contains(got, "Second") {
		t.Errorf("shows %q", got)
	}
}

func TestSettingThePropertyChoosesTheRowAndChoosingSetsIt(t *testing.T) {
	m := newRowModel()
	_, native := rowHarness(t, m, rowsView)
	list, ok := native.UI.Lookup(viewdoc.WidgetID("notes") + "::rows")
	if !ok {
		t.Fatal("the list is not in the view")
	}
	row, _ := native.UI.Lookup(list.ID + ":row:1")
	if row == nil {
		t.Fatal("no second row")
	}
	bounds, _ := native.UI.Bounds(row.ID)
	native.UI.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	native.UI.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	native.Update()
	if got := m.current.Get(); got.ID != "b" {
		t.Fatalf("holds %+v", got)
	}
	select {
	case got := <-m.chosen:
		if got != "b" {
			t.Fatalf("chose %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the list's action did not run")
	}
}

func TestARowsClickIsGivenItsRow(t *testing.T) {
	m := newRowModel()
	_, native := rowHarness(t, m, rowsView)
	button := rowWidget(native.UI, "notes", 1, "remove")
	if button == nil || button.Text != "Delete Second" {
		t.Fatalf("no delete button for the second row: %+v", button)
	}
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: button.ID})
	select {
	case got := <-m.removed:
		if got != "b" {
			t.Fatalf("removed %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the action did not run")
	}
}

func TestAStructFieldBindsByName(t *testing.T) {
	m := newRowModel()
	m.current.Set(rowNote{ID: "a", Title: "Field"})
	view, native := rowHarness(t, m, `{"id": "title", "type": "input", "bindings": {"value": {"source": "notes.current.title", "mode": "twoWay"}}}`)
	control := view.control("title")
	if control.Text != "Field" {
		t.Fatalf("shows %q", control.Text)
	}
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Change, ID: control.ID, Value: "Edited"})
	if got := m.current.Get(); got.Title != "Edited" || got.ID != "a" {
		t.Fatalf("holds %+v", got)
	}
}

func TestAnActionWithAValueSaysWhere(t *testing.T) {
	m := newRowModel()
	m.current.Set(rowNote{ID: "z"})
	view, native := rowHarness(t, m, `{"id": "go", "type": "button", "props": {"label": "Go"}, "events": {"click": "notes.remove"}, "with": {"click": "notes.current"}}`)
	native.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: view.control("go").ID})
	select {
	case got := <-m.removed:
		if got != "z" {
			t.Fatalf("given %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the action did not run")
	}
	_, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(`{"id": "go", "type": "button", "props": {"label": "Go"}, "events": {"click": "notes.remove"}}`))}}, "a.view.json", newRowModel().bindings)
	if err == nil || !strings.Contains(err.Error(), "takes a rowNote") {
		t.Fatalf("err = %v", err)
	}
}

func TestRowMistakesAreReported(t *testing.T) {
	for name, test := range map[string]struct{ node, want string }{
		"no template": {`{"id": "l", "type": "list", "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}}}`, "needs a row"},
		"unknown field": {`{"id": "l", "type": "list", "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}}, "children": [{"id": "x", "type": "text", "props": {"text": "{row.nope}"}}]}`,
			`no field "nope"`},
		"no key": {`{"id": "l", "type": "list", "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}}, "children": [{"id": "x", "type": "text"}]}`,
			"needs a row key"},
		"binding in a row": {`{"id": "l", "type": "list", "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}}, "children": [{"id": "x", "type": "text", "bindings": {"text": {"source": "notes.current.title", "mode": "oneWay"}}}]}`,
			"not a binding"},
		"not rows": {`{"id": "l", "type": "list", "bindings": {"rows": {"source": "notes.current", "mode": "oneWay"}}, "children": [{"id": "x", "type": "text"}]}`,
			"needs a []row"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(test.node))}}, "a.view.json", newRowModel().bindings)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestAManifestDrawsRowsWithoutTheApplication(t *testing.T) {
	manifest := `{"version": 1, "properties": [{"name": "notes.items", "type": "[]Note", "fields": [{"name": "title", "type": "string"}]}],
	  "actions": ["notes.remove"], "actionArgs": {"notes.remove": "Note"}}`
	bindings, err := ManifestBindings([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"views.manifest.json": {Data: []byte(manifest)}, "a.view.json": {Data: []byte(wrap(`{"id": "notes", "type": "list",
	  "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}},
	  "children": [{"id": "title", "type": "text", "props": {"text": "{row.title}"}}]}`))}}
	view, err := LoadView(files, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	if got := strings.Join(shownRows(native.UI, "notes", "title"), " "); !strings.Contains(got, "title 2") {
		t.Fatalf("shows %q", got)
	}
}

// Every page scrolls unless it says otherwise, and content that scrolls has no height
// for a list to fill: the customer's list drew no rows at all.
func TestAListInAScrollingPageShowsItsRows(t *testing.T) {
	m := newRowModel()
	h := mountSource(t, m.bindings, strings.Replace(wrap(`{"id": "l", "type": "list", "props": {"rowKey": "id"}, "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}},
		"children": [{"id": "row", "type": "text", "props": {"text": "{row.title}"}}]}`), `"scroll": false`, `"scroll": true`, 1))
	h.settle()
	h.settle()
	if list := h.widget(viewdoc.WidgetID("l") + "::rows"); list.Bounds.H < 3*20 {
		t.Fatalf("three rows in %v", list.Bounds)
	}
}

func TestAListGivenAHeightOrAFixedPageFillsWhatItHas(t *testing.T) {
	m := newRowModel()
	h := mountNodes(t, m.bindings, `{"id": "l", "type": "list", "props": {"rowKey": "id"}, "style": {"height": "77px"}, "bindings": {"rows": {"source": "notes.items", "mode": "oneWay"}},
		"children": [{"id": "row", "type": "text", "props": {"text": "{row.title}"}}]}`)
	h.settle()
	h.settle()
	if list := h.widget(viewdoc.WidgetID("l") + "::rows"); list.Bounds.H != 77 {
		t.Fatalf("a list given a height is %v", list.Bounds)
	}
}
