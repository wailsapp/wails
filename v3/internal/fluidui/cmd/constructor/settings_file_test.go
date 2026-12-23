package main

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// Started as wails3 constructor starts it, with no -state, Constructor still keeps the
// person's settings, beside the rest of what it remembers.
func TestSettingsAreKeptWithoutAStateFlag(t *testing.T) {
	state := t.TempDir()
	t.Setenv(constructor.StateEnv, state)
	if got, want := settingsFile(""), filepath.Join(state, "settings.json"); got != want {
		t.Fatalf("settings file = %q, want %q", got, want)
	}
	given := t.TempDir()
	if got, want := settingsFile(given), filepath.Join(given, "settings.json"); got != want {
		t.Fatalf("with -state, settings file = %q, want %q", got, want)
	}
}
