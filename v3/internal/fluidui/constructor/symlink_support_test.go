package constructor

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// needSymlinks skips a test about symbolic links where this process cannot make one:
// Windows allows it only to an administrator, or with Developer Mode turned on.
func needSymlinks(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		return
	}
	folder := t.TempDir()
	if err := os.Symlink(folder, filepath.Join(folder, "link")); err != nil {
		t.Skipf("this Windows account cannot make symbolic links (turn on Developer Mode to run this): %v", err)
	}
}
