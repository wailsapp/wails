package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wailsapp/wails/v3/internal/flags"
)

// Only the android tag selects the Android build context: a desktop build
// must keep the environment of the host.
func TestSelectsAndroidOnHost(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "env")
	t.Setenv("GOENV", settings)
	t.Setenv("GOOS", "")
	t.Setenv("GOFLAGS", "")
	selects := func(buildFlags string) bool {
		return selectsAndroidOnHost(&flags.GenerateBindingsOptions{BuildFlagsString: buildFlags})
	}
	for buildFlags, want := range map[string]bool{
		"-tags android,debug":                       true,
		"-tags=android":                             true,
		"--tags debug,android":                      true,
		"--tags=production,android":                 true,
		`-tags "debug android"`:                     true,
		"-trimpath -tags android":                   true,
		"-tags debug -tags android":                 true,
		"":                                          false,
		"-tags production":                          false,
		"-tags android -tags production":            false,
		"--tags=android -tags=debug":                false,
		"-tags=androidx,notandroid":                 false,
		`-tags "android, debug"`:                    false, // the go command reads the tag "android,"
		`-tags=android -tags "debug android,other"`: false,
		"-tags":                       false,
		"-ldflags android":            false,
		`-tags "unterminated android`: false,
	} {
		assert.Equal(t, want, selects(buildFlags), "%q", buildFlags)
	}

	// Tags can come from GOFLAGS, and the flags of the command replace them.
	t.Setenv("GOFLAGS", "-tags=android")
	assert.True(t, selects(""))
	assert.False(t, selects("-tags debug"))
	t.Setenv("GOFLAGS", "")

	// Android without cgo has no race detector: the flags stay as they are.
	assert.False(t, selects("-race -tags android"))

	// Paths in the flags are relative to the directory of the packages.
	app := t.TempDir()
	for _, name := range []string{"go.mod", "alt.mod"} {
		require.NoError(t, os.WriteFile(filepath.Join(app, name), []byte("module example.com/app\n\ngo 1.25\n"), 0o644))
	}
	t.Setenv("GOWORK", "off")
	assert.True(t, selectsAndroidOnHost(&flags.GenerateBindingsOptions{BuildFlagsString: "-tags android -modfile=alt.mod", PackageDirectory: app}))

	// A target that the user saved with "go env -w" stays.
	require.NoError(t, os.WriteFile(settings, []byte("GOOS=plan9\nGOARCH=amd64\n"), 0o644))
	assert.False(t, selects("-tags android"))
}

// The go command refuses to load an Android application for amd64 without cgo,
// so the architecture of the host must not be used.
func TestAndroidBindingsEnvironmentLoadsApplication(t *testing.T) {
	t.Setenv("GOARCH", "amd64")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.25\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	command := exec.Command("go", "list", "-deps", "-tags", "android", ".")
	command.Dir, command.Env = dir, androidBindingsEnvironment()
	output, err := command.CombinedOutput()
	assert.NoError(t, err, "%s", output)
}
