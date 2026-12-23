package fluidui

import "image/color"

// Tone is a named colour for a component, independent of its Variant: a Success
// badge, a Warning alert, a Purple toggle, Muted text. Each tone has a light and a dark
// value, picked from the active theme. Use Element.Color for a colour of your own.
type Tone string

// One declaration each, so that go doc lists them all.

const ToneNone Tone = ""
const ToneSuccess Tone = "success"
const ToneWarning Tone = "warning"
const ToneInfo Tone = "info"
const TonePurple Tone = "purple"
const TonePink Tone = "pink"
const ToneTeal Tone = "teal"

// ToneMuted is the theme's quieter text colour, in each skin, light and dark. It is
// for text and typography, and has no accent to give a control.
const ToneMuted Tone = "muted"

// ToneDestructive is the theme's destructive colour, the one a Destructive button
// has, in each skin, light and dark: for an error state, such as a failed task's
// StatusDot. Tones does not list it, as Variant Destructive already gives a control
// that look.
const ToneDestructive Tone = "destructive"

// Tones lists the built-in accent tones.
func Tones() []Tone {
	return []Tone{ToneSuccess, ToneWarning, ToneInfo, TonePurple, TonePink, ToneTeal}
}

var toneColors = map[Tone][2]color.NRGBA{ // light, dark
	ToneSuccess: {RGB(0x16a34a), RGB(0x22c55e)},
	ToneWarning: {RGB(0xd97706), RGB(0xf59e0b)},
	ToneInfo:    {RGB(0x2563eb), RGB(0x3b82f6)},
	TonePurple:  {RGB(0x7c3aed), RGB(0xa78bfa)},
	TonePink:    {RGB(0xdb2777), RGB(0xf472b6)},
	ToneTeal:    {RGB(0x0d9488), RGB(0x2dd4bf)},
}

// toneInk is a built-in tone's colour in theme, or its foreground for a tone
// that has none.
func toneInk(tone Tone, theme Theme) color.NRGBA {
	if ink, ok := toneAccent(tone, theme); ok {
		return ink
	}
	return theme.Foreground
}

// toneAccent is an accent tone's colour in theme. ToneMuted and ToneNone have none.
func toneAccent(tone Tone, theme Theme) (color.NRGBA, bool) {
	if tone == ToneDestructive {
		return theme.Destructive, true
	}
	pair, ok := toneColors[tone]
	switch {
	case !ok:
		return color.NRGBA{}, false
	case theme.Dark:
		return pair[1], true
	}
	return pair[0], true
}

// validTone reports whether tone is one of the toolkit's tones.
func validTone(tone Tone) bool {
	_, accent := toneColors[tone]
	return accent || tone == ToneNone || tone == ToneMuted || tone == ToneDestructive
}

// accent resolves a widget's accent colour: its custom colour, else its tone.
func (w *Widget) accent(theme Theme) (color.NRGBA, bool) {
	if w.AccentColor.A != 0 {
		return w.AccentColor, true
	}
	return toneAccent(w.Tone, theme)
}

// textColor is the colour of a text widget that would otherwise paint in fallback.
func (w *Widget) textColor(r *Renderer, fallback color.NRGBA) color.NRGBA {
	if w.Tone == ToneMuted && w.AccentColor.A == 0 {
		return r.Theme.MutedForeground
	}
	if accent, ok := w.accent(r.Theme); ok {
		return accent
	}
	return fallback
}

// applyTone recolours the renderer's theme for one widget's paint and returns
// the function that restores it. Controls paint from Primary, Muted and
// Foreground, so retargeting those recolours every kind without per-kind code.
func (ui *UI) applyTone(r *Renderer, w *Widget) func() {
	accent, ok := w.accent(r.Theme)
	if !ok {
		return func() {}
	}
	saved := r.Theme
	t := &r.Theme
	onAccent := RGB(0xffffff)
	soft := func(a float64) color.NRGBA { return color.NRGBA{accent.R, accent.G, accent.B, uint8(255 * a)} }
	t.Ring = accent
	switch w.Kind {
	case BadgeKind:
		switch w.Variant {
		case Secondary:
			t.Secondary, t.SecondaryForeground = soft(.16), accent
		case Outline:
			t.Border, t.Foreground = accent, accent
		case Destructive:
		default:
			t.Primary, t.PrimaryForeground = accent, onAccent
		}
	case ToggleKind, ToggleGroupKind:
		if w.Checked {
			t.Muted, t.Foreground = soft(.16), accent
		}
	case AlertKind:
		t.Destructive = accent
	default:
		t.Primary, t.PrimaryForeground = accent, onAccent
	}
	return func() { r.Theme = saved }
}
