package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func inspectorFixture(t *testing.T) *Demo {
	t.Helper()
	d := &Demo{UI: fluidui.NewUI(), message: &fluidui.Widget{}}
	d.UI.SetSkin(look.Skin)
	if err := d.UI.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, d.inspectors()).ID("fixture")); err != nil {
		t.Fatal(err)
	}
	if err := d.addInspectors(); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1100, H: 600}); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestInspectorSearchKeepsViewsInSync(t *testing.T) {
	d := inspectorFixture(t)
	s := d.inspector
	if err := d.UI.Focus(s.search.InputID()); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("panel")
	status, _ := d.UI.Lookup("inspector-search::status")
	for _, step := range []struct {
		shift bool
		id    string
		count string
	}{{false, "layers", "2 of 3"}, {true, "artboard", "1 of 3"}, {true, "properties", "3 of 3"}} {
		d.UI.KeyDown(fluidui.KeyEnter, step.shift)
		if s.selected != step.id || s.outline.Selected() != step.id || s.breadcrumbs.Active != step.id || status.Text != step.count {
			t.Fatalf("search views disagree: node=%q outline=%q breadcrumb=%q count=%q", s.selected, s.outline.Selected(), s.breadcrumbs.Active, status.Text)
		}
		n := s.node(step.id)
		if s.box.Width != n.width || s.box.Height != n.height || s.properties.Rows()[0].Name != n.name {
			t.Fatalf("properties and box did not follow %q", step.id)
		}
	}
	if err := d.UI.Focus("inspector-outline"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyHome, false)
	if s.selected != "window" || len(s.breadcrumbs.Items) != 1 {
		t.Fatal("outline keyboard selection did not rebuild the breadcrumb")
	}
	d.UI.KeyDown(fluidui.KeyLeft, false)
	if s.outline.IsExpanded("window") {
		t.Fatal("outline did not collapse")
	}
	if err := d.UI.Focus(s.search.InputID()); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if s.selected != "artboard" || !s.outline.IsExpanded("window") || !s.outline.IsExpanded("workspace") {
		t.Fatal("search did not reveal a match within the collapsed outline")
	}
	if err := d.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("missing node")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	if status.Text != "No matches" || s.selected != "artboard" {
		t.Fatal("empty search result changed selection or retained an old count")
	}
}

func TestInspectorPropertyActionsAndBreadcrumbs(t *testing.T) {
	for _, theme := range []fluidui.Theme{look.Light, look.Dark} {
		name := "light"
		if theme.Dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			d := inspectorFixture(t)
			s := d.inspector
			r, err := testrender.New(1100, 600, 1, theme)
			if err != nil {
				t.Skip(err)
			}
			defer r.Close()
			click := func(b fluidui.Rect, x float64) {
				t.Helper()
				y := b.Y + b.H/2
				d.UI.PointerMove(b.X+x, y)
				d.UI.Draw(r)
				d.UI.PointerDown(b.X+x, y)
				d.UI.PointerUp(b.X+x, y)
				d.UI.Draw(r)
			}
			d.UI.Draw(r)
			click(s.properties.RowBounds("visible"), 10)
			if s.box.Present || s.node("artboard").visible {
				t.Fatal("property checkbox did not hide the selected node's box")
			}
			padding := s.properties.RowBounds("padding")
			click(padding, padding.W-12)
			if s.box.Padding[0] != 20 {
				t.Fatalf("padding action did not update the diagram: %v", s.box.Padding)
			}
			click(s.properties.RowBounds("padding"), 24)
			if s.properties.RowBounds("padding-top").H <= 0 {
				t.Fatal("padding disclosure did not show its edges")
			}
			if err := d.UI.Focus("inspector-outline"); err != nil {
				t.Fatal(err)
			}
			d.UI.KeyDown(fluidui.KeyDown, false)
			if s.selected != "layers" || s.box.Padding[0] != 12 || !s.box.Present {
				t.Fatal("editing artboard properties changed another node")
			}
			d.UI.KeyDown(fluidui.KeyUp, false)
			if s.selected != "artboard" || s.box.Padding[0] != 20 || s.box.Present {
				t.Fatal("node properties were lost after changing selection")
			}
			d.UI.Draw(r)
			header := s.properties.RowBounds("node")
			click(header, header.W-12)
			if s.box.Padding[0] != 16 || !s.box.Present {
				t.Fatal("reset did not restore this node's original properties")
			}
			crumb, _ := d.UI.Bounds("inspector-breadcrumbs")
			click(crumb, 10)
			if s.selected != "window" || s.outline.Selected() != "window" || len(s.breadcrumbs.Items) != 1 {
				t.Fatalf("breadcrumb did not navigate back to the root: selected=%s outline=%s crumbs=%v bounds=%+v", s.selected, s.outline.Selected(), s.breadcrumbs.Items, crumb)
			}
		})
	}
}

func TestInspectorPanesWrapWithoutClipping(t *testing.T) {
	d := inspectorFixture(t)
	for _, width := range []float64{1100, 680, 360, 1100} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 1200}); err != nil {
			t.Fatal(err)
		}
		section, _ := d.UI.Bounds("inspectors")
		var previous fluidui.Rect
		for _, id := range []string{"inspector-outline-pane", "inspector-properties-pane", "inspector-box-pane"} {
			pane, _ := d.UI.Bounds(id)
			if pane.X < section.X || pane.X+pane.W > section.X+section.W || pane.Y+pane.H > section.Y+section.H {
				t.Fatalf("width %.0f: %s overflows section: pane=%+v section=%+v", width, id, pane, section)
			}
			if pane.W < 240 || pane.H < 270 {
				t.Fatalf("width %.0f: inspector pane is too small: %+v", width, pane)
			}
			if previous.W > 0 && pane.Y < previous.Y+previous.H && pane.X < previous.X+previous.W {
				t.Fatalf("width %.0f: inspector panes overlap", width)
			}
			previous = pane
		}
	}
}
