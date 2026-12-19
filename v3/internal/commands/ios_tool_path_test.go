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

// Xcode does not get the PATH of the login shell. The generator writes the
// folders of wails3 and go to wails-path.env, and the prebuild phase loads it.
func TestIOSXcodeGenToolPath(t *testing.T) {
	charSkipWindows(t)
	work, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(work)

	// A folder of go that a shell must not expand or split.
	goDir := filepath.Join(work, "go's $HOME `dir`", "bin")
	require.NoError(t, os.MkdirAll(goDir, 0o755))
	for _, tool := range []string{"go", "wails3"} {
		require.NoError(t, os.WriteFile(filepath.Join(goDir, tool), []byte("#!/bin/sh\n"), 0o755))
	}
	t.Setenv("PATH", goDir+string(os.PathListSeparator)+"/usr/bin:/bin")

	charWrite(t, "build/config.yml", "info:\n  productName: Tool Path\n  productIdentifier: com.example.toolpath\n  version: 1.0.0\n")
	require.NoError(t, IOSXcodeGenCmd())

	env := filepath.Join(work, "build", "ios", "xcode", "wails-path.env")
	cmd := exec.Command("/bin/sh", "-ec", `. "$1"; printf '%s\n' "$PATH"; command -v go`, "sh", env)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/nowhere"}
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	require.Len(t, lines, 2)
	self, err := os.Executable()
	require.NoError(t, err)
	// The running wails3 comes before another one in the folder of go.
	assert.Equal(t, filepath.Dir(self)+":"+goDir+":/usr/bin:/bin", lines[0])
	assert.Equal(t, filepath.Join(goDir, "go"), lines[1])

	project := charRead(t, "build/ios/xcode/main.xcodeproj/project.pbxproj")
	load := strings.Index(project, `. \"${PROJECT_DIR}/wails-path.env\"`)
	require.GreaterOrEqual(t, load, 0, "the prebuild phase does not load wails-path.env")
	assert.Less(t, load, strings.Index(project, "wails3 ios overlay:gen"), "PATH must be set before wails3 runs")
	assert.Less(t, load, strings.Index(project, "go build -buildmode=c-archive"), "PATH must be set before go runs")
}
