package kvstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	return string(data)
}

func TestLifecycleAndAutoSave(t *testing.T) {
	file := filepath.Join(t.TempDir(), "store.json")
	config := &Config{Filename: file, AutoSave: true}
	store := NewWithConfig(config)
	config.Filename = "changed by caller"

	require.NoError(t, store.ServiceStartup(context.Background(), application.ServiceOptions{}))
	require.NoError(t, store.Set("b", 2))
	assert.Equal(t, `{"b":2}`, read(t, file))
	require.NoError(t, store.Set("a", []string{"<x>"}))
	assert.Equal(t, `{"a":["\u003cx\u003e"],"b":2}`, read(t, file))
	require.NoError(t, store.Delete("b"))
	assert.Equal(t, `{"a":["\u003cx\u003e"]}`, read(t, file))
	require.NoError(t, store.Clear())
	assert.Equal(t, `{}`, read(t, file))
	require.NoError(t, store.ServiceShutdown())
	assert.Equal(t, "github.com/wailsapp/wails/v3/plugins/kvstore", store.ServiceName())
}

func TestManualSaveAndReload(t *testing.T) {
	file := filepath.Join(t.TempDir(), "store.json")
	store := NewWithConfig(&Config{Filename: file})
	require.NoError(t, store.Set("k", 1))
	require.NoError(t, store.Delete("absent"))
	require.NoError(t, store.Clear())
	require.NoError(t, store.Set("k", 1))
	assert.NoFileExists(t, file)
	assert.True(t, store.unsaved)
	require.NoError(t, store.ServiceShutdown())
	assert.False(t, store.unsaved)

	require.NoError(t, store.Set("k", "unsaved"))
	require.NoError(t, store.Load())
	assert.Equal(t, float64(1), store.Get("k"))
	assert.False(t, store.unsaved)

	require.NoError(t, os.WriteFile(file, []byte("null"), 0o600))
	require.NoError(t, store.Load())
	assert.Equal(t, map[string]any{}, store.Get(""))
}

func TestInMemory(t *testing.T) {
	store := New()
	require.NoError(t, store.Set("k", "v"))
	require.NoError(t, store.Save())
	require.NoError(t, store.Load())
	assert.Equal(t, "v", store.Get("k"))
	require.NoError(t, store.Delete("k"))
	assert.Nil(t, store.Get("k"))
	require.NoError(t, store.Clear())
}

func TestFailures(t *testing.T) {
	directory := t.TempDir()
	store := NewWithConfig(&Config{Filename: directory})
	require.NoError(t, store.Set("keep", true))
	assert.ErrorContains(t, store.ServiceStartup(context.Background(), application.ServiceOptions{}), "error loading store: ")
	assert.ErrorContains(t, store.ServiceShutdown(), "error saving store: ")
	assert.Equal(t, true, store.Get("keep"))

	file := filepath.Join(directory, "bad.json")
	require.NoError(t, os.WriteFile(file, []byte("{"), 0o600))
	store.Configure(&Config{Filename: file})
	assert.Error(t, store.Load())
	assert.Equal(t, true, store.Get("keep"))

	store.Configure(&Config{Filename: filepath.Join(directory, "new.json"), AutoSave: true})
	assert.Error(t, store.Set("f", func() {}), "unmarshalable values fail on save")
	assert.NotNil(t, store.Get("f"), "and stay in memory")
}
