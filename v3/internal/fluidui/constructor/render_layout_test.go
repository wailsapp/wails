package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func editorWith(t *testing.T, nodes ...*viewdoc.Node) *Editor {
	t.Helper()
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	doc.CurrentWindow().Root.Children = nodes
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.Tick()
	return e
}

func tabbedEditor(t *testing.T) *Editor {
	t.Helper()
	// Stretched, because without a renderer a tab's text has no width.
	return editorWith(t, &viewdoc.Node{ID: "tabs", Type: "tabs", Props: map[string]any{"align": "stretch"}, Children: []*viewdoc.Node{
		{ID: "plans", Type: "tab", Props: map[string]any{"label": "Plans"}, Children: []*viewdoc.Node{{ID: "plan", Type: "text", Props: map[string]any{"text": "Pro"}}}},
		{ID: "billing", Type: "tab", Props: map[string]any{"label": "Billing"}, Children: []*viewdoc.Node{{ID: "paid", Type: "text", Props: map[string]any{"text": "Invoice paid"}}}},
	}})
}

func shownPanes(e *Editor) (plans, billing bool) {
	plan, _ := e.UI.Lookup(viewdoc.WidgetID("plans"))
	bill, _ := e.UI.Lookup(viewdoc.WidgetID("billing"))
	return !plan.Hidden, !bill.Hidden
}

func TestDesignCanvasShowsOnlyTheActiveTab(t *testing.T) {
	e := tabbedEditor(t)
	if plans, billing := shownPanes(e); !plans || billing {
		t.Fatalf("plans %v, billing %v; want only plans", plans, billing)
	}
	if _, ok := e.UI.Lookup("design-hit:paid"); ok {
		t.Fatal("content of a hidden tab can still be selected on the canvas")
	}
}

func TestDesignCanvasTabHeaderSelectsTheTab(t *testing.T) {
	e := tabbedEditor(t)
	editorClick(t, e, "design-hit:billing::tab")
	if e.Document.Selected != "billing" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
	e.Tick()
	if plans, billing := shownPanes(e); plans || !billing {
		t.Fatalf("plans %v, billing %v; want only billing", plans, billing)
	}
	if header, _ := e.UI.Lookup(viewdoc.WidgetID("billing") + "::tab"); !header.Checked {
		t.Fatal("the header does not show its tab is active")
	}
	// Its contents can now be edited, and the hidden tab's cannot.
	editorClick(t, e, "design-hit:paid")
	if e.Document.Selected != "paid" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
	if _, ok := e.UI.Lookup("design-hit:plan"); ok {
		t.Fatal("content of the hidden tab can still be selected on the canvas")
	}
	if active := e.Document.Node("tabs").Props["active"]; active != nil {
		t.Fatalf("choosing a tab to edit changed the document: active = %v", active)
	}
}

func TestSelectingHiddenContentShowsItsTab(t *testing.T) {
	e := tabbedEditor(t)
	e.selectNode("paid")
	e.Tick()
	if plans, billing := shownPanes(e); plans || !billing {
		t.Fatalf("plans %v, billing %v; want only billing", plans, billing)
	}
}

func TestDesignCanvasFollowsTheActiveProperty(t *testing.T) {
	e := tabbedEditor(t)
	editorClick(t, e, "design-hit:billing::tab")
	e.selectNode("tabs")
	e.Tick()
	if err := e.Document.Update("tabs", "Set active", func(n *viewdoc.Node) { n.Props["active"] = 0. }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if plans, billing := shownPanes(e); !plans || billing {
		t.Fatalf("plans %v, billing %v; want plans after setting active", plans, billing)
	}
}

func TestSelectingASlideBringsItIntoView(t *testing.T) {
	carousel, err := viewdoc.NewNode("carousel", "c")
	if err != nil {
		t.Fatal(err)
	}
	e := editorWith(t, carousel)
	e.selectNode(carousel.Children[2].ID)
	e.Tick()
	if control, _ := e.UI.Lookup(viewdoc.WidgetID("c") + "::control"); control.Carousel.Index != 2 {
		t.Fatalf("index = %d", control.Carousel.Index)
	}
}
