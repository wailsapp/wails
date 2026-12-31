package datasource_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// importedProjects are Constructor projects that seed their samples, imported as
// wails3 edit import imports them.
var importedProjects = []string{"dogfood9-stock", "dogfood10-gym", "dogfood10-meals", "dogfood8-invoicing", "dogfood11-volunteers", "dogfood12-home"}

// The Tables an import binds to data-sources show the same rows in a development run
// as on Constructor's canvas, over the seeded samples: the window-parity helper's
// check, on projects nobody wrote for wails. A Table that shows every row of its
// table shows each sample.
func TestImportedTablesShowTheSameRowsInTheAppAndOnTheCanvas(t *testing.T) {
	for _, name := range importedProjects {
		t.Run(name, func(t *testing.T) {
			project, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "fluidui", "constructor", "importer", "testdata", "projects", name+".json"))
			must(t, err)
			result, err := importer.Convert(project, nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			must(t, err)
			files := fstest.MapFS{}
			for file, content := range result.Files {
				files[file] = &fstest.MapFile{Data: content}
			}
			main := result.Main()
			var view viewdoc.Project
			must(t, json.Unmarshal(result.Files[main], &view))
			// Tall enough that every row is on screen, where the helper reads it.
			view.Windows[0].Height = 6000
			tall, err := json.Marshal(view)
			must(t, err)
			files[main] = &fstest.MapFile{Data: tall}
			samples := map[string]int{}
			for file, content := range result.Files {
				var object struct {
					Samples []json.RawMessage `json:"samples"`
				}
				if json.Unmarshal(content, &object) == nil && len(object.Samples) > 0 {
					samples[file] = len(object.Samples)
				}
			}
			objects := map[string]string{}
			var tables []*viewdoc.Node
			view.Windows[0].Root.Walk(func(n *viewdoc.Node) bool {
				switch n.Type {
				case viewdoc.DataSourceType:
					objects[viewdoc.NodeProps(n)["name"].(string)] = "data/" + viewdoc.NodeProps(n)["object"].(string) + ".data.json"
				case "table":
					if specs, err := n.Bindings(); err == nil && specs["rows"].Source != "" {
						tables = append(tables, n)
					}
				}
				return true
			})
			if len(tables) == 0 {
				t.Fatal("no Table is bound to a data-source")
			}
			w := tableInApp(t, files, main)
			for _, table := range tables {
				app := w.table(table.ID)
				canvas := tableOnCanvas(t, files, main, table.ID, nil)
				// The helper reads the rows a table has on screen, so a long table is
				// compared over the rows the app shows, the first of the canvas's.
				if shown := len(app.Cells); shown > 0 && shown < len(canvas.Cells) {
					canvas = shownTable{Cells: canvas.Cells[:shown], Buttons: canvas.Buttons[:shown], Marked: canvas.Marked[:shown], Empty: canvas.Empty}
				} else if shown == 0 && len(canvas.Cells) > 0 {
					t.Errorf("%s shows no rows in the app, and %d on the canvas", table.ID, len(canvas.Cells))
				}
				sameTable(t, name+" "+table.ID, app, canvas, canvas.String())
				props := viewdoc.NodeProps(table)
				specs, _ := table.Bindings()
				source := specs["rows"].Source[:len(specs["rows"].Source)-len(".rows")]
				_, filtered := props["filterValueFrom"]
				_, where := props["where"]
				_, limited := props["rowLimit"].(float64)
				if limited && props["rowLimit"].(float64) == 0 {
					limited = false
				}
				if all := tableOnCanvas(t, files, main, table.ID, nil); !filtered && !where && !limited && len(all.Cells) != samples[objects[source]] {
					t.Errorf("%s shows %d rows of %s's %d samples:\n%s", table.ID, len(all.Cells), source, samples[objects[source]], all)
				}
			}
		})
	}
}
