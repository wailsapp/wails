// Package systemprefs reads native appearance, accessibility and regional
// preferences. It never mutates the desktop's settings. Read returns partial
// snapshots when individual settings are unavailable; inspect Known.
package systemprefs

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"strings"
)

// SetWindowDark makes a native window's own frame light or dark, whatever the desktop
// is, so that it matches what is drawn inside it. On macOS window is an NSWindow, to be
// called on the main thread. Elsewhere the frame is left to the desktop.
func SetWindowDark(window uintptr, dark bool) { setWindowDark(window, dark) }

// Read captures the current platform values. On macOS call on the main thread.
// Hosts should perform potentially blocking portal calls outside their frame
// loop and deliver the completed value to the UI goroutine.
func Read() (fluidui.SystemPreferences, error) {
	p, err := read()
	return chosenAppearance(p), err
}

// ReadAppearance reads only light or dark, from any goroutine. It is what a window's
// first frame needs, where Read on macOS would wait for a main thread that is busy
// opening the window. ok is false where only Read can say.
func ReadAppearance() (p fluidui.SystemPreferences, ok bool) {
	p, ok = readAppearance()
	if ok {
		p = chosenAppearance(p)
	}
	return p, ok
}

// AppearanceEnv overrides the system's light or dark for one run, with "light" or
// "dark", so that a capture can be taken in either without changing the desktop.
const AppearanceEnv = "WAILS_FLUIDUI_APPEARANCE"

func chosenAppearance(p fluidui.SystemPreferences) fluidui.SystemPreferences {
	switch os.Getenv(AppearanceEnv) {
	case "dark":
		p.Dark, p.Known = true, p.Known|fluidui.PreferenceColorScheme
	case "light":
		p.Dark, p.Known = false, p.Known|fluidui.PreferenceColorScheme
	}
	return p
}

func environmentLocale() string {
	for _, key := range []string{"LC_ALL", "LC_TIME", "LANG"} {
		if value := os.Getenv(key); value != "" {
			value, _, _ = strings.Cut(value, ".")
			value, _, _ = strings.Cut(value, "@")
			if value != "C" && value != "POSIX" {
				return strings.ReplaceAll(value, "_", "-")
			}
		}
	}
	return ""
}
