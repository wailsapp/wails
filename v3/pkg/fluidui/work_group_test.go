package fluidui

import (
	"testing"
	"time"
)

func workEntry(id string) Element {
	return idNewToolCall(id, ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: ToolCallSucceeded, Quiet: true})
}

func mountWorkGroup(t *testing.T, props WorkGroupProps, entries ...Element) (*UI, *WorkGroup) {
	t.Helper()
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 480, 400, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	var g *WorkGroup
	if err := ui.AddTree(idFlexColumn("root", idNewWorkGroup("work", props, entries...).Into(&g)).Fill()); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 400)
	return ui, g
}

func TestWorkGroupOfOneShowsJustTheEntry(t *testing.T) {
	ui, g := mountWorkGroup(t, WorkGroupProps{Summary: "Ran 1 command"}, workEntry("a"))
	if ui.Visible("work::header") || !ui.Visible("a") {
		t.Fatal("a group of one should show its entry and no summary line")
	}
	if !g.Open() {
		t.Fatal("a group of one reports itself closed while showing its entry")
	}
}

func TestWorkGroupFoldsFromTheSecondEntry(t *testing.T) {
	ui, g := mountWorkGroup(t, WorkGroupProps{Summary: "Running go vet", Active: true}, workEntry("a"))
	if err := g.Append(workEntry("b")); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 400)
	if !ui.Visible("work::header") || ui.Visible("a") || ui.Visible("b") || g.Open() {
		t.Fatal("two entries should fold under the summary line")
	}
	header, _ := ui.Bounds("work::header")
	if header.H < 28 || header.W != 480 {
		t.Fatalf("summary line %+v, want a full-width row at least 28 high", header)
	}
	if g.Len() != 2 {
		t.Fatalf("Len = %d, want 2", g.Len())
	}
	var opened []bool
	g.root.OnEvent = elementValue(OpenChange, func(open bool) { g.open = open; opened = append(opened, open) })
	if err := ui.Focus("work::header"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	layoutAt(t, ui, 480, 400)
	if !g.Open() || !ui.Visible("a") || !ui.Visible("b") || len(opened) != 1 {
		t.Fatalf("Enter did not open the group: open=%v heard=%v", g.Open(), opened)
	}
	if a, _ := ui.Bounds("a"); a.Y <= header.Y {
		t.Fatal("entries should be listed below the summary line")
	}
}

func TestWorkGroupShimmersOnlyWhileActive(t *testing.T) {
	ui, g := mountWorkGroup(t, WorkGroupProps{Summary: "Running go test", Active: true}, workEntry("a"), workEntry("b"))
	label, _ := ui.Lookup("work::summary")
	if !ui.HasPendingTimers() || ui.textEffect(label) == nil {
		t.Fatal("an active group's summary should shimmer")
	}
	g.SetActive(false)
	g.SetSummary("Ran 2 commands")
	ui.Update(time.Second)
	if ui.HasPendingTimers() || ui.textEffect(label) != nil || label.Text != "Ran 2 commands" {
		t.Fatal("a finished group should be still, with its new summary")
	}
	g.SetActive(true)
	g.SetFailed(true)
	if ui.textEffect(label) != nil || label.Tone != ToneDestructive {
		t.Fatal("a failed group should be red and still")
	}
}

func TestWorkGroupSetOpenBeforeItFolds(t *testing.T) {
	ui, g := mountWorkGroup(t, WorkGroupProps{Summary: "Read 2 files"}, workEntry("a"))
	g.SetOpen(true)
	if err := g.Append(workEntry("b")); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 400)
	if !g.Open() || !ui.Visible("b") {
		t.Fatal("a group asked to be open should stay open when it starts to fold")
	}
}

func TestWorkGroupRejectsAnEmptyID(t *testing.T) {
	if err := NewUI().AddTree(idNewWorkGroup("", WorkGroupProps{})); err == nil {
		t.Fatal("accepted a work group with no ID")
	}
}
