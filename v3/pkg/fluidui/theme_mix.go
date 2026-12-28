package fluidui

import (
	"image/color"
	"math"
)

// MixTheme returns the theme a fraction t of the way from first to second, for
// morphing one theme into another. Dark follows whichever end is nearer.
func MixTheme(first, second Theme, t float64) Theme {
	t = clamp(t, 0, 1)
	mixed := second
	if t < .5 {
		mixed.Dark = first.Dark
	}
	mixed.Radius = first.Radius + (second.Radius-first.Radius)*t
	for i := range mixed.Lights {
		mixed.Lights[i] = mixLight(first.Lights[i], second.Lights[i], t)
	}
	for _, pair := range [][3]*color.NRGBA{
		{&mixed.Background, &first.Background, &second.Background}, {&mixed.Foreground, &first.Foreground, &second.Foreground},
		{&mixed.Card, &first.Card, &second.Card}, {&mixed.CardForeground, &first.CardForeground, &second.CardForeground},
		{&mixed.Popover, &first.Popover, &second.Popover}, {&mixed.PopoverForeground, &first.PopoverForeground, &second.PopoverForeground},
		{&mixed.Primary, &first.Primary, &second.Primary}, {&mixed.PrimaryForeground, &first.PrimaryForeground, &second.PrimaryForeground},
		{&mixed.Secondary, &first.Secondary, &second.Secondary}, {&mixed.SecondaryForeground, &first.SecondaryForeground, &second.SecondaryForeground},
		{&mixed.Muted, &first.Muted, &second.Muted}, {&mixed.MutedForeground, &first.MutedForeground, &second.MutedForeground},
		{&mixed.Accent, &first.Accent, &second.Accent}, {&mixed.AccentForeground, &first.AccentForeground, &second.AccentForeground},
		{&mixed.Destructive, &first.Destructive, &second.Destructive}, {&mixed.DestructiveForeground, &first.DestructiveForeground, &second.DestructiveForeground},
		{&mixed.Border, &first.Border, &second.Border}, {&mixed.Input, &first.Input, &second.Input}, {&mixed.Ring, &first.Ring, &second.Ring},
		{&mixed.Sidebar, &first.Sidebar, &second.Sidebar}, {&mixed.SidebarForeground, &first.SidebarForeground, &second.SidebarForeground},
		{&mixed.SidebarPrimary, &first.SidebarPrimary, &second.SidebarPrimary}, {&mixed.SidebarPrimaryForeground, &first.SidebarPrimaryForeground, &second.SidebarPrimaryForeground},
		{&mixed.SidebarAccent, &first.SidebarAccent, &second.SidebarAccent}, {&mixed.SidebarAccentForeground, &first.SidebarAccentForeground, &second.SidebarAccentForeground},
		{&mixed.SidebarBorder, &first.SidebarBorder, &second.SidebarBorder}, {&mixed.SidebarRing, &first.SidebarRing, &second.SidebarRing},
	} {
		*pair[0] = mixColor(*pair[1], *pair[2], t)
	}
	for i := range mixed.Chart {
		mixed.Chart[i] = mixColor(first.Chart[i], second.Chart[i], t)
	}
	return mixed
}

// Progress returns how far the transition has eased after elapsed seconds, and
// whether it has finished. A spring has no fixed length, so it is treated as an
// instant change here.
func (t Transition) Progress(elapsed float64) (float64, bool) {
	if t.Duration <= 0 || elapsed >= t.Duration {
		return 1, true
	}
	return t.Easing.curve()(clamp(elapsed/t.Duration, 0, 1)), false
}

// mixLight moves a light: its strength and height part of the way, its colour
// mixed, and its angle round the shorter way. A light coming on or going out keeps
// the lit end's colour and place, and only its strength changes.
func mixLight(first, second Light, t float64) Light {
	// The ends are the lights themselves: a morph that has finished compares equal.
	if t <= 0 {
		return first
	}
	if t >= 1 {
		return second
	}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	ink := func(l Light) color.NRGBA {
		if l.Color == (color.NRGBA{}) {
			return white
		}
		return l.Color
	}
	height := func(l Light) float64 {
		if l.Height <= 0 {
			return 1
		}
		return l.Height
	}
	switch {
	case first.Intensity <= 0:
		first.Color, first.Angle, first.Height = second.Color, second.Angle, second.Height
	case second.Intensity <= 0:
		second.Color, second.Angle, second.Height = first.Color, first.Angle, first.Height
	}
	turn := math.Mod(second.Angle-first.Angle+540, 360) - 180
	mixed := Light{
		Intensity: first.Intensity + (second.Intensity-first.Intensity)*t,
		Angle:     first.Angle + turn*t,
		Height:    height(first) + (height(second)-height(first))*t,
	}
	if first.Color != second.Color {
		mixed.Color = mixColor(ink(first), ink(second), t)
	} else {
		mixed.Color = second.Color
	}
	return mixed
}
