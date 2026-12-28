package constructor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// testdata/legacy-constructor.json was written by Save before the project
// generator was removed. Nothing generates from its rules, menus or database
// any more, but existing projects must keep them, byte for byte.
const legacyProject = "testdata/legacy-constructor.json"

func loadLegacyProject(t *testing.T) (*Document, []byte) {
	t.Helper()
	original, err := os.ReadFile(legacyProject)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Load(legacyProject)
	if err != nil {
		t.Fatal(err)
	}
	return doc, original
}

func saveProject(t *testing.T, doc *Document) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func projectSections(t *testing.T, data []byte) map[string]json.RawMessage {
	t.Helper()
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(data, &sections); err != nil {
		t.Fatal(err)
	}
	return sections
}

func TestLegacyProjectSavesByteForByte(t *testing.T) {
	doc, original := loadLegacyProject(t)
	if saved := saveProject(t, doc); !bytes.Equal(saved, original) {
		t.Fatalf("saving changed the file:\n%s", saved)
	}
	sections := projectSections(t, original)
	for _, section := range []string{"rules", "menus", "database", "services", "events", "config", "theme", "futureProjectField"} {
		if len(sections[section]) == 0 {
			t.Errorf("fixture no longer exercises %q", section)
		}
	}
}

func TestLegacyProjectKeepsOtherSectionsThroughEdits(t *testing.T) {
	doc, original := loadLegacyProject(t)
	if err := doc.Update("title", "Rename", func(n *viewdoc.Node) { n.Props["text"] = "Renamed" }); err != nil {
		t.Fatal(err)
	}
	saved := projectSections(t, saveProject(t, doc))
	before := projectSections(t, original)
	if bytes.Equal(saved["windows"], before["windows"]) {
		t.Fatal("the edit did not reach the saved file")
	}
	delete(saved, "windows")
	delete(before, "windows")
	if len(saved) != len(before) {
		t.Fatalf("saved %d sections, want %d", len(saved), len(before))
	}
	for section, want := range before {
		if !bytes.Equal(saved[section], want) {
			t.Errorf("%s changed:\n%s\nwant:\n%s", section, saved[section], want)
		}
	}
}

func legacyEditor(t *testing.T, path string) (*Editor, []byte) {
	t.Helper()
	doc, original := loadLegacyProject(t)
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Layout(fluidui.Rect{W: 1400, H: 900}); err != nil {
		t.Fatal(err)
	}
	e.SetPath(path)
	return e, original
}

func TestLegacyProjectStaysEditableInLogicAndDatabaseTabs(t *testing.T) {
	e, original := legacyEditor(t, "constructor.json")
	for _, tab := range []string{"Logic", "Database"} {
		e.inspectorTab = tab
		if err := e.buildInspector(); err != nil {
			t.Fatal(err)
		}
		if e.inspectorTab != tab {
			t.Fatalf("%s moved to %s", tab, e.inspectorTab)
		}
	}
	e.databaseAddTable()
	saved := projectSections(t, saveProject(t, e.Document))
	before := projectSections(t, original)
	if bytes.Equal(saved["database"], before["database"]) {
		t.Fatal("the new table was not saved")
	}
	if !bytes.Equal(saved["rules"], before["rules"]) {
		t.Fatalf("rules changed:\n%s", saved["rules"])
	}
}

func TestViewFilesHaveNoLogicOrDatabaseTabs(t *testing.T) {
	e, _ := legacyEditor(t, "constructor.json")
	e.Document.Selected = "title"
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if !hasWidget(e, "inspector:tab:Logic") || !hasWidget(e, "inspector:tab:Database") {
		t.Fatal("constructor.json lost its Logic and Database tabs")
	}
	// Save As can turn the open project into a view while either tab is showing.
	e.inspectorTab = "Logic"
	e.inspectorDirty = false
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	if !e.inspectorDirty {
		t.Fatal("changing the kind of file left the inspector's tabs stale")
	}
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if e.inspectorTab != "Properties" {
		t.Fatalf("view file left on the %s tab", e.inspectorTab)
	}
	if hasWidget(e, "inspector:tab:Logic") || hasWidget(e, "inspector:tab:Database") {
		t.Fatal("a view file offers the Logic or Database tab")
	}
	if !hasWidget(e, "inspector:tab:Properties") {
		t.Fatal("a view file lost the other tabs")
	}
}
