package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// stockViews is the slice of a Constructor database app on wails' data model, which
// pkg/fluidui/view/datasource builds and runs.
const stockViews = "../../../pkg/fluidui/view/datasource/testdata/stock/views"

// tableShown reads what a table on the canvas shows, row by row, the heading first.
func tableShown(e *Editor, table string) [][]string {
	var shown [][]string
	for row := 0; ; row++ {
		var cells []string
		for col := 0; ; col++ {
			found := ""
			for id, w := range e.canvasNodes {
				if strings.Contains(id, viewdoc.WidgetID(table)) && strings.HasSuffix(id, fmt.Sprintf("::row%d::cell%d", row, col)) {
					found = w.Text
				}
			}
			if found == "" && col > 0 && !slices.ContainsFunc(cellIDs(e, table), func(id string) bool { return strings.HasSuffix(id, fmt.Sprintf("::row%d::cell%d", row, col)) }) {
				break
			}
			if col == 0 && !slices.ContainsFunc(cellIDs(e, table), func(id string) bool { return strings.HasSuffix(id, fmt.Sprintf("::row%d::cell0", row)) }) {
				return shown
			}
			cells = append(cells, found)
		}
		shown = append(shown, cells)
	}
}

func cellIDs(e *Editor, table string) []string {
	var ids []string
	for id := range e.canvasNodes {
		if strings.Contains(id, viewdoc.WidgetID(table)) && strings.Contains(id, "::cell") {
			ids = append(ids, id)
		}
	}
	return ids
}

// Opening a project whose Table is bound to a data-source shows the data file's
// samples, their computed values worked out, in the data-source's order: what the
// application shows once it has seeded its table. Preview shows the same.
func TestTheCanvasShowsADataFilesSamples(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(stockViews)); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(dir, "stock"+viewdoc.ViewFileSuffix)
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(dir, "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(dir)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	want := [][]string{
		{"Name", "Qty", "Price", "Value"},
		{"Cable", "12", "£4.50", "£54.00"},
		{"Hub", "0", "£32.00", "£0.00"},
		{"Mouse", "3", "£19.99", "£59.97"},
	}
	if got := tableShown(e, "products_table"); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", got, want)
	}
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	if got := tableShown(e, "products_table"); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("Preview shows %v, want %v", got, want)
	}
	for _, issue := range e.Issues {
		t.Errorf("the canvas has a note: %s %s: %s", issue.NodeID, issue.Property, issue.Message)
	}
}
