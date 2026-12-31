//go:build !production

package view

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const tableView = `{"id": "notes", "type": "table", "props": {"columns": ["Title", "Words", "Double"]},
  "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}`

// sourceModel is a row model bound as a data-source is, with a computed value.
func sourceModel() *rowModel {
	m := newRowModel()
	m.bindings = NewBindings()
	BindSource(m.bindings, Source[rowNote]{Name: "notes", Kind: "rowNote", Shape: reflect.TypeFor[rowNote](), Rows: m.items, Current: m.current,
		New: func() error { return nil }, Save: func(rowNote) error { return nil }, Delete: func(rowNote) error { return nil },
		Computed: func(row rowNote, name string) (string, bool) {
			if name == "double" {
				return fmt.Sprint(row.Words * 2), true
			}
			return "", false
		}})
	return m
}

// tableRows lists what each row of a table bound to rows shows, cell by cell.
func tableRows(view *fluidui.UI, table string, columns int) []string {
	var rows []string
	for i := 0; ; i++ {
		var cells []string
		for col := range columns {
			cell, found := view.Lookup(fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID(table), i, col))
			if !found {
				return rows
			}
			cells = append(cells, cell.Text)
		}
		rows = append(rows, strings.Join(cells, " "))
	}
}

// A table bound to rows shows a row for each, each column the field its heading
// names, and a value the source computes beside the struct's own.
func TestATableShowsItsRowsAndComputedValues(t *testing.T) {
	m := sourceModel()
	_, native := rowHarness(t, m, tableView)
	if got := strings.Join(tableRows(native.UI, "notes", 3), "|"); got != "First 1 2|Second 2 4|Third 3 6" {
		t.Fatalf("the table shows %q", got)
	}
	heading, _ := native.UI.Lookup(viewdoc.WidgetID("notes") + "::row0::cell2")
	if heading == nil || heading.Text != "Double" {
		t.Fatalf("the heading is %v", heading)
	}
}

func TestATablesColumnsMustBeFieldsOfItsRows(t *testing.T) {
	node := `{"id": "notes", "type": "table", "props": {"columns": ["Title", "Colour"]}, "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}`
	_, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(node))}}, "a.view.json", sourceModel().bindings)
	if err == nil || !strings.Contains(err.Error(), `column "Colour" shows the field "colour"`) {
		t.Fatalf("err = %v", err)
	}
}

// A text field bound to a number keeps what is typed while the number follows it.
func TestATextFieldBindsANumber(t *testing.T) {
	number := fluidui.NewProperty(2.5)
	text := numberAsText(boundProperty{kind: numberValue, ref: fluidui.Ref[float64](number), markSecret: func() {}, secret: func() bool { return false }})
	ref := text.ref.(fluidui.Ref[string])
	if ref.Get() != "2.5" || text.kind != stringValue {
		t.Fatalf("shows %q as %s", ref.Get(), text.kind)
	}
	for _, step := range []struct {
		typed string
		want  float64
	}{{"1", 1}, {"1.", 1}, {"1.2", 1.2}, {"x", 1.2}, {"", 0}, {"-", 0}, {"-4", -4}, {" 3 ", 3}} {
		typed, want := step.typed, step.want
		ref.Set(typed)
		if number.Get() != want {
			t.Errorf("typing %q makes %v, want %v", typed, number.Get(), want)
		}
		if ref.Get() != typed {
			t.Errorf("typing %q shows %q", typed, ref.Get())
		}
	}
	ref.Set("-")
	number.Set(7)
	if ref.Get() != "7" {
		t.Fatalf("a number set from Go shows %q", ref.Get())
	}
	number.Set(3)
	if ref.Get() != "3" {
		t.Fatalf("a number set back to what was typed over shows %q", ref.Get())
	}
	// A record holding 0 shows it: an empty field would say it holds nothing, and a
	// stocked item with none left would look as if its count were missing.
	number.Set(0)
	if ref.Get() != "0" {
		t.Fatalf("a record's 0 shows %q", ref.Get())
	}
}

// A text field bound to an int takes whole numbers alone: a fraction waits, as "-"
// does, rather than being cut to a number nobody typed.
func TestATextFieldBindsAWholeNumber(t *testing.T) {
	type stocked struct{ Count int }
	b := NewBindings()
	record := fluidui.NewProperty(stocked{Count: 4})
	BindStruct(b, "item", record)
	count := b.properties["item.count"]
	if count.kind != numberValue || !count.whole {
		t.Fatalf("an int field binds as %s, whole %v", count.kind, count.whole)
	}
	ref := numberAsText(count).ref.(fluidui.Ref[string])
	if ref.Get() != "4" {
		t.Fatalf("shows %q", ref.Get())
	}
	for _, step := range []struct {
		typed string
		want  int
	}{{"7", 7}, {"7.", 7}, {"7.5", 7}, {"12", 12}, {"", 0}, {"0", 0}, {"-3", -3}} {
		ref.Set(step.typed)
		if got := record.Get().Count; got != step.want {
			t.Errorf("typing %q makes %d, want %d", step.typed, got, step.want)
		}
		if ref.Get() != step.typed {
			t.Errorf("typing %q shows %q", step.typed, ref.Get())
		}
	}
}

// A time field binds as its text: a day alone at midnight, or a day and a minute.
// Text that is not yet a time waits, and an empty field is no time.
func TestATextFieldBindsATime(t *testing.T) {
	type visit struct{ On time.Time }
	b := NewBindings()
	record := fluidui.NewProperty(visit{On: time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)})
	BindStruct(b, "visit", record)
	on := b.properties["visit.on"]
	ref, ok := on.ref.(fluidui.Ref[string])
	if on.kind != stringValue || !ok {
		t.Fatalf("a time field binds as %s", on.kind)
	}
	if ref.Get() != "2026-12-24" {
		t.Fatalf("a day shows %q", ref.Get())
	}
	ref.Set("2026-12-2")
	if got := record.Get().On; !got.Equal(time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)) || ref.Get() != "2026-12-2" {
		t.Fatalf("a half-typed day makes %v and shows %q", got, ref.Get())
	}
	ref.Set("2026-12-25 09:30")
	if got := record.Get().On; !got.Equal(time.Date(2026, 12, 25, 9, 30, 0, 0, time.Local)) {
		t.Fatalf("a day and a minute make %v", got)
	}
	record.Set(visit{On: time.Date(2027, 1, 2, 14, 5, 0, 0, time.Local)})
	if ref.Get() != "2027-01-02 14:05" {
		t.Fatalf("a time set from Go shows %q", ref.Get())
	}
	ref.Set("")
	if got := record.Get().On; !got.IsZero() || ref.Get() != "" {
		t.Fatalf("an empty field makes %v and shows %q", got, ref.Get())
	}
}

// Bindings.Toast reaches every open view with a toaster, and only those.
func TestBindingsToastReachesTheOpenViews(t *testing.T) {
	b := NewBindings()
	var heard []Toast
	cancel := b.subscribeToasts(func(toast Toast) { heard = append(heard, toast) })
	b.Toast(Toast{Title: "One"})
	cancel()
	b.Toast(Toast{Title: "Two"})
	if len(heard) != 1 || heard[0].Title != "One" {
		t.Fatalf("heard %v", heard)
	}
}

// A row that shows what it reads beyond itself is made again when Version changes,
// as an order's total follows its lines, and a list whose selection is bound keeps
// choosing by key.
func TestARowFollowsWhatItReadsBeyondItself(t *testing.T) {
	m := newRowModel()
	m.bindings = NewBindings()
	extra := 1.0
	version := fluidui.NewProperty[uint64](0)
	BindSource(m.bindings, Source[rowNote]{Name: "notes", Kind: "rowNote", Shape: reflect.TypeFor[rowNote](), Rows: m.items, Current: m.current,
		New: func() error { return nil }, Save: func(rowNote) error { return nil }, Delete: func(rowNote) error { return nil },
		Computed: func(row rowNote, name string) (string, bool) {
			if name == "total" {
				return fmt.Sprint(row.Words + extra), true
			}
			return "", false
		}, Version: version})
	list := `{"id": "notes", "type": "list", "props": {"rowKey": "id"},
	  "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}},
	  "children": [{"id": "total", "type": "text", "props": {"text": "{row.title} {row.total}"}}]}`
	_, native := rowHarness(t, m, list)
	if got := strings.Join(shownRows(native.UI, "notes", "total"), "|"); got != "First 2|Second 3|Third 4" {
		t.Fatalf("the list shows %q", got)
	}
	m.current.Set(rowNote{ID: "b", Title: "Second", Words: 2})
	native.Update()
	extra = 10
	version.Set(1)
	native.Update()
	layOut(t, native)
	native.Update()
	if got := strings.Join(shownRows(native.UI, "notes", "total"), "|"); got != "First 11|Second 12|Third 13" {
		t.Fatalf("after a change it reads, the list shows %q", got)
	}
	row, _ := native.UI.Lookup(viewdoc.WidgetID("notes") + "::rows:row:2")
	bounds, _ := native.UI.Bounds(row.ID)
	native.UI.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	native.UI.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	native.Update()
	if got := m.current.Get(); got.ID != "c" || got.Title != "Third" {
		t.Fatalf("choosing a row holds %+v", got)
	}
}
