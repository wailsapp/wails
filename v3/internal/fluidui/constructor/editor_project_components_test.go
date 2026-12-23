package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// useComponents installs components for one test: the set is process-wide.
func useComponents(t *testing.T, components viewdoc.ProjectComponents) {
	t.Helper()
	previous := viewdoc.CurrentProjectComponents()
	viewdoc.UseProjectComponents(components)
	t.Cleanup(func() { viewdoc.UseProjectComponents(previous) })
}

// tileEditor opens a view holding a stat-tile with a button in its slot.
func tileEditor(t *testing.T) *Editor {
	t.Helper()
	useComponents(t, tile(t))
	project := viewdoc.NewProject()
	page := project.Windows[0].Root
	page.Children = []*viewdoc.Node{use(t, `{"id":"tile1","type":"stat-tile","props":{"value":"42"},"children":[{"id":"inside","type":"button","props":{"label":"Inside"}},{"id":"finder","type":"search"}]}`)}
	doc, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	return e
}

func TestLibraryOffersProjectComponentsFirst(t *testing.T) {
	e := tileEditor(t)
	project, layout := editorBounds(t, e, "palette:section:project"), editorBounds(t, e, "palette:section:layout")
	if project.Y >= layout.Y {
		t.Fatalf("Project section at %v, Layout at %v", project.Y, layout.Y)
	}
	if _, ok := e.UI.Bounds("palette:stat-tile"); !ok {
		t.Fatal("the component is not offered in a view file")
	}
	viewdoc.UseProjectComponents(viewdoc.ProjectComponents{})
	e.libraryDirty = true
	e.Tick()
	if _, ok := e.UI.Bounds("palette:section:project"); ok {
		t.Fatal("an empty Project section is shown")
	}
}

func TestProjectComponentSpec(t *testing.T) {
	useComponents(t, tile(t))
	spec, _ := viewdoc.Component("stat-tile")
	if !spec.Runtime || !viewdoc.RuntimeSupported("stat-tile") || viewdoc.RuntimeProblem("stat-tile") != "" {
		t.Fatalf("a project component must run: runtime %v, problem %q", spec.Runtime, viewdoc.RuntimeProblem("stat-tile"))
	}
	node, err := viewdoc.NewNode("stat-tile", "tile1")
	if err != nil {
		t.Fatal(err)
	}
	if node.Name != "Stat tile" || node.Props["caption"] != "Total" || node.Props["columns"] != 2. || len(node.Children) != 0 {
		t.Fatalf("new node = %+v", node)
	}
	node.Props["caption"] = "Changed"
	if again, _ := viewdoc.NewNode("stat-tile", "tile2"); again.Props["caption"] != "Total" {
		t.Fatal("a node shares its defaults with the component")
	}
}

func TestDraggingInAProjectComponentAddsAWorkingNode(t *testing.T) {
	e := tileEditor(t)
	source, target := editorBounds(t, e, "palette:stat-tile"), editorBounds(t, e, "design-hit:page")
	x, y := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+10, y)
	e.UI.PointerMove(target.X+target.W-20, target.Y+target.H-20)
	e.UI.PointerUp(target.X+target.W-20, target.Y+target.H-20)
	e.Tick()
	added := e.Document.Node(e.Document.Selected)
	if added == nil || added.Type != "stat-tile" || added.ID == "tile1" {
		t.Fatalf("selected %+v; %s", added, e.Status)
	}
	if strings.Contains(e.Status, "Unknown") {
		t.Fatal(e.Status)
	}
	if _, ok := e.UI.Lookup(viewdoc.WidgetID(added.ID + "/value")); !ok {
		t.Fatal("the canvas did not expand the new component")
	}
	for _, id := range []string{"property:caption", "property:value", "property:columns", "property:tint"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Fatalf("Inspector has no %s", id)
		}
	}
}

func TestInspectorOffersOnlyWhatTheFileCanUse(t *testing.T) {
	e := tileEditor(t)
	e.Document.Select("finder", false)
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("property:clearable"); ok {
		t.Fatal("a view file was offered a property the runtime ignores")
	}
	if _, ok := e.UI.Lookup("property:placeholder"); !ok {
		t.Fatal("a view file lost a real property")
	}
	e.Path = strings.TrimSuffix(e.Path, viewdoc.ViewFileSuffix) + ".json"
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("property:clearable"); !ok {
		t.Fatal("a constructor.json project lost a property")
	}
}

func TestInspectorEditsAProjectComponentProperty(t *testing.T) {
	e := tileEditor(t)
	e.Document.Select("tile1", false)
	e.inspectorDirty = true
	e.Tick()
	field, _ := e.UI.Lookup("property:caption")
	field.OnEvent(fluidui.Event{Type: fluidui.Change, Value: "Sales"})
	e.Tick()
	if inner, ok := e.UI.Lookup(viewdoc.WidgetID("tile1/caption")); !ok || !strings.Contains(inner.Text, "Sales") {
		t.Fatalf("canvas text = %+v, status %s", inner, e.Status)
	}
}

func TestClickingInsideAComponentSelectsTheOuterNode(t *testing.T) {
	e := tileEditor(t)
	// A press anywhere on the inner parts lands on the outer node's hit region.
	for _, inner := range []string{"tile1/value", "tile1/caption", "tile1/open"} {
		e.Document.Select("page", false)
		b := editorBounds(t, e, viewdoc.WidgetID(inner))
		e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
		e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
		e.Tick()
		if e.Document.Selected != "tile1" {
			t.Fatalf("clicking %s selected %q", inner, e.Document.Selected)
		}
	}
	if slices.ContainsFunc(e.hits, func(hit *fluidui.Widget) bool { return strings.Contains(hit.ID, "/") }) {
		t.Fatal("an expanded inner node has its own hit region")
	}
}

func TestClickingANodeInAComponentsSlotSelectsIt(t *testing.T) {
	e := tileEditor(t)
	b := editorBounds(t, e, viewdoc.WidgetID("inside"))
	e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if e.Document.Selected != "inside" {
		t.Fatalf("clicking the slot's button selected %q", e.Document.Selected)
	}
	if _, ok := e.UI.Lookup("property:label"); !ok {
		t.Fatal("Inspector does not show the slot node")
	}
}

func TestParseProjectComponentRejectsNullChildren(t *testing.T) {
	source := `{"version":1,"root":{"id":"r","type":"card","children":[null]}}`
	if _, err := viewdoc.ParseProjectComponent("broken", []byte(source)); err == nil {
		t.Fatal("accepted a null child, which would panic on expansion")
	}
}
