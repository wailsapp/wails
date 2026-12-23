//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"path/filepath"
	"testing"
)

func TestPuregoSurfaceAndThemes(t *testing.T) {
	font, err := filepath.Abs("../../internal/fluidui/assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if err = RegisterFont(font); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		r, err := NewRenderer(64, 64, 2, theme)
		if err != nil {
			t.Fatal(err)
		}
		r.Clear()
		r.Button(Rect{4, 4, 24, 18}, "", Default, State{})
		img := r.Image()
		p := img.RGBAAt(30, 20)
		if p.R != theme.Primary.R || p.G != theme.Primary.G || p.B != theme.Primary.B || p.A != 255 {
			t.Fatalf("solid button pixel: %v", p)
		}
		bg := img.RGBAAt(0, 0)
		if bg.R != theme.Background.R || bg.A != 255 {
			t.Fatalf("background pixel: %v", bg)
		}
		w, h := r.Measure("Hello 世界", 14, 500)
		if w <= 0 || h <= 0 {
			t.Fatal("native text measurement failed")
		}
		r.Close()
		r.Close()
	}
}
