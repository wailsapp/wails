package datasource_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// linesShown are the products the lines table of the orders view shows, top down.
func (w *window) linesShown() []string {
	type shown struct {
		y       float64
		product string
	}
	var rows []shown
	for slot := 0; ; slot++ {
		row, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:row", viewdoc.WidgetID("lines_table"), slot))
		if !found {
			break
		}
		if !w.host.Visible(row.ID) {
			continue
		}
		cell, _ := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell0", viewdoc.WidgetID("lines_table"), slot))
		bounds, _ := w.host.Bounds(row.ID)
		rows = append(rows, shown{bounds.Y, cell.Text})
	}
	slices.SortStableFunc(rows, func(a, b shown) int { return cmp.Compare(a.y, b.y) })
	products := make([]string, len(rows))
	for i, row := range rows {
		products[i] = row.product
	}
	return products
}

// linesSaid is what the lines table says in place of rows, if it shows it.
func (w *window) linesSaid() string {
	said, found := w.host.Lookup(viewdoc.WidgetID("lines_table") + "::empty")
	if !found || !w.host.Visible(said.ID) {
		return ""
	}
	return said.Text
}

// linesCounted is what the stat of the lines of the order chosen shows, and what it
// says beneath that.
func (w *window) linesCounted() (value, said string) {
	shown, _ := w.host.Lookup(viewdoc.WidgetID("lines_count") + "::value")
	if hint, found := w.host.Lookup(viewdoc.WidgetID("lines_count") + "::empty"); found {
		said = hint.Text
	}
	if shown == nil {
		return "", said
	}
	return shown.Text, said
}

// A data-source can follow another: the orders view's orderLines follows orders, whose
// current record the orders table chooses. Until an order is chosen the lines table
// says what to choose, as the canvas does; choosing one shows its lines, and choosing
// another shows its, at the pitch the canvas draws them at in Preview for that order.
func TestALinesTableFollowsTheOrderChosen(t *testing.T) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated structs", false: "types made from the files"}[generated], func(t *testing.T) {
			db := database(t, filepath.Join(t.TempDir(), "orders.db"))
			w := ordersWindow(t, db, generated)
			w.until("the seeded orders", func() bool { return len(w.ordersRows()) == 2 })
			w.until("the prompt to choose an order", func() bool { return w.linesSaid() == "Choose an order" })
			if shown := w.linesShown(); len(shown) != 0 {
				t.Fatalf("with no order chosen the lines table shows %v", shown)
			}
			if value, said := w.linesCounted(); value != viewdoc.StatWaiting || said != "Choose an order" {
				t.Fatalf("with no order chosen the stat of its lines shows %q and says %q", value, said)
			}

			w.pressCell("orders_table", 1, 0)
			w.until("A-101's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Mouse"}) })
			if said := w.linesSaid(); said != "" {
				t.Fatalf("with an order chosen the lines table still says %q", said)
			}
			w.until("the stat of A-101's lines", func() bool { value, said := w.linesCounted(); return value == "1" && said == "" })
			w.pressCell("orders_table", 0, 0)
			w.until("A-100's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Cable", "Hub"}) })

			app := w.rowsInApp("lines_table")
			canvas := linesOnCanvas(t, "o1")
			if len(app.Tops) != 2 || len(canvas.Tops) != 2 {
				t.Fatalf("the app shows %d of A-100's lines and the canvas %d", len(app.Tops), len(canvas.Tops))
			}
			if a, c := app.Tops[1]-app.Tops[0], canvas.Tops[1]-canvas.Tops[0]; math.Abs(a-c) > 0.5 || math.Abs(app.Height-canvas.Height) > 0.5 {
				t.Errorf("lines %.1f px tall %.1f px apart in the app, %.1f px tall %.1f px apart on the canvas", app.Height, a, canvas.Height, c)
			}
		})
	}
}

// A line added from Go to the order chosen joins the lines that follow it, and one
// moved to the other order leaves them.
func TestTheLinesFollowingAnOrderFollowItsLines(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindow(t, db, true)
	w.until("the seeded orders", func() bool { return len(w.ordersRows()) == 2 })
	w.pressCell("orders_table", 0, 0)
	w.until("A-100's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Cable", "Hub"}) })
	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	_, err = lines.Save(orderLine{ID: "l9", Order: "o1", Product: "Adapter", Qty: 1, Price: 3})
	must(t, err)
	w.until("the line added", func() bool { return slices.Equal(w.linesShown(), []string{"Adapter", "Cable", "Hub"}) })
	hub, err := lines.Get("l2")
	must(t, err)
	hub.Order = "o2"
	_, err = lines.Save(hub)
	must(t, err)
	w.until("the line moved away", func() bool { return slices.Equal(w.linesShown(), []string{"Adapter", "Cable"}) })
}

// linesOnCanvas is where the canvas draws the lines table in Preview with the order
// of key chosen, as a window as large as the running view's.
func linesOnCanvas(t *testing.T, key string) rowTops {
	t.Helper()
	files := os.DirFS(filepath.Join(orders, "views"))
	content, err := fs.ReadFile(files, "orders.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	window := project.Windows[0]
	paths, err := fs.Glob(files, "data/*.data.json")
	must(t, err)
	var objects []*dataobject.Object
	for _, path := range paths {
		content, err := fs.ReadFile(files, path)
		must(t, err)
		object, err := dataobject.Parse(strings.TrimSuffix(filepath.Base(path), dataobject.Extension), content)
		must(t, err)
		objects = append(objects, object)
	}
	memory, err := datalogic.NewSampleMemory(objects...)
	must(t, err)
	current := map[string]map[string]any{"orders": memory.Find("order", key)}
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: memory.ViewRowsFor(window.Root, current), Waiting: memory.ViewWaiting(window.Root, current),
		Expressions: datalogic.Expressions{}, Now: time.Now}
	widgets, _, err := viewdoc.BuildWidgetsWithOptions(window, "", options)
	must(t, err)
	canvas := fluidui.NewUI()
	t.Cleanup(canvas.Close)
	renderer, err := testrender.New(600, 560, 1, fluidui.NeutralLight())
	must(t, err)
	t.Cleanup(func() { renderer.Close() })
	canvas.MeasureWidget = renderer.MeasureWidget
	must(t, canvas.AddWidgets(widgets...))
	must(t, canvas.Layout(fluidui.Rect{W: 600, H: 560}))
	var shown rowTops
	for row := 1; ; row++ {
		w, found := canvas.Lookup(fmt.Sprintf("%s::row%d", viewdoc.WidgetID("lines_table"), row))
		if !found {
			break
		}
		bounds, _ := canvas.Bounds(w.ID)
		shown.Tops, shown.Height = append(shown.Tops, bounds.Y), bounds.H
	}
	return shown
}

// The canvas has nothing chosen: a following source shows none of its records, and the
// views of it say what to choose, as the app does when it opens.
func TestTheCanvasShowsAFollowingSourceWaiting(t *testing.T) {
	files := os.DirFS(filepath.Join(orders, "views"))
	content, err := fs.ReadFile(files, "orders.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	root := project.Windows[0].Root
	rows := datalogic.PreviewRows(files, ".", root)
	if shown, ok := rows["orderLines.rows"]; !ok || len(shown) != 0 {
		t.Fatalf("the canvas shows the following lines as %v", shown)
	}
	if len(rows["lines.rows"]) != 3 {
		t.Fatalf("the lines that follow nothing show %d", len(rows["lines.rows"]))
	}
	waiting := datalogic.PreviewWaiting(files, ".", root)
	if got := waiting["orderLines.rows"]; got != "Choose an order" || len(waiting) != 1 {
		t.Fatalf("the canvas says %v while nothing is chosen", waiting)
	}
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: rows, Waiting: waiting, Expressions: datalogic.Expressions{}, Now: time.Now}
	widgets, _, err := viewdoc.BuildWidgetsWithOptions(project.Windows[0], "", options)
	must(t, err)
	said := ""
	for _, widget := range widgets {
		if widget.ID == viewdoc.WidgetID("lines_table")+"::empty" {
			said = widget.Text
		}
	}
	if said != "Choose an order" {
		t.Fatalf("the canvas's lines table says %q", said)
	}
}
