package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openPreviewTasksWithCSV is openPreviewTasks with Export and Import buttons for the
// tasks, and a search box the table follows.
func openPreviewTasksWithCSV(t *testing.T) *Editor {
	t.Helper()
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	path := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(content, &document); err != nil {
		t.Fatal(err)
	}
	root := document["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	var children []any
	for _, child := range root["children"].([]any) {
		node := child.(map[string]any)
		if node["id"] == "tasks_table" {
			node["props"].(map[string]any)["searchBox"] = "find"
			children = append(children, map[string]any{"id": "find", "type": "search", "props": map[string]any{"placeholder": "Find"}})
		}
		children = append(children, node)
		if node["id"] == "history" {
			children = append(children,
				map[string]any{"id": "export", "type": "button", "props": map[string]any{"label": "Export"}, "events": map[string]any{"click": "tasks.exportCSV"}},
				map[string]any{"id": "import", "type": "button", "props": map[string]any{"label": "Import"}, "events": map[string]any{"click": "tasks.importCSV"}})
		}
	}
	root["children"] = children
	if content, err = json.Marshal(document); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(path)
	e.LoadViewManifest(views)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	pressWidget(t, e, "editor:preview")
	if !e.Preview || !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	return e
}

// Preview exports what its table shows, as the built app does, and imports a file as
// one change Undo takes back: each row a save through the data file's rules, a row its
// own checks refuse skipped by its row number.
func TestPreviewExportsAndImportsCSV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.csv")
	t.Setenv(uihost.ChooseFileEnv, path)
	e := openPreviewTasksWithCSV(t)
	previewType(t, e, "find", "venue")
	e.Tick()
	previewClick(t, e, viewdoc.WidgetID("export"))
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Preview wrote no file; status %q", e.Status)
	}
	if want := "Title,Stage,Done\r\nBook the venue,To do,No\r\n"; string(written) != want {
		t.Fatalf("Preview exported %q, want %q", written, want)
	}
	if want := "Exported 1 row to " + path; e.Status != want {
		t.Fatalf("status %q, want %q", e.Status, want)
	}

	previewType(t, e, "find", "")
	e.Tick()
	if err := os.WriteFile(path, []byte("Title,Hours,Done\nOrder flowers,2,no\n,1,no\nHire chairs,lots,yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	previewClick(t, e, viewdoc.WidgetID("import"))
	want := []string{"Book the venue | To do | No", "Order flowers | To do | No", "Send invites | To do | No"}
	if got := titles(e, "tasks_table"); !slices.Equal(got, want) {
		t.Fatalf("after the import the table shows %v, want %v; status %q", got, want, e.Status)
	}
	log := e.PreviewLog().Log
	last := log[len(log)-1]
	if !strings.HasPrefix(last.Said, "Imported Tasks from tasks.csv: 1 imported, 2 skipped: row 3 Title is required; row 4 Hours: ") || !slices.Equal(last.Rules, []string{"task: Start a new task"}) {
		t.Fatalf("the log says %+v", last)
	}
	pressWidget(t, e, "editor:undo")
	if got := titles(e, "tasks_table"); len(got) != 2 {
		t.Fatalf("Undo left %v", got)
	}
}

// In Preview with no file to read, an import says it runs in the built app.
func TestPreviewImportWithNoFileRunsInTheBuiltApp(t *testing.T) {
	t.Setenv(uihost.ChooseFileEnv, "")
	e := openPreviewTasksWithCSV(t)
	previewClick(t, e, viewdoc.WidgetID("import"))
	if !strings.Contains(e.Status, "tasks.importCSV runs in the built app") {
		t.Fatalf("status %q", e.Status)
	}
}
