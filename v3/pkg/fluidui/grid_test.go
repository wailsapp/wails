package fluidui

import (
	"encoding/json"
	"math"
	"testing"
)

func gridTestApp(t *testing.T, e Element, width, height float64) *UI {
	t.Helper()
	app := NewUI()
	app.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text)) * 8, 20 }
	if err := app.AddTree(e); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestGridTracksSpansPercentagesAndResize(t *testing.T) {
	grid := idNewGrid("grid", GridStyle{Columns: []GridTrack{FixedTrack(80), FractionTrack(1), FractionTrack(2)}, Rows: []GridTrack{FixedTrack(30), FixedTrack(50)}},
		idNewLabel("label", "Name"),
		idNewInput("input", InputProps{Value: "unchanged"}).InGrid(GridCell{ColumnSpan: 2}).Width(Percent(50)),
		idNewLabel("footer", "Footer").InGrid(GridCell{ColumnSpan: -1}),
	).Gap(10)
	app := gridTestApp(t, grid, 400, 150)
	checkRect(t, app, "label", Rect{0, 0, 80, 30})
	checkRect(t, app, "input", Rect{90, 0, 155, 30})
	checkRect(t, app, "footer", Rect{0, 40, 400, 50})
	if err := app.Layout(Rect{W: 700, H: 150}); err != nil {
		t.Fatal(err)
	}
	checkRect(t, app, "input", Rect{90, 0, 305, 30})
	if app.byID["input"].Text != "unchanged" {
		t.Fatal("resize replaced input state")
	}
}

func TestGridExplicitReservationAndSparseDensePlacement(t *testing.T) {
	build := func(dense bool) Element {
		return idNewGrid("grid", GridStyle{Columns: []GridTrack{FractionTrack(1), FractionTrack(1), FractionTrack(1)}, AutoRow: FixedTrack(20), Dense: dense},
			idNewLabel("first", "A").InGrid(GridCell{ColumnSpan: 2}),
			idNewLabel("wide", "B").InGrid(GridCell{ColumnSpan: 2}),
			idNewLabel("small", "C"),
			idNewLabel("explicit", "D").InGrid(GridCell{Column: 3, Row: 2}),
		)
	}
	sparse := gridTestApp(t, build(false), 300, 100)
	checkRect(t, sparse, "small", Rect{0, 40, 100, 20})
	dense := gridTestApp(t, build(true), 300, 100)
	checkRect(t, dense, "small", Rect{200, 0, 100, 20})
	checkRect(t, dense, "explicit", Rect{200, 20, 100, 20})
}

func TestGridIntrinsicRowsNestedWrappingAndRTL(t *testing.T) {
	text := idNewTypography("prose", "one two three four five six seven eight", TypographyProps{})
	grid := idNewGrid("grid", GridStyle{Columns: []GridTrack{ContentTrack(), FractionTrack(1)}}, idNewLabel("label", "Label"), text).Gap(8).Align(AlignStart)
	grid.Widget.Direction = RightToLeft
	app := gridTestApp(t, idFlexColumn("root", grid).Align(AlignStretch), 240, 500)
	g := app.byID["grid"]
	prose := app.byID["prose"]
	label := app.byID["label"]
	if g.Bounds.H <= 28 || g.Bounds.H >= 500 {
		t.Fatalf("automatic height did not follow wrapped content: %v", g.Bounds)
	}
	if label.Bounds.X != 200 || prose.Bounds.X != 0 || prose.Bounds.W != 192 {
		t.Fatalf("RTL cells: label=%v prose=%v", label.Bounds, prose.Bounds)
	}
	if err := app.Layout(Rect{W: 400, H: 500}); err != nil {
		t.Fatal(err)
	}
	if prose.Bounds.W != 352 {
		t.Fatalf("responsive width=%v", prose.Bounds)
	}
}

func TestGridAlignmentMarginsAndFractionMinimums(t *testing.T) {
	child := idNewLabel("child", "X").Size(20, 10).Margin(3, 4).InGrid(GridCell{Column: 2, JustifySelf: AlignEnd}).AlignSelf(AlignCenter)
	app := gridTestApp(t, idNewGrid("grid", GridStyle{Columns: []GridTrack{MinTrack(120, FractionTrack(1)), FractionTrack(3)}, Rows: []GridTrack{FractionTrack(1)}}, child), 200, 80)
	checkRect(t, app, "child", Rect{176, 35, 20, 10})
	app.byID["child"].Flex.AutoMargin = AutoLeft | AutoRight
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	checkRect(t, app, "child", Rect{150, 35, 20, 10})
}

func TestGridMorphCaptureAndValidation(t *testing.T) {
	app := gridTestApp(t, idNewGrid("grid", GridStyle{Columns: []GridTrack{FractionTrack(1), FractionTrack(1)}}, idNewLabel("a", "A"), idNewLabel("b", "B")), 240, 80)
	a, err := app.CaptureComponentMorph("grid")
	if err != nil {
		t.Fatal(err)
	}
	app.byID["grid"].Grid.Columns[0] = FixedTrack(40)
	app.byID["a"].GridCell = GridCell{Column: 2, Row: 1}
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var restored ComponentMorph
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if err = app.MorphComponent("grid", restored, Transition{}); err != nil {
		t.Fatal(err)
	}
	checkRect(t, app, "a", Rect{0, 0, 120, 80})
	if a.Parts[0].Grid.Columns[0].Kind != GridFraction {
		t.Fatal("snapshot aliased tracks")
	}
	bad := a.Clone()
	bad.Parts[0].Grid.Columns[0].Value = math.NaN()
	if err = app.MorphComponent("grid", bad, Transition{}); err == nil {
		t.Fatal("invalid snapshot accepted")
	}
	for _, cell := range []GridCell{{Column: -1}, {Column: 4096, ColumnSpan: 2}, {RowSpan: -2}} {
		badApp := NewUI()
		if err = badApp.AddTree(idNewLabel("bad", "bad").InGrid(cell)); err == nil {
			t.Fatalf("invalid cell accepted: %+v", cell)
		}
	}
}
