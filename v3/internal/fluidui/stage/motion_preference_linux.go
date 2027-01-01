//go:build linux && !android

package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/systemprefs"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func readReducedMotion() (bool, error) {
	p, err := systemprefs.Read()
	if err != nil {
		return false, err
	}
	if p.Known&fluidui.PreferenceReducedMotion == 0 {
		return false, ErrMotionPreferenceUnavailable
	}
	return p.ReducedMotion, nil
}
