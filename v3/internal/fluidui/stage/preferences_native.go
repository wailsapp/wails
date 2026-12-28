//go:build !darwin

package stage

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func readHostPreferences() (fluidui.SystemPreferences, error) { return readSystemPreferences() }

// readHereFirst is for a platform whose settings can only be read on a thread the
// worker cannot reach while the first frame waits. Elsewhere the worker reads them.
func readHereFirst() (fluidui.SystemPreferences, error, bool) {
	return fluidui.SystemPreferences{}, nil, false
}
