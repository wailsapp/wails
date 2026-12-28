package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestBuiltApplicationIsWhatCanBeRun(t *testing.T) {
	folder := t.TempDir()
	put := func(name string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, nil, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// Windows runs what ends in .exe; elsewhere it is what may be executed.
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	put("notes-dev"+exe, 0o755)
	put("notes.deb", 0o644)
	put("notes.rpm", 0o644)
	if _, err := builtApplication(folder); err == nil {
		t.Fatal("a folder of packages and the dev binary has nothing to open")
	}
	binary := put("notes"+exe, 0o755)
	if got, err := builtApplication(folder); err != nil || got != binary {
		t.Fatalf("got %q, %v", got, err)
	}
	image := put("notes-x86_64.AppImage", 0o755)
	if got, _ := builtApplication(folder); got != image {
		t.Fatalf("got %q, want the AppImage", got)
	}
	if got, _ := builtApplication(binary); got != binary {
		t.Fatalf("a file is itself, got %q", got)
	}
	bundle := filepath.Join(folder, "notes.app")
	if err := os.Mkdir(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, _ := builtApplication(bundle); got != bundle {
		t.Fatalf("a bundle is itself, got %q", got)
	}
}

// What this process set in choosing a driver stays here. The choice of software rendering
// goes with what was built, or a machine with no GPU asks about it all over again.
func TestABuiltApplicationKeepsTheChoiceOfSoftwareRendering(t *testing.T) {
	for _, c := range []struct {
		name     string
		from     []string
		software bool
		want     []string
	}{
		{"nothing chosen", []string{"HOME=/h", "EBITENGINE_DIRECTX=warp"}, false, []string{"HOME=/h"}},
		{"set before Constructor", []string{"HOME=/h", softwareRenderingEnv + "=1", "EBITENGINE_DIRECTX=warp"}, false, []string{"HOME=/h", softwareRenderingEnv + "=1"}},
		{"chosen in the Console", []string{"HOME=/h"}, true, []string{"HOME=/h", softwareRenderingEnv + "=1"}},
		{"both", []string{softwareRenderingEnv + "=1"}, true, []string{softwareRenderingEnv + "=1"}},
	} {
		if got := builtEnvironment(c.from, c.software); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestABundleIsHandedTheChoiceThroughOpen(t *testing.T) {
	switched := []string{softwareRenderingEnv + "=1"}
	for _, c := range []struct {
		goos, app   string
		environment []string
		want        []string
	}{
		{"darwin", "/b/x.app", nil, []string{"open", "/b/x.app"}},
		{"darwin", "/b/x.app", switched, []string{"open", "--env", softwareRenderingEnv + "=1", "/b/x.app"}},
		{"darwin", "/b/x", switched, []string{"/b/x"}},
		{"windows", `C:\b\x.exe`, switched, []string{`C:\b\x.exe`}},
	} {
		if got := builtCommand(c.goos, c.app, c.environment); !slices.Equal(got, c.want) {
			t.Errorf("%s %s: got %v", c.goos, c.app, got)
		}
	}
}

func TestOnWindowsTheInstallerIsNotTheApplication(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"notes-amd64-installer.exe", "notes-dev.exe", "notes.exe"} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := builtApplication(folder); filepath.Base(got) != "notes.exe" {
		t.Fatalf("got %q", got)
	}
}
