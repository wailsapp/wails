package commands

import (
	"fmt"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/devstate"
	"github.com/wailsapp/wails/v3/internal/features"
)

// TestMain keeps every test away from the user's defaults file, which a plan reads. A
// test that wants defaults sets its own folder. FluidUI is an experiment that is off
// by default; most of these tests are its own, so it is on, and a test of the off
// state turns it off itself.
func TestMain(m *testing.M) {
	folder, err := os.MkdirTemp("", "wails-defaults-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("XDG_CONFIG_HOME", folder)
	if _, set := os.LookupEnv(features.FluidUIEnv); !set {
		os.Setenv(features.FluidUIEnv, "1")
	}
	code := m.Run()
	os.RemoveAll(folder)
	os.Exit(code)
}

// keepDevEnvironment puts back, when t ends, what wails3 dev sets in this process's
// environment for the programs it starts, so the next test does not find a frontend
// server or a dev session that has gone.
func keepDevEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{"FRONTEND_DEVSERVER_URL", wailsVitePort, "EXTRA_TAGS", liveViewsEnv,
		devrun.WindowStateEnv, devstate.Env, devstate.LaunchEnv} {
		value, set := os.LookupEnv(name)
		t.Setenv(name, value)
		if !set {
			os.Unsetenv(name)
		}
	}
}
