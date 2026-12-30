package file_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// A backslash is a separator on Windows but not in an fs path.
func TestVirtualFSStaysInGivenDirectory(t *testing.T) {
	root := t.TempDir()
	given := filepath.Join(root, "given")
	if err := os.Mkdir(given, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}

	vfs := newVirtualFS(t, []string{given})
	for _, name := range []string{`given/..\outside.txt`, `given/sub\..\..\outside.txt`} {
		if _, err := fs.ReadFile(vfs, name); err == nil {
			t.Errorf("ReadFile(%q) read a file outside the given directory", name)
		}
		if _, err := fs.Stat(vfs, name); err == nil {
			t.Errorf("Stat(%q) found a file outside the given directory", name)
		}
		if f, err := vfs.Open(name); err == nil {
			f.Close()
			t.Errorf("Open(%q) opened a file outside the given directory", name)
		}
	}
}
