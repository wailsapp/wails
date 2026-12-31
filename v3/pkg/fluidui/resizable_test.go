package fluidui

import (
	"math"
	"testing"
)

func resizableFixture(t *testing.T, options *ResizableOptions, count int) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "split", Kind: ResizableKind, Bounds: Rect{20, 30, 601, 301}, Resizable: options}
	addWidget(t, ui, w)
	for i := 0; i < count; i++ {
		id := string(rune('a' + i))
		addWidget(t, ui, &Widget{ID: id, Parent: w.ID, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, AlignItems: AlignStart, Padding: AllEdges(12)}})
		addWidget(t, ui, &Widget{ID: id + "-input", Parent: id, Kind: InputKind, Text: "retained", Bounds: Rect{W: 100, H: 36}})
	}
	layoutAt(t, ui, 800, 500)
	return ui, w
}

func checkPanelShares(t *testing.T, ui *UI, w *Widget, expected ...float64) {
	t.Helper()
	actual, err := ui.ResizableLayout(w.ID)
	if err != nil || len(actual) != len(expected) {
		t.Fatalf("layout=%+v error=%v", actual, err)
	}
	for i, value := range expected {
		if math.Abs(actual[i].Size-value) > 1e-6 {
			t.Fatalf("panel%d size=%v expected=%v; layout=%+v", i, actual[i].Size, value, actual)
		}
	}
}

func dragSeparator(t *testing.T, ui *UI, w *Widget, index int, delta float64) {
	t.Helper()
	b, _ := ui.Bounds(resizableHandleID(w, index))
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerDown(x, y)
	if ui.resizableDrag == nil {
		t.Fatal("separator did not capture pointer")
	}
	if w.Resizable.Vertical {
		y += delta
	} else {
		x += delta
	}
	ui.PointerMove(x, y)
	ui.PointerUp(x, y)
}

func TestResizableDefaultPanelsPointerEventsAndResizeRatios(t *testing.T) {
	ui, w := resizableFixture(t, nil, 2)
	checkPanelShares(t, ui, w, 50, 50)
	checkRect(t, ui, "a", Rect{20, 30, 300, 301})
	checkRect(t, ui, "b", Rect{321, 30, 300, 301})
	var changes, commits [][]ResizablePanelSize
	ui.OnEvent = func(e Event) {
		if e.ID == w.ID {
			if e.Type == Change {
				changes = append(changes, e.Value.([]ResizablePanelSize))
			}
			if e.Type == Commit {
				commits = append(commits, e.Value.([]ResizablePanelSize))
			}
		}
	}
	dragSeparator(t, ui, w, 0, 60)
	checkPanelShares(t, ui, w, 60, 40)
	if len(changes) != 1 || len(commits) != 1 {
		t.Fatalf("changes=%d commits=%d", len(changes), len(commits))
	}
	changes[0][0].Size = 1
	checkPanelShares(t, ui, w, 60, 40)
	for _, width := range []float64{1201, 401, 801} {
		w.Bounds.W = width
		layoutAt(t, ui, 1400, 500)
		checkPanelShares(t, ui, w, 60, 40)
		if got := ui.byID["a"].Bounds.W; math.Abs(got-(width-1)*.6) > 1e-7 {
			t.Fatalf("window resize changed ratio: %v", got)
		}
		if ui.byID["a-input"].Text != "retained" {
			t.Fatal("resizing replaced arbitrary panel content")
		}
	}
}

func TestResizableConstraintsPropagateBeyondAdjacentPanels(t *testing.T) {
	ui, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{
		"a": {Size: 30, MinSize: 10, MaxSize: 70}, "b": {Size: 30, MinSize: 20}, "c": {Size: 40, MinSize: 20},
	}}, 3)
	checkPanelShares(t, ui, w, 30, 30, 40)
	dragSeparator(t, ui, w, 0, resizableExtent(w, 3)*.3)
	checkPanelShares(t, ui, w, 60, 20, 20)
	dragSeparator(t, ui, w, 0, 500)
	checkPanelShares(t, ui, w, 60, 20, 20)
	ui.setFocus(ui.byID[resizableHandleID(w, 0)], true)
	ui.KeyDown(KeyHome, false)
	checkPanelShares(t, ui, w, 10, 70, 20)
	ui.KeyDown(KeyEnd, false)
	checkPanelShares(t, ui, w, 60, 20, 20)
}

func TestResizableVerticalKeyboardAndEditorInput(t *testing.T) {
	ui, w := resizableFixture(t, &ResizableOptions{Vertical: true, KeyboardStep: 10}, 2)
	checkRect(t, ui, "a", Rect{20, 30, 601, 150})
	checkRect(t, ui, "b", Rect{20, 181, 601, 150})
	ui.setFocus(ui.byID[resizableHandleID(w, 0)], true)
	ui.KeyDown(KeyDown, false)
	checkPanelShares(t, ui, w, 60, 40)
	ui.KeyDown(KeyRight, false)
	checkPanelShares(t, ui, w, 60, 40)
	ui.KeyDown(KeyUp, false)
	checkPanelShares(t, ui, w, 50, 50)
	dragSeparator(t, ui, w, 0, 30)
	checkPanelShares(t, ui, w, 60, 40)
	input := ui.byID["a-input"]
	ui.setFocus(input, true)
	ui.KeyDown(KeyLeft, false)
	if input.cursor != len([]rune(input.Text))-1 {
		t.Fatal("separator stole arrow key from text editor")
	}
	checkPanelShares(t, ui, w, 60, 40)
}

func TestResizableCancellationAndDisabledAncestor(t *testing.T) {
	ui, w := resizableFixture(t, nil, 2)
	b, _ := ui.Bounds(resizableHandleID(w, 0))
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerDown(x, y)
	ui.PointerMove(x+90, y)
	checkPanelShares(t, ui, w, 65, 35)
	ui.KeyDown(KeyEscape, false)
	checkPanelShares(t, ui, w, 50, 50)
	ui.PointerUp(x+90, y)
	checkPanelShares(t, ui, w, 50, 50)
	ui.PointerDown(x, y)
	ui.PointerMove(x+120, y)
	ui.CancelPointer()
	checkPanelShares(t, ui, w, 50, 50)
	w.Disabled = true
	ui.PointerDown(x, y)
	ui.PointerMove(x+100, y)
	ui.PointerUp(x+100, y)
	checkPanelShares(t, ui, w, 50, 50)
	w.Disabled = false
	ui.PointerDown(x, y)
	ui.PointerMove(x+60, y)
	w.Disabled = true
	ui.PointerMove(x+120, y)
	if ui.resizableDrag != nil {
		t.Fatal("disabled ancestor retained separator capture")
	}
	checkPanelShares(t, ui, w, 50, 50)
}

func TestResizableCollapseSnapRestoreAndFocus(t *testing.T) {
	ui, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{"a": {Size: 30, MinSize: 20, Collapsible: true}, "b": {Size: 70}}}, 2)
	dragSeparator(t, ui, w, 0, -600*.19)
	checkPanelShares(t, ui, w, 20, 80)
	ui.setFocus(ui.byID[resizableHandleID(w, 0)], true)
	ui.KeyDown(KeyLeft, false)
	checkPanelShares(t, ui, w, 0, 100)
	if ui.available(ui.byID["a-input"]) {
		t.Fatal("zero-size panel descendants remain interactive")
	}
	ui.KeyDown(KeyEnter, false)
	checkPanelShares(t, ui, w, 20, 80)
	_ = ui.SetResizableLayout(w.ID, map[string]float64{"a": 35, "b": 65})
	ui.setFocus(ui.byID["a-input"], true)
	if err := ui.CollapsePanel(w.ID, "a"); err != nil {
		t.Fatal(err)
	}
	checkPanelShares(t, ui, w, 0, 100)
	if ui.focused != resizableHandleID(w, 0) {
		t.Fatalf("collapsed content kept focus: %q", ui.focused)
	}
	if err := ui.ExpandPanel(w.ID, "a"); err != nil {
		t.Fatal(err)
	}
	checkPanelShares(t, ui, w, 35, 65)
}

func TestResizableClipsChildHitTestingButKeepsPortals(t *testing.T) {
	ui, w := resizableFixture(t, nil, 2)
	input := ui.byID["a-input"]
	input.Bounds = Rect{250, 10, 200, 36}
	if ui.pointVisible(input, ui.worldBounds(input).X+100, ui.worldBounds(input).Y+10) {
		t.Fatal("panel child hit region escaped clipped panel")
	}
	addWidget(t, ui, &Widget{ID: "portal", Parent: "a", Kind: PopoverKind, Bounds: Rect{280, 50, 250, 100}})
	addWidget(t, ui, &Widget{ID: "portal-button", Parent: "portal", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 36}})
	ui.setFocus(input, true)
	if err := ui.OpenOverlay("portal"); err != nil {
		t.Fatal(err)
	}
	button := ui.byID["portal-button"]
	b := ui.worldBounds(button)
	if !ui.pointVisible(button, b.X+50, b.Y+15) {
		t.Fatal("portal inherited panel clipping")
	}
	if w.Resizable.sizes["a"] != 50 {
		t.Fatal("opening child portal resized group")
	}
}

func TestResizableHiddenPanelsAndInitialSizes(t *testing.T) {
	ui, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{"a": {Size: 25}, "b": {Size: 75}}}, 2)
	checkPanelShares(t, ui, w, 25, 75)
	addWidget(t, ui, &Widget{ID: "c", Kind: FlexKind, Parent: w.ID})
	layoutAt(t, ui, 800, 500)
	checkPanelShares(t, ui, w, 100./6, 50, 100./3)
	ui.byID["c"].Hidden = true
	layoutAt(t, ui, 800, 500)
	checkPanelShares(t, ui, w, 25, 75)
	if !ui.byID[resizableHandleID(w, 1)].Hidden {
		t.Fatal("hidden panel left an active separator")
	}
	ui.byID["c"].Hidden = false
	layoutAt(t, ui, 800, 500)
	if !ui.available(ui.byID[resizableHandleID(w, 1)]) {
		t.Fatal("restored panel did not restore separator")
	}
}

func TestResizableValidationAndAtomicImpossibleCollapse(t *testing.T) {
	for _, options := range []*ResizableOptions{
		{KeyboardStep: math.NaN()},
		{Panels: map[string]ResizablePanelOptions{"a": {MinSize: 80}, "b": {MinSize: 30}}},
		{Panels: map[string]ResizablePanelOptions{"a": {MinSize: 80, MaxSize: 40}}},
		{Panels: map[string]ResizablePanelOptions{"a": {Collapsed: true}}},
	} {
		if err := NewUI().Add(&Widget{ID: "bad", Kind: ResizableKind, Resizable: options}); err == nil {
			t.Fatalf("invalid group accepted: %+v", options)
		}
	}
	ui, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{"a": {Size: 30, MinSize: 20, Collapsible: true}, "b": {Size: 70, MaxSize: 80}}}, 2)
	if err := ui.CollapsePanel(w.ID, "a"); err == nil {
		t.Fatal("impossible collapse reported success")
	}
	checkPanelShares(t, ui, w, 30, 70)
	if err := ui.SetResizableLayout(w.ID, map[string]float64{"a": math.NaN(), "b": 50}); err == nil {
		t.Fatal("non-finite layout accepted")
	}
	checkPanelShares(t, ui, w, 30, 70)
	if err := ui.SetResizableLayout(w.ID, map[string]float64{"missing": 50, "b": 50}); err == nil {
		t.Fatal("unknown panel accepted")
	}
	if err := ui.Add(&Widget{ID: resizableHandleID(w, 5), Kind: ButtonKind}); err == nil {
		t.Fatal("caller occupied a generated handle ID")
	}
	other := NewUI()
	addWidget(t, other, &Widget{ID: "split::handle:0", Kind: ButtonKind})
	if err := other.Add(&Widget{ID: "split", Kind: ResizableKind}); err == nil || other.byID["split"] != nil {
		t.Fatal("failed group registration left partial state")
	}
}

func TestResizableCollapseDismissesRootPortalAndPreservesOtherFocus(t *testing.T) {
	ui, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{"a": {Size: 40, MinSize: 20, Collapsible: true}, "b": {Size: 60}}}, 2)
	addWidget(t, ui, &Widget{ID: "portal", Kind: PopoverKind, Bounds: Rect{100, 100, 200, 100}})
	addWidget(t, ui, &Widget{ID: "portal-input", Kind: InputKind, Parent: "portal", Bounds: Rect{10, 10, 150, 36}})
	ui.setFocus(ui.byID["a-input"], true)
	if err := ui.OpenOverlay("portal"); err != nil {
		t.Fatal(err)
	}
	if err := ui.CollapsePanel(w.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["portal"].Open || ui.focused != resizableHandleID(w, 0) {
		t.Fatalf("collapsed panel left its portal open or focus detached: open=%v focus=%s", ui.byID["portal"].Open, ui.focused)
	}
	_ = ui.ExpandPanel(w.ID, "a")
	ui.setFocus(ui.byID["b-input"], true)
	_ = ui.CollapsePanel(w.ID, "a")
	if ui.focused != "b-input" {
		t.Fatal("collapsing unrelated panel moved editor focus")
	}
}

func TestResizableDoesNotHijackPanelDragAndDrop(t *testing.T) {
	ui, w := resizableFixture(t, nil, 2)
	addWidget(t, ui, &Widget{ID: "drag-source", Kind: LabelKind, Parent: "a", Bounds: Rect{W: 100, H: 30}, Draggable: true, DragType: "card", DragData: "inside panel"})
	ui.byID["b"].DropTypes = []string{"card"}
	layoutAt(t, ui, 800, 500)
	source := ui.worldBounds(ui.byID["drag-source"])
	target := ui.worldBounds(ui.byID["b"])
	ui.PointerDown(source.X+10, source.Y+10)
	ui.PointerMove(target.X+100, target.Y+100)
	state, active := ui.DragState()
	if !active || state.Target != "b" || ui.resizableDrag != nil {
		t.Fatalf("panel drag was stolen by resizer: %+v active=%v", state, active)
	}
	ui.PointerUp(target.X+100, target.Y+100)
	checkPanelShares(t, ui, w, 50, 50)
}
