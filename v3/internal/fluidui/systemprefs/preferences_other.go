//go:build !linux && !windows && !darwin && !js

package systemprefs

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func read() (fluidui.SystemPreferences, error) {
	return fluidui.SystemPreferences{}, errors.New("system preferences unavailable")
}
