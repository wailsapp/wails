package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func clickLayer(t *testing.T, e *Editor, id string) {
	t.Helper()
	b, ok := e.layerBounds(id)
	if !ok {
		t.Fatalf("no row for %s", id)
	}
	x, y := b.X+b.W-30, b.Y+b.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
}

func layersEditor(t *testing.T) *Editor {
	t.Helper()
	e := editorWith(t,
		&viewdoc.Node{ID: "box", Type: "column", Name: "Box", Children: []*viewdoc.Node{
			{ID: "one", Type: "text", Name: "One", Props: map[string]any{"text": "first"}},
			{ID: "two", Type: "text", Name: "Two", Props: map[string]any{"text": "second"}},
		}},
		&viewdoc.Node{ID: "last", Type: "button", Name: "Last"},
	)
	chooseLibraryView(t, e, "Layers")
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestLayersIsATreeWithItsIndent(t *testing.T) {
	e := layersEditor(t)
	box, ok := e.layerBounds("box")
	if !ok || !layerShown(e, "one") {
		t.Fatal("rows missing")
	}
	row := layerRowOf(t, e, "one")
	if row.Parent != "box" || row.Icon == 0 {
		t.Fatalf("row %+v", row)
	}
	one, _ := e.layerBounds("one")
	if one.Y != box.Y+layerRow {
		t.Fatalf("one at %v under box at %v", one.Y, box.Y)
	}
}

func TestCollapseIsRememberedThroughARebuild(t *testing.T) {
	e := layersEditor(t)
	if err := e.layers.tree.SetExpanded("box", false); err != nil {
		t.Fatal(err)
	}
	e.layers.collapsed[e.layerKey("box")] = true
	if layerShown(e, "one") {
		t.Fatal("still open")
	}
	e.libraryDirty = true
	e.Tick()
	if layerShown(e, "one") {
		t.Fatal("a rebuild reopened it")
	}
}

func TestCollapseIsKeptBetweenSessions(t *testing.T) {
	e := layersEditor(t)
	path := filepath.Join(t.TempDir(), "panels.json")
	e.stagesFile = path
	e.layers.collapsed[e.layerKey("box")] = true
	e.keepStages()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record stageRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(record.Collapsed, e.layerKey("box")) {
		t.Fatalf("kept %v", record.Collapsed)
	}
	next := layersEditor(t)
	next.Path = e.Path
	next.restoreStages(path)
	if !next.layers.collapsed[next.layerKey("box")] {
		t.Fatal("not restored")
	}
}

func TestSelectionFollowsBothWays(t *testing.T) {
	e := layersEditor(t)
	clickLayer(t, e, "two")
	if e.Document.Selected != "two" {
		t.Fatalf("a row chose %q", e.Document.Selected)
	}
	e.selectNode("last")
	e.Tick()
	if got := e.layers.tree.State().Selected; got != "last" {
		t.Fatalf("the tree shows %q", got)
	}
}

func TestSelectingOnTheCanvasOpensWhatItIsIn(t *testing.T) {
	e := layersEditor(t)
	if err := e.layers.tree.SetExpanded("box", false); err != nil {
		t.Fatal(err)
	}
	e.selectNode("two")
	e.Tick()
	if !layerShown(e, "two") {
		t.Fatal("the selection stayed hidden")
	}
}

func TestArrowKeysWalkTheTree(t *testing.T) {
	e := layersEditor(t)
	clickLayer(t, e, "box")
	if !e.UI.FocusWidget(layersTree) {
		t.Fatal("no focus")
	}
	press := func(key fluidui.Key) {
		t.Helper()
		if err := e.UI.KeyDownWithModifiers(key, fluidui.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	press(fluidui.KeyDown)
	if e.Document.Selected != "one" {
		t.Fatalf("down reached %q", e.Document.Selected)
	}
	press(fluidui.KeyLeft)
	if e.Document.Selected != "box" {
		t.Fatalf("left reached %q", e.Document.Selected)
	}
	press(fluidui.KeyLeft)
	if layerShown(e, "one") {
		t.Fatal("left did not close the branch")
	}
	press(fluidui.KeyRight)
	if !layerShown(e, "one") {
		t.Fatal("right did not open the branch")
	}
}

func TestDraggingARowReordersItAndShowsWhere(t *testing.T) {
	e := layersEditor(t)
	from, _ := e.layerBounds("two")
	to, _ := e.layerBounds("one")
	x, startY := from.X+from.W-30, from.Y+from.H/2
	y := to.Y + 3
	e.UI.PointerDown(x, startY)
	e.UI.PointerMove(x, startY-8)
	e.UI.PointerMove(x, y)
	e.Tick()
	if !e.drop.valid {
		t.Fatal("no drop shown over a row")
	}
	e.UI.PointerUp(x, y)
	e.Tick()
	box := e.Document.Node("box")
	if box.Children[0].ID != "two" {
		t.Fatalf("children %v", []string{box.Children[0].ID, box.Children[1].ID})
	}
	if e.drop.valid {
		t.Fatal("the indicator stayed")
	}
}

func TestDraggingARowIntoAContainerReparentsIt(t *testing.T) {
	e := layersEditor(t)
	from, _ := e.layerBounds("last")
	to, _ := e.layerBounds("box")
	x, startY := from.X+from.W-30, from.Y+from.H/2
	y := to.Y + to.H/2
	e.UI.PointerDown(x, startY)
	e.UI.PointerMove(x, startY-8)
	e.UI.PointerMove(x, y)
	e.Tick()
	e.UI.PointerUp(x, y)
	e.Tick()
	if p := e.Document.Parent("last"); p == nil || p.ID != "box" {
		t.Fatalf("parent %+v", p)
	}
}

func TestRowsHaveTheirMenu(t *testing.T) {
	e := layersEditor(t)
	b, _ := e.layerBounds("two")
	options := e.layerMenuOptions(b.X+40, b.Y+b.H/2)
	if e.layers.menu != "two" || len(options) == 0 {
		t.Fatalf("menu for %q: %d options", e.layers.menu, len(options))
	}
	if e.Document.Selected != "two" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
}

func TestSearchShowsTheWayToAMatch(t *testing.T) {
	e := layersEditor(t)
	e.layers.collapsed[e.layerKey("box")] = true
	typeSearch(t, e, "second")
	if !layerShown(e, "two") || !layerShown(e, "box") {
		t.Fatal("a match deep in the tree is lost")
	}
	if layerShown(e, "last") {
		t.Fatal("search kept what does not match")
	}
}
