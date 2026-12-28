//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTextFieldFrameUsesReferenceThemeTokens(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rest := paintTextField(t, tc.theme, fluidui.ControlState{})
			if len(rest.fills) != 1 || rest.fills[0].ink != tc.theme.Card ||
				rest.fills[0].radius != TextFieldRadius {
				t.Fatalf("rest fill = %#v, want card surface with %d px radius", rest.fills, TextFieldRadius)
			}
			if len(rest.borders) != 1 || rest.borders[0].ink != tc.theme.Border ||
				rest.borders[0].width != 1 {
				t.Fatalf("rest border = %#v, want theme border at 1 px", rest.borders)
			}
			if len(rest.shadows) != 0 || len(rest.opacities) != 0 {
				t.Fatalf("rest effects = shadows %#v opacities %v", rest.shadows, rest.opacities)
			}

			focused := paintTextField(t, tc.theme, fluidui.ControlState{State: fluidui.State{Focused: true}})
			if len(focused.borders) != 1 || focused.borders[0].ink != tc.theme.Primary ||
				focused.borders[0].width != 2 {
				t.Fatalf("focused border = %#v, want accent at 2 px", focused.borders)
			}
			if len(focused.shadows) != 1 {
				t.Fatalf("focused shadows = %#v, want one accent glow", focused.shadows)
			}
			glow := focused.shadows[0]
			if glow.ink != alphaColor(tc.theme.Primary, .25) || glow.blur != 6 {
				t.Fatalf("focused glow = %#v", glow)
			}

			invalid := paintTextField(t, tc.theme, fluidui.ControlState{State: fluidui.State{Invalid: true, Focused: true}})
			if len(invalid.borders) != 1 || invalid.borders[0].ink != tc.theme.Destructive {
				t.Fatalf("invalid border = %#v, want destructive", invalid.borders)
			}
			if len(invalid.shadows) != 1 || invalid.shadows[0].ink != alphaColor(tc.theme.Destructive, .25) {
				t.Fatalf("invalid glow = %#v, want destructive", invalid.shadows)
			}

			disabled := paintTextField(t, tc.theme, fluidui.ControlState{State: fluidui.State{Disabled: true, Focused: true}})
			if len(disabled.borders) != 1 || disabled.borders[0].ink != tc.theme.Border ||
				disabled.borders[0].width != 1 {
				t.Fatalf("disabled border = %#v, want resting border", disabled.borders)
			}
			if len(disabled.shadows) != 0 {
				t.Fatalf("disabled shadows = %#v, want none", disabled.shadows)
			}
			if len(disabled.opacities) != 1 || disabled.opacities[0] != TextFieldDisabledOpacity {
				t.Fatalf("disabled opacity = %v, want %g", disabled.opacities, TextFieldDisabledOpacity)
			}

			mid := paintTextField(t, tc.theme, fluidui.ControlState{
				State: fluidui.State{Progress: &fluidui.InteractionProgress{Focus: .5}},
			})
			if len(mid.borders) != 1 || mid.borders[0].width != 1.5 ||
				mid.borders[0].ink != mixInk(tc.theme.Border, tc.theme.Primary, .5) {
				t.Fatalf("mid-focus border = %#v", mid.borders)
			}
		})
	}
}

func paintTextField(t *testing.T, theme fluidui.Theme, state fluidui.ControlState) *textFieldRecordingGPU {
	t.Helper()
	gpu := &textFieldRecordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	field := NewTextField("field", TextFieldProps{})
	field.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 200, H: TextFieldHeight}
	if !field.Widget.PaintFrame(r, field.Widget, state) {
		t.Fatal("text field frame deferred to the default input frame")
	}
	return gpu
}
