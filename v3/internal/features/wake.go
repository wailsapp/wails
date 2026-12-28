package features

import "os"

// WakeEnv opts into the experimental YAML build-system CLI.
const WakeEnv = "WAILS_EXP_USE_WAKE"

// EnableWake opts a project in that has no need to ask: a native project's wails.yaml
// says so. The environment carries it to the commands wails3 goes on to start.
func EnableWake() { os.Setenv(WakeEnv, "1") }

// WakeEnabled checks presence, not truthiness: even an empty value opts in.
func WakeEnabled() bool {
	_, present := os.LookupEnv(WakeEnv)
	return present
}
