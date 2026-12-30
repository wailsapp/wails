package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func showing(e *Editor) []string {
	var panels []string
	for _, id := range e.panelIDs() {
		if e.Workspace.Showing(id) {
			panels = append(panels, id)
		}
	}
	return panels
}

// A stage shows its own panels and nothing else, which is the whole point of having them.
func TestEachStageHasItsOwnPanels(t *testing.T) {
	e := consoleEditor(t)
	for s, want := range map[stage][]string{
		stageDesign: {"canvas", "inspector", "library"},
		stageCode:   {"code", "files", "problems"},
		stageTest:   {consolePanel},
		stageDeploy: {consolePanel, "deploy", pipelinePanel},
	} {
		e.ShowStage(s)
		e.Tick()
		got := showing(e)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("%s shows %v, want %v", s, got, want)
		}
	}
}

func TestAStageRemembersItsOwnPanels(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	if err := e.Workspace.SetVisible("library", false); err != nil {
		t.Fatal(err)
	}
	e.ShowStage(stageDeploy)
	if !e.Workspace.Showing(deployPanelID) {
		t.Fatal("Deploy lost its panel")
	}
	e.ShowStage(stageDesign)
	if e.Workspace.Showing("library") {
		t.Fatal("the Library came back")
	}
	e.RunMenuCommand("reset")
	if !e.Workspace.Showing("library") {
		t.Fatal("Reset layout did not bring it back")
	}
}

func TestStagesAreKeptBetweenSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panels.json")
	e := consoleEditor(t)
	e.KeepPanelLayout(path)
	e.ShowStage(stageDeploy)
	var record stageRecord
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &record); err != nil || record.Stage != stageDeploy {
		t.Fatalf("record %+v, %v", record, err)
	}
	next := consoleEditor(t)
	next.SetPath(e.Path)
	next.KeepPanelLayout(path)
	if next.stage != stageDeploy || !next.Workspace.Showing(deployPanelID) {
		t.Fatalf("came back in %s", next.stage)
	}
	// Another project, a new one included, starts in Design: the customer's new
	// project opened on Deploy, which had no Run.
	other := consoleEditor(t)
	other.KeepPanelLayout(path)
	if other.stage != stageDesign {
		t.Fatalf("another project came up in %s", other.stage)
	}
	other.ShowStage(stageTest)
	if err := e.SaveProject(e.Path); err != nil {
		t.Fatal(err)
	}
	if err := other.OpenProject(e.Path); err != nil {
		t.Fatal(err)
	}
	if other.stage != stageDeploy {
		t.Fatalf("switching to the project left in Deploy went to %s", other.stage)
	}
}

// The last session ended in Code, and a project with nothing open there starts in Design.
func TestANewProjectDoesNotOpenOnAnEmptyEditor(t *testing.T) {
	folder := t.TempDir()
	layout := filepath.Join(folder, "panels.json")
	first := consoleEditor(t)
	first.KeepPanelLayout(layout)
	first.ShowStage(stageCode)
	if first.stage != stageCode {
		t.Fatalf("in %s", first.stage)
	}

	next := consoleEditor(t)
	next.KeepPanelLayout(layout)
	if next.stage != stageDesign {
		t.Fatalf("nothing can be shown in Code, yet it came back in %s", next.stage)
	}

	project := filepath.Join(folder, "new"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(project, []byte(`{"version":1,"name":"new","windows":[{"id":"main","width":400,"height":300,"root":{"id":"page","type":"page"}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	third := consoleEditor(t)
	third.KeepPanelLayout(layout)
	third.stage = stageCode
	if err := third.OpenProject(project); err != nil {
		t.Fatal(err)
	}
	if third.stage != stageDesign {
		t.Fatalf("opened in %s", third.stage)
	}
}

// With a file to show, the person goes back to what they were doing.
func TestCodeIsRestoredWhenItHasSomethingToShow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panels.json")
	e := consoleEditor(t)
	e.SetCode(&fakeCode{t: t, manifest: &ViewManifest{}, file: FileCode{MethodCode: MethodCode{Source: "package views\n"}}})
	e.KeepPanelLayout(path)
	e.ShowStage(stageCode)
	next := consoleEditor(t)
	next.SetCode(&fakeCode{t: t, manifest: &ViewManifest{}, file: FileCode{MethodCode: MethodCode{Source: "package views\n"}}})
	next.SetPath(e.Path) // the same project: another starts in Design
	next.KeepPanelLayout(path)
	if next.stage != stageCode || next.code.panel == nil {
		t.Fatalf("came back in %s, panel %+v; status %q", next.stage, next.code.panel, next.Status)
	}
}

// An older file holds one arrangement of different panels, which must not get in the way.
func TestAnOlderPanelFileIsLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panels.json")
	old, err := json.Marshal(workspaces.State{Panels: []workspaces.PanelState{{ID: "library", Side: workspaces.Left, Visible: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	e := consoleEditor(t)
	e.KeepPanelLayout(path)
	e.ShowStage(stageDesign)
	if !e.Workspace.Showing("canvas") {
		t.Fatal("no canvas")
	}
}

// Deploy's panels moved. A file from before says where they were, which would keep the
// new form in a band it does not suit.
func TestAnOldDeployArrangementGivesWayToTheNewOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panels.json")
	e := consoleEditor(t)
	e.ShowStage(stageDeploy)
	state := e.Workspace.Snapshot()
	state.Root = &workspaces.LayoutNode{ID: "columns", Sizes: []float64{1}, Children: []*workspaces.LayoutNode{{ID: "center-stack", Vertical: true, Sizes: []float64{7, 4}, Children: []*workspaces.LayoutNode{
		group(deployPanelID), {ID: retiredDeployNode, Sizes: []float64{3, 2}, Children: []*workspaces.LayoutNode{group(pipelinePanel), group(consolePanel)}},
	}}}}
	data, err := json.Marshal(stageRecord{Stage: stageDeploy, Layouts: map[stage]workspaces.State{stageDeploy: state}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	next := consoleEditor(t)
	next.KeepPanelLayout(path)
	next.ShowStage(stageDeploy)
	if layoutHolds(next.Workspace.Snapshot().Root, retiredDeployNode) {
		t.Fatal("the old arrangement came back")
	}
	if !next.Workspace.Showing(deployPanelID) || !next.Workspace.Showing(pipelinePanel) {
		t.Fatal("the panels went with it")
	}
}

func TestShortcutsGoToEveryStageFromAField(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	e.Tick()
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	for _, s := range stages {
		if err := e.UI.KeyDownWithModifiers(s.key, primaryModifier()); err != nil {
			t.Fatal(err)
		}
		if e.stage != s.id {
			t.Fatalf("%s went to %s", s.key, e.stage)
		}
	}
}

func TestAProjectThatCannotRunStaysInDesign(t *testing.T) {
	e := chromeEditor(t)
	e.ShowStage(stageTest)
	if e.stage != stageDesign {
		t.Fatalf("went to %s", e.stage)
	}
	if !editorInfo(e, stageID(stageCode)).Hidden {
		t.Fatal("it offers the stages")
	}
}

// What is going on shows from anywhere, and an error is one press from where it is.
func TestABadgeTellsOfACompileErrorFromAnotherStage(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	running(e, RunJob, "task: [prepare] go build", "views/home.go:12:3: undefined: x")
	e.Tick()
	if e.stage != stageDesign {
		t.Fatalf("the error took the person to %s", e.stage)
	}
	if e.stageBadge(stageCode).A == 0 {
		t.Fatal("no badge on Code")
	}
	if job, _ := e.jobLine(); !strings.Contains(job, "compile") {
		t.Fatalf("the status bar says %q", job)
	}
	if len(e.console.issues) != 1 || e.console.issues[0].line != 12 {
		t.Fatalf("issues %+v", e.console.issues)
	}
}

func TestSelectionIsDrawnOnlyInDesign(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	e.Tick()
	if len(e.hits) == 0 {
		t.Fatal("no hits")
	}
	e.ShowStage(stageTest)
	e.Tick()
	for _, hit := range e.hits {
		if !hit.Hidden {
			t.Fatalf("%s is over the Test stage", hit.ID)
		}
	}
}

// A navbar is only good if it fits at the small size people have.
// A build is stopped from where it was started.
func TestStopIsThereWhileABuildRuns(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDeploy)
	shown := func() bool {
		for _, item := range e.navItems() {
			if item.id == "stop-app" {
				return true
			}
		}
		return false
	}
	if shown() {
		t.Fatal("Stop with nothing to stop")
	}
	running(e, BuildJob)
	if !shown() {
		t.Fatal("no Stop during a build")
	}
}

func TestNavbarFitsEveryStageAtASmallWindow(t *testing.T) {
	e := consoleEditor(t)
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*7.5 + 24, 32 }
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 646})
	for _, s := range stages {
		e.ShowStage(s.id)
		e.Tick()
		var controls []fluidui.Rect
		var names []string
		for id, w := range e.widgets {
			if w == nil || w.Hidden || w.Parent != "" {
				continue
			}
			if strings.HasPrefix(id, "editor:stage:") || id == "editor:window" || slices.Contains(navControls, strings.TrimPrefix(id, "editor:")) {
				if w.Bounds.X < 0 || w.Bounds.X+w.Bounds.W > 1024 {
					t.Fatalf("%s: %s leaves the window: %+v", s.id, id, w.Bounds)
				}
				for i, other := range controls {
					if overlaps(w.Bounds, other) {
						t.Fatalf("%s: %s overlaps %s", s.id, id, names[i])
					}
				}
				controls, names = append(controls, w.Bounds), append(names, id)
			}
		}
	}
}
