package fluidui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func TestComponentStateMixedControlsAndHistory(t *testing.T) {
	build := func() *UI {
		u := NewUI()
		addWidget(t, u, &Widget{ID: "panel", Kind: FlexKind})
		for _, w := range []*Widget{
			{ID: "editor", Kind: TextareaKind, Text: "original", Bounds: Rect{W: 180, H: 100}},
			{ID: "check", Kind: CheckboxKind}, {ID: "switch", Kind: SwitchKind},
			{ID: "slider", Kind: SliderKind, Min: 0, Max: 100, Step: 1},
			{ID: "select", Kind: SelectKind, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}},
			{ID: "calendar", Kind: CalendarKind, Calendar: &CalendarOptions{}},
			{ID: "disclosure", Kind: CollapsibleKind},
		} {
			w.Parent = "panel"
			addWidget(t, u, w)
		}
		return u
	}
	source, dest := build(), build()
	source.setFocus(source.byID["editor"], true)
	source.TextInput(" one")
	source.TextInput(" two")
	source.Undo("editor")
	_ = source.SetSelection("editor", 5, 2)
	source.byID["check"].Indeterminate = true
	source.byID["switch"].Checked = true
	source.byID["slider"].Value = 73
	source.byID["select"].Choice = "b"
	source.byID["calendar"].Calendar.Selected = []time.Time{time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC)}
	source.byID["disclosure"].Open = true
	state, err := source.CaptureComponentState("panel")
	if err != nil {
		t.Fatal(err)
	}
	actions := 0
	dest.OnEvent = func(Event) { actions++ }
	if err := dest.RestoreComponentState("panel", state); err != nil {
		t.Fatal(err)
	}
	if actions != 0 {
		t.Fatal("restoration emitted application events")
	}
	if !dest.byID["check"].Indeterminate || !dest.byID["switch"].Checked || dest.byID["slider"].Value != 73 || dest.byID["select"].Choice != "b" || !dest.byID["disclosure"].Open {
		t.Fatal("mixed control values were reset")
	}
	if !reflect.DeepEqual(dest.byID["calendar"].Calendar.Selected, source.byID["calendar"].Calendar.Selected) {
		t.Fatal("calendar selection was reset")
	}
	anchor, caret, _ := dest.Selection("editor")
	if anchor != 5 || caret != 2 {
		t.Fatal("directional selection was reset")
	}
	if !dest.Redo("editor") || dest.byID["editor"].Text != "original one two" {
		t.Fatal("redo branch was lost")
	}
	if !dest.Undo("editor") || !dest.Undo("editor") || dest.byID["editor"].Text != "original" {
		t.Fatal("undo history was lost")
	}
	// Reusing a snapshot and editing one restored copy must not mutate another.
	dest.setFocus(dest.byID["editor"], true)
	for range textUndoLimit + 2 {
		dest.TextInput("x")
	}
	other := build()
	if err := other.RestoreComponentState("panel", state); err != nil {
		t.Fatal(err)
	}
	if !other.Undo("editor") || other.byID["editor"].Text != "original" {
		t.Fatal("snapshot shared mutable history")
	}
	if !source.Redo("editor") || source.byID["editor"].Text != "original one two" {
		t.Fatal("destination edited the source history")
	}
}

func TestComponentStateMapAndFlowKeepDestinationResources(t *testing.T) {
	source, original := mapFixture(t)
	defer source.Remove("app")
	original.SetZoom(13)
	state, err := source.CaptureComponentState("map")
	if err != nil {
		t.Fatal(err)
	}
	dest, copy := mapFixture(t)
	defer dest.Remove("app")
	loader := copy.options.Loader
	if err := dest.RestoreComponentState("map", state); err != nil {
		t.Fatal(err)
	}
	if copy.State().Zoom != 13 || copy.options.Loader != loader || copy.options.controller != copy || copy.options.Loader == original.options.Loader {
		t.Fatal("map lost camera or reused source resources")
	}
	flowSource, originalFlow, _, _ := newFlowTest(t, flowTestProps(), 900, 600)
	originalFlow.options.Nodes[0].Position.X = 321
	originalFlow.SetViewport(flow.Viewport{X: 44, Y: 66, Zoom: 1.5})
	state, err = flowSource.CaptureComponentState("workflow")
	if err != nil {
		t.Fatal(err)
	}
	flowDest, copiedFlow, _, _ := newFlowTest(t, flowTestProps(), 500, 400)
	if err := flowDest.RestoreComponentState("workflow", state); err != nil {
		t.Fatal(err)
	}
	if copiedFlow.options.Nodes[0].Position.X != 321 || copiedFlow.State().Viewport != originalFlow.State().Viewport {
		t.Fatal("flow graph or viewport was reset")
	}
	copiedFlow.options.Nodes[0].Position.X = 9
	if originalFlow.options.Nodes[0].Position.X != 321 {
		t.Fatal("flow state aliases the source")
	}
}

func TestComponentStateRichTextPreservesUndo(t *testing.T) {
	source, original := richTextTestEditor(t, RichTextDocument{})
	source.TextInput("one")
	source.TextInput(" two")
	original.Undo()
	state, err := source.CaptureComponentState("rich")
	if err != nil {
		t.Fatal(err)
	}
	dest, copy := richTextTestEditor(t, RichTextDocument{})
	if err := dest.RestoreComponentState("rich", state); err != nil {
		t.Fatal(err)
	}
	if !copy.Redo() || copy.Document().PlainText() != "one two" {
		t.Fatal("rich text redo was lost")
	}
	if !copy.Undo() || !copy.Undo() || copy.Document().PlainText() != "" {
		t.Fatal("rich text undo was lost")
	}
	if original.Document().PlainText() != "one" {
		t.Fatal("rich text aliases its source")
	}
}

func TestComponentStateEditorScrollSurvivesInitialFocusAndReflow(t *testing.T) {
	r, err := newTestRenderer(500, 400, 1, NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	source, editor := textEditFixture(t, TextareaKind, strings.Repeat("a long line of text to reflow\n", 100))
	_ = source.SetSelection(editor.ID, 0, 0)
	source.Draw(r)
	source.Wheel(30, 30, 0, 157)
	state, err := source.CaptureComponentState(editor.ID)
	if err != nil {
		t.Fatal(err)
	}
	dest := NewUI()
	copy := &Widget{ID: "copy", Kind: TextareaKind, Bounds: Rect{W: 170, H: 80}}
	addWidget(t, dest, copy)
	if err := dest.RestoreComponentState(copy.ID, state); err != nil {
		t.Fatal(err)
	}
	dest.setFocus(copy, true)
	dest.Draw(r)
	if copy.textPresentation.scrollY != 157 {
		t.Fatalf("focus/reflow moved scroll to %g", copy.textPresentation.scrollY)
	}
	dest.KeyDown(KeyHome, false)
	dest.Draw(r)
	if copy.textPresentation.scrollY != 0 {
		t.Fatal("explicit navigation failed to reveal caret")
	}
}

func TestComponentStateTreeAndVirtualList(t *testing.T) {
	build := func() (*UI, *TreeView, *VirtualList) {
		u := NewUI()
		addWidget(t, u, &Widget{ID: "panel", Kind: FlexKind})
		tree, err := u.AddTreeView(TreeViewOptions{ID: "tree", Parent: "panel", Nodes: []TreeNode{{ID: "parent", Branch: true}, {ID: "child", Parent: "parent"}}})
		if err != nil {
			t.Fatal(err)
		}
		list, err := u.AddVirtualList(VirtualListOptions{ID: "list", Parent: "panel", Count: 100, Paint: func(*Renderer, int, Rect, VirtualRowState) {}})
		if err != nil {
			t.Fatal(err)
		}
		return u, tree, list
	}
	source, tree, list := build()
	_ = tree.Select("child")
	list.Select(44)
	list.root.ScrollY = 123
	state, err := source.CaptureComponentState("panel")
	if err != nil {
		t.Fatal(err)
	}
	dest, newTree, newList := build()
	if err := dest.RestoreComponentState("panel", state); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(newTree.State(), tree.State()) || newList.Selected() != 44 || newList.root.ScrollY != 123 {
		t.Fatal("compound component state was reset")
	}
	_ = newTree.SetExpanded("parent", false)
	if !tree.expanded["parent"] {
		t.Fatal("tree state aliases the source")
	}
}

type testStateProvider struct {
	value   int
	failure error
}

type testStateElement struct{ testStateProvider }

func (*testStateElement) Measure(ElementConstraints) ElementSize { return ElementSize{40, 40} }
func (*testStateElement) Layout(ElementSize)                     {}
func (*testStateElement) Paint(*Renderer, CustomPaintContext)    {}

func TestComponentStateCustomElementUsesCommonProvider(t *testing.T) {
	source, dest := NewUI(), NewUI()
	original, copy := &testStateElement{}, &testStateElement{}
	original.value = 73
	if err := source.AddTree(idNewCustomElement("dial", original, CustomElementOptions{})); err != nil {
		t.Fatal(err)
	}
	if err := dest.AddTree(idNewCustomElement("dial", copy, CustomElementOptions{})); err != nil {
		t.Fatal(err)
	}
	state, err := source.CaptureComponentState("dial")
	if err != nil {
		t.Fatal(err)
	}
	if err := dest.RestoreComponentState("dial", state); err != nil {
		t.Fatal(err)
	}
	if copy.value != 73 {
		t.Fatal("custom element state was reset")
	}
	copy.value = 10
	if original.value != 73 {
		t.Fatal("custom element retained the source controller")
	}
}

func TestComponentStateTabsAndSplits(t *testing.T) {
	source, _ := tabsFixture(t, nil)
	if err := source.SetTabsValue("tabs", "b"); err != nil {
		t.Fatal(err)
	}
	source.byID["input-a"].Text = "inactive draft"
	state, err := source.CaptureComponentState("tabs")
	if err != nil {
		t.Fatal(err)
	}
	dest, copy := tabsFixture(t, nil)
	if err := dest.RestoreComponentState("tabs", state); err != nil {
		t.Fatal(err)
	}
	if err := dest.Layout(dest.Viewport); err != nil {
		t.Fatal(err)
	}
	if copy.Tabs.Value != "b" || !dest.Visible("input-b") || dest.Visible("input-a") || dest.byID["input-a"].Text != "inactive draft" {
		t.Fatal("nested tab selection or hidden state was reset")
	}
	splitSource, split := resizableFixture(t, nil, 2)
	if err := splitSource.SetResizableLayout("split", map[string]float64{"a": 70, "b": 30}); err != nil {
		t.Fatal(err)
	}
	state, err = splitSource.CaptureComponentState(split.ID)
	if err != nil {
		t.Fatal(err)
	}
	splitDest, splitCopy := resizableFixture(t, nil, 2)
	if err := splitDest.RestoreComponentState(splitCopy.ID, state); err != nil {
		t.Fatal(err)
	}
	if err := splitDest.Layout(splitDest.Viewport); err != nil {
		t.Fatal(err)
	}
	checkPanelShares(t, splitDest, splitCopy, 70, 30)
}

func (s *testStateProvider) CaptureComponentState() (any, error) { return s.value, nil }
func (s *testStateProvider) RestoreComponentState(value any) error {
	s.value = value.(int)
	return s.failure
}

func TestDockComponentStateFailureRollsBack(t *testing.T) {
	source, sourceUI := mountedDockFixture(t)
	dest, destUI := transferDestination(t, "other", false)
	old := sourceUI.byID["editor-text"]
	old.StateProvider = &testStateProvider{value: 42}
	panel := source.panels["editor"]
	panel.Recreate = func(*UI) (DockContent, error) {
		e := idInput("editor-text")
		e.Widget.StateProvider = &testStateProvider{failure: errors.New("cannot restore")}
		return DockContent{Element: e}, nil
	}
	source.panels["editor"] = panel
	layout := source.Layout()
	if err := source.TransferPanels(dest, []string{"editor"}, DockTarget{Index: -1}); err == nil {
		t.Fatal("failed state restoration committed")
	}
	if !reflect.DeepEqual(source.Layout(), layout) || sourceUI.byID[old.ID] != old || destUI.byID[old.ID] != nil || old.StateProvider.(*testStateProvider).value != 42 {
		t.Fatal("rollback damaged the source or leaked a destination")
	}
}

func TestComponentStateRejectsMissingOrChangedChildren(t *testing.T) {
	for _, mode := range []string{"missing", "kind", "provider"} {
		t.Run(mode, func(t *testing.T) {
			source := NewUI()
			addWidget(t, source, &Widget{ID: "root", Kind: FlexKind})
			addWidget(t, source, &Widget{ID: "child", Parent: "root", Kind: InputKind, StateProvider: &testStateProvider{value: 12}})
			state, err := source.CaptureComponentState("root")
			if err != nil {
				t.Fatal(err)
			}
			dest := NewUI()
			addWidget(t, dest, &Widget{ID: "root", Kind: FlexKind})
			if mode != "missing" {
				w := &Widget{ID: "child", Parent: "root", Kind: InputKind}
				if mode == "kind" {
					w.Kind = ButtonKind
				}
				addWidget(t, dest, w)
			}
			if err := dest.RestoreComponentState("root", state); err == nil {
				t.Fatal("incompatible subtree silently lost state")
			}
		})
	}
}
