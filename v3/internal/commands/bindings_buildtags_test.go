package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wailsapp/wails/v3/internal/flags"
)

// Only the android tag selects the Android build context: a desktop build
// must keep the environment of the host.
func TestHasAndroidBuildTag(t *testing.T) {
	for buildFlags, want := range map[string]bool{
		"-tags android,debug":            true,
		"-tags=android":                  true,
		"--tags debug,android":           true,
		"--tags=production,android":      true,
		`-tags "debug android"`:          true,
		"-trimpath -tags android":        true,
		"-tags debug -tags android":      true,
		"-tags=debug --tags=android":     true,
		"":                               false,
		"-tags production":               false,
		"-tags android -tags production": false,
		"--tags=android -tags=debug":     false,
		"-tags=androidx,notandroid":      false,
		"-tags":                          false,
		"-ldflags android":               false,
		"-tags debug -o android":         false,
		`-tags "unterminated android`:    false,
	} {
		assert.Equal(t, want, hasAndroidBuildTag(&flags.GenerateBindingsOptions{BuildFlagsString: buildFlags}), "%q", buildFlags)
	}
}
