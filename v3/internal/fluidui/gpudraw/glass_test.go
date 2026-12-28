package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"math"
	"testing"
)

func TestGlassCaptureAreaClampsAndRetainsFilterSupport(t *testing.T) {
	b := &Backend{width: 800, height: 600, scale: 2}
	regions := []fluidui.GlassRegion{{Bounds: fluidui.Rect{X: 100, Y: 80, W: 90, H: 60}, Radius: 20}}
	area, ok := b.glassArea(regions, fluidui.GlassOptions{})
	if !ok || area != image.Rect(104, 64, 476, 376) {
		t.Fatalf("glass crop lost physical scale or filter support: %v", area)
	}
	regions = append(regions, fluidui.GlassRegion{Bounds: fluidui.Rect{X: 360, Y: 260, W: 80, H: 60}, Radius: 20})
	area, ok = b.glassArea(regions, fluidui.GlassOptions{MergeDistance: 20})
	if !ok || area != image.Rect(92, 52, 800, 600) {
		t.Fatalf("joined glass crop lost smoothing support or target bounds: %v", area)
	}
	for _, invalid := range [][]fluidui.GlassRegion{nil, make([]fluidui.GlassRegion, 9), {{Bounds: fluidui.Rect{W: math.Inf(1), H: 1}}}, {{Bounds: fluidui.Rect{W: 10, H: 10}, Radius: math.NaN()}}} {
		if _, ok := b.glassArea(invalid, fluidui.GlassOptions{}); ok {
			t.Fatal("invalid glass region accepted")
		}
	}
}

func TestGlassScratchReusesAndCloses(t *testing.T) {
	b, err := New(256, 192, 2, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	b.glass = &glassTargets{}
	growGlassTarget(&b.glass.snapshot, 91, 70)
	first := b.glass.snapshot
	growGlassTarget(&b.glass.snapshot, 127, 127)
	if b.glass.snapshot != first {
		t.Fatal("sub-tile resize allocated a new capture target")
	}
	growGlassTarget(&b.glass.snapshot, 129, 127)
	if b.glass.snapshot == first || b.glass.snapshot.Bounds().Size() != image.Pt(192, 128) {
		t.Fatal("capture growth did not preserve bounded tiled dimensions")
	}
	b.Close()
	if b.glass != nil {
		t.Fatal("closed backend retained glass render targets")
	}
}

func TestGlassSaturationDefaultsAndBounds(t *testing.T) {
	b := &Backend{scale: 1}
	value := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		variant fluidui.GlassVariant
		value   *float64
		want    float32
	}{
		{fluidui.GlassRegular, nil, 1.5},
		{fluidui.GlassClear, nil, 1.3},
		{fluidui.GlassRegular, value(0), 0},
		{fluidui.GlassRegular, value(1), 1},
		{fluidui.GlassClear, value(4), 3},
		{fluidui.GlassClear, value(-1), 0},
		{fluidui.GlassClear, value(math.NaN()), 1.3},
	} {
		u := b.glassUniforms(nil, fluidui.GlassOptions{Variant: tc.variant, Saturation: tc.value})
		if got := u["GlassSaturation"].(float32); got != tc.want {
			t.Fatalf("saturation uniform %g, want %g", got, tc.want)
		}
	}
}

func TestGlassOpticsDefaultsAndBounds(t *testing.T) {
	for _, tc := range []struct{ thickness, bevel, wantThickness, wantBevel float64 }{
		{0, 0, 11, 9}, {11, 9, 11, 9}, {-1, math.NaN(), 11, 9},
		{math.Inf(1), math.Inf(-1), 11, 9}, {32, 48, 32, 48},
		{128, 100, 64, 64}, {math.SmallestNonzeroFloat64, .25, .5, .5},
	} {
		o := fluidui.GlassOptions{Thickness: tc.thickness, BevelRadius: tc.bevel}
		thickness, bevel := glassOptics(o)
		if thickness != tc.wantThickness || bevel != tc.wantBevel {
			t.Fatalf("optical profile %g/%g, want %g/%g", thickness, bevel, tc.wantThickness, tc.wantBevel)
		}
		b := &Backend{scale: 2}
		uniform := b.glassUniforms(nil, o)["GlassOptics"].([]float32)
		if uniform[0] != float32(thickness) || uniform[1] != float32(bevel) {
			t.Fatal("shader optical profile diverged from capture profile")
		}
	}
}

func TestGlassThickShadowCaptureHasCompleteFalloff(t *testing.T) {
	b := &Backend{width: 1600, height: 1200, scale: 2}
	regions := []fluidui.GlassRegion{{Bounds: fluidui.Rect{X: 300, Y: 240, W: 100, H: 80}, Radius: 20}}
	area, ok := b.glassArea(regions, fluidui.GlassOptions{Thickness: 64, BevelRadius: 64})
	if !ok || area != image.Rect(284, 164, 1116, 956) {
		t.Fatalf("maximum optics profile clipped capture/shadow support: %v", area)
	}
	if tail := .14 * math.Exp(-6); tail >= .5/255 {
		t.Fatal("shadow tail would remain visible at the capture boundary")
	}
}
