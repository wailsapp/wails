package fluidui

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

func withHeightBound(bound bool, run func()) {
	previous := heightBound
	heightBound = bound
	defer func() { heightBound = previous }()
	run()
}

func heightFreeRects(ui *UI) map[string]Rect {
	rects := make(map[string]Rect, len(ui.widgets))
	for _, w := range ui.widgets {
		rects[w.ID] = w.Bounds
	}
	return rects
}

// heightFreeRandomTree adds a random tree with everything that makes a size
// depend on the height offered (percentage heights, minimums, maximums and
// bases, aspect ratios, wrapping columns, components and grids measuring by
// height) beside what does not (wrapped text, pixel heights), and scroll
// areas, which measure their content unbounded and lay it out at the height
// measuring gave.
func heightFreeRandomTree(t *testing.T, ui *UI, rng *rand.Rand) {
	t.Helper()
	count := 0
	heightLength := func() Length {
		switch rng.Intn(6) {
		case 0:
			return Px(float64(20 + rng.Intn(120)))
		case 1:
			return Percent(float64(10 + rng.Intn(90)))
		case 2:
			return TextPx(float64(20 + rng.Intn(60)))
		}
		return Length{}
	}
	var add func(parent string, depth int)
	add = func(parent string, depth int) {
		count++
		id := fmt.Sprintf("w%d", count)
		style := &FlexStyle{
			Direction:  []FlexDirection{Row, Column, Row, Column, RowReverse, ColumnReverse}[rng.Intn(6)],
			Gap:        float64(rng.Intn(3) * 6),
			Padding:    AllEdges(float64(rng.Intn(3) * 4)),
			Grow:       float64(rng.Intn(3)),
			Shrink:     float64(rng.Intn(3)),
			Justify:    []FlexJustify{JustifyStart, JustifyCenter, SpaceBetween}[rng.Intn(3)],
			AlignItems: []FlexAlign{AlignAuto, AlignStart, AlignCenter, AlignStretch, AlignBaseline}[rng.Intn(5)],
		}
		if rng.Intn(3) == 0 {
			style.Height = heightLength()
		}
		if rng.Intn(8) == 0 {
			style.MinHeight = heightLength()
		}
		if rng.Intn(8) == 0 {
			style.MaxHeight = heightLength()
		}
		if rng.Intn(8) == 0 {
			style.Basis = heightLength()
		}
		if rng.Intn(5) == 0 {
			style.Width = []Length{Px(float64(40 + rng.Intn(400))), Percent(float64(20 + rng.Intn(80)))}[rng.Intn(2)]
		}
		if rng.Intn(14) == 0 {
			style.AspectRatio = []float64{1, 1.5, .75}[rng.Intn(3)]
		}
		if rng.Intn(5) == 0 {
			style.Wrap = Wrap
		}
		leaf := depth >= 5 || depth > 1 && rng.Intn(3) == 0
		w := &Widget{ID: id, Parent: parent, Kind: FlexKind, Flex: style}
		if leaf {
			w.Kind = []Kind{TextKind, ButtonKind, InputKind, BadgeKind}[rng.Intn(4)]
			w.Text = []string{"Save", "A longer label that wraps", "Total spent this month", "OK", "Settings and preferences for everyone"}[rng.Intn(5)]
		}
		scroller := !leaf && depth > 0 && rng.Intn(4) == 0
		if scroller {
			w.Kind, w.Bounds = ScrollAreaKind, Rect{W: 320, H: 40}
		}
		if !leaf && !scroller && rng.Intn(12) == 0 {
			w.Grid = &GridStyle{Columns: []GridTrack{FractionTrack(1), FractionTrack(1)}, Rows: []GridTrack{FractionTrack(1)}}
		}
		if depth == 0 {
			w.Flex.Height, w.Flex.MinHeight, w.Flex.MaxHeight, w.Flex.AspectRatio = Length{}, Length{}, Length{}, 0
		}
		if leaf && rng.Intn(8) == 0 {
			// A component that fills the height it is offered, up to 90.
			w.Kind, w.Text = CustomKind, ""
			w.component = &componentHooks{measure: func(_ *UI, _ *Widget, _, height float64) (float64, float64) {
				if finite(height) {
					return 60, min(height, 90)
				}
				return 60, 30
			}}
		}
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
		switch {
		case scroller:
			add(id, depth+1)
		case !leaf:
			for range 1 + rng.Intn(4) {
				add(id, depth+1)
			}
		}
	}
	add("", 0)
}

// Measuring a height-free container once, unbounded, places every widget
// where measuring it at each height offered did.
func TestHeightFreeKeepsRandomTreeRects(t *testing.T) {
	theme := NeutralLight()
	for seed := int64(1); seed <= 300; seed++ {
		lay := func(bound bool) []map[string]Rect {
			var out []map[string]Rect
			withHeightBound(bound, func() {
				r, _ := componentRenderer(t, theme)
				ui := NewUI()
				ui.SetRendererMeasurer(r)
				heightFreeRandomTree(t, ui, rand.New(rand.NewSource(seed)))
				for _, viewport := range []Rect{{W: 900, H: 700}, {W: 320, H: 480}, {W: 1440, H: 300}} {
					if err := ui.Layout(viewport); err != nil {
						t.Fatal(err)
					}
					out = append(out, heightFreeRects(ui))
				}
				ui.SetTextScale(1.5)
				if err := ui.Layout(Rect{W: 900, H: 700}); err != nil {
					t.Fatal(err)
				}
				out = append(out, heightFreeRects(ui))
			})
			return out
		}
		bound, free := lay(true), lay(false)
		for i := range bound {
			for id, want := range bound[i] {
				if got := free[i][id]; got != want {
					t.Fatalf("seed %d, layout %d: %s at %+v, measured at every height %+v", seed, i, id, got, want)
				}
			}
		}
	}
}

// heightFreeTable is a scroll area around a column of rows of text cells.
func heightFreeTable(t *testing.T, rows int, cell func(*FlexStyle)) (*UI, *int) {
	t.Helper()
	ui := NewUI()
	measures := 0
	ui.MeasureWidget = func(w *Widget) (float64, float64) {
		measures++
		return 7 * float64(len(w.Text)), 20
	}
	add := func(w *Widget) {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	add(&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}})
	add(&Widget{ID: "body", Parent: "root", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 200}, Flex: &FlexStyle{Grow: 1, Basis: Px(0)}})
	add(&Widget{ID: "rows", Parent: "body", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100)}})
	for row := range rows {
		id := fmt.Sprintf("row-%d", row)
		add(&Widget{ID: id, Parent: "rows", Kind: FlexKind, Flex: &FlexStyle{Gap: 8}})
		for column := range 4 {
			style := &FlexStyle{Grow: 1, Basis: Px(0)}
			if cell != nil {
				cell(style)
			}
			add(&Widget{ID: fmt.Sprintf("%s-%d", id, column), Parent: id, Kind: TextKind, Text: "Cell text", Flex: style})
		}
	}
	return ui, &measures
}

// A table's rows are measured once per width rather than once per height,
// and a percentage height in a cell makes its row measure by height again.
func TestHeightFreeTableMeasuresFewerTimes(t *testing.T) {
	count := func(bound bool, cell func(*FlexStyle)) int {
		n := 0
		withHeightBound(bound, func() {
			ui, measures := heightFreeTable(t, 50, cell)
			if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
				t.Fatal(err)
			}
			*measures = 0
			if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
				t.Fatal(err)
			}
			n = *measures
		})
		return n
	}
	bound, free := count(true, nil), count(false, nil)
	if free >= bound {
		t.Fatalf("height-free layout measured leaves %d times, %d measuring at every height", free, bound)
	}
	percent := func(s *FlexStyle) { s.MinHeight = Percent(50) }
	if bound, free := count(true, percent), count(false, percent); free != bound {
		t.Fatalf("a percentage minimum height measured leaves %d times, %d measuring at every height", free, bound)
	}
	t.Logf("leaf measurements a layout: %d height-free, %d at every height", free, bound)
}

// What a walk decides follows the tree: a percentage height, an aspect ratio,
// a wrapping column, a grid or a component's measure hook below a container
// makes it measure at the height offered.
func TestHeightFreeFollowsTheTree(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*Widget)
		free bool
	}{
		{"text in pixels", func(*Widget) {}, true},
		{"a text-scaled height", func(w *Widget) { w.Flex.Height = TextPx(30) }, true},
		{"a percentage height", func(w *Widget) { w.Flex.Height = Percent(50) }, false},
		{"a percentage basis", func(w *Widget) { w.Flex.Basis = Percent(50) }, false},
		{"an aspect ratio", func(w *Widget) { w.Flex.AspectRatio = 2 }, false},
		{"a measure hook", func(w *Widget) {
			w.component = &componentHooks{measure: func(*UI, *Widget, float64, float64) (float64, float64) { return 1, 1 }}
		}, false},
		{"a flex container with a measure hook", func(w *Widget) {
			w.Kind, w.Text = FlexKind, ""
			w.component = &componentHooks{measure: func(_ *UI, _ *Widget, _, height float64) (float64, float64) { return 1, height }}
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui := NewUI()
			ui.MeasureWidget = func(*Widget) (float64, float64) { return 40, 20 }
			for _, w := range []*Widget{
				{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}},
				{ID: "row", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{}},
				{ID: "leaf", Parent: "row", Kind: TextKind, Text: "x", Flex: &FlexStyle{}},
			} {
				if err := ui.Add(w); err != nil {
					t.Fatal(err)
				}
			}
			c.edit(ui.byID["leaf"])
			done := ui.beginHeightFree()
			defer done()
			ui.withChildIndex(func() {
				if got := math.IsInf(ui.flexMeasureHeight(ui.byID["row"], 300), 1); got != c.free {
					t.Fatalf("row height-free %t, want %t", got, c.free)
				}
			})
		})
	}
	ui := NewUI()
	if err := ui.Add(&Widget{ID: "column", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Wrap: Wrap}}); err != nil {
		t.Fatal(err)
	}
	done := ui.beginHeightFree()
	defer done()
	if math.IsInf(ui.flexMeasureHeight(ui.byID["column"], 300), 1) {
		t.Fatal("a wrapping column measured unbounded")
	}
}
