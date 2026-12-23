package fluidui

import (
	"math"
	"testing"
)

func TestFlexAndGridAlignRealTextBaselines(t *testing.T) {
	for _, grid := range []bool{false, true} {
		large := idNewTypography("large", "Heading", TypographyProps{Style: Heading1})
		small := idNewLabel("small", "unit").Size(40, 20)
		box := idNewFlex("box", FlexStyle{Width: Px(10), Height: Px(10)})
		var parent Element
		if grid {
			parent = idNewGrid("row", GridStyle{Columns: []GridTrack{ContentTrack(), ContentTrack(), ContentTrack()}}, large, small, box).Align(AlignBaseline).Height(Px(60))
		} else {
			parent = idFlexRow("row", large, small, box).Align(AlignBaseline).Height(Px(60))
		}
		app := NewUI()
		// Deliberately not 80% of the em: prove layout uses host metrics.
		app.MeasureTextBaseline = func(_ FontFamily, size float64, _ int, line float64) float64 { return line*.5 + size*.3 }
		app.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text)) * 8, 20 }
		if err := app.AddTree(parent); err != nil {
			t.Fatal(err)
		}
		if err := app.Layout(Rect{W: 500, H: 100}); err != nil {
			t.Fatal(err)
		}
		first := app.byID["large"]
		want := first.Bounds.Y + app.widgetBaseline(first, first.Bounds.W, first.Bounds.H)
		for _, id := range []string{"small", "box"} {
			w := app.byID[id]
			got := w.Bounds.Y + app.widgetBaseline(w, w.Bounds.W, w.Bounds.H)
			if math.Abs(got-want) > 1e-7 {
				t.Fatalf("grid=%t %s baseline %g != %g", grid, id, got, want)
			}
		}
	}
}

func TestBaselineContainerAndMarginsContributeToIntrinsicHeight(t *testing.T) {
	child := idNewLabel("nested-label", "Text").Size(40, 20)
	container := idFlexColumn("nested", child).Padding(5, 0, 7, 0).NoShrink()
	a := idNewLabel("label", "A").Size(40, 30).Margin(8, 0, 4, 0)
	row := idFlexRow("row", container, a).Align(AlignBaseline)
	app := gridTestApp(t, idFlexColumn("outer", row), 300, 200)
	left, right := app.byID["nested"], app.byID["label"]
	if b1, b2 := left.Bounds.Y+app.widgetBaseline(left, left.Bounds.W, left.Bounds.H), right.Bounds.Y+app.widgetBaseline(right, right.Bounds.W, right.Bounds.H); b1 != b2 {
		t.Fatalf("nested baseline %g != %g", b1, b2)
	}
	if app.byID["row"].Bounds.H < right.Bounds.Y+right.Bounds.H+4 {
		t.Fatalf("baseline clipped row=%v right=%v left=%v", app.byID["row"].Bounds, right.Bounds, left.Bounds)
	}
}
