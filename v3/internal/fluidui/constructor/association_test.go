package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestProjectAssociationsRoundTripPreservesUnknownFields(t *testing.T) {
	raw := `{
	  "version": 1,
	  "name": "Notes",
	  "config": {
	    "productName": "Notes",
	    "fileAssociations": [".txt", ".md"],
	    "urlSchemes": ["notes"],
	    "custom": {"keep": true}
	  },
	  "windows": [{"id": "main", "name": "Main", "title": "Main", "width": 640, "height": 480, "root": {"id": "page", "type": "page"}}]
	}`
	doc, project := settingsProject(t, raw)
	settings, err := project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(settings.Identity.FileAssociations, []string{".txt", ".md"}) || !reflect.DeepEqual(settings.Identity.URLSchemes, []string{"notes"}) {
		t.Fatalf("unexpected associations: %+v", settings.Identity)
	}
	if err := doc.UpdateSettings("Edit associations", func(s *viewdoc.ProjectSettings) {
		s.Identity.FileAssociations = []string{".md", ".markdown"}
		s.Identity.URLSchemes = []string{"notes", "note"}
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	var config map[string]json.RawMessage
	if err := json.Unmarshal(fields["config"], &config); err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, config["custom"], `{"keep":true}`) {
		t.Fatalf("unknown config field changed: %s", config["custom"])
	}
	if !jsonEqual(t, config["fileAssociations"], `[".md",".markdown"]`) || !jsonEqual(t, config["urlSchemes"], `["notes","note"]`) {
		t.Fatalf("associations did not round-trip: %s %s", config["fileAssociations"], config["urlSchemes"])
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := reloaded.Project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(persisted.Identity.FileAssociations, []string{".md", ".markdown"}) || !reflect.DeepEqual(persisted.Identity.URLSchemes, []string{"notes", "note"}) {
		t.Fatalf("reloaded associations: %+v", persisted.Identity)
	}
}

func TestEditorProjectSettingsEditsAssociations(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	for _, id := range []string{"settings:fileAssociations", "settings:fileAssociations:add", "settings:urlSchemes", "settings:urlSchemes:add"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Fatalf("association editor %s was not mounted; status=%s", id, e.Status)
		}
	}
	click := func(id string) {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		w.OnEvent(fluidui.Event{Type: fluidui.Click, ID: id})
		e.Tick()
	}
	change := func(id, value string) {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
		e.Tick()
	}
	click("settings:fileAssociations:add")
	change("settings:fileAssociations:row:0:cell:0", ".txt")
	click("settings:urlSchemes:add")
	change("settings:urlSchemes:row:0:cell:0", "notes")
	settings, err := e.Document.Project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(settings.Identity.FileAssociations, []string{".txt"}) || !reflect.DeepEqual(settings.Identity.URLSchemes, []string{"notes"}) {
		t.Fatalf("editor associations = %+v", settings.Identity)
	}
	click("settings:fileAssociations:row:0:remove")
	click("settings:urlSchemes:row:0:remove")
	settings, err = e.Document.Project.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Identity.FileAssociations) != 0 || len(settings.Identity.URLSchemes) != 0 {
		t.Fatalf("association removal did not persist: %+v", settings.Identity)
	}
}
