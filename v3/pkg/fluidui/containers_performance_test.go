package fluidui

import (
	"reflect"
	"strings"
	"testing"
)

func TestScrollDrawingCullsClippedLeavesButKeepsEdgesAndOverflow(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}, ContentHeight: 500})
	for _, w := range []*Widget{
		{ID: "visible", Kind: ButtonKind, Parent: "scroll", Text: "visible", Bounds: Rect{10, 10, 50, 20}},
		{ID: "partial", Kind: ButtonKind, Parent: "scroll", Text: "partial", Bounds: Rect{10, 90, 50, 20}},
		{ID: "effect-edge", Kind: ButtonKind, Parent: "scroll", Text: "effect-edge", Bounds: Rect{10, 108, 50, 20}},
		{ID: "offscreen", Kind: ButtonKind, Parent: "scroll", Text: "offscreen", Bounds: Rect{10, 200, 50, 20}},
		{ID: "overflow-parent", Kind: FlexKind, Parent: "scroll", Bounds: Rect{0, 250, 50, 30}},
		{ID: "overflow-child", Kind: ButtonKind, Parent: "overflow-parent", Text: "overflow-child", Bounds: Rect{10, -230, 50, 20}},
		{ID: "wide-label", Kind: ButtonKind, Parent: "scroll", Text: strings.Repeat("W", 60), Bounds: Rect{180, 30, 10, 20}},
		{ID: "inner", Kind: ScrollAreaKind, Parent: "scroll", Bounds: Rect{0, 70, 100, 100}, ContentHeight: 200},
		{ID: "outer-clipped", Kind: ButtonKind, Parent: "inner", Text: "outer-clipped", Bounds: Rect{10, 90, 50, 20}},
	} {
		addWidget(t, ui, w)
	}
	customCalls := 0
	addWidget(t, ui, &Widget{ID: "custom", Kind: CustomKind, Parent: "scroll", Bounds: Rect{Y: 400, W: 10, H: 10}, Paint: func(r *Renderer, b Rect) {
		customCalls++
		r.portal(func() { r.Text(Rect{W: 50, H: 20}, "custom-portal", 14, 400, r.Theme.Foreground, false) })
	}})
	gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 300, height: 300, scale: 1}}
	r, err := newGPURenderer(300, 300, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawTree(r, "")
	labels := make(map[string]bool)
	for _, draw := range gpu.text {
		labels[draw.label] = true
	}
	for _, label := range []string{"visible", "partial", "effect-edge", "overflow-child", strings.Repeat("W", 60), "custom-portal"} {
		if !labels[label] {
			t.Fatalf("visible/overflow content %q was culled", label)
		}
	}
	if labels["offscreen"] || labels["outer-clipped"] {
		t.Fatal("fully clipped text reached the drawing backend")
	}
	if customCalls != 1 {
		t.Fatal("caller paint callback was skipped")
	}
	// Culling is paint-only: extents and scroll-to visibility still use all rows.
	_, height := ui.scrollExtent(ui.byID["scroll"])
	if height != 500 {
		t.Fatalf("paint culling changed scroll extent: %g", height)
	}
	ui.byID["scroll"].ScrollY = 180
	gpu.text = nil
	ui.drawTree(r, "")
	for _, draw := range gpu.text {
		if draw.label == "offscreen" {
			return
		}
	}
	t.Fatal("a row was not restored after scrolling it into view")
}

func TestScrollCullingDoesNotClipOverlayOrDragPreview(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "popup", Kind: PopoverKind, Parent: "scroll", Bounds: Rect{X: 200, Y: 200, W: 200, H: 100}})
	addWidget(t, ui, &Widget{ID: "popup-button", Kind: ButtonKind, Parent: "popup", Text: "popup-button", Bounds: Rect{W: 100, H: 30}})
	preview := 0
	addWidget(t, ui, &Widget{ID: "source", Kind: ButtonKind, Parent: "scroll", Bounds: Rect{Y: 400, W: 100, H: 30}, Draggable: true, DragPaint: func(*Renderer, Rect) { preview++ }})
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 500, height: 500, scale: 1}}
	r, err := newGPURenderer(500, 500, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawNode(r, ui.byID["popup"])
	found := false
	for _, draw := range gpu.text {
		found = found || draw.label == "popup-button"
	}
	if !found {
		t.Fatal("portal content inherited its ancestor's scroll clip")
	}
	ui.drag = &dragSession{active: true, event: DragEvent{Source: "source", X: 20, Y: 20}}
	ui.drawDrag(r)
	if preview != 1 {
		t.Fatal("offscreen drag source lost its live preview")
	}
}

func TestTreeOrderSnapshotObservesOrderAndParentMutations(t *testing.T) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "root", Kind: FlexKind},
		{ID: "a", Kind: ButtonKind, Parent: "root", Flex: &FlexStyle{Order: 2}},
		{ID: "b", Kind: ButtonKind, Parent: "root", Flex: &FlexStyle{Order: 1}},
		{ID: "other", Kind: FlexKind},
	} {
		addWidget(t, ui, w)
	}
	ids := func(widgets []*Widget) []string {
		var ids []string
		for _, w := range widgets {
			ids = append(ids, w.ID)
		}
		return ids
	}
	if got := ids(ui.paintOrder()); !reflect.DeepEqual(got, []string{"root", "b", "a", "other"}) {
		t.Fatalf("paint order=%v", got)
	}
	if got := ids(ui.focusOrder()); !reflect.DeepEqual(got, []string{"root", "a", "b", "other"}) {
		t.Fatalf("focus order=%v", got)
	}
	ui.byID["a"].Flex.Order = 0
	ui.byID["b"].Parent = "other"
	if got := ids(ui.paintOrder()); !reflect.DeepEqual(got, []string{"root", "a", "other", "b"}) {
		t.Fatalf("stale traversal snapshot: %v", got)
	}
}

// Zoomed out, what is laid out far below a viewport is inside it. This is every control
// low down on a design, which a canvas shows through a transform.
func TestScrollDrawingKeepsWhatATransformBringsIntoView(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "page", Kind: FlexKind, Parent: "scroll", Bounds: Rect{W: 100, H: 400}, Transform: &Transform{ScaleX: .2, ScaleY: .2}})
	addWidget(t, ui, &Widget{ID: "low", Kind: ButtonKind, Parent: "page", Text: "low", Bounds: Rect{10, 300, 50, 20}})
	gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 300, height: 300, scale: 1}}
	r, err := newGPURenderer(300, 300, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawTree(r, "")
	for _, draw := range gpu.text {
		if draw.label == "low" {
			return
		}
	}
	t.Fatal("a control a transform brings into view was culled")
}

func TestScrollCullMarginKeepsOffscreenCardMounted(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}, ContentHeight: 500})
	calls := 0
	card := &Widget{ID: "card", Kind: FlexKind, Parent: "scroll", Bounds: Rect{Y: 200, W: 100, H: 60}, CullMargin: 20, Paint: func(*Renderer, Rect) { calls++ }}
	addWidget(t, ui, card)
	addWidget(t, ui, &Widget{ID: "control", Kind: ButtonKind, Parent: "card", Bounds: Rect{W: 50, H: 20}, Text: "inside"})
	gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 300, height: 300, scale: 1}}
	r, err := newGPURenderer(300, 300, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawTree(r, "")
	if calls != 0 || len(gpu.text) != 0 {
		t.Fatal("distant card was painted")
	}
	found := false
	for _, n := range ui.AccessibilityTree() {
		if n.WidgetID == "control" && n.Offscreen {
			found = true
		}
	}
	if !found {
		t.Fatal("offscreen control missing from accessibility tree")
	}
	if err := ui.ScrollTo("scroll", 0, 85); err != nil {
		t.Fatal(err)
	}
	ui.drawTree(r, "")
	if calls != 1 {
		t.Fatal("card overhang missing at viewport edge")
	}
	if err := ui.ScrollTo("scroll", 0, 180); err != nil {
		t.Fatal(err)
	}
	ui.drawTree(r, "")
	if calls != 2 || len(gpu.text) == 0 {
		t.Fatal("scrolling back did not restore content")
	}
	ui.byID["scroll"].ScrollY = 0
	card.Transform = &Transform{Y: -180}
	if ui.scrollClipsNode(r, card) {
		t.Fatal("culled a transformed card using its layout box")
	}
}

func TestScrollCullMarginPreservesOverlays(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}, ContentHeight: 600})
	popover := &Widget{ID: "popover", Parent: "scroll", Kind: PopoverKind, Open: true, Bounds: Rect{Y: 300, W: 80, H: 60}, CullMargin: 128}
	addWidget(t, ui, popover)
	if ui.scrollClipsNode(nil, popover) {
		t.Fatal("a popover paints outside its anchor's scroll viewport")
	}
}
