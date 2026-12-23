package fluidui

import "testing"

func TestFilterNormalizeAndExactZero(t *testing.T) {
	if !(Filter{}).Identity() {
		t.Fatal("zero filter must be neutral")
	}
	f := Filter{}.WithBrightness(.5).Normalize()
	if f.Brightness != .5 || f.Saturation != 1 || f.Contrast != 1 {
		t.Fatalf("brightness defaults = %+v", f)
	}
	g := Filter{}.WithSaturation(0).Normalize()
	if g.Saturation != 0 || g.Brightness != 1 || g.Contrast != 1 {
		t.Fatalf("zero saturation = %+v", g)
	}
	if !(Filter{}).WithGrayscale(0).Normalize().Enabled {
		t.Fatal("enabled flag was lost")
	}
	if !(Filter{}).WithGrayscale(0).Identity() {
		t.Fatal("an enabled filter with neutral values should still be visually neutral")
	}
}
