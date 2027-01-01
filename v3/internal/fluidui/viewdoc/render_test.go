package viewdoc

import (
	"bytes"
	"encoding/json"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCompilerRejectsCyclesBeforeRendering(t *testing.T) {
	n := &Node{ID: "cyclic", Type: "column"}
	n.Children = []*Node{n}
	if _, _, err := BuildWidgets(&Window{Width: 200, Height: 200, Root: n}, "", true); err == nil {
		t.Fatal("cycle accepted")
	}
}

func TestPreviewTabsSwitchMountedContent(t *testing.T) {
	tabs, err := NewNode("tabs", "tabs")
	if err != nil {
		t.Fatal(err)
	}
	window := &Window{Width: 500, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{tabs}}}
	app := fluidui.NewUI()
	app.MeasureWidget = func(*fluidui.Widget) (float64, float64) { return 100, 24 }
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{UI: app})
	if err != nil {
		t.Fatal(err)
	}
	if err = app.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err = app.Layout(fluidui.Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	target := WidgetID(tabs.Children[1].ID) + "::tab"
	bounds, _ := app.Bounds(target)
	app.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	app.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	for _, info := range app.Inspect() {
		if info.ID == WidgetID(tabs.Children[0].ID) && info.Open {
			t.Fatal("old tab remained open")
		}
		if info.ID == WidgetID(tabs.Children[1].ID) && !info.Open {
			t.Fatal("new tab did not open")
		}
	}
}

func TestImageAssetResolverProducesNativeImage(t *testing.T) {
	bitmap, err := fluidui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 120, 80)))
	if err != nil {
		t.Fatal(err)
	}
	window := &Window{Width: 500, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{{ID: "photo", Type: "image", Props: map[string]any{"src": "images/photo.png", "fit": "contain"}}}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, ResolveImage: func(source string) (*fluidui.Bitmap, error) {
		if source != "images/photo.png" {
			t.Fatalf("incorrect source %s", source)
		}
		return bitmap, nil
	}})
	if err != nil || len(issues) > 0 {
		t.Fatalf("compile: %v %+v", err, issues)
	}
	for _, w := range widgets {
		if w.ID == WidgetID("photo") && (w.Kind != fluidui.ImageKind || w.Image != bitmap || w.ImageFit != fluidui.ImageContain) {
			t.Fatalf("incorrect image widget %+v", w)
		}
	}
}

func TestPreviewSystemInfoUsesSelectedTargetPlatform(t *testing.T) {
	window := &Window{Width: 320, Height: 200, Root: &Node{ID: "page", Type: "page", Props: map[string]any{"padding": "0", "gap": "0"}, Children: []*Node{{ID: "info", Type: "system-info", Props: map[string]any{"fields": []any{"os"}}}}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{TargetPlatform: "windows"})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
	for _, w := range widgets {
		if w.ID == WidgetID("info")+"::field0" {
			if w.Text != "os · windows" {
				t.Fatalf("system info os = %q, want selected target", w.Text)
			}
			return
		}
	}
	t.Fatal("system-info os field was not rendered")
}

func compileFixture(t *testing.T, window *Window, design bool) (*fluidui.UI, []*fluidui.Widget, []Issue) {
	t.Helper()
	widgets, issues, err := BuildWidgets(window, "", design)
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	app.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return max(32, float64(len([]rune(w.Text)))*7+24), 24 }
	if err := app.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: float64(window.Width), H: float64(window.Height)}); err != nil {
		t.Fatal(err)
	}
	return app, widgets, issues
}

func TestEveryCatalogComponentCompilesToNativeTree(t *testing.T) {
	for _, component := range Components() {
		t.Run(component.Type, func(t *testing.T) {
			n, err := NewNode(component.Type, "subject")
			if err != nil {
				t.Fatal(err)
			}
			root := &Node{ID: "page", Type: "page", Children: []*Node{n}}
			if component.Type == "page" {
				root = n
			}
			for _, design := range []bool{true, false} {
				app, _, issues := compileFixture(t, &Window{Width: 800, Height: 900, Root: root}, design)
				for _, issue := range issues {
					if strings.Contains(issue.Message, "No native renderer") || strings.Contains(issue.Message, "Unknown component") {
						t.Fatal(issue)
					}
				}
				for _, w := range app.Inspect() {
					if math.IsNaN(w.Bounds.W) || math.IsNaN(w.Bounds.H) || math.IsInf(w.Bounds.W, 0) || math.IsInf(w.Bounds.H, 0) {
						t.Fatalf("invalid geometry: %+v", w)
					}
				}
			}
		})
	}
}

func TestNativeCompilerPreservesFlowAndRootOffset(t *testing.T) {
	project := NewProject()
	app, widgets, issues := compileFixture(t, project.Windows[0], true)
	if len(issues) != 0 {
		t.Fatalf("default project issues: %+v", issues)
	}
	root := widgets[0]
	if root.Inert || root.Flex.Width != fluidui.Px(640) || root.Flex.Height != fluidui.Px(540) {
		t.Fatalf("root: %+v", root)
	}
	heading, _ := app.Bounds(WidgetID("heading"))
	intro, _ := app.Bounds(WidgetID("intro"))
	card, _ := app.Bounds(WidgetID("preferences"))
	actions, _ := app.Bounds(WidgetID("actions"))
	if heading.X != 32 || heading.Y != 32 || intro.Y < heading.Y+heading.H || card.Y < intro.Y+intro.H || actions.Y < card.Y+card.H {
		t.Fatalf("incorrect flow: heading=%+v intro=%+v card=%+v actions=%+v", heading, intro, card, actions)
	}
	root.Bounds.X, root.Bounds.Y = 40, 64
	other := fluidui.NewUI()
	other.MeasureWidget = app.MeasureWidget
	if err := other.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := other.Layout(fluidui.Rect{W: 1000, H: 800}); err != nil {
		t.Fatal(err)
	}
	if bounds, _ := other.Bounds(root.ID); bounds.X != 40 || bounds.Y != 64 || bounds.W != 640 || bounds.H != 540 {
		t.Fatalf("offset changed: %+v", bounds)
	}
}

func TestNativePreviewControlsAndHiddenDesignNodes(t *testing.T) {
	window := NewProject().Windows[0]
	window.Root.Children[0].Hidden = true
	app, widgets, _ := compileFixture(t, window, false)
	notify := WidgetID("notifications") + "::control"
	bounds, _ := app.Bounds(notify)
	app.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	app.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	for _, w := range app.Inspect() {
		if w.ID == notify && w.Checked {
			t.Fatal("preview switch did not respond")
		}
		if w.ID == WidgetID("heading") && !w.Hidden {
			t.Fatal("runtime hidden node is visible")
		}
	}
	app, widgets, _ = compileFixture(t, window, true)
	for _, w := range widgets {
		if w.ID == WidgetID("heading") && (w.Hidden || w.Opacity == nil || *w.Opacity != .35) {
			t.Fatal("design must preserve a dimmed hidden node")
		}
	}
	bounds, _ = app.Bounds(notify)
	app.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	app.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	for _, w := range app.Inspect() {
		if w.ID == notify && !w.Checked {
			t.Fatal("design control stole input from the editor")
		}
	}
}

func TestNativeGridUsesEqualColumns(t *testing.T) {
	grid := &Node{ID: "grid", Type: "grid", Props: map[string]any{"columns": 2, "gap": "12px"}}
	for _, id := range []string{"a", "b", "c"} {
		grid.Children = append(grid.Children, &Node{ID: id, Type: "button", Props: map[string]any{"label": id, "fullWidth": true}})
	}
	root := &Node{ID: "root", Type: "page", Props: map[string]any{"padding": "0"}, Children: []*Node{grid}}
	app, _, _ := compileFixture(t, &Window{Width: 400, Height: 300, Root: root}, true)
	a, _ := app.Bounds(WidgetID("a"))
	bb, _ := app.Bounds(WidgetID("b"))
	c, _ := app.Bounds(WidgetID("c"))
	if a.Y != bb.Y || math.Abs(a.W-bb.W) > .01 || bb.X < a.X+a.W+11.9 || c.Y <= a.Y || math.Abs(c.W-a.W) > .01 {
		t.Fatalf("grid mismatch: %+v %+v %+v", a, bb, c)
	}
}

func TestNativeStylesAndUnsupportedDocumentContent(t *testing.T) {
	n := &Node{ID: "subject", Type: "column", Style: map[string]string{"width": "50%", "padding": "1rem 8px", "margin": "2px auto", "border": "2px solid #33669980", "border-radius": "12px", "opacity": ".5"}, Children: []*Node{{ID: "unknown", Type: "future-widget"}}}
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{n}}}
	_, widgets, issues := compileFixture(t, window, true)
	var subject *fluidui.Widget
	for _, w := range widgets {
		if w.ID == WidgetID("subject") {
			subject = w
		}
	}
	if subject.Flex.Width != fluidui.Percent(50) || subject.Flex.Padding.Top != 16 || subject.Flex.Padding.Left != 8 || subject.Flex.AutoMargin != fluidui.AutoLeft|fluidui.AutoRight || subject.Surface.Border.Color.A != 128 || subject.Surface.Radius != 12 {
		t.Fatalf("style conversion: %+v %+v", subject.Flex, subject.Surface)
	}
	if len(issues) != 1 || issues[0].NodeID != "unknown" {
		t.Fatalf("unknown component did not produce its diagnostic: %+v", issues)
	}
	if n.Children[0].Type != "future-widget" || n.Style["width"] != "50%" {
		t.Fatal("compiler modified source document")
	}
}

func TestUnsupportedInputAndGridSemanticsAreReportedWithoutChangingSource(t *testing.T) {
	for _, test := range []struct {
		kind       string
		props      map[string]any
		diagnostic string
	}{
		{"grid", map[string]any{"minColumnWidth": "180px"}, "minColumnWidth auto-fit"},
	} {
		t.Run(test.kind+"/"+test.diagnostic, func(t *testing.T) {
			n := &Node{ID: "subject", Type: test.kind, Props: test.props}
			window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{n}}}
			before, err := json.Marshal(window)
			if err != nil {
				t.Fatal(err)
			}
			_, _, issues := compileFixture(t, window, false)
			found := false
			for _, issue := range issues {
				if issue.NodeID == n.ID && strings.Contains(issue.Message, test.diagnostic) {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing diagnostic %q: %+v", test.diagnostic, issues)
			}
			after, err := json.Marshal(window)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("unsupported property was changed in source document")
			}
		})
	}
}

func TestPasswordInputCompilesToMaskedNativeInputWithoutWarning(t *testing.T) {
	n := &Node{ID: "secret", Type: "input", Props: map[string]any{"inputType": "password", "value": "correct horse"}}
	window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{n}}}
	_, widgets, issues := compileFixture(t, window, false)
	for _, w := range widgets {
		if w.ID == WidgetID(n.ID) {
			if !w.Password || w.Text != "correct horse" {
				t.Fatalf("password widget = %+v, want masked presentation with original editable value", w)
			}
			for _, issue := range issues {
				if issue.NodeID == n.ID {
					t.Fatalf("password input should not produce a compatibility warning: %+v", issues)
				}
			}
			return
		}
	}
	t.Fatal("compiled password input not found")
}

func TestOrdinaryInputDefaultsProduceNoCompatibilityWarnings(t *testing.T) {
	window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{{ID: "subject", Type: "input", Props: map[string]any{"readonly": false, "required": false, "inputType": "text", "step": ""}}}}}
	_, _, issues := compileFixture(t, window, false)
	if len(issues) != 0 {
		t.Fatalf("irrelevant compatibility warnings: %+v", issues)
	}
}
