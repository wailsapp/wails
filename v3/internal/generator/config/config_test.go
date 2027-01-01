package config

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDirCreator(t *testing.T) {
	dir := t.TempDir()
	creator := DirCreator(dir)
	w, err := creator.Create(filepath.Join("a", "b", "c.js"))
	require.NoError(t, err)
	_, err = io.WriteString(w, "x")
	require.NoError(t, err)
	require.NoError(t, w.Close())
	data, err := os.ReadFile(filepath.Join(dir, "a", "b", "c.js"))
	require.NoError(t, err)
	assert.Equal(t, "x", string(data))

	// A parent that is a regular file cannot be created.
	_, err = creator.Create(filepath.Join("a", "b", "c.js", "d"))
	assert.Error(t, err)
}

func TestNullCreatorAndLogger(t *testing.T) {
	w, err := NullCreator.Create("anything")
	require.NoError(t, err)
	n, err := w.Write([]byte("abc"))
	assert.NoError(t, err)
	assert.Equal(t, 3, n)
	assert.NoError(t, w.Close())

	assert.NotPanics(t, func() {
		NullLogger.Errorf("%d", 1)
		NullLogger.Warningf("%d", 1)
		NullLogger.Infof("%d", 1)
		NullLogger.Debugf("%d", 1)
		NullLogger.Statusf("%d", 1)
	})
}

func TestSystemPackagePaths(t *testing.T) {
	assert.Equal(t, "github.com/wailsapp/wails/v3/pkg/application", WailsAppPkgPath)
	assert.Equal(t, "github.com/wailsapp/wails/v3/internal", WailsInternalPkgPath)
}
