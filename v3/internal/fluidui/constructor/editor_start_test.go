package constructor

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const startView = `{"version": 1, "requires": ["wails.native-views/1"], "name": "%NAME%", "theme": {"family": "borealis", "mode": "light"},
 "windows": [{"id": "main", "name": "Main", "title": "%NAME%", "width": 400, "height": 300,
  "root": {"id": "content", "type": "page", "children": [{"id": "title", "type": "heading", "props": {"text": "%NAME%"}}]}}]}`

func writeStartFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

type startFixture struct {
	e       *Editor
	cache   string
	opened  []string
	created []ProjectRequest
	pointed []string
	retried []ProjectRequest
}

func startEditor(t *testing.T) *startFixture {
	t.Helper()
	base := t.TempDir()
	f := &startFixture{cache: filepath.Join(base, "cache")}
	var templates []StartTemplate
	for _, name := range []string{"Blank", "Settings", "Sidebar", "Notes"} {
		view := writeStartFile(t, filepath.Join(f.cache, name, "views", "home.view.json"), strings.ReplaceAll(startView, "%NAME%", name))
		templates = append(templates, StartTemplate{Name: strings.ToLower(name), Title: name, Description: "About " + name, View: view, Example: name == "Notes", Layout: name == "Sidebar"})
	}
	doc, err := Load(templates[0].View)
	if err != nil {
		t.Fatal(err)
	}
	f.e, err = NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	f.e.SetPath(templates[0].View)
	f.e.FollowFiles = true
	if err := f.e.SetRecentProjectsFile(filepath.Join(base, "recent.json")); err != nil {
		t.Fatal(err)
	}
	err = f.e.ShowStart(StartScreen{Templates: templates, Toolkit: filepath.Join(base, "toolkit"), Cache: f.cache, Folder: filepath.Join(base, "work"), Stages: []string{"Copying", "Resolving"},
		OnOpen:           func(path string) { f.opened = append(f.opened, path) },
		OnCreate:         func(request ProjectRequest) { f.created = append(f.created, request) },
		OnRetry:          func(request ProjectRequest) { f.retried = append(f.retried, request) },
		OnPointAtToolkit: func(project string) { f.pointed = append(f.pointed, project) }})
	if err != nil {
		t.Fatal(err)
	}
	f.e.Tick()
	return f
}

func (f *startFixture) press(t *testing.T, id string) {
	t.Helper()
	b := f.info(t, id).Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	f.e.UI.PointerMove(x, y)
	f.e.UI.PointerDown(x, y)
	f.e.UI.PointerUp(x, y)
	f.e.Tick()
}

func (f *startFixture) typeIn(t *testing.T, id, text string) {
	t.Helper()
	f.e.widgets[id].OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: text})
	f.e.Tick()
}

func (f *startFixture) info(t *testing.T, id string) fluidui.WidgetInfo {
	t.Helper()
	for _, w := range f.e.UI.Inspect() {
		if w.ID == id {
			return w
		}
	}
	t.Fatalf("%s is not there", id)
	return fluidui.WidgetInfo{}
}

func TestStartHidesEverythingAboutADocument(t *testing.T) {
	f := startEditor(t)
	for _, id := range []string{"editor:save", "editor:undo", "editor:preview", "editor:more", "editor:window", "editor:zoom", editorWorkspace} {
		if !f.info(t, id).Hidden {
			t.Errorf("%s still shows", id)
		}
	}
	// The navbar is the editor's, with only what applies before there is a project.
	for _, id := range []string{navLogo, navWordmark, "editor:theme"} {
		if f.e.widgets[id].Hidden {
			t.Errorf("the Start screen's navbar has no %s", id)
		}
	}
	if got := f.e.statusLine(); !strings.HasPrefix(got, "Toolkit: ") {
		t.Errorf("status line = %q", got)
	}
	// The page is a column in the middle of the window, under the title bar.
	page, column := f.info(t, startPage).Bounds, f.info(t, startColumn).Bounds
	if page.Y < f.e.headerHeight || column.W != startWidth(f.e.bounds.W) || math.Abs((column.X-page.X)-(page.X+page.W-column.X-column.W)) > 1 {
		t.Errorf("column %+v on page %+v", column, page)
	}
}

func (f *startFixture) shown(id string) bool {
	_, ok := f.e.UI.Lookup(id)
	return ok
}

func TestTemplatesAreTabbed(t *testing.T) {
	f := startEditor(t)
	if !f.shown("editor:start-template:blank") || !f.shown("editor:start-template:settings") {
		t.Fatal("the starters should show")
	}
	if f.shown("editor:start-template:sidebar") || f.shown("editor:start-template:notes") {
		t.Fatal("a layout or an example sits among the starters")
	}
	for _, tab := range []struct{ tab, template string }{{"layouts", "sidebar"}, {"examples", "notes"}} {
		f.press(t, "editor:start-tab:"+tab.tab)
		if !f.shown("editor:start-template:"+tab.template) || f.shown("editor:start-template:blank") {
			t.Fatalf("%s does not show %s alone", tab.tab, tab.template)
		}
		if !f.shown("editor:start-picture:" + tab.template) {
			t.Fatalf("%s has no picture", tab.template)
		}
	}
	f.press(t, "editor:start-template:notes")
	if f.e.start.Templates[f.e.start.selected].Name != "notes" || !f.info(t, newProjectDialogID).Open {
		t.Fatalf("selected %d, dialog open %v", f.e.start.selected, f.info(t, newProjectDialogID).Open)
	}
	if got := f.e.widgets["editor:new-template"].Choice; got != "notes" {
		t.Fatalf("the dialog chose %q", got)
	}
}

func TestNewProjectStartsFromTheFirstStarter(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-tab:examples")
	f.press(t, "editor:start-new")
	if got := f.e.widgets["editor:new-template"].Choice; got != "blank" {
		t.Fatalf("the dialog chose %q", got)
	}
}

// Someone with nothing open before is welcomed; someone with projects has them first.
func TestFirstRunAndReturningPages(t *testing.T) {
	f := startEditor(t)
	if !f.shown("editor:start-welcome") || f.shown("editor:start-recent-title") {
		t.Fatal("the first run is not welcomed")
	}
	if got := f.e.UI.Focused(); got != "editor:start-new" {
		t.Fatalf("focus is on %q", got)
	}
	f.e.RecentProjects = []string{t.TempDir()}
	f.e.start.dirty = true
	f.e.Tick()
	if f.shown("editor:start-welcome") || !f.shown("editor:start-recent-title") || !f.shown("editor:start-recent:0") {
		t.Fatal("the returning page does not list the project")
	}
	recent, gallery := f.info(t, "editor:start-recent-title").Bounds, f.info(t, "editor:start-template-title").Bounds
	if gallery.X <= recent.X+recent.W/2 {
		t.Fatalf("the templates are not beside the projects: %+v, %+v", recent, gallery)
	}
}

// A window resized within a step keeps the page, which only moves its column.
func TestResizingMovesTheColumnWithoutBuildingAgain(t *testing.T) {
	f := startEditor(t)
	f.e.reportBuild(f.e.Layout(fluidui.Rect{W: 1400, H: 900}))
	f.e.Tick()
	built := f.e.start.built
	page, _ := f.e.UI.Lookup(startColumn)
	f.e.reportBuild(f.e.Layout(fluidui.Rect{W: 1500, H: 900}))
	if f.e.tickStart() || f.e.start.built != built {
		t.Fatal("the page was built again")
	}
	if again, _ := f.e.UI.Lookup(startColumn); again != page || again.Flex.Left.Value != startMargin(f.e.startPageBounds(f.e.bounds).W, 1500) {
		t.Fatal("the column did not move")
	}
	f.e.reportBuild(f.e.Layout(fluidui.Rect{W: 1000, H: 900}))
	if !f.e.tickStart() {
		t.Fatal("a narrower step kept the wide page")
	}
}

func TestLeavingStartBringsTheEditorBack(t *testing.T) {
	f := startEditor(t)
	if err := f.e.LeaveStart(); err != nil {
		t.Fatal(err)
	}
	f.e.Tick()
	for _, id := range []string{"editor:undo", "editor:preview", "editor:more", editorWorkspace} {
		if f.info(t, id).Hidden {
			t.Errorf("%s stayed hidden", id)
		}
	}
	for _, panel := range []string{"library", "inspector"} {
		if f.info(t, f.e.Workspace.ContentID(panel)).Hidden {
			t.Errorf("%s stayed hidden", panel)
		}
	}
	if f.e.Preview || f.e.Starting() {
		t.Error("still on the Start screen")
	}
	for _, w := range f.e.UI.Inspect() {
		if strings.HasPrefix(w.ID, "editor:start-") || strings.HasPrefix(w.ID, "editor:new-") || w.ID == folderDialogID {
			t.Fatalf("%s was left behind", w.ID)
		}
	}
}

func TestPreviewCopiesNeverEnterRecents(t *testing.T) {
	f := startEditor(t)
	if err := f.e.RecordCurrentProject(); err != nil {
		t.Fatal(err)
	}
	if len(f.e.RecentProjects) != 0 {
		t.Fatalf("recents = %v", f.e.RecentProjects)
	}
	if data, err := os.ReadFile(f.e.RecentProjectsFile); err == nil && strings.Contains(string(data), f.cache) {
		t.Fatalf("recent file = %s", data)
	}
	// A list written before this rule, or by another version, must not show them.
	f.e.RecentProjects = []string{f.e.Path}
	if got := f.e.startRecents(); len(got) != 0 {
		t.Fatalf("shown = %v", got)
	}
}

// A tutorial's practice project is reached through the tutorial: listed among recents,
// it would turn the page for someone new into the page for someone with work.
func TestPracticeProjectsStayOutOfRecents(t *testing.T) {
	f := startEditor(t)
	practice := filepath.Join(t.TempDir(), tutorialFolder, "first-screen")
	if err := os.MkdirAll(practice, 0o755); err != nil {
		t.Fatal(err)
	}
	mine := t.TempDir()
	f.e.RecentProjects = []string{practice, mine}
	if got := f.e.startRecents(); !slices.Equal(got, []string{mine}) {
		t.Fatalf("shown = %v", got)
	}
}

func TestRecentsHoldProjectsNotTheirViews(t *testing.T) {
	root := t.TempDir()
	writeStartFile(t, filepath.Join(root, "go.mod"), "module x\n")
	home := writeStartFile(t, filepath.Join(root, "views", "home.view.json"), strings.ReplaceAll(startView, "%NAME%", "Home"))
	about := writeStartFile(t, filepath.Join(root, "views", "about.view.json"), strings.ReplaceAll(startView, "%NAME%", "About"))
	loose := writeStartFile(t, filepath.Join(t.TempDir(), "constructor.json"), "{}")
	if got := recentEntry(home); got != root {
		t.Fatalf("entry = %q", got)
	}
	if got := recentEntry(loose); got != loose {
		t.Fatalf("a Constructor project keeps its file: %q", got)
	}
	f := startEditor(t)
	for _, path := range []string{home, about} {
		if err := f.e.rememberProject(path); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(f.e.RecentProjects, []string{root}) {
		t.Fatalf("recents = %v", f.e.RecentProjects)
	}
}

func TestMissingRecentsAreGreyedAndCanBeRemoved(t *testing.T) {
	f := startEditor(t)
	here := t.TempDir()
	gone := filepath.Join(t.TempDir(), "gone.view.json")
	f.e.RecentProjects = []string{gone, here}
	f.e.start.dirty = true
	f.e.Tick()
	if !f.info(t, "editor:start-recent:0").Disabled || f.info(t, "editor:start-recent:1").Disabled {
		t.Fatal("only the missing project should be greyed")
	}
	f.press(t, "editor:start-recent:1")
	if !slices.Equal(f.opened, []string{here}) {
		t.Fatalf("opened = %v", f.opened)
	}
	f.press(t, "editor:start-remove:0")
	if !slices.Equal(f.e.RecentProjects, []string{here}) {
		t.Fatalf("recents = %v", f.e.RecentProjects)
	}
	saved, err := ReadRecentProjects(f.e.RecentProjectsFile)
	if err != nil || !slices.Equal(saved, []string{here}) {
		t.Fatalf("saved = %v, err = %v", saved, err)
	}
}

func TestRecentsWhoseFolderHasGoneAreNotListed(t *testing.T) {
	f := startEditor(t)
	here := t.TempDir()
	base := t.TempDir()
	list := []string{filepath.Join(base, "notes"), filepath.Join(base, "gone", "constructor.json"), here}
	f.e.RecentProjects = list
	if got := f.e.startRecents(); !slices.Equal(got, []string{here}) {
		t.Fatalf("start = %v", got)
	}
	if got := f.e.recentOptions(); len(got) != 1 || got[0].Value != here {
		t.Fatalf("menu = %v", got)
	}
	if !slices.Equal(f.e.RecentProjects, list) {
		t.Fatalf("a folder on a disk that is away was forgotten: %v", f.e.RecentProjects)
	}
}

func TestKeysDoNothingOnStart(t *testing.T) {
	f := startEditor(t)
	if f.e.key(fluidui.KeyS, fluidui.Modifiers{Meta: true}) || f.e.key(fluidui.KeyEscape, fluidui.Modifiers{}) {
		t.Fatal("a key reached the editor")
	}
}

// The dialog pictures what it will make, from the template's copy, which it never
// writes to.
func TestTheDialogPicturesTheTemplateInTheLook(t *testing.T) {
	f := startEditor(t)
	view := f.e.start.Templates[1].View
	before, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	f.press(t, "editor:start-template:settings")
	if got := f.e.widgets["editor:new-caption"].Text; got != "Picture of Settings in Borealis" {
		t.Fatalf("caption = %q", got)
	}
	if !f.shown("editor:new-picture") {
		t.Fatal("no picture")
	}
	f.e.widgets["editor:new-look"].OnEvent(fluidui.Event{Type: fluidui.Change, ID: "editor:new-look", Value: skins.Australis})
	if got := f.e.widgets["editor:new-caption"].Text; got != "Picture of Settings in Australis" {
		t.Fatalf("caption = %q", got)
	}
	if after, _ := os.ReadFile(view); string(after) != string(before) {
		t.Fatal("picturing a look wrote to the template")
	}
	if f.e.Document.Dirty() {
		t.Fatal("picturing a look made the document dirty")
	}
	if f.e.start.dialog.Look != skins.Australis {
		t.Fatalf("look = %q", f.e.start.dialog.Look)
	}
}

func TestProjectRequestValidation(t *testing.T) {
	base := t.TempDir()
	toolkit := filepath.Join(base, "toolkit")
	writeStartFile(t, filepath.Join(toolkit, "v3", "go.mod"), "module x\n")
	writeStartFile(t, filepath.Join(base, "taken", "file"), "")
	writeStartFile(t, filepath.Join(base, "afile"), "")
	if err := os.Mkdir(filepath.Join(base, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, folder, want string
	}{
		{"", base, "name"},
		{"   ", base, "name"},
		{".hidden", base, "dot"},
		{"!!!", base, "letter"},
		{"hello", "", "folder"},
		{"hello", "relative/path", "full path"},
		{"taken", base, "already has files"},
		{"afile", base, "is a file"},
		{"inside", toolkit, "inside the toolkit"},
		{"deep", filepath.Join(toolkit, "v3", "new", "folder"), "inside the toolkit"},
		{"toolkit", base, "inside the toolkit"},
		{"go", base, "Go keeps"},
		{"Go", base, "Go keeps"},
		{"toolchain", base, "Go keeps"},
		{"std", base, "Go keeps"},
		{"time", base, "standard library"},
		{"con", base, "Windows"},
		{"go app", base, ""},
		{"hello", base, ""},
		{"empty", base, ""},
		{"toolkit-two", base, ""},
		{"Hello World", filepath.Join(base, "not", "yet"), ""},
	}
	for _, tt := range tests {
		got := ProjectRequest{Name: tt.name, Folder: tt.folder}.problem(toolkit)
		if tt.want == "" && got != "" || !strings.Contains(got, tt.want) {
			t.Errorf("%q in %q: problem = %q, want %q", tt.name, tt.folder, got, tt.want)
		}
	}
}

// Retry empties the folder, so a folder nobody can look inside must never reach it.
func TestAFolderThatCannotBeReadIsNamedAndRefused(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps access in ACLs, so mode bits cannot lock a folder")
	}
	base := t.TempDir()
	locked := filepath.Join(base, "locked")
	if err := os.MkdirAll(filepath.Join(locked, "inside"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	for _, request := range []ProjectRequest{{Name: "inside", Folder: locked}, {Name: "locked", Folder: base}} {
		if got := request.problem(""); !strings.Contains(got, "You do not have permission") {
			t.Errorf("%s: problem = %q", request.Path(), got)
		}
	}
}

func TestProjectPathMatchesWhatInitMakes(t *testing.T) {
	request := ProjectRequest{Name: "My App", Folder: "/work"}
	if got := request.Path(); got != filepath.Join("/work", "My_App") {
		t.Fatalf("path = %q", got)
	}
}

func TestNewProjectDialogFlow(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-template:settings")
	if !f.info(t, newProjectDialogID).Open {
		t.Fatal("dialog did not open")
	}
	if got := f.e.widgets["editor:new-template"].Choice; got != "settings" {
		t.Fatalf("template = %q", got)
	}
	if !f.e.widgets["editor:new-git"].Checked {
		t.Fatal("Git is not on by default")
	}
	if !f.info(t, "editor:new-create").Disabled {
		t.Fatal("Create is on with no name")
	}
	f.typeIn(t, "editor:new-name", "Hello World")
	if f.info(t, "editor:new-create").Disabled {
		t.Fatalf("Create is off: %s", f.e.start.dialog.problem)
	}
	want := filepath.Join(f.e.start.Folder, "Hello_World")
	if got := f.e.widgets["editor:new-path"].Text; got != "Creates "+want {
		t.Fatalf("path = %q", got)
	}
	f.press(t, "editor:new-create")
	if len(f.created) != 1 || f.created[0].Template != "settings" || !f.created[0].Git || f.created[0].Look != skins.Borealis {
		t.Fatalf("created = %+v", f.created)
	}
	if !f.info(t, "editor:new-form").Hidden || f.info(t, "editor:new-progress").Hidden {
		t.Fatal("the form did not give way to progress")
	}
	f.e.CreateProgress([]string{"INFO Resolving Go modules", "a line"})
	if got := f.e.widgets["editor:new-mark:0"].Text; got != "✓" {
		t.Fatalf("first stage = %q", got)
	}
	if got := f.e.widgets["editor:new-mark:1"].Text; got != "…" {
		t.Fatalf("second stage = %q", got)
	}
	if got := f.e.widgets["editor:new-output"].Text; !strings.Contains(got, "a line") {
		t.Fatalf("output = %q", got)
	}
	f.e.CreateFailed(os.ErrPermission)
	f.e.Tick()
	if f.info(t, "editor:new-retry").Hidden || f.info(t, "editor:new-cancel").Text != "Close" {
		t.Fatal("no way on after a failure")
	}
	if got := f.e.widgets["editor:new-output"].Text; !strings.Contains(got, os.ErrPermission.Error()) {
		t.Fatalf("output = %q", got)
	}
	f.press(t, "editor:new-retry")
	if len(f.retried) != 1 || f.retried[0].Name != "Hello World" {
		t.Fatalf("retried = %+v", f.retried)
	}
	if got := f.e.widgets["editor:new-output"].Text; got != "" {
		t.Fatalf("output was not cleared: %q", got)
	}
}

func TestEnterCreatesTheProject(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-new")
	enter := func() {
		t.Helper()
		if err := f.e.UI.Focus("editor:new-name"); err != nil {
			t.Fatal(err)
		}
		if err := f.e.UI.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		f.e.Tick()
	}
	enter()
	if len(f.created) != 0 {
		t.Fatalf("Enter created a project with no name: %+v", f.created)
	}
	f.e.widgets["editor:new-name"].Text = "Hello" // what typing leaves there
	f.typeIn(t, "editor:new-name", "Hello")
	enter()
	if len(f.created) != 1 || f.created[0].Name != "Hello" {
		t.Fatalf("created = %+v", f.created)
	}
}

func TestNewProjectDialogStartsAfreshAfterAFailure(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-new")
	f.typeIn(t, "editor:new-name", "hello")
	f.press(t, "editor:new-create")
	f.e.CreateFailed(os.ErrPermission)
	f.e.Tick()
	f.press(t, "editor:new-cancel")
	if f.info(t, newProjectDialogID).Open {
		t.Fatal("Close did not close")
	}
	f.press(t, "editor:start-new")
	if got := f.e.widgets[newProjectDialogID].Text; got != "New project" {
		t.Fatalf("title = %q", got)
	}
	if f.info(t, "editor:new-form").Hidden || f.info(t, "editor:new-cancel").Text != "Cancel" {
		t.Fatal("the form did not come back")
	}
	if got := f.e.widgets["editor:new-name"].Text; got != "hello" {
		t.Fatalf("the name was lost: %q", got)
	}
}

func TestClosingAFailedCreateClearsItsFolder(t *testing.T) {
	f := startEditor(t)
	var abandoned []ProjectRequest
	f.e.start.OnAbandon = func(request ProjectRequest) { abandoned = append(abandoned, request) }
	f.press(t, "editor:start-new")
	f.typeIn(t, "editor:new-name", "hello")
	f.press(t, "editor:new-cancel")
	if len(abandoned) != 0 {
		t.Fatal("cancelling a form that never failed cleared a folder")
	}
	f.press(t, "editor:start-new")
	f.press(t, "editor:new-create")
	f.e.CreateFailed(errors.New("exit status 1"))
	f.e.Tick()
	if got := f.info(t, "editor:new-retry"); got.Hidden {
		t.Fatal("Retry is gone")
	}
	f.press(t, "editor:new-cancel")
	if len(abandoned) != 1 || abandoned[0].Name != "hello" {
		t.Fatalf("abandoned = %+v", abandoned)
	}
}

func TestAnExitStatusAddsNothingToWhatTheCommandSaid(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-new")
	f.typeIn(t, "editor:new-name", "hello")
	f.press(t, "editor:new-create")
	f.e.CreateProgress([]string{"You do not have permission to use /x"})
	f.e.CreateFailed(errors.New("exit status 1"))
	if got := f.e.widgets["editor:new-output"].Text; strings.Contains(got, "exit status") || !strings.Contains(got, "permission") {
		t.Fatalf("output = %q", got)
	}
}

func TestAProblemOpeningTheNewProjectIsNotHiddenByTheDialog(t *testing.T) {
	f := startEditor(t)
	f.press(t, "editor:start-new")
	f.typeIn(t, "editor:new-name", "hello")
	f.press(t, "editor:new-create")
	f.e.ShowStartNote("views_gen.go could not be written")
	f.e.Tick()
	if f.info(t, newProjectDialogID).Open {
		t.Fatal("the note is behind a dialog with no buttons")
	}
	if got := f.info(t, "editor:start-note").Text; !strings.Contains(got, "views_gen.go") {
		t.Fatalf("note = %q", got)
	}
}

func TestAMovedProjectOffersTheFix(t *testing.T) {
	f := startEditor(t)
	f.e.ShowStartNote("not a project")
	f.e.Tick()
	if hasStartWidget(f, "editor:start-point") {
		t.Fatal("an ordinary note offered to fix a toolkit")
	}
	f.e.ShowMovedProject("hello builds against something that is not there", "/moved/hello")
	f.e.Tick()
	f.press(t, "editor:start-point")
	f.e.Tick()
	if !slices.Equal(f.pointed, []string{"/moved/hello"}) {
		t.Fatalf("pointed = %q", f.pointed)
	}
	f.e.ShowStartNote("")
	f.e.Tick()
	if hasStartWidget(f, "editor:start-point") {
		t.Fatal("the offer outlived its note")
	}
}

func hasStartWidget(f *startFixture, id string) bool {
	for _, w := range f.e.UI.Inspect() {
		if w.ID == id {
			return true
		}
	}
	return false
}

func TestFolderDialogWalksFolders(t *testing.T) {
	f := startEditor(t)
	root := t.TempDir()
	writeStartFile(t, filepath.Join(root, "alpha", "beta", "keep"), "")
	writeStartFile(t, filepath.Join(root, "afile"), "")
	var chosen string
	f.e.showFolderDialog(root, func(path string) { chosen = path })
	f.e.Tick()
	row := f.info(t, "editor:folder-row:0")
	if row.Text != "alpha" {
		t.Fatalf("rows = %+v", row)
	}
	if slices.ContainsFunc(f.e.UI.Inspect(), func(w fluidui.WidgetInfo) bool { return w.ID == "editor:folder-row:1" }) {
		t.Fatal("a file is listed")
	}
	f.press(t, "editor:folder-row:0")
	if got := f.info(t, "editor:folder-row:0"); got.Text != "beta" {
		t.Fatalf("rows = %+v", got)
	}
	f.press(t, "editor:folder-up")
	f.press(t, "editor:folder-choose")
	if chosen != root {
		t.Fatalf("chose %q", chosen)
	}
}

func TestOpenProjectAcceptsAProjectFolder(t *testing.T) {
	root := t.TempDir()
	view := writeStartFile(t, filepath.Join(root, "views", "home.view.json"), strings.ReplaceAll(startView, "%NAME%", "Home"))
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.RecentProjectsFile = filepath.Join(root, "recent.json")
	if err := e.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	if e.Path != view {
		t.Fatalf("opened %q", e.Path)
	}
	if err := e.OpenProject(t.TempDir()); err == nil {
		t.Fatal("opened a folder with no views")
	}
	var asked string
	e.OpenFolder = func(path string) { asked = path }
	if err := e.OpenProject(root); err != nil || asked != root {
		t.Fatalf("host asked for %q, err = %v", asked, err)
	}
}

// Two pictures of one template, as the page and the dialog have, are two sets of widgets.
func TestATemplateCanBePicturedTwice(t *testing.T) {
	f := startEditor(t)
	radio := `{"id": "appearance", "type": "radio-group", "props": {"options": ["System", "Light"], "value": "System"}}`
	view := f.e.start.Templates[1].View
	writeStartFile(t, view, strings.Replace(strings.ReplaceAll(startView, "%NAME%", "Settings"), `"props": {"text": "Settings"}}`, `"props": {"text": "Settings"}}, `+radio, 1))
	delete(f.e.start.docs, "settings")
	f.e.start.dirty = true
	f.e.Tick()
	f.press(t, "editor:start-template:settings")
	if got := f.e.widgets["editor:new-caption"].Text; got != "Picture of Settings in Borealis" {
		t.Fatalf("caption = %q", got)
	}
}

// Examples… opens the Start screen at its examples, which may be below the fold.
func TestExamplesOpensAtTheGallery(t *testing.T) {
	f := startEditor(t)
	f.e.reportBuild(f.e.Layout(fluidui.Rect{W: 1440, H: 400}))
	f.e.ShowExamples()
	f.e.Tick()
	if !f.shown("editor:start-template:notes") {
		t.Fatal("the examples are not showing")
	}
	if got := f.info(t, startPage).ScrollY; got <= 0 {
		t.Fatalf("the page is at %v", got)
	}
}

// Someone who does not want the tutorials hides them, and they stay hidden: the page,
// the next start and the first run's button all leave them out, until they are asked
// for again.
func TestTutorialsCanBeHiddenForGood(t *testing.T) {
	t.Setenv(StateEnv, t.TempDir())
	f := startEditor(t)
	settings := filepath.Join(t.TempDir(), "settings.json")
	if err := f.e.SetSettingsFile(settings); err != nil {
		t.Fatal(err)
	}
	f.e.OnTourProject = func(ProjectRequest) {}
	f.withTutorials(t)
	f.settle(t)
	if !f.shown("editor:start-tutorial-title") || !f.shown("editor:start-first-tutorial") {
		t.Fatal("the tutorials should show to begin with")
	}
	f.press(t, "editor:start-hide-tutorials")
	f.settle(t)
	for _, id := range []string{"editor:start-tutorial-title", "editor:start-first-tutorial", "editor:start-reassure", "editor:start-tutorial:first-screen"} {
		if f.shown(id) {
			t.Errorf("%s still shows", id)
		}
	}
	if !f.shown("editor:start-tutorials-hidden") || f.e.UI.Focused() == "editor:start-first-tutorial" {
		t.Fatal("the page does not say where they went")
	}
	if read, err := LoadSettings(settings); err != nil || !read.HideTutorials {
		t.Fatalf("not kept: %+v, %v", read, err)
	}

	f.press(t, "editor:start-show-tutorials")
	f.settle(t)
	if !f.shown("editor:start-tutorial-title") || f.shown("editor:start-tutorials-hidden") {
		t.Fatal("Undo did not bring them back")
	}

	// Hidden, Constructor starts again without them, and with no undo to offer.
	f.e.hideStartTutorials(true)
	f.e.start.hidTutorials = false
	f.e.start.dirty = true
	f.settle(t)
	if f.shown("editor:start-tutorial-title") || f.shown("editor:start-tutorials-hidden") {
		t.Fatal("a new start shows them, or the undo")
	}
	if w, _ := f.e.UI.Lookup("editor:start-new"); w == nil || w.Variant != fluidui.Default {
		t.Fatal("New project should be the first thing to do")
	}

	// Asking for the tutorials from the menu shows them again.
	f.e.RunMenuCommand("tour")
	f.settle(t)
	if f.e.settings.HideTutorials || !f.shown("editor:start-tutorial-title") {
		t.Fatal("Tutorials… did not bring them back")
	}
}
