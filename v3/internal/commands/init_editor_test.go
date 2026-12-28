package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteNativeEditorSettings(t *testing.T) {
	dir := t.TempDir()
	keep := filepath.Join(dir, ".zed", "settings.json")
	if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeNativeEditorSettings(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".vscode", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if settings["go.buildTags"] != "fluidui" {
		t.Errorf("build tags: %v", settings["go.buildTags"])
	}
	if kept, _ := os.ReadFile(keep); string(kept) != "{}" {
		t.Errorf("an existing file was replaced: %s", kept)
	}
}

func TestNativeEditorSettingsAreJSON(t *testing.T) {
	for name, content := range nativeEditorSettings {
		var v any
		if err := json.Unmarshal([]byte(content), &v); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
