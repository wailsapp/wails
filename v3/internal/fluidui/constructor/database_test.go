package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDatabaseSchemaPreservesUnknownFieldsThroughEditsAndSave(t *testing.T) {
	project := viewdoc.NewProject()
	project.Extra["database"] = json.RawMessage(`{
		"futureSchema": {"revision": 9007199254740993},
		"tables": [{
			"id": "notes",
			"label": "Notes",
			"futureTable": [1, false, "x"],
			"columns": [{
				"name": "title",
				"type": "text",
				"required": true,
				"unique": true,
				"futureColumn": {"opaque": true}
			}]
		}]
	}`)
	doc, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.UpdateDatabase("Add database column", func(schema *viewdoc.DatabaseSchema) error {
		schema.Tables[0].Columns = append(schema.Tables[0].Columns, &viewdoc.DatabaseColumn{Name: "done", Type: "boolean"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := loaded.Project.Database()
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Tables) != 1 || schema.Tables[0].Key() != "notes" || len(schema.Tables[0].Columns) != 2 {
		t.Fatalf("schema did not round-trip: %#v", schema)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"9007199254740993", "futureSchema", "futureTable", `"label": "Notes"`, "futureColumn", "opaque"} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("unknown database data %q was not preserved: %s", want, encoded)
		}
	}
	if loaded.Dirty() {
		t.Fatal("loaded document should be clean")
	}
}

func TestDatabaseEditorViewEditsSchema(t *testing.T) {
	doc := testDocument(t)
	editor, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	editor.inspectorTab = "Database"
	if err := editor.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if issues := doc.Project.ValidateDatabase(); len(issues) != 0 {
		t.Fatalf("empty schema should be valid: %#v", issues)
	}
	editor.databaseAddTable()
	schema, err := doc.Project.Database()
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Tables) != 1 || len(schema.Tables[0].Columns) != 1 {
		t.Fatalf("add table failed: %#v", schema)
	}
	editor.databaseEdit("Rename database table", func(schema *viewdoc.DatabaseSchema) error {
		schema.Tables[0].Rename("notes")
		return nil
	})
	schema, err = doc.Project.Database()
	if err != nil || schema.Tables[0].Key() != "notes" {
		t.Fatalf("rename failed: %#v, %v", schema, err)
	}
}
