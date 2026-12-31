package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The Problems panel reads a view's data-sources against the data files beside it, as
// the application will: an order naming no field is listed, under Database, with the
// fix that names the field it meant, and the fix clears it.
func TestTheProblemsPanelListsADataSourceOrderNamingNoField(t *testing.T) {
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	view := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
	content, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(content), `"order": "title"`, `"order": "titel"`, 1)
	if broken == string(content) {
		t.Fatal("the tasks view no longer orders by title")
	}
	if err := os.WriteFile(view, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	found := func() []viewdoc.Problem {
		var listed []viewdoc.Problem
		for _, p := range e.DesignProblems() {
			if p.Code == datalogic.CodeSourceOrder {
				listed = append(listed, p)
			}
		}
		return listed
	}
	listed := found()
	if len(listed) != 1 || listed[0].Node != "tasks" || listed[0].Group != viewdoc.GroupDatabase || listed[0].Severity != viewdoc.SeverityError {
		t.Fatalf("the panel lists %+v", listed)
	}
	at := slices.IndexFunc(listed[0].Fixes, func(f viewdoc.Fix) bool { return f.ID == datalogic.FixSourceName })
	if at < 0 || listed[0].Fixes[at].Title != "Order by title" {
		t.Fatalf("the fixes are %+v", listed[0].Fixes)
	}
	if _, err := e.ApplyFix(viewdoc.FixRequest{Problem: listed[0].ID, Fix: datalogic.FixSourceName}); err != nil {
		t.Fatal(err)
	}
	if left := found(); len(left) != 0 {
		t.Fatalf("after the fix: %+v", left)
	}
}

// The Problems panel reads a table's columns against the data file of the
// data-source it shows: a column naming no field is listed, under Database, where
// only the running app used to say so, and its fix renames it to the field it meant.
func TestTheProblemsPanelListsATableColumnNamingNoField(t *testing.T) {
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	view := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
	content, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(content), `"columns": ["Title", "Stage", "Done"]`, `"columns": ["Title", "Stgae", "Done"]`, 1)
	if broken == string(content) {
		t.Fatal("the tasks table no longer shows Title, Stage and Done")
	}
	if err := os.WriteFile(view, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	found := func() []viewdoc.Problem {
		var listed []viewdoc.Problem
		for _, p := range e.DesignProblems() {
			if p.Code == datalogic.CodeTableColumn {
				listed = append(listed, p)
			}
		}
		return listed
	}
	listed := found()
	if len(listed) != 1 || listed[0].Node != "tasks_table" || listed[0].Group != viewdoc.GroupDatabase || listed[0].Severity != viewdoc.SeverityError {
		t.Fatalf("the panel lists %+v", listed)
	}
	if len(listed[0].Fixes) != 1 || listed[0].Fixes[0].Title != "Show stage" {
		t.Fatalf("the fixes are %+v", listed[0].Fixes)
	}
	if _, err := e.ApplyFix(viewdoc.FixRequest{Problem: listed[0].ID, Fix: datalogic.FixColumnField}); err != nil {
		t.Fatal(err)
	}
	if left := found(); len(left) != 0 {
		t.Fatalf("after the fix: %+v", left)
	}
}
