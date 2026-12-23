package defaults

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func defaultsFile(t *testing.T, content string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := GetDefaultsPath()
	if err != nil {
		t.Fatal(err)
	}
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestAFileFromBeforeTargetsStillLoads(t *testing.T) {
	defaultsFile(t, "author:\n  name: Ada\n  company: Analytical\nsigning:\n  darwin:\n    identity: Developer ID Application\n")
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Author.Company != "Analytical" || loaded.Signing.Darwin.Identity != "Developer ID Application" || len(loaded.Targets) != 0 {
		t.Fatalf("loaded %+v", loaded)
	}
	if got := loaded.Value("signing", "darwin", "identity"); got != "Developer ID Application" {
		t.Fatalf("value is %v", got)
	}
	if got := loaded.Value("targets", "nsis", "language"); got != nil {
		t.Fatalf("value is %v", got)
	}
}

func TestSavingAValueKeepsTheRestOfTheFile(t *testing.T) {
	path := defaultsFile(t, "# Mine, keep this\nauthor:\n  name: Ada # that is me\nsomethingNew:\n  kept: true\n")
	if err := SetValue("user", "targets", "nsis", "install_scope"); err != nil {
		t.Fatal(err)
	}
	if err := SetValue(1000, "targets", "dmg", "window_width"); err != nil {
		t.Fatal(err)
	}
	if err := SetValue([]string{"Utility", "Office"}, "targets", "appimage", "categories"); err != nil {
		t.Fatal(err)
	}
	text := read(t, path)
	for _, want := range []string{"# Mine, keep this", "# that is me", "somethingNew:", "kept: true", "install_scope: user", "window_width: 1000"} {
		if !strings.Contains(text, want) {
			t.Fatalf("%q is not in\n%s", want, text)
		}
	}
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Targets["nsis"]["install_scope"] != "user" || loaded.Targets["dmg"]["window_width"] != 1000 {
		t.Fatalf("loaded %+v", loaded.Targets)
	}
}

func TestRemovingAValueTakesItsEmptySectionsWithIt(t *testing.T) {
	path := defaultsFile(t, "author:\n  name: Ada\n")
	if err := SetValue("user", "targets", "nsis", "install_scope"); err != nil {
		t.Fatal(err)
	}
	if err := SetValue(nil, "targets", "nsis", "install_scope"); err != nil {
		t.Fatal(err)
	}
	if text := read(t, path); strings.Contains(text, "targets") {
		t.Fatalf("left\n%s", text)
	}
	if err := SetValue(nil, "targets", "nsis", "install_scope"); err != nil {
		t.Fatalf("removing what is not there: %v", err)
	}
}

func TestSavingFromNothingMakesTheFile(t *testing.T) {
	path := defaultsFile(t, "")
	if err := SetValue("Ada", "targets", "linux", "maintainer"); err != nil {
		t.Fatal(err)
	}
	if text := read(t, path); !strings.Contains(text, "maintainer: Ada") {
		t.Fatalf("wrote\n%s", text)
	}
}

func TestAFileThatCannotBeReadIsNotOverwritten(t *testing.T) {
	broken := "author: [unclosed\n"
	path := defaultsFile(t, broken)
	if err := SetValue("user", "targets", "nsis", "install_scope"); err == nil {
		t.Fatal("wrote over a file it could not read")
	}
	if read(t, path) != broken {
		t.Fatal("the file changed")
	}
}

func TestWritingLeavesNothingBehindAndFollowsALink(t *testing.T) {
	path := defaultsFile(t, "")
	folder := t.TempDir()
	real := filepath.Join(folder, "dotfile.yaml")
	if err := os.WriteFile(real, []byte("author:\n  name: Ada\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("no right to make a symlink: %v", err) // Windows asks for a privilege
		}
		t.Fatal(err)
	}
	if err := SetValue("user", "targets", "nsis", "install_scope"); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link went: %v %v", info, err)
	}
	if info, _ := os.Stat(real); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 { // Windows keeps no permission bits
		t.Fatalf("mode is %v", info.Mode())
	}
	if text := read(t, real); !strings.Contains(text, "install_scope: user") {
		t.Fatalf("wrote\n%s", text)
	}
	entries, _ := os.ReadDir(folder)
	if len(entries) != 1 {
		t.Fatalf("left %v", entries)
	}
}

func TestSaveKeepsTargets(t *testing.T) {
	path := defaultsFile(t, "")
	if err := SetValue("user", "targets", "nsis", "install_scope"); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	loaded.Author.Name = "Ada"
	if err := Save(loaded); err != nil {
		t.Fatal(err)
	}
	if text := read(t, path); !strings.Contains(text, "install_scope: user") || !strings.Contains(text, "name: Ada") {
		t.Fatalf("wrote\n%s", text)
	}
}
