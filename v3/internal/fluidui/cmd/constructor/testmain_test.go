package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// TestMain keeps everything these tests start, directly or through wails3, away from the
// person's recent list and panel layout. A test that wants its own folder passes -state.
func TestMain(m *testing.M) {
	state, err := os.MkdirTemp("", "constructor-state-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv(constructor.StateEnv, state)
	os.Setenv("XDG_CONFIG_HOME", state) // and from the defaults, which Deploy reads
	code := m.Run()
	os.RemoveAll(state)
	os.Exit(code)
}
