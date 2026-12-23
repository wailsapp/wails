package constructor

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

type fakeAgents struct {
	url            string
	fail           error
	client         string
	started, stops int
}

func (f *fakeAgents) Start() (string, error) {
	f.started++
	return f.url, f.fail
}
func (f *fakeAgents) Stop()          { f.stops++ }
func (f *fakeAgents) Token() string  { return "secret" }
func (f *fakeAgents) Client() string { return f.client }

func pressWidget(t *testing.T, e *Editor, id string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Click, ID: id})
	e.Tick()
}

func typeInto(t *testing.T, e *Editor, id, text string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: text})
	e.Tick()
}

func wizardFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _, dir := projectFilesFixture(t)
	viewdoc.UseProjectComponents(viewdoc.ProjectComponents{})
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })
	e.Agents = &fakeAgents{url: "http://127.0.0.1:8766/mcp"}
	e.showComponentWizard()
	e.Tick()
	return e, dir
}

func writeComponent(t *testing.T, e *Editor, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, viewdoc.ComponentsDir, name+viewdoc.ComponentExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.reloadComponents(); err != nil {
		t.Fatal(err)
	}
}

func filesIn(t *testing.T, folder string) []string {
	t.Helper()
	var found []string
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil
	}
	err := filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(found)
	return found
}

func TestNoStepOfTheWizardShowsJSON(t *testing.T) {
	e, _ := wizardFixture(t)
	if dialog := e.widgets[wizardDialog]; !dialog.Open || !strings.Contains(dialog.Text, "Step 1 of 2") {
		t.Fatalf("dialog %q open %v", dialog.Text, dialog.Open)
	}
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if e.component == nil {
		t.Fatalf("no component; status %q", e.Status)
	}
	if e.data.panel != nil {
		t.Fatal("the JSON panel opened")
	}
	if e.stage != stageComponent {
		t.Fatalf("stage %q", e.stage)
	}
}

func TestEachStartHasItsOwnPath(t *testing.T) {
	for start, want := range map[string][]wizardStep{
		startBlank: {stepHow, stepDetails},
		startClone: {stepHow, stepSource, stepDetails},
		startAgent: {stepHow, stepDetails, stepConnect},
	} {
		w := componentWizard{start: start}
		if got := w.steps(); !slices.Equal(got, want) {
			t.Fatalf("%s: %v", start, got)
		}
	}
	w := componentWizard{fromNode: "x"}
	if got := w.steps(); !slices.Equal(got, []wizardStep{stepDetails}) {
		t.Fatalf("make component: %v", got)
	}
}

func TestBackReturnsWithAnswersKept(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, "wizard:start:"+startClone)
	pressWidget(t, e, wizardNext)
	if e.wizard.step != stepSource || e.wizard.source == "" {
		t.Fatalf("step %v source %q", e.wizard.step, e.wizard.source)
	}
	pressWidget(t, e, wizardNext)
	typeInto(t, e, wizardName, "Stat Tile")
	pressWidget(t, e, wizardBack)
	if e.wizard.step != stepSource {
		t.Fatalf("step %v", e.wizard.step)
	}
	pressWidget(t, e, wizardBack)
	if e.wizard.step != stepHow || e.wizard.start != startClone {
		t.Fatalf("step %v start %q", e.wizard.step, e.wizard.start)
	}
	if !e.widgets[wizardBack].Hidden {
		t.Fatal("Back on the first step")
	}
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if e.widgets[wizardName].Text != "Stat Tile" {
		t.Fatalf("the name went: %q", e.widgets[wizardName].Text)
	}
}

func TestEveryStepHasADefault(t *testing.T) {
	e, dir := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	if e.widgets[wizardNext].Disabled {
		t.Fatalf("the name step needs an answer: %q", e.widgets[wizardNameNote].Text)
	}
	pressWidget(t, e, wizardNext)
	if e.component == nil || e.component.name != "new-component" {
		t.Fatalf("component %+v", e.component)
	}
	if got := filesIn(t, filepath.Join(dir, viewdoc.ComponentsDir)); len(got) != 0 {
		t.Fatalf("written before Save: %v", got)
	}
}

func TestNamesAreCheckedInPlainWords(t *testing.T) {
	e, dir := wizardFixture(t)
	writeComponent(t, e, dir, "stat-tile", `{"version": 1, "root": {"id": "card", "type": "card"}}`)
	pressWidget(t, e, wizardNext)
	for text, want := range map[string]string{
		"button":    "already has",
		"Stat Tile": "already in this project",
		"9 lives":   "starts with a letter",
		"!!!":       "at least one letter",
	} {
		typeInto(t, e, wizardName, text)
		if got := e.widgets[wizardNameNote].Text; !strings.Contains(got, want) {
			t.Fatalf("%q: %q", text, got)
		}
		if !e.widgets[wizardNext].Disabled {
			t.Fatalf("%q can go on", text)
		}
	}
	typeInto(t, e, wizardName, "Sales Total")
	if got := e.widgets[wizardNameNote].Text; !strings.Contains(got, "sales-total.component.json") {
		t.Fatalf("note %q", got)
	}
	pressWidget(t, e, wizardNext)
	if e.component == nil || e.component.name != "sales-total" {
		t.Fatalf("component %+v", e.component)
	}
	details, _ := e.component.doc.component()
	if details.Label != "Sales Total" {
		t.Fatalf("label %q", details.Label)
	}
}

func TestSuggestionsStepAroundWhatIsTaken(t *testing.T) {
	e, dir := wizardFixture(t)
	writeComponent(t, e, dir, "new-component", `{"version": 1, "root": {"id": "card", "type": "card"}}`)
	if got := e.wizard.suggestion(); got != "new-component-2" {
		t.Fatalf("suggestion %q", got)
	}
}

// A project's own component can have any name the wizard allows, and the Library still
// builds: the customer's tour stopped on "duplicate widget ID palette:new-component".
func TestAComponentCanHaveTheNameOfALibraryControl(t *testing.T) {
	e, dir := wizardFixture(t)
	e.wizard.closeWizard()
	names := []string{"new-component", "empty", "action-new-component", "note-empty", "info", "cell"}
	for _, name := range names {
		writeComponent(t, e, dir, name, `{"version": 1, "root": {"id": "card", "type": "card"}}`)
	}
	e.libraryDirty = true
	e.Tick()
	if strings.Contains(e.Status, "duplicate") {
		t.Fatalf("status %q", e.Status)
	}
	for _, name := range names {
		row, ok := e.UI.Lookup("palette:" + name)
		if !ok || row.DragData != name {
			t.Fatalf("no row for %s: %+v", name, row)
		}
	}
	if _, ok := e.UI.Lookup(paletteNewComponent); !ok {
		t.Fatal("New component has gone")
	}
	// Every control in the Library that is not a row has a second colon.
	for _, w := range e.UI.Inspect() {
		rest, ok := strings.CutPrefix(w.ID, "palette:")
		if ok && !strings.Contains(rest, ":") && !slices.Contains(names, rest) && viewdoc.CheckComponentName(rest) == nil {
			t.Errorf("%s is not a row, and a component could be called %s", w.ID, rest)
		}
	}
}

func TestCancelAtAnyStepLeavesNothing(t *testing.T) {
	skipSlow(t)
	for _, start := range []string{startBlank, startClone, startAgent} {
		for steps := range 3 {
			e, dir := wizardFixture(t)
			before := filesIn(t, dir)
			agents := e.Agents.(*fakeAgents)
			pressWidget(t, e, "wizard:start:"+start)
			for range steps {
				if _, more := e.wizard.neighbour(1); more {
					pressWidget(t, e, wizardNext)
				}
			}
			pressWidget(t, e, wizardCancel)
			if e.widgets[wizardDialog].Open || e.wizard.open {
				t.Fatal("still open")
			}
			if e.component != nil || e.stage != stageDesign {
				t.Fatalf("%s/%d: left %+v on %q", start, steps, e.component, e.stage)
			}
			if after := filesIn(t, dir); !slices.Equal(before, after) {
				t.Fatalf("%s/%d: files %v", start, steps, after)
			}
			if agents.started != agents.stops {
				t.Fatalf("%s/%d: %d opened, %d closed", start, steps, agents.started, agents.stops)
			}
		}
	}
}

func TestCloningAProjectComponentCopiesIt(t *testing.T) {
	e, dir := wizardFixture(t)
	original := `{"version": 1, "label": "Tile", "description": "One number", "props": [{"name": "title", "default": "Total"}], "events": ["press"],
		"root": {"id": "box", "type": "card", "children": [{"id": "name", "type": "button", "props": {"label": "{title}"}, "events": {"click": "{press}"}}]}}`
	writeComponent(t, e, dir, "stat-tile", original)
	pressWidget(t, e, "wizard:start:"+startClone)
	pressWidget(t, e, wizardNext)
	e.Tick()
	pressWidget(t, e, "wizard:row:stat-tile")
	pressWidget(t, e, wizardNext)
	if got := e.wizard.suggestion(); got != "stat-tile-copy" {
		t.Fatalf("suggestion %q", got)
	}
	pressWidget(t, e, wizardNext)
	if e.component == nil {
		t.Fatalf("status %q", e.Status)
	}
	if err := e.Document.SetPropertyDefault("title", "Changed"); err != nil {
		t.Fatal(err)
	}
	if err := e.saveComponent(); err != nil {
		t.Fatal(err)
	}
	copied := viewdoc.CurrentProjectComponents()["stat-tile-copy"]
	if copied == nil || copied.Props[0].Default != "Changed" || copied.Description != "One number" || len(copied.Events) != 1 {
		t.Fatalf("copy %+v", copied)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, viewdoc.ComponentsDir, "stat-tile.component.json")); string(data) != original {
		t.Fatalf("the original changed: %s", data)
	}
}

func TestCloningABuiltInStartsFromThatWidget(t *testing.T) {
	viewdoc.UseProjectComponents(viewdoc.ProjectComponents{})
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })
	component, err := cloneComponent("button", "big-button")
	if err != nil {
		t.Fatal(err)
	}
	if component.Root.Type != "button" || len(component.Props) == 0 {
		t.Fatalf("%+v", component)
	}
	label, _ := component.Root.Props["label"].(string)
	if !strings.HasPrefix(label, "{") {
		t.Fatalf("what it says is not exposed: %v", component.Root.Props)
	}
	container, err := cloneComponent("card", "box")
	if err != nil {
		t.Fatal(err)
	}
	if !container.HasSlot() {
		t.Fatal("a clone of a container has nowhere for children")
	}
	for _, spec := range viewdoc.Components() {
		if !clonable(spec) {
			continue
		}
		component, err := cloneComponent(spec.Type, "the-clone")
		if err != nil {
			t.Fatalf("%s: %v", spec.Type, err)
		}
		doc, err := newComponentDocument(component, nil)
		if err != nil {
			t.Fatalf("%s: %v", spec.Type, err)
		}
		if _, err := doc.componentFile(); err != nil {
			t.Fatalf("%s: %v", spec.Type, err)
		}
	}
}

func TestCloneListHasTheProjectsOwnFirst(t *testing.T) {
	e, dir := wizardFixture(t)
	if own, library := cloneSources(""); len(own) != 0 || len(library) == 0 {
		t.Fatalf("own %d library %d", len(own), len(library))
	}
	pressWidget(t, e, "wizard:start:"+startClone)
	pressWidget(t, e, wizardNext)
	e.Tick()
	if _, ok := e.UI.Lookup("wizard:list-none"); !ok {
		t.Fatal("no word about the project having none of its own")
	}
	typeInto(t, e, wizardSearch, "zzzz-nothing")
	if _, ok := e.UI.Lookup("wizard:list-empty"); !ok {
		t.Fatal("no word about nothing matching")
	}
	writeComponent(t, e, dir, "stat-tile", `{"version": 1, "root": {"id": "card", "type": "card"}}`)
	if own, _ := cloneSources("stat"); len(own) != 1 {
		t.Fatalf("own %d", len(own))
	}
}

func TestComponentEditorSavesAndReloads(t *testing.T) {
	e, dir := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	typeInto(t, e, wizardName, "stat-tile")
	pressWidget(t, e, wizardNext)
	added, err := e.Document.Add("card", -1, "text")
	if err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if _, ok := e.UI.Lookup(viewdoc.WidgetID(added)); !ok {
		t.Fatal("the canvas does not show what was added")
	}
	pressWidget(t, e, componentSave)
	path := filepath.Join(dir, viewdoc.ComponentsDir, "stat-tile"+viewdoc.ComponentExtension)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), componentStageID) {
		t.Fatalf("the stage was saved: %s", data)
	}
	if e.Document.Dirty() {
		t.Fatal("still unsaved")
	}
	if _, known := viewdoc.Component("stat-tile"); !known {
		t.Fatal("not in the Library")
	}
	pressWidget(t, e, componentClose)
	if e.component != nil || e.stage != stageDesign {
		t.Fatalf("component %+v stage %q", e.component, e.stage)
	}
	e.editComponentFile("stat-tile")
	e.Tick()
	if e.component == nil || e.Document.Node(added) == nil {
		t.Fatalf("reopened %+v, status %q", e.component, e.Status)
	}
	if e.Document.Dirty() {
		t.Fatal("dirty on opening")
	}
}

func TestDesignIsOneClickAwayAndUntouched(t *testing.T) {
	e, _ := wizardFixture(t)
	design := e.Document
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if e.Document == design {
		t.Fatal("still on the view's document")
	}
	pressWidget(t, e, componentBack)
	if e.Document != design || e.stage != stageDesign {
		t.Fatalf("stage %q", e.stage)
	}
	if e.Document.Dirty() {
		t.Fatal("the view changed")
	}
	pressWidget(t, e, stageID(stageComponent))
	if e.stage != stageComponent || e.Document == design {
		t.Fatalf("stage %q", e.stage)
	}
}

func TestSavingAComponentLeavesTheViewAlone(t *testing.T) {
	e, _ := wizardFixture(t)
	view, err := os.ReadFile(e.Path)
	if err != nil {
		t.Fatal(err)
	}
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	e.reloadFiles()
	e.Tick()
	if _, err := e.Document.Add("card", -1, "text"); err != nil {
		t.Fatal(err)
	}
	e.saveAll()
	e.Tick()
	if after, _ := os.ReadFile(e.Path); string(after) != string(view) {
		t.Fatalf("the view was overwritten:\n%s", after)
	}
	if e.Document != e.component.doc {
		t.Fatal("the documents swapped")
	}
	if e.Unsaved() {
		t.Fatalf("still unsaved; status %q", e.Status)
	}
}

func TestCloseWarnsOnceAboutUnsavedWork(t *testing.T) {
	e, dir := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if _, err := e.Document.Add("card", -1, "text"); err != nil {
		t.Fatal(err)
	}
	pressWidget(t, e, componentClose)
	if e.component == nil || !strings.Contains(e.component.note, "unsaved") {
		t.Fatalf("component %+v", e.component)
	}
	pressWidget(t, e, componentClose)
	if e.component != nil {
		t.Fatal("still open")
	}
	if got := filesIn(t, filepath.Join(dir, viewdoc.ComponentsDir)); len(got) != 0 {
		t.Fatalf("left behind: %v", got)
	}
}

func TestSaveRefusesWhatWouldNotLoad(t *testing.T) {
	e, dir := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	stage := e.Document.componentStage()
	if err := e.Document.Remove(stage.Children[0].ID); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if err := e.saveComponent(); err == nil || !strings.Contains(err.Error(), "nothing in this component") {
		t.Fatalf("err %v", err)
	}
	if err := e.Document.SetComponentTree("set", &viewdoc.Node{Type: "text", Props: map[string]any{"text": "{nope}"}}); err != nil {
		t.Fatal(err)
	}
	if err := e.saveComponent(); err == nil || !strings.Contains(err.Error(), "{nope}") {
		t.Fatalf("err %v", err)
	}
	if err := e.Document.SetComponentTree("set", &viewdoc.Node{Type: e.component.name}); err != nil {
		t.Fatal(err)
	}
	if err := e.saveComponent(); err == nil || !strings.Contains(err.Error(), "contains itself") {
		t.Fatalf("err %v", err)
	}
	if got := filesIn(t, filepath.Join(dir, viewdoc.ComponentsDir)); len(got) != 0 {
		t.Fatalf("written: %v", got)
	}
}

func TestAComponentIsOneControl(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if _, err := e.Document.Add(componentStageID, -1, "text"); err == nil || !strings.Contains(err.Error(), "one control") {
		t.Fatalf("err %v", err)
	}
	if err := e.Document.Remove("card"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Document.Add(componentStageID, -1, "text"); err != nil {
		t.Fatalf("an empty stage refused: %v", err)
	}
}

func TestExposingKeepsTheLookAndUndoes(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	id, err := e.Document.Add("card", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	node := e.Document.Node(id)
	node.Props["label"] = "Pay now"
	e.exposeProperty(id, "label")
	if got := e.Document.Node(id).Props["label"]; got != "{pay-now}" {
		t.Fatalf("label %v", got)
	}
	details, _ := componentDetails(e.Document.Project)
	if len(details.Props) != 1 || details.Props[0].Default != "Pay now" {
		t.Fatalf("props %+v", details.Props)
	}
	e.Tick()
	shown, ok := e.UI.Lookup(viewdoc.WidgetID(id))
	if !ok || shown.Text != "Pay now" {
		t.Fatalf("the canvas says %q", shown.Text)
	}
	if err := e.Document.RaiseEvent(id, "click", "press"); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.RemoveProperty("pay-now"); err != nil {
		t.Fatal(err)
	}
	if got := e.Document.Node(id).Props["label"]; got != "Pay now" {
		t.Fatalf("label after removal %v", got)
	}
	e.Document.Undo()
	e.Document.Undo()
	e.Document.Undo()
	details, _ = componentDetails(e.Document.Project)
	if len(details.Props) != 0 || len(details.Events) != 0 {
		t.Fatalf("undo left %+v", details)
	}
}

func TestSlotShowsAndSaves(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if err := e.Document.AddSlot("card"); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.AddSlot("card"); err == nil {
		t.Fatal("a second slot")
	}
	e.Tick()
	if e.canvasErr != nil {
		t.Fatal(e.canvasErr)
	}
	data, err := e.Document.componentFile()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"slot"`) {
		t.Fatalf("%s", data)
	}
}

func TestInspectorHasAComponentTabHere(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if _, ok := e.UI.Lookup("inspector:tab:Project"); ok {
		t.Fatal("the Project tab edits the wrong document here")
	}
	if e.inspectorTab == "Project" {
		t.Fatal("left on Project")
	}
	e.inspectorTab = componentTabLabel
	e.inspectorDirty = true
	e.Tick()
	for _, id := range []string{"component-tab:label", "component-tab:description", "component-tab:category", "component-tab:expose"} {
		if _, ok := e.UI.Lookup(id); !ok && id != "component-tab:expose" {
			t.Fatalf("no %s", id)
		}
	}
	pressWidget(t, e, componentBack)
	if e.inspectorTab == componentTabLabel {
		t.Fatal("left on a tab Design does not have")
	}
}

func TestPreviewShowsEveryStateLightAndDark(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	e.Tick()
	if want := 2 * len(tileStates); len(e.component.tiles.hosts) != want {
		t.Fatalf("%d tiles; problem %q", len(e.component.tiles.hosts), e.component.tiles.problem)
	}
	root, ok := e.UI.Lookup(viewdoc.WidgetID("component-tile-disabled-dark"))
	if !ok || root.Theme == nil || !root.Theme.Dark {
		t.Fatalf("root %+v", root)
	}
	before := e.component.tiles.built
	if _, err := e.Document.Add("card", -1, "text"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.component.tiles.built == before {
		t.Fatal("the preview did not follow the edit")
	}
}

func TestLibraryLeavesOutTheComponentBeingEdited(t *testing.T) {
	e, dir := wizardFixture(t)
	writeComponent(t, e, dir, "stat-tile", `{"version": 1, "category": "inputs", "root": {"id": "card", "type": "card"}}`)
	e.wizard.cancel()
	e.Tick()
	if _, ok := e.UI.Lookup("palette:stat-tile"); !ok {
		t.Fatal("not in the Library")
	}
	e.editComponentFile("stat-tile")
	e.Tick()
	if _, ok := e.UI.Lookup("palette:stat-tile"); ok {
		t.Fatal("offered inside itself")
	}
}

func TestAViewFileWithNoGoCanStillMakeAComponent(t *testing.T) {
	e, dir := wizardFixture(t)
	e.wizard.cancel()
	e.Code = nil
	e.inspectorTab, e.inspectorDirty = "Project", true
	e.Tick()
	pressWidget(t, e, "settings:new-"+NewComponentFile)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if err := e.saveComponent(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, viewdoc.ComponentsDir, ".gitkeep")); err != nil {
		t.Fatalf("a new folder needs to stay: %v", err)
	}
}

func TestAConstructorProjectSaysWhyNot(t *testing.T) {
	e, _ := wizardFixture(t)
	e.wizard.cancel()
	e.SetPath(filepath.Join(t.TempDir(), "constructor.json"))
	e.showComponentWizard()
	e.Tick()
	if e.wizard.open || !strings.Contains(e.Status, "view files") {
		t.Fatalf("open %v, status %q", e.wizard.open, e.Status)
	}
	_, err := e.InvokeComponentTool(toolGet, nil)
	if err == nil || !strings.Contains(err.Error(), "view files") {
		t.Fatalf("err %v", err)
	}
}

func TestABrokenFileOpensAsTextWithTheReason(t *testing.T) {
	e, dir := wizardFixture(t)
	e.wizard.cancel()
	path := filepath.Join(dir, viewdoc.ComponentsDir, "broken"+viewdoc.ComponentExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.editComponentFile("broken")
	e.Tick()
	if e.component != nil || e.data.panel == nil || e.data.panel.path != path {
		t.Fatalf("component %+v panel %+v", e.component, e.data.panel)
	}
}

func TestAFileChangedElsewhereIsFollowed(t *testing.T) {
	e, dir := wizardFixture(t)
	writeComponent(t, e, dir, "stat-tile", `{"version": 1, "root": {"id": "card", "type": "card"}}`)
	e.wizard.cancel()
	e.editComponentFile("stat-tile")
	e.Tick()
	path := e.component.path
	if err := os.WriteFile(path, []byte(`{"version": 1, "root": {"id": "row", "type": "row"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.reloadFiles()
	e.Tick()
	if e.Document.Node("row") == nil || e.Document != e.component.doc {
		t.Fatal("not followed")
	}
	if _, err := e.Document.Add("row", -1, "text"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version": 1, "root": {"id": "col", "type": "column"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.reloadFiles()
	e.Tick()
	if e.Document.Node("row") == nil || !strings.Contains(e.component.note, "unsaved edits are kept") {
		t.Fatalf("note %q", e.component.note)
	}
	if err := e.saveComponent(); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Fatalf("err %v", err)
	}
	if err := e.saveComponent(); err != nil {
		t.Fatal(err)
	}
}

// What is shown has to run where it is pasted. Windows PowerShell 5.1, the shell Windows
// opens, refuses &&.
func TestAgentCommandFitsEachPlatformsShell(t *testing.T) {
	const rest = ` claude mcp add --transport http constructor http://x/mcp --header "Authorization: Bearer t"`
	cases := []struct{ goos, folder, want string }{
		{"darwin", "/Users/me/app", `cd /Users/me/app &&`},
		{"linux", "/home/me/my app", `cd "/home/me/my app" &&`},
		{"windows", `C:\work\app`, `cd C:\work\app;`},
		{"windows", `C:\my work\app`, `cd 'C:\my work\app';`},
		{"windows", `C:\Lea's\app`, `cd 'C:\Lea''s\app';`},
		{"windows", `C:\work\$app`, `cd 'C:\work\$app';`},
	}
	for _, c := range cases {
		if got := agentCommand(c.goos, c.folder, "http://x/mcp", "t"); got != c.want+rest {
			t.Errorf("%s %s: %s", c.goos, c.folder, got)
		}
	}
	if terminalName("windows") != "PowerShell" || terminalName("linux") != "a terminal" {
		t.Fatal("the step names the wrong shell")
	}
}

func TestAgentPathShowsRealValuesAndFollowsTheConnection(t *testing.T) {
	e, _ := wizardFixture(t)
	agents := e.Agents.(*fakeAgents)
	pressWidget(t, e, "wizard:start:"+startAgent)
	pressWidget(t, e, wizardNext)
	typeInto(t, e, wizardName, "stat-tile")
	typeInto(t, e, wizardDescription, "One big number")
	pressWidget(t, e, wizardNext)
	if agents.started != 1 {
		t.Fatalf("started %d", agents.started)
	}
	folder := e.projectFolder()
	command := e.widgets[connectCommand].Text
	if command != agentCommand(runtime.GOOS, folder, "http://127.0.0.1:8766/mcp", "secret") {
		t.Fatalf("command %q", command)
	}
	config := e.widgets[connectConfig].Text
	if !json.Valid([]byte(config)) || !strings.Contains(config, "http://127.0.0.1:8766/mcp") || !strings.Contains(config, "Bearer secret") {
		t.Fatalf("config %q", config)
	}
	prompt := e.widgets[connectPrompt].Text
	for _, want := range []string{"stat-tile", folder, "One big number", "component_save"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt lacks %q: %s", want, prompt)
		}
	}
	if e.agents.client != "" {
		t.Fatalf("client %q", e.agents.client)
	}
	agents.client = "claude-code"
	if !e.Tick() || e.agents.client != "claude-code" {
		t.Fatalf("client %q", e.agents.client)
	}
}

func TestAPortThatWillNotOpenIsSaid(t *testing.T) {
	e, _ := wizardFixture(t)
	e.Agents.(*fakeAgents).fail = errors.New("address already in use")
	pressWidget(t, e, "wizard:start:"+startAgent)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if !strings.Contains(e.agents.problem, "could not open a port") {
		t.Fatalf("problem %q", e.agents.problem)
	}
	if e.widgets[connectCommand+":copy"].Disabled != true {
		t.Fatal("offers to copy nothing")
	}
	pressWidget(t, e, wizardNext)
	if e.component == nil {
		t.Fatal("no way on without an agent")
	}
}

func TestCopyUsesTheClipboard(t *testing.T) {
	e, _ := wizardFixture(t)
	board := &recordingClipboard{}
	e.UI.Clipboard = board
	pressWidget(t, e, "wizard:start:"+startAgent)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, connectCommand+":copy")
	if !strings.Contains(board.text, "claude mcp add") {
		t.Fatalf("copied %q", board.text)
	}
	if e.widgets[connectCommand+":copy"].Text != "Copied" {
		t.Fatal("no word that it worked")
	}
}

const usedTile = `{"version": 1, "props": [{"name": "caption", "default": "Total"}], "events": ["press"],
	"root": {"id": "box", "type": "card", "children": [
		{"id": "note", "type": "button", "props": {"label": "{caption}"}, "events": {"click": "{press}"}}]}}`

func deleteFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, dir := wizardFixture(t)
	e.wizard.cancel()
	writeComponent(t, e, dir, "stat-tile", usedTile)
	e.Tick()
	return e, dir
}

func useTile(t *testing.T, e *Editor) string {
	t.Helper()
	root := e.Document.CurrentWindow().Root.ID
	id, err := e.Document.Add(root, -1, "stat-tile")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Save(e.Path); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	return id
}

func TestDeletingAnUnusedComponentIsOneUndoableStep(t *testing.T) {
	e, dir := deleteFixture(t)
	path := filepath.Join(dir, viewdoc.ComponentsDir, "stat-tile"+viewdoc.ComponentExtension)
	if _, ok := e.UI.Lookup("palette:stat-tile"); !ok {
		t.Fatal("not in the Library")
	}
	e.askToDeleteComponent("stat-tile")
	if !strings.Contains(e.widgets[deleteDialog].Content, "Nothing uses it") {
		t.Fatalf("says %q", e.widgets[deleteDialog].Content)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("asking deleted it")
	}
	pressWidget(t, e, deleteGo)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("still there: %v", err)
	}
	e.Tick()
	if _, ok := e.UI.Lookup("palette:stat-tile"); ok {
		t.Fatal("still in the Library")
	}
	if e.Document.Dirty() {
		t.Fatal("the view has nothing to save")
	}
	e.Document.Undo()
	e.refresh()
	e.Tick()
	if data, err := os.ReadFile(path); err != nil || string(data) != usedTile {
		t.Fatalf("not back: %v %s", err, data)
	}
	e.Tick() // the Library follows on the frame after the files
	if _, ok := e.UI.Lookup("palette:stat-tile"); !ok {
		t.Fatal("not back in the Library")
	}
	e.Document.Redo()
	e.Tick()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("redo did not delete it")
	}
}

func TestDeletingAComponentInUseKeepsTheViewsWorking(t *testing.T) {
	e, dir := deleteFixture(t)
	id := useTile(t, e)
	other := filepath.Join(dir, "other"+viewdoc.ViewFileSuffix)
	second, err := Load(e.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Save(other); err != nil {
		t.Fatal(err)
	}
	writeComponent(t, e, dir, "panel", `{"version": 1, "root": {"id": "wrap", "type": "card", "children": [{"id": "tile", "type": "stat-tile"}]}}`)
	otherBefore, _ := os.ReadFile(other)
	viewBefore, _ := os.ReadFile(e.Path)

	e.askToDeleteComponent("stat-tile")
	said := e.widgets[deleteDialog].Content
	for _, want := range []string{"used 3 times", "1 in notes.view.json", "1 in other.view.json", "1 in panel.component.json", "plain copy", "Undo"} {
		if !strings.Contains(said, want) {
			t.Fatalf("lacks %q: %s", want, said)
		}
	}
	if err := e.deleteComponent("stat-tile", false); err == nil || !strings.Contains(err.Error(), "used 3 times") {
		t.Fatalf("err %v", err)
	}
	if _, known := viewdoc.CurrentProjectComponents()["stat-tile"]; !known {
		t.Fatal("deleted without being told to")
	}
	pressWidget(t, e, deleteGo)
	if _, known := viewdoc.CurrentProjectComponents()["stat-tile"]; known {
		t.Fatalf("not deleted: %q", e.Status)
	}
	for _, path := range []string{e.Path, other} {
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), `"type": "stat-tile"`) {
			t.Fatalf("%s still uses it:\n%s", path, data)
		}
		doc, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := viewdoc.BuildWidgetsWithOptions(doc.CurrentWindow(), "", viewdoc.RenderOptions{}); err != nil {
			t.Fatalf("%s no longer builds: %v", path, err)
		}
	}
	node := e.Document.Node(id)
	if node == nil || node.Type != "card" {
		t.Fatalf("the use became %+v", node)
	}
	if label := e.Document.Node(id + "-note").Props["label"]; label != "Total" {
		t.Fatalf("the copy says %v", label)
	}
	panel := viewdoc.CurrentProjectComponents()["panel"]
	if panel == nil || panel.Root.Children[0].Type != "card" {
		t.Fatalf("panel %+v", panel)
	}
	if e.Document.Dirty() {
		t.Fatal("the view was left unsaved, with the file naming what has gone")
	}

	e.Document.Undo()
	e.refresh()
	e.Tick()
	if _, known := viewdoc.CurrentProjectComponents()["stat-tile"]; !known {
		t.Fatal("undo did not bring it back")
	}
	if got, _ := os.ReadFile(e.Path); string(got) != string(viewBefore) {
		t.Fatalf("the open view was not restored:\n%s", got)
	}
	if got, _ := os.ReadFile(other); string(got) != string(otherBefore) {
		t.Fatal("the other view was not restored")
	}
	if e.Document.Node(id).Type != "stat-tile" || e.Document.Dirty() {
		t.Fatalf("document %+v dirty %v", e.Document.Node(id), e.Document.Dirty())
	}
}

func TestDeleteWaitsForUnsavedWorkInAViewThatUsesIt(t *testing.T) {
	e, _ := deleteFixture(t)
	useTile(t, e)
	if _, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, "text"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	e.askToDeleteComponent("stat-tile")
	if !e.widgets[deleteGo].Hidden || !strings.Contains(e.widgets[deleteDialog].Content, "unsaved changes") {
		t.Fatalf("says %q", e.widgets[deleteDialog].Content)
	}
}

func TestAViewThatCannotBeReadStopsADelete(t *testing.T) {
	e, dir := deleteFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "broken"+viewdoc.ViewFileSuffix), []byte(`{`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.deleteComponent("stat-tile", true); err == nil || !strings.Contains(err.Error(), "broken.view.json") {
		t.Fatalf("err %v", err)
	}
	if _, known := viewdoc.CurrentProjectComponents()["stat-tile"]; !known {
		t.Fatal("deleted on a guess")
	}
}

func TestABuiltInCannotBeDeleted(t *testing.T) {
	e, _ := deleteFixture(t)
	if err := e.deleteComponent("button", true); err == nil || !strings.Contains(err.Error(), "built into Wails") {
		t.Fatalf("err %v", err)
	}
	e.ShowLibraryCard("button")
	e.Tick()
	e.UI.Layout(e.bounds)
	e.Tick()
	if !e.widgets[libraryCardActions].Hidden {
		t.Fatal("a built-in is offered Delete")
	}
}

func TestDeletingFromTheComponentEditorEndsIt(t *testing.T) {
	e, dir := deleteFixture(t)
	e.editComponentFile("stat-tile")
	e.Tick()
	if err := e.Document.SetPropertyDefault("caption", "Changed"); err != nil {
		t.Fatal(err)
	}
	pressWidget(t, e, componentDelete)
	if !strings.Contains(e.widgets[deleteDialog].Content, "unsaved changes to it go too") {
		t.Fatalf("says %q", e.widgets[deleteDialog].Content)
	}
	pressWidget(t, e, deleteGo)
	if e.component != nil || e.stage != stageDesign {
		t.Fatalf("component %+v stage %q", e.component, e.stage)
	}
	if got := filesIn(t, filepath.Join(dir, viewdoc.ComponentsDir)); len(got) != 0 {
		t.Fatalf("files %v", got)
	}
}

func TestADraftHasNothingToDelete(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if !e.widgets[componentDelete].Hidden {
		t.Fatal("offers to delete a file there is not")
	}
}

func TestLibraryCardOffersEditAndDeleteForAProjectsOwn(t *testing.T) {
	e, _ := deleteFixture(t)
	e.ShowLibraryCard("stat-tile")
	e.Tick()
	if e.widgets[libraryCardActions].Hidden {
		t.Fatal("no Delete on the card")
	}
}

func TestComponentDeleteTool(t *testing.T) {
	e, dir := deleteFixture(t)
	useTile(t, e)
	if _, err := e.InvokeComponentTool(toolDelete, json.RawMessage(`{"name":"stat-tile"}`)); err == nil || !strings.Contains(err.Error(), "1 in notes.view.json") {
		t.Fatalf("err %v", err)
	}
	if _, err := e.InvokeComponentTool(toolDelete, json.RawMessage(`{"name":"button"}`)); err == nil {
		t.Fatal("deleted a built-in")
	}
	if _, err := e.InvokeComponentTool(toolDelete, json.RawMessage(`{"name":"stat-tile","inline_uses":true}`)); err != nil {
		t.Fatal(err)
	}
	if got := filesIn(t, filepath.Join(dir, viewdoc.ComponentsDir)); len(got) != 0 {
		t.Fatalf("files %v", got)
	}
}

func TestEditingAnExposedTextOnTheCanvasChangesItsDefault(t *testing.T) {
	e, dir := deleteFixture(t)
	writeComponent(t, e, dir, "plain", `{"version": 1, "props": [{"name": "said", "default": "Hello"}], "root": {"id": "line", "type": "text", "props": {"text": "{said}"}}}`)
	e.editComponentFile("plain")
	e.Tick()
	e.beginInline("line", "design-hit:line")
	if e.inline == nil || e.widgets[inlineField] != nil && e.inline.original != "Hello" {
		t.Fatalf("inline %+v", e.inline)
	}
	field, _ := e.UI.Lookup(inlineField)
	field.Text = "Goodbye"
	e.finishInline(true, false)
	details, _ := componentDetails(e.Document.Project)
	if details.Props[0].Default != "Goodbye" || e.Document.Node("line").Props["text"] != "{said}" {
		t.Fatalf("%+v, %v", details.Props, e.Document.Node("line").Props)
	}
}

func TestEveryTileIsLaidOutWhereTheFirstRowIs(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	e.Tick()
	room := e.component.tiles.room
	if room.H < tileHeight {
		t.Fatalf("panel %v is too short for this to mean anything", room)
	}
	for row, mode := range []string{"light", "dark"} {
		for column, state := range tileStates {
			at := tileBounds(room, column, row)
			page, ok := e.UI.Lookup(viewdoc.WidgetID("component-tile-" + state.id + "-" + mode))
			if !ok || page.Transform == nil {
				t.Fatalf("%s %s: %+v", state.id, mode, page)
			}
			if top, first := at.Y+page.Flex.Top.Value, tileBounds(room, 0, 0).Y; top != first {
				t.Fatalf("%s %s is laid out from %v, not %v", state.id, mode, top, first)
			}
		}
	}
}

func TestTheCanvasFitsTheComponentOnceTheStageHasSettled(t *testing.T) {
	e, _ := wizardFixture(t)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	e.canvas.SetViewport(flow.Viewport{Zoom: .25})
	e.component.refit = 2
	e.Tick()
	e.Tick()
	if e.component.refit != 0 || !e.canvasFitted {
		t.Fatalf("refit %d fitted %v", e.component.refit, e.canvasFitted)
	}
	if zoom := e.canvas.Viewport().Zoom; zoom <= .25 {
		t.Fatalf("zoom %v", zoom)
	}
}

func TestMakeComponentGoesThroughTheWizardAndStaysInDesign(t *testing.T) {
	e, dir := wizardFixture(t)
	e.wizard.cancel()
	root := e.Document.CurrentWindow().Root
	id, err := e.Document.Add(root.ID, -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	e.Tick()
	e.contextAction(id, quickComponent)
	e.Tick()
	if !e.wizard.open || !strings.Contains(e.widgets[wizardDialog].Text, "Make component") || !e.widgets[wizardBack].Hidden {
		t.Fatalf("dialog %q open %v", e.widgets[wizardDialog].Text, e.wizard.open)
	}
	typeInto(t, e, wizardName, "pay-button")
	pressWidget(t, e, wizardNext)
	if e.wizard.open || e.component != nil || e.stage != stageDesign || e.data.panel != nil {
		t.Fatalf("open %v component %+v stage %q", e.wizard.open, e.component, e.stage)
	}
	if got := e.Document.Node(id).Type; got != "pay-button" {
		t.Fatalf("type %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, viewdoc.ComponentsDir, "pay-button.component.json")); err != nil {
		t.Fatal(err)
	}
}

func TestEscapeIsCancel(t *testing.T) {
	e, _ := wizardFixture(t)
	agents := e.Agents.(*fakeAgents)
	pressWidget(t, e, "wizard:start:"+startAgent)
	pressWidget(t, e, wizardNext)
	pressWidget(t, e, wizardNext)
	if err := e.UI.CloseOverlay(wizardDialog); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.wizard.open || agents.stops != agents.started {
		t.Fatalf("open %v, %d opened and %d closed", e.wizard.open, agents.started, agents.stops)
	}
}

func TestANarrowPanelKeepsRoomForTheTitle(t *testing.T) {
	e, _ := deleteFixture(t)
	e.editComponentFile("stat-tile")
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1060, H: 660})
	e.Tick()
	head := e.widgets[componentHeadBar].Bounds
	if head.W < 80 {
		t.Fatalf("the title has %v", head.W)
	}
	for _, id := range []string{componentDelete, componentBack, componentAgent, componentSave, componentClose} {
		if b := e.widgets[id].Bounds; b.X < head.X+head.W {
			t.Fatalf("%s at %v runs under the title, which ends at %v", id, b.X, head.X+head.W)
		}
	}
}
