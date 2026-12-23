package gallery

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDashboardTasksKeepReadableAlignedColumns(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		d.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*7 + 32, 32 }
		for _, width := range []float64{320, 412, 680, 1440, 412} {
			if err := d.UI.Layout(fluidui.Rect{W: width, H: 960}); err != nil {
				t.Fatal(err)
			}
			assertDashboardTaskGeometry(t, d.UI, width)
		}
	}
}

func assertDashboardTaskGeometry(t *testing.T, view *fluidui.UI, width float64) {
	t.Helper()
	header, _ := view.Bounds("tasks-header")
	rows, _ := view.Bounds("tasks-rows")
	name, assignee, progress, due, status := taskColumns(rows.W)
	// The name needs room for the longest task; two avatars require
	// 34px, and the date heading needs room independently of Status.
	if name-24 < 120 || progress-assignee < 42 || status-due < 50 || rows.W-status < 90 {
		t.Fatalf("task columns crush their contents at %g: %+v", width, rows)
	}
	if header.X != rows.X || header.W != rows.W || rows.Y < header.Y+header.H {
		t.Fatalf("header and rows do not align: %+v %+v", header, rows)
	}
	viewport, ok := view.Bounds("tasks-table-scroll")
	footer, _ := view.Bounds("tasks-footer")
	card, _ := view.Bounds("tasks")
	if card.X < 0 || card.X+card.W > width {
		t.Fatalf("task card overflows viewport %g: %+v", width, card)
	}
	for _, id := range []string{"tasks-title", "tasks-tabs", "tasks-accept", "tasks-reject", "tasks-footer-count", "tasks-prev", "tasks-next"} {
		b, _ := view.Bounds(id)
		if b.X < card.X || b.X+b.W > card.X+card.W || b.Y < card.Y || b.Y+b.H > card.Y+card.H {
			t.Fatalf("%s overflows card at %g: %+v card=%+v", id, width, b, card)
		}
	}
	if !ok || rows.Y+rows.H > viewport.Y+viewport.H-8 || viewport.Y+viewport.H > footer.Y {
		t.Fatalf("table or scrollbar crowds footer: rows=%+v viewport=%+v footer=%+v", rows, viewport, footer)
	}
	if err := view.ScrollTo("tasks-table-scroll", 10000, 0); err != nil {
		t.Fatal(err)
	}
	endHeader, _ := view.Bounds("tasks-header")
	endRows, _ := view.Bounds("tasks-rows")
	if math.Abs(endRows.X+endRows.W-viewport.X-viewport.W) > .01 || endHeader.X != endRows.X {
		t.Fatalf("last column cannot be reached with aligned header: %+v %+v", endHeader, endRows)
	}
	if after, _ := view.Bounds("tasks-footer"); after != footer {
		t.Fatal("table scroll moved footer")
	}
}

func TestDashboardTaskScrollKeepsGalleryWheelPolicy(t *testing.T) {
	d := wheelGallery(t)
	if err := d.UI.Layout(fluidui.Rect{W: 412, H: 960}); err != nil {
		t.Fatal(err)
	}
	if err := d.ShowGallerySection("tasks"); err != nil {
		t.Fatal(err)
	}
	viewport, ok := d.UI.Bounds("tasks-table-scroll")
	if !ok {
		t.Fatal("missing horizontal task viewport")
	}
	x, y := viewport.X+viewport.W/2, viewport.Y+viewport.H/2
	d.UI.Wheel(x, y, 80, 0)
	state, _ := d.UI.ScrollState("tasks-table-scroll")
	if state.Offset.X != 0 {
		t.Fatal("hover stole unfocused horizontal wheel")
	}
	if !d.UI.FocusWidget("tasks-table-scroll") {
		t.Fatal("task viewport cannot receive keyboard focus")
	}
	d.UI.Wheel(x, y, 80, 0)
	state, _ = d.UI.ScrollState("tasks-table-scroll")
	if state.Offset.X <= 0 {
		t.Fatal("focused horizontal wheel did not move table")
	}
	before, _ := d.UI.ScrollState("gallery")
	d.UI.Wheel(x, y, 0, 40)
	after, _ := d.UI.ScrollState("gallery")
	if after.Offset.Y <= before.Offset.Y {
		t.Fatal("task table trapped vertical page scrolling")
	}
}

func TestDashboardTaskColumnsFollowTextScale(t *testing.T) {
	d := wheelGallery(t)
	if err := d.UI.Layout(fluidui.Rect{W: 412, H: 960}); err != nil {
		t.Fatal(err)
	}
	before, _ := d.UI.Bounds("tasks-rows")
	if err := d.UI.SetTextScale(1.5); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 412, H: 960}); err != nil {
		t.Fatal(err)
	}
	after, _ := d.UI.Bounds("tasks-rows")
	if after.W < before.W*1.5 {
		t.Fatalf("larger text crushes task columns: %g -> %g", before.W, after.W)
	}
}
