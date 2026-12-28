package systemprefs

import (
	"image/color"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var systemInfo = user32.NewProc("SystemParametersInfoW")
var kernel32 = windows.NewLazySystemDLL("kernel32.dll")

func read() (fluidui.SystemPreferences, error) {
	var p fluidui.SystemPreferences
	if v, ok := regInteger(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme"); ok {
		p.Dark = v == 0
		p.Known |= fluidui.PreferenceColorScheme
	}
	if v, ok := regInteger(`Software\Microsoft\Windows\DWM`, "ColorizationColor"); ok {
		p.Accent = color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
		p.Known |= fluidui.PreferenceAccent
	}
	if v, ok := regInteger(`Software\Microsoft\Accessibility`, "TextScaleFactor"); ok && v >= 50 && v <= 400 {
		p.TextScale = float64(v) / 100
		p.Known |= fluidui.PreferenceTextScale
	}
	var enabled int32
	if ok, _, _ := systemInfo.Call(0x1042, 0, uintptr(unsafe.Pointer(&enabled)), 0); ok != 0 {
		p.ReducedMotion = enabled == 0
		p.Known |= fluidui.PreferenceReducedMotion
	}
	high := struct {
		Size, Flags uint32
		Scheme      uintptr
	}{}
	high.Size = uint32(unsafe.Sizeof(high))
	if ok, _, _ := systemInfo.Call(0x42, uintptr(high.Size), uintptr(unsafe.Pointer(&high)), 0); ok != 0 {
		p.HighContrast = high.Flags&1 != 0
		p.Known |= fluidui.PreferenceHighContrast
	}
	var locale [85]uint16
	if n, _, _ := kernel32.NewProc("GetUserDefaultLocaleName").Call(uintptr(unsafe.Pointer(&locale[0])), 85); n > 0 {
		p.Locale = windows.UTF16ToString(locale[:])
		p.Known |= fluidui.PreferenceLocale
	}
	if v, ok := localeInteger(0x100c); ok {
		p.FirstWeekday = time.Weekday((v + 1) % 7)
		p.Known |= fluidui.PreferenceWeekStart
	}
	if v, ok := localeInteger(0x23); ok {
		p.Hour24 = v != 0
		p.Known |= fluidui.PreferenceHourCycle
	}
	return p, nil
}
func regInteger(path, name string) (uint64, bool) {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return 0, false
	}
	defer key.Close()
	value, _, err := key.GetIntegerValue(name)
	return value, err == nil
}
func localeInteger(kind uintptr) (uint32, bool) {
	var value uint32
	result, _, _ := kernel32.NewProc("GetLocaleInfoEx").Call(0, kind|0x20000000, uintptr(unsafe.Pointer(&value)), 2)
	return value, result != 0
}
