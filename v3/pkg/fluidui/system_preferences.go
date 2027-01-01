package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"time"
)

// PreferenceFields marks values supplied by the platform. Missing settings do
// not overwrite an application's choice; false is a meaningful known value.
type PreferenceFields uint32

const (
	PreferenceColorScheme PreferenceFields = 1 << iota
	PreferenceAccent
	PreferenceHighContrast
	PreferenceTextScale
	PreferenceReducedMotion
	PreferenceLocale
	PreferenceWeekStart
	PreferenceHourCycle
	PreferenceAll = PreferenceColorScheme | PreferenceAccent | PreferenceHighContrast | PreferenceTextScale | PreferenceReducedMotion | PreferenceLocale | PreferenceWeekStart | PreferenceHourCycle
)

// SystemPreferences is a detached platform snapshot, safe to pass between the
// native thread and UI goroutine. TextScale is independent of monitor density.
type SystemPreferences struct {
	Known                             PreferenceFields
	Dark, HighContrast, ReducedMotion bool
	Accent                            color.NRGBA
	TextScale                         float64
	Locale                            string
	FirstWeekday                      time.Weekday
	Hour24                            bool
}

func (p SystemPreferences) Validate() error {
	if p.Known & ^PreferenceAll != 0 {
		return fmt.Errorf("unknown system preference fields")
	}
	if p.Known&PreferenceTextScale != 0 && (!finite(p.TextScale) || p.TextScale < .5 || p.TextScale > 4) {
		return fmt.Errorf("text scale must be finite and between 0.5 and 4")
	}
	if p.Known&PreferenceWeekStart != 0 && (p.FirstWeekday < time.Sunday || p.FirstWeekday > time.Saturday) {
		return fmt.Errorf("invalid first weekday")
	}
	return nil
}

// PreferenceTheme derives an accessible palette from the application's chosen
// light/dark pair. It leaves the active skin and its geometry unchanged.
func PreferenceTheme(light, dark Theme, p SystemPreferences, fields PreferenceFields) Theme {
	t := light
	if p.Dark && p.Known&fields&PreferenceColorScheme != 0 {
		t = dark
	}
	if p.Known&fields&PreferenceAccent != 0 && p.Accent.A == 255 {
		t.Primary, t.Ring, t.SidebarPrimary, t.SidebarRing = p.Accent, p.Accent, p.Accent, p.Accent
		t.PrimaryForeground = ContrastingInk(p.Accent)
		t.SidebarPrimaryForeground = t.PrimaryForeground
	}
	if p.HighContrast && p.Known&fields&PreferenceHighContrast != 0 {
		bg, fg := RGB(0xffffff), RGB(0)
		if t.Dark {
			bg, fg = fg, bg
		}
		t.Background, t.Foreground = bg, fg
		t.Card, t.CardForeground, t.Popover, t.PopoverForeground = bg, fg, bg, fg
		t.Muted, t.MutedForeground, t.Secondary, t.SecondaryForeground = bg, fg, bg, fg
		t.Accent, t.AccentForeground = fg, bg
		t.Border, t.Input, t.Ring = fg, fg, fg
		t.Sidebar, t.SidebarForeground, t.SidebarBorder = bg, fg, fg
		t.SidebarAccent, t.SidebarAccentForeground, t.SidebarRing = fg, bg, fg
		// System accents can disappear against either surface. High contrast uses
		// the foreground for filled controls and the background for their labels.
		t.Primary, t.PrimaryForeground = fg, bg
		t.SidebarPrimary, t.SidebarPrimaryForeground = fg, bg
	}
	return t
}

// ContrastingInk is black or white, whichever reads better on c.
func ContrastingInk(c color.NRGBA) color.NRGBA {
	// WCAG relative luminance chooses the larger of black/white contrast ratios.
	channel := func(v uint8) float64 {
		n := float64(v) / 255
		if n <= .04045 {
			return n / 12.92
		}
		return math.Pow((n+.055)/1.055, 2.4)
	}
	l := .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
	if (l+.05)/.05 >= 1.05/(l+.05) {
		return RGB(0)
	}
	return RGB(0xffffff)
}

// Merge updates supplied fields while retaining the last known values when a
// portal or individual setting temporarily becomes unavailable.
func (p SystemPreferences) Merge(next SystemPreferences) SystemPreferences {
	if next.Known&PreferenceColorScheme != 0 {
		p.Dark = next.Dark
	}
	if next.Known&PreferenceAccent != 0 {
		p.Accent = next.Accent
	}
	if next.Known&PreferenceHighContrast != 0 {
		p.HighContrast = next.HighContrast
	}
	if next.Known&PreferenceTextScale != 0 {
		p.TextScale = next.TextScale
	}
	if next.Known&PreferenceReducedMotion != 0 {
		p.ReducedMotion = next.ReducedMotion
	}
	if next.Known&PreferenceLocale != 0 {
		p.Locale = next.Locale
	}
	if next.Known&PreferenceWeekStart != 0 {
		p.FirstWeekday = next.FirstWeekday
	}
	if next.Known&PreferenceHourCycle != 0 {
		p.Hour24 = next.Hour24
	}
	p.Known |= next.Known
	return p
}
