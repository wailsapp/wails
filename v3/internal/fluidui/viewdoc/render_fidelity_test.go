package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// layOutView compiles a page of children with no padding, for the running
// application or, with design, for the canvas, and lays it out with a real text
// measurer. Issues are returned rather than failing, for the tests that look for one.
func layOutView(t *testing.T, width, height int, design bool, children ...*Node) (*fluidui.UI, []Issue) {
	t.Helper()
	view := fluidui.NewUI()
	theme := fluidui.NeutralLight()
	r, err := testrender.New(width, height, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	view.MeasureWidget = r.MeasureWidget
	page := &Node{ID: "page", Type: "page", Props: map[string]any{"padding": "0px"}, Children: children}
	widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: width, Height: height, Root: page}, "", RenderOptions{Theme: &theme, UI: view, Design: design})
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: float64(width), H: float64(height)}); err != nil {
		t.Fatal(err)
	}
	return view, issues
}

// inBothPlaces runs check for the running application and for the canvas, which
// must lay a view out alike.
func inBothPlaces(t *testing.T, check func(t *testing.T, design bool)) {
	for _, design := range []bool{false, true} {
		name := "app"
		if design {
			name = "canvas"
		}
		t.Run(name, func(t *testing.T) { check(t, design) })
	}
}

const longProse = "The quick brown fox jumps over the lazy dog and keeps running across the whole field until evening"

// A tab's panel is as wide as its tabs, so what it holds can fill it, whatever the
// tabs' align (which positioned the panels, and left a short one as narrow as its
// words).
func TestTabPanelsFillTheirTabs(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		for _, align := range []any{nil, "start", "center"} {
			props := map[string]any{}
			if align != nil {
				props["align"] = align
			}
			view, _ := layOutView(t, 400, 600, design, &Node{ID: "tabs", Type: "tabs", Props: props, Children: []*Node{
				{ID: "one", Type: "tab", Props: map[string]any{"label": "One"}, Children: []*Node{
					{ID: "hi", Type: "text", Props: map[string]any{"text": "hi"}},
					{ID: "name", Type: "input", Props: map[string]any{"label": "Name"}},
				}},
				{ID: "two", Type: "tab", Props: map[string]any{"label": "Two"}},
			}})
			tabs, panel, name := bounds(t, view, "tabs"), bounds(t, view, "one"), bounds(t, view, "name")
			if panel.W != tabs.W || name.W != tabs.W {
				t.Errorf("align %v: tabs %+v, panel %+v, input %+v; want the panel and its input as wide as the tabs", align, tabs, panel, name)
			}
		}
	})
}

// A column that grows beside a fixed sidebar takes the rest of the row, and its
// text wraps there rather than pushing past the window.
func TestAGrowingColumnBesideASidebarWrapsItsText(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, _ := layOutView(t, 400, 600, design, &Node{ID: "row", Type: "row", Props: map[string]any{"gap": "10px", "align": "start"}, Children: []*Node{
			{ID: "side", Type: "column", Style: map[string]string{"width": "150px"}, Children: []*Node{{ID: "menu", Type: "text", Props: map[string]any{"text": "Menu"}}}},
			{ID: "main", Type: "column", Style: map[string]string{"flex": "1"}, Children: []*Node{{ID: "prose", Type: "text", Props: map[string]any{"text": longProse}}}},
		}})
		side, main, prose := bounds(t, view, "side"), bounds(t, view, "main"), bounds(t, view, "prose")
		if side.W != 150 || main.X != 160 || main.W != 240 || prose.W != 240 {
			t.Fatalf("side %+v, main %+v, prose %+v; want the column the 240px beside the sidebar", side, main, prose)
		}
		if lineHeight := fluidui.TextLineHeight(14); prose.H < 2*lineHeight {
			t.Fatalf("prose %+v; want it wrapped onto lines", prose)
		}
	})
}

// Text in a row narrows and wraps beside its neighbour, which keeps its own width.
func TestTextInARowWrapsBesideItsNeighbour(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, _ := layOutView(t, 400, 600, design, &Node{ID: "row", Type: "row", Children: []*Node{
			{ID: "prose", Type: "text", Props: map[string]any{"text": longProse}},
			{ID: "save", Type: "button", Props: map[string]any{"label": "Save changes"}},
		}})
		prose, save := bounds(t, view, "prose"), bounds(t, view, "save")
		if save.X+save.W > 400.01 || prose.X+prose.W > save.X || prose.H < 2*fluidui.TextLineHeight(14) {
			t.Fatalf("prose %+v, button %+v; want the text wrapped beside the button, both inside 400px", prose, save)
		}
		// Two long texts share the row.
		view, _ = layOutView(t, 400, 600, design, &Node{ID: "row", Type: "row", Props: map[string]any{"gap": "12px"}, Children: []*Node{
			{ID: "a", Type: "text", Props: map[string]any{"text": longProse}},
			{ID: "b", Type: "text", Props: map[string]any{"text": longProse}},
		}})
		a, b := bounds(t, view, "a"), bounds(t, view, "b")
		if a.W != b.W || b.X+b.W > 400.01 || a.X+a.W > b.X {
			t.Fatalf("a %+v, b %+v; want them to share the row", a, b)
		}
	})
}

// A percentage inside a growing column is of the column's width, not the window's.
func TestAPercentageInAGrowingColumnIsOfTheColumn(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, _ := layOutView(t, 400, 600, design, &Node{ID: "row", Type: "row", Props: map[string]any{"gap": "10px"}, Children: []*Node{
			{ID: "side", Type: "column", Style: map[string]string{"width": "150px"}, Children: []*Node{{ID: "menu", Type: "text", Props: map[string]any{"text": "Menu"}}}},
			{ID: "main", Type: "column", Style: map[string]string{"flex": "1"}, Children: []*Node{{ID: "half", Type: "input", Style: map[string]string{"width": "50%"}}}},
		}})
		if main, half := bounds(t, view, "main"), bounds(t, view, "half"); half.W != main.W/2 {
			t.Fatalf("main %+v, half %+v; want half the column", main, half)
		}
	})
}

// A page's max content width holds what it shows to that width, centred, while
// its title bar still spans the window.
func TestPageMaxWidthCentresItsContent(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		for _, scroll := range []bool{true, false} {
			theme := fluidui.NeutralLight()
			view := fluidui.NewUI()
			r, err := testrender.New(1000, 600, 1, theme)
			if err != nil {
				t.Fatal(err)
			}
			view.MeasureWidget = r.MeasureWidget
			page := &Node{ID: "page", Type: "page", Props: map[string]any{"padding": "0px", "maxWidth": "720px", "scroll": scroll}, Children: []*Node{
				{ID: "bar", Type: "titlebar"},
				{ID: "name", Type: "input", Props: map[string]any{"label": "Name"}},
				{ID: "prose", Type: "text", Props: map[string]any{"text": longProse + " " + longProse}},
			}}
			widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 1000, Height: 600, Root: page}, "", RenderOptions{Theme: &theme, UI: view, Design: design})
			if err != nil || len(issues) > 0 {
				t.Fatalf("%v %+v", err, issues)
			}
			if err := view.AddWidgets(widgets...); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: 1000, H: 600}); err != nil {
				t.Fatal(err)
			}
			name, prose, bar := bounds(t, view, "name"), bounds(t, view, "prose"), bounds(t, view, "bar")
			if name.W != 720 || name.X != 140 || prose.W > 720 || prose.X != 140 {
				t.Fatalf("scroll %v: input %+v, text %+v; want them 720 wide at 140, centred in 1000", scroll, name, prose)
			}
			if bar.W != 1000 {
				t.Fatalf("scroll %v: title bar %+v; want the window's width", scroll, bar)
			}
		}
	})
	// A width that does not read is an issue, and the page keeps its width.
	theme := fluidui.NeutralLight()
	_, issues, err := BuildWidgetsWithOptions(&Window{Width: 1000, Height: 600, Root: &Node{ID: "page", Type: "page", Props: map[string]any{"maxWidth": "wide"}}}, "", RenderOptions{Theme: &theme, UI: fluidui.NewUI()})
	if err != nil || len(issues) != 1 || issues[0].Property != "maxWidth" {
		t.Fatalf("%v %+v; want one issue on maxWidth", err, issues)
	}
	view, _ := layOutView(t, 1000, 600, false, &Node{ID: "name", Type: "input"})
	if bounds(t, view, "name").W != 1000 {
		t.Fatal("a page without a max width did not fill the window")
	}
}

// A right-hand sidebar draws at the end of its row wherever it is placed; a
// left-hand one stays where it is placed.
func TestRightHandSidebarDrawsOnTheRight(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		for _, tc := range []struct {
			side      string
			sideFirst bool
			wantRight bool
		}{{"right", true, true}, {"right", false, true}, {"left", true, false}, {"left", false, true}} {
			bar := &Node{ID: "nav", Type: "sidebar", Props: map[string]any{"side": tc.side, "width": "120px"}, Children: []*Node{{ID: "link", Type: "text", Props: map[string]any{"text": "Home"}}}}
			main := &Node{ID: "main", Type: "column", Style: map[string]string{"flex": "1"}, Children: []*Node{{ID: "body", Type: "text", Props: map[string]any{"text": "Body"}}}}
			children := []*Node{main, bar}
			if tc.sideFirst {
				children = []*Node{bar, main}
			}
			view, _ := layOutView(t, 600, 400, design, &Node{ID: "row", Type: "row", Props: map[string]any{"gap": "0px", "align": "stretch"}, Children: children})
			nav, content := bounds(t, view, "nav"), bounds(t, view, "main")
			if right := nav.X > content.X; right != tc.wantRight || nav.W != 120 || nav.X+nav.W > 600.01 {
				t.Errorf("%s placed first %v: sidebar %+v, content %+v; want it on the right %v", tc.side, tc.sideFirst, nav, content, tc.wantRight)
			}
		}
	})
}

// A view's popover opens against its trigger, sized to what it holds, and flips
// above a trigger at the bottom of the window rather than run off it.
func TestAViewPopoverOpensAgainstItsTrigger(t *testing.T) {
	for _, atBottom := range []bool{false, true} {
		pop := &Node{ID: "pop", Type: "popover", Props: map[string]any{"label": "Filters", "title": "Filters", "open": true}, Children: []*Node{
			{ID: "only", Type: "checkbox", Props: map[string]any{"label": "Only mine"}},
		}}
		children := []*Node{pop}
		if atBottom {
			children = []*Node{{ID: "gap", Type: "spacer", Props: map[string]any{"grow": true}}, pop}
		}
		view, _ := layOutView(t, 800, 600, false, &Node{ID: "col", Type: "column", Style: map[string]string{"height": "600px"}, Children: children})
		trigger := bounds(t, view, "pop::trigger")
		popup, ok := view.Bounds(WidgetID("pop") + "::" + popupPart)
		if !ok {
			t.Fatal("no popup")
		}
		if popup.W != 288 || popup.H <= 0 || popup.H > 300 {
			t.Fatalf("bottom %v: popup %+v; want 288 wide and as tall as its content", atBottom, popup)
		}
		if popup.X < trigger.X-1 || popup.X > trigger.X+trigger.W {
			t.Fatalf("bottom %v: popup %+v, trigger %+v; want it lined up with its trigger", atBottom, popup, trigger)
		}
		below := popup.Y >= trigger.Y+trigger.H
		if below == atBottom || popup.Y < 0 || popup.Y+popup.H > 600.01 {
			t.Fatalf("bottom %v: popup %+v, trigger %+v; want it %s the trigger, inside the window", atBottom, popup, trigger, map[bool]string{false: "below", true: "above"}[atBottom])
		}
	}
}

// A radio group's caption is drawn above its options and names the group for a
// screen reader, which hears the options inside it.
func TestARadioGroupsCaptionNamesTheGroup(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, _ := layOutView(t, 400, 300, design, &Node{ID: "plan", Type: "radio-group", Props: map[string]any{"label": "Plan", "options": []any{"Free", "Pro"}}})
		caption, first := bounds(t, view, "plan::caption"), bounds(t, view, "plan::row0::option0")
		if caption.H == 0 || caption.Y+caption.H > first.Y {
			t.Fatalf("caption %+v, first option %+v; want the caption drawn above the options", caption, first)
		}
		group, radios := fluidui.AccessibilityNode{}, 0
		for _, node := range view.AccessibilityTree() {
			if node.WidgetID == WidgetID("plan") {
				group = node
			}
			if node.Role == fluidui.AccessibilityRadio {
				radios++
			}
		}
		// The canvas keeps its controls to itself, so only the application has radios.
		if want := map[bool]int{false: 2, true: 0}[design]; group.Role != fluidui.AccessibilityRadioGroup || group.Name != "Plan" || radios != want {
			t.Fatalf("group %q %q with %d radios; want a radio group named Plan holding %d", group.Role, group.Name, radios, want)
		}
	})
}

// A column that centres its children keeps a long text inside it, wrapped,
// rather than as wide as its one line.
func TestCentredItemsAreNoWiderThanTheirColumn(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, _ := layOutView(t, 300, 400, design, &Node{ID: "col", Type: "column", Props: map[string]any{"align": "center"}, Children: []*Node{
			{ID: "prose", Type: "text", Props: map[string]any{"text": longProse}},
			{ID: "go", Type: "button", Props: map[string]any{"label": "Go"}},
		}})
		col, prose, button := bounds(t, view, "col"), bounds(t, view, "prose"), bounds(t, view, "go")
		if prose.X < col.X || prose.X+prose.W > col.X+col.W+.01 || prose.H < 2*fluidui.TextLineHeight(14) {
			t.Fatalf("column %+v, text %+v; want the text wrapped inside the column", col, prose)
		}
		if centre := button.X + button.W/2; centre < col.X+col.W/2-1 || centre > col.X+col.W/2+1 || button.W >= col.W {
			t.Fatalf("column %+v, button %+v; want the button at its own width, centred", col, button)
		}
	})
}

// Rows and columns nested deep, as generated and imported views nest them, lay
// out to the window without running away: wails' flex has no shared column
// tracks to recurse through, and this pins that a deep tree still fits.
func TestDeeplyNestedRowsAndColumnsLayOut(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		leaf := &Node{ID: "leaf", Type: "text", Props: map[string]any{"text": longProse}}
		node := leaf
		for i := range 40 {
			kind := "row"
			if i%2 == 1 {
				kind = "column"
			}
			node = &Node{ID: "level" + string(rune('A'+i)), Type: kind, Props: map[string]any{"gap": "0px"}, Style: map[string]string{"flex": "1"}, Children: []*Node{node}}
		}
		view, _ := layOutView(t, 400, 600, design, node)
		if text := bounds(t, view, "leaf"); text.W <= 0 || text.X+text.W > 400.01 || text.H < 2*fluidui.TextLineHeight(14) {
			t.Fatalf("leaf %+v; want it wrapped inside the 400px window", text)
		}
	})
}
