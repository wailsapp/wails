package fluidui

import "image/color"

// Recolor changes colours of a palette, as CSS's colour and background-color change
// what an element and its children draw with. Each is a color.Color: a ThemeColor is
// read from the palette it changes, so ColorPrimary is that palette's Primary, and nil
// keeps the palette's own. Both are read from the palette before either changes it.
//
//	w.Recolor = &fluidui.Recolor{Ink: fluidui.ColorPrimary}
type Recolor struct {
	// Ink colours text and icons: the palette's Foreground and the foregrounds of
	// Primary, Accent and Popover.
	Ink color.Color
	// Fill colours faces: the palette's Background, Card, Primary, Accent and Muted.
	Fill color.Color
}

// Over returns theme with the colours r gives it. A nil Recolor changes nothing.
func (r *Recolor) Over(theme Theme) Theme {
	if r == nil {
		return theme
	}
	out := theme
	if r.Fill != nil {
		c := colorIn(r.Fill, theme)
		out.Background, out.Card, out.Primary, out.Accent, out.Muted = c, c, c, c, c
	}
	if r.Ink != nil {
		c := colorIn(r.Ink, theme)
		out.Foreground, out.PrimaryForeground, out.AccentForeground, out.PopoverForeground = c, c, c, c
	}
	return out
}

// colorIn is c as a palette draws it: a ThemeColor is that palette's.
func colorIn(c color.Color, theme Theme) color.NRGBA {
	if themed, ok := c.(ThemeColor); ok {
		return themed.In(theme)
	}
	return nrgba(c)
}
