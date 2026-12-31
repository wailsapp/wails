package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A preview that runs a view's data hears which row and button each row button of a
// bound table is, so Preview's buttons do what the built app's do. The design says
// nothing of them.
func TestAPreviewHearsWhichRowButtonIsWhich(t *testing.T) {
	table := tableNode(t, `{"columns": ["Name"], "rowDelete": true, "rowActions": ["Mark done"]}`)
	rows := map[string][]map[string]string{"products.rows": {{"id": "1", "name": "Bolt"}, {"id": "2", "name": "Nut"}}}
	type press struct {
		rows, row, button string
	}
	heard := map[string]press{}
	options := func(design bool) RenderOptions {
		theme := fluidui.NeutralLight()
		return RenderOptions{Design: design, SampleRows: true, Theme: &theme, BoundRows: rows,
			RowButtons: func(id, name string, row map[string]string, button RowButton) {
				heard[id] = press{name, row["name"], button.ID}
			}}
	}
	if _, _, err := BuildWidgetsWithOptions(&Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{table}}}, "", options(true)); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 0 {
		t.Fatalf("the design said what a row button is: %v", heard)
	}
	widgets, _, err := BuildWidgetsWithOptions(&Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{table}}}, "", options(false))
	if err != nil {
		t.Fatal(err)
	}
	id := WidgetID("stock") + "::row2::button-" + RowDelete
	if len(heard) != 4 || heard[id] != (press{"products.rows", "Nut", RowDelete}) {
		t.Fatalf("heard = %v", heard)
	}
	for _, w := range widgets {
		if w.ID == id && w.Kind == fluidui.ButtonKind {
			return
		}
	}
	t.Fatalf("no button %s", id)
}
