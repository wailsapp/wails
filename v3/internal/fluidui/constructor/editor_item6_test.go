package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestEveryInspectorTabHasAnIcon(t *testing.T) {
	for _, label := range []string{"Properties", "Style", "Motion", "Logic", "Database", "Project", "History", "Analysis"} {
		if inspectorTabIcons[label] == 0 {
			t.Errorf("%s has no icon", label)
		}
	}
}

func TestInspectorTabsAreOneRowAtEverySize(t *testing.T) {
	for _, width := range []float64{1024, 1440} {
		e := editorFixture(t)
		layoutEditor(t, e, fluidui.Rect{W: width, H: 768})
		e.selectNode("heading")
		e.inspectorDirty = true
		e.Tick()
		top, ok := e.UI.Bounds("inspector:tab:Properties")
		if !ok {
			t.Fatal("no tabs")
		}
		last, ok := e.UI.Bounds("inspector:tab:History")
		if !ok {
			t.Fatal("no History")
		}
		if last.Y != top.Y {
			t.Fatalf("at %v History is on row %v, the first on %v", width, last.Y, top.Y)
		}
	}
}

func TestTheTestWorkspaceOpensOnItsNextStep(t *testing.T) {
	e := consoleEditor(t)
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	button := e.widgets[consoleRun]
	if button.Hidden || button.Disabled || !hasWidget(e, consoleEmptyArt) {
		t.Fatalf("the next step: hidden %v, disabled %v", button.Hidden, button.Disabled)
	}
	if !e.widgets["editor:console-copy"].Hidden {
		t.Fatal("Copy with nothing to copy")
	}
	started := false
	e.OnRun = func() { started = true }
	activateInspectorAction(t, e, consoleRun)
	e.Tick()
	if !started {
		t.Fatal("the button did not run")
	}
	running(e, RunJob, "started")
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	if !e.widgets[consoleRun].Hidden {
		t.Fatal("the empty state stayed once something ran")
	}
}

func TestOtherWorkspacesKeepTheirConsole(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDeploy)
	e.Tick()
	if e.console.isEmpty() {
		t.Fatal("Deploy's Console has its own line for this")
	}
}

func TestTheInspectorsHeadingHasRoomUnderThePanelsTab(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	e.Tick()
	panel, _ := e.Workspace.ContentBounds("inspector")
	title, ok := e.UI.Bounds("inspector:title")
	if !ok {
		t.Fatal("no heading")
	}
	if title.Y-panel.Y != inspectorHeadTop {
		t.Fatalf("the heading is %v below the panel's top", title.Y-panel.Y)
	}
	head, _ := e.UI.Bounds(inspectorHeadRoot)
	body, _ := e.UI.Bounds(inspectorBody)
	if body.Y != head.Y+head.H {
		t.Fatalf("a gap of %v under the tabs", body.Y-(head.Y+head.H))
	}
}
