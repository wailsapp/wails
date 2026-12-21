package fluidui

import (
	"math"
	"testing"
	"time"
)

func TestProjectiveTransformKnownPointAndInverse(t *testing.T) {
	b := Rect{W: 200, H: 100}
	tform := Transform{RotationY: math.Pi / 3, Perspective: 400, OriginX: .5, OriginY: .5}
	x, y := tform.Point(b, 200, 50)
	want := 100 + 50/(1+math.Sin(math.Pi/3)*100/400)
	if math.Abs(x-want) > 1e-9 || math.Abs(y-50) > 1e-9 {
		t.Fatal(x, y, want)
	}
	for _, tr := range []Transform{{SkewX: .3, SkewY: -.1}, {RotationX: .4, RotationY: -.6, Rotation: .2, Perspective: 500, Z: 20, ScaleX: 1.2, ScaleY: .8, OriginX: .5, OriginY: .5, X: 12, Y: 7}, tform} {
		m := tr.ProjectiveMatrix(b)
		inv, ok := m.Inverse()
		if !ok {
			t.Fatal("singular")
		}
		for _, p := range [][2]float64{{0, 0}, {100, 50}, {200, 100}} {
			x, y := m.Point(p[0], p[1])
			rx, ry := inv.Point(x, y)
			if math.Abs(rx-p[0])+math.Abs(ry-p[1]) > 1e-8 {
				t.Fatal(tr, p, rx, ry)
			}
		}
	}
}
func TestProjectiveBoundsClipsNearPlane(t *testing.T) {
	m := ProjectiveMatrix{1, 0, 0, 0, 1, 0, -.02, 0, 1}
	b := m.Bounds(Rect{W: 100, H: 100})
	if !finite(b.W) || !finite(b.H) || b.W <= 0 || b.H <= 0 {
		t.Fatal(b)
	}
	if x, _ := m.Point(75, 0); !math.IsInf(x, 1) {
		t.Fatal("behind-camera point visible", x)
	}
	if got := m.Bounds(Rect{X: 60, W: 40, H: 40}); got != (Rect{}) {
		t.Fatal("behind-camera bounds visible", got)
	}
}
func TestProjectedWidgetInputBackfaceAndPortal(t *testing.T) {
	app := NewUI()
	clicked := 0
	parent := idNewFlex("projected", FlexStyle{}, idNewButton("button", "Click", ButtonProps{OnClick: func() { clicked++ }}))
	parent.Widget.Bounds = Rect{X: 50, Y: 50, W: 300, H: 200}
	parent.Widget.Flex = nil
	parent.Widget.Transform = &Transform{RotationY: .6, RotationX: -.15, Perspective: 500, OriginX: .5, OriginY: .5, BackfaceHidden: true}
	if err := app.AddTree(parent); err != nil {
		t.Fatal(err)
	}
	button, _ := app.Lookup("button")
	button.Flex = nil
	button.Bounds = Rect{X: 30, Y: 40, W: 120, H: 32}
	app.Viewport = Rect{W: 600, H: 400}
	x, y := app.widgetMatrix(button, nil).point(100, 100)
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if clicked != 1 {
		t.Fatal("projected hit missed", clicked, x, y)
	}
	parent.Widget.Transform.RotationY = math.Pi
	if app.visible(button) || app.paintVisible(button) {
		t.Fatal("backface remains available")
	}
	if box := app.screenBounds(button); box.W < 0 || box.H < 0 {
		t.Fatal(box)
	}
	parent.Widget.Transform.BackfaceHidden = false
	if !app.visible(button) {
		t.Fatal("visible backface incorrectly culled")
	}
}
func TestPerspectiveTransitionInterpolatesInverseDistanceAndMorphSnapshot(t *testing.T) {
	var tween transformTween
	tween.step(Transform{}, 0, Transition{})
	tween.step(Transform{Perspective: 500, RotationY: .5}, 0, Transition{Duration: 1})
	tween.step(Transform{Perspective: 500, RotationY: .5}, .5, Transition{Duration: 1})
	if got := tween.current().Perspective; got < 500 || !finite(got) {
		t.Fatal("perspective crosses camera on enable", got)
	}
	app := NewUI()
	w := idNewButton("button", "Example", ButtonProps{})
	if err := app.AddTree(w); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	w.Widget.Transform = &Transform{RotationY: .4, Perspective: 500}
	snapshot, err := app.CaptureComponentMorph("button")
	if err != nil {
		t.Fatal(err)
	}
	w.Widget.Transform = &Transform{SkewX: .2}
	if err := app.MorphComponent("button", snapshot, Transition{Duration: .1}); err != nil {
		t.Fatal(err)
	}
	app.Update(time.Second)
	if w.Widget.Transform == snapshot.Parts[0].Transform || *w.Widget.Transform != *snapshot.Parts[0].Transform {
		t.Fatal("transform snapshot alias or lost values")
	}
}

func TestProjectedCaretAccessibilityAndNativeBrowserGeometry(t *testing.T) {
	app := NewUI()
	field := idNewInput("text", InputProps{Value: "FluidUI"})
	field.Widget.Bounds = Rect{X: 24, Y: 30, W: 220, H: 32}
	field.Widget.Flex = nil
	parent := idNewFlex("panel", FlexStyle{}, field)
	parent.Widget.Bounds = Rect{X: 40, Y: 50, W: 320, H: 180}
	parent.Widget.Flex = nil
	if err := app.AddTree(parent); err != nil {
		t.Fatal(err)
	}
	app.Viewport = Rect{W: 600, H: 400}
	if err := app.Focus("text"); err != nil {
		t.Fatal(err)
	}
	session := app.BeginTextInput()
	if session == nil {
		t.Fatal("no IME")
	}
	before, ok := session.Context()
	if !ok {
		t.Fatal("no IME context")
	}
	tr := Transform{RotationY: .55, RotationX: .2, Perspective: 600, OriginX: .5, OriginY: .5}
	parent.Widget.Transform = &tr
	after, ok := session.Context()
	if !ok {
		t.Fatal("projection lost IME session")
	}
	want := tr.ProjectiveMatrix(parent.Widget.Bounds).Bounds(before.CaretBounds)
	if !nearProjectedRect(after.CaretBounds, want) {
		t.Fatal("caret did not project", after.CaretBounds, want)
	}
	inspected, err := app.InspectElement("text")
	if err != nil {
		t.Fatal(err)
	}
	if !nearProjectedRect(inspected.Screen, tr.ProjectiveMatrix(parent.Widget.Bounds).Bounds(app.worldBounds(field.Widget))) {
		t.Fatal("inspector geometry disagrees", inspected.Screen)
	}
	browser := idNewSystemWebView("browser", SystemWebViewProps{HTML: "<p>Example</p>"}).WithBounds(Rect{X: 10, Y: 90, W: 100, H: 60})
	if err := app.AddChildTree("panel", browser); err != nil {
		t.Fatal(err)
	}
	for _, frame := range app.SystemWebViews() {
		if frame.ID == "browser" && len(frame.VisibleRegions) != 0 {
			t.Fatal("native browser remained interactive during projection")
		}
	}
}
func nearProjectedRect(a, b Rect) bool {
	return math.Abs(a.X-b.X)+math.Abs(a.Y-b.Y)+math.Abs(a.W-b.W)+math.Abs(a.H-b.H) < 1e-7
}

func TestProjectiveTransformSavedStateValidationAndLegacyCompatibility(t *testing.T) {
	app := NewUI()
	element := idNewButton("button", "Example", ButtonProps{}).WithFlex(FlexStyle{Width: Px(100), Height: Px(32)})
	if err := app.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 500, H: 300}); err != nil {
		t.Fatal(err)
	}
	original := Transform{RotationX: .3, Perspective: 500}
	element.Widget.Transform = &original
	state, err := app.CaptureComponentMorph("button")
	if err != nil {
		t.Fatal(err)
	}
	invalid := state.Clone()
	invalid.Parts[0].Transform.Perspective = -1
	if err := app.MorphComponent("button", invalid, Transition{}); err == nil {
		t.Fatal("invalid projection accepted")
	}
	if *element.Widget.Transform != original {
		t.Fatal("invalid state changed control")
	}
	legacy := state.Clone()
	legacy.Parts[0].Transform = nil
	legacy.Parts[0].TransformCaptured = false
	if err := app.MorphComponent("button", legacy, Transition{}); err != nil {
		t.Fatal(err)
	}
	if *element.Widget.Transform != original {
		t.Fatal("legacy snapshot cleared transform")
	}
	if err := validateComposition(Composition{Opacity: 1, Transform: Transform{Perspective: math.Inf(1)}}); err == nil {
		t.Fatal("nonfinite perspective accepted")
	}
}

func TestNestedProjectionCannotRestoreClippedInput(t *testing.T) {
	app := NewUI()
	child := idNewButton("child", "Child", ButtonProps{})
	parent := idNewFlex("parent", FlexStyle{}, child)
	if err := app.AddTree(parent); err != nil {
		t.Fatal(err)
	}
	parent.Widget.Flex, child.Widget.Flex = nil, nil
	parent.Widget.Bounds = Rect{X: -300, W: 600, H: 100}
	child.Widget.Bounds = Rect{W: 600, H: 100}
	c := math.Cos(1)
	child.Widget.Transform = &Transform{RotationY: 1, Perspective: 100, OriginX: .5}
	parent.Widget.Transform = &Transform{RotationY: -1, Perspective: 100 / c, ScaleX: 1 / (c * c), OriginX: .5}
	m := app.widgetMatrix(child.Widget, nil)
	x, y := m.point(-200, 50)
	if math.Abs(x+200)+math.Abs(y-50) > 1e-8 {
		t.Fatal("inverse projections did not cancel", x, y)
	}
	if x, _ := app.inputPoint(child.Widget, x, y); finite(x) {
		t.Fatal("nested inverse projection restored an intermediate clipped point")
	}
}
