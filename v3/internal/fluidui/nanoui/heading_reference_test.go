//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestHeadingPaintUsesThemeForeground(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpu := &headingRecordingGPU{recordingGPU: &recordingGPU{}}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 80, 1, tc.theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			level := HeadingLevel3
			metrics := HeadingStyle(level)
			heading := NewHeading("heading", "Heading text", HeadingProps{Level: level})
			heading.Widget.Bounds = fluidui.Rect{X: 4, Y: 6, W: 200, H: metrics.LineHeight}
			if !heading.Widget.PaintControl(r, heading.Widget, fluidui.ControlState{}) {
				t.Fatal("heading painter declined the text run")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("painted %d text runs, want 1", len(gpu.texts))
			}
			got := gpu.texts[0]
			if got.text != "Heading text" || got.size != metrics.Size || got.weight != metrics.Weight {
				t.Fatalf("text run = %+v, want size %g weight %d", got, metrics.Size, metrics.Weight)
			}
			if got.ink != tc.theme.Foreground {
				t.Fatalf("heading ink = %v, want theme foreground %v", got.ink, tc.theme.Foreground)
			}
			if contrast(got.ink, tc.theme.Background) < 4.5 || contrast(got.ink, tc.theme.Card) < 4.5 {
				t.Fatalf("heading contrast %.2f/%.2f is below 4.5", contrast(got.ink, tc.theme.Background), contrast(got.ink, tc.theme.Card))
			}
		})
	}
}

func TestDisabledHeadingUsesMutedThemeInk(t *testing.T) {
	theme := Light()
	gpu := &headingRecordingGPU{recordingGPU: &recordingGPU{}}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 80, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	heading := NewHeading("heading", "Heading text", HeadingProps{Level: HeadingLevel4})
	heading.Widget.Bounds = fluidui.Rect{X: 0, Y: 0, W: 200, H: HeadingStyle(HeadingLevel4).LineHeight}
	heading.Widget.PaintControl(r, heading.Widget, fluidui.ControlState{State: fluidui.State{Disabled: true}})
	if len(gpu.texts) != 1 || gpu.texts[0].ink != theme.MutedForeground {
		t.Fatalf("disabled heading paint = %+v, want muted foreground %v", gpu.texts, theme.MutedForeground)
	}
}
