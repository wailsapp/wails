package constructor

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func editorFixture(t *testing.T) *Editor {
	t.Helper()
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(d, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if strings.Contains(e.Status, "requires") || strings.Contains(e.Status, "unsupported widget") {
		t.Fatal(e.Status)
	}
	return e
}
func editorClick(t *testing.T, e *Editor, id string) {
	t.Helper()
	b, ok := e.UI.Bounds(id)
	if !ok {
		t.Fatalf("missing %s; status %s", id, e.Status)
	}
	e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
}
func editorInfo(e *Editor, id string) fluidui.WidgetInfo {
	for _, w := range e.UI.Inspect() {
		if w.ID == id {
			return w
		}
	}
	return fluidui.WidgetInfo{}
}

func TestEditorMountsNativeCanvasAndSelects(t *testing.T) {
	e := editorFixture(t)
	for _, id := range []string{"design:heading", "design-hit:heading", "palette:button", "property:$name"} {
		b, ok := e.UI.Bounds(id)
		if !ok || b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s has invalidbounds %+v (%s)", id, b, e.Status)
		}
	}
	editorClick(t, e, "design-hit:heading")
	if e.Document.Selected != "heading" {
		t.Fatal("canvas selection failed", e.Document.Selected)
	}
	field := editorInfo(e, "property:text")
	if field.ID == "" {
		t.Fatal("selected heading properties missing")
	}
	editorClick(t, e, "property:text")
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("Native heading")
	e.Tick()
	if e.Document.Node("heading").Props["text"] != "Native heading" {
		t.Fatal("inspector did not edit heading", e.Document.Node("heading").Props)
	}
	if !editorInfo(e, "property:text").Focused {
		t.Fatal("typing replaced focused inspector")
	}
	if !strings.Contains(editorInfo(e, "design:heading").Text, "Native heading") {
		t.Fatal("canvas did not recompile", editorInfo(e, "design:heading"))
	}
}

func TestEditorMultiSelectEditsAndDeletesAsOneUndoableAction(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	b, ok := e.UI.Bounds("design-hit:intro")
	if !ok {
		t.Fatal("intro canvas hit target missing")
	}
	e.UI.PointerDownWithModifiers(b.X+b.W/2, b.Y+b.H/2, fluidui.Modifiers{Meta: true})
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if got := e.Document.SelectedIDs(); !reflect.DeepEqual(got, []string{"heading", "intro"}) {
		t.Fatalf("modifier selection = %v", got)
	}
	name := editorInfo(e, "property:$name")
	nameLabel := editorInfo(e, "property:$name:label")
	if name.ID == "" || name.Text != "" || !strings.Contains(nameLabel.Text, "mixed") {
		t.Fatalf("mixed property field missing or not marked mixed: %+v", name)
	}
	editorClick(t, e, "property:$name")
	e.UI.TextInput("Shared name")
	e.Tick()
	if e.Document.Node("heading").Name != "Shared name" || e.Document.Node("intro").Name != "Shared name" {
		t.Fatal("common inspector property was not applied to every selected component")
	}
	editorClick(t, e, "inspector:multi:align:center")
	if e.Document.Node("heading").Style["align-self"] != "center" || e.Document.Node("intro").Style["align-self"] != "center" {
		t.Fatal("alignment was not applied to all selected siblings")
	}
	e.UI.FocusWidget("design-hit:heading")
	e.key(fluidui.KeyD, fluidui.Modifiers{Meta: true})
	e.Tick()
	if len(e.Document.SelectedIDs()) != 2 || e.Document.Node("heading").Name != "Shared name" {
		t.Fatal("group duplicate did not preserve the selected batch")
	}
	duplicated := e.Document.SelectedIDs()
	if e.Document.Node(duplicated[0]) == nil || e.Document.Node(duplicated[1]) == nil {
		t.Fatal("group duplicate IDs are not in the document")
	}
	e.key(fluidui.KeyZ, fluidui.Modifiers{Meta: true})
	e.Tick()
	if e.Document.Node(duplicated[0]) != nil || e.Document.Node(duplicated[1]) != nil {
		t.Fatal("group duplicate did not undo in one step")
	}
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	e.key(fluidui.KeyDelete, fluidui.Modifiers{})
	e.Tick()
	if e.Document.Node("heading") != nil || e.Document.Node("intro") != nil {
		t.Fatal("delete key did not remove the selected sibling set")
	}
	e.key(fluidui.KeyZ, fluidui.Modifiers{Meta: true})
	e.Tick()
	if e.Document.Node("heading") == nil || e.Document.Node("intro") == nil {
		t.Fatal("group delete did not undo in one step")
	}
}

func TestLayerListSupportsModifierMultiSelection(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	clickLayer(t, e, "heading")
	b, ok := e.layerBounds("intro")
	if !ok {
		t.Fatal("intro layer missing")
	}
	e.UI.PointerDownWithModifiers(b.X+b.W/2, b.Y+b.H/2, fluidui.Modifiers{Control: true})
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if got := e.Document.SelectedIDs(); !reflect.DeepEqual(got, []string{"heading", "intro"}) {
		t.Fatalf("layer-list modifier selection = %v", got)
	}
}

func TestMultiInspectorExplainsAlignmentForMixedParents(t *testing.T) {
	e := editorFixture(t)
	e.Document.Select("heading", false)
	e.Document.Select("display-name", true)
	e.inspectorDirty = true
	e.Tick()
	if !editorInfo(e, "inspector:multi:align:center").Disabled {
		t.Fatal("alignment should be disabled for components in different parents")
	}
	if !strings.Contains(editorInfo(e, "inspector:multi:alignment-note").Text, "siblings in one layout container") {
		t.Fatal("unsupported alignment case was not explained")
	}
}

func TestMultiSelectionMoveEarlierAndLaterUsesWholeSiblingBlock(t *testing.T) {
	e := editorFixture(t)
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	e.contextAction("intro", "down")
	if got := childIDs(e.Document.CurrentWindow().Root); !reflect.DeepEqual(got, []string{"preferences", "heading", "intro", "actions"}) {
		t.Fatalf("moving group later from the second selected item yielded %v", got)
	}
	e.contextAction("heading", "up")
	if got := childIDs(e.Document.CurrentWindow().Root); !reflect.DeepEqual(got, []string{"heading", "intro", "preferences", "actions"}) {
		t.Fatalf("moving group earlier from the first selected item yielded %v", got)
	}
}

func TestDraggingSelectedCanvasSiblingsMovesTheGroup(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	e.Tick()
	source, sourceOK := e.layerBounds("heading")
	target, targetOK := e.layerBounds("actions")
	if !sourceOK || !targetOK {
		t.Fatalf("layer bounds source=%+v (%v) target=%+v (%v)", source, sourceOK, target, targetOK)
	}
	x, y := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+8, y)
	state, active := e.UI.DragState()
	if !active {
		t.Fatal("selected component did not start a drag")
	}
	ids := draggedNodeIDs(state.Data)
	if !reflect.DeepEqual(ids, []string{"heading", "intro"}) {
		t.Fatalf("drag payload lost the selected group: %#v", state.Data)
	}
	x, y = target.X+target.W/2, target.Y+target.H*.15
	e.UI.PointerMove(x, y)
	state, active = e.UI.DragState()
	e.UI.PointerUp(x, y)
	e.Tick()
	children := childIDs(e.Document.CurrentWindow().Root)
	if !reflect.DeepEqual(children, []string{"preferences", "heading", "intro", "actions"}) {
		t.Fatalf("group move did not preserve sibling order: %v (%s)", children, e.Status)
	}
}

func TestEditorBuildRunStopActionsAreOptionalAndInvoked(t *testing.T) {
	e := editorFixture(t)
	for _, id := range []string{"editor:build-app", "editor:run-app", "editor:stop-app"} {
		if !e.widgets[id].Disabled {
			t.Fatalf("%s should be disabled until its host action is supplied", id)
		}
	}
	called := map[string]int{}
	e.OnBuild = func() { called["build"]++ }
	e.OnRun = func() { called["run"]++ }
	e.OnStop = func() { called["stop"]++ }
	e.Tick()
	for _, tc := range []struct{ id, action string }{{"editor:build-app", "build"}, {"editor:run-app", "run"}, {"editor:stop-app", "stop"}} {
		if e.widgets[tc.id].Disabled {
			t.Fatalf("%s should be enabled when its host action is supplied", tc.id)
		}
		e.widgets[tc.id].OnEvent(fluidui.Event{Type: fluidui.Click, ID: tc.id})
		if called[tc.action] != 1 {
			t.Fatalf("%s action was not called: %#v", tc.action, called)
		}
	}
}

func TestEditorBuildToolbarWrapsAtMinimumWindowWidth(t *testing.T) {
	e := editorFixture(t)
	if err := e.Layout(fluidui.Rect{W: 640, H: 400}); err != nil {
		t.Fatal(err)
	}
	window, ok := e.UI.Bounds("editor:window")
	if !ok {
		t.Fatal("window selector is missing")
	}
	if window.X < 0 || window.X+window.W > 640 {
		t.Fatalf("window selector exceeds viewport: %+v", window)
	}
	for _, id := range []string{"undo", "redo", "zoom", "preview", "theme", "more", "build-app", "run-app"} {
		bounds, ok := e.UI.Bounds("editor:" + id)
		if !ok || bounds.X < 0 || bounds.X+bounds.W > 640 {
			t.Fatalf("toolbar button %s exceeds viewport: %+v", id, bounds)
		}
		if overlaps(bounds, window) {
			t.Fatalf("toolbar button %s overlaps the window selector: %+v and %+v", id, bounds, window)
		}
	}
}
func TestEditorDragAddRearrangeAndUndo(t *testing.T) {
	e := editorFixture(t)
	e.filter = "button"
	e.libraryDirty = true
	e.Tick()
	source, _ := e.UI.Bounds("palette:button")
	target, _ := e.UI.Bounds("design-hit:page")
	x, y := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+10, y)
	e.UI.PointerMove(target.X+target.W-20, target.Y+target.H/2)
	e.UI.PointerUp(target.X+target.W-20, target.Y+target.H/2)
	e.Tick()
	added := e.Document.Selected
	if added == "page" || e.Document.Node(added).Type != "button" {
		t.Fatalf("drag did not insert button: %s; %s", added, e.Status)
	}
	if p := e.Document.Parent(added); p == nil || p.ID != "page" {
		t.Fatal("drop parent", p)
	}
	e.contextAction(added, "up")
	e.Tick()
	if childIndex(e.Document.CurrentWindow().Root, added) != len(e.Document.CurrentWindow().Root.Children)-2 {
		t.Fatal("reorderfailed")
	}
	editorClick(t, e, "editor:undo")
	editorClick(t, e, "editor:undo")
	if e.Document.Node(added) != nil {
		t.Fatal("undo did not remove newnode")
	}
	editorClick(t, e, "editor:redo")
	if e.Document.Node(added) == nil {
		t.Fatal("redo missing")
	}
}
func TestEditorContextMenuAndPreview(t *testing.T) {
	e := editorFixture(t)
	b, _ := e.UI.Bounds("design-hit:heading")
	e.UI.SecondaryPointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if e.Document.Selected != "heading" {
		t.Fatal("rightclickdidnotselect")
	}
	e.UI.KeyDown(fluidui.KeyDown, false)
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	// Menu action uses the same model transaction as toolbar/layers.
	e.contextAction("heading", "duplicate")
	e.Tick()
	if e.Document.Selected == "heading" {
		t.Fatal("duplicatedselectionmissing")
	}
	editorClick(t, e, "editor:preview")
	if !e.Preview || len(e.hits) != 0 {
		t.Fatal("preview retaineddesigninput")
	}
	if fmt.Sprint(e.Status) == "" {
		t.Fatal("statusmissing")
	}
}

func TestEditorWorkspaceResizePreservesEditingFocus(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	editorClick(t, e, "property:text")
	before := editorInfo(e, "property:text")
	if !before.Focused {
		t.Fatal("focus setup")
	}
	if err := e.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if !editorInfo(e, "property:text").Focused {
		t.Fatal("workspace resize replaced focused editor")
	}
	e.UI.TextInput("!")
	e.Tick()
	if !strings.Contains(fmt.Sprint(e.Document.Node("heading").Props["text"]), "!") {
		t.Fatal("editing lost after resize")
	}
}

func TestEditorKeyboardShortcutsPreserveTextEditing(t *testing.T) {
	e := editorFixture(t)
	e.Path = filepath.Join(t.TempDir(), "constructor.json")
	editorClick(t, e, "design-hit:heading")
	e.UI.KeyDownWithModifiers(fluidui.KeyD, fluidui.Modifiers{Meta: true})
	e.Tick()
	copyID := e.Document.Selected
	if copyID == "heading" {
		t.Fatal("keyboardduplicatefailed")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyZ, fluidui.Modifiers{Meta: true})
	e.Tick()
	if e.Document.Node(copyID) != nil {
		t.Fatal("keyboardundofailed")
	}
	editorClick(t, e, "property:text")
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("Saved from keyboard")
	e.Tick()
	e.UI.KeyDownWithModifiers(fluidui.KeyS, fluidui.Modifiers{Meta: true})
	e.Tick()
	saved, err := Load(e.Path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Node("heading").Props["text"] != "Saved from keyboard" {
		t.Fatal("save shortcutfailed")
	}
	e.UI.KeyDownWithModifiers(fluidui.KeyZ, fluidui.Modifiers{Meta: true})
	e.Tick()
	if e.Document.Node(copyID) != nil {
		t.Fatal("text undo invoked document redo")
	}
}

func TestEditorStyleFieldsUsePrototypeCSSKeys(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	editorClick(t, e, "inspector:tab:Style")
	// Scroll the inspector so the native field can actually receive pointer input.
	b, _ := e.UI.Bounds("style:font-size")
	host := inspectorBody
	view, _ := e.UI.Bounds(host)
	if err := e.UI.ScrollTo(host, 0, b.Y-view.Y-20); err != nil {
		t.Fatal(err)
	}
	editorClick(t, e, "style:font-size::input")
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("28px")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if e.Document.Node("heading").Style["font-size"] != "28px" {
		t.Fatal("style value not saved")
	}
	if e.canvasNodes[viewdoc.WidgetID("heading")].Size != 28 {
		t.Fatal("native font size did not change")
	}
	if err := e.Workspace.SetVisible("inspector", false); err != nil {
		t.Fatal(err)
	}
	e.contextAction("heading", "properties")
	e.Tick()
	if e.inspectorTab != "Properties" || editorInfo(e, e.Workspace.ContentID("inspector")).Hidden {
		t.Fatal("Edit properties did not reveal inspector")
	}
}
func TestEditorLayerSelectionRevealsOffscreenCanvasAtZoom(t *testing.T) {
	e := editorFixture(t)
	if err := e.Layout(fluidui.Rect{W: 1060, H: 660}); err != nil {
		t.Fatal(err)
	}
	e.setCanvasZoom(1.25)
	e.Tick()
	e.selectNode("save")
	e.Tick()
	node, _ := e.UI.Bounds(viewdoc.WidgetID("save"))
	view, _ := e.UI.Bounds("editor:canvas-scroll")
	if node.X+node.W > view.X+view.W+1 || node.Y+node.H > view.Y+view.H+1 {
		t.Fatalf("selected node stayed offcanvas: %+v viewport %+v", node, view)
	}
}
