//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBadgePaintsReferencePill(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, variant := range []BadgeVariant{BadgeAccent, BadgeSuccess, BadgeWarning, BadgeDanger, BadgeNeutral} {
			gpu := &recordingGPU{}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}

			element := NewBadge("badge", "New", BadgeProps{Variant: variant})
			bounds := fluidui.Rect{X: 12, Y: 20, W: 64, H: 19.4}
			element.Widget.Paint(renderer, bounds)
			if len(gpu.fills) != 1 {
				t.Fatalf("variant %d fill draws = %d, want 1", variant, len(gpu.fills))
			}
			fill := gpu.fills[0]
			if fill.bounds != bounds || fill.radius != BadgeRadius {
				t.Fatalf("variant %d fill = %+v", variant, fill)
			}
			want := badgeTint(badgeInk(theme, variant))
			if fill.ink != want {
				t.Fatalf("variant %d fill ink = %v, want %v", variant, fill.ink, want)
			}

			label := element.Children[0]
			textBounds := fluidui.Rect{X: 20, Y: 22, W: 48, H: 15.4}
			label.Widget.Bounds = textBounds
			if !label.Widget.PaintControl(renderer, label.Widget, fluidui.ControlState{}) {
				t.Fatal("badge label painter declined to paint")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("variant %d text draws = %d, want 1", variant, len(gpu.texts))
			}
			draw := gpu.texts[0]
			if draw.bounds != textBounds || draw.text != "New" || draw.size != BadgeFontSize ||
				draw.weight != BadgeFontWeight || draw.center {
				t.Fatalf("variant %d text = %+v", variant, draw)
			}
			if draw.ink != badgeInk(theme, variant) {
				t.Fatalf("variant %d text ink = %v, want %v", variant, draw.ink, badgeInk(theme, variant))
			}
			renderer.Close()
		}
	}
}

func TestBadgeRendersTintedPillInBothThemes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := draw(t, tc.theme, NewBadge("badge", "New", BadgeProps{}))
			bounds, ok := view.Bounds("badge")
			if !ok {
				t.Fatal("badge has no layout bounds")
			}
			x, y := int(bounds.X+4), int(bounds.Y+bounds.H/2)
			got := pixelAt(img, x, y)
			want := composite(badgeTint(badgeInk(tc.theme, BadgeAccent)), tc.theme.Background)
			if !colorsClose(got, want, 1) {
				t.Fatalf("pill pixel = %v, want tinted %v over %v", got, want, tc.theme.Background)
			}
			if got == tc.theme.Background {
				t.Fatal("badge painted no tint")
			}
		})
	}
}

func composite(source, destination color.NRGBA) color.NRGBA {
	alpha := float64(source.A) / 255
	channel := func(s, d uint8) uint8 {
		return uint8(math.Round(float64(s)*alpha + float64(d)*(1-alpha)))
	}
	return color.NRGBA{
		R: channel(source.R, destination.R),
		G: channel(source.G, destination.G),
		B: channel(source.B, destination.B),
		A: 255,
	}
}

func colorsClose(a, b color.NRGBA, tolerance int) bool {
	difference := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return difference(a.R, b.R) <= tolerance && difference(a.G, b.G) <= tolerance &&
		difference(a.B, b.B) <= tolerance && difference(a.A, b.A) <= tolerance
}
