package features

import "os"

// FluidUIEnv turns on FluidUI, the experimental GPU-drawn toolkit, and Constructor.
const FluidUIEnv = "WAILS_EXP_FLUIDUI"

// fluidUIDefault is off: FluidUI is an experiment, and a user opts in.
const fluidUIDefault = false

// FluidUIEnabled reports whether wails3 offers FluidUI to someone who has not asked for
// it yet: its templates in the list, and Constructor outside a project. Set the
// environment variable to 1 to opt in. Asking for a FluidUI template by name, or working
// in a FluidUI project, opts in by itself.
func FluidUIEnabled() bool {
	value, present := os.LookupEnv(FluidUIEnv)
	if !present {
		return fluidUIDefault
	}
	return value != "" && value != "0" && value != "false"
}

// FluidUIDisabled reports that the environment variable turns FluidUI off on purpose:
// 0 or false. Nothing else stops a FluidUI project or application, which chose it.
func FluidUIDisabled() bool {
	value, present := os.LookupEnv(FluidUIEnv)
	return present && (value == "0" || value == "false")
}

// EnableFluidUI opts in a FluidUI project, whose wails.yaml is all the asking it does.
// The environment carries it to the commands wails3 goes on to start.
func EnableFluidUI() { os.Setenv(FluidUIEnv, "1") }
