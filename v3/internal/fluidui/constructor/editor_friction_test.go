package constructor

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// typeSearch types into the Library's search field as a person does.
func typeSearch(t *testing.T, e *Editor, text string) {
	t.Helper()
	editorClick(t, e, "editor:search")
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	if text == "" {
		e.UI.KeyDown(fluidui.KeyBackspace, false)
	} else {
		e.UI.TextInput(text)
	}
	e.Tick()
}

func TestEachLibraryTabKeepsItsOwnFilter(t *testing.T) {
	e := editorFixture(t)
	typeSearch(t, e, "button")
	if _, ok := e.UI.Lookup("palette:input"); ok {
		t.Fatal("search did not filter the Components tab")
	}
	chooseLibraryView(t, e, "Layers")
	if got := editorInfo(e, "editor:search").Text; got != "" {
		t.Fatalf("the Layers tab shows the Components search %q", got)
	}
	if !layerShown(e, "heading") {
		t.Fatal("the Components search hid a layer")
	}
	typeSearch(t, e, "heading")
	if layerShown(e, "intro") {
		t.Fatal("search did not filter the Layers tab")
	}
	chooseLibraryView(t, e, "Components")
	if got := editorInfo(e, "editor:search").Text; got != "button" {
		t.Fatalf("the Components tab lost its search: %q", got)
	}
	if _, ok := e.UI.Lookup("palette:button"); !ok {
		t.Fatal("the Components filter did not come back with its tab")
	}
	if _, ok := e.UI.Lookup("palette:input"); ok {
		t.Fatal("the Components filter did not apply on return")
	}
	chooseLibraryView(t, e, "Layers")
	if got := editorInfo(e, "editor:search").Text; got != "heading" {
		t.Fatalf("the Layers tab lost its search: %q", got)
	}
}

func layerShown(e *Editor, id string) bool {
	_, ok := e.layerBounds(id)
	return ok
}

func layerRowOf(t *testing.T, e *Editor, id string) fluidui.TreeNode {
	t.Helper()
	nodes, _ := e.layerNodes()
	for _, node := range nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("no layer for %s", id)
	return fluidui.TreeNode{}
}

// layerText reads a row as a person does: its name, and what it shows.
func layerText(t *testing.T, e *Editor, id string) string {
	t.Helper()
	row := layerRowOf(t, e, id)
	return strings.TrimSpace(row.Text + " " + row.Detail)
}

func TestLayersNameWhatEachControlSays(t *testing.T) {
	e := editorWith(t,
		&viewdoc.Node{ID: "plain", Type: "button", Name: "Button", Props: map[string]any{"label": "Button"}},
		&viewdoc.Node{ID: "del", Type: "button", Name: "Button 2", Props: map[string]any{"label": "Delete"}},
		&viewdoc.Node{ID: "long", Type: "text", Name: "Text", Props: map[string]any{"text": "first line\nsecond line"}},
		&viewdoc.Node{ID: "off", Type: "label", Name: "Label", Hidden: true, Locked: true, Props: map[string]any{"text": "Title"}},
		&viewdoc.Node{ID: "empty", Type: "button", Name: "Button 3", Props: map[string]any{"label": "  "}},
		&viewdoc.Node{ID: "box", Type: "row", Name: "Row"},
	)
	chooseLibraryView(t, e, "Layers")
	for id, want := range map[string]string{
		"plain": "Button",
		"del":   "Button 2 Delete",
		"long":  "Text first line second line",
		"off":   "Label Title",
		"empty": "Button 3",
		"box":   "Row",
	} {
		if got := layerText(t, e, id); got != want {
			t.Errorf("%s: layer says %q, want %q", id, got, want)
		}
	}
	if tip := e.layerTooltip("del"); !strings.Contains(tip, "Delete") || !strings.Contains(tip, "Button 2") {
		t.Fatalf("a cut row has no way to its whole text: tooltip %q", tip)
	}
	if off := layerRowOf(t, e, "off"); len(off.Badges) != 2 || !off.Muted {
		t.Fatalf("hidden and locked do not show: %+v", off)
	}
	typeSearch(t, e, "delete")
	if !layerShown(e, "del") {
		t.Fatal("searching Layers does not find what a control says")
	}
	if layerShown(e, "plain") {
		t.Fatal("search kept a control that does not match")
	}
}

// dragTo drags id to x, y with real pointer input, releasing it there.
func dragTo(t *testing.T, e *Editor, id string, x, y float64) {
	t.Helper()
	b, ok := e.UI.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("%s cannot be dragged: %+v", id, b)
	}
	startX, startY := b.X+b.W/2, b.Y+b.H/2
	e.UI.PointerDown(startX, startY)
	e.UI.PointerMove(startX+10, startY)
	e.UI.PointerMove(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
}

func dropFixture(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	e.UI.MeasureWidget = measureFixed
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.refresh()
	e.Tick()
	typeSearch(t, e, "button")
	return e
}

// assertShown fails unless all of the node's hit is inside the canvas.
func assertShown(t *testing.T, e *Editor, id string) {
	t.Helper()
	design, ok := e.UI.Bounds(viewdoc.WidgetID(id))
	if !ok {
		t.Fatalf("%s has no widget", id)
	}
	hit, _ := e.UI.Bounds("design-hit:" + id)
	view, _ := e.UI.Bounds(canvasScroll)
	if hit.H < design.H || hit.W < design.W || hit.Y < view.Y || hit.Y+hit.H > view.Y+view.H {
		t.Fatalf("%s is not all on screen: hit %+v of %+v in %+v", id, hit, design, view)
	}
}

func TestDropAroundThePageLandsAtItsEnd(t *testing.T) {
	skipSlow(t)
	for name, at := range map[string]func(page, view fluidui.Rect) (float64, float64){
		"below":      func(page, view fluidui.Rect) (float64, float64) { return view.X + view.W/2, page.Y + page.H + 30 },
		"left":       func(page, view fluidui.Rect) (float64, float64) { return page.X - 20, page.Y + 100 },
		"right":      func(page, view fluidui.Rect) (float64, float64) { return page.X + page.W + 20, page.Y + 100 },
		"above":      func(page, view fluidui.Rect) (float64, float64) { return page.X + 100, view.Y + 6 },
		"far corner": func(page, view fluidui.Rect) (float64, float64) { return view.X + 4, view.Y + view.H - 4 },
	} {
		t.Run(name, func(t *testing.T) {
			e := dropFixture(t)
			root := e.Document.CurrentWindow().Root
			before := len(root.Children)
			page, _ := e.UI.Bounds("design-hit:page")
			view, _ := e.UI.Bounds(canvasScroll)
			x, y := at(page, view)
			dragTo(t, e, "palette:button", x, y)
			root = e.Document.CurrentWindow().Root
			if len(root.Children) != before+1 {
				t.Fatalf("drop did nothing; status %q", e.Status)
			}
			added := root.Children[before]
			if added.Type != "button" || e.Document.Selected != added.ID {
				t.Fatalf("added %+v, selected %s", added, e.Document.Selected)
			}
			if !strings.Contains(e.Status, "end of the page") {
				t.Fatalf("status %q", e.Status)
			}
			assertShown(t, e, added.ID)
			if editorInfo(e, "property:label").ID == "" {
				t.Fatal("the Inspector does not show the new control")
			}
			editorClick(t, e, "editor:undo")
			if len(e.Document.CurrentWindow().Root.Children) != before {
				t.Fatal("one Undo did not remove it")
			}
		})
	}
}

func TestDraggingAControlOffThePageMovesItToTheEnd(t *testing.T) {
	e := dropFixture(t)
	page, _ := e.UI.Bounds("design-hit:page")
	dragTo(t, e, "design-hit:heading", page.X+page.W/2, page.Y+page.H+30)
	root := e.Document.CurrentWindow().Root
	if last := root.Children[len(root.Children)-1]; last.ID != "heading" {
		t.Fatalf("last child is %s; status %q", last.ID, e.Status)
	}
}

func TestDropsLandWhileTheCanvasScrolls(t *testing.T) {
	e := dropFixture(t)
	e.Document.CurrentWindow().Height = 1600
	e.refresh()
	e.Tick()
	view, _ := e.UI.Bounds(canvasScroll)
	source, _ := e.UI.Bounds("palette:button")
	before := len(e.Document.CurrentWindow().Root.Children)
	started := e.canvas.Viewport()
	startX, startY := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(startX, startY)
	e.UI.PointerMove(startX+10, startY)
	x, y := view.X+view.W/2, view.Y+view.H-8
	for range 8 {
		time.Sleep(10 * time.Millisecond)
		e.UI.PointerMove(x, y)
		e.Tick()
	}
	if after := e.canvas.Viewport(); after.Y >= started.Y {
		t.Fatalf("the canvas did not move under the drag: %+v from %+v", after, started)
	}
	e.UI.PointerUp(x, y)
	e.Tick()
	root := e.Document.CurrentWindow().Root
	if len(root.Children) != before+1 {
		t.Fatalf("drop lost while scrolling; status %q", e.Status)
	}
	assertShown(t, e, e.Document.Selected)
}

func TestNewControlsAreShownOnAPageThatDoesNotScroll(t *testing.T) {
	e := dropFixture(t)
	root := e.Document.CurrentWindow().Root
	e.Document.CurrentWindow().Height = 400
	root.Props["scroll"] = false
	e.refresh()
	e.Tick()
	for range 10 {
		editorClick(t, e, "palette:button")
		assertShown(t, e, e.Document.Selected)
	}
}

func TestPaletteClicksShowTheNewControlOnAScrollingPage(t *testing.T) {
	e := dropFixture(t)
	for range 12 {
		editorClick(t, e, "palette:button")
		assertShown(t, e, e.Document.Selected)
	}
}

func TestADropThatCannotLandSaysWhy(t *testing.T) {
	outside := func(e *Editor) (float64, float64) {
		b, _ := e.UI.Bounds(e.Workspace.ContentID("inspector"))
		return b.X + b.W/2, b.Y + b.H/2
	}
	onCanvas := func(e *Editor) (float64, float64) {
		view, _ := e.UI.Bounds(canvasScroll)
		return view.X + 6, view.Y + view.H - 6
	}
	for name, tc := range map[string]struct {
		setup func(*testing.T, *Editor)
		at    func(*Editor) (float64, float64)
		want  string
	}{
		"off the canvas": {at: outside, want: "drop on the canvas"},
		"locked page": {setup: func(t *testing.T, e *Editor) {
			if err := e.Document.Update("page", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
				t.Fatal(err)
			}
			e.Tick()
		}, at: onCanvas, want: "page is locked"},
		"preview": {setup: func(t *testing.T, e *Editor) {
			editorClick(t, e, "editor:preview")
		}, at: onCanvas, want: "Preview is on"},
	} {
		t.Run(name, func(t *testing.T) {
			e := dropFixture(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			before := len(e.Document.CurrentWindow().Root.Children)
			x, y := tc.at(e)
			dragTo(t, e, "palette:button", x, y)
			if got := len(e.Document.CurrentWindow().Root.Children); got != before {
				t.Fatalf("%d children, was %d", got, before)
			}
			if !strings.Contains(e.Status, tc.want) {
				t.Fatalf("status %q does not say %q", e.Status, tc.want)
			}
		})
	}
}

func TestATabOnlyGoesInTabs(t *testing.T) {
	e := dropFixture(t)
	typeSearch(t, e, "tab")
	if _, ok := e.UI.Lookup("palette:tab"); !ok {
		t.Skip("the Library does not offer a lone tab")
	}
	view, _ := e.UI.Bounds(canvasScroll)
	dragTo(t, e, "palette:tab", view.X+6, view.Y+view.H-6)
	if !strings.Contains(e.Status, "only goes inside tabs") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestACancelledDragSaysNothing(t *testing.T) {
	e := dropFixture(t)
	view, _ := e.UI.Bounds(canvasScroll)
	source, _ := e.UI.Bounds("palette:button")
	e.Status = "ready"
	startX, startY := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(startX, startY)
	e.UI.PointerMove(startX+10, startY)
	e.UI.PointerMove(view.X+view.W/2, view.Y+view.H/2)
	e.UI.KeyDown(fluidui.KeyEscape, false)
	e.UI.PointerUp(view.X+view.W/2, view.Y+view.H/2)
	e.Tick()
	if e.Status != "ready" {
		t.Fatalf("status %q", e.Status)
	}
}

func TestDraggingOverTheEmptyCanvasShowsTheDrop(t *testing.T) {
	e := dropFixture(t)
	view, _ := e.UI.Bounds(canvasScroll)
	source, _ := e.UI.Bounds("palette:button")
	startX, startY := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(startX, startY)
	e.UI.PointerMove(startX+10, startY)
	e.UI.PointerMove(view.X+6, view.Y+view.H-6)
	if !e.drop.valid || e.drop.parent != "page" || !e.drop.inside {
		t.Fatalf("no drop shown: %+v", e.drop)
	}
	e.UI.PointerMove(startX, startY)
	if e.drop.valid {
		t.Fatalf("the drop stayed after the pointer left: %+v", e.drop)
	}
	e.UI.CancelDrag()
}

// listFixture adds a List to an open view with a model, selected.
func listFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _, _ := quickFixture(t)
	typeSearch(t, e, "list")
	editorClick(t, e, "palette:list")
	id := e.Document.Selected
	if e.Document.Node(id).Type != "list" {
		t.Fatalf("selected %s; status %s", id, e.Status)
	}
	return e, id
}

// pickLast opens an Inspector dropdown and chooses its last entry.
func pickLast(t *testing.T, e *Editor, id string) {
	t.Helper()
	revealInspector(t, e, id)
	editorClick(t, e, id)
	e.UI.KeyDown(fluidui.KeyEnd, false)
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
}

// revealInspector scrolls the Inspector so a press reaches id.
func revealInspector(t *testing.T, e *Editor, id string) {
	t.Helper()
	host := e.Workspace.ContentID("inspector")
	if err := e.UI.ScrollTo(host, 0, 0); err != nil {
		t.Fatal(err)
	}
	b, ok := e.UI.Bounds(id)
	if !ok {
		t.Fatalf("missing %s; status %s", id, e.Status)
	}
	view, _ := e.UI.Bounds(host)
	if err := e.UI.ScrollTo(host, 0, b.Y-view.Y-20); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

func TestBindingValueMakesAListSelectableInOneStep(t *testing.T) {
	e, id := listFixture(t)
	pickLast(t, e, "inspector:binding:value")
	node := e.Document.Node(id)
	bindings, _ := node.Bindings()
	if bindings["value"].Source == "" {
		t.Fatalf("value was not bound; status %s", e.Status)
	}
	if node.Props["selectable"] != true {
		t.Fatalf("a bound List stays unselectable: %v", node.Props["selectable"])
	}
	editorClick(t, e, "editor:undo")
	node = e.Document.Node(id)
	bindings, _ = node.Bindings()
	if bindings["value"].Source != "" || node.Props["selectable"] != false {
		t.Fatalf("one Undo left value %q, selectable %v", bindings["value"].Source, node.Props["selectable"])
	}
}

func TestUnbindingValueLeavesSelectableAlone(t *testing.T) {
	e, id := listFixture(t)
	pickLast(t, e, "inspector:binding:value")
	if err := e.Document.SetBinding(id, "value", "", viewdoc.BindingTwoWay); err != nil {
		t.Fatal(err)
	}
	if e.Document.Node(id).Props["selectable"] != true {
		t.Fatal("unbinding took back a setting")
	}
}

func TestWiringChangeOffersValue(t *testing.T) {
	e, id := listFixture(t)
	if _, ok := e.UI.Lookup("inspector:event:change:value"); ok {
		t.Fatal("offered value before change was wired")
	}
	pickLast(t, e, "inspector:event:change")
	if actions, _ := e.Document.Node(id).Events(); actions["change"] == "" {
		t.Fatalf("change was not wired; status %s", e.Status)
	}
	if e.Document.Node(id).Props["selectable"] != true {
		t.Fatal("rows that cannot be picked never raise change")
	}
	revealInspector(t, e, "inspector:event:change:value")
	editorClick(t, e, "inspector:event:change:value")
	e.Tick()
	if !editorInfo(e, quickPopover).Open || !strings.Contains(editorInfo(e, quickTitle).Text, "Bind rows") {
		t.Fatalf("the offer opened nothing: %+v", editorInfo(e, quickTitle))
	}
}

func TestWiringClickOnAButtonTouchesNothingElse(t *testing.T) {
	e, _, _ := quickFixture(t)
	before := e.Document.Node("save").Props["selectable"]
	if err := e.Document.SetEvent("save", "click", "notes.publish"); err != nil {
		t.Fatal(err)
	}
	if e.Document.Node("save").Props["selectable"] != before {
		t.Fatal("only a List has Selectable")
	}
}

func TestListMenuGroupsAndExplainsItsBindings(t *testing.T) {
	e, id := listFixture(t)
	options := e.contextOptions(id)
	var rows []string
	for _, o := range options {
		if o.Kind == fluidui.MenuSeparator {
			rows = append(rows, "-")
			continue
		}
		rows = append(rows, o.Label)
		if o.Value == "properties" {
			break
		}
	}
	want := []string{"On click…", "On change…", "-", "Bind rows (records)…", "Bind selected (the chosen record)…", "Bind items (plain text)…", "Bind value (the chosen text)…", "-", "Bind enabled…", "Bind visible…", "-", "Edit code", "Go to definition", "Edit file", "-", "Edit properties"}
	if strings.Join(rows, "|") != strings.Join(want, "|") {
		t.Fatalf("menu reads\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
	if o, ok := option(e.contextOptions("save"), quickBinding+"label"); !ok || o.Label != "Bind label…" {
		t.Fatalf("a control with one binding has no need of a note: %+v", o)
	}
}

// textRecorder is a GPU that keeps only where text was drawn.
type textRecorder struct {
	uihost.Backend[fluidui.Rect]
	drawn map[string]fluidui.Rect
	mid   map[string]bool
	fills []color.Color
}

func (*textRecorder) Close()            {}
func (*textRecorder) Clear(color.Color) {}
func (*textRecorder) Flush()            {}
func (g *textRecorder) Fill(_ fluidui.Rect, _ float64, ink color.Color) {
	g.fills = append(g.fills, ink)
}
func (*textRecorder) Border(fluidui.Rect, float64, float64, color.Color) {}
func (*textRecorder) Shadow(fluidui.Rect, float64, float64, color.Color) {}
func (*textRecorder) Line([][2]float64, float64, color.Color)            {}
func (*textRecorder) Polygon([][2]float64, color.Color)                  {}
func (*textRecorder) Clip(_ fluidui.Rect, _ float64, draw func())        { draw() }
func (*textRecorder) Opacity(_ float64, draw func())                     { draw() }
func (*textRecorder) Outside(_ fluidui.Rect, _ float64, draw func())     { draw() }
func (*textRecorder) Portal(draw func())                                 { draw() }
func (*textRecorder) Measure(text string, size float64, _ int) (float64, float64) {
	return float64(len(text)) * size / 2, size
}
func (g *textRecorder) Text(b fluidui.Rect, text string, _ float64, _ int, _ color.Color, centered bool, _ float64) {
	g.drawn[text], g.mid[text] = b, centered
}

func TestListRowsStayAtTheStartWhenSelectable(t *testing.T) {
	for name, skin := range map[string]fluidui.Skin{"borealis": borealis.Skin(), "australis": fluidui.DefaultSkin{}} {
		t.Run(name, func(t *testing.T) {
			list := &viewdoc.Node{ID: "l", Type: "list", Props: map[string]any{"selectable": true, "items": []any{"Ann", "Bob"}}}
			view := fluidui.NewUI()
			view.SetSkin(skin)
			theme := fluidui.NeutralLight()
			widgets, issues, err := viewdoc.BuildWidgetsWithOptions(&viewdoc.Window{Width: 400, Height: 300, Root: &viewdoc.Node{ID: "page", Type: "page", Children: []*viewdoc.Node{list}}}, "", viewdoc.RenderOptions{Theme: &theme, UI: view})
			if err != nil || len(issues) > 0 {
				t.Fatal(err, issues)
			}
			if err := view.AddWidgets(widgets...); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
				t.Fatal(err)
			}
			gpu := &textRecorder{drawn: map[string]fluidui.Rect{}, mid: map[string]bool{}}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 400, 300, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			view.Draw(r)
			row, _ := view.Bounds(viewdoc.WidgetID("l") + "::item0")
			text, drawn := gpu.drawn["Ann"]
			if !drawn {
				t.Fatalf("row text was not drawn: %v", gpu.drawn)
			}
			if gpu.mid["Ann"] {
				t.Fatalf("row text is centred in %+v", text)
			}
			if text.X < row.X || text.X > row.X+16 {
				t.Fatalf("row text starts at %v in a row at %v", text.X, row.X)
			}
		})
	}
}

func TestPickerNamesTheOpenViewAndItsFile(t *testing.T) {
	f := followProject(t)
	f.write("billing"+viewdoc.ViewFileSuffix, theirView("Billing"))
	f.settle()
	options := f.e.widgets["editor:window"].Options
	if got := options[0].Label; got != "Main · stats"+viewdoc.ViewFileSuffix {
		t.Fatalf("the open view shows %q", got)
	}
	if got := options[1].Label; got != "Second · stats"+viewdoc.ViewFileSuffix {
		t.Fatalf("its other window shows %q", got)
	}
	if got := options[len(options)-1].Label; got != "billing"+viewdoc.ViewFileSuffix {
		t.Fatalf("the view beside it shows %q", got)
	}
}
