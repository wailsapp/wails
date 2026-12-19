package windowspackage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRejectionSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot create names with trailing dots or spaces")
	}
	var out strings.Builder
	manifest := "<Package><Identity/></Package>"
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"no manifest", map[string]string{"a.txt": "a"}},
		{"manifest case", map[string]string{"appxmanifest.xml": manifest}},
		{"reserved block map", map[string]string{"AppxManifest.xml": manifest, "AppxBlockMap.xml": "x"}},
		{"reserved content types", map[string]string{"AppxManifest.xml": manifest, "[Content_Types].xml": "x"}},
		{"reserved signature", map[string]string{"AppxManifest.xml": manifest, "AppxSignature.p7x": "x"}},
		{"trailing dot", map[string]string{"AppxManifest.xml": manifest, "a./b": "x"}},
		{"trailing space", map[string]string{"AppxManifest.xml": manifest, "a ": "x"}},
		{"wrong root", map[string]string{"AppxManifest.xml": "<Other/>"}},
		{"two roots", map[string]string{"AppxManifest.xml": "<Package/><Package/>"}},
		{"empty", map[string]string{"AppxManifest.xml": ""}},
		{"text outside", map[string]string{"AppxManifest.xml": "<Package/>x"}},
		{"malformed", map[string]string{"AppxManifest.xml": "<Package>"}},
	} {
		dir := t.TempDir()
		input := filepath.Join(dir, "in")
		for name, data := range tc.files {
			path := filepath.Join(input, filepath.FromSlash(name))
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, []byte(data), 0o644))
		}
		output := filepath.Join(dir, "out.msix")
		err := Create(context.Background(), Options{Directory: input, Output: output})
		require.Error(t, err, tc.name)
		assert.NoFileExists(t, output, tc.name)
		fmt.Fprintf(&out, "%s: %s\n", tc.name, filepath.ToSlash(strings.ReplaceAll(err.Error(), dir, "$DIR")))
	}
	for _, name := range []string{"ok/a b.txt", "a:b", `a\b`, "a//b", "..", "a?b", "a\nb", strings.Repeat("n", 261)} {
		if err := validateName(name); err != nil {
			fmt.Fprintf(&out, "name %.20q rejected\n", name)
		} else {
			fmt.Fprintf(&out, "name %.20q accepted\n", name)
		}
	}
	assertGolden(t, "create-rejections.txt", out.String())
}

func TestCreateArgumentAndPrepareFailures(t *testing.T) {
	ctx := context.Background()
	options, _ := fixture(t)
	bad := options
	bad.Compression = 10
	assert.EqualError(t, Create(ctx, bad), "MSIX compression must be between 0 and 9")
	bad = options
	bad.Output = filepath.Join(options.Directory, "out.msix")
	assert.EqualError(t, Create(ctx, bad), "MSIX output must be outside the input directory")
	bad = options
	bad.Directory = filepath.Join(options.Directory, "absent")
	assert.ErrorIs(t, Create(ctx, bad), os.ErrNotExist)

	refused := errors.New("refused")
	bad = options
	bad.Prepare = func(_ context.Context, path string) error {
		assert.FileExists(t, path)
		return refused
	}
	assert.ErrorIs(t, Create(ctx, bad), refused)
	assert.NoFileExists(t, options.Output)

	cancellable, cancel := context.WithCancel(ctx)
	bad.Prepare = func(context.Context, string) error { cancel(); return nil }
	assert.ErrorIs(t, Create(cancellable, bad), context.Canceled)
	assert.NoFileExists(t, options.Output)
	entries, err := os.ReadDir(filepath.Dir(options.Output))
	require.NoError(t, err)
	for _, entry := range entries {
		assert.NotContains(t, entry.Name(), ".wake-msix-")
	}
}
