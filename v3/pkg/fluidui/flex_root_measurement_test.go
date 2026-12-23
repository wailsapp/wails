package fluidui

import (
	"reflect"
	"testing"
)

func TestViewportRootRetainsLiveMeasurementOrder(t *testing.T) {
	app := NewUI()
	root := idFlexColumn("root", idButton("leaf", "sample"))
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	var allocatedHeights []float64
	app.MeasureWidget = func(w *Widget) (float64, float64) {
		if w.ID != "leaf" {
			t.Fatalf("unexpected measurement: %s", w.ID)
		}
		allocatedHeights = append(allocatedHeights, root.Widget.Bounds.H)
		return 50, float64(len(allocatedHeights)) * 10
	}
	if err := app.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	// The replaceable legacy measurer is live. A root's intrinsic result can
	// be discarded while its callbacks still affect the final allocation.
	if want := []float64{0, 0, 200, 200}; !reflect.DeepEqual(allocatedHeights, want) {
		t.Fatalf("measurement allocation order = %v, want %v", allocatedHeights, want)
	}
	leaf, _ := app.Lookup("leaf")
	if leaf.Bounds != (Rect{W: 400, H: 30}) {
		t.Fatalf("final measured bounds = %+v, want 400 by 30", leaf.Bounds)
	}
}
