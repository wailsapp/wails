package constructor

import (
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func commitDeployField(t *testing.T, e *Editor, id, text string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: id})
	e.Tick()
}

func readConfig(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A setting written to build/config.yml is a step of history: Undo puts the file back
// as it was and Redo writes the setting again, from whichever stage.
func TestUndoReachesWhatDeployWrote(t *testing.T) {
	e, config := deployFixture(t)
	before := readConfig(t, config)
	commitDeployField(t, e, "settings:companyName", "Undo Works Ltd")
	written := readConfig(t, config)
	if !strings.Contains(written, "Undo Works Ltd") {
		t.Fatalf("not written: %s", written)
	}
	if e.Document.Dirty() {
		t.Fatal("a setting in the config made the design unsaved")
	}
	if got := e.Document.UndoLabel(); got != "Set company" {
		t.Fatalf("Undo would take back %q", got)
	}
	e.ShowStage(stageDesign)
	if !e.documentShortcut(fluidui.KeyZ, false) {
		t.Fatal("no undo")
	}
	e.Tick()
	if got := readConfig(t, config); got != before {
		t.Fatalf("after Undo:\n%s\nwant\n%s", got, before)
	}
	if !strings.Contains(e.Status, "Undid Set company") {
		t.Fatalf("status %q", e.Status)
	}
	e.documentShortcut(fluidui.KeyZ, true)
	e.Tick()
	if got := readConfig(t, config); got != written {
		t.Fatalf("after Redo:\n%s", got)
	}
}

// A file something else changed since is not put back, which would lose that change.
func TestUndoLeavesAConfigChangedSince(t *testing.T) {
	e, config := deployFixture(t)
	commitDeployField(t, e, "settings:companyName", "Undo Works Ltd")
	changed := readConfig(t, config) + "\n# a person's own note\n"
	if err := os.WriteFile(config, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	e.undo()
	e.Tick()
	if got := readConfig(t, config); got != changed {
		t.Fatalf("the person's change was lost:\n%s", got)
	}
	if !strings.Contains(e.Status, "changed since Set company") {
		t.Fatalf("status %q", e.Status)
	}
}
