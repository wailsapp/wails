//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNanoSliderPaintUsesReferenceGeometryAndTheme(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{{"light", Light()}, {"dark", Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &sliderRecordingGPU{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 40, 1, tc.theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			paintNanoSlider(r, fluidui.Rect{X: 10, Y: 0, W: 200, H: SliderHeight}, .25, fluidui.ControlState{
				State: fluidui.State{Hovered: true, Focused: true, Progress: &fluidui.InteractionProgress{Hover: .5, Focus: .75}},
			})
			r.Close()
			assertSliderPaintFills(t, backend, tc.theme)
			assertSliderPaintFeedback(t, backend, tc.theme)
		})
	}
}

func assertSliderPaintFills(t *testing.T, backend *sliderRecordingGPU, theme fluidui.Theme) {
	t.Helper()
	if len(backend.fills) != 3 {
		t.Fatalf("fills = %d, want track, accent range and thumb", len(backend.fills))
	}
	track, accent, thumb := backend.fills[0], backend.fills[1], backend.fills[2]
	if track.bounds != (fluidui.Rect{X: 19, Y: 9, W: 182, H: SliderTrackHeight}) || track.radius != 2 || track.ink != theme.Muted {
		t.Errorf("track = %+v, want slim themed track", track)
	}
	if accent.bounds != (fluidui.Rect{X: 19, Y: 9, W: 45.5, H: SliderTrackHeight}) || accent.ink != theme.Primary {
		t.Errorf("accent range = %+v", accent)
	}
	if thumb.bounds != (fluidui.Rect{X: 56, Y: 2, W: SliderKnobSize, H: SliderKnobSize}) || thumb.radius != 9 || thumb.ink != theme.Card {
		t.Errorf("thumb = %+v", thumb)
	}
}

func assertSliderPaintFeedback(t *testing.T, backend *sliderRecordingGPU, theme fluidui.Theme) {
	t.Helper()
	if len(backend.shadows) != 1 || backend.shadows[0].blur != 4 || len(backend.borders) != 2 {
		t.Fatalf("hover/focus effects: shadows=%+v borders=%+v", backend.shadows, backend.borders)
	}
	if backend.borders[0].color != mixInk(theme.Border, theme.Primary, .5) {
		t.Errorf("hover border = %v", backend.borders[0].color)
	}
	thumb := backend.fills[2]
	if backend.borders[1].bounds != thumb.bounds.Inset(-3) || backend.borders[1].color != sliderAlpha(theme.Ring, .65*.75) {
		t.Errorf("focus ring = %+v", backend.borders[1])
	}
}

func TestNanoSliderPaintShrinksThumbWhilePressed(t *testing.T) {
	backend := &sliderRecordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 40, 1, Light(), backend)
	if err != nil {
		t.Fatal(err)
	}
	paintNanoSlider(r, fluidui.Rect{W: 200, H: SliderHeight}, .5, fluidui.ControlState{Pressed: true})
	r.Close()
	if len(backend.fills) != 3 || backend.fills[2].bounds.W != SliderKnobSize-1 || backend.fills[2].bounds.H != SliderKnobSize-1 {
		t.Fatalf("pressed thumb = %+v", backend.fills)
	}
}
