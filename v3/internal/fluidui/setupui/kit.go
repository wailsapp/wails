package setupui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// style is one of the web wizard's button looks. Each is a toolkit Button painted
// as the web draws it, so it keeps the Button's focus, keyboard and accessibility.
type style int

const (
	// styleBack: px-4 py-2 rounded-lg border-gray-300 text-gray-600, dark grey-600 and grey-400.
	styleBack style = iota
	// stylePrimary: px-5 py-2 rounded-lg border-red-500 text-red-600, dark text-red-400.
	stylePrimary
	// styleLink: the text-xs grey link under a page's buttons ("Not right now").
	styleLink
	// styleSolidRed: bg-red-500 text-white, the signing forms' Save.
	styleSolidRed
	// styleSolidBlue: bg-blue-600 text-white, Docker's downloads.
	styleSolidBlue
	// styleSoft: bg-gray-100 text-gray-700, dark grey-800 and grey-300.
	styleSoft
	// styleOutline: border-gray-300 text-gray-600 as Back, filling its width: Cancel.
	styleOutline
	// styleTextRed: a red text action, "+ Create a new GPG key".
	styleTextRed
	// styleTextBlue: a blue text link, "View logs" and "Docs ↗".
	styleTextBlue
	// styleFinish: bg-red-600 text-white, the last page's Finish setup.
	styleFinish
	// styleGhostIcon: an icon with no frame, the sidebar's footer buttons.
	styleGhostIcon
)

// button is a control in one of the web wizard's styles. Its size comes from the
// toolkit's button for the label, set to the web's height and padding.
func button(id, label string, s style) fluidui.Element {
	b := fluidui.Button(label).ID(id)
	// The web's px and py around a 14px label, whose line is 20px.
	padX, height, size := 16.0, 36.0, 14.0
	switch s {
	case styleLink, styleTextBlue:
		padX, height, size = 0, 16, 12
	case styleTextRed:
		padX, height = 0, 20
	case stylePrimary, styleFinish, styleSolidBlue, styleSolidRed:
		padX = 20
	case styleGhostIcon:
		return b.Size(24, 24)
	}
	b = b.Width(fluidui.Px(textWidth(label, size, 500) + 2*padX + 2)).Height(fluidui.Px(height))
	paint(b, s, nil, nil)
	return b
}

// iconButton is a button with lucide icons before and after its label.
func iconButton(id, label string, s style, before, after *lucide.Icon) fluidui.Element {
	b := button(id, label, s)
	extra := 0.0
	if before != nil {
		extra += 28
	}
	if after != nil {
		extra += 24
	}
	if b.Widget.Flex != nil && b.Widget.Flex.Width.Unit == fluidui.Px(1).Unit {
		b = b.Width(fluidui.Px(b.Widget.Flex.Width.Value + extra))
	}
	paint(b, s, before, after)
	return b
}

func paint(b fluidui.Element, s style, before, after *lucide.Icon) {
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		paintButton(r, w.Bounds, w.Text, s, state, before, after)
		return true
	}
}

func paintButton(r *fluidui.Renderer, b fluidui.Rect, label string, s style, state fluidui.ControlState, before, after *lucide.Icon) {
	dark := r.Theme.Dark
	disabled := state.Disabled
	var fill, edge, ink color.NRGBA
	size, weight := 14.0, 500
	switch s {
	case styleBack, styleOutline:
		edge = pick(r, gray300, gray600)
		ink = pick(r, gray600, gray400)
		if state.Hovered && !disabled {
			fill = pick(r, gray100, gray800)
		}
	case stylePrimary:
		edge, ink = red500, pick(r, red600, red400)
		if state.Hovered && !disabled {
			fill = alpha(red500, 0.1)
		}
		if disabled {
			edge, ink = pick(r, gray300, gray700), gray400
		}
	case styleLink:
		size, weight = 12, 400
		ink = pick(r, gray500, gray400)
		if state.Hovered {
			ink = pick(r, gray700, gray300)
		}
	case styleTextRed:
		ink = pick(r, red600, red400)
	case styleTextBlue:
		ink = pick(r, blue500, blue400)
		size, weight = 12, 400
	case styleSolidRed, styleFinish:
		fill, ink = red500, white
		if s == styleFinish {
			fill = red600
		}
		if state.Hovered && !disabled {
			fill = red600
		}
	case styleSolidBlue:
		fill, ink = blue600, white
		if state.Hovered && !disabled {
			fill = blue500
		}
	case styleSoft:
		fill, ink = pick(r, gray100, gray800), pick(r, gray700, gray300)
		if state.Hovered && !disabled {
			fill = pick(r, gray200, gray700)
		}
	case styleGhostIcon:
	}
	draw := func() {
		if fill.A > 0 {
			r.Fill(b, 8, fill)
		}
		if edge.A > 0 {
			r.Border(b, 8, 1, edge)
		}
		iconSize := 20.0
		if size <= 12 {
			iconSize = 12
		}
		tw, th := r.Measure(label, size, weight)
		total := tw
		if before != nil {
			total += iconSize + 8
		}
		if after != nil {
			total += 16 + 8
		}
		x := b.X + (b.W-total)/2
		if before != nil {
			_ = r.DrawIcon(fluidui.Rect{X: x, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}, *before, fluidui.IconOptions{Color: ink, StrokeWidth: 2})
			x += iconSize + 8
		}
		r.Text(fluidui.Rect{X: x, Y: b.Y + (b.H-th)/2, W: tw + 1, H: th}, label, size, weight, ink, false)
		if state.Focused && !disabled && (s == styleLink || s == styleTextRed || s == styleTextBlue) {
			// A link has no ring; a browser outlines it when focused: underline it.
			r.Fill(fluidui.Rect{X: x, Y: b.Y + (b.H+th)/2 + 1, W: tw, H: 1.5}, 0, ink)
		}
		x += tw + 8
		if after != nil {
			_ = r.DrawIcon(fluidui.Rect{X: x, Y: b.Y + (b.H-16)/2, W: 16, H: 16}, *after, fluidui.IconOptions{Color: ink, StrokeWidth: 2})
		}
		if state.Focused && !disabled && s != styleLink && s != styleTextRed && s != styleTextBlue {
			ring := red500
			if s == styleBack || s == styleOutline || s == styleSoft {
				ring = gray500
			}
			offset := deepDark
			if !dark {
				offset = white
			}
			r.Border(fluidui.Rect{X: b.X - 2, Y: b.Y - 2, W: b.W + 4, H: b.H + 4}, 10, 2, offset)
			r.Border(fluidui.Rect{X: b.X - 4, Y: b.Y - 4, W: b.W + 8, H: b.H + 8}, 12, 2, ring)
		}
	}
	if disabled && (s == styleSolidRed || s == styleFinish || s == styleSolidBlue || s == styleTextRed) {
		r.WithOpacity(0.5, draw)
		return
	}
	draw()
}

// icon is a pointer to a lucide icon, for iconButton.
func icon(i lucide.Icon) *lucide.Icon { return &i }

// title is a page heading: text-2xl font-semibold tracking-tight.
func title(id, s string) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(24).Weight(600).TextAlign(fluidui.TextAlignCenter)
}

// heading is a smaller heading: text-xl or text-lg font-semibold.
func heading(id, s string, size float64) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(size).Weight(600).TextAlign(fluidui.TextAlignCenter)
}

// subtitle is a page's line under its heading: text-base grey-500, dark grey-400.
func subtitle(id, s string) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(16).Muted().TextAlign(fluidui.TextAlignCenter)
}

// small is text-xs grey-500.
func small(id, s string) fluidui.Element {
	return fluidui.Text(s).ID(id).FontSize(12).Muted()
}

// smallCentred is text-xs grey-500, centred.
func smallCentred(id, s string) fluidui.Element {
	return small(id, s).TextAlign(fluidui.TextAlignCenter)
}

// spacer takes the space left in a flex row or column.
func spacer(id string) fluidui.Element {
	return fluidui.FlexColumn().ID(id).Grow(1)
}

// gap is a fixed space in a column: Tailwind's mb-N between two blocks.
func gap(id string, px float64) fluidui.Element {
	return fluidui.FlexColumn().ID(id).Height(fluidui.Px(px)).NoShrink()
}

// custom is a painted element of a fixed size.
func custom(id string, w, h float64, paint func(*fluidui.Renderer, fluidui.Rect)) fluidui.Element {
	return fluidui.NewCustom(paint).ID(id).Width(fluidui.Px(w)).Height(fluidui.Px(h)).NoShrink()
}

// badge is a filled circle with an icon in it: the web's "w-20 h-20 rounded-full
// bg-green-500/20" check, and the like.
func badge(id string, size, iconSize float64, rounded float64, bg func(*fluidui.Renderer) color.NRGBA, i lucide.Icon, ink func(*fluidui.Renderer) color.NRGBA, stroke float64) fluidui.Element {
	return custom(id, size, size, func(r *fluidui.Renderer, b fluidui.Rect) {
		radius := size / 2
		if rounded > 0 {
			radius = rounded
		}
		r.Fill(b, radius, bg(r))
		_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-iconSize)/2, Y: b.Y + (b.H-iconSize)/2, W: iconSize, H: iconSize}, i, fluidui.IconOptions{Color: ink(r), StrokeWidth: stroke})
	})
}

// fixed is a colour that is the same in light and dark.
func fixed(c color.NRGBA) func(*fluidui.Renderer) color.NRGBA {
	return func(*fluidui.Renderer) color.NRGBA { return c }
}

// modal is a colour with a light and a dark value.
func modal(light, dark color.NRGBA) func(*fluidui.Renderer) color.NRGBA {
	return func(r *fluidui.Renderer) color.NRGBA { return pick(r, light, dark) }
}

// greenCheck is the green ticked circle the web wizard shows when something is
// ready: w-20 h-20 by default, w-16 h-16 on the smaller pages.
func greenCheck(id string, size float64) fluidui.Element {
	iconSize := size / 2
	return badge(id, size, iconSize, 0, fixed(alpha(green500, 0.2)), lucide.Check, fixed(green500), 2.5)
}

// actions is a row of buttons centred under a page, with an optional link under it:
// the web's "flex flex-col items-center gap-2" footer.
func actions(id string, row []fluidui.Element, link fluidui.Element, linkGap float64) fluidui.Element {
	children := []fluidui.Element{fluidui.FlexRow(row...).ID(id + "-row").Gap(12).Align(fluidui.AlignCenter)}
	if link.Widget != nil {
		children = append(children, link)
	}
	return fluidui.FlexColumn(children...).ID(id).Gap(linkGap).Align(fluidui.AlignCenter).NoShrink()
}

// none is no element, for actions without a link.
var none fluidui.Element

// sized is a button with the web's own padding and height for it.
func sized(id, label string, s style, padX, height float64) fluidui.Element {
	size := 14.0
	if s == styleLink || s == styleTextBlue {
		size = 12
	}
	return button(id, label, s).Width(fluidui.Px(textWidth(label, size, 500) + 2*padX + 2)).Height(fluidui.Px(height))
}
