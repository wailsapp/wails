//go:build !darwin || ios

package systemprefs

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// readAppearance has nothing to add to read here, which the worker runs off the frame.
func readAppearance() (fluidui.SystemPreferences, bool) { return fluidui.SystemPreferences{}, false }
