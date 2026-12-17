package fluidui

import (
	"image/color"
)

// MarkupPalette colours source-like text: markup in an outline, CSS in a
// property list. Markup returns the palette for a theme; the dark and light
// variants keep the same vivid hues at contrast with their backgrounds.
type MarkupPalette struct {
	Tag, AttributeName, AttributeValue, Text, Comment color.NRGBA
	Property, Value, Keyword, Number, String          color.NRGBA
	Muted, Selection, Highlight                       color.NRGBA
}

func MarkupColors(t Theme) MarkupPalette {
	if t.Dark {
		// Vivid syntax hues one stop brighter than the base so they glow on the
		// navy-glass panels without losing contrast.
		return MarkupPalette{
			Tag: RGB(0x8ab4ff), AttributeName: RGB(0x7dd3fc), AttributeValue: RGB(0xfbbf24), Text: t.Foreground, Comment: RGB(0x93a4c0),
			Property: RGB(0x7dd3fc), Value: RGB(0xe6eeff), Keyword: RGB(0xc4b5fd), Number: RGB(0x6ee7b7), String: RGB(0xfbbf24),
			Muted: t.MutedForeground, Selection: mixInk(t.Primary, t.Background, .58), Highlight: mixInk(RGB(0xf5c542), t.Background, .74),
		}
	}
	// Light keeps the same hue family darker and more saturated so the airy
	// page stays legible instead of washed out.
	return MarkupPalette{
		Tag: RGB(0x2563eb), AttributeName: RGB(0x0e7490), AttributeValue: RGB(0xb45309), Text: t.Foreground, Comment: RGB(0x5a6b85),
		Property: RGB(0xbe123c), Value: t.Foreground, Keyword: RGB(0x7c3aed), Number: RGB(0x047857), String: RGB(0x1a48cc),
		Muted: t.MutedForeground, Selection: mixInk(t.Primary, t.Background, .78), Highlight: mixInk(RGB(0xf5c542), t.Background, .58),
	}
}
