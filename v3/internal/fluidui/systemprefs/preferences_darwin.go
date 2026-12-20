//go:build darwin && !ios

package systemprefs

import (
	"fmt"
	"image/color"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var appKitOnce sync.Once
var appKitError error

func read() (fluidui.SystemPreferences, error) {
	var p fluidui.SystemPreferences
	appKitOnce.Do(func() {
		_, appKitError = purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
	if appKitError != nil {
		return p, appKitError
	}
	if !objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		return p, fmt.Errorf("system preferences must be read on the macOS main thread")
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	defaults := objc.ID(objc.GetClass("NSUserDefaults")).Send(objc.RegisterName("standardUserDefaults"))
	value := defaults.Send(objc.RegisterName("stringForKey:"), nsString("AppleInterfaceStyle"))
	p.Dark = goString(value) == "Dark"
	p.Known |= fluidui.PreferenceColorScheme
	workspace := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
	if workspace != 0 {
		p.ReducedMotion = objc.Send[bool](workspace, objc.RegisterName("accessibilityDisplayShouldReduceMotion"))
		p.HighContrast = objc.Send[bool](workspace, objc.RegisterName("accessibilityDisplayShouldIncreaseContrast"))
		p.Known |= fluidui.PreferenceReducedMotion | fluidui.PreferenceHighContrast
	}
	accent := objc.ID(objc.GetClass("NSColor")).Send(objc.RegisterName("controlAccentColor"))
	space := objc.ID(objc.GetClass("NSColorSpace")).Send(objc.RegisterName("sRGBColorSpace"))
	accent = accent.Send(objc.RegisterName("colorUsingColorSpace:"), space)
	if accent != 0 {
		channel := func(name string) uint8 {
			return uint8(max(0, min(1, objc.Send[float64](accent, objc.RegisterName(name))))*255 + .5)
		}
		p.Accent = color.NRGBA{channel("redComponent"), channel("greenComponent"), channel("blueComponent"), 255}
		p.Known |= fluidui.PreferenceAccent
	}
	locale := objc.ID(objc.GetClass("NSLocale")).Send(objc.RegisterName("currentLocale"))
	p.Locale = goString(locale.Send(objc.RegisterName("localeIdentifier")))
	p.Known |= fluidui.PreferenceLocale
	calendar := objc.ID(objc.GetClass("NSCalendar")).Send(objc.RegisterName("currentCalendar"))
	weekday := objc.Send[uint64](calendar, objc.RegisterName("firstWeekday"))
	if weekday >= 1 && weekday <= 7 {
		p.FirstWeekday = time.Weekday(weekday - 1)
		p.Known |= fluidui.PreferenceWeekStart
	}
	format := objc.ID(objc.GetClass("NSDateFormatter")).Send(objc.RegisterName("dateFormatFromTemplate:options:locale:"), nsString("j"), uint64(0), locale)
	for _, ch := range goString(format) {
		if ch == 'H' || ch == 'k' {
			p.Hour24 = true
		}
		if ch == 'h' || ch == 'H' || ch == 'k' || ch == 'K' {
			p.Known |= fluidui.PreferenceHourCycle
		}
	}
	// macOS exposes no stable public global font-scale API for custom views.
	// Do not infer a scale from screen density or private preference keys.
	return p, nil
}

// readAppearance reads AppleInterfaceStyle, as read does. NSUserDefaults may be read
// from any thread, unlike the NSWorkspace and NSColor values read takes as well.
func readAppearance() (fluidui.SystemPreferences, bool) {
	var p fluidui.SystemPreferences
	appKitOnce.Do(func() {
		_, appKitError = purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	})
	if appKitError != nil {
		return p, false
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	defaults := objc.ID(objc.GetClass("NSUserDefaults")).Send(objc.RegisterName("standardUserDefaults"))
	value := defaults.Send(objc.RegisterName("stringForKey:"), nsString("AppleInterfaceStyle"))
	p.Dark = goString(value) == "Dark"
	p.Known |= fluidui.PreferenceColorScheme
	return p, true
}

func setWindowDark(window uintptr, dark bool) {
	if window == 0 {
		return
	}
	name := "NSAppearanceNameAqua"
	if dark {
		name = "NSAppearanceNameDarkAqua"
	}
	appearance := objc.ID(objc.GetClass("NSAppearance")).Send(objc.RegisterName("appearanceNamed:"), nsString(name))
	objc.ID(window).Send(objc.RegisterName("setAppearance:"), appearance)
}

func nsString(value string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), value)
}
func goString(value objc.ID) string {
	if value == 0 {
		return ""
	}
	return objc.Send[string](value, objc.RegisterName("UTF8String"))
}
