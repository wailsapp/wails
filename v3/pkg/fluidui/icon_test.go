package fluidui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type recordingIconGPU struct {
	recordingGPU
	bounds Rect
	glyph  lucide.Icon
	width  float64
	ink    color.NRGBA
	calls  int
}

func (g *recordingIconGPU) DrawIcon(b Rect, i lucide.Icon, width float64, ink color.NRGBA) {
	g.bounds, g.glyph, g.width, g.ink = b, i, width, ink
	g.calls++
}
func TestIconDefaultsAndStrokeScaling(t *testing.T) {
	gpu := &recordingIconGPU{}
	r, err := newGPURenderer(100, 100, 2, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err = r.DrawIcon(Rect{10, 20, 48, 64}, lucide.Search, IconOptions{}); err != nil {
		t.Fatal(err)
	}
	if gpu.bounds != (Rect{10, 28, 48, 48}) || gpu.width != 4 || gpu.glyph != lucide.Search || gpu.ink != r.Theme.Foreground {
		t.Fatalf("defaults: %+v", gpu)
	}
	ink := color.NRGBA{80, 120, 240, 128}
	if err = r.DrawIcon(Rect{0, 0, 48, 48}, lucide.Heart, IconOptions{Color: ink, StrokeWidth: 1.5, AbsoluteStrokeWidth: true}); err != nil {
		t.Fatal(err)
	}
	if gpu.width != 1.5 || gpu.ink != ink {
		t.Fatal("absolute stroke/color contract")
	}
	for _, c := range []struct {
		b Rect
		i lucide.Icon
		o IconOptions
	}{
		{Rect{W: 24, H: 24}, lucide.Invalid, IconOptions{}},
		{Rect{W: -1, H: 24}, lucide.Search, IconOptions{}},
		{Rect{W: 24, H: 24}, lucide.Search, IconOptions{Color: color.NRGBA{}}},
		{Rect{W: 24, H: 24}, lucide.Search, IconOptions{StrokeWidth: math.NaN()}},
	} {
		r.DrawIcon(c.b, c.i, c.o)
	}
	if gpu.calls != 2 {
		t.Fatal("invalid input painted")
	}
}
func TestIconWidgetNaturalSizeAndUnsupportedBackend(t *testing.T) {
	gpu := &recordingGPU{}
	r, err := newGPURenderer(100, 100, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w := &Widget{Kind: IconKind, Glyph: lucide.Search}
	x, y := r.MeasureWidget(w)
	if x != 24 || y != 24 || !isDecoration(w.Kind) {
		t.Fatal("icon should be a 24px decorative flex leaf")
	}
	if err = r.DrawIcon(Rect{W: 24, H: 24}, lucide.Search, IconOptions{}); err == nil {
		t.Fatal("unsupported GPU backend must report error")
	}
}
