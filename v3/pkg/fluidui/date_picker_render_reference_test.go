//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image/color"
	"testing"
)

func TestDatePickerShowsItIsInvalid(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		opacityBackends(t, func(t *testing.T, r *Renderer) {
			r.Theme = theme
			ui, picker := datePickerFixture(t, nil)
			picker.Invalid = true
			if err := ui.Layout(ui.Viewport); err != nil {
				t.Fatal(err)
			}
			ui.Draw(r)
			wantOpacityPixel(t, r, 32, 88, color.RGBA(color.RGBAModel.Convert(theme.Destructive).(color.RGBA)))
		})
	}
}
