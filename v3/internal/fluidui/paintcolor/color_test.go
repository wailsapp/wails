package paintcolor

import (
	"image/color"
	"math"
	"testing"
)

func TestComponentsRespectGoColorSemantics(t *testing.T) {
	for _, tc := range []struct {
		name string
		ink  color.Color
		want [4]float32
	}{
		{"straight", color.NRGBA{255, 128, 0, 128}, [4]float32{128. / 255, 128. / 255 * 128. / 255, 0, 128. / 255}},
		{"premultiplied", color.RGBA{64, 32, 0, 128}, [4]float32{64. / 255, 32. / 255, 0, 128. / 255}},
		{"premultiplied16", color.RGBA64{12345, 4567, 123, 32768}, [4]float32{12345. / 65535, 4567. / 65535, 123. / 65535, 32768. / 65535}},
		{"straight16", color.NRGBA64{65535, 0, 0, 321}, [4]float32{321. / 65535, 0, 0, 321. / 65535}},
		{"transparent", color.NRGBA{255, 128, 64, 0}, [4]float32{}},
		{"nil", nil, [4]float32{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, g, b, a := Components(tc.ink)
			for i, got := range [4]float32{r, g, b, a} {
				if math.Abs(float64(got-tc.want[i])) > 1e-7 {
					t.Fatalf("channel %d = %.9f, want %.9f", i, got, tc.want[i])
				}
			}
		})
	}
}

func TestOpacityPreservesSmallAndNestedMultipliers(t *testing.T) {
	base := color.NRGBA{255, 0, 0, 255}
	for _, multiplier := range []float64{.9, .6 * .9, .00001} {
		ink := WithOpacity(WithOpacity(base, multiplier), .5)
		r, g, b, a := Components(ink)
		if a == 0 || math.Abs(float64(a)-multiplier*.5) > 1e-7 || r != a || g != 0 || b != 0 {
			t.Fatalf("multiplier %g: premultiplied components = %g,%g,%g,%g", multiplier, r, g, b, a)
		}
		original, opacity := Base(ink)
		if original != base || opacity != multiplier*.5 {
			t.Fatal("nested opacity lost the original source token")
		}
		red, green, blue, alpha := ink.RGBA()
		if red != alpha || green != 0 || blue != 0 || alpha != uint32(math.Round(float64(a)*65535)) {
			t.Fatal("color.Color returned invalid 16-bit premultiplied components")
		}
	}
}

func TestOpacityClampsAndRetainsOriginalAtOne(t *testing.T) {
	ink := color.RGBA64{100, 200, 300, 400}
	for _, opacity := range []float64{math.NaN(), math.Inf(-1), -1, 0} {
		if Alpha(WithOpacity(ink, opacity)) != 0 {
			t.Fatalf("opacity %g painted", opacity)
		}
	}
	for _, opacity := range []float64{1, 2, math.Inf(1)} {
		if WithOpacity(ink, opacity) != ink {
			t.Fatalf("opacity %g changed source", opacity)
		}
	}
}
