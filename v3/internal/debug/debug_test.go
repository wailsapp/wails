package debug

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRelativePath(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	assert.True(t, ok)
	dir := filepath.Dir(filepath.FromSlash(file))

	assert.Equal(t, dir, RelativePath("."))
	assert.Equal(t, filepath.Join(dir, "a", "b", "c"), RelativePath("a", "b", "c"))
	assert.Equal(t, filepath.Dir(dir), RelativePath(".."))
}

func TestLocalModulePathMatchesGitPresence(t *testing.T) {
	root := RelativePath("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		assert.Empty(t, LocalModulePath)
		return
	}
	assert.Equal(t, root, LocalModulePath)
}
