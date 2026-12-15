package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/atterpac/refresh/engine"
	"github.com/atterpac/refresh/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFollowReplacedFilesEventMap(t *testing.T) {
	followReplacedFiles()
	seen := map[string]bool{}
	for _, info := range engine.EventMap {
		seen[info.Name] = info.Reload
	}
	assert.True(t, seen["Create"], "a rename onto a path arrives as Create on Linux")
	assert.True(t, seen["Rename"], "a rename arrives as Rename with FSEvents and on Windows")
	assert.True(t, seen["Remove"], "a rename over a file arrives as Remove with kqueue")
}

// TestWatcherHelperProcess is the program under the engine in the test below: it
// records that it started and waits to be replaced.
func TestWatcherHelperProcess(t *testing.T) {
	log := os.Getenv("WATCHER_HELPER_LOG")
	if log == "" {
		t.Skip("run by TestWatcherRebuildsOnSave")
	}
	file, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	require.NoError(t, err)
	fmt.Fprintln(file, "started")
	require.NoError(t, file.Close())
	time.Sleep(time.Minute)
}

// TestWatcherRebuildsOnSave runs the real engine on real files. A save is judged by
// the primary process being restarted, as wails3 dev would rebuild.
func TestWatcherRebuildsOnSave(t *testing.T) {
	followReplacedFiles()
	executable, err := os.Executable()
	require.NoError(t, err)
	saved := []byte("package main // saved\n")
	replace := func(t *testing.T, path string) {
		require.NoError(t, os.WriteFile(path+".tmp", saved, 0o644))
		require.NoError(t, os.Rename(path+".tmp", path))
	}
	cases := []struct {
		name    string
		save    func(t *testing.T, path string)
		rebuild bool
	}{
		{"write in place", func(t *testing.T, path string) {
			require.NoError(t, os.WriteFile(path, saved, 0o644))
		}, true},
		{"rename over the file", replace, true},
		{"rename into a subdirectory", func(t *testing.T, path string) {
			replace(t, filepath.Join(filepath.Dir(path), "sub", "nested.go"))
		}, true},
		{"vim: move aside, then create", func(t *testing.T, path string) {
			require.NoError(t, os.Rename(path, path+"~"))
			require.NoError(t, os.WriteFile(path, saved, 0o644))
			require.NoError(t, os.Remove(path+"~"))
		}, true},
		{"JetBrains safe write", func(t *testing.T, path string) {
			next, old := path+"___jb_tmp___", path+"___jb_old___"
			require.NoError(t, os.WriteFile(next, saved, 0o644))
			require.NoError(t, os.Rename(path, old))
			require.NoError(t, os.Rename(next, path))
			require.NoError(t, os.Remove(old))
		}, true},
		{"delete", func(t *testing.T, path string) {
			require.NoError(t, os.Remove(path))
		}, true},
		{"new file", func(t *testing.T, path string) {
			require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(path), "added.go"), saved, 0o644))
		}, true},
		{"rename of another extension", func(t *testing.T, path string) {
			other := filepath.Join(filepath.Dir(path), "notes.txt")
			require.NoError(t, os.WriteFile(other, saved, 0o644))
			require.NoError(t, os.Rename(other, other+".bak"))
		}, false},
		{"rename in an ignored directory", func(t *testing.T, path string) {
			replace(t, filepath.Join(filepath.Dir(path), "bin", "ignored.go"))
		}, false},
		{"rename of a test file", func(t *testing.T, path string) {
			replace(t, filepath.Join(filepath.Dir(path), "main_test.go"))
		}, false},
	}
	// FSEvents can hold back the creation of these files and report it with the
	// next change, so they are made well before anything watches them.
	roots := make([]string, len(cases))
	for index := range cases {
		root, err := filepath.EvalSymlinks(t.TempDir())
		require.NoError(t, err)
		for _, directory := range []string{"sub", "bin"} {
			require.NoError(t, os.Mkdir(filepath.Join(root, directory), 0o755))
		}
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\n"), 0o644))
		roots[index] = root
	}
	time.Sleep(2 * time.Second)
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := roots[index]
			log := filepath.Join(t.TempDir(), "starts.log")
			t.Setenv("WATCHER_HELPER_LOG", log)

			config := engine.Config{RootPath: root, LogLevel: "error", Debounce: 100, Ignore: engine.Ignore{Dir: []string{"bin"}, File: []string{"*_test.go"}, WatchedExten: []string{"*.go"}}}
			config.ExecStruct = []process.Execute{{Command: []string{executable, "-test.run=^TestWatcherHelperProcess$"}, Type: process.Primary, ExitPolicy: process.ExitPolicyIgnore}}
			watcher, err := engine.NewEngineFromConfig(config)
			require.NoError(t, err)
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() { done <- watcher.Run(ctx) }()
			t.Cleanup(func() { cancel(); <-done })

			starts := func() int {
				data, _ := os.ReadFile(log)
				return strings.Count(string(data), "started")
			}
			require.Eventually(t, func() bool { return starts() > 0 }, 10*time.Second, 20*time.Millisecond, "the program did not start")
			time.Sleep(300 * time.Millisecond)
			before := starts()

			tc.save(t, filepath.Join(root, "main.go"))
			if tc.rebuild {
				assert.Eventually(t, func() bool { return starts() > before }, 5*time.Second, 20*time.Millisecond, "the save was not seen")
				return
			}
			time.Sleep(1500 * time.Millisecond)
			assert.Equal(t, before, starts(), "this change must not rebuild")
		})
	}
}
