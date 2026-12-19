//go:build linux

package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// toolPathRun loads env as the Xcode prebuild phase does, with only the
// system PATH, and runs script.
func toolPathRun(t *testing.T, env, script string) []string {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-ec", `. "$1"; `+script, "sh", env)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/nowhere"}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// Each folder has a wails3 and a go that say where they are.
func toolPathDirs(t *testing.T) (wailsDir, goDir string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	// Names that a shell must not expand or split.
	wailsDir, goDir = filepath.Join(root, "my wails3"), filepath.Join(root, "go's $HOME `dir`", "bin")
	for dir, name := range map[string]string{wailsDir: "wails folder", goDir: "go folder"} {
		require.NoError(t, os.MkdirAll(dir, 0o755))
		for _, tool := range []string{"wails3", "go"} {
			require.NoError(t, os.WriteFile(filepath.Join(dir, tool), []byte("#!/bin/sh\necho \""+tool+" of the "+name+": $*\"\n"), 0o755))
		}
	}
	return wailsDir, goDir
}

func TestWriteIOSToolPath(t *testing.T) {
	wailsDir, goDir := toolPathDirs(t)
	out := t.TempDir()
	env := filepath.Join(out, "wails-path.env")
	require.NoError(t, os.WriteFile(env, []byte("exit 9\n"), 0o644)) // an older one

	require.NoError(t, writeIOSToolPath(out, filepath.Join(wailsDir, "wails3"), filepath.Join(goDir, "go")))
	// The exact tools, though each folder has a copy of both; and the same go
	// for a program that the phase starts.
	assert.Equal(t, []string{
		"wails3 of the wails folder: ios overlay:gen -out a b",
		"go of the go folder: build x",
		"go of the go folder: list",
	}, toolPathRun(t, env, `wails3 ios overlay:gen -out "a b"; go build x; /bin/sh -c "go list"`))

	// A tool that is gone is looked up on PATH.
	require.NoError(t, os.Remove(filepath.Join(wailsDir, "wails3")))
	assert.Equal(t, []string{"wails3 of the go folder: version"}, toolPathRun(t, env, "wails3 version"))

	// No go was found: wails3 only.
	require.NoError(t, writeIOSToolPath(out, filepath.Join(goDir, "wails3"), ""))
	assert.Equal(t, []string{"wails3 of the go folder: version"}, toolPathRun(t, env, "wails3 version"))

	left, err := os.ReadDir(out)
	require.NoError(t, err)
	assert.Len(t, left, 1, "a temporary file is left")
}

// Xcode does not get the PATH of the login shell: the generator records the
// running wails3 and the go on PATH, and the prebuild phase loads the file.
func TestIOSXcodeGenToolPath(t *testing.T) {
	_, goDir := toolPathDirs(t)
	work := t.TempDir()
	t.Chdir(work)
	t.Setenv("PATH", goDir+string(os.PathListSeparator)+"/usr/bin:/bin")
	charWrite(t, "build/config.yml", "info:\n  productName: Tool Path\n  productIdentifier: com.example.toolpath\n  version: 1.0.0\n")
	require.NoError(t, IOSXcodeGenCmd())

	env := filepath.Join(work, "build", "ios", "xcode", "wails-path.env")
	assert.Equal(t, []string{"go of the go folder: version"}, toolPathRun(t, env, "go version"))
	self, err := os.Executable()
	require.NoError(t, err)
	assert.Contains(t, charRead(t, "build/ios/xcode/wails-path.env"), "wails3() { '"+self+"'")

	project := charRead(t, "build/ios/xcode/main.xcodeproj/project.pbxproj")
	load := strings.Index(project, `. \"${PROJECT_DIR}/wails-path.env\"`)
	require.GreaterOrEqual(t, load, 0, "the prebuild phase does not load wails-path.env")
	assert.Less(t, load, strings.Index(project, "wails3 ios overlay:gen"), "the tools must be set before wails3 runs")
	assert.Less(t, load, strings.Index(project, "go build -buildmode=c-archive"), "the tools must be set before go runs")
}

// A go that is found only through the current folder could come with the
// project: it is not recorded.
func TestIOSXcodeGenIgnoresGoInTheCurrentFolder(t *testing.T) {
	work := t.TempDir()
	t.Chdir(work)
	require.NoError(t, os.WriteFile(filepath.Join(work, "go"), []byte("#!/bin/sh\necho planted\n"), 0o755))
	t.Setenv("PATH", "."+string(os.PathListSeparator)+"/usr/bin:/bin")
	found, err := exec.LookPath("go")
	require.ErrorIs(t, err, exec.ErrDot)
	require.NotEmpty(t, found)
	charWrite(t, "build/config.yml", "info:\n  productName: Tool Path\n  productIdentifier: com.example.toolpath\n  version: 1.0.0\n")
	require.NoError(t, IOSXcodeGenCmd())

	env := charRead(t, "build/ios/xcode/wails-path.env")
	assert.Contains(t, env, "wails3() {")
	assert.NotContains(t, env, "go() {")
	assert.NotContains(t, env, work)
}
