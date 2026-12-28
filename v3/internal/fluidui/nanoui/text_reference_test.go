//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTextPaintUsesVariantAndThemeTone(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpu := &recordingGPU{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 100, 1, tc.theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			e := NewText("text", "Accent", TextProps{Variant: TextHeadline, Tone: TextTonePrimary})
			e.Widget.Bounds = fluidui.Rect{X: 8, Y: 10, W: 120, H: 24}
			if !e.Widget.PaintControl(r, e.Widget, fluidui.ControlState{}) {
				t.Fatal("text painter deferred to the default text paint")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("text draws = %d, want 1", len(gpu.texts))
			}
			got := gpu.texts[0]
			if got.text != "Accent" || got.size != 17 || got.weight != 600 || got.center {
				t.Fatalf("text draw = %+v", got)
			}
			if want := textInk(tc.theme, TextTonePrimary); got.ink != want {
				t.Fatalf("ink = %v, want theme-resolved %v", got.ink, want)
			}
		})
	}
}
