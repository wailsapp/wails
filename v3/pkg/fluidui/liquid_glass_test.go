package fluidui

import (
	"image/color"
	"math"
	"reflect"
	"slices"
	"testing"
)

type recordedGlass struct {
	bounds  Rect
	options GlassOptions
	clips   []Rect
	opacity float64
}

type recordedGlassFill struct {
	bounds Rect
	color  color.Color
	clips  []Rect
}

type recordingGlassGPU struct {
	*recordingGPU
	handled      bool
	surfaces     []recordedGlass
	regions      []GlassRegion
	groupOptions GlassOptions
	groupCalls   int
	painted      []recordedGlassFill
}

func (g *recordingGlassGPU) DrawLiquidGlass(bounds Rect, options GlassOptions) bool {
	g.surfaces = append(g.surfaces, recordedGlass{bounds, options, slices.Clone(g.clips), g.opacity})
	return g.handled
}

func (g *recordingGlassGPU) DrawLiquidGlassGroup(regions []GlassRegion, options GlassOptions) bool {
	g.groupCalls++
	g.regions, g.groupOptions = slices.Clone(regions), options
	return g.handled
}

func (g *recordingGlassGPU) Fill(bounds Rect, radius float64, tint color.Color) {
	g.painted = append(g.painted, recordedGlassFill{bounds, tint, slices.Clone(g.clips)})
	g.recordingGPU.Fill(bounds, radius, tint)
}

func glassTestRenderer(t *testing.T, handled bool) (*Renderer, *recordingGlassGPU) {
	t.Helper()
	r, base := gpuRoutingRenderer(t, 800, 600, 1, NeutralLight())
	backend := &recordingGlassGPU{handled: handled, recordingGPU: base}
	r.gpu = backend
	return r, backend
}

func TestLiquidGlassNormalizesOptionsAndUsesOpaqueFallback(t *testing.T) {
	bounds := Rect{X: 10, Y: 20, W: 100, H: 60}
	r, gpu := glassTestRenderer(t, true)
	r.LiquidGlass(bounds, GlassOptions{Radius: 200, Variant: GlassClear, Interaction: GlassInteraction{X: math.NaN(), Y: 9, Hovered: true}})
	got := gpu.surfaces[0].options
	if got.Radius != 30 || got.Tint.A != 8 || got.Interaction.X != 0 || got.Interaction.Y != 1 || len(gpu.painted) != 0 {
		t.Fatalf("unexpected normalized GPU material: %+v, fills=%d", got, len(gpu.painted))
	}
	for _, reduced := range []bool{false, true} {
		gpu.handled = false
		gpu.surfaces, gpu.painted = nil, nil
		r.LiquidGlass(bounds, GlassOptions{Tint: color.NRGBA{R: 255, A: 128}, ReducedTransparency: reduced})
		wantCalls := 1
		if reduced {
			wantCalls = 0
		}
		if len(gpu.surfaces) != wantCalls || len(gpu.painted) != 1 || gpu.painted[0].color != (color.NRGBA{R: 255, G: 127, B: 127, A: 255}) {
			t.Fatalf("reduced=%t: fallback must be opaque and tinted: calls=%d fills=%+v", reduced, len(gpu.surfaces), gpu.painted)
		}
	}
	gpu.handled, gpu.surfaces, gpu.painted = true, nil, nil
	r.LiquidGlass(bounds, GlassOptions{ReducedTransparency: true})
	if len(gpu.surfaces) != 0 || len(gpu.painted) != 1 {
		t.Fatal("reduced transparency invoked a capable backdrop backend")
	}
	for _, invalid := range []Rect{{}, {W: math.Inf(1), H: 10}, {X: math.NaN(), W: 10, H: 10}} {
		r.LiquidGlass(invalid, GlassOptions{})
	}
	if len(gpu.painted) != 1 {
		t.Fatal("invalid bounds painted a material")
	}
	// A backend with no optional interface must remain compatible.
	plain, backend := gpuRoutingRenderer(t, 800, 600, 1, NeutralDark())
	plain.LiquidGlass(bounds, GlassOptions{})
	if backend.fills != 1 {
		t.Fatal("existing GPU backend lost the material fallback")
	}
}

func TestLiquidGlassGroupBoundsRadiiAndFallback(t *testing.T) {
	r, gpu := glassTestRenderer(t, true)
	regions := []GlassRegion{{Bounds: Rect{10, 20, 80, 80}, Radius: 200}, {Bounds: Rect{110, 20, 80, 80}}, {Bounds: Rect{W: math.NaN(), H: 10}}}
	wantOriginal := slices.Clone(regions)
	r.LiquidGlassGroup(regions, GlassOptions{Radius: 12, MergeDistance: 80})
	if gpu.groupCalls != 1 || len(gpu.regions) != 2 || gpu.regions[0].Radius != 40 || gpu.regions[1].Radius != 12 || gpu.groupOptions.MergeDistance != 80 || len(gpu.painted) != 0 {
		t.Fatalf("group normalization changed: regions=%+v options=%+v", gpu.regions, gpu.groupOptions)
	}
	if regions[0] != wantOriginal[0] || regions[1] != wantOriginal[1] {
		t.Fatal("renderer changed caller-owned regions")
	}
	r.LiquidGlassGroup(regions[:2], GlassOptions{ReducedTransparency: true})
	if gpu.groupCalls != 1 || len(gpu.painted) != 2 {
		t.Fatal("reduced-transparency group sampled a backdrop or lost a region")
	}
	large := make([]GlassRegion, 9)
	for i := range large {
		large[i].Bounds = Rect{X: float64(i) * 30, W: 20, H: 20}
	}
	r.LiquidGlassGroup(large, GlassOptions{})
	if gpu.groupCalls != 1 || len(gpu.painted) != 11 {
		t.Fatal("oversized group dropped surfaces or exceeded the backend region limit")
	}
	gpu.handled = false
	r.LiquidGlassGroup(regions[:2], GlassOptions{MergeDistance: math.Inf(1)})
	if gpu.groupOptions.MergeDistance != 0 || len(gpu.painted) != 13 {
		t.Fatal("declined group did not normalize and paint its fallback")
	}
}

func TestLiquidGlassSaturationDefaultsAndExplicitValues(t *testing.T) {
	r, gpu := glassTestRenderer(t, true)
	for _, variant := range []GlassVariant{GlassRegular, GlassClear} {
		preset := 1.5
		if variant == GlassClear {
			preset = 1.3
		}
		r.LiquidGlass(Rect{W: 100, H: 100}, GlassOptions{Variant: variant})
		options := gpu.surfaces[len(gpu.surfaces)-1].options
		if options.Saturation == nil || *options.Saturation != preset {
			t.Fatalf("variant %v saturation preset=%v, want %g", variant, options.Saturation, preset)
		}
		for _, test := range []struct{ value, want float64 }{{0, 0}, {1, 1}, {1.8, 1.8}, {-1, 0}, {9, 3}, {math.NaN(), preset}, {math.Inf(1), preset}} {
			value := test.value
			source := GlassOptions{Variant: variant, Saturation: &value}
			r.LiquidGlassGroup([]GlassRegion{{Bounds: Rect{W: 100, H: 100}}}, source)
			if gpu.groupOptions.Saturation == &value || *gpu.groupOptions.Saturation != test.want || math.Float64bits(value) != math.Float64bits(test.value) {
				t.Fatalf("saturation normalization mutated or misread %g: got %g, want %g", test.value, *gpu.groupOptions.Saturation, test.want)
			}
			if err := NewUI().Add(&Widget{ID: "glass", Kind: FlexKind, Glass: &source}); err != nil {
				t.Fatalf("saturation settings should normalize safely: %v", err)
			}
		}
	}
}

func TestLiquidGlassOpticalSizesNormalizeWithoutChangingOutlineOrInput(t *testing.T) {
	r, gpu := glassTestRenderer(t, true)
	bounds := Rect{W: 10, H: 8}
	for _, test := range []struct{ thickness, bevel, wantThickness, wantBevel float64 }{
		{0, 0, 11, 9},
		{math.SmallestNonzeroFloat64, .01, .5, .5},
		{1.25, 2.5, 1.25, 2.5},
		{64, 64, 64, 64},
		{200, 300, 64, 64},
		{-1, -2, 11, 9},
		{math.NaN(), math.Inf(1), 11, 9},
		{math.Inf(-1), math.NaN(), 11, 9},
	} {
		source := GlassOptions{Radius: 2, Thickness: test.thickness, BevelRadius: test.bevel}
		r.LiquidGlass(bounds, source)
		r.LiquidGlassGroup([]GlassRegion{{Bounds: bounds}}, source)
		for _, got := range []GlassOptions{gpu.surfaces[len(gpu.surfaces)-1].options, gpu.groupOptions} {
			if got.Thickness != test.wantThickness || got.BevelRadius != test.wantBevel || got.Radius != 2 {
				t.Fatalf("optical sizes %+v normalized to %+v", test, got)
			}
		}
		if math.Float64bits(source.Thickness) != math.Float64bits(test.thickness) || math.Float64bits(source.BevelRadius) != math.Float64bits(test.bevel) {
			t.Fatal("optical normalization changed caller-owned options")
		}
	}
	// A retained widget shares its options pointer across draws; normalization
	// must reach the backend without changing those caller-owned settings.
	source := GlassOptions{Radius: 2, Thickness: 200, BevelRadius: .01}
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "glass", Kind: FlexKind, Bounds: bounds, Glass: &source})
	ui.drawTree(r, "")
	got := gpu.surfaces[len(gpu.surfaces)-1].options
	if got.Thickness != 64 || got.BevelRadius != .5 || source.Thickness != 200 || source.BevelRadius != .01 {
		t.Fatal("widget optical normalization changed shared settings or failed to bound backend inputs")
	}
}

func TestGlassWidgetValidation(t *testing.T) {
	for _, kind := range []Kind{FlexKind, CollapsibleKind, CollapsibleContentKind, ScrollAreaKind, ButtonKind, CardKind, DialogKind, CarouselKind, ButtonGroupKind, ResizableKind} {
		if err := validateGlass(&Widget{Kind: kind, Glass: &GlassOptions{}}); err != nil {
			t.Fatalf("supported glass surface %s: %v", kind, err)
		}
	}
	for _, options := range []GlassOptions{{Radius: -1}, {Radius: math.NaN()}, {Variant: 9}, {MergeDistance: math.Inf(1)}, {MergeDistance: -1},
		{Thickness: -1}, {Thickness: math.NaN()}, {Thickness: math.Inf(1)}, {Thickness: math.Inf(-1)},
		{BevelRadius: -1}, {BevelRadius: math.NaN()}, {BevelRadius: math.Inf(1)}, {BevelRadius: math.Inf(-1)}} {
		if err := NewUI().Add(&Widget{ID: "glass", Kind: FlexKind, Glass: &options}); err == nil {
			t.Fatalf("accepted invalid options %+v", options)
		}
	}
}

func TestGlassContainerDrawsNestedCrispChildrenAndPreservesOpacity(t *testing.T) {
	r, gpu := glassTestRenderer(t, true)
	ui := NewUI()
	half := .5
	outer := &Widget{ID: "outer", Kind: FlexKind, Bounds: Rect{10, 20, 120, 100}, Glass: &GlassOptions{}, Variant: Outline, Opacity: &half}
	inner := &Widget{ID: "inner", Parent: "outer", Kind: FlexKind, Bounds: Rect{15, 15, 80, 60}, Glass: &GlassOptions{Radius: 10}, Variant: Outline}
	addWidget(t, ui, outer)
	addWidget(t, ui, inner)
	addWidget(t, ui, &Widget{ID: "content", Parent: "inner", Kind: CustomKind, Bounds: Rect{W: 100, H: 80}, Paint: func(r *Renderer, bounds Rect) {
		if len(gpu.surfaces) != 2 {
			t.Fatal("children were painted before both backdrops")
		}
		r.Fill(bounds, 0, color.NRGBA{R: 255, A: 255})
	}})
	ui.drawTree(r, "")
	if len(gpu.surfaces) != 2 || len(gpu.painted) != 1 {
		t.Fatal("glass was covered by ordinary opaque container decoration")
	}
	wantClips := []Rect{ui.worldBounds(outer), ui.worldBounds(inner)}
	if !reflect.DeepEqual(gpu.painted[0].clips, wantClips) || !reflect.DeepEqual(gpu.surfaces[1].clips, wantClips[:1]) || gpu.surfaces[0].opacity != .5 {
		t.Fatal("nested glass lost its parent clip or group opacity")
	}
	if len(gpu.clips) != 0 || gpu.opacity != 1 {
		t.Fatal("glass leaked clipping or opacity state")
	}
}

func TestGlassRoundedInputInteractionAndPortalEscape(t *testing.T) {
	r, gpu := glassTestRenderer(t, true)
	ui := NewUI()
	options := &GlassOptions{Radius: 20}
	parent := &Widget{ID: "glass", Kind: FlexKind, Bounds: Rect{10, 10, 100, 100}, Glass: options}
	addWidget(t, ui, parent)
	clicks := 0
	child := &Widget{ID: "button", Parent: "glass", Kind: ButtonKind, Bounds: Rect{W: 100, H: 100}, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}}
	addWidget(t, ui, child)
	ui.PointerDown(11, 11)
	ui.PointerUp(11, 11)
	if clicks != 0 {
		t.Fatal("child received a click through a clipped glass corner")
	}
	ui.PointerDown(80, 60)
	ui.drawTree(r, "")
	state := gpu.surfaces[len(gpu.surfaces)-1].options.Interaction
	if !state.Hovered || !state.Pressed || math.Abs(state.X-.4) > 1e-12 || state.Y != 0 || options.Interaction != (GlassInteraction{}) {
		t.Fatalf("incorrect per-draw pointer light, or mutated shared options: %+v", state)
	}
	ui.PointerUp(80, 60)
	if clicks != 1 || ui.glassInteraction(parent).Pressed {
		t.Fatal("visible descendant click or press release failed")
	}
	ui.PointerDown(80, 60)
	ui.CancelPointer()
	if state := ui.glassInteraction(parent); state.Pressed || state.Hovered {
		t.Fatal("focus-loss cancellation left an active material")
	}
	popup := &Widget{ID: "popup", Kind: PopoverKind, Parent: "glass", Bounds: Rect{140, 0, 100, 60}, Open: true}
	addWidget(t, ui, popup)
	popupChild := &Widget{ID: "popup-child", Kind: ButtonKind, Parent: "popup", Bounds: Rect{W: 100, H: 40}}
	addWidget(t, ui, popupChild)
	if !ui.pointVisible(popupChild, 160, 20) {
		t.Fatal("glass clipped an escaping popup portal")
	}
	var clips []Rect
	ui.dragAncestorClips(child, r.Theme.Corner(RadiusMD), func(_ *Widget, bounds Rect, _ float64) { clips = append(clips, bounds) })
	if !reflect.DeepEqual(clips, []Rect{parent.Bounds}) {
		t.Fatal("drag highlights did not inherit glass clipping")
	}
	clips = nil
	ui.dragAncestorClips(popupChild, r.Theme.Corner(RadiusMD), func(_ *Widget, bounds Rect, _ float64) { clips = append(clips, bounds) })
	if len(clips) != 0 {
		t.Fatal("glass clipped a popup drag highlight")
	}
}

func TestGlassNestedInputAndDragWithinUseRoundedAncestors(t *testing.T) {
	ui := NewUI()
	outer := &Widget{ID: "outer", Kind: FlexKind, Bounds: Rect{10, 20, 100, 100}, Glass: &GlassOptions{Radius: 20}}
	inner := &Widget{ID: "inner", Kind: FlexKind, Parent: "outer", Bounds: Rect{20, 20, 100, 80}, Glass: &GlassOptions{Radius: 16}}
	child := &Widget{ID: "child", Kind: ButtonKind, Parent: "inner", Bounds: Rect{W: 100, H: 80}, DragWithin: "outer"}
	addWidget(t, ui, outer)
	addWidget(t, ui, inner)
	addWidget(t, ui, child)
	for _, point := range []struct {
		x, y float64
		want bool
	}{{31, 41, false}, {50, 60, true}, {125, 80, false}} {
		if got := ui.pointVisible(child, point.x, point.y); got != point.want {
			t.Fatalf("nested pointer (%g,%g) visible=%t, want %t", point.x, point.y, got, point.want)
		}
	}
	if ui.dragPointWithin(DragEvent{Source: "child", X: 11, Y: 21}) || !ui.dragPointWithin(DragEvent{Source: "child", X: 60, Y: 70}) {
		t.Fatal("DragWithin ignored its glass container's rounded boundary")
	}
	r, gpu := glassTestRenderer(t, true)
	ui.clipDropHighlight(r, child, func() {
		if !reflect.DeepEqual(gpu.clips, []Rect{outer.Bounds, ui.worldBounds(inner)}) {
			t.Fatalf("drag paint clips differ from nested content: %v", gpu.clips)
		}
	})
}
