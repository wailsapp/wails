//go:build darwin || (android && cgo)

package wailsui

import (
	"image/color"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// androidSettings is what WailsGPUView reads of the system's settings.
type androidSettings struct {
	Dark          bool
	Contrast      int // -1 unknown, 0 standard, 1 more
	ReducedMotion bool
	FontScale     float64
	Locale        string // a BCP 47 language tag
	FirstWeekday  int    // 0 for Sunday, as time.Weekday
	Hour24        bool
	Accent        *uint32 // ARGB, when the system has one
}

// preferences is the settings as the toolkit follows them. A value out of range
// is left unknown.
func (a androidSettings) preferences() fluidui.SystemPreferences {
	p := fluidui.SystemPreferences{
		Known:         fluidui.PreferenceColorScheme | fluidui.PreferenceReducedMotion | fluidui.PreferenceHourCycle,
		Dark:          a.Dark,
		ReducedMotion: a.ReducedMotion,
		Hour24:        a.Hour24,
	}
	if a.Contrast >= 0 {
		p.HighContrast = a.Contrast > 0
		p.Known |= fluidui.PreferenceHighContrast
	}
	if a.FontScale >= .5 && a.FontScale <= 4 {
		p.TextScale = a.FontScale
		p.Known |= fluidui.PreferenceTextScale
	}
	if a.Locale != "" {
		p.Locale = a.Locale
		p.Known |= fluidui.PreferenceLocale
	}
	if a.FirstWeekday >= 0 && a.FirstWeekday <= 6 {
		p.FirstWeekday = time.Weekday(a.FirstWeekday)
		p.Known |= fluidui.PreferenceWeekStart
	}
	if a.Accent != nil {
		argb := *a.Accent
		p.Accent = color.NRGBA{uint8(argb >> 16), uint8(argb >> 8), uint8(argb), 255}
		p.Known |= fluidui.PreferenceAccent
	}
	return p
}
