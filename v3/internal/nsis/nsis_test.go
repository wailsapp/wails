package nsis

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderFindsAnInstallThatIsNotOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	base := t.TempDir()
	t.Setenv("ProgramFiles(x86)", base)
	t.Setenv("ProgramFiles", "")
	if got := Folder(); got != "" {
		t.Fatalf("found %q with nothing installed", got)
	}
	folder := filepath.Join(base, "NSIS")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "makensis.exe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Folder(); got != folder {
		t.Fatalf("found %q, want %q", got, folder)
	}
}
