//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestLabelPaintsMutedInkInLightAndDarkThemes(t *testing.T) {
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

			e := NewLabel("label", "Secondary description")
			e.Widget.Bounds = fluidui.Rect{X: 8, Y: 10, W: 160, H: 18}
			if !e.Widget.PaintControl(r, e.Widget, fluidui.ControlState{}) {
				t.Fatal("label painter deferred to the default text paint")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("text draws = %d, want 1", len(gpu.texts))
			}
			got := gpu.texts[0]
			if got.text != "Secondary description" || got.size != LabelSize || got.weight != LabelWeight {
				t.Fatalf("text draw = %+v", got)
			}
			want := textInk(tc.theme, TextToneMuted)
			if got.ink != want {
				t.Fatalf("ink = %v, want muted theme ink %v", got.ink, want)
			}
			if ratio := contrastRatio(got.ink, tc.theme.Background); ratio < TextMinimumContrast {
				t.Errorf("label on background = %.2f, want >= %.1f", ratio, TextMinimumContrast)
			}
			if ratio := contrastRatio(got.ink, tc.theme.Card); ratio < TextMinimumContrast {
				t.Errorf("label on card = %.2f, want >= %.1f", ratio, TextMinimumContrast)
			}
		})
	}
}
