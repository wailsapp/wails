package appbundle

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateValidationAndPreservation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	require.NoError(t, os.WriteFile(source, []byte("not a plist <<<"), 0o644))
	valid := Options{Output: filepath.Join(dir, "out", "A.app"), InfoPlist: source, Binaries: map[string]string{"a": source}}

	for message, alter := range map[string]func(*Options){
		"bundle output must end in .app":       func(o *Options) { o.Output = "A" },
		"bundle needs Info.plist and binaries": func(o *Options) { o.Binaries = nil },
		`invalid bundle executable name "a/b"`: func(o *Options) { o.Binaries = map[string]string{"a/b": source} },
	} {
		options := valid
		alter(&options)
		assert.EqualError(t, Create(ctx, options), message)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.ErrorIs(t, Create(cancelled, valid), context.Canceled)

	options := valid
	options.Icon = filepath.Join(dir, "absent.icns")
	assert.ErrorContains(t, Create(ctx, options), "assemble Contents/Resources/icons.icns: ")
	options = valid
	options.InfoValues = map[string]string{"k": "v"}
	assert.Error(t, Create(ctx, options), "unparseable plist")

	require.NoError(t, Create(ctx, valid))
	options = valid
	options.Assets = source
	options.Prepare = func(context.Context, string) error { return errors.New("sign failed") }
	assert.EqualError(t, Create(ctx, options), "sign failed")
	assert.NoFileExists(t, filepath.Join(valid.Output, "Contents/Resources/Assets.car"), "the old bundle stays")
	entries, err := os.ReadDir(filepath.Dir(valid.Output))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "staging is removed")

	backup := filepath.Join(dir, "backup")
	assert.Error(t, replace(filepath.Join(dir, "absent"), valid.Output, backup))
	assert.DirExists(t, valid.Output, "a failed swap restores the previous bundle")
	assert.NoDirExists(t, backup)
}
