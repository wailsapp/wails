package viewdoc

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDatabaseValidationReportsInvalidSchemas(t *testing.T) {
	schema := DatabaseSchema{Tables: []*DatabaseTable{
		{ID: "notes", Columns: []*DatabaseColumn{
			{Name: "id", Type: "integer"},
			{Name: "bad name", Type: "text"},
			{Name: "payload", Type: "quantum"},
			{Name: "title", Type: "text"},
			{Name: "title", Type: "text"},
		}},
		{ID: "notes", Columns: []*DatabaseColumn{{Name: "value", Type: "text"}}},
		{ID: "", Columns: nil},
	}}
	issues := schema.Validate()
	messages := make([]string, len(issues))
	for i, issue := range issues {
		messages[i] = issue.Message
	}
	joined := strings.Join(messages, "\n")
	for _, want := range []string{"reserved for the integer primary key", "letters, digits, or underscores", "unsupported type", "declared more than once", "needs at least one column"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing validation %q in:\n%s", want, joined)
		}
	}
}

func TestTableAndListRenderBoundDatabaseRows(t *testing.T) {
	project := NewProject()
	if err := project.SetDatabase(DatabaseSchema{Tables: []*DatabaseTable{{
		ID: "notes",
		Columns: []*DatabaseColumn{
			{Name: "title", Type: "text"},
			{Name: "due_date", Type: "date"},
		},
	}}}); err != nil {
		t.Fatal(err)
	}
	child := &Node{ID: "notes-table", Type: "table", Props: map[string]any{
		"source":  "notes",
		"columns": []any{"Title = title", "Due = due_date"},
	}}
	project.Windows[0].Root.Children = append(project.Windows[0].Root.Children, child)
	rows := map[string]DatabaseRows{"notes": {Columns: []string{"title", "due_date"}, Rows: [][]string{{"Ship it", "2026-11-01"}, {"Review", "2026-11-02"}}}}
	widgets, issues, err := BuildWidgetsWithOptions(project.Windows[0], "", RenderOptions{DatabaseRows: rows})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected render issues: %#v", issues)
	}
	text := map[string]string{}
	for _, widget := range widgets {
		text[widget.ID] = widget.Text
	}
	if got := text[WidgetID("notes-table")+"::row0::cell0"]; got != "Title" {
		t.Errorf("table heading = %q", got)
	}
	if got := text[WidgetID("notes-table")+"::row1::cell0"]; got != "Ship it" {
		t.Errorf("first bound cell = %q", got)
	}
	if got := text[WidgetID("notes-table")+"::row2::cell1"]; got != "2026-11-02" {
		t.Errorf("second bound cell = %q", got)
	}

	child.Type = "list"
	child.ID = "notes-list"
	child.Props = map[string]any{"source": "notes", "itemColumn": "title"}
	widgets, _, err = BuildWidgetsWithOptions(project.Windows[0], "", RenderOptions{DatabaseRows: rows})
	if err != nil {
		t.Fatal(err)
	}
	text = map[string]string{}
	for _, widget := range widgets {
		text[widget.ID] = widget.Text
	}
	if got := text[WidgetID("notes-list")+"::item0"]; got != "Ship it" {
		t.Errorf("first list item = %q", got)
	}
	if got := text[WidgetID("notes-list")+"::item1"]; got != "Review" {
		t.Errorf("second list item = %q", got)
	}
}

func TestDatabaseTableSortingKeepsRecordIDsAligned(t *testing.T) {
	props := Props{"sortBy": "title", "sortDesc": true}
	data := applyDatabaseView(props, DatabaseRows{
		Columns: []string{"title"},
		IDs:     []int64{4, 2, 9},
		Rows:    [][]string{{"Zulu"}, {"Alpha"}, {"Beta"}},
	})
	if len(data.Rows) != 3 || data.Rows[0][0] != "Zulu" || data.IDs[0] != 4 || data.Rows[1][0] != "Beta" || data.IDs[1] != 9 || data.Rows[2][0] != "Alpha" || data.IDs[2] != 2 {
		t.Fatalf("sorting separated row values from their IDs: %+v", data)
	}
}

func TestDatabaseFormCreatesPreservesValidationInputAndEditsBoundRows(t *testing.T) {
	tableComponent, ok := Component("table")
	if !ok {
		t.Fatal("table component is missing from the palette")
	}
	var hasEditAction bool
	for _, property := range tableComponent.Props {
		if property.Key == "rowEdit" && property.Type == "bool" {
			hasEditAction = true
		}
	}
	if !hasEditAction {
		t.Fatal("table edit action should be added by the native catalogue overlay")
	}

	component, ok := Component("database-form")
	if !ok {
		t.Fatal("database form component is missing from the palette")
	}
	var sourceType string
	for _, property := range component.Props {
		if property.Key == "source" {
			sourceType = property.Type
		}
	}
	if sourceType != "dbtable" {
		t.Fatalf("database form source property should use the table picker, got %q", sourceType)
	}
	project := NewProject()
	if err := project.SetDatabase(DatabaseSchema{Tables: []*DatabaseTable{{ID: "notes", Columns: []*DatabaseColumn{
		{Name: "title", Type: "text", Required: true, Unique: true},
		{Name: "done", Type: "boolean"},
		{Name: "attachment", Type: "blob"},
	}}}}); err != nil {
		t.Fatal(err)
	}
	form := &Node{ID: "note-form", Type: "database-form", Props: map[string]any{"source": "notes"}}
	table := &Node{ID: "notes-table", Type: "table", Props: map[string]any{"source": "notes", "rowEdit": true, "rowDelete": true}}
	project.Windows[0].Root.Children = append(project.Windows[0].Root.Children, form, table)
	rows := map[string]DatabaseRows{"notes": {Columns: []string{"title", "done"}, IDs: []int64{12}, Rows: [][]string{{"Ship it", "false"}}}}
	var gotAction string
	var gotValues map[string]string
	var gotID int64
	var refreshed, deleted int
	forms := NewDatabaseForms()
	options := RenderOptions{
		DatabaseSchema: &DatabaseSchema{Tables: []*DatabaseTable{{ID: "notes", Columns: []*DatabaseColumn{{Name: "title", Type: "text", Required: true, Unique: true}, {Name: "done", Type: "boolean"}, {Name: "attachment", Type: "blob"}}}}},
		DatabaseRows:   rows,
		DatabaseForms:  forms,
		DatabaseActions: &DatabaseActions{
			Read: func(table string, id int64) (map[string]any, error) {
				gotID = id
				return map[string]any{"title": "Ship it", "done": false, "attachment": []byte("raw bytes")}, nil
			},
			Perform: func(table, action string, id int64, values map[string]string) error {
				gotAction, gotID, gotValues = action, id, values
				if values["title"] == "duplicate" {
					return fmt.Errorf("title must be unique")
				}
				return nil
			},
			ConfirmDelete: func(table string, id int64) { deleted = int(id) },
			Refresh:       func() { refreshed++ },
		},
	}
	widgets, issues, err := BuildWidgetsWithOptions(project.Windows[0], "", options)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("database form issues: %+v", issues)
	}
	byID := map[string]*fluidui.Widget{}
	for _, widget := range widgets {
		byID[widget.ID] = widget
	}
	field := byID[WidgetID("note-form")+"::field:title"]
	boolean := byID[WidgetID("note-form")+"::field:done"]
	if field == nil || boolean == nil || boolean.Kind != fluidui.SelectKind || byID[WidgetID("note-form")+"::field:attachment"].Kind != fluidui.TextareaKind {
		t.Fatalf("schema fields missing or incorrectly typed: %v %v", field, boolean)
	}
	field.Text, boolean.Choice = "duplicate", "true"
	byID[WidgetID("note-form")+"::create"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if byID[WidgetID("note-form")+"::status"].Text != "title must be unique" || field.Text != "duplicate" {
		t.Fatal("validation feedback cleared or lost entered values")
	}
	field.Text = "A fresh note"
	byID[WidgetID("note-form")+"::create"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if gotAction != "create" || gotValues["title"] != "A fresh note" || gotValues["done"] != "true" || refreshed != 1 {
		t.Fatalf("create did not submit and refresh: action=%q values=%v refreshed=%d", gotAction, gotValues, refreshed)
	}
	if field.Text != "" || !byID[WidgetID("note-form")+"::update"].Hidden {
		t.Fatal("successful create did not reset the form for the next record")
	}
	refreshedWidgets, _, err := BuildWidgetsWithOptions(project.Windows[0], "", options)
	if err != nil {
		t.Fatal(err)
	}
	for _, widget := range refreshedWidgets {
		if widget.ID == WidgetID("notes-table")+"::row1::edit" {
			widget.OnEvent(fluidui.Event{Type: fluidui.Click})
		}
	}
	if byID[WidgetID("note-form")+"::field:title"].Text != "Ship it" || byID[WidgetID("note-form")+"::update"].Hidden {
		t.Fatal("a refreshed table edit button must target the installed form controls")
	}
	byID[WidgetID("notes-table")+"::row1::edit"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if gotID != 12 || byID[WidgetID("note-form")+"::field:title"].Text != "Ship it" || byID[WidgetID("note-form")+"::field:attachment"].Text != "raw bytes" || byID[WidgetID("note-form")+"::update"].Hidden {
		t.Fatalf("Edit did not load the selected record into the form: id=%d title=%q update=%+v", gotID, byID[WidgetID("note-form")+"::field:title"].Text, byID[WidgetID("note-form")+"::update"])
	}
	if byID[WidgetID("note-form")+"::title"].Text != "Edit record" {
		t.Fatal("edit flow did not identify the selected record mode")
	}
	byID[WidgetID("note-form")+"::update"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if gotAction != "update" || gotID != 12 {
		t.Fatalf("edit did not target selected row: action=%q id=%d", gotAction, gotID)
	}
	byID[WidgetID("note-form")+"::cancel"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if byID[WidgetID("note-form")+"::title"].Text != "New record" || byID[WidgetID("note-form")+"::field:title"].Text != "" {
		t.Fatal("cancel did not reset the edit form")
	}
	byID[WidgetID("notes-table")+"::row1::delete"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if deleted != 12 {
		t.Fatalf("delete confirmation did not target selected row: %d", deleted)
	}
}
