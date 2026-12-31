package templates

import (
	"os"

	"github.com/wailsapp/wails/v3/internal/features"
)

// FluidUI is an experiment that is off by default. These are its tests, so it is on;
// a test of the off state turns it off itself.
func init() {
	if _, set := os.LookupEnv(features.FluidUIEnv); !set {
		os.Setenv(features.FluidUIEnv, "1")
	}
}
