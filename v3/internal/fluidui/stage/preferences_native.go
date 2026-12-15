//go:build !darwin

package stage

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func readHostPreferences() (fluidui.SystemPreferences, error) { return readSystemPreferences() }
