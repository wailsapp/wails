package constructor

import (
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// libraryCells is how many cells each of the Library's rows has, section by section.
func libraryCells(e *Editor) [][]int {
	var sections [][]int
	for _, section := range []string{"project", "layout", "text", "inputs", "display", "wails"} {
		var rows []int
		for n := 0; ; n++ {
			row := fmt.Sprintf("palette:section:%s:content:row:%d", section, n)
			if _, ok := e.UI.Lookup(row); !ok {
				break
			}
			cells := 0
			for _, w := range e.widgetsUnder(row) {
				if w.ID != row+":space" {
					cells++
				}
			}
			rows = append(rows, cells)
		}
		if rows != nil {
			sections = append(sections, rows)
		}
	}
	return sections
}

// From the first frame, before any text is measured, and after, the Library is an even
// grid: every row full but a section's last, none left to a label's length.
func TestTheLibraryIsAnEvenGridFromTheFirstFrame(t *testing.T) {
	e := chromeEditor(t)
	check := func(when string) {
		t.Helper()
		sections := libraryCells(e)
		if len(sections) == 0 {
			t.Fatalf("%s: no Library rows", when)
		}
		for _, rows := range sections {
			for i, cells := range rows[:len(rows)-1] {
				if cells != 2 {
					t.Fatalf("%s: row %d of %v has %d cells, want 2", when, i, rows, cells)
				}
			}
		}
	}
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	check("before measuring")
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*9 + 24, 30 }
	e.Tick()
	e.Tick()
	check("measured")
}

// widgetsUnder is the Library's cells in a row: palette cells whose parent it is.
func (e *Editor) widgetsUnder(row string) []*fluidui.Widget {
	var cells []*fluidui.Widget
	for _, spec := range e.paletteMatches("") {
		if w, ok := e.UI.Lookup(paletteCell + spec.Type); ok && w.Parent == row {
			cells = append(cells, w)
		}
	}
	return cells
}

// chooseLibraryView chooses what the Library shows in its header's drop-down.
func chooseLibraryView(t *testing.T, e *Editor, view string) {
	t.Helper()
	w := e.widgets[panelViewID("library")]
	if w == nil {
		t.Fatal("the Library has no view in its header")
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, Value: view})
	e.Tick()
}
