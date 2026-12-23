package viewdoc

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestOKLCHIsAColour(t *testing.T) {
	for _, test := range []struct {
		text string
		want color.NRGBA
	}{
		{"oklch(1 0 0)", color.NRGBA{255, 255, 255, 255}},
		{"oklch(0 0 0)", color.NRGBA{0, 0, 0, 255}},
		{"oklch(100% 0 0 / 50%)", color.NRGBA{255, 255, 255, 128}},
		{"oklch(0.6279 0.2577 29.23)", color.NRGBA{255, 0, 0, 255}},
	} {
		got, ok := ParseColor(test.text, fluidui.Theme{})
		if !ok {
			t.Fatalf("%s: refused", test.text)
		}
		for _, channel := range [][2]uint8{{got.R, test.want.R}, {got.G, test.want.G}, {got.B, test.want.B}, {got.A, test.want.A}} {
			if d := int(channel[0]) - int(channel[1]); d < -2 || d > 2 {
				t.Fatalf("%s: %v, want %v", test.text, got, test.want)
			}
		}
	}
	for _, bad := range []string{"oklch(1 0)", "oklch(a b c)", "oklch(1 0 0 / x)"} {
		if _, ok := ParseColor(bad, fluidui.Theme{}); ok {
			t.Fatalf("%s was accepted", bad)
		}
	}
}
