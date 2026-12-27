package constructor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openPreviewOrders opens the orders slice, whose lines table follows the order chosen
// in its orders table, in Preview.
func openPreviewOrders(t *testing.T) *Editor {
	t.Helper()
	views := copyFolder(t, filepath.Join("..", "..", "..", "pkg", "fluidui", "view", "datasource", "testdata", "orders", "views"))
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "orders"+viewdoc.ViewFileSuffix)
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(views)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	pressWidget(t, e, "editor:preview")
	if !e.Preview || !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	return e
}

// canvasSays is what a canvas table says in place of its rows, if it says anything.
func canvasSays(e *Editor, table string) string {
	if w, ok := e.UI.Lookup(viewdoc.WidgetID(table) + "::empty"); ok {
		return w.Text
	}
	return ""
}

// In Preview a row pressed in a table whose selected row is bound chooses its record,
// as the app does: the lines table, which follows the orders, says what to choose
// until an order is chosen, then shows that order's lines, and another's when another
// is. Preview runs objects that read through references, and adds up their records:
// the orders show their customers and totals as the app does.
func TestPreviewShowsTheLinesOfTheOrderChosen(t *testing.T) {
	e := openPreviewOrders(t)
	if got, want := titles(e, "orders_table"), []string{"A-100 | Acme | Gold | 2 | 41", "A-101 | Globex | Silver | 1 | 59.97"}; !slices.Equal(got, want) {
		t.Fatalf("Preview shows the orders as %v, want %v", got, want)
	}
	if said := canvasSays(e, "lines_table"); said != "Choose an order" {
		t.Fatalf("with no order chosen the lines table says %q and shows %v", said, titles(e, "lines_table"))
	}
	previewClick(t, e, viewdoc.WidgetID("orders_table")+"::row2::cell0")
	if got := titles(e, "lines_table"); !slices.Equal(got, []string{"Mouse | 3 | 19.99 | 59.97"}) {
		t.Fatalf("with A-101 chosen the lines table shows %v; status %q", got, e.Status)
	}
	if said := canvasSays(e, "lines_table"); said != "" {
		t.Fatalf("with an order chosen the lines table still says %q", said)
	}
	previewClick(t, e, viewdoc.WidgetID("orders_table")+"::row1::cell1")
	if got := titles(e, "lines_table"); !slices.Equal(got, []string{"Cable | 2 | 4.5 | 9", "Hub | 1 | 32 | 32"}) {
		t.Fatalf("with A-100 chosen the lines table shows %v", got)
	}
}
