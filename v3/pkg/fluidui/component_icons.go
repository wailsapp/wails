package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// IconSlots composes Lucide icons before and after a component's text. It is the
// preferred way to put an icon in a component: the icons are typed lucide.Icon
// values checked when the code compiles. Element.Icon(name) does the same from a
// string name, and NewIcon makes an icon that stands on its own. The
// component owns size, spacing, state colours and disabled opacity. For a
// control that shows only its icon, set IconOnly on ButtonProps or ToggleProps.
// Options overrides the icons' colour or stroke, not the label's appearance.
// Typed icons require the GPU IconBackend, just like Renderer.DrawIcon.
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	legacy            string
}

func (icons IconSlots) withFallback(name string) IconSlots {
	if !icons.Leading.Valid() {
		icons.legacy = name
	}
	return icons
}

func (icons IconSlots) hasLeading() bool { return icons.Leading.Valid() || icons.legacy != "" }
func (icons IconSlots) any() bool        { return icons.hasLeading() || icons.Trailing.Valid() }

func (icons IconSlots) extraWidth(text string, size, gap float64) float64 {
	count := 0
	if icons.hasLeading() {
		count++
	}
	if icons.Trailing.Valid() {
		count++
	}
	if count == 0 {
		return 0
	}
	gaps := count
	if text == "" {
		gaps--
	}
	return float64(count)*size + float64(gaps)*gap
}

func (r *Renderer) slotIcon(b Rect, glyph lucide.Icon, legacy string, options IconOptions, ink color.Color) {
	if options.Color == nil {
		options.Color = ink
	}
	if glyph.Valid() {
		if err := r.DrawIcon(b, glyph, options); err != nil {
			panic(err)
		}
	} else if legacy != "" {
		r.icon(b, legacy, color.NRGBAModel.Convert(options.Color).(color.NRGBA))
	}
}

type iconLabelStyle struct {
	fontSize, iconSize, gap float64
	weight                  int
	centered                bool
}

var buttonLabelStyle = iconLabelStyle{14, 16, 8, 500, true}
var badgeLabelStyle = iconLabelStyle{12, 12, 4, 500, true}
var tabLabelStyle = iconLabelStyle{14, 16, 6, 500, true}
var menuLabelStyle = iconLabelStyle{14, 16, 8, 400, false}

// DrawControlLabel draws an action label and its leading/trailing icons without
// painting a control surface: centred, unless the widget sets LabelStart. Skins
// supply the content bounds, text style and state colour; icons retain the
// standard 16px size and 8px gap. Long labels are ellipsized and all content is
// clipped to bounds. Zero text style fields use the standard 14px medium label.
func (r *Renderer) DrawControlLabel(bounds Rect, w *Widget, textStyle TextProps, ink color.Color) {
	r.drawIconLabel(bounds, w.Text, w.componentIcons(), textStyle, ink, !w.LabelStart)
}

// DrawIconLabel draws left-aligned text with optional leading and trailing
// icons. All content is clipped and long labels are ellipsized.
func (r *Renderer) DrawIconLabel(bounds Rect, text string, icons IconSlots, textStyle TextProps, ink color.Color) {
	r.drawIconLabel(bounds, text, icons, textStyle, ink, false)
}

// DrawSelectLabel resolves a select's current option and icon precedence, then
// draws only its content. A skin supplies the field and chevron separately.
func (r *Renderer) DrawSelectLabel(bounds Rect, w *Widget, textStyle TextProps, ink color.Color) {
	r.DrawIconLabel(bounds, selectLabel(w), selectIcons(w), textStyle, ink)
}

func (r *Renderer) drawIconLabel(bounds Rect, text string, icons IconSlots, textStyle TextProps, ink color.Color, centered bool) {
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	style := buttonLabelStyle
	style.centered = centered
	if textStyle.Size > 0 {
		style.fontSize = textStyle.Size
	}
	if textStyle.Weight > 0 {
		style.weight = textStyle.Weight
	}
	if !icons.any() {
		if width, _ := r.Measure(text, style.fontSize, style.weight); width > bounds.W {
			text = r.ellipsize(text, style.fontSize, style.weight, bounds.W)
		}
	}
	r.clip(bounds, 0, func() { r.iconLabel(bounds, text, icons, style, ink) })
}

// iconLabel keeps icons at their component size and clips long labels into the
// remaining space. The returned text bounds also place link underlines.
func (r *Renderer) iconLabel(b Rect, text string, icons IconSlots, style iconLabelStyle, ink color.Color) Rect {
	if !icons.any() {
		r.Text(b, text, style.fontSize, style.weight, ink, style.centered)
		return b
	}
	width, _ := r.Measure(text, style.fontSize, style.weight)
	extra := icons.extraWidth(text, style.iconSize, style.gap)
	available := max(0, b.W-extra)
	if width > available {
		text = r.ellipsize(text, style.fontSize, style.weight, available)
		width = available
	}
	x := b.X
	if style.centered {
		x += max(0, (b.W-width-extra)/2)
	}
	y := b.Y + (b.H-style.iconSize)/2
	label := Rect{x, b.Y, width, b.H}
	r.clip(b, 0, func() {
		if icons.hasLeading() {
			r.slotIcon(Rect{x, y, style.iconSize, style.iconSize}, icons.Leading, icons.legacy, icons.Options, ink)
			x += style.iconSize
			if text != "" || icons.Trailing.Valid() {
				x += style.gap
			}
		}
		label.X = x
		if text != "" && width > 0 {
			r.clip(label, 0, func() { r.Text(label, text, style.fontSize, style.weight, ink, false) })
			x += width + style.gap
		}
		if icons.Trailing.Valid() {
			r.slotIcon(Rect{x, y, style.iconSize, style.iconSize}, icons.Trailing, "", icons.Options, ink)
		}
	})
	return label
}

func (r *Renderer) ellipsize(text string, size float64, weight int, width float64) string {
	ellipsis, _ := r.Measure("…", size, weight)
	if width < ellipsis {
		return ""
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		measured, _ := r.Measure(string(runes[:mid])+"…", size, weight)
		if measured <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…"
}

func (w *Widget) componentIcons() IconSlots { return w.Icons.withFallback(w.Icon) }

func (r *Renderer) buttonContentSize(text string, icons IconSlots) (float64, float64) {
	width, _ := r.Measure(text, 14, 500)
	if icons.any() && text == "" {
		return max(36, icons.extraWidth(text, 16, 8)+16), 36
	}
	padding := 32.
	if icons.any() {
		padding = 24 // shadcn's default button uses px-3 with an icon.
	}
	return width + icons.extraWidth(text, 16, 8) + padding, 36
}

func selectIcons(w *Widget) IconSlots {
	if icons := w.componentIcons(); icons.any() {
		return icons
	}
	for _, option := range w.Options {
		if option.Value == w.Choice {
			return option.Icons
		}
	}
	return IconSlots{}
}

func (r *Renderer) menuIcons(option SelectOption) IconSlots {
	icons := option.Icons
	if icons.Options.Color == nil {
		icons.Options.Color = r.Theme.MutedForeground
		if option.Variant == Destructive {
			icons.Options.Color = r.Theme.Destructive
		}
	}
	return icons
}
