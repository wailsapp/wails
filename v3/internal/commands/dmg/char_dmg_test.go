//go:build linux

package dmg

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharNewRequiresDarwin(t *testing.T) {
	require.NotEqual(t, "darwin", runtime.GOOS)
	creator, err := New(t.TempDir(), "out.dmg", "App")
	assert.Nil(t, creator)
	assert.EqualError(t, err, "DMG creation is only supported on macOS")
}

func TestCharCreate(t *testing.T) {
	root := t.TempDir()
	tools, temp := filepath.Join(root, "tools"), filepath.Join(root, "tmp")
	log := filepath.Join(root, "calls.log")
	write := func(path, content string, mode os.FileMode) {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), mode))
	}
	// The stub records its arguments and the staged tree, then creates the output.
	write(filepath.Join(tools, "hdiutil"), `#!/bin/sh
echo "$*" >> "$CHAR_LOG"
(cd "$5" 2>/dev/null || cd "$7"; find . | LC_ALL=C sort) >> "$CHAR_LOG"
[ -z "$CHAR_FAIL" ] || { echo boom; exit 1; }
`, 0o755)
	write(filepath.Join(tools, "du"), "#!/bin/sh\nprintf '42\\t%s\\n' \"$2\"\n", 0o755)
	require.NoError(t, os.MkdirAll(temp, 0o755))
	t.Setenv("PATH", tools+":/usr/bin:/bin")
	t.Setenv("CHAR_LOG", log)
	t.Setenv("TMPDIR", temp)

	source := filepath.Join(root, "App.app")
	write(filepath.Join(source, "Contents", "Info.plist"), "plist", 0o644)
	background := filepath.Join(root, "bg.png")
	write(background, "png", 0o644)
	output := filepath.Join(root, "App.dmg")
	write(output, "old", 0o644)

	creator := &Creator{sourcePath: source, outputPath: output, appName: "App", iconPositions: map[string]Position{}}
	creator.AddIconPosition("App.app", 1, 2)
	assert.Equal(t, Position{X: 1, Y: 2}, creator.iconPositions["App.app"])
	assert.ErrorContains(t, creator.SetBackgroundImage(filepath.Join(root, "absent")), "background image does not exist")
	require.NoError(t, creator.SetBackgroundImage(background))
	require.NoError(t, creator.Create())
	assert.NoFileExists(t, output, "the previous image is removed before hdiutil runs")

	raw, err := os.ReadFile(log)
	require.NoError(t, err)
	lines := strings.SplitN(string(raw), "\n", 2)
	staged := strings.Fields(lines[0])[4]
	assert.Equal(t, "create -size 42k -srcfolder "+staged+" -format UDZO -volname App "+output, lines[0])
	assert.Equal(t, ".\n./App.app\n./App.app/Contents\n./App.app/Contents/Info.plist\n./Applications\n./bg.png\n", lines[1])
	assert.NoDirExists(t, staged)

	t.Setenv("CHAR_FAIL", "1")
	assert.EqualError(t, creator.Create(), "failed to create DMG with hdiutil: hdiutil failed: exit status 1\nOutput: boom\n")
	t.Setenv("CHAR_FAIL", "")

	write(filepath.Join(tools, "du"), "#!/bin/sh\nexit 1\n", 0o755)
	assert.ErrorContains(t, creator.Create(), "failed to calculate directory size")

	creator.backgroundImage = filepath.Join(root, "gone")
	assert.ErrorContains(t, creator.Create(), "failed to copy background image")
	creator.sourcePath = filepath.Join(root, "gone.app")
	assert.ErrorContains(t, creator.Create(), "failed to copy app bundle")

	blocked := filepath.Join(root, "blocked")
	write(filepath.Join(blocked, "child"), "x", 0o644)
	creator.outputPath = blocked
	assert.ErrorContains(t, creator.Create(), "failed to remove existing DMG")
	t.Setenv("TMPDIR", filepath.Join(root, "absent"))
	creator.outputPath = output
	assert.ErrorContains(t, creator.Create(), "failed to create temp directory")
}
