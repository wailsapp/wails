package service

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
)

func TestInstallSnapshot(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	t.Chdir(t.TempDir())
	options := &flags.ServiceInit{Name: "greeter", Description: "Greets", PackageName: "greeter", OutputDir: ".", Author: "A", Version: "v1", Website: "https://example.invalid", Repository: "r", License: "MIT"}
	require.NoError(t, Install(options))
	require.Equal(t, "greeter", filepath.Base(options.OutputDir))
	var out strings.Builder
	require.NoError(t, filepath.WalkDir(options.OutputDir, func(path string, entry fs.DirEntry, err error) error {
		require.NoError(t, err)
		if entry.IsDir() || entry.Name() == "go.sum" {
			return nil
		}
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		relative, err := filepath.Rel(options.OutputDir, path)
		require.NoError(t, err)
		fmt.Fprintf(&out, "%s %x\n", filepath.ToSlash(relative), sha256.Sum256([]byte(strings.ReplaceAll(string(data), "\r\n", "\n"))))
		return nil
	}))
	t.Chdir(wd) // testdata is relative to the package
	assertGolden(t, "install.txt", out.String())
}
