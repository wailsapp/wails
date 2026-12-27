//go:build !production

package view

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A grouped table whose selected row is bound chooses rows, and not the headings of
// its groups: the arrow keys pass over a heading to the row past it, Up from the
// first row stays there rather than on the heading above it, and Tab and Home go to
// the first row, below the first heading.
func TestAGroupedTablesArrowKeysPassOverItsHeadings(t *testing.T) {
	m := newRowModel()
	m.bindings = NewBindings()
	// Two rows, so that every line of the table is in view of the harness's list.
	m.items.Set([]rowNote{{"a", "First", 1}, {"c", "Third", 3}})
	BindSource(m.bindings, Source[rowNote]{Name: "notes", Kind: "rowNote", Shape: reflect.TypeFor[rowNote](), Rows: m.items, Current: m.current,
		New: func() error { return nil }, Save: func(rowNote) error { return nil }, Delete: func(rowNote) error { return nil },
		Computed: func(row rowNote, name string) (string, bool) {
			if name == "size" {
				if row.Words > 2.5 {
					return "Large", true
				}
				return "Small", true
			}
			return "", false
		}})
	table := `{"id": "notes", "type": "table", "props": {"columns": ["Title"], "rowKey": "id", "groupBy": "size"},
	  "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}, "selected": {"source": "notes.current", "mode": "twoWay"}}}`
	_, native := rowHarness(t, m, table)
	settle := func() {
		native.Update()
		layOut(t, native)
		native.Update()
	}
	settle()
	if got := strings.Join(tableLines(native.UI, "notes", 1), "|"); got != "## Small · 1 note|First|## Large · 1 note|Third" {
		t.Fatalf("the table shows %q", got)
	}
	// The slot of the list whose line shows title.
	slotOf := func(title string) string {
		t.Helper()
		list := viewdoc.WidgetID("notes") + "::rows"
		for slot := 0; ; slot++ {
			prefix := fmt.Sprintf("%s:row:%d:", list, slot)
			root, found := native.UI.Lookup(prefix + "row")
			if !found {
				t.Fatalf("no line shows %s", title)
			}
			if cell, found := native.UI.Lookup(prefix + "cell0"); found && native.UI.Visible(root.ID) && cell.Text == title {
				return strings.TrimSuffix(prefix, ":") // the slot, which takes focus, around the row
			}
		}
	}
	// Tab into the table lands on its first row, not the heading above it.
	if err := native.UI.KeyDownWithModifiers(fluidui.KeyTab, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	settle()
	if focused := native.UI.Focused(); focused != slotOf("First") {
		t.Fatalf("Tab went to %q, not the row First", focused)
	}
	for _, step := range []struct {
		key  fluidui.Key
		want string
	}{
		{fluidui.KeyDown, "c"}, {fluidui.KeyDown, "c"}, {fluidui.KeyUp, "a"}, {fluidui.KeyUp, "a"}, {fluidui.KeyEnd, "c"}, {fluidui.KeyHome, "a"},
	} {
		if err := native.UI.KeyDownWithModifiers(step.key, fluidui.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		settle()
		if got := m.current.Get().ID; got != step.want {
			t.Fatalf("after %v the record chosen is %q, want %q", step.key, got, step.want)
		}
	}
	// Choosing a record in Go chooses its row.
	m.current.Set(rowNote{"c", "Third", 3})
	settle()
	focused := native.UI.Focused()
	if err := native.UI.KeyDownWithModifiers(fluidui.KeyUp, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	settle()
	if got := m.current.Get().ID; got != "a" {
		t.Fatalf("Up from the row chosen in Go (focus on %q) chose %q", focused, got)
	}
}
