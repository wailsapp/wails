//go:build linux

package commands

// Helpers shared by the char_*_test.go characterisation tests.
// Set CHAR_UPDATE=1 to (re)write the snapshots in testdata/snapshots.

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
)

func charSkipWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX shell stubs")
	}
}

// charSnapshot compares got with testdata/snapshots/name. scrub holds
// old/new pairs applied before comparison.
func charSnapshot(t *testing.T, name, got string, scrub ...string) {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(source), "testdata", "snapshots", name)
	got = strings.ReplaceAll(got, "\r\n", "\n")
	if len(scrub) > 0 {
		got = strings.NewReplacer(scrub...).Replace(got)
	}
	if os.Getenv("CHAR_UPDATE") == "1" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "missing snapshot; run with CHAR_UPDATE=1")
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got, "snapshot %s", name)
}

// charTools replaces PATH with a stub directory followed by the system
// directories, and returns it together with the log the stubs append to.
func charTools(t *testing.T) (dir, log string) {
	t.Helper()
	charSkipWindows(t)
	dir = t.TempDir()
	log = filepath.Join(dir, "calls.log")
	t.Setenv("CHAR_LOG", log)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/usr/bin:/bin")
	return dir, log
}

// charStub writes a fake tool that records its name and arguments before
// running body.
func charStub(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	script := "#!/bin/sh\nprintf '%s %s\\n' \"" + name + "\" \"$*\" >> \"$CHAR_LOG\"\n" + body + "\n"
	require.NoError(t, os.WriteFile(path, []byte(script), 0o755))
	return path
}

func charRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(data)
}

func charWrite(t *testing.T, path, content string) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// charTree lists the regular files and links below root, sorted, with slashes.
func charTree(t *testing.T, root string) []string {
	t.Helper()
	var result []string
	require.NoError(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		result = append(result, filepath.ToSlash(rel))
		return err
	}))
	sort.Strings(result)
	return result
}

// charHome isolates every location the CLI reads user state from.
func charHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	// These tests pin what web projects get, which FluidUI must not change.
	t.Setenv(features.FluidUIEnv, "0")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		t.Setenv(key, filepath.Join(home, strings.ToLower(key)))
	}
	// keychain access on Linux goes over D-Bus to the real user vault; point it
	// at nothing so no test can read or write it.
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(home, "no-bus"))
	return home
}

// charOutput captures os.Stdout while fn runs, draining the pipe concurrently.
func charOutput(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	previous := os.Stdout
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = writer
	defer func() { os.Stdout = previous }()
	done := make(chan string)
	go func() {
		data, _ := io.ReadAll(reader)
		done <- string(data)
	}()
	fnErr := fn()
	os.Stdout = previous
	require.NoError(t, writer.Close())
	return <-done, fnErr
}

func charErr(err error) string {
	if err == nil {
		return "<nil>"
	}
	return fmt.Sprint(err)
}

// charSortVars sorts the lines of the first Taskfile vars block.
func charSortVars(lines []string) string {
	for start, line := range lines {
		if strings.TrimSpace(line) != "vars:" {
			continue
		}
		end := start + 1
		for end < len(lines) && strings.HasPrefix(lines[end], "  ") {
			end++
		}
		sort.Strings(lines[start+1 : end])
		break
	}
	return strings.Join(lines, "\n")
}
