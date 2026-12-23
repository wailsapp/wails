package fluidui

import (
	"math"
	"testing"
)

func TestNestedWidgetTransformHitTestingAndBounds(t *testing.T) {
	ui := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{100, 80, 180, 120}, Transform: &Transform{Rotation: .4, ScaleX: 1.3, ScaleY: .8, OriginX: .5, OriginY: .5}}
	child := &Widget{ID: "button", Kind: ButtonKind, Parent: parent.ID, Bounds: Rect{20, 20, 90, 32}, Transform: &Transform{X: 15, Rotation: -.2, OriginX: .5, OriginY: .5}}
	addWidget(t, ui, parent)
	addWidget(t, ui, child)
	clicks := 0
	child.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	box := ui.worldBounds(child)
	x, y := child.Transform.Point(box, box.X+45, box.Y+16)
	x, y = parent.Transform.Point(parent.Bounds, x, y)
	if ui.hit(x, y) != child {
		t.Fatal("nested transformed button cannot be hit")
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if clicks != 1 {
		t.Fatal("transformed button click was lost")
	}
	rotated := &Widget{ID: "rotated", Kind: ButtonKind, Bounds: Rect{350, 100, 100, 30}, Transform: &Transform{Rotation: math.Pi / 4, OriginX: .5, OriginY: .5}}
	addWidget(t, ui, rotated)
	screen, _ := ui.Bounds(rotated.ID)
	if ui.hit(screen.X+1, screen.Y+1) == rotated {
		t.Fatal("axis-aligned bounding box accepted an unpainted corner")
	}
	if math.Abs(screen.W-screen.H) > 1e-9 || rotated.Bounds.W != 100 {
		t.Fatal("screen bounds or layout bounds were changed incorrectly", screen)
	}
}

func TestTransformedScrollClipSliderAndPreciseInput(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 600}
	scroll := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{200, 100, 140, 100}, ContentHeight: 400, Transform: &Transform{Rotation: math.Pi / 2, ScaleX: 2, ScaleY: 2}}
	addWidget(t, ui, scroll)
	slider := &Widget{ID: "slider", Kind: SliderKind, Parent: scroll.ID, Bounds: Rect{10, 15, 116, 20}, Min: 0, Max: 100, Step: 1}
	addWidget(t, ui, slider)
	box := ui.worldBounds(slider)
	x, y := scroll.Transform.Point(scroll.Bounds, box.X+8+.75*(box.W-16), box.Y+10)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if slider.Value != 75 {
		t.Fatalf("rotated slider used a screen axis: %g", slider.Value)
	}
	child := &Widget{ID: "outside", Kind: ButtonKind, Parent: scroll.ID, Bounds: Rect{10, 150, 100, 30}}
	addWidget(t, ui, child)
	box = ui.worldBounds(child)
	x, y = scroll.Transform.Point(scroll.Bounds, box.X+20, box.Y+10)
	if ui.pointVisible(child, x, y) || ui.hit(x, y) == child {
		t.Fatal("transformed scroll clip allowed an offscreen child")
	}
	x, y = scroll.Transform.Point(scroll.Bounds, scroll.Bounds.X+70, scroll.Bounds.Y+50)
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaX: -40, Precise: true})
	if math.Abs(scroll.ScrollY-20) > 1e-9 {
		t.Fatalf("precise delta did not map through scale/rotation: %g", scroll.ScrollY)
	}
}

func TestWidgetTransformRetargetRemovalAndReducedMotion(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	w := &Widget{ID: "button", Kind: ButtonKind, Bounds: Rect{W: 100, H: 40}, Transform: &Transform{}}
	addWidget(t, ui, w)
	ui.StepEffects()
	w.Transform.X = 100
	ui.StepEffects()
	ui.AnimationTime = .1
	ui.StepEffects()
	before, _ := ui.Bounds(w.ID)
	if before.X <= 0 || before.X >= 100 || ui.hit(before.X+50, 20) != w {
		t.Fatal("transform animation and hit testing disagree", before)
	}
	w.Transform = nil
	ui.StepEffects()
	if now, _ := ui.Bounds(w.ID); now != before {
		t.Fatal("removing transform jumped rather than reversing")
	}
	ui.ReducedMotion = true
	ui.StepEffects()
	if now, _ := ui.Bounds(w.ID); now != w.Bounds || ui.StepEffects() {
		t.Fatal("reduced motion failed to settle transform", now)
	}
}

func TestTransformedPopupEscapesAncestorAndFollowsAnchor(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{50, 50, 200, 100}, Transform: &Transform{X: 80, ScaleX: 1.5, ScaleY: 1.5}}
	anchor := &Widget{ID: "anchor", Parent: parent.ID, Kind: ButtonKind, Bounds: Rect{10, 10, 100, 30}}
	card := &Widget{ID: "card", Kind: HoverCardKind, HoverCard: &HoverCardOptions{AnchorID: anchor.ID, Align: HoverStart}, Bounds: Rect{W: 120, H: 80}}
	for _, w := range []*Widget{parent, anchor, card} {
		addWidget(t, ui, w)
	}
	if err := ui.OpenHoverCard(card.ID); err != nil {
		t.Fatal(err)
	}
	a, _ := ui.Bounds(anchor.ID)
	c, _ := ui.Bounds(card.ID)
	if math.Abs(a.X-c.X) > 1e-9 || math.Abs(c.Y-(a.Y+a.H+4)) > 1e-9 || c.W != 120 {
		t.Fatal("portal inherited scale or lost transformed anchor", a, c)
	}
}

func TestTransformedCalendarClick(t *testing.T) {
	ui, w := calendarFixture(t, nil)
	w.Transform = &Transform{X: 150, Rotation: .2, ScaleX: 1.2, ScaleY: 1.2, OriginX: .5, OriginY: .5}
	cell := calendarCellBounds(ui.worldBounds(w), 12, LeftToRight)
	x, y := w.Transform.Point(ui.worldBounds(w), cell.X+cell.W/2, cell.Y+cell.H/2)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	start, _ := w.Calendar.grid()
	if len(w.Calendar.Selected) != 1 || !w.Calendar.Selected[0].Equal(start.AddDate(0, 0, 12)) {
		t.Fatal("transformed calendar lost its date selection", w.Calendar.Selected)
	}
}

func TestTransformedTextareaResizeKeepsCaptureBasis(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "text", Kind: TextareaKind, AllowResize: true, Bounds: Rect{100, 100, 200, 100}, Transform: &Transform{Rotation: .4, ScaleY: 1.5, OriginX: .5, OriginY: .5}}
	addWidget(t, ui, w)
	box := w.Bounds
	x, y := w.Transform.Point(box, box.X+box.W-4, box.Y+box.H-4)
	ui.PointerDown(x, y)
	if !ui.resizing {
		t.Fatal("transformed resize corner did not capture")
	}
	x, y = w.Transform.Point(box, box.X+box.W-4, box.Y+box.H+36)
	ui.PointerMove(x, y)
	ui.PointerUp(x, y)
	if math.Abs(w.Bounds.H-140) > 1e-8 {
		t.Fatal("resizing changed the pointer coordinate basis", w.Bounds.H)
	}
}

func TestTransformedResizablePanelRetainsParentClip(t *testing.T) {
	ui, split := resizableFixture(t, nil, 2)
	split.Transform = &Transform{X: 100, Rotation: .2}
	panel := ui.byID["a"]
	panel.Transform = &Transform{X: 200}
	box := ui.worldBounds(panel)
	// This point belongs to the moved panel, but lies outside its original clip.
	x, y := split.Transform.Point(ui.worldBounds(split), box.X+box.W+50, box.Y+50)
	if !ui.containsPoint(panel, x, y) || ui.resizablePointVisible(panel, x, y) {
		t.Fatal("panel's own transform moved the splitter's clipping rectangle")
	}
}

func TestTransformedChildShadowIncludedInCapture(t *testing.T) {
	ui := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{100, 100, 100, 100}}
	child := &Widget{ID: "child", Parent: parent.ID, Kind: CustomKind, Bounds: Rect{20, 20, 30, 30}, Transform: &Transform{ScaleX: 3, ScaleY: 3}, Surface: &SurfaceStyle{Shadows: []BoxShadow{{X: 30, Blur: 30}}}}
	addWidget(t, ui, parent)
	addWidget(t, ui, child)
	capture := ui.effectBounds(parent)
	box := ui.worldBounds(child)
	x, y := child.Transform.Point(box, box.X+box.W+100, box.Y+15)
	if !capture.Contains(x, y) {
		t.Fatal("capture clipped scaled child shadow", capture, x, y)
	}
}
