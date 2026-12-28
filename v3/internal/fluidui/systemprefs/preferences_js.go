//go:build js && wasm

package systemprefs

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"syscall/js"
	"time"
)

func read() (fluidui.SystemPreferences, error) {
	p := fluidui.SystemPreferences{}
	window := js.Global()
	if window.Get("matchMedia").Type() == js.TypeFunction {
		matches := func(query string) bool { return window.Call("matchMedia", query).Get("matches").Bool() }
		p.Dark = matches("(prefers-color-scheme: dark)")
		p.ReducedMotion = matches("(prefers-reduced-motion: reduce)")
		p.HighContrast = matches("(prefers-contrast: more)") || matches("(forced-colors: active)")
		p.Known |= fluidui.PreferenceColorScheme | fluidui.PreferenceReducedMotion | fluidui.PreferenceHighContrast
	}
	if navigator := window.Get("navigator"); navigator.Type() == js.TypeObject {
		if language := navigator.Get("language"); language.Type() == js.TypeString && language.String() != "" {
			p.Locale = language.String()
			p.Known |= fluidui.PreferenceLocale
		}
	}
	intl := window.Get("Intl")
	if intl.Type() == js.TypeObject && p.Locale != "" {
		if localeType := intl.Get("Locale"); localeType.Type() == js.TypeFunction {
			locale := localeType.New(p.Locale)
			week := locale.Get("weekInfo")
			if locale.Get("getWeekInfo").Type() == js.TypeFunction {
				week = locale.Call("getWeekInfo")
			}
			if week.Type() == js.TypeObject {
				p.FirstWeekday = time.Weekday(week.Get("firstDay").Int() % 7)
				p.Known |= fluidui.PreferenceWeekStart
			}
		}
		if format := intl.Get("DateTimeFormat"); format.Type() == js.TypeFunction {
			resolved := format.New(p.Locale, map[string]any{"hour": "numeric"}).Call("resolvedOptions")
			cycle := resolved.Get("hourCycle")
			if cycle.Type() == js.TypeString {
				p.Hour24 = cycle.String() == "h23" || cycle.String() == "h24"
				p.Known |= fluidui.PreferenceHourCycle
			}
		}
	}
	return p, nil
}
