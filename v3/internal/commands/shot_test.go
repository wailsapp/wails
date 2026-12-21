package commands

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// fakeApplication is a shell script standing in for a built application.
func fakeApplication(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script")
	}
	path := filepath.Join(t.TempDir(), "app")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755))
	return path
}

func TestShotGivesTheApplicationItsRequest(t *testing.T) {
	out := filepath.Join(t.TempDir(), "shot.png")
	app := fakeApplication(t, `printf '%s %s' "$WAILS_SHOT_DARK" "$WAILS_SHOT_WIDTH" > "$WAILS_SHOT"`)
	require.NoError(t, runForShot(app, uihost.Shot{Path: out, Dark: true, Width: 320}, time.Minute))
	written, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, "1 320", string(written))
}

func TestShotReportsTheLastThingAFailureSaid(t *testing.T) {
	out := filepath.Join(t.TempDir(), "shot.png")
	app := fakeApplication(t, `echo "Build Info: chatter"; echo "hardware GPU required" >&2; exit 1`)
	assert.EqualError(t, runForShot(app, uihost.Shot{Path: out}, time.Minute), "hardware GPU required")
}

func TestShotExplainsAnApplicationWithoutAToolkitWindow(t *testing.T) {
	out := filepath.Join(t.TempDir(), "shot.png")
	err := runForShot(fakeApplication(t, `exit 0`), uihost.Shot{Path: out}, time.Minute)
	assert.ErrorContains(t, err, "NewFluidUIWindow")
	err = runForShot(fakeApplication(t, `exec sleep 30`), uihost.Shot{Path: out}, 100*time.Millisecond)
	assert.ErrorContains(t, err, "opened no window")
}

func TestShotAsksForAProject(t *testing.T) {
	t.Chdir(t.TempDir())
	assert.ErrorContains(t, Shot(&ShotOptions{}), "project directory")
}

func TestToolsFallBackToTheGoOnlyRuleWithoutAPlan(t *testing.T) {
	flags, environment := goOnlyBackend("linux", "", true)
	assert.Equal(t, []string{"-tags", "purego"}, flags)
	assert.Equal(t, []string{"CGO_ENABLED=0"}, environment)
	for _, kept := range []struct {
		goos, cgo string
		native    bool
	}{{"linux", "1", true}, {"linux", "", false}, {"darwin", "", true}, {"windows", "", true}, {"windows", "0", true}} {
		flags, environment := goOnlyBackend(kept.goos, kept.cgo, kept.native)
		assert.Nil(t, flags, kept)
		assert.Nil(t, environment, kept)
	}
	// Turning cgo off asks for the Go-only host, as it does of wails3 build.
	for _, goos := range []string{"linux", "darwin"} {
		flags, environment := goOnlyBackend(goos, "0", false)
		assert.Equal(t, []string{"-tags", "purego"}, flags, goos)
		assert.Nil(t, environment, goos)
	}
}

// nativeToolProject is a native desktop project with extra lines in its wails.yaml.
func nativeToolProject(t *testing.T, extra string) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/tools\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.Filename), []byte(`version: 3
project:
  name: tools
  product_name: Tools
  identifier: com.example.tools
  version: 1.0.0
  native: true
`+extra+`frontend:
  disabled: true
`), 0o644))
	return root
}

// The tools build a project as wails3 dev does here, CGO_ENABLED in wails.yaml included.
func TestToolsBuildAsWakePlansTheProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows builds with cgo off whatever the project says")
	}
	t.Setenv("CGO_ENABLED", "") // the default is what a project that says nothing gets
	mode, pureGo, ok := plannedBackend(nativeToolProject(t, ""))
	require.True(t, ok)
	// A native project that says nothing needs no C on Linux or macOS.
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		assert.Equal(t, "0", mode)
		assert.True(t, pureGo)
	} else {
		assert.Equal(t, "1", mode)
		assert.False(t, pureGo)
	}
	declared := nativeToolProject(t, "build:\n  environment:\n    CGO_ENABLED: \"0\"\n")
	mode, pureGo, ok = plannedBackend(declared)
	require.True(t, ok)
	assert.Equal(t, "0", mode)
	assert.True(t, pureGo)
	flags, environment := toolBackend(declared)
	assert.Equal(t, []string{"-tags", "purego"}, flags)
	assert.Equal(t, []string{"CGO_ENABLED=0"}, environment)
	if runtime.GOOS == "linux" {
		mode, pureGo, _ = plannedBackend(nativeToolProject(t, "build:\n  environment:\n    CGO_ENABLED: \"1\"\n"))
		assert.Equal(t, "1", mode)
		assert.False(t, pureGo)
	}
}

func TestToolsFallBackForAProjectWakeCannotPlan(t *testing.T) {
	_, _, ok := plannedBackend(t.TempDir())
	assert.False(t, ok)
}
