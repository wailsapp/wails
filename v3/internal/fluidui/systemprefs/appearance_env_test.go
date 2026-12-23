package systemprefs

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestTheAppearanceCanBeChosenForARun: WAILS_FLUIDUI_APPEARANCE makes a run light or dark
// whatever the desktop says, so that a capture can be taken in either, and leaves the
// rest of what was read alone. Unset or unknown, the desktop decides.
func TestTheAppearanceCanBeChosenForARun(t *testing.T) {
	desktop := fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme | fluidui.PreferenceLocale, Dark: true, Locale: "cy-GB"}
	for value, dark := range map[string]bool{"light": false, "dark": true, "": true, "sepia": true} {
		t.Setenv(AppearanceEnv, value)
		got := chosenAppearance(desktop)
		if got.Dark != dark || got.Known&fluidui.PreferenceColorScheme == 0 || got.Locale != "cy-GB" {
			t.Errorf("%q: %+v", value, got)
		}
	}
	t.Setenv(AppearanceEnv, "light")
	if got := chosenAppearance(fluidui.SystemPreferences{}); got.Dark || got.Known&fluidui.PreferenceColorScheme == 0 {
		t.Errorf("a desktop that said nothing: %+v", got)
	}
}
