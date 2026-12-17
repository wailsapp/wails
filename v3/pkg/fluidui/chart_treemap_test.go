package fluidui

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"
)

func chartTreemapTestOptions() ChartOptions {
	return ChartOptions{Type: ChartTreemap, Nodes: []ChartNode{
		{Key: "engineering", Label: "Engineering", Children: []ChartNode{
			{Key: "runtime", Label: "Runtime", Value: 60},
			{Key: "tooling", Label: "Tooling", Value: 20},
			{Key: "empty", Label: "Empty", Value: 0},
		}},
		{Key: "operations", Label: "Operations", Value: 20},
	}}
}

func TestChartTreemapValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*ChartOptions)
	}{
		{"duplicate key", func(c *ChartOptions) { c.Nodes[1].Key = c.Nodes[0].Key }},
		{"missing key", func(c *ChartOptions) { c.Nodes[0].Children[0].Key = "" }},
		{"negative", func(c *ChartOptions) { c.Nodes[1].Value = -1 }},
		{"nan", func(c *ChartOptions) { c.Nodes[1].Value = math.NaN() }},
		{"infinity", func(c *ChartOptions) { c.Nodes[1].Value = math.Inf(1) }},
		{"flat labels", func(c *ChartOptions) { c.Labels = []string{"A"} }},
		{"flat series", func(c *ChartOptions) {
			c.Series = []ChartSeries{{Key: "s", Values: []float64{1}}}
		}},
		{"unknown selection", func(c *ChartOptions) { c.Selection = &ChartSelection{Key: "absent"} }},
		{"zero selection index", func(c *ChartOptions) {
			c.Nodes[0].Children[0].Value, c.Nodes[0].Children[1].Value = 0, 0
			c.Nodes[1].Value = 0
			c.Selection = &ChartSelection{Index: 0}
		}},
		{"empty selection", func(c *ChartOptions) { c.Nodes = nil; c.Selection = &ChartSelection{Key: "x"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := chartTreemapTestOptions()
			test.change(&c)
			if err := NewUI().Add(&Widget{ID: "chart", Kind: ChartKind, Chart: &c}); err == nil {
				t.Fatal("invalid treemap accepted")
			}
		})
	}
	c := chartTreemapTestOptions()
	if err := NewUI().Add(&Widget{ID: "chart", Kind: ChartKind, Chart: &c}); err != nil {
		t.Fatalf("valid treemap: %v", err)
	}
	if err := NewUI().Add(&Widget{ID: "empty", Kind: ChartKind, Chart: &ChartOptions{Type: ChartTreemap}}); err != nil {
		t.Fatalf("empty treemap: %v", err)
	}
}

func TestChartTreemapLayoutIsNestedAndWeighted(t *testing.T) {
	c := chartTreemapTestOptions()
	plot := Rect{0, 0, 400, 300}
	tiles := chartTreemapLayout(&c, plot)
	if len(tiles) != 4 {
		t.Fatalf("tiles=%d, want four positive nodes", len(tiles))
	}
	byKey := make(map[string]chartTreemapTile, len(tiles))
	for _, tile := range tiles {
		byKey[tile.Key] = tile
		if tile.Rect.X < plot.X-1e-6 || tile.Rect.Y < plot.Y-1e-6 ||
			tile.Rect.X+tile.Rect.W > plot.X+plot.W+1e-6 || tile.Rect.Y+tile.Rect.H > plot.Y+plot.H+1e-6 {
			t.Fatalf("tile %q escapes the plot: %+v", tile.Key, tile.Rect)
		}
	}
	if _, ok := byKey["empty"]; ok {
		t.Fatal("zero-valued leaf received a rectangle")
	}
	engineering, operations := byKey["engineering"], byKey["operations"]
	area := func(r Rect) float64 { return r.W * r.H }
	if got := area(engineering.Rect) / area(plot); math.Abs(got-.8) > .01 {
		t.Fatalf("engineering share=%g, want .8", got)
	}
	if got := area(operations.Rect) / area(plot); math.Abs(got-.2) > .01 {
		t.Fatalf("operations share=%g, want .2", got)
	}
	runtime, tooling := byKey["runtime"], byKey["tooling"]
	if got := area(runtime.Rect) / (area(runtime.Rect) + area(tooling.Rect)); math.Abs(got-.75) > .01 {
		t.Fatalf("runtime share of its branch=%g, want .75", got)
	}
	if !engineering.Rect.Contains(runtime.Rect.X+1, runtime.Rect.Y+1) {
		t.Fatal("nested leaf is not inside its branch")
	}
	if runtime.Depth != 1 || engineering.Depth != 0 || runtime.Path != "Engineering / Runtime" {
		t.Fatalf("layout metadata: runtime=%+v engineering depth=%d", runtime, engineering.Depth)
	}

	c.Nodes = []ChartNode{{Key: "zero", Label: "Zero", Value: 0}}
	if tiles := chartTreemapLayout(&c, plot); len(tiles) != 0 {
		t.Fatalf("all-zero treemap produced %d tiles", len(tiles))
	}
}

func TestChartTreemapSelectionAndHitTesting(t *testing.T) {
	ui := NewUI()
	c := chartTreemapTestOptions()
	var changes []ChartSelection
	commits := 0
	w := &Widget{ID: "treemap", Kind: ChartKind, Bounds: Rect{0, 0, 400, 300}, Chart: &c, OnEvent: func(e Event) {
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
	if err := ui.SetChartTreemapSelection("treemap", "runtime"); err != nil {
		t.Fatal(err)
	}
	selection, ok := ui.ChartSelection("treemap")
	if !ok || selection.Key != "runtime" || selection.Path != "Engineering / Runtime" || selection.Value != 60 {
		t.Fatalf("key selection: %+v %v", selection, ok)
	}
	if err := ui.SetChartTreemapSelection("treemap", "absent"); err == nil {
		t.Fatal("unknown treemap key accepted")
	}
	if err := ui.SetChartSelection("treemap", 0, 0); err != nil {
		t.Fatal(err)
	}
	if selection, _ := ui.ChartSelection("treemap"); selection.Key != "engineering" {
		t.Fatalf("pre-order selection: %+v", selection)
	}

	tiles := chartTreemapLayout(&c, chartLayoutFor(w.Bounds, &c).plot)
	var target chartTreemapTile
	for _, tile := range tiles {
		if tile.Key == "runtime" {
			target = tile
		}
	}
	x, y := target.Rect.X+target.Rect.W/2, target.Rect.Y+target.Rect.H/2
	ui.PointerMove(x, y)
	if c.hover == nil || c.hover.Key != "runtime" {
		t.Fatalf("hover resolved wrong node: %+v", c.hover)
	}
	if selected, ok := ui.ChartSelection("treemap"); !ok || selected.Key != "engineering" {
		t.Fatal("hover changed persistent selection")
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if selected, _ := ui.ChartSelection("treemap"); selected.Key != "runtime" || selected.Path != "Engineering / Runtime" {
		t.Fatalf("pointer selection: %+v", selected)
	}

	ui.KeyDown(KeyTab, false)
	if ui.focused != "treemap" {
		t.Fatal("treemap not reachable by Tab")
	}
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyRight, false)
	if selected, _ := ui.ChartSelection("treemap"); selected.Key != "runtime" {
		t.Fatalf("arrow navigation: %+v", selected)
	}
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEnter, false)
	if commits != 1 {
		t.Fatalf("Enter commits=%d", commits)
	}
	ui.KeyDown(KeyEscape, false)
	if _, ok := ui.ChartSelection("treemap"); ok {
		t.Fatal("Escape did not clear selection")
	}
	if len(changes) < 4 {
		t.Fatalf("Change events=%d", len(changes))
	}
}

func TestChartTreemapColorsFormattingAndEmptyStates(t *testing.T) {
	branchInk := color.NRGBA{R: 10, G: 20, B: 30, A: 255}
	c := chartTreemapTestOptions()
	c.Nodes[0].Color = branchInk
	c.Nodes[0].Children[1].Color = color.NRGBA{R: 200, G: 10, B: 10, A: 255}
	c.ValueFormat = func(value float64) string { return strconv.Itoa(int(value)) + " GB" }
	if got := chartTreemapNodeColor(&c, NeutralLight(), "runtime"); got != branchInk {
		t.Fatalf("descendant did not inherit branch colour: %+v", got)
	}
	if got := chartTreemapNodeColor(&c, NeutralLight(), "tooling"); got.R != 200 {
		t.Fatalf("explicit leaf colour not used: %+v", got)
	}

	for _, test := range []struct {
		name   string
		nodes  []ChartNode
		expect string
	}{
		{"empty", nil, "No data"},
		{"zero", []ChartNode{{Key: "zero", Label: "Zero", Value: 0}}, "No positive values"},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
			r, err := newGPURenderer(400, 300, 1, NeutralLight(), g)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			options := ChartOptions{Type: ChartTreemap, Nodes: test.nodes}
			r.Chart(Rect{0, 0, 400, 300}, &options, State{})
			if !slices.Contains(g.labels, test.expect) {
				t.Fatalf("labels %v do not include %q", g.labels, test.expect)
			}
		})
	}
}

func TestChartTreemapUsesGPUPrimitivesAndHoverDetails(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		t.Run(map[bool]string{false: "light", true: "dark"}[theme.Dark], func(t *testing.T) {
			g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
			r, err := newGPURenderer(400, 300, 1, theme, g)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			c := chartTreemapTestOptions()
			c.Selection = &ChartSelection{Key: "runtime"}
			c.ValueFormat = func(value float64) string { return strconv.Itoa(int(value)) + " GB" }
			ui := NewUI()
			if err := ui.Add(&Widget{ID: "treemap", Kind: ChartKind, Bounds: Rect{0, 0, 400, 300}, Chart: &c}); err != nil {
				t.Fatal(err)
			}
			ui.Draw(r)
			assertOnlyGPUStorage(t, r)
			if g.bitmaps != 0 {
				t.Fatal("treemap rasterised a bitmap")
			}
			if g.fills+g.polygons+g.lines == 0 {
				t.Fatal("treemap submitted no native geometry")
			}
			if !slices.Contains(g.labels, "Engineering / Runtime") {
				t.Fatalf("hover details missing path: %v", g.labels)
			}
			if !slices.Contains(g.labels, "Engineering") || !slices.Contains(g.labels, "Runtime") {
				t.Fatalf("labels missing nested nodes: %v", g.labels)
			}
		})
	}
}
