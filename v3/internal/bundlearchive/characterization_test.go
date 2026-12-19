package bundlearchive

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveRejections(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	root := filepath.Join(dir, "App.app")
	require.NoError(t, os.Mkdir(root, 0o755))
	file := filepath.Join(root, "f")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o644))
	output := filepath.Join(dir, "out.zip")

	assert.ErrorIs(t, Create(ctx, output, filepath.Join(dir, "absent")), os.ErrNotExist)
	assert.NoFileExists(t, output)
	assert.ErrorContains(t, Create(ctx, output, file), "bundle archive requires a named directory")
	assert.ErrorContains(t, Write(ctx, io.Discard, "."), "bundle archive requires a named directory")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, Create(cancelled, output, root), context.Canceled)
	assert.NoFileExists(t, output)
	_, err := (contextReader{cancelled, bytes.NewReader([]byte("x"))}).Read(make([]byte, 1))
	assert.ErrorIs(t, err, context.Canceled)
	require.NoError(t, Create(ctx, output, root))
	assert.ErrorIs(t, Create(ctx, output, root), os.ErrExist)
}
