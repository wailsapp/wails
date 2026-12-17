package viewdoc

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

func (b *widgetCompiler) colorPicker(n *Node, w *fluidui.Widget, p Props) {
	value, valid := parseColor(p.str("value"), b.theme())
	if !valid {
		value = b.theme().Primary
		b.issueOn(n, "value", "Color picker value is not a supported colour")
	}
	compact := p.flag("compact")
	if compact && b.options.UI == nil {
		compact = false
		b.note(n, "compact", "Compact colour picker preview requires RenderOptions.UI")
	}
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: value, Alpha: p.flag("alpha"), Compact: compact, OnChange: func(changed color.NRGBA) {
		if b.options.OnColorChange != nil {
			b.options.OnColorChange(n.ID, changed)
		}
	}})
	if b.options.ColorPickers != nil {
		b.options.ColorPickers[n.ID] = picker
	}
	widgets := picker.Widgets(b.options.UI, w.ID, w.Parent)
	w.Flex = widgets[0].Flex
	w.Flex.NoShrink = true
	b.widgets = append(b.widgets, widgets[1:]...)
}
