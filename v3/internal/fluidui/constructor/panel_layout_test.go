package constructor

import (
	"os"
	"path/filepath"
	"testing"
)

func panelVisible(e *Editor, id string) bool {
	for _, panel := range e.Workspace.Snapshot().Panels {
		if panel.ID == id {
			return panel.Visible
		}
	}
	return false
}

func TestClosedPanelStaysClosedOnReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "panels.json")
	first := editorFixture(t)
	first.KeepPanelLayout(path)
	if err := first.Workspace.SetVisible("library", false); err != nil {
		t.Fatal(err)
	}
	reopened := editorFixture(t)
	if !panelVisible(reopened, "library") {
		t.Fatal("a new editor must start from the default arrangement")
	}
	reopened.KeepPanelLayout(path)
	if panelVisible(reopened, "library") {
		t.Fatal("a closed Library came back on reopen")
	}
	if err := reopened.Workspace.Reset(); err != nil {
		t.Fatal(err)
	}
	if !panelVisible(reopened, "library") {
		t.Fatal("Reset layout did not bring the Library back")
	}
	again := editorFixture(t)
	again.KeepPanelLayout(path)
	if !panelVisible(again, "library") {
		t.Fatal("Reset layout was not kept")
	}
}

func TestUnusablePanelLayoutIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panels.json")
	for _, content := range []string{"not json", `{"panels":[],"widths":{},"shares":{}}`} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		e := editorFixture(t)
		e.KeepPanelLayout(path)
		if !panelVisible(e, "library") {
			t.Fatalf("%q changed the arrangement", content)
		}
	}
}
