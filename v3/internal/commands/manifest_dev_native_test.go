package commands

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dev"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// The manifest wails3 init writes for a project with no frontend has to watch that
// project's Go, wherever it sits, by every way an editor saves.
func TestDevWatchesGoInAProjectWithNoFrontend(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.26\n"), 0o644))
	require.NoError(t, manifest.WriteInitial(root, manifest.InitialState{Project: manifest.Project{Name: "app", ProductName: "App", Identifier: "com.example.app", Version: "0.1.0", Native: true}}))
	main := filepath.Join(root, "main.go")
	require.NoError(t, os.WriteFile(main, []byte("package main\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "views", "parts"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(root, "frontend"), 0o755))
	view := filepath.Join(root, "views", "main.go")
	deep := filepath.Join(root, "views", "parts", "part.go")
	nested := filepath.Join(root, "frontend", "api.go")
	for _, path := range []string{view, deep, nested} {
		require.NoError(t, os.WriteFile(path, []byte("package part\n"), 0o644))
	}
	loaded, err := manifest.Load(root, "")
	require.NoError(t, err)
	require.True(t, loaded.Config.Frontend.Disabled)

	watches, err := startManifestWatches(root, loaded.Config)
	require.NoError(t, err)
	defer watches.stop()
	settle := time.After(200 * time.Millisecond) // FSEvents reports what came just before it started
	for draining := true; draining; {
		select {
		case <-watches.Events():
		case <-settle:
			draining = false
		}
	}
	expect := func(name, path string) {
		t.Helper()
		deadline := time.After(5 * time.Second)
		for {
			select {
			case event := <-watches.Events():
				if event.Path() == path && watches.Classify(loaded.Config, event) == dev.Source {
					return
				}
			case <-deadline:
				t.Fatalf("%s was not seen", name)
			}
		}
	}
	file, err := os.OpenFile(main, os.O_WRONLY|os.O_TRUNC, 0)
	require.NoError(t, err)
	_, err = file.WriteString("package main\n\n// edited in place\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
	expect("an edit in place", main)

	saved := filepath.Join(root, ".main.go.tmp")
	require.NoError(t, os.WriteFile(saved, []byte("package main\n\n// saved by rename\n"), 0o644))
	require.NoError(t, os.Rename(saved, main))
	expect("a save by rename", main)

	for name, path := range map[string]string{"Go in a folder": view, "Go two folders down": deep, "Go in a folder called frontend": nested} {
		require.NoError(t, os.WriteFile(path, []byte("package part\n\n// edited\n"), 0o644))
		expect(name, path)
	}

	// Nor is what the build leaves taken for an edit.
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".wails", "dev"), 0o755))
	built := filepath.Join(root, ".wails", "dev", "gen.go")
	require.NoError(t, os.WriteFile(built, []byte("package gen\n"), 0o644))
	require.NoError(t, os.WriteFile(view, []byte("package part\n\n// again\n"), 0o644))
	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-watches.Events():
			if event.Path() == view {
				return
			}
			if event.Path() == built && watches.Classify(loaded.Config, event) != dev.Ignore {
				t.Fatal("a file under .wails counted as an edit")
			}
		case <-deadline:
			t.Fatal("the last edit was not seen")
		}
	}
}
