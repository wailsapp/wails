//go:build ios

package systemprefs

import (
	"fmt"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var uiKit struct {
	sync.Once
	err                         error
	reduceMotion, darkerColours func() bool
}

// read takes the settings UIKit gives every application. Call on the main thread.
func read() (fluidui.SystemPreferences, error) {
	var p fluidui.SystemPreferences
	uiKit.Do(func() {
		var lib uintptr
		lib, uiKit.err = purego.Dlopen("/System/Library/Frameworks/UIKit.framework/UIKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if uiKit.err != nil {
			return
		}
		purego.RegisterLibFunc(&uiKit.reduceMotion, lib, "UIAccessibilityIsReduceMotionEnabled")
		purego.RegisterLibFunc(&uiKit.darkerColours, lib, "UIAccessibilityDarkerSystemColorsEnabled")
	})
	if uiKit.err != nil {
		return p, uiKit.err
	}
	if !objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread")) {
		return p, fmt.Errorf("system preferences must be read on the iOS main thread")
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))

	traits := objc.ID(objc.GetClass("UITraitCollection")).Send(objc.RegisterName("currentTraitCollection"))
	if screen := objc.ID(objc.GetClass("UIScreen")).Send(objc.RegisterName("mainScreen")); screen != 0 {
		traits = screen.Send(objc.RegisterName("traitCollection"))
	}
	if traits != 0 {
		const userInterfaceStyleDark = 2
		p.Dark = objc.Send[int64](traits, objc.RegisterName("userInterfaceStyle")) == userInterfaceStyleDark
		p.Known |= fluidui.PreferenceColorScheme
	}
	p.ReducedMotion = uiKit.reduceMotion()
	p.HighContrast = uiKit.darkerColours()
	p.Known |= fluidui.PreferenceReducedMotion | fluidui.PreferenceHighContrast

	// Dynamic Type: how the person's text size scales the body style's 17 points.
	if metrics := objc.ID(objc.GetClass("UIFontMetrics")).Send(objc.RegisterName("defaultMetrics")); metrics != 0 {
		if scale := objc.Send[float64](metrics, objc.RegisterName("scaledValueForValue:"), 17.0) / 17; scale >= .5 && scale <= 4 {
			p.TextScale = scale
			p.Known |= fluidui.PreferenceTextScale
		}
	}

	locale := objc.ID(objc.GetClass("NSLocale")).Send(objc.RegisterName("currentLocale"))
	p.Locale = goString(locale.Send(objc.RegisterName("localeIdentifier")))
	p.Known |= fluidui.PreferenceLocale
	calendar := objc.ID(objc.GetClass("NSCalendar")).Send(objc.RegisterName("currentCalendar"))
	if weekday := objc.Send[uint64](calendar, objc.RegisterName("firstWeekday")); weekday >= 1 && weekday <= 7 {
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
	return p, nil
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
