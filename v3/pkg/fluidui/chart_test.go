package fluidui

import (
	"image/color"
	"math"
	"slices"
	"testing"
)

func chartTestOptions() ChartOptions {
	return ChartOptions{Labels: []string{"Jan", "Feb", "Mar"}, Series: []ChartSeries{
		{Key: "desktop", Label: "Desktop", Values: []float64{186, 305, 237}},
		{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120}},
	}}
}

func TestChartValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*ChartOptions)
	}{
		{"type", func(c *ChartOptions) { c.Type = "unknown" }},
		{"missing labels", func(c *ChartOptions) { c.Labels = nil }},
		{"missing series", func(c *ChartOptions) { c.Series = nil }},
		{"missing key", func(c *ChartOptions) { c.Series[0].Key = "" }},
		{"duplicate key", func(c *ChartOptions) { c.Series[1].Key = c.Series[0].Key }},
		{"unequal lengths", func(c *ChartOptions) { c.Series[1].Values = []float64{1} }},
		{"nan", func(c *ChartOptions) { c.Series[0].Values[0] = math.NaN() }},
		{"infinity", func(c *ChartOptions) { c.Series[0].Values[0] = math.Inf(1) }},
		{"domain overflow", func(c *ChartOptions) {
			c.Series[0].Values[0], c.Series[0].Values[1] = -math.MaxFloat64, math.MaxFloat64
		}},
		{"invalid bound", func(c *ChartOptions) { v := math.NaN(); c.Min = &v }},
		{"reversed domain", func(c *ChartOptions) { lo, hi := 2., 1.; c.Min, c.Max = &lo, &hi }},
		{"constant domain", func(c *ChartOptions) { lo, hi := 2., 2.; c.Min, c.Max = &lo, &hi }},
		{"colors", func(c *ChartOptions) { c.Colors = []color.NRGBA{{A: 255}} }},
		{"selection", func(c *ChartOptions) { c.Selection = &ChartSelection{Index: 3} }},
		{"multiple pie series", func(c *ChartOptions) { c.Type = ChartPie }},
		{"negative pie", func(c *ChartOptions) { c.Type = ChartPie; c.Series = c.Series[:1]; c.Series[0].Values[0] = -1 }},
		{"pie total overflow", func(c *ChartOptions) {
			c.Type = ChartPie
			c.Series = c.Series[:1]
			c.Series[0].Values = []float64{math.MaxFloat64, math.MaxFloat64, 1}
		}},
		{"pie domain", func(c *ChartOptions) { c.Type = ChartPie; c.Series = c.Series[:1]; v := 100.; c.Max = &v }},
		{"radial minimum", func(c *ChartOptions) { c.Type = ChartRadial; c.Series = c.Series[:1]; v := 1.; c.Min = &v }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := chartTestOptions()
			test.change(&c)
			if err := NewUI().Add(&Widget{ID: "chart", Kind: ChartKind, Chart: &c}); err == nil {
				t.Fatal("invalid chart accepted")
			}
		})
	}
	if err := NewUI().Add(&Widget{ID: "chart", Kind: ChartKind}); err == nil {
		t.Fatal("nil options accepted")
	}
	if err := NewUI().Add(&Widget{ID: "empty", Kind: ChartKind, Chart: &ChartOptions{}}); err != nil {
		t.Fatalf("empty state: %v", err)
	}
}

func TestChartDomainsAndNegativeBars(t *testing.T) {
	c := ChartOptions{Type: ChartBar, Labels: []string{"Profit", "Loss"}, Series: []ChartSeries{{Key: "cash", Values: []float64{40, -20}}}}
	lo, hi := chartDomain(&c)
	if lo != -20 || hi != 40 {
		t.Fatalf("signed domain = [%g,%g]", lo, hi)
	}
	plot := Rect{10, 20, 200, 180}
	positive := chartBarRect(&c, plot, 0, 0, lo, hi)
	negative := chartBarRect(&c, plot, 1, 0, lo, hi)
	if positive.Y != 20 || positive.H != 120 || negative.Y != 140 || negative.H != 60 {
		t.Fatalf("bars do not share zero baseline: %+v %+v", positive, negative)
	}
	c.Series[0].Values = []float64{0, 0}
	lo, hi = chartDomain(&c)
	if lo != 0 || hi != 1 {
		t.Fatalf("empty numeric domain = [%g,%g]", lo, hi)
	}
	minValue, maxValue := 10., 30.
	c.Min, c.Max = &minValue, &maxValue
	lo, hi = chartDomain(&c)
	if lo != 10 || hi != 30 {
		t.Fatalf("explicit domain = [%g,%g]", lo, hi)
	}
}

func TestChartAreaCrossingsPreserveAreaWithoutDegeneratePolygons(t *testing.T) {
	points := [][2]float64{{0, 0}, {10, -10}, {20, 10}, {30, 0}, {40, 0}}
	polygons := chartAreaPolygons(points, 0)
	area := 0.
	for _, polygon := range polygons {
		for i, p := range polygon {
			if p == polygon[(i+1)%len(polygon)] {
				t.Fatalf("duplicate adjacent area vertex: %v", polygon)
			}
		}
		a := chartTestPolygonArea(polygon)
		if a <= 0 {
			t.Fatalf("degenerate area polygon: %v", polygon)
		}
		area += a
	}
	if len(polygons) != 4 || area != 150 {
		t.Fatalf("area=%g polygons=%v, want four triangles totaling 150", area, polygons)
	}
}

func TestChartSelectionThroughPublicInput(t *testing.T) {
	ui := NewUI()
	c := chartTestOptions()
	c.Selection = &ChartSelection{Index: 1, Series: 1, Value: -999, Label: "stale"}
	var changes []ChartSelection
	commits := 0
	w := &Widget{ID: "chart", Kind: ChartKind, Bounds: Rect{0, 0, 400, 280}, Chart: &c, OnEvent: func(e Event) {
		if e.Type == Change && e.Value != nil {
			changes = append(changes, e.Value.(ChartSelection))
		}
		if e.Type == Commit {
			commits++
		}
	}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	if selection, ok := ui.ChartSelection("chart"); !ok || selection.Value != 200 || selection.Label != "Feb" {
		t.Fatalf("selection metadata did not resolve from data: %+v, %v", selection, ok)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != "chart" {
		t.Fatal("chart not reachable by Tab")
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyUp, false)
	selection, _ := ui.ChartSelection("chart")
	if selection.Index != 2 || selection.Series != 0 || selection.Value != 237 {
		t.Fatalf("arrow navigation: %+v", selection)
	}
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEnter, false)
	if commits != 1 {
		t.Fatalf("Enter commits=%d", commits)
	}
	ui.KeyDown(KeyEscape, false)
	if _, ok := ui.ChartSelection("chart"); ok {
		t.Fatal("Escape did not clear selection")
	}
	if err := ui.SetChartSelection("chart", 9, 0); err == nil {
		t.Fatal("out-of-range programmatic selection accepted")
	}
	plot := chartLayoutFor(w.Bounds, &c).plot
	lo, hi := chartDomain(&c)
	x, y := chartX(&c, plot, 1), chartY(200, lo, hi, plot)
	ui.PointerMove(x, y)
	if c.hover == nil || c.hover.Value != 200 {
		t.Fatalf("hover resolved wrong data: %+v", c.hover)
	}
	if _, ok := ui.ChartSelection("chart"); ok {
		t.Fatal("hover changed persistent selection")
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	selection, _ = ui.ChartSelection("chart")
	if selection.Value != 200 || selection.SeriesKey != "mobile" {
		t.Fatalf("pointer selection: %+v", selection)
	}
	ui.PointerMove(500, 500)
	if c.hover != nil {
		t.Fatal("tooltip hover survived pointer departure")
	}
	if len(changes) != 5 {
		t.Fatalf("Change events=%d, want arrows/home/end/click", len(changes))
	}
	w.Disabled = true
	ui.KeyDown(KeyRight, false)
	ui.PointerDown(plot.X+1, plot.Y+1)
	if selection, _ := ui.ChartSelection("chart"); selection.Value != 200 {
		t.Fatal("disabled chart accepts user input")
	}
}

func TestChartCircularHitTesting(t *testing.T) {
	c := ChartOptions{Type: ChartDonut, Labels: []string{"A", "B", "Zero"}, Series: []ChartSeries{{Key: "visitors", Values: []float64{25, 75, 0}}}, HideLegend: true}
	b := Rect{0, 0, 300, 300}
	plot := chartLayoutFor(b, &c).plot
	x, y, r := chartCircularGeometry(plot)
	if _, ok := chartHit(&c, b, x, y); ok {
		t.Fatal("donut hole selected a value")
	}
	if selected, ok := chartHit(&c, b, x+r*.8, y-1); !ok || selected.Label != "A" || selected.Value != 25 {
		t.Fatalf("quarter sector: %+v %v", selected, ok)
	}
	if selected, ok := chartHit(&c, b, x-r*.8, y); !ok || selected.Label != "B" || selected.Value != 75 {
		t.Fatalf("remaining sector: %+v %v", selected, ok)
	}
	c.Type = ChartPie
	if _, ok := chartHit(&c, b, x, y); !ok {
		t.Fatal("pie center is not selectable")
	}
	c.Series[0].Values = []float64{0, 0, 0}
	if _, ok := chartHit(&c, b, x, y); ok {
		t.Fatal("all-zero pie selected a phantom slice")
	}
	c.Type = ChartRadial
	c.Series[0].Values = []float64{25, 75, 0}
	step := r * .72 / 3
	if selected, ok := chartHit(&c, b, x+r-step*1.3, y); !ok || selected.Index != 1 {
		t.Fatalf("radial second ring: %+v %v", selected, ok)
	}
	if _, ok := chartHit(&c, b, x+r-step*.9, y); ok {
		t.Fatal("gap between rings selected a value")
	}
}

type chartRecordingGPU struct {
	recordingGPU
	paths  [][][2]float64
	labels []string
}

func (g *chartRecordingGPU) Polygon(points [][2]float64, ink color.Color) {
	g.recordingGPU.Polygon(points, ink)
	g.paths = append(g.paths, slices.Clone(points))
}

func (g *chartRecordingGPU) Text(b Rect, label string, size float64, weight int, ink color.Color, center bool, spacing float64) {
	g.recordingGPU.Text(b, label, size, weight, ink, center, spacing)
	g.labels = append(g.labels, label)
}

func chartTestPolygonArea(points [][2]float64) float64 {
	area := 0.
	for i, p := range points {
		q := points[(i+1)%len(points)]
		area += p[0]*q[1] - q[0]*p[1]
	}
	return math.Abs(area) / 2
}

func TestChartAllVariantsUseGPUPrimitivesAndRealTooltipValues(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, kind := range []ChartType{ChartLine, ChartArea, ChartBar, ChartPie, ChartDonut, ChartRadial} {
			t.Run(string(kind)+map[bool]string{false: "/light", true: "/dark"}[theme.Dark], func(t *testing.T) {
				g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
				r, err := newGPURenderer(400, 300, 1, theme, g)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				c := chartTestOptions()
				c.Type = kind
				if chartCircular(&c) {
					c.Series = c.Series[:1]
				}
				c.Selection = &ChartSelection{Index: 1, Series: 0}
				ui := NewUI()
				if err := ui.Add(&Widget{ID: "chart", Kind: ChartKind, Bounds: Rect{0, 0, 400, 300}, Chart: &c}); err != nil {
					t.Fatal(err)
				}
				ui.Draw(r)
				assertOnlyGPUStorage(t, r)
				if g.bitmaps != 0 {
					t.Fatal("chart rasterized a bitmap")
				}
				if g.fills+g.polygons+g.lines == 0 {
					t.Fatal("chart submitted no native geometry")
				}
				if !slices.Contains(g.labels, "Desktop  305") {
					t.Fatalf("tooltip did not render data value: %v", g.labels)
				}
			})
		}
	}
}

func TestChartCircularGeometryMatchesDataProportions(t *testing.T) {
	for _, kind := range []ChartType{ChartPie, ChartDonut} {
		t.Run(string(kind), func(t *testing.T) {
			g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 300, height: 300, scale: 1, opacity: 1}}
			r, err := newGPURenderer(300, 300, 1, NeutralLight(), g)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			c := ChartOptions{Type: kind, Labels: []string{"A", "B"}, Series: []ChartSeries{{Key: "values", Values: []float64{25, 75}}}, HideLegend: true}
			b := Rect{0, 0, 300, 300}
			r.Chart(b, &c, State{})
			_, _, radius := chartCircularGeometry(chartLayoutFor(b, &c).plot)
			want := math.Pi * radius * radius
			if kind == ChartDonut {
				want *= 1 - .62*.62
			}
			area := 0.
			for _, path := range g.paths {
				area += chartTestPolygonArea(path)
			}
			if math.Abs(area-want)/want > .001 {
				t.Fatalf("native geometry area=%g want=%g", area, want)
			}
			if math.Abs(chartTestPolygonArea(g.paths[0])/area-.25) > .001 {
				t.Fatal("first slice geometry does not represent 25% of data")
			}
		})
	}
}
