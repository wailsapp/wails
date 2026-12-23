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

func projectFile(t *testing.T, path, name string) {
	t.Helper()
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	doc.Project.Name = name
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
}

func projectEditor(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestEditorProjectDialogsAndRecentProjectsPersist(t *testing.T) {
	e := projectEditor(t)
	if e.widgets["editor:project-dialog"] == nil || e.widgets["editor:dirty-dialog"] == nil {
		t.Fatal("project lifecycle dialogs were not mounted")
	}
	e.showProjectDialog()
	if !e.widgets["editor:project-dialog"].Open {
		t.Fatal("project dialog did not open")
	}
	path := filepath.Join(t.TempDir(), "first.json")
	projectFile(t, path, "first")
	if err := e.OpenProject(path); err != nil {
		t.Fatal(err)
	}
	if e.Document.Project.Name != "first" || e.Path != path {
		t.Fatalf("project did not open: %q at %q", e.Document.Project.Name, e.Path)
	}
	if len(e.RecentProjects) != 1 || e.RecentProjects[0] != path {
		t.Fatalf("opened project was not recorded: %#v", e.RecentProjects)
	}
	reloaded, err := ReadRecentProjects(e.RecentProjectsFile)
	if err != nil || !reflect.DeepEqual(reloaded, e.RecentProjects) {
		t.Fatalf("recents did not persist: %#v, %v", reloaded, err)
	}

	reopened := editorFixture(t)
	if err := reopened.SetRecentProjectsFile(e.RecentProjectsFile); err != nil {
		t.Fatal(err)
	}
	reopened.showProjectDialog()
	reopened.widgets["editor:recent-projects"].OnEvent(fluidui.Event{Type: fluidui.Change, ID: "editor:recent-projects", Value: path})
	reopened.openProjectFromDialog()
	if reopened.Path != path || reopened.Document.Project.Name != "first" {
		t.Fatal("a persisted recent project could not be reopened from the project dialog")
	}
}

func TestProjectKeyboardShortcutsOpenTheProjectDialog(t *testing.T) {
	e := projectEditor(t)
	e.UI.KeyDownWithModifiers(fluidui.KeyO, fluidui.Modifiers{Meta: true})
	if !e.widgets["editor:project-dialog"].Open {
		t.Fatal("Cmd/Ctrl+O did not open the project dialog")
	}
	if err := e.UI.CloseOverlay("editor:project-dialog"); err != nil {
		t.Fatal(err)
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyS, fluidui.Modifiers{Meta: true, Shift: true})
	if !e.widgets["editor:project-dialog"].Open {
		t.Fatal("Cmd/Ctrl+Shift+S did not open the Save As dialog")
	}
}

func TestOpeningProjectResetsNamedHistory(t *testing.T) {
	e := projectEditor(t)
	if _, err := e.Document.Add("preferences", -1, "button"); err != nil {
		t.Fatal(err)
	}
	currentPath := filepath.Join(t.TempDir(), "current.json")
	if err := e.SaveProject(currentPath); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "replacement.json")
	projectFile(t, target, "replacement")
	if err := e.OpenProject(target); err != nil {
		t.Fatal(err)
	}
	if got := e.Document.History(); got.Total != 0 || got.Position != 0 || len(got.Past) != 0 || len(got.Future) != 0 {
		t.Fatalf("opened project inherited prior history: %+v", got)
	}
}

func TestProjectBrowserListsJSONFilesAndOpensSelection(t *testing.T) {
	e := projectEditor(t)
	directory := t.TempDir()
	project := filepath.Join(directory, "design.json")
	projectFile(t, project, "browser project")
	if err := os.WriteFile(filepath.Join(directory, "notes.txt"), []byte("not a project"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.showProjectDialog()
	e.projectPathDraft = project
	e.widgets["editor:project-path"].Text = project
	e.browseProjects()
	options := e.widgets["editor:folder-projects"].Options
	if len(options) != 1 || options[0].Value != project {
		t.Fatalf("folder browser did not list only JSON files: %#v", options)
	}
	e.widgets["editor:folder-projects"].OnEvent(fluidui.Event{Type: fluidui.Change, ID: "editor:folder-projects", Value: project})
	e.openProjectFromDialog()
	if e.Path != project || e.Document.Project.Name != "browser project" {
		t.Fatal("selected project file did not open")
	}
}

func TestSaveAsChangesPathOnlyAfterSuccessfulWriteAndKeepsUnknownFields(t *testing.T) {
	e := projectEditor(t)
	original := filepath.Join(t.TempDir(), "original.json")
	e.Path = original
	e.Document.Project.Extra = map[string]json.RawMessage{"futureField": json.RawMessage(`{"enabled":true}`)}
	e.Document.Project.Name = "updated"
	oldPath := e.Path
	if err := e.SaveProjectAs(filepath.Join(t.TempDir(), "missing", "new.json")); err == nil {
		t.Fatal("Save As succeeded under a missing parent directory")
	}
	if e.Path != oldPath || !e.Document.Dirty() {
		t.Fatalf("failed Save As changed path or saved state: path=%q dirty=%v", e.Path, e.Document.Dirty())
	}
	newPath := filepath.Join(t.TempDir(), "new.json")
	projectChanged := ""
	e.OnProjectChange = func(path string) { projectChanged = path }
	if err := e.SaveProjectAs(newPath); err != nil {
		t.Fatal(err)
	}
	if e.Path != newPath || e.Document.Dirty() {
		t.Fatalf("successful Save As did not switch active file: path=%q dirty=%v", e.Path, e.Document.Dirty())
	}
	if projectChanged != newPath {
		t.Fatalf("Save As did not notify the host of the new project path: %q", projectChanged)
	}
	data, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	var future map[string]bool
	if err := json.Unmarshal(got["futureField"], &future); err != nil || !future["enabled"] {
		t.Fatalf("unknown project field was lost: %s (%v)", got["futureField"], err)
	}
	if len(e.RecentProjects) != 1 || e.RecentProjects[0] != newPath {
		t.Fatalf("saved path missing from recents: %#v", e.RecentProjects)
	}
}

func TestSaveAsProtectsExistingProjectsUntilReplaceIsConfirmed(t *testing.T) {
	e := projectEditor(t)
	current := filepath.Join(t.TempDir(), "current.json")
	projectFile(t, current, "existing current")
	e.Path = current
	e.Document.Project.Name = "current edits"
	target := filepath.Join(t.TempDir(), "other.json")
	projectFile(t, target, "other project")
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SaveProjectAs(target); err == nil {
		t.Fatal("direct Save As silently overwrote an existing project")
	}
	if e.Path != current || !e.Document.Dirty() {
		t.Fatal("rejected overwrite changed the active project or dirty state")
	}
	unchanged, err := os.ReadFile(target)
	if err != nil || string(unchanged) != string(before) {
		t.Fatalf("rejected overwrite changed target: %v", err)
	}
	if err := e.RequestSaveAs(target); err != nil {
		t.Fatal(err)
	}
	if !e.widgets["editor:overwrite-dialog"].Open {
		t.Fatal("Save As did not ask before replacing an existing project")
	}
	e.resolveSaveAs(false)
	if e.Path != current || !e.Document.Dirty() {
		t.Fatal("cancelling overwrite changed the active document")
	}
	if err := e.RequestSaveAs(target); err != nil {
		t.Fatal(err)
	}
	e.resolveSaveAs(true)
	loaded, err := Load(target)
	if err != nil || loaded.Project.Name != "current edits" || e.Path != target {
		t.Fatalf("confirmed overwrite did not save to the new path: %#v %v", loaded, err)
	}
}

func TestProjectSwitchCancelDiscardAndSave(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target.json")
	projectFile(t, target, "target")

	t.Run("cancel preserves dirty document", func(t *testing.T) {
		e := projectEditor(t)
		before, path := e.Document, e.Path
		e.Document.Project.Name = "unsaved"
		if err := e.OpenProject(target); err != nil {
			t.Fatal(err)
		}
		if !e.widgets["editor:dirty-dialog"].Open || e.Document != before || e.Path != path {
			t.Fatal("dirty switch replaced the current document before a choice")
		}
		e.resolvePendingOpen("cancel")
		if e.Document != before || e.Path != path || !e.Document.Dirty() || e.widgets["editor:dirty-dialog"].Open {
			t.Fatal("cancel did not preserve the dirty project")
		}
	})

	t.Run("discard opens target", func(t *testing.T) {
		e := projectEditor(t)
		e.Document.Project.Name = "unsaved"
		if err := e.OpenProject(target); err != nil {
			t.Fatal(err)
		}
		e.resolvePendingOpen("discard")
		if e.Path != target || e.Document.Project.Name != "target" || e.widgets["editor:dirty-dialog"].Open {
			t.Fatal("discard did not switch to the selected project")
		}
	})

	t.Run("save writes current then opens target", func(t *testing.T) {
		e := projectEditor(t)
		current := filepath.Join(t.TempDir(), "current.json")
		e.Path = current
		e.Document.Project.Name = "saved before switch"
		if err := e.OpenProject(target); err != nil {
			t.Fatal(err)
		}
		e.resolvePendingOpen("save")
		if e.Path != target || e.Document.Project.Name != "target" {
			t.Fatal("save choice did not switch to the target project")
		}
		loaded, err := Load(current)
		if err != nil || loaded.Project.Name != "saved before switch" {
			t.Fatalf("current project was not saved before switching: %#v %v", loaded, err)
		}
	})
}

func TestFailedProjectOpenPreservesCurrentDocumentAndPath(t *testing.T) {
	e := projectEditor(t)
	before, path := e.Document, e.Path
	if err := e.OpenProject(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("missing project opened")
	}
	if e.Document != before || e.Path != path {
		t.Fatal("failed open replaced current project state")
	}
}

func TestOpeningActiveProjectDoesNotOfferToDiscardDirtyChanges(t *testing.T) {
	e := projectEditor(t)
	path := filepath.Join(t.TempDir(), "active.json")
	projectFile(t, path, "on disk")
	e.Path = path
	e.Document.Project.Name = "unsaved"
	if err := e.OpenProject(path); err != nil {
		t.Fatal(err)
	}
	if e.widgets["editor:dirty-dialog"].Open || e.Document.Project.Name != "unsaved" || !e.Document.Dirty() {
		t.Fatal("opening the current path prompted to discard its dirty document")
	}
}

func TestFailedOpenAfterDiscardKeepsDirtyDocumentAndPrompt(t *testing.T) {
	e := projectEditor(t)
	before, path := e.Document, e.Path
	e.Document.Project.Name = "unsaved"
	if err := e.OpenProject(filepath.Join(t.TempDir(), "missing.json")); err != nil {
		t.Fatal(err)
	}
	e.resolvePendingOpen("discard")
	if e.Document != before || e.Path != path || !e.Document.Dirty() || !e.widgets["editor:dirty-dialog"].Open {
		t.Fatal("failed discard-open did not retain the current dirty document and prompt")
	}
}

func TestRecentProjectListDeduplicatesAndBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recent.json")
	paths := make([]string, recentProjectsLimit+3)
	for i := range paths {
		paths[i] = filepath.Join(t.TempDir(), "project.json")
	}
	first := paths[1]
	paths = append([]string{first}, paths...)
	if err := WriteRecentProjects(path, paths); err != nil {
		t.Fatal(err)
	}
	got, err := ReadRecentProjects(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != recentProjectsLimit || got[0] != first {
		t.Fatalf("unexpected recent list: %#v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i] == got[i-1] {
			t.Fatalf("duplicate recent project: %#v", got)
		}
	}
}

func TestMalformedRecentProjectFileStartsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recent.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadRecentProjects(path)
	if err != nil || len(got) != 0 {
		t.Fatalf("malformed preferences should recover as empty: %#v, %v", got, err)
	}
}
