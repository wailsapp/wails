package dll

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

func TestDirectoriesStopAtNearestModule(t *testing.T) {
	root := t.TempDir()
	mkdir := func(parts ...string) string {
		t.Helper()
		path := filepath.Join(append([]string{root}, parts...)...)
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	module := func(parts ...string) string {
		t.Helper()
		path := mkdir(parts...)
		if err := os.WriteFile(filepath.Join(path, "go.mod"), []byte("module example.test/fixture\n"), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	module()
	ancestorNative := mkdir("native", "windows", "ucrt64", "bin")
	module("source")
	cwd := mkdir("source", "internal", "package")
	cwdNative := mkdir("source", "native", "windows", "ucrt64", "bin")
	mkdir("source", "internal", "native", "windows", "ucrt64", "bin")
	module("application")
	exeDir := mkdir("application", "artifacts")
	exe := filepath.Join(exeDir, "gallery.exe")
	exeNative := mkdir("application", "native", "windows", "ucrt64", "bin")
	mkdir("application", "artifacts", "native", "windows", "ucrt64", "bin")
	explicit := mkdir("explicit")

	t.Run("both starting locations", func(t *testing.T) {
		got := directories(cwd, exe, explicit+string(os.PathListSeparator)+exeDir)
		want := []string{explicit, exeDir, cwdNative, exeNative}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("directories = %v, want %v", got, want)
		}
	})
	t.Run("module without native dependencies", func(t *testing.T) {
		module("source", "nested")
		cwd := mkdir("source", "nested", "package")
		if got := directories(cwd, "", ""); len(got) != 0 {
			t.Fatalf("nested module inherited ancestor directories: %v", got)
		}
	})
	t.Run("explicit ancestor remains supported", func(t *testing.T) {
		got := directories(cwd, exe, ancestorNative)
		want := []string{ancestorNative, exeDir, cwdNative, exeNative}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("directories = %v, want %v", got, want)
		}
	})
}

func TestLoadDoesNotSearchPath(t *testing.T) {
	dir := t.TempDir()
	const name = "fluid_ui_path_only_regression.dll"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("not a DLL"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	handle, err := Load(name)
	if handle != 0 {
		windows.FreeLibrary(handle)
		t.Fatal("loaded a library from PATH")
	}
	if !errors.Is(err, windows.ERROR_MOD_NOT_FOUND) {
		t.Fatalf("Load = %v, want module-not-found without inspecting the PATH file", err)
	}
}
