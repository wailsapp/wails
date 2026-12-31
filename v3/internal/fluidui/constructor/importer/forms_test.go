package importer_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A Database form of an imported project adds a record to its table's data object,
// headless, as the application would: a person fills its fields and presses its
// button, and the record is in the data-source's rows, which a list over them shows
// after the samples the table was seeded with. The window helpers follow those of
// pkg/fluidui/view/datasource's parity suite.
//
// The importer does not bind a project's Tables to their data-sources yet, so the
// test adds a list of the same rows to the view, where the project's Table would
// show them.
func TestAnImportedDatabaseFormAddsARecord(t *testing.T) {
	cases := []struct {
		project, tab, form, source string
		// fill is what a person types, by field; the first is what the list shows.
		fill [][2]string
	}{
		{"dogfood19-cafe", "tab_4", "database-form_4", "menuItems", [][2]string{{"name", "Oat flat white"}, {"price", "3.4"}}},
		{"dogfood18-helpdesk", "", "database-form_2", "customers", [][2]string{{"name", "Ada Byron"}, {"email", "ada@example.com"}, {"phone", "0161 496 0000"}}},
		{"dogfood20-hire", "tab_2", "database-form_2", "items", [][2]string{{"name", "Pressure washer"}, {"daily-rate", "18.5"}, {"deposit", "50"}}},
		{"dogfood19-recruitment", "tab_2", "database-form_2", "candidates", [][2]string{{"name", "Grace Hopper"}, {"email", "grace@example.com"}}},
	}
	for _, c := range cases {
		t.Run(c.project, func(t *testing.T) {
			result, err := importer.Convert(corpus(t)[c.project], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			if err != nil {
				t.Fatal(err)
			}
			files := viewFiles(result)
			main := result.Main()
			first := strings.ReplaceAll(c.fill[0][0], "-", "")
			files[main] = &fstest.MapFile{Data: withList(t, files[main].Data, c.source, first)}
			b := view.NewBindings()
			openData(t, b)
			page, err := view.LoadView(files, main, b)
			if err != nil {
				t.Fatal(err)
			}
			w := showImported(t, page)
			// These projects do not seed their samples, so the table starts as a
			// generated app's did: empty.
			seeded := w.listed()
			if c.tab != "" {
				w.press(c.tab + "::tab")
			}
			for _, field := range c.fill {
				w.typeInto(c.form+"-"+field[0], field[1])
			}
			w.press(c.form + "-submit")
			name := c.fill[0][1]
			w.until(name+" in the list", func() bool { return slices.Contains(w.listed(), name) })
			w.until("the form to start the next record", func() bool { return w.value(c.form+"-"+c.fill[0][0]) == "" })
			if got := w.listed(); len(got) != len(seeded)+1 {
				t.Fatalf("the list shows %d rows, from %d", len(got), len(seeded))
			}
		})
	}
}

// withList adds a list of a data-source's rows to the end of a view's page, showing
// one field of each.
func withList(t *testing.T, file []byte, source, field string) []byte {
	t.Helper()
	var project viewdoc.Project
	if err := json.Unmarshal(file, &project); err != nil {
		t.Fatal(err)
	}
	root := project.Windows[0].Root
	var row viewdoc.Node
	if err := json.Unmarshal([]byte(fmt.Sprintf(`{"id": "imported-list", "type": "list", "props": {"rowKey": "id"}, "style": {"height": "400px"},
		"bindings": {"rows": {"source": %q, "mode": "oneWay"}},
		"children": [{"id": "imported-row", "type": "text", "props": {"text": "{row.%s}"}}]}`, source+".rows", field)), &row); err != nil {
		t.Fatal(err)
	}
	root.Children = append([]*viewdoc.Node{&row}, root.Children...)
	encoded, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// importedWindow is a converted view in a real UI, driven by real input.
type importedWindow struct {
	t    *testing.T
	host *fluidui.UI
	app  uitest.App
}

func showImported(t *testing.T, v *view.View) *importedWindow {
	t.Helper()
	host := fluidui.NewUI()
	renderer, err := testrender.New(1200, 3000, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	t.Cleanup(host.Close)
	host.MeasureWidget = renderer.MeasureWidget
	host.Viewport = fluidui.Rect{W: 1200, H: 3000}
	if err := host.AddTree(fluidui.FlexColumn(v.Element("shown")).ID("host").Size(1200, 3000)); err != nil {
		t.Fatal(err)
	}
	settle := func() error {
		for range 3 {
			host.Flush()
			if err := host.Layout(host.Viewport); err != nil {
				return err
			}
			host.Update(0)
		}
		return nil
	}
	if err := settle(); err != nil {
		t.Fatal(err)
	}
	return &importedWindow{t, host, uitest.App{Driver: uitest.Headless{UI: host, Settle: settle}}}
}

func (w *importedWindow) settle() {
	w.t.Helper()
	if _, err := w.app.Driver.Snapshot(context.Background()); err != nil {
		w.t.Fatal(err)
	}
}

func (w *importedWindow) until(what string, done func() bool) {
	w.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			w.t.Fatalf("timed out waiting for %s: the list shows %v", what, w.listed())
		}
		w.settle()
		time.Sleep(time.Millisecond)
	}
}

func (w *importedWindow) press(id string) {
	w.t.Helper()
	for _, candidate := range []string{viewdoc.WidgetID(id) + "::control", viewdoc.WidgetID(id), viewdoc.WidgetID("") + id} {
		if _, found := w.host.Lookup(candidate); found {
			if err := w.app.Press(context.Background(), candidate); err != nil {
				w.t.Fatal(err)
			}
			if !fluidui.SettleKeeps(uihost.Key{}, 10*time.Second) {
				w.t.Fatalf("%s's action did not finish", id)
			}
			w.settle()
			return
		}
	}
	w.t.Fatalf("no widget %s", id)
}

func (w *importedWindow) typeInto(id, text string) {
	w.t.Helper()
	if err := w.app.Type(context.Background(), viewdoc.WidgetID(id)+"::control", text); err != nil {
		w.t.Fatalf("typing into %s: %v", id, err)
	}
}

func (w *importedWindow) value(id string) string {
	if control, found := w.host.Lookup(viewdoc.WidgetID(id) + "::control"); found {
		return control.Text
	}
	return ""
}

// listed is what the list of the data-source's rows shows.
func (w *importedWindow) listed() []string {
	var shown []string
	for slot := 0; ; slot++ {
		row, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:%s", viewdoc.WidgetID("imported-list"), slot, viewdoc.WidgetID("imported-row")))
		if !found {
			return shown
		}
		if w.host.Visible(row.ID) {
			shown = append(shown, row.Text)
		}
	}
}
