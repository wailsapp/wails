package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDocumentHistoryTravelRestoresSelectionAndBranches(t *testing.T) {
	project := viewdoc.NewProject()
	project.Windows = append(project.Windows, &viewdoc.Window{ID: "utility", Name: "Utility", Title: "Utility", Width: 440, Height: 300, Root: &viewdoc.Node{ID: "utility-root", Type: "page"}})
	d, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	initialSelection, initialWindow := d.Selected, d.WindowID
	added, err := d.Add("utility-root", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Update(added, "Rename utility action", func(n *viewdoc.Node) { n.Props["label"] = "Open notes" }); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "history.json")
	if err := d.Save(path); err != nil {
		t.Fatal(err)
	}
	history := d.History()
	if history.Position != 2 || history.Total != 2 || len(history.Past) != 2 || history.Past[0].Label != "Add button" || history.Past[0].Position != 1 || history.Past[1].Label != "Rename utility action" {
		t.Fatalf("past history order/labels are wrong: %+v", history)
	}
	if !d.TravelHistory(0) || d.Selected != initialSelection || d.WindowID != initialWindow || d.Node(added) != nil || !d.Dirty() {
		t.Fatal("jump to beginning did not restore the exact original state")
	}
	history = d.History()
	if history.Position != 0 || history.Total != 2 || len(history.Future) != 2 || history.Future[0].Label != "Add button" || history.Future[1].Label != "Rename utility action" {
		t.Fatalf("redo history order/labels are wrong: %+v", history)
	}
	if !d.TravelHistory(1) || d.Selected != added || d.WindowID != "utility" || d.Node(added).Props["label"] != "Button" {
		t.Fatal("jump to an intermediate state did not restore its window, selection, and project")
	}
	if !d.TravelHistory(2) || d.Node(added).Props["label"] != "Open notes" || d.Dirty() {
		t.Fatal("jump to saved future state did not restore project and dirty checkpoint")
	}
	if d.TravelHistory(3) || d.TravelHistory(-1) || d.TravelHistory(2) {
		t.Fatal("invalid or current position was reported as a history travel")
	}
	if !d.TravelHistory(1) {
		t.Fatal("could not return to branch point")
	}
	if err := d.Update(added, "Branch history", func(n *viewdoc.Node) { n.Props["label"] = "New branch" }); err != nil {
		t.Fatal(err)
	}
	if d.CanRedo() || d.History().Total != 2 || d.History().Position != 2 {
		t.Fatalf("new edit did not discard the abandoned future: %+v", d.History())
	}
}

func TestHistoryInspectorJumpsWithKeyboardAndShowsCurrentPosition(t *testing.T) {
	e := editorFixture(t)
	added, err := e.Document.Add("preferences", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(added, "Rename action", func(n *viewdoc.Node) { n.Props["label"] = "Open notes" }); err != nil {
		t.Fatal(err)
	}
	e.inspectorTab = "History"
	e.inspectorDirty = true
	e.Tick()
	step, ok := e.UI.Lookup("history:step:1")
	if !ok || step.Kind != fluidui.ButtonKind || step.Disabled {
		t.Fatalf("past history step is missing or not keyboard actionable: %+v", step)
	}
	if !e.UI.FocusWidget(step.ID) {
		t.Fatal("history step could not receive keyboard focus")
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if e.Document.History().Position != 1 || e.Document.Node(added).Props["label"] != "Button" {
		t.Fatal("keyboard activation did not travel to the selected history step")
	}
	position, ok := e.UI.Lookup("history:position")
	if !ok || position.Text != "Current position · 1 of 2" {
		t.Fatalf("history view did not identify the current position: %+v", position)
	}
}
