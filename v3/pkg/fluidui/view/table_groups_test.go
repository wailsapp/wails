//go:build !production

package view

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// tableLines lists what each line of a table shows, from the top: a group's heading
// as "## " and its label and summary, a row as its cells.
func tableLines(view *fluidui.UI, table string, columns int) []string {
	list := viewdoc.WidgetID(table) + "::rows"
	type line struct {
		y    float64
		text string
	}
	var lines []line
	for slot := 0; ; slot++ {
		prefix := fmt.Sprintf("%s:row:%d:", list, slot)
		root, found := view.Lookup(prefix + "row")
		if !found {
			break
		}
		if !view.Visible(root.ID) {
			continue // a slot the list keeps for a line it no longer has
		}
		bounds, _ := view.Bounds(root.ID)
		if group, found := view.Lookup(prefix + "group"); found {
			count, _ := view.Lookup(prefix + "count")
			lines = append(lines, line{bounds.Y, "## " + group.Text + " " + count.Text})
			continue
		}
		var cells []string
		for col := range columns {
			if cell, found := view.Lookup(fmt.Sprintf("%scell%d", prefix, col)); found {
				cells = append(cells, cell.Text)
			}
		}
		lines = append(lines, line{bounds.Y, strings.Join(cells, " ")})
	}
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(a.y, b.y) })
	shown := make([]string, len(lines))
	for i, l := range lines {
		shown[i] = l.text
	}
	return shown
}

// A grouped table follows what its rows read beyond themselves, as an ungrouped
// table's rows do: an order grouped by status keeps showing its total as its lines
// change, though nothing of the order does. A row's cells, its group's total and the
// group it falls in all follow the version, whether or not the rows themselves change.
func TestAGroupedTableFollowsWhatItsRowsReadBeyondThemselves(t *testing.T) {
	m := newRowModel()
	m.bindings = NewBindings()
	// Two rows, so that every line of the table is in view of the harness's list.
	m.items.Set([]rowNote{{"a", "First", 1}, {"b", "Second", 2}})
	extra := 1.0
	version := fluidui.NewProperty[uint64](0)
	BindSource(m.bindings, Source[rowNote]{Name: "notes", Kind: "rowNote", Shape: reflect.TypeFor[rowNote](), Rows: m.items, Current: m.current,
		New: func() error { return nil }, Save: func(rowNote) error { return nil }, Delete: func(rowNote) error { return nil },
		Computed: func(row rowNote, name string) (string, bool) {
			switch name {
			case "total":
				return fmt.Sprint(row.Words + extra), true
			case "size":
				if row.Words+extra > 2.5 {
					return "Large", true
				}
				return "Small", true
			}
			return "", false
		}, Version: version})
	table := `{"id": "notes", "type": "table", "props": {"columns": ["Title", "Total"], "rowKey": "id", "groupBy": "size", "groupTotal": "total"},
	  "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}`
	_, native := rowHarness(t, m, table)
	shows := func(when, want string) {
		t.Helper()
		native.Update()
		layOut(t, native)
		native.Update()
		if got := strings.Join(tableLines(native.UI, "notes", 2), "|"); got != want {
			t.Fatalf("%s, the table shows %q, want %q", when, got, want)
		}
	}
	shows("at first", "## Small · 1 note · 2|First 2|## Large · 1 note · 3|Second 3")

	// The rows keep their groups, and their totals and the groups' change.
	extra = 1.25
	version.Set(1)
	shows("after a change the totals read", "## Small · 1 note · 2.25|First 2.25|## Large · 1 note · 3.25|Second 3.25")

	// A row moves to the group its new value falls in.
	extra = 2
	version.Set(2)
	shows("after a change the groups read", "## Large · 2 notes · 7|First 3|Second 4")
}

// A table sorted by a value its rows read beyond themselves sorts them again when
// that changes, and shows the new values, as a table that keeps its rows' order does.
func TestASortedTableFollowsWhatItsRowsReadBeyondThemselves(t *testing.T) {
	m := newRowModel()
	m.bindings = NewBindings()
	m.items.Set([]rowNote{{"a", "First", 1}, {"b", "Second", 2}})
	extra := 0.0
	version := fluidui.NewProperty[uint64](0)
	BindSource(m.bindings, Source[rowNote]{Name: "notes", Kind: "rowNote", Shape: reflect.TypeFor[rowNote](), Rows: m.items, Current: m.current,
		New: func() error { return nil }, Save: func(rowNote) error { return nil }, Delete: func(rowNote) error { return nil },
		Computed: func(row rowNote, name string) (string, bool) {
			if name == "total" && row.ID == "a" {
				return fmt.Sprint(row.Words + extra), true
			} else if name == "total" {
				return fmt.Sprint(row.Words), true
			}
			return "", false
		}, Version: version})
	table := `{"id": "notes", "type": "table", "props": {"columns": ["Title", "Total"], "rowKey": "id", "sortBy": "total", "sortDesc": true},
	  "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}`
	_, native := rowHarness(t, m, table)
	shows := func(when, want string) {
		t.Helper()
		native.Update()
		layOut(t, native)
		native.Update()
		if got := strings.Join(tableLines(native.UI, "notes", 2), "|"); got != want {
			t.Fatalf("%s, the table shows %q, want %q", when, got, want)
		}
	}
	shows("at first", "Second 2|First 1")
	extra = 5
	version.Set(1)
	shows("after a change the order reads", "First 6|Second 2")
}
