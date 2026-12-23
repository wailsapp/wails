package fluidui

import (
	"fmt"
	"testing"
)

func nestedMeasurementFixture(t *testing.T) (*UI, *Widget, *int) {
	t.Helper()
	app := NewUI()
	calls := new(int)
	app.MeasureWidget = func(*Widget) (float64, float64) { *calls++; return 50, 20 }
	tree := idButton("leaf", "sample")
	for i := 0; i < 7; i++ {
		tree = idFlexColumn(fmt.Sprintf("level-%d", i), tree)
	}
	if err := app.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	root, _ := app.Lookup("level-6")
	return app, root, calls
}

func TestFlexMeasurementMemoIsScopedToOneQuery(t *testing.T) {
	app, root, calls := nestedMeasurementFixture(t)
	width, height := app.intrinsic(root, 500, 300)
	if width != 50 || height != 20 {
		t.Fatalf("intrinsic = %v,%v", width, height)
	}
	if *calls > 32 {
		t.Fatalf("repeated nested measurements: %d", *calls)
	}
	if app.flexMeasureCache != nil {
		t.Fatal("measurement cache leaked out of query")
	}
	*calls = 0
	leaf, _ := app.Lookup("leaf")
	leaf.Flex = &FlexStyle{Width: Px(80), Height: Px(30)}
	width, height = app.intrinsic(root, 500, 300)
	if width != 80 || height != 30 {
		t.Fatalf("nextquery ignored style mutation: %v,%v", width, height)
	}
	leaf.Parent = ""
	width, height = app.intrinsic(root, 500, 300)
	if width != 0 || height != 0 {
		t.Fatalf("nextquery ignored reparent: %v,%v", width, height)
	}
}

func TestFlexMeasurementMemoKeepsFinalComponentGeometry(t *testing.T) {
	app := NewUI()
	measuredWidth := 0.
	content := idText("wrapped", "Words wrap at the final width")
	content.Widget.component = &componentHooks{measure: func(_ *UI, _ *Widget, width, _ float64) (float64, float64) {
		measuredWidth = width
		return width, 12000 / width
	}}
	root := idFlexColumn("root", idFlexColumn("wrapper", content))
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{500, 200, 500} {
		if err := app.Layout(Rect{W: width, H: 300}); err != nil {
			t.Fatal(err)
		}
		leaf, _ := app.Lookup("wrapped")
		if measuredWidth != leaf.Bounds.W || leaf.Bounds.H != 12000/width {
			t.Fatalf("width %v: measured=%v bounds=%+v", width, measuredWidth, leaf.Bounds)
		}
		if app.flexMeasureCache != nil {
			t.Fatal("measurement cache leaked out of layout")
		}
	}
}

func TestFlexLayoutRechecksMeasurementAndVisibility(t *testing.T) {
	app, _, _ := nestedMeasurementFixture(t)
	layoutAt(t, app, 500, 300)
	// Public fields and external measurement state can change between layouts.
	leaf := app.byID["leaf"]
	leaf.Flex = &FlexStyle{AlignSelf: AlignStart}
	app.MeasureWidget = func(*Widget) (float64, float64) { return 90, 40 }
	layoutAt(t, app, 500, 300)
	if leaf.Bounds.W != 90 || leaf.Bounds.H != 40 {
		t.Fatalf("layout reused stale measurements: %+v", leaf.Bounds)
	}
	leaf.Hidden = true
	layoutAt(t, app, 500, 300)
	if app.byID["level-0"].Bounds.H != 0 {
		t.Fatal("layout reused measurements of a hidden child")
	}
}
