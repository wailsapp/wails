package importer_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// No converted view's headings skip a level, as wails3 edit check finds them: the
// heading a table, a list or a form brings with it takes the level after the heading
// before it, so a page's level 1 is followed by a 2. Nor does the check find an
// error in any view, its data-sources, conditions and references included.
func TestNoImportedHeadingSkipsALevel(t *testing.T) {
	jumps := 0
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		result, err := importer.Convert(corpus(t)[name], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, file := range result.Views {
			var project viewdoc.Project
			if err := json.Unmarshal(result.Files[file], &project); err != nil {
				t.Fatal(err)
			}
			for _, problem := range viewdoc.CheckDesign(&project, viewdoc.DesignOptions{Views: true, Data: viewFiles(result)}) {
				if problem.Severity == viewdoc.SeverityError {
					t.Errorf("%s %s: %s: %s", name, file, problem.Node, problem.Message)
				}
				if problem.Code == viewdoc.CodeHeadings && problem.Property == "level" {
					jumps++
					t.Errorf("%s %s: %s: %s", name, file, problem.Node, problem.Message)
				}
			}
		}
	}
	if jumps > 0 {
		t.Logf("%d headings skip a level", jumps)
	}
}

// Two tables under a page's heading are each a section of the page: their headings
// share the level after the page's, and keep the size they drew at.
func TestTablesUnderAPageHeadingAreItsSections(t *testing.T) {
	result := withData(t, project(`{"id": "title", "type": "heading", "props": {"text": "Orders", "level": 1}},
		{"id": "open", "type": "table", "props": {"source": "orders", "heading": "Open orders"}},
		{"id": "paid", "type": "table", "props": {"source": "orders", "heading": "Paid orders"}}`, shopTable))
	for _, id := range []string{"open-heading", "paid-heading"} {
		heading := node(t, result, "main.view.json", id)
		if heading.Props["level"] != 2. || heading.Style["font-size"] != "24px" {
			t.Errorf("%s is level %v at %s, want level 2 at 24px", id, heading.Props["level"], heading.Style["font-size"])
		}
	}
}
