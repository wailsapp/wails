package skinkit

import (
	"image/color"
	"testing"
)

func TestMixAndWithAlpha(t *testing.T) {
	a, b := color.NRGBA{0, 0, 0, 255}, color.NRGBA{200, 100, 50, 0}
	if got := Mix(a, b, 0); got != a {
		t.Fatalf("Mix(0)=%v", got)
	}
	if got := Mix(a, b, 1); got != b {
		t.Fatalf("Mix(1)=%v", got)
	}
	if got := Mix(a, b, .5); got != (color.NRGBA{100, 50, 25, 128}) {
		t.Fatalf("Mix(.5)=%v", got)
	}
	if got := WithAlpha(color.NRGBA{1, 2, 3, 200}, .5); got.A != 100 || got.R != 1 {
		t.Fatalf("WithAlpha=%v", got)
	}
}
