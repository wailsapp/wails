package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// ColorPickerGallery demonstrates the same picker inline and in a popover.
func ColorPickerGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	selected := color.NRGBA{59, 130, 246, 210}
	status := "Drag the colour field, or use arrow keys. Shift makes larger steps."
	inline := NewColorPicker(ColorPickerOptions{Color: selected, Alpha: true, OnChange: func(c color.NRGBA) { selected = c }, OnCommit: func(c color.NRGBA) { status = "Selected " + FormatHexColor(c, true) }})
	widgets := inline.Widgets(app, "color-inline", "")
	widgets[0].Bounds = Rect{X: 32, Y: 110, W: 330, H: 276}
	widgets[0].Flex.Width = Px(330)
	if err := app.AddWidgets(widgets...); err != nil {
		panic(err)
	}
	compact := NewColorPicker(ColorPickerOptions{Color: color.NRGBA{168, 85, 247, 255}, Alpha: true, Compact: true, OnCommit: func(c color.NRGBA) { status = "Compact picker selected " + FormatHexColor(c, true) }})
	widgets = compact.Widgets(app, "color-compact", "")
	widgets[0].Bounds = Rect{X: 414, Y: 122, W: 306, H: 32}
	widgets[0].Flex.Width = Px(306)
	if err := app.AddWidgets(widgets...); err != nil {
		panic(err)
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Color picker", 22, 600, r.Theme.Foreground, false)
		r.Text(Rect{32, 62, 708, 22}, "Saturation, brightness, hue and transparency", 14, 400, r.Theme.MutedForeground, false)
		r.Text(Rect{414, 92, 306, 22}, "Compact picker", 12, 500, r.Theme.Foreground, false)
		preview := Rect{414, 202, 306, 170}
		paintColorChecker(r, preview)
		r.Fill(preview, 0, selected)
		r.Border(preview, 0, 1, r.Theme.Border)
		r.Text(Rect{414, 386, 306, 22}, FormatHexColor(selected, true), 14, 500, r.Theme.Foreground, false)
		galleryFooter(r, status)
	}
}
