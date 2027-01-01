package view

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// A tester presses Save in Constructor and expects the running application to
// follow, so what Constructor writes has to load, including after an edit.
func TestAViewSavedByConstructorStillLoads(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"preferences.view.json", ManifestFile} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "templates", "fluid-views", "views", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "preferences.view.json")
	document, err := constructor.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := document.Add(document.CurrentWindow().Root.ID, 1, "divider"); err != nil {
		t.Fatal(err)
	}
	if err := document.Save(path); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := ManifestBindings(manifest)
	if err != nil {
		t.Fatal(err)
	}
	view, err := LoadView(os.DirFS(dir), "preferences.view.json", bindings)
	if err != nil {
		t.Fatalf("what Constructor saved does not load: %v", err)
	}
	if !view.contains("divider") {
		t.Fatal("the edit was lost")
	}
	if len(view.bindings) == 0 || len(view.events) == 0 {
		t.Fatalf("saving lost bindings or events: %d bindings, %d events", len(view.bindings), len(view.events))
	}
}
