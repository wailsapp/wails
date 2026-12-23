//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestKeycapPaintsSurfaceBorderAndMutedInk(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		gpu := &keycapRecordingGPU{}
		renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
		if err != nil {
			t.Fatal(err)
		}

		element := NewKeycap("keycap", "⌘P", KeycapProps{})
		bounds := fluidui.Rect{X: 12, Y: 20, W: 44, H: 16.7}
		element.Widget.Paint(renderer, bounds)
		if len(gpu.fills) != 1 || len(gpu.borders) != 1 {
			t.Fatalf("fill/border draws = %d/%d, want 1/1", len(gpu.fills), len(gpu.borders))
		}
		fill := gpu.fills[0]
		if fill.bounds != bounds || fill.radius != KeycapRadius {
			t.Fatalf("fill = %+v", fill)
		}
		if want := keycapSurface(theme, false); fill.ink != want {
			t.Fatalf("fill ink = %v, want %v", fill.ink, want)
		}
		border := gpu.borders[0]
		if border.bounds != bounds || border.radius != KeycapRadius || border.width != KeycapBorderWidth {
			t.Fatalf("border = %+v", border)
		}
		if want := keycapBorder(theme, false); border.ink != want {
			t.Fatalf("border ink = %v, want %v", border.ink, want)
		}

		label := element.Children[0]
		textBounds := fluidui.Rect{X: 16, Y: 21, W: 36, H: 14.7}
		label.Widget.Bounds = textBounds
		if !label.Widget.PaintControl(renderer, label.Widget, fluidui.ControlState{}) {
			t.Fatal("keycap label painter declined to paint")
		}
		if len(gpu.texts) != 1 {
			t.Fatalf("text draws = %d, want 1", len(gpu.texts))
		}
		draw := gpu.texts[0]
		if draw.bounds != textBounds || draw.text != "⌘P" || draw.size != KeycapFontSize ||
			draw.weight != KeycapFontWeight || draw.center {
			t.Fatalf("text = %+v", draw)
		}
		if draw.ink != theme.MutedForeground {
			t.Fatalf("text ink = %v, want muted %v", draw.ink, theme.MutedForeground)
		}
		renderer.Close()
	}
}

func TestKeycapRendersInBothThemes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, img := draw(t, tc.theme, NewKeycap("keycap", "⌘P", KeycapProps{}))
			bounds, ok := view.Bounds("keycap")
			if !ok {
				t.Fatal("keycap has no layout bounds")
			}
			// Sample inside the rounded rect, past the 1 px border.
			x, y := int(bounds.X+4), int(bounds.Y+bounds.H/2)
			got := pixelAt(img, x, y)
			want := composite(keycapSurface(tc.theme, false), tc.theme.Background)
			if !colorsClose(got, want, 1) {
				t.Fatalf("surface pixel = %v, want %v over %v", got, want, tc.theme.Background)
			}
			if got == tc.theme.Background {
				t.Fatal("keycap painted no fill")
			}
		})
	}
}
