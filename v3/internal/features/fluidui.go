package features

import "os"

// FluidUIEnv turns on FluidUI, the experimental GPU-drawn toolkit, and Constructor.
const FluidUIEnv = "WAILS_EXP_FLUIDUI"

// fluidUIDefault is off: FluidUI is an experiment, and a user opts in.
const fluidUIDefault = false

// FluidUIEnabled reports whether FluidUI windows, its templates, Constructor and wails3
// edit are available. Set the environment variable to 1 to opt in; 0 or false turns
// it off again.
func FluidUIEnabled() bool {
	value, present := os.LookupEnv(FluidUIEnv)
	if !present {
		return fluidUIDefault
	}
	return value != "" && value != "0" && value != "false"
}
