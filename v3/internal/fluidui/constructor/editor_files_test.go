package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const followedView = `{
  "version": 1, "name": "Stats",
  "theme": {"family": "brand", "mode": "light"},
  "windows": [
    {"id": "main", "name": "Main", "title": "Main", "width": 560, "height": 480,
     "root": {"id": "content", "type": "page", "children": [
       {"id": "title", "type": "heading", "props": {"text": "Before"}},
       {"id": "total", "type": "stat-tile", "props": {"value": "42"}}
     ]}},
    {"id": "second", "name": "Second", "title": "Second", "width": 400, "height": 300,
     "root": {"id": "other", "type": "page", "children": [{"id": "note", "type": "text", "props": {"text": "Note"}}]}}
  ]
}`

const followedTheme = `{"extends": "borealis", "tokens": {"primary": "#112233"}}`

// followed is an open project on disk, and the clock that polls it.
type followed struct {
	t         *testing.T
	e         *Editor
	directory string
	view      string
	now       time.Time
}

func (f *followed) write(name, content string) {
	f.t.Helper()
	path := filepath.Join(f.directory, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *followed) read(name string) string {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.directory, name))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

// settle lets the editor see a change, wait for it to stop, and act on it.
func (f *followed) settle() {
	f.t.Helper()
	for range 3 {
		f.now = f.now.Add(2 * followInterval)
		f.e.followFiles(f.now)
	}
	f.e.Tick()
}

func followProject(t *testing.T) *followed {
	t.Helper()
	f := &followed{t: t, directory: t.TempDir(), now: time.Now().Add(time.Hour)}
	f.view = filepath.Join(f.directory, "stats"+viewdoc.ViewFileSuffix)
	f.write("stats"+viewdoc.ViewFileSuffix, followedView)
	f.write("components/stat-tile"+viewdoc.ComponentExtension, statTile)
	f.write("themes/brand"+skins.ThemeExtension, followedTheme)
	f.write(viewdoc.ViewManifestFile, `{"version":1,"properties":[{"name":"model.title","type":"string"}]}`)
	components, err := viewdoc.LoadProjectComponents(os.DirFS(f.directory), ".")
	if err != nil {
		t.Fatal(err)
	}
	useComponents(t, components)
	doc, err := Load(f.view)
	if err != nil {
		t.Fatal(err)
	}
	style, _, err := ProjectStyle(doc.Project, f.directory)
	if err != nil {
		t.Fatal(err)
	}
	if f.e, err = NewEditorWithStyle(doc, style, false); err != nil {
		t.Fatal(err)
	}
	if err := f.e.SetRecentProjectsFile(filepath.Join(f.directory, "recent.json")); err != nil {
		t.Fatal(err)
	}
	f.e.SetPath(f.view)
	f.e.LoadViewManifest(f.directory)
	f.e.FollowFiles = true
	layoutEditor(t, f.e, fluidui.Rect{W: 1440, H: 900})
	f.settle()
	f.e.Status = "ready"
	return f
}

func (f *followed) canvasText(id string) string {
	f.t.Helper()
	w, ok := f.e.UI.Lookup(viewdoc.WidgetID(id))
	if !ok {
		f.t.Fatalf("no %s on the canvas; status %q", id, f.e.Status)
	}
	return w.Text
}

// edit leaves the document with unsaved work.
func (f *followed) edit() {
	f.t.Helper()
	err := f.e.Document.Update("title", "Edit", func(n *viewdoc.Node) { n.Props["text"] = "Mine" })
	if err != nil {
		f.t.Fatal(err)
	}
	f.e.Tick()
}

func theirView(text string) string { return strings.Replace(followedView, "Before", text, 1) }

func TestNothingChangedLeavesTheEditorAlone(t *testing.T) {
	f := followProject(t)
	doc := f.e.Document
	f.write("stats"+viewdoc.ViewFileSuffix, followedView)                 // touched
	f.write("components/stat-tile"+viewdoc.ComponentExtension, statTile)  // touched
	f.write("themes/brand"+skins.ThemeExtension, followedTheme)           // touched
	f.write(viewdoc.ViewManifestFile, f.read(viewdoc.ViewManifestFile))   // touched
	f.write("stats"+viewdoc.ViewFileSuffix, compactJSON(t, followedView)) // reformatted
	f.settle()
	if f.e.Document != doc || f.e.Status != "ready" || f.e.files.problem != "" {
		t.Fatalf("reloaded: same document %v, status %q, problem %q", f.e.Document == doc, f.e.Status, f.e.files.problem)
	}
}

func compactJSON(t *testing.T, source string) string {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(source), &value); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPollingIsLimitedAndWaitsForFilesToSettle(t *testing.T) {
	f := followProject(t)
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("First"))
	f.now = f.now.Add(2 * followInterval)
	f.e.followFiles(f.now)
	f.e.followFiles(f.now.Add(followSettle / 2))
	f.e.Tick()
	if f.e.Document.Node("title").Props["text"] != "Before" {
		t.Fatal("acted before the settle time")
	}
	f.e.followFiles(f.now.Add(followSettle))
	if f.e.Document.Node("title").Props["text"] != "First" {
		t.Fatal("did not act once the file settled")
	}
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Second"))
	f.e.followFiles(f.now.Add(followSettle + followInterval/2))
	if f.e.files.seen == fileStamps(f.view) {
		t.Fatal("looked at the files inside the poll interval")
	}
}

func TestStillChangingFilesWait(t *testing.T) {
	f := followProject(t)
	for i := range 3 {
		// Each write a different size: Windows can give writes this close together the
		// same modification time, and a file is known by its time and size.
		f.write("stats"+viewdoc.ViewFileSuffix, theirView("Step"+strings.Repeat(".", i+1)))
		f.now = f.now.Add(2 * followInterval)
		f.e.followFiles(f.now)
		if f.e.Document.Node("title").Props["text"] != "Before" {
			t.Fatal("read a file that was still changing")
		}
	}
	f.settle()
	if f.e.Document.Node("title").Props["text"] != "Step..." {
		t.Fatal("did not read the final state")
	}
}

func TestComponentChangesReachLibraryAndCanvas(t *testing.T) {
	f := followProject(t)
	f.write("components/score-chip"+viewdoc.ComponentExtension, `{"version":1,"label":"Score chip","root":{"id":"b","type":"text","props":{"text":"New"}}}`)
	f.settle()
	if _, ok := f.e.UI.Lookup("palette:score-chip"); !ok {
		t.Fatal("a new component is not offered")
	}
	if !strings.Contains(f.e.Status, "components") {
		t.Fatalf("status %q", f.e.Status)
	}
	f.write("components/stat-tile"+viewdoc.ComponentExtension, strings.Replace(statTile, `"{value}"`, `"Value: {value}"`, 1))
	f.settle()
	if got := f.canvasText("total/value"); got != "Value: 42" {
		t.Fatalf("canvas shows %q", got)
	}
	f.e.Document.Select("total", false)
	f.e.inspectorDirty = true
	f.e.Tick()
	if err := os.Remove(filepath.Join(f.directory, "components/stat-tile"+viewdoc.ComponentExtension)); err != nil {
		t.Fatal(err)
	}
	f.settle()
	if _, ok := f.e.UI.Lookup("palette:stat-tile"); ok {
		t.Fatal("a deleted component is still offered")
	}
	if len(f.e.Issues) == 0 || !strings.Contains(f.e.Issues[0].Message, "Unknown component") {
		t.Fatalf("a node of a deleted component reports %+v", f.e.Issues)
	}
	// The view keeps working around the missing component.
	f.edit()
	if f.e.Document.Node("total") == nil {
		t.Fatal("the view was damaged")
	}
}

func TestComponentChangesFollowWithUnsavedEdits(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("components/score-chip"+viewdoc.ComponentExtension, `{"version":1,"root":{"id":"b","type":"text"}}`)
	f.settle()
	if _, ok := f.e.UI.Lookup("palette:score-chip"); !ok {
		t.Fatal("component not offered while the document has edits")
	}
	if f.e.Document.Node("title").Props["text"] != "Mine" {
		t.Fatal("the edit was lost")
	}
}

func TestThemeFileChangesRecolourTheEditor(t *testing.T) {
	f := followProject(t)
	chrome, before := f.e.Theme, f.e.UI.Skin().Metrics()
	f.write("themes/brand"+skins.ThemeExtension, `{"extends":"borealis","tokens":{"primary":"#445566"},"metrics":{"buttonHeight":31}}`)
	f.settle()
	if got := f.e.designTheme().Primary; got.R != 0x44 || got.G != 0x55 || got.B != 0x66 {
		t.Fatalf("primary = %v", got)
	}
	if f.e.Theme != chrome || f.e.UI.Skin().Metrics() != before {
		t.Fatal("Constructor's own look followed the project's theme file")
	}
	if w, _ := f.e.UI.Lookup(viewdoc.WidgetID("total/open")); w.Flex.Height.Value != 31 {
		t.Fatalf("canvas button height = %v", w.Flex.Height.Value)
	}
	if !strings.Contains(f.e.Status, "theme") {
		t.Fatalf("status %q", f.e.Status)
	}
}

func TestThemeReloadKeepsTheAppearanceOnScreen(t *testing.T) {
	f := followProject(t)
	f.e.chooseTheme("dark") // the user prefers dark while editing
	f.write("themes/brand"+skins.ThemeExtension, `{"extends":"borealis","tokens":{"primary":"#445566"}}`)
	f.settle()
	if !f.e.Theme.Dark {
		t.Fatal("a theme file change undid the user's appearance")
	}
}

// A window following the desktop goes wherever the desktop goes. Light or Dark holds
// whatever the desktop does, and System follows it again.
func TestChromeFollowsTheDesktopUntilTheToolbarSaysOtherwise(t *testing.T) {
	f := followProject(t)
	e := f.e
	e.SetSystemAppearance(true)
	f.settle()
	if !e.Theme.Dark || !e.Dark() || e.appearanceChoice() != "system" {
		t.Fatalf("dark desktop: chrome dark %v, choice %q", e.Theme.Dark, e.appearanceChoice())
	}
	e.chooseTheme("light")
	if e.Theme.Dark {
		t.Fatal("Light did not override a dark desktop")
	}
	e.SetSystemAppearance(false)
	e.SetSystemAppearance(true)
	if e.Theme.Dark {
		t.Fatal("the desktop took back what the toolbar chose")
	}
	e.chooseTheme("dark") // the same as the desktop, and still a choice
	e.SetSystemAppearance(false)
	if !e.Theme.Dark || e.ChosenAppearance() != "dark" {
		t.Fatal("Dark gave way to the desktop because they had matched")
	}
	e.chooseTheme("system")
	if e.Theme.Dark || e.ChosenAppearance() != "" {
		t.Fatal("System did not show what the desktop is")
	}
	e.SetSystemAppearance(true)
	if !e.Theme.Dark {
		t.Fatal("System did not follow the desktop")
	}
}

// The canvas shows what the view will draw: a fixed appearance, or for a view that
// follows the desktop, what the desktop is doing here.
func TestCanvasKeepsTheAppearanceTheFileFixes(t *testing.T) {
	f := followProject(t)
	f.e.SetSystemAppearance(true)
	if f.e.designTheme().Dark {
		t.Fatal("a view fixed as light went dark with the desktop")
	}
	f.write("stats"+viewdoc.ViewFileSuffix, strings.Replace(followedView, `"mode": "light"`, `"mode": "system"`, 1))
	f.settle()
	if !f.e.designTheme().Dark {
		t.Fatal("a view following the desktop stayed light")
	}
	f.e.SetSystemAppearance(false)
	if f.e.designTheme().Dark {
		t.Fatal("a view following the desktop stayed dark")
	}
}

// The toolbar is someone asking to look at the other appearance, which is a fair thing
// to ask of a view that fixes one.
func TestToolbarShowsTheCanvasInTheOtherAppearance(t *testing.T) {
	f := followProject(t)
	f.e.chooseTheme("dark")
	if !f.e.designTheme().Dark {
		t.Fatal("the canvas stayed light")
	}
	if got := f.e.ChosenAppearance(); got != "dark" {
		t.Fatalf("chosen %q", got)
	}
	f.e.chooseTheme("system")
	if f.e.designTheme().Dark || f.e.ChosenAppearance() != "" {
		t.Fatalf("canvas dark %v, chosen %q", f.e.designTheme().Dark, f.e.ChosenAppearance())
	}
}

func TestViewFileChoosesAnotherFamilyAndMode(t *testing.T) {
	f := followProject(t)
	f.e.UI.UseSkinMotion()
	f.write("stats"+viewdoc.ViewFileSuffix, strings.Replace(followedView, `{"family": "brand", "mode": "light"}`, `{"family": "australis", "mode": "dark"}`, 1))
	f.settle()
	want, _ := skins.Lookup(skins.Australis)
	if f.e.style.Skin != want.Skin || f.e.designTheme() != want.Dark || f.e.Theme.Dark {
		t.Fatalf("skin %T, chrome dark %v", f.e.style.Skin, f.e.Theme.Dark)
	}
	if !strings.Contains(f.e.Status, "theme") || f.e.toolbarDirty {
		t.Fatalf("status %q, toolbar dirty %v", f.e.Status, f.e.toolbarDirty)
	}
}

func TestOnlyTheDesktopMorphsTheChrome(t *testing.T) {
	f := followProject(t)
	var target fluidui.Theme
	f.e.MorphTheme = func(theme fluidui.Theme) error { target = theme; return nil }
	f.write("themes/brand"+skins.ThemeExtension, `{"extends":"borealis","tokens":{"primary":"#445566"}}`)
	f.settle()
	if target != (fluidui.Theme{}) {
		t.Fatalf("a new look morphed the chrome to %v", target.Primary)
	}
	f.write("stats"+viewdoc.ViewFileSuffix, strings.Replace(followedView, `"mode": "light"`, `"mode": "dark"`, 1))
	f.settle()
	if target != (fluidui.Theme{}) {
		t.Fatal("the file's appearance reached the chrome, which is the desktop's")
	}
	f.e.SetSystemAppearance(true)
	if !target.Dark {
		t.Fatal("the desktop did not reach the chrome")
	}
	f.e.ShowTheme(target)
	if f.e.Theme != target {
		t.Fatal("the morph's end was not shown")
	}
}

func TestReloadKeepsFocusInTheInspector(t *testing.T) {
	f := followProject(t)
	f.e.Document.Select("title", false)
	f.e.inspectorDirty = true
	f.e.Tick()
	if !f.e.UI.FocusWidget("property:$name") {
		t.Fatal("could not focus the field")
	}
	f.write("components/score-chip"+viewdoc.ComponentExtension, `{"version":1,"root":{"id":"b","type":"text"}}`)
	f.settle()
	if got := f.e.UI.Focused(); got != "property:$name" {
		t.Fatalf("focus moved to %q", got)
	}
}

func TestManifestChangesReachBindings(t *testing.T) {
	f := followProject(t)
	f.e.Document.Select("title", false)
	f.e.inspectorDirty = true
	f.e.Tick()
	f.write(viewdoc.ViewManifestFile, `{"version":1,"properties":[{"name":"model.heading","type":"string"}]}`)
	f.settle()
	if _, ok := f.e.manifest.property("model.heading"); !ok {
		t.Fatal("manifest not reloaded")
	}
	if !strings.Contains(f.e.Status, "bindings") {
		t.Fatalf("status %q", f.e.Status)
	}
	if err := os.Remove(filepath.Join(f.directory, viewdoc.ViewManifestFile)); err != nil {
		t.Fatal(err)
	}
	f.settle()
	if f.e.manifest != nil {
		t.Fatal("a removed manifest is still used")
	}
}

func TestCleanDocumentReloadsAndKeepsSelection(t *testing.T) {
	f := followProject(t)
	f.e.Document.WindowID = "second"
	f.e.Document.Select("note", false)
	f.e.Tick()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("After"))
	f.settle()
	if f.e.Document.Node("title").Props["text"] != "After" {
		t.Fatal("document not reloaded")
	}
	if f.e.Document.Selected != "note" || f.e.Document.WindowID != "second" {
		t.Fatalf("selection %q in %q", f.e.Document.Selected, f.e.Document.WindowID)
	}
	if f.e.Document.Dirty() || !strings.Contains(f.e.Status, "stats.view.json") {
		t.Fatalf("dirty %v, status %q", f.e.Document.Dirty(), f.e.Status)
	}
	if f.e.widgets["editor:window"].Choice != "second" {
		t.Fatal("window picker lost the window")
	}
}

func TestReloadKeepsAMultipleSelectionAndDropsWhatIsGone(t *testing.T) {
	f := followProject(t)
	f.e.Document.Select("title", false)
	f.e.Document.Select("total", true)
	f.write("stats"+viewdoc.ViewFileSuffix, strings.Replace(followedView, `"id": "title"`, `"id": "renamed"`, 1))
	f.settle()
	if ids := f.e.Document.SelectedIDs(); len(ids) != 1 || ids[0] != "total" || f.e.Document.Selected != "total" {
		t.Fatalf("selection %v, primary %q", ids, f.e.Document.Selected)
	}
	f.e.Document.Select("renamed", false)
	f.write("stats"+viewdoc.ViewFileSuffix, followedView)
	f.settle()
	if f.e.Document.Selected != "content" {
		t.Fatalf("a lost selection became %q, want the root", f.e.Document.Selected)
	}
}

func TestReloadAcceptsARenamedRootThatKeepsInnerIDs(t *testing.T) {
	f := followProject(t)
	f.write("stats"+viewdoc.ViewFileSuffix, strings.Replace(followedView, `"id": "content"`, `"id": "page"`, 1))
	f.settle()
	if strings.Contains(f.e.Status, "duplicate") {
		t.Fatal(f.e.Status)
	}
	if _, ok := f.e.UI.Lookup(viewdoc.WidgetID("page")); !ok {
		t.Fatalf("new root missing; status %q", f.e.Status)
	}
	if _, ok := f.e.UI.Lookup(viewdoc.WidgetID("content")); ok {
		t.Fatal("old root remains")
	}
	if _, ok := f.e.UI.Lookup("design-hit:title"); !ok {
		t.Fatal("hit regions were not rebuilt")
	}
}

func TestReloadRemovedWindowFallsBack(t *testing.T) {
	f := followProject(t)
	f.e.Document.WindowID = "second"
	f.e.Document.Select("note", false)
	var view map[string]any
	if err := json.Unmarshal([]byte(followedView), &view); err != nil {
		t.Fatal(err)
	}
	view["windows"] = view["windows"].([]any)[:1]
	data, _ := json.Marshal(view)
	f.write("stats"+viewdoc.ViewFileSuffix, string(data))
	f.settle()
	if f.e.Document.WindowID != "main" || f.e.Document.Selected != "content" {
		t.Fatalf("window %q, selection %q", f.e.Document.WindowID, f.e.Document.Selected)
	}
	if got := len(f.e.widgets["editor:window"].Options); got != 1 {
		t.Fatalf("window picker has %d windows", got)
	}
}

func TestUnsavedEditsAreNotTouched(t *testing.T) {
	f := followProject(t)
	f.edit()
	doc := f.e.Document
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	if f.e.Document != doc || doc.Node("title").Props["text"] != "Mine" || !doc.CanUndo() {
		t.Fatal("the document was touched")
	}
	if !strings.Contains(f.e.files.problem, "changed on disk") || !strings.Contains(f.e.files.problem, "unsaved edits") {
		t.Fatalf("no clear status: %q", f.e.files.problem)
	}
	// The explanation outlives ordinary status messages.
	f.e.report(nil)
	if !strings.Contains(f.e.files.problem, "changed on disk") {
		t.Fatal("the conflict was forgotten")
	}
}

func TestSaveAsksInsteadOfOverwriting(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	f.e.saveAll()
	if !f.e.widgets["editor:disk-dialog"].Open {
		t.Fatal("Save did not ask")
	}
	if !strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") {
		t.Fatal("Save overwrote the file")
	}
	f.e.resolveFileChange("cancel")
	if f.e.widgets["editor:disk-dialog"].Open || !f.e.Document.Dirty() || !f.e.files.conflict {
		t.Fatal("Cancel should leave everything as it was")
	}
	f.e.saveAll()
	f.e.resolveFileChange("replace")
	if got := f.read("stats" + viewdoc.ViewFileSuffix); !strings.Contains(got, "Mine") || strings.Contains(got, "Theirs") {
		t.Fatalf("Replace wrote %s", got)
	}
	if f.e.Document.Dirty() || f.e.files.conflict || f.e.files.problem != "" {
		t.Fatalf("after Replace: dirty %v, conflict %v, problem %q", f.e.Document.Dirty(), f.e.files.conflict, f.e.files.problem)
	}
}

func TestSaveLoadsTheFileWhenAsked(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	f.e.saveAll()
	f.e.resolveFileChange("load")
	if f.e.Document.Node("title").Props["text"] != "Theirs" || f.e.Document.Dirty() || f.e.files.problem != "" {
		t.Fatalf("after Load: %v, dirty %v, problem %q", f.e.Document.Node("title").Props["text"], f.e.Document.Dirty(), f.e.files.problem)
	}
}

func TestSaveSeesAChangeThePollHasNot(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.e.saveAll() // no poll has run since the write
	if !f.e.widgets["editor:disk-dialog"].Open || !strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") {
		t.Fatal("Save replaced a change it had not been told of")
	}
}

func TestEverySaveRouteRefuses(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.e.pendingOpenPath = filepath.Join(f.directory, "other"+viewdoc.ViewFileSuffix)
	f.write("other"+viewdoc.ViewFileSuffix, followedView)
	f.e.resolvePendingOpen("save")
	if !f.e.widgets["editor:disk-dialog"].Open || f.e.pendingOpenPath != "" {
		t.Fatal("Save from the Unsaved changes dialog did not open the conflict dialog")
	}
	_ = f.e.UI.CloseOverlay("editor:disk-dialog")
	if err := f.e.RequestSaveAs(f.view); err == nil {
		t.Fatal("Save As onto the open file did not refuse")
	}
	if !strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") || f.e.Path != f.view {
		t.Fatalf("a save route overwrote the file; open %s", f.e.Path)
	}
}

func TestSaveAsOntoTheOpenFileOpensTheConflictDialog(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.e.showProjectDialog()
	f.e.saveAsFromDialog()
	if !f.e.widgets["editor:disk-dialog"].Open || f.e.widgets["editor:project-dialog"].Open {
		t.Fatal("Save As onto the changed file did not swap the project dialog for the conflict dialog")
	}
	if !strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") {
		t.Fatal("Save As replaced the file before asking")
	}
}

func TestCloseCleanDocumentAtOnce(t *testing.T) {
	f := followProject(t)
	f.e.RequestClose()
	if !f.e.Closing() || f.e.widgets["editor:dirty-dialog"].Open {
		t.Fatal("a clean document did not close at once")
	}
}

func TestCloseAsksAboutUnsavedChanges(t *testing.T) {
	for _, tc := range []struct {
		name, button string
		closes       bool
		saved        bool
	}{
		{"save", "editor:dirty-save", true, true},
		{"discard", "editor:dirty-discard", true, false},
		{"cancel", "editor:dirty-cancel", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := followProject(t)
			f.edit()
			f.e.RequestClose()
			dialog := f.e.widgets["editor:dirty-dialog"]
			if f.e.Closing() || !dialog.Open || !strings.Contains(dialog.Content, "closing") {
				t.Fatalf("closing %v, open %v, asks %q", f.e.Closing(), dialog.Open, dialog.Content)
			}
			f.e.Tick()
			editorClick(t, f.e, tc.button)
			if f.e.Closing() != tc.closes || dialog.Open {
				t.Fatalf("closing %v, dialog open %v", f.e.Closing(), dialog.Open)
			}
			if saved := f.read("stats"+viewdoc.ViewFileSuffix) != followedView; saved != tc.saved {
				t.Fatalf("saved = %v", saved)
			}
			if f.e.Document.Dirty() == tc.saved {
				t.Fatalf("dirty %v after %s", f.e.Document.Dirty(), tc.name)
			}
		})
	}
}

func TestCloseSaveConflictKeepsBothSidesAndTheWindow(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.e.RequestClose()
	f.e.Tick()
	editorClick(t, f.e, "editor:dirty-save")
	if f.e.Closing() || f.e.pendingClose {
		t.Fatal("a save that hit a conflict went on to close")
	}
	if !f.e.widgets["editor:disk-dialog"].Open || f.e.widgets["editor:dirty-dialog"].Open {
		t.Fatal("the conflict dialog did not replace the Unsaved changes dialog")
	}
	if !f.e.Document.Dirty() || !strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") {
		t.Fatal("one side of the conflict was lost")
	}
	f.e.resolveFileChange("replace")
	if f.e.Closing() {
		t.Fatal("settling the conflict closed the window")
	}
	if strings.Contains(f.read("stats"+viewdoc.ViewFileSuffix), "Theirs") || f.e.Document.Dirty() {
		t.Fatal("Replace file did not save")
	}
}

func TestSwitchingAfterAskingToCloseDoesNotClose(t *testing.T) {
	f := followProject(t)
	f.write("other"+viewdoc.ViewFileSuffix, followedView)
	f.edit()
	f.e.RequestClose()
	f.e.resolvePendingOpen("cancel")
	if err := f.e.OpenProject(filepath.Join(f.directory, "other"+viewdoc.ViewFileSuffix)); err != nil {
		t.Fatal(err)
	}
	if f.e.pendingClose {
		t.Fatal("an old close survives a project switch")
	}
	f.e.resolvePendingOpen("discard")
	if f.e.Closing() || filepath.Base(f.e.Path) != "other"+viewdoc.ViewFileSuffix {
		t.Fatalf("closing %v, open %s", f.e.Closing(), f.e.Path)
	}
}

func TestDeletedFileIsNamed(t *testing.T) {
	f := followProject(t)
	if err := os.Remove(f.view); err != nil {
		t.Fatal(err)
	}
	f.settle()
	if !strings.Contains(f.e.statusLine(), "deleted") {
		t.Fatalf("status %q does not say the file went", f.e.statusLine())
	}
	f.e.saveAll()
	f.settle()
	if strings.Contains(f.e.statusLine(), "deleted") {
		t.Fatalf("status %q still says so after Save wrote it again", f.e.statusLine())
	}
}

func TestNewProjectIsNotCalledDeleted(t *testing.T) {
	e := editorFixture(t)
	e.SetPath(filepath.Join(t.TempDir(), "constructor.json"))
	e.reloadFiles()
	if e.files.problem != "" {
		t.Fatalf("a project not saved yet reports %q", e.files.problem)
	}
}

func TestUndoingToCleanLetsTheFileIn(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	f.e.Document.Undo()
	f.e.Tick()
	f.settle()
	if f.e.Document.Node("title").Props["text"] != "Theirs" || f.e.files.problem != "" {
		t.Fatalf("title %v, problem %q", f.e.Document.Node("title").Props["text"], f.e.files.problem)
	}
}

func TestFileRevertedToWhatWasLoadedEndsTheConflict(t *testing.T) {
	f := followProject(t)
	f.edit()
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	f.write("stats"+viewdoc.ViewFileSuffix, followedView)
	f.settle()
	if f.e.files.conflict || f.e.files.problem != "" {
		t.Fatalf("conflict %v, problem %q", f.e.files.conflict, f.e.files.problem)
	}
	f.e.saveAll()
	if f.e.widgets["editor:disk-dialog"].Open {
		t.Fatal("Save still asks")
	}
}

func TestOwnSaveIsNotReloaded(t *testing.T) {
	f := followProject(t)
	f.edit()
	doc := f.e.Document
	f.e.saveAll()
	if !strings.HasPrefix(f.e.Status, "Saved") {
		t.Fatal(f.e.Status)
	}
	status := f.e.Status
	f.settle()
	if f.e.Document != doc || !doc.CanUndo() || f.e.Status != status || f.e.files.conflict {
		t.Fatalf("reloaded its own save: same %v, undo %v, status %q", f.e.Document == doc, doc.CanUndo(), f.e.Status)
	}
	f.edit()
	f.e.saveAll()
	if f.e.widgets["editor:disk-dialog"].Open {
		t.Fatal("a second Save was taken for someone else's change")
	}
}

func TestDraggingDefersReload(t *testing.T) {
	f := followProject(t)
	source := editorBounds(t, f.e, "palette:stat-tile")
	x, y := source.X+source.W/2, source.Y+source.H/2
	f.e.UI.PointerDown(x, y)
	f.e.UI.PointerMove(x+10, y)
	f.e.UI.PointerMove(x+40, y)
	f.write("stats"+viewdoc.ViewFileSuffix, theirView("Theirs"))
	f.settle()
	if _, dragging := f.e.UI.DragState(); !dragging {
		t.Fatal("the drag did not survive")
	}
	if f.e.Document.Node("title").Props["text"] != "Before" {
		t.Fatal("reloaded under a drag")
	}
	f.e.UI.PointerUp(x+40, y)
	f.settle()
	if f.e.Document.Node("title").Props["text"] != "Theirs" {
		t.Fatal("the reload was lost")
	}
}

func TestOpeningAProjectUsesItsOwnFiles(t *testing.T) {
	f := followProject(t)
	other := t.TempDir()
	path := filepath.Join(other, "plain"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(path, []byte(strings.Replace(followedView, `"family": "brand"`, `"family": "australis"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.e.OpenProject(path); err != nil {
		t.Fatal(err)
	}
	f.e.Tick()
	if _, ok := f.e.UI.Lookup("palette:section:project"); ok {
		t.Fatal("the last project's components are still offered")
	}
	want, _ := skins.Lookup(skins.Australis)
	if f.e.style.Skin != want.Skin {
		t.Fatalf("skin %T", f.e.style.Skin)
	}
	if strings.Contains(f.e.Status, "Reloaded") {
		t.Fatalf("opening a project reported a reload: %q", f.e.Status)
	}
}

func TestBrokenFilesLeaveTheEditorWorking(t *testing.T) {
	skipSlow(t)
	viewCases := map[string]string{
		"empty":         ``,
		"truncated":     followedView[:40],
		"not an object": `[1, 2]`,
		"wrong version": `{"version": 9, "name": "x", "windows": []}`,
		"null window":   `{"version": 1, "windows": [null]}`,
		"null root":     `{"version": 1, "windows": [{"id": "m", "width": 10, "height": 10, "root": null}]}`,
		"null child":    `{"version": 1, "windows": [{"id": "m", "width": 10, "height": 10, "root": {"id": "p", "type": "page", "children": [null]}}]}`,
		"no size":       `{"version": 1, "windows": [{"id": "m", "root": {"id": "p", "type": "page"}}]}`,
		"duplicate IDs": `{"version": 1, "windows": [{"id": "m", "width": 10, "height": 10, "root": {"id": "p", "type": "page", "children": [{"id": "p", "type": "text"}]}}]}`,
	}
	for name, source := range viewCases {
		t.Run("view "+name, func(t *testing.T) {
			f := followProject(t)
			doc := f.e.Document
			f.write("stats"+viewdoc.ViewFileSuffix, source)
			f.settle()
			if f.e.Document != doc || !strings.Contains(f.e.files.problem, "not reloaded") {
				t.Fatalf("same document %v, problem %q", f.e.Document == doc, f.e.files.problem)
			}
			f.edit() // still editable
			// Fixing the file clears the problem, and Save protects it meanwhile.
			f.e.saveAll()
			if !f.e.widgets["editor:disk-dialog"].Open {
				t.Fatal("Save replaced a file it could not read")
			}
			f.e.resolveFileChange("cancel")
			f.write("stats"+viewdoc.ViewFileSuffix, followedView)
			f.settle()
			if f.e.files.problem != "" {
				t.Fatalf("problem %q outlived the fix", f.e.files.problem)
			}
		})
	}
	componentCases := map[string]string{
		"empty":     ``,
		"truncated": statTile[:30],
		"version":   `{"version": 9, "root": {"id": "r", "type": "card"}}`,
		"null root": `{"version": 1, "root": null}`,
		"nil child": `{"version": 1, "root": {"id": "r", "type": "card", "children": [null]}}`,
		"bad ref":   `{"version": 1, "root": {"id": "r", "type": "text", "props": {"text": "{nope}"}}}`,
	}
	for name, source := range componentCases {
		t.Run("component "+name, func(t *testing.T) {
			f := followProject(t)
			f.write("components/stat-tile"+viewdoc.ComponentExtension, source)
			f.settle()
			if !strings.Contains(f.e.files.problem, viewdoc.ComponentExtension) {
				t.Fatalf("problem %q", f.e.files.problem)
			}
			if got := f.canvasText("total/value"); got != "42" {
				t.Fatalf("the last good component was lost: %q", got)
			}
			if _, ok := f.e.UI.Lookup("palette:stat-tile"); !ok {
				t.Fatal("the last good component is no longer offered")
			}
			f.write("components/stat-tile"+viewdoc.ComponentExtension, statTile)
			f.settle()
			if f.e.files.problem != "" {
				t.Fatalf("problem %q outlived the fix", f.e.files.problem)
			}
		})
	}
	// These parse, but the view cannot be drawn with them.
	renderCases := []struct{ name, source, problem string }{
		{"contains itself", `{"version": 1, "props": [{"name": "value"}], "root": {"id": "r", "type": "card", "children": [{"id": "again", "type": "stat-tile"}]}}`, "contains itself"},
		{"loses a prop", `{"version": 1, "props": [{"name": "other"}], "root": {"id": "r", "type": "card"}}`, "no property"},
		{"odd props", `{"version": 1, "props": [{"name": "value", "type": 7}], "root": {"id": "r", "type": "card"}}`, ""},
		{"wild values", `{"version": 1, "props": [{"name": "value"}], "root": {"id": "r", "type": "grid", "props": {"columns": "x", "gap": [], "text": {}}, "style": {"width": "{value}"}}}`, ""},
	}
	for _, c := range renderCases {
		t.Run("component "+c.name, func(t *testing.T) {
			f := followProject(t)
			f.write("components/stat-tile"+viewdoc.ComponentExtension, c.source)
			f.settle()
			if c.problem != "" && !strings.Contains(f.e.statusProblem(), c.problem) {
				t.Fatalf("status line %q", f.e.statusLine())
			}
			f.e.report(nil)
			if c.problem != "" && !strings.Contains(f.e.statusLine(), c.problem) {
				t.Fatalf("an ordinary status hid the problem: %q", f.e.statusLine())
			}
			f.edit()
			f.write("components/stat-tile"+viewdoc.ComponentExtension, statTile)
			f.settle()
			if got := f.canvasText("total/value"); got != "42" {
				t.Fatalf("the canvas did not recover: %q, status %q", got, f.e.Status)
			}
			if f.e.statusProblem() != "" {
				t.Fatalf("problem %q outlived the fix", f.e.statusProblem())
			}
		})
	}
	for name, source := range map[string]string{"empty": ``, "truncated": followedTheme[:20], "bad colour": `{"extends": "borealis", "tokens": {"primary": "nope"}}`, "unknown base": `{"extends": "nope"}`, "unknown token": `{"tokens": {"nope": "#000"}}`} {
		t.Run("theme "+name, func(t *testing.T) {
			f := followProject(t)
			theme := f.e.Theme
			f.write("themes/brand"+skins.ThemeExtension, source)
			f.settle()
			if f.e.Theme != theme || !strings.Contains(f.e.files.problem, skins.ThemeExtension) {
				t.Fatalf("theme kept %v, problem %q", f.e.Theme == theme, f.e.files.problem)
			}
			f.write("themes/brand"+skins.ThemeExtension, followedTheme)
			f.settle()
			if f.e.files.problem != "" {
				t.Fatalf("problem %q outlived the fix", f.e.files.problem)
			}
		})
	}
	t.Run("theme removed", func(t *testing.T) {
		f := followProject(t)
		if err := os.Remove(filepath.Join(f.directory, "themes/brand"+skins.ThemeExtension)); err != nil {
			t.Fatal(err)
		}
		f.settle()
		if !strings.Contains(f.e.files.problem, "brand") {
			t.Fatalf("problem %q", f.e.files.problem)
		}
	})
	t.Run("manifest", func(t *testing.T) {
		f := followProject(t)
		f.write(viewdoc.ViewManifestFile, `{"version":`)
		f.settle()
		if !strings.Contains(f.e.files.problem, viewdoc.ViewManifestFile) || f.e.manifestErr == nil {
			t.Fatalf("problem %q", f.e.files.problem)
		}
		f.e.Document.Select("title", false)
		f.e.inspectorDirty = true
		f.e.Tick()
		if _, ok := f.e.UI.Lookup("inspector:bindings:manifest"); !ok {
			t.Fatal("the Inspector does not explain the broken manifest")
		}
	})
	t.Run("a good file still loads beside a broken one", func(t *testing.T) {
		f := followProject(t)
		f.write("components/stat-tile"+viewdoc.ComponentExtension, `{`)
		f.write("stats"+viewdoc.ViewFileSuffix, theirView("After"))
		f.settle()
		if f.e.Document.Node("title").Props["text"] != "After" {
			t.Fatal("a broken component stopped the view reloading")
		}
	})
}

func TestDeletedViewIsLeftForSaveToWrite(t *testing.T) {
	f := followProject(t)
	doc := f.e.Document
	if err := os.Remove(f.view); err != nil {
		t.Fatal(err)
	}
	f.settle()
	if f.e.Document != doc {
		t.Fatal("a deleted file replaced the document")
	}
	f.e.saveAll()
	if f.e.widgets["editor:disk-dialog"].Open {
		t.Fatal("there is nothing to overwrite")
	}
	if _, err := os.Stat(f.view); err != nil {
		t.Fatal(err)
	}
}

func TestStatusBarShowsTheProblem(t *testing.T) {
	f := followProject(t)
	f.write("components/stat-tile"+viewdoc.ComponentExtension, `{`)
	f.settle()
	if f.e.files.problem == "" {
		t.Fatal("no problem recorded")
	}
	// Ordinary actions overwrite Status, which is why the problem lives apart.
	f.e.report(nil)
	if line := f.e.statusLine(); !strings.Contains(line, viewdoc.ComponentExtension) || !strings.Contains(line, "Updated") {
		t.Fatalf("status line %q", line)
	}
}

// Unsaved work outlives deleting a component nothing uses and bringing it back. The
// delete never touched the view, so the view is still as unsaved as it was.
func TestUndoingADeleteKeepsUnsavedWork(t *testing.T) {
	f := followProject(t)
	component := filepath.Join(f.directory, viewdoc.ComponentsDir, "spare"+viewdoc.ComponentExtension)
	f.write("components/spare"+viewdoc.ComponentExtension, statTile)
	f.settle()
	root := f.e.Document.CurrentWindow().Root.ID
	id, err := f.e.Document.Add(root, -1, "divider")
	if err != nil {
		t.Fatal(err)
	}
	f.e.Tick()
	if err := f.e.deleteComponent("spare", true); err != nil {
		t.Fatal(err)
	}
	f.settle()
	if _, err := os.Stat(component); !os.IsNotExist(err) {
		t.Fatalf("the component is still there: %v", err)
	}
	if f.e.Document.Node(id) == nil {
		t.Fatal("the delete lost the unsaved control")
	}
	doc := f.e.Document

	check := func(step string, undo, redo bool) {
		t.Helper()
		f.e.Tick()
		f.settle()
		if f.e.Document != doc {
			t.Fatalf("%s reloaded the document: status %q", step, f.e.Status)
		}
		if f.e.Document.Node(id) == nil {
			t.Fatalf("%s lost the unsaved control", step)
		}
		if !f.e.Document.Dirty() {
			t.Fatalf("%s called unsaved work saved", step)
		}
		if f.e.Document.CanUndo() != undo || f.e.Document.CanRedo() != redo {
			t.Fatalf("%s left undo %v, redo %v", step, f.e.Document.CanUndo(), f.e.Document.CanRedo())
		}
		if strings.Contains(f.e.statusLine(), "changed on disk") {
			t.Fatalf("%s reported a conflict: %q", step, f.e.statusLine())
		}
	}
	if !f.e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	check("undo", true, true)
	if _, err := os.Stat(component); err != nil {
		t.Fatalf("undo did not bring the file back: %v", err)
	}
	if !f.e.Document.Redo() {
		t.Fatal("nothing to redo")
	}
	check("redo", true, false)
	if _, err := os.Stat(component); !os.IsNotExist(err) {
		t.Fatalf("redo did not delete the file again: %v", err)
	}
	f.e.Document.Undo()
	check("a second undo", true, true)
	f.e.Document.Undo()
	f.e.Tick()
	f.settle()
	if f.e.Document.Node(id) != nil {
		t.Fatal("undo stopped short of the control itself")
	}
	if f.e.Document.Dirty() {
		t.Fatal("back where the file is, and still called unsaved")
	}
}

// A view that went on being saved after a delete is not the delete's to put back, and
// what is in the document then is still unsaved.
func TestUndoingADeleteLeavesAViewSavedSinceAlone(t *testing.T) {
	f := followProject(t)
	root := f.e.Document.CurrentWindow().Root.ID
	if _, err := f.e.Document.Add(root, -1, "stat-tile"); err != nil {
		t.Fatal(err)
	}
	f.e.saveAll()
	f.settle()
	if err := f.e.deleteComponent("stat-tile", true); err != nil {
		t.Fatal(err)
	}
	f.settle()
	id, err := f.e.Document.Add(root, -1, "divider")
	if err != nil {
		t.Fatal(err)
	}
	f.e.saveAll()
	f.settle()
	doc := f.e.Document
	f.e.Document.Undo()
	f.e.Document.Undo()
	f.e.Tick()
	f.settle()
	if f.e.Document != doc {
		t.Fatalf("reloaded over the history: %q", f.e.Status)
	}
	if !f.e.Document.Dirty() {
		t.Fatal("the document does not match its file, yet is called saved")
	}
	saved, err := os.ReadFile(f.view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), id) {
		t.Fatal("the later save was overwritten")
	}
}
