package importer_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// project is a Constructor project with one window holding nodes, and extra
// project keys after it.
func project(nodes string, extra ...string) []byte {
	keys := ""
	for _, key := range extra {
		keys += ", " + key
	}
	return []byte(`{"version": 1, "name": "Test", "windows": [{"id": "main", "name": "Main", "title": "Test", "width": 640, "height": 480, "main": true,
	  "root": {"id": "page", "type": "page", "children": [` + nodes + `]}}]` + keys + `}`)
}

func convert(t *testing.T, data []byte) *importer.Result {
	t.Helper()
	result, err := importer.Convert(data, nil, importer.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// node is the converted node with an ID, in the named view.
func node(t *testing.T, result *importer.Result, file, id string) *viewdoc.Node {
	t.Helper()
	var view viewdoc.Project
	if err := json.Unmarshal(result.Files[file], &view); err != nil {
		t.Fatal(err)
	}
	var found *viewdoc.Node
	view.Windows[0].Root.Walk(func(n *viewdoc.Node) bool {
		if n.ID == id {
			found = n
		}
		return found == nil
	})
	return found
}

func notesOf(result *importer.Result, kind importer.Kind) []importer.Note {
	return slices.DeleteFunc(slices.Clone(result.Notes), func(note importer.Note) bool { return note.Kind != kind })
}

func hasNote(result *importer.Result, kind importer.Kind, node, property string) bool {
	return slices.ContainsFunc(result.Notes, func(note importer.Note) bool {
		return note.Kind == kind && note.Node == node && note.Property == property
	})
}

func TestEachWindowBecomesAViewWithTheMainOneFirst(t *testing.T) {
	result := convert(t, []byte(`{"version": 1, "name": "Two", "windows": [
	  {"id": "Settings Window", "name": "Settings", "title": "Settings", "width": 300, "height": 200, "root": {"id": "p1", "type": "page"}},
	  {"id": "home", "name": "Home", "title": "Home", "width": 400, "height": 300, "main": true, "root": {"id": "p2", "type": "page"}}]}`))
	if want := []string{"home.view.json", "settings-window.view.json"}; !slices.Equal(result.Views, want) {
		t.Fatalf("views %v, want %v", result.Views, want)
	}
	var view struct {
		Requires []string
		Windows  []struct{ ID string }
	}
	if err := json.Unmarshal(result.Files["settings-window.view.json"], &view); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(view.Requires, []string{"wails.native-views/1"}) || len(view.Windows) != 1 || view.Windows[0].ID != "Settings Window" {
		t.Fatalf("view %s", result.Files["settings-window.view.json"])
	}
}

func TestTheThemeTakesTheViewsNames(t *testing.T) {
	result := convert(t, project(``, `"theme": {"accent": "#0f766e", "radius": 10, "mode": "auto", "base": "zinc", "font": "system", "density": "comfortable"}`))
	var view struct{ Theme map[string]any }
	if err := json.Unmarshal(result.Files["main.view.json"], &view); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"family": "australis", "primary": "#0f766e", "radius": float64(10), "mode": "system"}
	if len(view.Theme) != len(want) {
		t.Fatalf("theme %v, want %v", view.Theme, want)
	}
	for key, value := range want {
		if view.Theme[key] != value {
			t.Errorf("theme.%s = %v, want %v", key, view.Theme[key], value)
		}
	}
	if !hasNote(result, importer.NoEquivalent, "", "theme.base") || hasNote(result, importer.NoEquivalent, "", "theme.font") {
		t.Errorf("notes %v", result.Notes)
	}
}

func TestEditorBookkeepingGoesAndOtherKeysAreReported(t *testing.T) {
	result := convert(t, project(`{"id": "go", "type": "button", "templateName": "Go", "nameSet": true, "sparkle": 1, "props": {"label": "Go"}}`))
	if n := node(t, result, "main.view.json", "go"); n == nil || len(n.Extra) != 0 {
		t.Fatalf("node %+v", n)
	}
	if notes := notesOf(result, importer.NoEquivalent); len(notes) != 1 || notes[0].Property != "sparkle" {
		t.Fatalf("notes %v", result.Notes)
	}
}

func TestAComponentViewsCannotShowIsLeftOutAndSaysWhy(t *testing.T) {
	result := convert(t, project(`{"id": "add", "type": "database-form", "props": {"source": "tasks"}},
	  {"id": "drop", "type": "dropzone"}, {"id": "mystery", "type": "hologram"}`))
	for _, id := range []string{"add", "drop", "mystery"} {
		if node(t, result, "main.view.json", id) != nil {
			t.Errorf("%s was kept", id)
		}
	}
	if !hasNote(result, importer.NeedsData, "add", "") || !hasNote(result, importer.Refused, "drop", "") || !hasNote(result, importer.Refused, "mystery", "") {
		t.Fatalf("notes %v", result.Notes)
	}
}

func TestATableThatReadATableKeepsItsHeadingsAndShowsNoSampleRows(t *testing.T) {
	result := convert(t, project(`{"id": "tasks", "type": "table", "style": {"flex": "1"}, "props": {"source": "tasks", "heading": "Open tasks",
	  "columns": ["Title=title", "Due = due_on", "Done"], "sortBy": "due_on", "rowDelete": true, "rowEdit": false, "rowLimit": 0, "where": "done = false"}}`))
	table := node(t, result, "main.view.json", "tasks")
	if table == nil {
		t.Fatal("no table")
	}
	columns, _ := json.Marshal(table.Props["columns"])
	rows, _ := json.Marshal(table.Props["rows"])
	if string(columns) != `["Title","Due","Done"]` || string(rows) != `[]` || len(table.Props) != 2 {
		t.Fatalf("props %v", table.Props)
	}
	group := node(t, result, "main.view.json", "tasks-group")
	heading := node(t, result, "main.view.json", "tasks-heading")
	if group == nil || heading == nil || heading.Props["text"] != "Open tasks" || group.Style["flex"] != "1" || group.Children[1].ID != "tasks" || group.Hidden {
		t.Fatalf("group %+v heading %+v", group, heading)
	}
	for _, property := range []string{"source", "sortBy", "rowDelete", "where"} {
		if !hasNote(result, importer.NeedsData, "tasks", property) {
			t.Errorf("no note for %s: %v", property, result.Notes)
		}
	}
	if hasNote(result, importer.NeedsData, "tasks", "rowEdit") || hasNote(result, importer.NeedsData, "tasks", "rowLimit") {
		t.Errorf("a default was reported: %v", result.Notes)
	}
}

func TestAStatThatCountedATableShowsNoSampleNumber(t *testing.T) {
	result := convert(t, project(`{"id": "total", "type": "stat", "props": {"label": "Total", "value": "1,284", "binding": "sum(orders.total)"}},
	  {"id": "fixed", "type": "stat", "props": {"label": "Fixed", "value": "12"}}`))
	if value := node(t, result, "main.view.json", "total").Props["value"]; value != "—" {
		t.Errorf("a bound stat shows %v", value)
	}
	if value := node(t, result, "main.view.json", "fixed").Props["value"]; value != "12" {
		t.Errorf("a stat with its own value shows %v", value)
	}
	if !hasNote(result, importer.NeedsData, "total", "binding") {
		t.Errorf("notes %v", result.Notes)
	}
}

func TestAHiddenTableHidesItsHeadingToo(t *testing.T) {
	result := convert(t, project(`{"id": "log", "type": "table", "hidden": true, "props": {"heading": "Log"}}`))
	if group, table := node(t, result, "main.view.json", "log-group"), node(t, result, "main.view.json", "log"); group == nil || !group.Hidden || table.Hidden {
		t.Fatalf("group %+v table %+v", group, table)
	}
}

func TestPropertiesAViewNamesAnotherWayComeAcross(t *testing.T) {
	result := convert(t, project(`{"id": "title", "type": "heading", "props": {"text": "Hi", "level": 1, "size": "3"}},
	  {"id": "plain", "type": "heading", "props": {"text": "Same", "level": 2, "size": "2"}},
	  {"id": "spend", "type": "chart", "props": {"kind": "line", "labels": ["Jan", "Feb"], "values": ["3", "4.5"], "seriesLabel": "Spent", "showTable": true}},
	  {"id": "close", "type": "iconbutton", "props": {"icon": "x", "label": "Close"}},
	  {"id": "grid", "type": "grid", "style": {"grid-template-columns": "1fr 1fr 1fr"}, "props": {"gap": 12}}`))
	title := node(t, result, "main.view.json", "title")
	if title.Style["font-size"] != "24px" || title.Props["level"] != float64(1) || title.Props["size"] != nil {
		t.Errorf("title %+v", title)
	}
	if plain := node(t, result, "main.view.json", "plain"); plain.Style != nil || plain.Props["size"] != nil {
		t.Errorf("plain %+v", plain)
	}
	chart := node(t, result, "main.view.json", "spend")
	items, _ := json.Marshal(chart.Props["items"])
	series, _ := json.Marshal(chart.Props["series"])
	if chart.Props["chartType"] != "line" || string(items) != `["Jan: 3","Feb: 4.5"]` || string(series) != `["Spent"]` {
		t.Errorf("chart %v", chart.Props)
	}
	if chart.Props["showTable"] != true || hasNote(result, importer.NoEquivalent, "spend", "showTable") {
		t.Errorf("a chart's table comes across: %v, notes %v", chart.Props, result.Notes)
	}
	if close := node(t, result, "main.view.json", "close"); close.Props["title"] != "Close" || close.Props["label"] != nil {
		t.Errorf("icon button %v", close.Props)
	}
	if grid := node(t, result, "main.view.json", "grid"); grid.Props["columns"] != float64(3) || grid.Props["gap"] != "12px" || grid.Style != nil {
		t.Errorf("grid %+v", grid)
	}
}

func TestALabelForAControlBecomesItsLabel(t *testing.T) {
	result := convert(t, project(`{"id": "name-label", "type": "label", "props": {"text": "Your name", "for": "name"}},
	  {"id": "name", "type": "input"},
	  {"id": "find-label", "type": "label", "props": {"text": "Find", "for": "find"}},
	  {"id": "find", "type": "search"}`))
	if node(t, result, "main.view.json", "name-label") != nil || node(t, result, "main.view.json", "name").Props["label"] != "Your name" {
		t.Errorf("the input did not take its label: %s", result.Files["main.view.json"])
	}
	if node(t, result, "main.view.json", "find-label") == nil || !hasNote(result, importer.Ignored, "find-label", "for") {
		t.Errorf("a search has no label of its own, so its label stays: %v", result.Notes)
	}
}

func TestAPropertyViewsIgnoreIsLeftOutOnlyWhenItSaysSomething(t *testing.T) {
	result := convert(t, project(`{"id": "raised", "type": "card", "props": {"elevated": true}},
	  {"id": "box", "type": "card", "props": {"elevated": false}}`))
	if raised := node(t, result, "main.view.json", "raised"); raised.Props["elevated"] != nil {
		t.Errorf("card %v", raised.Props)
	}
	if !hasNote(result, importer.Ignored, "raised", "elevated") || hasNote(result, importer.Ignored, "box", "elevated") {
		t.Errorf("notes %v", result.Notes)
	}
}

func TestWindowAndApplicationSettingsSayWhereTheyGo(t *testing.T) {
	result := convert(t, []byte(`{"version": 1, "name": "S", "config": {"productName": "Room", "singleInstance": true}, "menus": [{"label": "File"}],
	  "services": [{"name": "clock"}], "rules": [{"name": "Open settings"}], "database": {"tables": [{"name": "tasks", "columns": [{}, {}], "sampleRows": [{}]}]},
	  "windows": [{"id": "main", "name": "Main", "title": "S", "width": 300, "height": 200, "kind": "main", "main": true, "resizable": true,
	    "frameless": false, "minWidth": 200, "modal": true, "root": {"id": "p", "type": "page"}},
	  {"id": "fixed", "name": "Fixed", "title": "F", "width": 300, "height": 200, "resizable": false, "centered": false, "root": {"id": "q", "type": "page"}}]}`))
	for _, property := range []string{"config.productName", "config.singleInstance", "menus", "services", "minWidth", "modal"} {
		if !slices.ContainsFunc(result.Notes, func(note importer.Note) bool { return note.Kind == importer.InGo && note.Property == property }) {
			t.Errorf("no note for %s", property)
		}
	}
	for _, property := range []string{"resizable", "frameless", "kind", "main"} {
		if slices.ContainsFunc(result.Notes, func(note importer.Note) bool { return note.View == "main.view.json" && note.Property == property }) {
			t.Errorf("%s is what a window has anyway, so it needs no note", property)
		}
	}
	for _, property := range []string{"resizable", "centered"} {
		if !slices.ContainsFunc(result.Notes, func(note importer.Note) bool { return note.View == "fixed.view.json" && note.Property == property }) {
			t.Errorf("%s false is not what a window has anyway, so it needs a note: %v", property, result.Notes)
		}
	}
	for _, property := range []string{"table tasks", `rules "Open settings"`} {
		if !slices.ContainsFunc(result.Notes, func(note importer.Note) bool { return note.Kind == importer.NeedsData && note.Property == property }) {
			t.Errorf("no note for %s: %v", property, result.Notes)
		}
	}
	var view map[string]json.RawMessage
	_ = json.Unmarshal(result.Files["main.view.json"], &view)
	for _, key := range []string{"config", "menus", "services", "rules", "database"} {
		if _, kept := view[key]; kept {
			t.Errorf("the view kept %s", key)
		}
	}
}

// A Data converter sees the data keys and each node first, and what it takes is
// not reported.
type fakeData struct{ keys []string }

func (f *fakeData) Project(keys map[string]json.RawMessage) (map[string][]byte, []importer.Note, error) {
	for key := range keys {
		f.keys = append(f.keys, key)
	}
	return map[string][]byte{"data/task.data.json": []byte("{}\n")}, nil, nil
}

func (f *fakeData) Node(_ string, n *viewdoc.Node) []importer.Note {
	if n.Type == "table" {
		delete(n.Props, "source")
		return []importer.Note{{Kind: importer.Converted, Node: n.ID, Property: "source", Reason: "a data-source"}}
	}
	return nil
}

func TestADataConverterTakesWhatItCarriesOver(t *testing.T) {
	data := &fakeData{}
	result, err := importer.Convert(project(`{"id": "tasks", "type": "table", "props": {"source": "tasks", "sortBy": "due"}}`,
		`"database": {"tables": [{"name": "tasks"}]}`, `"rules": []`), nil, importer.Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(data.keys, []string{"database"}) || string(result.Files["data/task.data.json"]) != "{}\n" {
		t.Fatalf("keys %v files %v", data.keys, result.Files)
	}
	if hasNote(result, importer.NeedsData, "tasks", "source") || !hasNote(result, importer.Converted, "tasks", "source") || !hasNote(result, importer.NeedsData, "tasks", "sortBy") {
		t.Fatalf("notes %v", result.Notes)
	}
}

func TestAssetsAndTheNamePlaceholderComeAlong(t *testing.T) {
	assets := fstest.MapFS{"logo.png": {Data: []byte("png")}, "icons/a.svg": {Data: []byte("<svg/>")}, ".DS_Store": {Data: []byte("x")}}
	result, err := importer.Convert(project(`{"id": "brand", "type": "heading", "props": {"text": "{{name}} \"pro\""}}`), assets, importer.Options{Name: `Ada's "app"`})
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Files["assets/logo.png"]) != "png" || string(result.Files["assets/icons/a.svg"]) != "<svg/>" || result.Files["assets/.DS_Store"] != nil {
		t.Fatalf("files %v", slices.Collect(func(yield func(string) bool) {
			for name := range result.Files {
				yield(name)
			}
		}))
	}
	if text := node(t, result, "main.view.json", "brand").Props["text"]; text != `Ada's "app" "pro"` {
		t.Fatalf("text %q", text)
	}
}

func TestConvertDirReadsAFolderOrAProjectFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, importer.ProjectFile), project(``), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "a.png"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{dir, filepath.Join(dir, importer.ProjectFile)} {
		result, err := importer.ConvertDir(source, importer.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if result.Main() != "main.view.json" || string(result.Files["assets/a.png"]) != "a" {
			t.Fatalf("%s: views %v", source, result.Views)
		}
	}
	if _, err := importer.ConvertDir(t.TempDir(), importer.Options{}); err == nil || !strings.Contains(err.Error(), "has no constructor.json") {
		t.Fatalf("err = %v", err)
	}
}

func TestWhatIsNotAProjectIsRefused(t *testing.T) {
	for name, data := range map[string]string{
		"not JSON":     `{`,
		"newer format": `{"version": 2, "windows": [{"id": "m"}]}`,
		"no window":    `{"version": 1, "windows": []}`,
	} {
		if _, err := importer.Convert([]byte(data), nil, importer.Options{}); err == nil {
			t.Errorf("%s converted", name)
		}
	}
}

// A grid template of shares of the width is the grid's column widths, and one of
// equal shares its columns; one of fixed widths says what to set.
func TestAGridTemplateOfSharesIsItsColumnWidths(t *testing.T) {
	result := convert(t, project(`{"id": "two", "type": "grid", "style": {"grid-template-columns": "2fr 3fr"}},
		{"id": "three", "type": "grid", "style": {"grid-template-columns": "repeat(2, 1fr) 2fr"}},
		{"id": "even", "type": "grid", "style": {"grid-template-columns": "repeat(3, 1fr)"}},
		{"id": "fixed", "type": "grid", "style": {"grid-template-columns": "200px 1fr"}},
		{"id": "given", "type": "grid", "props": {"columnWidths": "1:4"}}`))
	for id, want := range map[string]any{"two": "2:3", "three": "1:1:2", "given": "1:4"} {
		if got := node(t, result, "main.view.json", id).Props["columnWidths"]; got != want {
			t.Errorf("%s columnWidths %v, want %v", id, got, want)
		}
	}
	if got := node(t, result, "main.view.json", "even").Props["columns"]; got != 3. {
		t.Errorf("even columns %v", got)
	}
	if _, set := node(t, result, "main.view.json", "fixed").Props["columnWidths"]; set || !hasNote(result, importer.NoEquivalent, "fixed", "style.grid-template-columns") {
		t.Errorf("a template of fixed widths: notes %v", result.Notes)
	}
	if hasNote(result, importer.NoEquivalent, "given", "columnWidths") {
		t.Error("a grid's own columnWidths is reported as having no equivalent")
	}
}
