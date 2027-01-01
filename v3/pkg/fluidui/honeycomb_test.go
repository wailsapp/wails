package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
)

func honeycombTestOptions() HoneycombOptions {
	tiles := []HoneycombTile{
		{Key: "north", Label: "North", Value: 12},
		{Key: "south", Label: "South", Value: 48},
		{Key: "east", Value: 24},
		{Key: "west", Value: 96},
		{Key: "centre", Label: "Centre", Value: 60},
	}
	return HoneycombOptions{Tiles: tiles, Title: "Regional activity"}
}

func TestHoneycombValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*HoneycombOptions)
	}{
		{"missing key", func(c *HoneycombOptions) { c.Tiles[0].Key = "" }},
		{"duplicate key", func(c *HoneycombOptions) { c.Tiles[1].Key = c.Tiles[0].Key }},
		{"nan", func(c *HoneycombOptions) { c.Tiles[0].Value = math.NaN() }},
		{"infinity", func(c *HoneycombOptions) { c.Tiles[0].Value = math.Inf(1) }},
		{"invalid bound", func(c *HoneycombOptions) { v := math.NaN(); c.Min = &v }},
		{"reversed domain", func(c *HoneycombOptions) { lo, hi := 20., 10.; c.Min, c.Max = &lo, &hi }},
		{"min above data", func(c *HoneycombOptions) { v := 200.; c.Min = &v }},
		{"max below data", func(c *HoneycombOptions) { v := -1.; c.Max = &v }},
		{"selection", func(c *HoneycombOptions) { c.Selection = &HoneycombSelection{Index: 9} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := honeycombTestOptions()
			test.change(&c)
			if err := NewUI().Add(&Widget{ID: "honeycomb", Kind: honeycombKind, honeycomb: &c}); err == nil {
				t.Fatal("invalid honeycomb accepted")
			}
		})
	}
	if err := NewUI().Add(&Widget{ID: "honeycomb", Kind: honeycombKind}); err == nil {
		t.Fatal("nil honeycomb options accepted")
	}
	if err := NewUI().Add(&Widget{ID: "empty", Kind: honeycombKind, honeycomb: &HoneycombOptions{}}); err != nil {
		t.Fatalf("empty state: %v", err)
	}
	c := honeycombTestOptions()
	c.Tiles = nil
	c.Selection = &HoneycombSelection{}
	if err := NewUI().Add(&Widget{ID: "empty-selection", Kind: honeycombKind, honeycomb: &c}); err == nil {
		t.Fatal("empty honeycomb accepted a selection")
	}
	tooMany := HoneycombOptions{Tiles: make([]HoneycombTile, honeycombMaxTiles+1)}
	for i := range tooMany.Tiles {
		tooMany.Tiles[i] = HoneycombTile{Key: string(rune(i + 1))}
	}
	if err := NewUI().Add(&Widget{ID: "large", Kind: honeycombKind, honeycomb: &tooMany}); err == nil {
		t.Fatal("oversized honeycomb accepted")
	}
}

func TestHoneycombLayoutFitsSmallAndRegularDatasets(t *testing.T) {
	bounds := Rect{0, 0, 480, 300}
	for _, count := range []int{0, 1, 2, 3, 7, 12, 30} {
		t.Run(fmt.Sprintf("%d-tiles", count), func(t *testing.T) {
			options := honeycombTestOptions()
			options.Tiles = options.Tiles[:min(count, len(options.Tiles))]
			for len(options.Tiles) < count {
				options.Tiles = append(options.Tiles, HoneycombTile{Key: string(rune('a' + len(options.Tiles))), Value: float64(len(options.Tiles))})
			}
			layout := honeycombLayoutFor(bounds, &options)
			if count == 0 {
				if len(layout.centers) != 0 || layout.radius != 0 {
					t.Fatalf("empty layout = %+v", layout)
				}
				return
			}
			if len(layout.centers) != count || layout.radius <= 0 || layout.radius > honeycombMaxRadius {
				t.Fatalf("count=%d layout centers=%d radius=%g", count, len(layout.centers), layout.radius)
			}
			again := honeycombLayoutFor(bounds, &options)
			if !slices.Equal(layout.centers, again.centers) || layout.radius != again.radius {
				t.Fatal("layout is not deterministic")
			}
			halfWidth := math.Sqrt(3) * layout.radius / 2
			for i, center := range layout.centers {
				if !finite(center[0]) || !finite(center[1]) {
					t.Fatalf("non-finite centre %v", center)
				}
				if center[0]-halfWidth < layout.plot.X-1 || center[0]+halfWidth > layout.plot.X+layout.plot.W+1 ||
					center[1]-layout.radius < layout.plot.Y-1 || center[1]+layout.radius > layout.plot.Y+layout.plot.H+1 {
					t.Fatalf("tile %d escapes plot: center=%v radius=%g plot=%+v", i, center, layout.radius, layout.plot)
				}
				for j := 0; j < i; j++ {
					if distance := math.Hypot(center[0]-layout.centers[j][0], center[1]-layout.centers[j][1]); distance < 1.7*layout.radius {
						t.Fatalf("tiles %d and %d overlap: distance=%g radius=%g", i, j, distance, layout.radius)
					}
				}
			}
			if count == 1 {
				center := layout.centers[0]
				if math.Abs(center[0]-(layout.plot.X+layout.plot.W/2)) > 1 || math.Abs(center[1]-(layout.plot.Y+layout.plot.H/2)) > 1 {
					t.Fatalf("single tile is not centred: %v", center)
				}
			}
		})
	}
}

func TestHoneycombContainsPointyHexEdges(t *testing.T) {
	const radius = 10.
	center := [2]float64{20, 30}
	point := func(dx, dy float64) (float64, float64) { return center[0] + dx, center[1] + dy }

	for _, test := range []struct {
		name   string
		dx, dy float64
		want   bool
	}{
		{"inside slanted edge", 3, 8, true},
		{"outside slanted edge", 4, 8, false},
		{"inside top vertex", .1, -9.9, true},
		{"outside top vertex", .2, -9.9, false},
		{"inside vertical extent", 0, 10, true},
		{"outside horizontal extent", math.Sqrt(3)*radius/2 + .01, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			x, y := point(test.dx*radius/10, test.dy*radius/10)
			if got := honeycombContains(center, radius, x, y); got != test.want {
				t.Fatalf("contains (%g,%g) = %v, want %v", x, y, got, test.want)
			}
		})
	}
}

func TestHoneycombValueColourMapping(t *testing.T) {
	options := honeycombTestOptions()
	theme := NeutralLight()
	lo, hi := honeycombDomain(&options)
	low := honeycombValueColor(&options, theme, 12, lo, hi)
	high := honeycombValueColor(&options, theme, 96, lo, hi)
	if low == high {
		t.Fatal("default value mapping is flat")
	}
	red, blue := RGB(0xff0000), RGB(0x0000ff)
	options.Colors = []color.NRGBA{red, blue}
	if got := honeycombValueColor(&options, theme, lo, lo, hi); got != red {
		t.Fatalf("low colour = %v, want %v", got, red)
	}
	if got := honeycombValueColor(&options, theme, hi, lo, hi); got != blue {
		t.Fatalf("high colour = %v, want %v", got, blue)
	}
	called := 0
	options.ColorMap = func(value, min, max float64) color.NRGBA {
		called++
		return RGB(uint32(int(value-min) * 0x010203))
	}
	mapped := honeycombValueColor(&options, theme, 50, lo, hi)
	options.Tiles[0].Color = RGB(0x123456)
	if called != 1 || mapped == (color.NRGBA{}) {
		t.Fatalf("custom mapping called=%d colour=%v", called, mapped)
	}
	if got := honeycombTileColor(&options, theme, 0, lo, hi); got != RGB(0x123456) {
		t.Fatalf("tile override = %v", got)
	}
	constant := HoneycombOptions{Tiles: []HoneycombTile{{Key: "only", Value: 7}}}
	if got := honeycombValueColor(&constant, theme, 7, 7, 7); got == (color.NRGBA{}) {
		t.Fatal("constant dataset has no colour")
	}
}

func TestHoneycombHitTestingAndInput(t *testing.T) {
	ui := NewUI()
	options := honeycombTestOptions()
	var changes []HoneycombSelection
	clears, commits := 0, 0
	w := &Widget{ID: "honeycomb", Kind: honeycombKind, Bounds: Rect{0, 0, 400, 300}, honeycomb: &options, OnEvent: func(event Event) {
		switch event.Type {
		case Change:
			if selection, ok := event.Value.(HoneycombSelection); ok {
				changes = append(changes, selection)
			} else {
				clears++
			}
		case Commit:
			commits++
		}
	}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	layout := honeycombLayoutFor(w.Bounds, &options)
	selection, ok := honeycombHit(&options, w.Bounds, layout.centers[2][0], layout.centers[2][1])
	if !ok || selection.Key != options.Tiles[2].Key || selection.Value != options.Tiles[2].Value {
		t.Fatalf("centre hit = %+v, %v", selection, ok)
	}
	if _, ok := honeycombHit(&options, w.Bounds, 1, 1); ok {
		t.Fatal("empty corner selected a tile")
	}

	ui.KeyDown(KeyTab, false)
	if ui.focused != "honeycomb" {
		t.Fatal("honeycomb not reachable by Tab")
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeySpace, false)
	if commits != 0 {
		t.Fatalf("unselected tile activated %d times", commits)
	}
	if _, ok := ui.HoneycombSelection("honeycomb"); ok {
		t.Fatal("activation selected a tile without user selection")
	}
	ui.KeyDown(KeyRight, false)
	if selected, ok := ui.HoneycombSelection("honeycomb"); !ok || selected.Index != 0 {
		t.Fatalf("first arrow = %+v, %v", selected, ok)
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyDown, false)
	selected, _ := ui.HoneycombSelection("honeycomb")
	if selected.Index != 1+layout.cols {
		t.Fatalf("row navigation = %+v, want columns=%d", selected, layout.cols)
	}
	ui.KeyDown(KeyHome, false)
	if selected, _ := ui.HoneycombSelection("honeycomb"); selected.Index != 0 {
		t.Fatalf("Home = %+v", selected)
	}
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEnter, false)
	if commits != 1 {
		t.Fatalf("Enter commits=%d", commits)
	}
	ui.KeyDown(KeyEscape, false)
	if _, ok := ui.HoneycombSelection("honeycomb"); ok {
		t.Fatal("Escape did not clear selection")
	}
	if clears != 1 {
		t.Fatalf("clear events=%d", clears)
	}

	ui.PointerMove(layout.centers[3][0], layout.centers[3][1])
	if options.hover == nil || options.hover.Index != 3 {
		t.Fatalf("hover = %+v", options.hover)
	}
	if _, ok := ui.HoneycombSelection("honeycomb"); ok {
		t.Fatal("hover changed persistent selection")
	}
	ui.PointerDown(layout.centers[3][0], layout.centers[3][1])
	ui.PointerUp(layout.centers[3][0], layout.centers[3][1])
	if selected, _ := ui.HoneycombSelection("honeycomb"); selected.Index != 3 {
		t.Fatalf("pointer selection = %+v", selected)
	}
	ui.PointerMove(399, 299)
	if options.hover != nil {
		t.Fatalf("hover survived pointer departure: %+v", options.hover)
	}
	if err := ui.setHoneycombSelection("honeycomb", 99); err == nil {
		t.Fatal("out-of-range programme selection accepted")
	}
	w.Disabled = true
	ui.KeyDown(KeyRight, false)
	ui.PointerDown(layout.centers[0][0], layout.centers[0][1])
	if selected, _ := ui.HoneycombSelection("honeycomb"); selected.Index != 3 {
		t.Fatal("disabled honeycomb accepted input")
	}
}

func TestHoneycombAccessibilityAndAirspace(t *testing.T) {
	ui := NewUI()
	w := newHoneycomb("honeycomb", HoneycombProps{Options: honeycombTestOptions(), Label: "Regional activity", Description: "Select a region"}).Widget
	w.Bounds = Rect{0, 0, 400, 300}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	node := accessibleNode(t, ui, "honeycomb")
	if node.Role != AccessibilityGroup || node.Name != "Regional activity" || node.Description != "Select a region" {
		t.Fatalf("accessible node = %+v", node)
	}
	if len(ui.AccessibilityTree()) != 1 {
		t.Fatalf("empty aria group should remain one node, got %d", len(ui.AccessibilityTree()))
	}
}

func TestHoneycombSubmitsNativeTileGeometry(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		name := "light"
		if theme.Dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
			r, err := newGPURenderer(400, 300, 1, theme, g)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			options := honeycombTestOptions()
			options.Selection = &HoneycombSelection{Index: 1}
			ui := NewUI()
			if err := ui.Add(&Widget{ID: "honeycomb", Kind: honeycombKind, Bounds: Rect{0, 0, 400, 300}, honeycomb: &options}); err != nil {
				t.Fatal(err)
			}
			ui.Draw(r)
			assertOnlyGPUStorage(t, r)
			if g.bitmaps != 0 {
				t.Fatal("honeycomb rasterised a bitmap")
			}
			if g.polygons < len(options.Tiles) {
				t.Fatalf("hexagon polygons=%d, want at least %d", g.polygons, len(options.Tiles))
			}
			if !slices.Contains(g.labels, "Regional activity") || !slices.Contains(g.labels, "South") || !slices.Contains(g.labels, "Value  48") {
				t.Fatalf("honeycomb text is missing title or selection details: %v", g.labels)
			}
			if !slices.Contains(g.labels, "12") || !slices.Contains(g.labels, "96") {
				t.Fatalf("legend does not explain the value domain: %v", g.labels)
			}
		})
	}
}

func TestHoneycombEmptyStateRendersNoTiles(t *testing.T) {
	g := &chartRecordingGPU{recordingGPU: recordingGPU{width: 300, height: 200, scale: 1, opacity: 1}}
	r, err := newGPURenderer(300, 200, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	options := HoneycombOptions{Title: "No region selected"}
	ui := NewUI()
	if err := ui.Add(&Widget{ID: "honeycomb", Kind: honeycombKind, Bounds: Rect{0, 0, 300, 200}, honeycomb: &options}); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	if len(g.paths) != 0 {
		t.Fatalf("empty honeycomb drew %d hexagons", len(g.paths))
	}
	if !slices.Contains(g.labels, "No data") {
		t.Fatalf("empty state text missing: %v", g.labels)
	}
}
