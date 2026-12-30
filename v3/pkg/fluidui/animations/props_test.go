package animations

import (
	"image/color"
	"testing"
)

func TestPropsResolveIdentity(t *testing.T) {
	p := NewProps().WithOpacity(0)
	if p.Opacity != 0 {
		t.Fatal("explicit zero must survive")
	}
	r := p.Resolved()
	if r.Opacity != 0 || r.ScaleX != 1 || r.ScaleY != 1 || r.OriginX != .5 || r.OriginY != .5 || r.Brightness != 1 {
		t.Fatalf("resolved identity = %+v", r)
	}
	if p.set&propOpacity == 0 || p.set&propScaleX != 0 {
		t.Fatal("set flags are wrong")
	}
}

func TestPropsMergeKeepsExplicitZero(t *testing.T) {
	a := NewProps().WithOpacity(0).WithY(20)
	b := NewProps().WithOpacity(1)
	m := a.Merge(b)
	if m.Opacity != 1 || m.Y != 20 {
		t.Fatalf("merge = %+v", m)
	}
	if m.set&propX != 0 { // X was never specified
		t.Fatal("unexpected X flag")
	}
}

func TestInterpolateUsesIdentityForOmittedFields(t *testing.T) {
	from := NewProps().WithOpacity(0).WithY(24)
	to := NewProps().WithOpacity(1)
	mid := Interpolate(from, to, .5)
	if mid.Opacity != .5 || mid.Y != 12 {
		t.Fatalf("mid = %+v", mid)
	}
	if mid.set&propY == 0 || mid.set&propOpacity == 0 {
		t.Fatal("union flags must survive interpolation")
	}
}

func TestInterpolateColorsAndWipes(t *testing.T) {
	from := NewProps().WithColor(RGB(0, 0, 0)).WithWipe(Wipe{Shape: WipeRect, Progress: 0})
	to := NewProps().WithColor(RGB(255, 255, 255)).WithWipe(Wipe{Shape: WipeRect, Progress: 1})
	mid := Interpolate(from, to, .25)
	if mid.Color.R != 63.75 || mid.Color.A != 255 || mid.Wipe.Progress != .25 {
		t.Fatalf("mid = %+v", mid)
	}
	if got := FromColor(color.NRGBA{R: 10, G: 20, B: 30, A: 128}); got.A < 127 || got.A > 129 || got.R < 9 || got.R > 11 {
		t.Fatalf("FromColor = %+v", got)
	}
}

func TestWipeNormalized(t *testing.T) {
	w := Wipe{Progress: 2, Angle: -90, Softness: -1, Shape: 99, OriginX: 2}.Normalized()
	if w.Progress != 1 || w.Angle != 270 || w.Softness != 0 || w.Shape != WipeRect || w.OriginX != 2 {
		t.Fatalf("normalized = %+v", w)
	}
}

func TestPropsFilters(t *testing.T) {
	p := NewProps().WithBlur(4).WithBrightness(.5).WithSaturation(0).WithContrast(2).WithGrayscale(.25).WithSepia(.75)
	if !p.HasFilter() {
		t.Fatal("filter props not reported")
	}
	r := p.Resolved()
	if r.Blur != 4 || r.Brightness != .5 || r.Saturation != 0 || r.Contrast != 2 || r.Grayscale != .25 || r.Sepia != .75 {
		t.Fatalf("resolved filters = %+v", r)
	}
	mid := Interpolate(NewProps().WithSaturation(1), p, .5)
	if mid.Saturation != .5 || mid.Grayscale != .125 || mid.Sepia != .375 {
		t.Fatalf("interpolated filters = %+v", mid)
	}
}

func TestPercentTranslationInterpolates(t *testing.T) {
	a := NewProps().WithXPercent(-100)
	b := NewProps().WithXPercent(0).WithYPercent(50)
	mid := Interpolate(a, b, .5)
	if mid.XPercent != -50 || mid.YPercent != 25 {
		t.Fatalf("percent interpolation = %+v", mid)
	}
	if !a.HasTransform() || !b.HasTransform() {
		t.Fatal("percent translation must count as a transform")
	}
}
