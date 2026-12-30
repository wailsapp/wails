package fluidui

import (
	"strings"
	"testing"
)

func TestInspectionReportsDetachedGeometryAndAuthoredSource(t *testing.T) {
	ui := NewUI()
	button := idNewButton("action", "", ButtonProps{}).WithFlex(FlexStyle{Width: Px(80), Height: Px(32)}).AtSource()
	root := idNewFlex("root", FlexStyle{Direction: Column, Padding: AllEdges(12)}, button)
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 300, H: 200}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ui.InspectTree("root")
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot) != 2 || snapshot[1].Parent != "root" || snapshot[1].Screen.X != 12 {
		t.Fatalf("inspection %+v", snapshot)
	}
	if !strings.HasSuffix(snapshot[1].Source.File, "inspection_test.go") || snapshot[1].Source.Line == 0 {
		t.Fatal("source is not authored caller")
	}
	if len(snapshot[1].Issues) != 1 || snapshot[1].Issues[0].Code != "accessible-name" {
		t.Fatal("missing actionable diagnostic", snapshot[1].Issues)
	}
	snapshot[1].Flex.Width = Px(999)
	snapshot[0].Children[0] = "corrupt"
	again, _ := ui.InspectElement("action")
	if again.Flex.Width != Px(80) {
		t.Fatal("inspection aliases live layout")
	}
	root.Widget.Hidden = true
	hidden, _ := ui.InspectTree("root")
	if hidden[1].Visible {
		t.Fatal("hidden ancestor not reflected")
	}
	if _, err := ui.InspectElement("missing"); err == nil {
		t.Fatal("accepted stale node")
	}
}
func TestInspectionNeverUsesPasswordValueAsName(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "password", Kind: InputKind, Text: "private-secret", Password: true}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	snapshot, _ := ui.InspectElement("password")
	if snapshot.AccessibleName != "" {
		t.Fatal("password value escaped through inspection")
	}
}

func TestInspectionSourceIdentifiesAuthoredAncestor(t *testing.T) {
	app := NewUI()
	root := idNewFlex("authored", FlexStyle{}, idNewButton("generated-child", "OK", ButtonProps{})).AtSource()
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	snapshot, err := app.InspectElement("generated-child")
	if err != nil || snapshot.SourceOwner != "authored" || snapshot.Source.File != root.Widget.Source.File {
		t.Fatal(snapshot, err)
	}
}
