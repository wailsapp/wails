//go:build !linux && !darwin && !windows

package fluidui

import "fmt"

const cairoLibrary, pangoLibrary, fontconfigLibrary = "", "", ""

func bindLibrary(_ string, _ any) error {
	return fmt.Errorf("Cairo reference rendering is unavailable on this platform; use newGPURenderer")
}
