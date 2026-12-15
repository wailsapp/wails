//go:build linux || darwin || windows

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
