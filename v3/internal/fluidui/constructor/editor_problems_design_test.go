package constructor

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// designProblemsEditor is a view open in Design, with the Problems panel under the
// canvas, and a component of kind added to its window.
func designProblemsEditor(t *testing.T, kind string, props map[string]any) (*Editor, string) {
	t.Helper()
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 860})
	e.ShowProblems()
	id, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, kind)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(id, "Set up", func(n *viewdoc.Node) {
		for k, v := range props {
			n.Props[k] = v
		}
	}); err != nil {
		t.Fatal(err)
	}
	e.refresh()
	e.Tick()
	e.Tick()
	return e, id
}

// designRow finds the panel's row for the problem about node with code.
func designRow(t *testing.T, e *Editor, node, code string) (string, viewdoc.Problem) {
	t.Helper()
	shown, _ := e.shownDesignProblems()
	for i, p := range shown {
		if p.Node == node && p.Code == code {
			id := fmt.Sprintf("problems:design:%d", i)
			if _, ok := e.UI.Bounds(id + ":go"); !ok {
				t.Fatalf("%s is not on screen", id)
			}
			return id, p
		}
	}
	t.Fatalf("no %s problem about %s in %+v", code, node, shown)
	return "", viewdoc.Problem{}
}

func TestTheDesignHasAProblemsPanelUnderTheCanvas(t *testing.T) {
	e, photo := designProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""})
	if !e.Workspace.Showing(problemsPanel) {
		t.Fatalf("Problems is not showing in Design: %v", showing(e))
	}
	row, problem := designRow(t, e, photo, viewdoc.CodeAccessibleName)
	if problem.Severity != viewdoc.SeverityWarning || problem.Group != viewdoc.GroupAccessibility {
		t.Fatalf("problem %+v", problem)
	}
	if info := editorInfo(e, row+":fix:0"); info.ID == "" || info.Text != "Set its alternative text" {
		t.Fatalf("fix button %+v", info)
	}
	if _, ok := e.UI.Bounds("problems:none"); ok {
		t.Fatal("the panel says there is nothing to fix")
	}
}

// The design's problems are in Code's Problems too, below the code's, where pressing
// one goes to Design with its component selected and the property at fault in front.
func TestPressingADesignProblemSelectsItsComponent(t *testing.T) {
	e, photo := designProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""})
	e.Document.Select(e.Document.CurrentWindow().Root.ID, false)
	e.ShowStage(stageCode)
	e.Tick()
	e.Tick()
	if !e.Workspace.Showing(problemsPanel) {
		t.Fatalf("Code shows %v", showing(e))
	}
	row, _ := designRow(t, e, photo, viewdoc.CodeAccessibleName)
	editorClick(t, e, row+":go")
	if e.Document.Selected != photo {
		t.Fatalf("selected %q, want %q", e.Document.Selected, photo)
	}
	if e.stage != stageDesign {
		t.Fatalf("stage %s", e.stage)
	}
	if got := e.UI.Focused(); got != "property:alt" {
		t.Fatalf("focus is on %q, not the property at fault", got)
	}
}

// A fix that needs words takes the person to the property, which is where they type
// them; one that needs none is applied, as one edit that Undo takes back.
func TestFixesFromTheProblemsPanel(t *testing.T) {
	skipSlow(t)
	e, photo := designProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""})
	revision := e.Document.Revision
	row, _ := designRow(t, e, photo, viewdoc.CodeAccessibleName)
	editorClick(t, e, row+":fix:0")
	if e.Document.Revision != revision || e.Document.Selected != photo || e.UI.Focused() != "property:alt" {
		t.Fatalf("a fix that needs words changed the design or did not go to it: selected %q, focus %q", e.Document.Selected, e.UI.Focused())
	}

	e, heading := designProblemsEditor(t, "heading", map[string]any{"text": "Deep", "level": 4.})
	e.ShowStage(stageCode)
	e.Tick()
	e.Tick()
	row, problem := designRow(t, e, heading, viewdoc.CodeHeadings)
	if problem.Fixes[0].ID != viewdoc.FixSetHeadingLevel {
		t.Fatalf("fixes %+v", problem.Fixes)
	}
	editorClick(t, e, row+":fix:0")
	if level := e.Document.Node(heading).Props["level"]; level == 4. {
		t.Fatalf("level stayed %v; status %q", level, e.Status)
	}
	if !e.Document.CanUndo() || !strings.HasPrefix(e.Document.UndoLabel(), "Make it level") {
		t.Fatalf("undo label %q", e.Document.UndoLabel())
	}
	e.Document.Undo()
	if level := e.Document.Node(heading).Props["level"]; level != 4. {
		t.Fatalf("undo left level %v", level)
	}
}

func TestApplyFixRefusesAStaleProblem(t *testing.T) {
	e, _ := designProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""})
	if _, err := e.ApplyFix(viewdoc.FixRequest{Problem: "accessibility.name:main:gone:1", Fix: viewdoc.FixSetAlt, Value: "x"}); err == nil {
		t.Fatal("a fix for a problem no longer reported was applied")
	}
}

// Notes change nothing, so they wait behind a button until asked for.
func TestNotesAreFoldedUntilAskedFor(t *testing.T) {
	e, _ := designProblemsEditor(t, "text", map[string]any{"text": "Hello"})
	e.DesignProblems()
	note := viewdoc.Problem{ID: "render.note:main:x:1", Code: viewdoc.CodeRenderNote, Severity: viewdoc.SeverityInfo, Group: viewdoc.GroupLayout, Window: "main", Message: "works with less"}
	e.designProblems.found = append(e.designProblems.found, note)
	e.problemsShown = ""
	e.Tick()
	shown, notes := e.shownDesignProblems()
	if notes != 1 || slices.ContainsFunc(shown, func(p viewdoc.Problem) bool { return p.ID == note.ID }) {
		t.Fatalf("notes %d, shown %+v", notes, shown)
	}
	if info := editorInfo(e, "problems:notes"); info.Text != "Show 1 note" {
		t.Fatalf("button %+v", info)
	}
	editorClick(t, e, "problems:notes")
	e.Tick()
	shown, _ = e.shownDesignProblems()
	if !slices.ContainsFunc(shown, func(p viewdoc.Problem) bool { return p.ID == note.ID }) {
		t.Fatalf("the note is still folded: %+v", shown)
	}
	if info := editorInfo(e, "problems:notes"); info.Text != "Hide the notes" {
		t.Fatalf("button %+v", info)
	}
}

// The design is checked only while the panel shows it: a check compiles every window.
func TestTheDesignIsNotCheckedWhileProblemsIsHidden(t *testing.T) {
	e, _ := designProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""})
	if err := e.Workspace.SetVisible(problemsPanel, false); err != nil {
		t.Fatal(err)
	}
	e.designProblems = designProblemsState{}
	if _, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, "image"); err != nil {
		t.Fatal(err)
	}
	e.refresh()
	e.Tick()
	if e.designProblems.checked {
		t.Fatal("the design was checked with Problems hidden")
	}
	e.ShowProblems()
	e.Tick()
	if !e.Workspace.Showing(problemsPanel) || !e.designProblems.checked {
		t.Fatal("ShowProblems did not show and check the design")
	}
}

// What the Logic checks found is in the same list, and goes to its component. (A view
// has no Logic tab: its logic is Go.)
func TestLogicProblemsAreInTheSameList(t *testing.T) {
	e, button := designProblemsEditor(t, "button", map[string]any{"label": "Save"})
	e.LogicIssues = []viewdoc.Issue{{NodeID: button, Message: "Save calls Store, which the model does not have"}}
	e.Tick()
	shown, _ := e.shownDesignProblems()
	i := slices.IndexFunc(shown, func(p viewdoc.Problem) bool { return p.Group == viewdoc.GroupLogic })
	if i != 0 || shown[i].Severity != viewdoc.SeverityError {
		t.Fatalf("logic problem at %d in %+v", i, shown)
	}
	e.Document.Select(e.Document.CurrentWindow().Root.ID, false)
	editorClick(t, e, fmt.Sprintf("problems:design:%d:go", i))
	if e.Document.Selected != button || e.stage != stageDesign {
		t.Fatalf("selected %q in %s", e.Document.Selected, e.stage)
	}
}

// A Design layout saved before Problems was in Design opens as it was.
func TestASavedDesignLayoutKeepsItsPanels(t *testing.T) {
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	e.Tick()
	state := e.Workspace.Snapshot()
	for i := range state.Panels {
		state.Panels[i].Visible = true
	}
	var strip func(n *workspaces.LayoutNode)
	strip = func(n *workspaces.LayoutNode) {
		if n == nil {
			return
		}
		n.Tabs = slices.DeleteFunc(n.Tabs, func(id string) bool { return id == problemsPanel })
		for _, c := range n.Children {
			strip(c)
		}
	}
	strip(state.Root)
	e.ShowStage(stageCode)
	e.stageLayouts[stageDesign] = state
	e.ShowStage(stageDesign)
	e.Tick()
	got := showing(e)
	slices.Sort(got)
	if !slices.Equal(got, []string{"canvas", "inspector", "library"}) {
		t.Fatalf("Design shows %v", got)
	}
}
