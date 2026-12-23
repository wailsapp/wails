//go:build android

package systemprefs

import (
	"errors"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var reported atomic.Pointer[fluidui.SystemPreferences]

// Report is how an Android host hands over the system's settings, which only
// its activity can read. Read returns the last report.
func Report(p fluidui.SystemPreferences) { reported.Store(&p) }

func read() (fluidui.SystemPreferences, error) {
	if p := reported.Load(); p != nil {
		return *p, nil
	}
	return fluidui.SystemPreferences{}, errors.New("system preferences not reported yet")
}
