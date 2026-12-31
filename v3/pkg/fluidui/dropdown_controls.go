package fluidui

import "image/color"

func (r *Renderer) DropdownItem(b Rect, option SelectOption, s State) {
	r.dropdownItem(b, option, s, menuLabelStyle)
}

func (r *Renderer) dropdownItem(b Rect, option SelectOption, s State, style iconLabelStyle) {
	if option.Kind == MenuSeparator {
		r.Separator(Rect{b.X - 4, b.Y + 4, b.W + 8, 1})
		return
	}
	if option.Kind == MenuLabel {
		inset := 8.
		if option.Inset {
			inset = 32
		}
		label := Rect{b.X + inset, b.Y, max(0, b.W-inset-8), b.H}
		r.clip(label, 0, func() {
			r.Text(label, option.Label, style.fontSize, 500, r.Theme.PopoverForeground, false)
		})
		return
	}
	draw := func() {
		var fg, bg color.Color = r.Theme.PopoverForeground, r.Theme.Accent
		if s.Focused {
			fg = r.Theme.AccentForeground
		}
		if option.Variant == Destructive {
			fg = r.Theme.Destructive
			opacity := .1
			if r.Theme.Dark {
				opacity = .2
			}
			bg = alpha(fg, opacity)
		}
		if s.Focused {
			r.Fill(b, r.Theme.Corner(RadiusSM), bg)
		}
		x := b.X + 8
		// A check or radio item with its own icon keeps the icon in line with its
		// neighbours' and shows its mark at the end of the row.
		markAtEnd := menuMarkAtEnd(option)
		if (option.Inset || option.Kind == MenuCheckbox || option.Kind == MenuRadio) && !markAtEnd {
			x = b.X + 32
		}
		right := b.X + b.W - 8
		mark := Rect{b.X + 7, b.Y + 8, 16, 16}
		if markAtEnd {
			mark.X = right - 16
			right -= 24
		}
		if len(option.Children) > 0 {
			r.icon(Rect{right - 16, b.Y + (b.H-16)/2, 16, 16}, "chevron-right", r.Theme.MutedForeground)
			right -= 24
		}
		if option.Shortcut != "" {
			right -= r.menuShortcut(Rect{x, b.Y, max(0, right-x), b.H}, option.Shortcut, max(1, style.fontSize-2)) + 16
		}
		if option.Detail != "" {
			right -= r.menuDetail(Rect{x, b.Y, max(0, right-x), b.H}, option, style) // menu_detail.go
		}
		icons := r.menuIcons(option)
		label := Rect{x, b.Y, max(0, right-x), b.H}
		r.clip(label, 0, func() { r.iconLabel(label, option.Label, icons, style, fg) })
		if option.Checked {
			if option.Kind == MenuCheckbox {
				r.icon(mark, "check", fg)
			}
			if option.Kind == MenuRadio {
				r.svgCircle(mark.X+4, mark.Y+4, 8, fg)
			}
		}
	}
	if option.Disabled {
		r.opacity(.5, func() { draw() })
		return
	}
	if s.Focused {
		draw()
	} else {
		r.composited(1, draw)
	}
}

func (r *Renderer) menuShortcut(b Rect, text string, size float64) float64 {
	runes := []rune(text)
	width := 0.
	tracking := size * .1
	advances := make([]float64, len(runes))
	for i, ch := range runes {
		advances[i], _ = r.Measure(string(ch), size, 400)
		width += advances[i] + tracking
	}
	r.clip(b, 0, func() {
		x := b.X + b.W - width
		for i, ch := range runes {
			r.Text(Rect{x, b.Y, advances[i] + tracking, b.H}, string(ch), size, 400, r.Theme.MutedForeground, false)
			x += advances[i] + tracking
		}
	})
	return width
}

// menuMarkAtEnd is a check or radio item that has an icon of its own: its mark goes at
// the row's end, so the icon lines up with the icons of the items around it.
func menuMarkAtEnd(option SelectOption) bool {
	return (option.Kind == MenuCheckbox || option.Kind == MenuRadio) && option.Icons.Leading.Valid()
}
