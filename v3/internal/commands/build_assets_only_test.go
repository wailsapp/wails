package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func updatedAssets(t *testing.T, dir, only string) error {
	t.Helper()
	config := filepath.Join(filepath.Dir(dir), "config.yml")
	if err := os.WriteFile(config, []byte("info:\n  productName: Notes\n  productIdentifier: com.example.notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return UpdateBuildAssets(&UpdateBuildAssetsOptions{Dir: dir, Name: "notes", BinaryName: "notes", ProductName: defaultProductName, Config: config, Only: only, Silent: true})
}

func TestUpdateCanLeaveOtherPlatformsAlone(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "build")
	if err := updatedAssets(t, dir, ""); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(dir, "linux", "desktop")
	theirs := filepath.Join(dir, "darwin", "Info.plist")
	if err := os.WriteFile(mine, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(theirs, []byte("not even a plist"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := updatedAssets(t, dir, "linux"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(theirs); string(data) != "not even a plist" {
		t.Fatalf("another platform's file was rewritten:\n%s", data)
	}
	if data, _ := os.ReadFile(mine); strings.Contains(string(data), "stale") {
		t.Fatal("this platform's file was not updated")
	}
	if err := updatedAssets(t, dir, "plan9"); err == nil || !strings.Contains(err.Error(), "use darwin") {
		t.Fatalf("an unknown platform gave %v", err)
	}
}

func TestUpdateWithNothingNewKeepsAPlistsBytes(t *testing.T) {
	// Only a native project's plists are kept as they are.
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "config.yml"), []byte("native: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	dir := filepath.Join(root, "build")
	if err := updatedAssets(t, dir, "darwin"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "darwin", "Info.plist")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := updatedAssets(t, dir, "darwin"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("the file was reformatted with nothing to change:\n%s\n---\n%s", before, after)
	}
}
