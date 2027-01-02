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
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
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
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	// A native project that says nothing builds with cgo, as a webview project does. On
	// Linux it loads GTK rather than linking it.
	var tags []string
	if runtime.GOOS == "linux" {
		tags = []string{"-tags", "fluidui"}
	}
	for _, extra := range []string{"", "build:\n  environment:\n    CGO_ENABLED: \"1\"\n"} {
		flags, environment := toolBackend(nativeToolProject(t, extra))
		assert.Equal(t, tags, flags)
		assert.Equal(t, []string{"CGO_ENABLED=1"}, environment)
	}
	declared := nativeToolProject(t, "build:\n  environment:\n    CGO_ENABLED: \"0\"\n")
	mode, backend, ok := plannedBackend(declared)
	require.True(t, ok)
	assert.Equal(t, "0", mode)
	assert.Equal(t, "purego", backend)
	flags, environment := toolBackend(declared)
	assert.Equal(t, []string{"-tags", "purego"}, flags)
	assert.Equal(t, []string{"CGO_ENABLED=0"}, environment)
}

// Go drops the tags in GOFLAGS as soon as a command has -tags of its own.
func TestTheTagOfTheWindowHostKeepsThoseInGOFLAGS(t *testing.T) {
	t.Setenv("GOENV", "off")
	for flags, want := range map[string][]string{
		"":                     nil,
		"-mod=mod":             nil,
		"-tags=enterprise":     {"enterprise"},
		"-trimpath --tags=a,b": {"a", "b"},
		`"-tags=a b"`:          {"a", "b"},
		"-json -race -tags=a":  {"a"},
		"'-tags=a' -mod=mod":   {"a"},
		"-tags='a'":            {"a"},
	} {
		t.Setenv("GOFLAGS", flags)
		assert.Equal(t, want, goFlagsTags(t.Context(), ".", nil), flags)
	}

	t.Setenv("GOFLAGS", "-tags=enterprise")
	flags, _ := backendFlags(".", "1", "fluidui")
	assert.Equal(t, []string{"-tags", "enterprise,fluidui"}, flags)
	flags, _ = backendFlags(".", "1", "")
	assert.Nil(t, flags)

	// A development build of a project that does not compile without the tag.
	root := nativeToolProject(t, "")
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n\nfunc main() { edition() }\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "edition.go"), []byte("//go:build enterprise\n\npackage main\n\nfunc edition() {}\n"), 0o644))
	spec := pipeline.CompileSpec{TargetOS: runtime.GOOS, TargetArch: runtime.GOARCH, Output: ".wails/build/app", Console: true, Tags: []string{"fluidui"}}
	_, err := (&manifestHandler{root: root}).compile(t.Context(), spec)
	require.NoError(t, err)

	// The same tag from the environment that wails.yaml gives the program.
	t.Setenv("GOFLAGS", "")
	spec.Environment = map[string]string{"GOFLAGS": "-tags=enterprise"}
	_, err = (&manifestHandler{root: root}).compile(t.Context(), spec)
	require.NoError(t, err)

	// A computer without Go, which builds in a container.
	t.Setenv("PATH", t.TempDir())
	assert.Equal(t, []string{"enterprise"}, goFlagsTags(t.Context(), ".", []string{"GOFLAGS=-tags=enterprise"}))
}

func TestToolsFallBackForAProjectWakeCannotPlan(t *testing.T) {
	_, _, ok := plannedBackend(t.TempDir())
	assert.False(t, ok)
}
