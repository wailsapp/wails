package fluidui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func panZoomFixture(t *testing.T) (*UI, *PanZoom, *Widget) {
	t.Helper()
	ui := NewUI()
	surface, err := ui.AddPanZoom(PanZoomOptions{ID: "surface", Bounds: Rect{X: 100, Y: 50, W: 400, H: 300}})
	if err != nil {
		t.Fatal(err)
	}
	content := &Widget{ID: "content", Parent: "surface", Kind: CustomKind, Bounds: Rect{W: 200, H: 100}}
	if err := ui.Add(content); err != nil {
		t.Fatal(err)
	}
	surface.SetContent("content")
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	return ui, surface, content
}

func TestTheViewportMovesTheContent(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	surface.SetViewport(flow.Viewport{X: 20, Y: 10, Zoom: 2})
	b, ok := ui.Bounds("content")
	if !ok {
		t.Fatal("no content")
	}
	if b.X != 120 || b.Y != 60 || b.W != 400 || b.H != 200 {
		t.Fatalf("content at %+v", b)
	}
}

func TestTheWheelZoomsAboutThePointer(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	before, _ := ui.Bounds("content")
	x, y := before.X+50, before.Y+40
	atX, atY := (x-before.X)/before.W, (y-before.Y)/before.H
	ui.Wheel(x, y, 0, -200)
	for range 200 {
		ui.StepScroll(1. / 60)
	}
	if surface.Viewport().Zoom <= 1 {
		t.Fatalf("zoom %v", surface.Viewport().Zoom)
	}
	after, _ := ui.Bounds("content")
	gotX, gotY := (x-after.X)/after.W, (y-after.Y)/after.H
	if math.Abs(gotX-atX) > 1e-6 || math.Abs(gotY-atY) > 1e-6 {
		t.Fatalf("the point moved: %v,%v from %v,%v", gotX, gotY, atX, atY)
	}
}

func TestTheWheelTakesTheZoomLimits(t *testing.T) {
	_, surface, _ := panZoomFixture(t)
	surface.ZoomBy(100)
	if got := surface.Viewport().Zoom; got != flowDefaultMaxZoom {
		t.Fatalf("zoom %v", got)
	}
	surface.ZoomBy(.0001)
	if got := surface.Viewport().Zoom; got != flowDefaultMinZoom {
		t.Fatalf("zoom %v", got)
	}
}

func TestDraggingEmptySpacePans(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	x, y := 450., 300. // below and right of the content
	ui.PointerDown(x, y)
	ui.PointerMove(x-30, y-20)
	ui.PointerUp(x-30, y-20)
	if view := surface.Viewport(); view.X != -30 || view.Y != -20 {
		t.Fatalf("view %+v", view)
	}
}

func TestAWidgetOverTheSurfaceKeepsItsPressUntilGrabbed(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	over := &Widget{ID: "over", Kind: ButtonKind, Text: "Over", Bounds: Rect{X: 300, Y: 200, W: 80, H: 40}}
	if err := ui.Add(over); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(320, 220)
	ui.PointerMove(300, 220)
	ui.PointerUp(300, 220)
	if surface.Viewport().X != 0 {
		t.Fatal("a press on a button panned")
	}
	surface.SetGrab(true)
	ui.PointerDown(320, 220)
	ui.PointerMove(300, 220)
	ui.PointerUp(300, 220)
	if surface.Viewport().X != -20 {
		t.Fatalf("a grab did not pan: %+v", surface.Viewport())
	}
}

func TestAWidgetOverTheSurfaceDoesNotStopTheWheel(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	over := &Widget{ID: "over", Kind: ButtonKind, Text: "Over", Bounds: Rect{X: 300, Y: 200, W: 80, H: 40}}
	if err := ui.Add(over); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	ui.Wheel(320, 220, 0, -200)
	for range 200 {
		ui.StepScroll(1. / 60)
	}
	if surface.Viewport().Zoom <= 1 {
		t.Fatal("a widget laid over the surface took its wheel")
	}
}

// A floating panel over the canvas: its list scrolls, and the canvas does not zoom,
// whether the list can move or not.
func TestAScrollingPanelOverTheSurfaceKeepsItsWheel(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	for _, w := range []*Widget{
		{ID: "panel", Kind: ScrollAreaKind, Bounds: Rect{X: 300, Y: 100, W: 150, H: 200}},
		{ID: "rows", Parent: "panel", Kind: CustomKind, Bounds: Rect{W: 150, H: 900}},
	} {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	ui.Wheel(320, 220, 0, 120)
	for range 200 {
		ui.StepScroll(1. / 60)
	}
	panel, _ := ui.Lookup("panel")
	if panel.ScrollY <= 0 {
		t.Fatal("the panel's list did not scroll")
	}
	if surface.Viewport().Zoom != 1 {
		t.Fatalf("the canvas under the panel zoomed: %+v", surface.Viewport())
	}
	ui.Wheel(320, 220, 0, -5000) // past its top
	for range 200 {
		ui.StepScroll(1. / 60)
	}
	if surface.Viewport().Zoom != 1 {
		t.Fatalf("at its end the panel gave the canvas the wheel: %+v", surface.Viewport())
	}
}

func TestGesturesOffLeavesTheSurfaceAlone(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	surface.SetGestures(false)
	ui.PointerDown(450, 300)
	ui.PointerMove(420, 280)
	ui.PointerUp(420, 280)
	ui.Wheel(450, 300, 0, -200)
	for range 200 {
		ui.StepScroll(1. / 60)
	}
	if view := surface.Viewport(); view.X != 0 || view.Zoom != 1 {
		t.Fatalf("view %+v", view)
	}
}

func TestFitCentresAtNoMoreThanItIsAllowed(t *testing.T) {
	_, surface, _ := panZoomFixture(t)
	surface.Fit(flow.Rect{Width: 100, Height: 100}, 1, 0)
	view := surface.Viewport()
	if view.Zoom != 1 || view.X != 150 || view.Y != 100 {
		t.Fatalf("view %+v", view)
	}
	surface.Fit(flow.Rect{Width: 800, Height: 300}, 1, 0)
	if got := surface.Viewport().Zoom; got != .5 {
		t.Fatalf("zoom %v", got)
	}
}

// Sharp at any scale means every dot starts and ends on a whole pixel.
func TestCanvasDotsFallOnWholePixels(t *testing.T) {
	b := Rect{X: 13.3, Y: 7.7, W: 400, H: 300}
	for _, scale := range []float64{1, 1.25, 1.5, 2, 3} {
		for _, zoom := range []float64{.2, .5, 1, 1.37, 2, 4} {
			dots := canvasDots(b, flow.Viewport{X: 11.13, Y: -7.21, Zoom: zoom}, 24, scale, 8000)
			if len(dots) == 0 {
				t.Fatalf("scale %v zoom %v: no dots", scale, zoom)
			}
			for _, dot := range dots {
				for _, edge := range []float64{dot.X, dot.Y, dot.X + dot.W, dot.Y + dot.H} {
					if pixel := edge * scale; math.Abs(pixel-math.Round(pixel)) > 1e-6 {
						t.Fatalf("scale %v zoom %v: %+v has an edge at pixel %v", scale, zoom, dot, pixel)
					}
				}
				if dot.W*scale < 1 {
					t.Fatalf("a dot smaller than a pixel: %v", dot.W)
				}
			}
		}
	}
}

func TestCanvasDotsPanWithTheCanvas(t *testing.T) {
	b := Rect{W: 200, H: 200}
	still := canvasDots(b, flow.Viewport{Zoom: 1}, 24, 1, 8000)
	moved := canvasDots(b, flow.Viewport{X: 7, Zoom: 1}, 24, 1, 8000)
	if moved[0].X-still[0].X != 7 {
		t.Fatalf("the dots stayed: %v and %v", still[0], moved[0])
	}
}

func TestCanvasDotsAreBoundedHoweverFarOut(t *testing.T) {
	for _, zoom := range []float64{.2, 1, 4} {
		dots := canvasDots(Rect{W: 4000, H: 3000}, flow.Viewport{Zoom: zoom}, 24, 2, 8000)
		if len(dots) > 8000 {
			t.Fatalf("zoom %v: %d dots", zoom, len(dots))
		}
	}
}

func TestViewportZoomAtKeepsThePoint(t *testing.T) {
	view := flow.Viewport{X: 13, Y: -40, Zoom: 1.5}
	before := view.Inverse(flow.XYPosition{X: 200, Y: 90})
	after := view.ZoomAt(200, 90, 3).Inverse(flow.XYPosition{X: 200, Y: 90})
	if math.Abs(before.X-after.X) > 1e-9 || math.Abs(before.Y-after.Y) > 1e-9 {
		t.Fatalf("%+v became %+v", before, after)
	}
}

func TestAPinchZoomsAboutThePointLikeTheWheel(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	before, _ := ui.Bounds("content")
	x, y := before.X+50, before.Y+40
	if !ui.Pinch(x, y, 1.5) {
		t.Fatal("nothing took the pinch")
	}
	if surface.Viewport().Zoom != 1.5 {
		t.Fatalf("zoom %v", surface.Viewport().Zoom)
	}
	after, _ := ui.Bounds("content")
	if math.Abs((x-after.X)/after.W-(x-before.X)/before.W) > 1e-6 {
		t.Fatal("the point moved")
	}
	if ui.Pinch(700, 500, 1.5) {
		t.Fatal("a pinch away from the surface was taken")
	}
	if ui.Pinch(x, y, -1) {
		t.Fatal("a bad factor was taken")
	}
}

func TestGesturesOffLeavesAPinchAlone(t *testing.T) {
	ui, surface, _ := panZoomFixture(t)
	surface.SetGestures(false)
	if ui.Pinch(450, 300, 2) || surface.Viewport().Zoom != 1 {
		t.Fatal("a pinch moved a surface with gestures off")
	}
}

// The content is as big as it is, but it is the viewport that places it.
func TestALargeContentGivesTheSurfaceNoScrollbars(t *testing.T) {
	ui, _, content := panZoomFixture(t)
	content.Bounds.W, content.Bounds.H = 2000, 2000
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	root := ui.byID["surface"]
	for _, horizontal := range []bool{false, true} {
		if _, _, visible := ui.scrollBar(root, horizontal); visible {
			t.Fatalf("a scrollbar, horizontal %v", horizontal)
		}
	}
}

func TestADragHeldAtTheEdgePansTheSurface(t *testing.T) {
	_, surface, _ := panZoomFixture(t)
	if !surface.edgePan(10, -5) {
		t.Fatal("no pan")
	}
	if view := surface.Viewport(); view.X != -10 || view.Y != 5 {
		t.Fatalf("view %+v", view)
	}
	surface.SetGestures(false)
	if surface.edgePan(10, 0) {
		t.Fatal("a pan with gestures off")
	}
}

func TestTwoFingersPanAndAWheelZooms(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   ScrollInput
		pans bool
	}{
		{"a trackpad's two fingers", ScrollInput{DeltaX: 10, DeltaY: 20, Precise: true}, true},
		{"their momentum after lifting", ScrollInput{DeltaX: 10, DeltaY: 20, Precise: true, Phase: ScrollUpdate, Momentum: true}, true},
		{"two fingers with Command", ScrollInput{DeltaY: 20, Precise: true, Modifiers: Modifiers{Meta: true}}, false},
		{"two fingers with Control", ScrollInput{DeltaY: 20, Precise: true, Modifiers: Modifiers{Control: true}}, false},
		{"a mouse wheel", ScrollInput{DeltaY: 20}, false},
		{"a mouse wheel with Control", ScrollInput{DeltaY: 20, Modifiers: Modifiers{Control: true}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			surface, err := ui.AddPanZoom(PanZoomOptions{ID: "canvas", Bounds: Rect{W: 400, H: 300}})
			if err != nil {
				t.Fatal(err)
			}
			if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
				t.Fatal(err)
			}
			tc.in.X, tc.in.Y = 100, 100
			if tc.in.Momentum {
				ui.HandleScroll(ScrollInput{X: 100, Y: 100, Phase: ScrollBegin, Precise: true})
			}
			ui.HandleScroll(tc.in)
			view := surface.Viewport()
			if tc.pans && (view.Zoom != 1 || view.X != -tc.in.DeltaX || view.Y != -tc.in.DeltaY) {
				t.Fatalf("it did not pan: %+v", view)
			}
			if !tc.pans && view.Zoom == 1 {
				t.Fatalf("it did not zoom: %+v", view)
			}
		})
	}
}

// A flow's nodes are painted by the flow, so a pinch over one is a pinch over the flow.
func TestAPinchZoomsAFlowAboutThePoint(t *testing.T) {
	ui := NewUI()
	graph := NewFlow("graph", FlowProps{MinZoom: .25, MaxZoom: 2, Interaction: &FlowInteraction{ZoomOnScroll: true},
		Nodes: []flow.Node{{ID: "a", Position: flow.XYPosition{X: 40, Y: 40}, Width: 120, Height: 60}}})
	if err := ui.AddTree(graph.Element.Size(400, 300)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	before, ok := graph.NodeScreenRect("a")
	if !ok {
		t.Fatal("no node")
	}
	x, y := before.X+before.W/2, before.Y+before.H/2
	if !ui.Pinch(x, y, 1.5) {
		t.Fatal("the flow did not take the pinch")
	}
	if got := graph.Viewport().Zoom; got != 1.5 {
		t.Fatalf("zoom %v", got)
	}
	after, _ := graph.NodeScreenRect("a")
	if centre := after.X + after.W/2; centre != x {
		t.Fatalf("the point under the fingers moved from %v to %v", x, centre)
	}
	if !ui.Pinch(x, y, 100) || graph.Viewport().Zoom != 2 {
		t.Fatalf("a pinch past the limit gave %v", graph.Viewport().Zoom)
	}
}

func TestTwoFingersMoveAndZoomAFlow(t *testing.T) {
	for _, pans := range []bool{true, false} {
		ui := NewUI()
		graph := NewFlow("graph", FlowProps{MinZoom: .25, MaxZoom: 4, Interaction: &FlowInteraction{ZoomOnScroll: true, PanOnDrag: pans, NodesDraggable: true},
			Nodes: []flow.Node{{ID: "a", Position: flow.XYPosition{X: 40, Y: 40}, Width: 120, Height: 60}}})
		if err := ui.AddTree(graph.Element.Size(400, 300)); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
			t.Fatal(err)
		}
		// The first finger is on a node, which must not move as the second comes.
		ui.TouchDown(100, 70)
		if !ui.HostPinchStart(uihost.Key{}, 100, 70) {
			t.Fatal("the flow did not take the pinch")
		}
		ui.HostPinchMove(uihost.Key{}, 100, 70, 130, 90, 2)
		want := flow.Viewport{X: 100 - 2*100, Y: 70 - 2*70, Zoom: 2}
		if pans {
			want.X, want.Y = want.X+30, want.Y+20
		}
		if got := graph.Viewport(); got != want {
			t.Fatalf("pans %v: got %+v, want %+v", pans, got, want)
		}
		if at := graph.Nodes()[0].Position; at != (flow.XYPosition{X: 40, Y: 40}) {
			t.Fatalf("the node moved to %+v", at)
		}
		ui.CancelPointer()
		ui.HostPinchMove(uihost.Key{}, 100, 70, 130, 90, 2)
		if graph.Viewport() != want {
			t.Fatal("a pinch went on after it was cancelled")
		}
	}
}

// Fingers that rest, or that spread at a limit, change nothing.
func TestAPinchThatChangesNothingIsNotReported(t *testing.T) {
	ui := NewUI()
	changes := 0
	surface, err := ui.AddPanZoom(PanZoomOptions{ID: "surface", Bounds: Rect{X: 100, Y: 50, W: 400, H: 300},
		OnViewportChange: func(flow.Viewport) { changes++ }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	surface.SetViewport(flow.Viewport{X: 1.7, Y: -3.3, Zoom: 1.1})
	if !ui.HostPinchStart(uihost.Key{}, 233.3, 177.7) {
		t.Fatal("the surface did not take the pinch")
	}
	changes = 0
	ui.HostPinchMove(uihost.Key{}, 233.3, 177.7, 233.3, 177.7, 1)
	if changes != 0 {
		t.Fatalf("fingers at rest: %d changes", changes)
	}
	ui.HostPinchMove(uihost.Key{}, 233.3, 177.7, 243.3, 177.7, 1)
	if changes != 1 {
		t.Fatalf("fingers that move: %d changes, want 1", changes)
	}
	ui.HostPinchMove(uihost.Key{}, 243.3, 177.7, 243.3, 177.7, 1e6)
	changes = 0
	ui.HostPinchMove(uihost.Key{}, 243.3, 177.7, 243.3, 177.7, 2)
	if changes != 0 {
		t.Fatalf("at the largest zoom: %d changes", changes)
	}
}

// What stops zooming while two fingers are on it lets go of them for good.
func TestAPinchEndsWhenItsTargetNoLongerZooms(t *testing.T) {
	t.Run("PanZoom", func(t *testing.T) {
		ui, surface, _ := panZoomFixture(t)
		if !ui.HostPinchStart(uihost.Key{}, 300, 200) {
			t.Fatal("the surface did not take the pinch")
		}
		for _, on := range []bool{false, true} {
			surface.SetGestures(on)
			ui.HostPinchMove(uihost.Key{}, 300, 200, 320, 200, 2)
			if got := surface.Viewport(); got != (flow.Viewport{Zoom: 1}) {
				t.Fatalf("gestures %v: got %+v", on, got)
			}
		}
		if !ui.HostPinchStart(uihost.Key{}, 300, 200) {
			t.Fatal("the surface did not take a new pinch")
		}
		surface.SetGestures(false)
		surface.SetGestures(true)
		ui.HostPinchMove(uihost.Key{}, 300, 200, 320, 200, 2)
		if got := surface.Viewport(); got != (flow.Viewport{Zoom: 1}) {
			t.Fatalf("gestures off and on: got %+v", got)
		}
	})
	t.Run("Flow", func(t *testing.T) {
		ui := NewUI()
		graph := NewFlow("graph", FlowProps{Interaction: &FlowInteraction{ZoomOnScroll: true, PanOnDrag: true}})
		if err := ui.AddTree(graph.Element.Size(400, 300)); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
			t.Fatal(err)
		}
		before := graph.Viewport()
		if !ui.HostPinchStart(uihost.Key{}, 100, 70) {
			t.Fatal("the flow did not take the pinch")
		}
		graph.options.Interaction.ZoomOnScroll = false
		ui.HostPinchMove(uihost.Key{}, 100, 70, 120, 70, 2)
		if got := graph.Viewport(); got != before {
			t.Fatalf("got %+v, want %+v", got, before)
		}
	})
	t.Run("Map", func(t *testing.T) {
		for name, stop := range map[string]func(*Map){
			"option": func(m *Map) { m.options.Interaction.ZoomOnScroll = false },
			"closed": func(m *Map) { m.Close() },
		} {
			ui, m := mapFixture(t)
			b, _ := ui.Bounds("map")
			before := m.viewportCamera()
			if !ui.HostPinchStart(uihost.Key{}, b.X+100, b.Y+100) {
				t.Fatal("the map did not take the pinch")
			}
			stop(m)
			ui.HostPinchMove(uihost.Key{}, b.X+100, b.Y+100, b.X+120, b.Y+100, 2)
			if got := m.viewportCamera(); got != before {
				t.Fatalf("%s: got %+v, want %+v", name, got, before)
			}
		}
	})
}

// Cancelling the first finger can open something over the surface, which then has the fingers.
func TestAPinchDoesNotStartBehindAnOverlay(t *testing.T) {
	ui, surface, content := panZoomFixture(t)
	if err := ui.Add(&Widget{ID: "over", Kind: PopoverKind, Bounds: Rect{X: 100, Y: 50, W: 400, H: 300}}); err != nil {
		t.Fatal(err)
	}
	content.OnPointer = func(e PointerEvent) bool {
		if e.Phase == PointerCancel {
			if err := ui.OpenOverlay("over"); err != nil {
				t.Error(err)
			}
		}
		return true
	}
	ui.TouchDown(150, 100)
	if ui.HostPinchStart(uihost.Key{}, 200, 120) {
		t.Fatal("a surface behind an overlay took the pinch")
	}
	if !ui.byID["over"].Open {
		t.Fatal("the overlay did not open")
	}
	ui.HostPinchMove(uihost.Key{}, 200, 120, 220, 120, 2)
	if got := surface.Viewport(); got != (flow.Viewport{Zoom: 1}) {
		t.Fatalf("got %+v", got)
	}
}
