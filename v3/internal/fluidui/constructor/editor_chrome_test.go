package constructor

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var chromeSizes = []fluidui.Rect{{W: 1440, H: 900}, {W: 1280, H: 800}, {W: 1100, H: 700}, {W: 1060, H: 660}}

func chromeEditor(t *testing.T) *Editor {
	t.Helper()
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func layoutEditor(t *testing.T, e *Editor, bounds fluidui.Rect) {
	t.Helper()
	if err := e.Layout(bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

func editorBounds(t *testing.T, e *Editor, id string) fluidui.Rect {
	t.Helper()
	b, ok := e.UI.Bounds(id)
	if !ok {
		t.Fatalf("%s has no bounds", id)
	}
	return b
}

func toolbarIDs() []string {
	return []string{"window", "theme", "more", "build-app", "run-app"}
}

func TestToolbarClearsWorkspaceAndStatusBar(t *testing.T) {
	e := chromeEditor(t)
	for _, size := range chromeSizes {
		t.Run(fmt.Sprintf("%.0fx%.0f", size.W, size.H), func(t *testing.T) {
			layoutEditor(t, e, size)
			if e.headerHeight > 80 {
				t.Fatalf("toolbar takes %v of a %v window", e.headerHeight, size.H)
			}
			var controls []fluidui.Rect
			for _, id := range toolbarIDs() {
				b := e.widgets["editor:"+id].Bounds
				if b.Y+b.H > e.headerHeight || b.X+b.W > size.W-navInset+.01 || b.X < navInset {
					t.Fatalf("%s %+v leaves the toolbar of a %v header", id, b, e.headerHeight)
				}
				for i, other := range controls {
					if overlaps(b, other) {
						t.Fatalf("%s overlaps %s", id, toolbarIDs()[i])
					}
				}
				controls = append(controls, b)
			}
			for _, panel := range []string{"library", "canvas", "inspector"} {
				b := editorBounds(t, e, e.Workspace.ContentID(panel))
				if b.Y < e.headerHeight {
					t.Fatalf("%s %+v is under the %v header", panel, b, e.headerHeight)
				}
				if bottom := b.Y + b.H; bottom > size.H-workspaceFoot || bottom < size.H-workspaceFoot-12 {
					t.Fatalf("%s ends at %v, not at the foot of a %v window", panel, bottom, size.H)
				}
			}
		})
	}
}

// Preview and Save all are icons, with their names on the widget for tooltips and
// assistive technology. Run keeps its name, as the one thing the bar is for.
func TestTheNavbarActionsAreIconsAndRunIsNot(t *testing.T) {
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	for _, id := range []string{"save"} {
		if got := e.widgets["editor:"+id]; got.Bounds.W != navIcon || got.PaintControl == nil {
			t.Fatalf("%s is %v wide", id, got.Bounds.W)
		}
	}
	run := e.widgets["editor:run-app"]
	if run.Bounds.W <= navIcon || run.Variant != fluidui.Default {
		t.Fatalf("Run is %v wide and %v", run.Bounds.W, run.Variant)
	}
}

// Undo, redo, zoom and preview are the canvas's, in its panel's header, in that order;
// the navbar has none of them.
func TestTheCanvasCommandsAreInItsHeader(t *testing.T) {
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	header := e.Workspace.HeaderID("canvas")
	panel := editorBounds(t, e, e.Workspace.ContentID("canvas"))
	last := 0.
	for _, id := range []string{"undo", "redo", "zoom", "preview"} {
		w := e.widgets["editor:"+id]
		b := editorBounds(t, e, w.ID)
		if w.Parent != header || w.Hidden || b.Y >= panel.Y || b.X < panel.X || b.X < last {
			t.Fatalf("%s is at %v in %q, over a canvas at %v", id, b, w.Parent, panel)
		}
		last = b.X + b.W
	}
}

// Save all's place does not depend on there being anything to save, so nothing moves.
func TestTheBarDoesNotShiftWhenSomethingChanges(t *testing.T) {
	e, _ := unsavedBoth(t)
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	before := map[string]fluidui.Rect{}
	for _, id := range navControls {
		before[id] = e.widgets["editor:"+id].Bounds
	}
	e.saveAll()
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	for _, id := range navControls {
		if got := e.widgets["editor:"+id].Bounds; got != before[id] {
			t.Fatalf("%s moved from %+v to %+v", id, before[id], got)
		}
	}
	if !e.widgets["editor:save"].Disabled {
		t.Fatal("Save all is on with nothing to save")
	}
}

func TestTopBarDiffersByPlatform(t *testing.T) {
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	plain := e.widgets[navLogo].Bounds
	if plain.X != navInset {
		t.Fatalf("the logo is at %v with no traffic lights", plain.X)
	}
	e.SetTopBar(TopBar{Lights: 80, Drag: true, Height: 52})
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	logo := e.widgets[navLogo].Bounds
	if logo.X != 80+navLightsGap {
		t.Fatalf("the logo is at %v beside the traffic lights", logo.X)
	}
	picker := e.widgets["editor:window"].Bounds
	if picker.X < logo.X+logo.W {
		t.Fatalf("the project %+v is on the logo %+v", picker, logo)
	}
	if !e.widgets[topBarStrip].WindowDrag {
		t.Fatal("the bar does not move the window")
	}
	e.SetTopBar(TopBar{Height: 52})
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	if e.widgets[navLogo].Bounds.X != navInset || e.widgets[topBarStrip].WindowDrag {
		t.Fatal("full screen kept room for traffic lights macOS has hidden")
	}
}

func TestTheBarFitsAtTheSmallWindow(t *testing.T) {
	e := chromeEditor(t)
	e.SetTopBar(TopBar{Lights: 80, Drag: true, Height: 52})
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1024, H: 768})
	shown := []fluidui.Rect{e.widgets[navLogo].Bounds}
	if !e.widgets["editor:window"].Hidden {
		shown = append(shown, e.widgets["editor:window"].Bounds)
	}
	if e.stageTabs.W > 0 {
		shown = append(shown, e.stageTabs)
	}
	for _, id := range navControls {
		if w := e.widgets["editor:"+id]; !w.Hidden {
			shown = append(shown, w.Bounds)
		}
	}
	for i, a := range shown {
		if a.X+a.W > 1024 {
			t.Fatalf("%+v is off the window", a)
		}
		for _, b := range shown[i+1:] {
			if overlaps(a, b) {
				t.Fatalf("%+v and %+v overlap", a, b)
			}
		}
	}
	if e.widgets[navLogo].Hidden {
		t.Fatal("no room for the logo at 1024")
	}
}

func inspectorTabBounds(t *testing.T, e *Editor) (tabs []fluidui.Rect) {
	t.Helper()
	for _, entry := range e.UI.Inspect() {
		if strings.HasPrefix(entry.ID, "inspector:tab:") {
			tabs = append(tabs, editorBounds(t, e, entry.ID))
		}
	}
	return tabs
}

func assertTabsFit(t *testing.T, e *Editor, want int) {
	t.Helper()
	tabs := inspectorTabBounds(t, e)
	if len(tabs) != want {
		t.Fatalf("got %d tabs, want %d", len(tabs), want)
	}
	panel := editorBounds(t, e, e.Workspace.ContentID("inspector"))
	for i, tab := range tabs {
		if tab.X < panel.X || tab.X+tab.W > panel.X+panel.W {
			t.Fatalf("tab %d %+v leaves panel %+v", i, tab, panel)
		}
		for _, other := range tabs[:i] {
			if overlaps(tab, other) {
				t.Fatalf("tabs overlap: %+v %+v", tab, other)
			}
		}
	}
}

func TestInspectorTabsNeverOverlap(t *testing.T) {
	e := chromeEditor(t)
	// Labels this wide cannot share one row of the default panel.
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*8 + 18, 30 }
	for _, size := range chromeSizes {
		layoutEditor(t, e, size)
		assertTabsFit(t, e, 7)
		for _, tab := range []string{"Project", "History"} {
			e.inspectorTab = tab
			e.inspectorDirty = true
			e.Tick()
			assertTabsFit(t, e, 7)
		}
		e.inspectorTab = ""
		e.inspectorDirty = true
		e.Tick()
	}
	e.SetProjectAnalysis(&ProjectAnalysis{Directory: "."})
	e.inspectorTab = "Properties"
	e.Tick()
	assertTabsFit(t, e, 8)
}

// The content below the strip must start after however many rows it took.
func TestInspectorFieldsFollowTheTabRows(t *testing.T) {
	e := chromeEditor(t)
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*30 + 18, 30 }
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	bottom := 0.
	for _, tab := range inspectorTabBounds(t, e) {
		bottom = max(bottom, tab.Y+tab.H)
	}
	if label := editorBounds(t, e, "property:$name:label"); label.Y < bottom {
		t.Fatalf("Name label %+v is under tabs ending at %v", label, bottom)
	}
}

// A renderer attached after construction changes every measurement.
// The tabs are icons of one width, so what a word measures does not move them.
func TestInspectorTabsKeepTheirSizeWhenMeasurementArrives(t *testing.T) {
	e := chromeEditor(t)
	before := inspectorTabBounds(t, e)[0].W
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 20, 30 }
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	tabs := inspectorTabBounds(t, e)
	if tabs[0].W != before {
		t.Fatalf("the tabs went from %v to %v wide after measuring", before, tabs[0].W)
	}
	if rows := len(uniqueTops(tabs)); rows != 1 {
		t.Fatalf("tabs on %d rows", rows)
	}
}

func uniqueTops(rects []fluidui.Rect) []float64 {
	var tops []float64
	for _, r := range rects {
		if !slices.Contains(tops, r.Y) {
			tops = append(tops, r.Y)
		}
	}
	return tops
}

// The outline belongs to the canvas: it must never paint over its neighbours.
// Skin motion is on as in the application, because an animated canvas size is
// what used to let the outline escape while the window took its first size.
func TestSelectionOutlineStaysInsideCanvas(t *testing.T) {
	for _, size := range chromeSizes {
		t.Run(fmt.Sprintf("%.0fx%.0f", size.W, size.H), func(t *testing.T) {
			project := viewdoc.NewProject()
			project.Windows[0].Width, project.Windows[0].Height = 1600, 1000
			doc, err := NewDocument(project)
			if err != nil {
				t.Fatal(err)
			}
			e, err := NewEditor(doc, fluidui.NeutralLight())
			if err != nil {
				t.Fatal(err)
			}
			e.UI.UseSkinMotion()
			layoutEditor(t, e, size)
			canvas, ok := e.Workspace.ContentBounds("canvas")
			if !ok {
				t.Fatal("no canvas")
			}
			root := project.Windows[0].Root.ID
			outline := e.canvasHitBounds(root)
			if outline.W <= 0 || outline.H <= 0 {
				t.Fatalf("outline %+v is empty", outline)
			}
			if outline.X < canvas.X-.01 || outline.Y < canvas.Y-.01 || outline.X+outline.W > canvas.X+canvas.W+.01 || outline.Y+outline.H > canvas.Y+canvas.H+.01 {
				t.Fatalf("outline %+v leaves canvas %+v", outline, canvas)
			}
		})
	}
}

// A new window size must not ease the canvas from its old size: the scrollbars
// and clip belong to the size the window has now.
func TestCanvasTakesAWindowSizeAtOnce(t *testing.T) {
	e := chromeEditor(t)
	e.UI.UseSkinMotion()
	layoutEditor(t, e, fluidui.Rect{W: 1100, H: 700})
	canvas, _ := e.Workspace.ContentBounds("canvas")
	if got := editorBounds(t, e, "editor:canvas-scroll"); got.W != canvas.W || got.H != canvas.H {
		t.Fatalf("canvas presents %+v while the panel is %+v", got, canvas)
	}
}

func TestViewFilesRunThroughTheToolbar(t *testing.T) {
	e := chromeEditor(t)
	if e.widgets["editor:run-app"].Hidden {
		t.Fatal("a constructor.json project lost its build controls")
	}
	if _, ok := e.widgets["editor:package-app"]; ok {
		t.Fatal("the navbar has a Package of its own")
	}
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	e.Tick()
	for s, shown := range map[stage][]string{stageDesign: {"undo", "preview", "run-app"}, stageCode: {"run-app"}, stageTest: {"run-app"}, stageDeploy: {"run-app"}} {
		e.ShowStage(s)
		e.Tick()
		for _, id := range shown {
			if editorInfo(e, "editor:"+id).Hidden {
				t.Fatalf("%s hides %s", s, id)
			}
		}
		for _, id := range []string{"undo", "preview", "run-app", "build-app", "stop-app", "show-app"} {
			if !slices.Contains(shown, id) && !editorInfo(e, "editor:"+id).Hidden {
				t.Fatalf("%s shows %s, which is not for here", s, id)
			}
		}
	}
	for _, size := range chromeSizes {
		layoutEditor(t, e, size)
		if e.headerHeight > 80 {
			t.Fatalf("toolbar takes %v of a %v window", e.headerHeight, size.H)
		}
	}
	e.SetPath("constructor.json")
	e.Tick()
	if e.widgets["editor:run-app"].Hidden || e.widgets["editor:run-app"].Bounds.W == 0 {
		t.Fatal("build controls did not return for a constructor.json project")
	}
}

// The Appearance menu starts at System, whatever the desktop is, and marks the choice.
func TestAppearanceMenuStartsAtSystemAndMarksTheChoice(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	style := Style{Light: fluidui.NeutralLight(), Dark: fluidui.NeutralDark()}
	checked := func(e *Editor) []string {
		var on []string
		for _, option := range e.widgets["editor:theme"].Options {
			if option.Checked {
				on = append(on, option.Value)
			}
		}
		return on
	}
	for _, dark := range []bool{false, true} {
		e, err := NewEditorWithStyle(doc, style, dark)
		if err != nil {
			t.Fatal(err)
		}
		if got := checked(e); len(got) != 1 || got[0] != "system" || e.Theme.Dark != dark {
			t.Fatalf("dark desktop %v: checked %v, chrome dark %v", dark, got, e.Theme.Dark)
		}
		for _, choice := range []string{"light", "dark", "system"} {
			e.chooseTheme(choice)
			e.Tick()
			if got := checked(e); len(got) != 1 || got[0] != choice {
				t.Fatalf("dark desktop %v: after %s checked %v", dark, choice, got)
			}
		}
	}
}
