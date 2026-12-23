package fluidui

import (
	"fmt"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestProjectionReadsSourcesAddedAfterIdentity(t *testing.T) {
	app := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{W: 200, H: 100}}
	child := &Widget{ID: "child", Kind: ButtonKind, Parent: parent.ID, Bounds: Rect{W: 40, H: 20}}
	addWidget(t, app, parent)
	addWidget(t, app, child)
	assertX := func(want float64) {
		t.Helper()
		m, projected := app.widgetProjection(child, nil)
		x, y := m.point(0, 0)
		if x != want || y != 0 || projected {
			t.Fatalf("matrix maps origin to (%g,%g), projected=%v; want (%g,0)", x, y, projected, want)
		}
	}
	assertX(0)
	parent.Transform = &Transform{X: 20}
	assertX(20)
	parent.Transform.X = 30
	assertX(30)
	parent.Transform = nil
	assertX(0)
	parent.effects = &widgetEffects{}
	assertX(0)
	parent.effects.motion = motionState{initialized: true, hasTransform: true, value: animations.NewProps().WithX(45)}
	assertX(45)
	parent.effects.motion = motionState{}
	assertX(0)
	parent.effects.transform.step(Transform{X: 55}, 0, Transition{})
	assertX(55)
	parent.effects = nil
	assertX(0)
	from := affine{a: 40, d: 20, x: 75}
	child.componentMorph = &componentMorphState{fromScreen: &from, progress: tween{initialized: true, value: 0}}
	assertX(75)
	child.componentMorph.progress.value = 1
	assertX(0)
	child.componentMorph = nil
	other := &Widget{ID: "other", Kind: FlexKind, Transform: &Transform{X: 90}}
	addWidget(t, app, other)
	child.Parent = other.ID
	assertX(90)
	child.Parent = parent.ID
	assertX(0)
}

func TestProjectionHiddenTracksTweenEntryExitAndSettledState(t *testing.T) {
	app := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind, Bounds: Rect{W: 200, H: 100}, effects: &widgetEffects{}}
	child := &Widget{ID: "child", Kind: ButtonKind, Parent: parent.ID, Bounds: Rect{W: 40, H: 20}}
	addWidget(t, app, parent)
	addWidget(t, app, child)
	if app.projectionHidden(child) {
		t.Fatal("plain control hidden")
	}
	hidden := Transform{RotationY: math.Pi, Perspective: 400, BackfaceHidden: true}
	parent.Transform = &hidden
	if !app.projectionHidden(child) {
		t.Fatal("new public backface transform ignored")
	}
	parent.effects.transform.step(hidden, 0, Transition{})
	parent.Transform = nil // Exit still uses the sampled projection, despite an absent target.
	if !app.projectionHidden(child) {
		t.Fatal("retained exit transform ignored")
	}
	parent.effects.transform.step(Transform{BackfaceHidden: true}, 1, Transition{Duration: 1})
	parent.effects.transform.step(Transform{BackfaceHidden: true}, 1.05, Transition{Duration: 1})
	if !app.projectionHidden(child) {
		t.Fatal("active projected exit became visible too soon")
	}
	parent.effects.transform.step(Transform{BackfaceHidden: true}, 2, Transition{Duration: 1})
	if app.projectionHidden(child) {
		t.Fatal("settled identity remained hidden")
	}
	parent.effects.transform.step(hidden, 3, Transition{})
	if !app.projectionHidden(child) {
		t.Fatal("settled projected transform ignored")
	}
	child.Parent = ""
	if app.projectionHidden(child) {
		t.Fatal("former parent still hides reparented child")
	}
}

func TestProjectionKeepsLiveBoundsAndPortalBoundary(t *testing.T) {
	app := NewUI()
	parent := &Widget{ID: "parent", Kind: FlexKind, Transform: &Transform{X: 100}, Bounds: Rect{W: 200, H: 100}}
	child := &Widget{ID: "child", Kind: ButtonKind, Parent: parent.ID, Bounds: Rect{W: 40, H: 20}, ComponentTransition: &ComponentTransitionSpec{Effect: TransitionFade}}
	addWidget(t, app, parent)
	addWidget(t, app, child)
	calls := 0
	child.PresentationBounds = func() Rect { calls++; return child.Bounds }
	app.widgetProjection(child, nil)
	if calls != 1 {
		t.Fatalf("identity component transition sampled live bounds %d times, want 1", calls)
	}
	child.ComponentTransition = nil
	child.Transform = &Transform{ScaleX: 2, ScaleY: 2, OriginX: 1}
	child.Bounds.W = 80
	m, _ := app.widgetProjection(child, nil)
	if x, _ := m.point(0, 0); x != 20 {
		t.Fatalf("live bounds ignored: x=%g", x)
	}
	child.Kind = PopoverKind
	child.Transform = &Transform{X: 10}
	child.Open = true
	app.ReducedMotion = true
	m, _ = app.widgetProjection(child, nil)
	if x, _ := m.point(0, 0); x != 10 {
		t.Fatalf("portal inherited parent transform: x=%g", x)
	}
	child.Kind = ButtonKind
	m, _ = app.widgetProjection(child, nil)
	if x, _ := m.point(0, 0); x != 110 {
		t.Fatalf("public kind change retained portal boundary: x=%g", x)
	}
}

// Public transforms can be assigned directly without constructor validation.
// Preserve the original IEEE-754 composition result even for these values.
func TestProjectionNonfinitePublicTransform(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "nonfinite", Kind: ButtonKind, Bounds: Rect{W: 40, H: 20}}
	addWidget(t, app, w)
	w.Transform = &Transform{X: math.Inf(1)}
	m, _ := app.widgetProjection(w, nil)
	if !math.IsInf(m.x, 1) || !math.IsNaN(m.y) {
		t.Fatalf("nonfinite composition changed: %+v", m)
	}
}

func BenchmarkWidgetProjectionSources(b *testing.B) {
	for _, depth := range []int{1, 8} {
		for _, transformed := range []bool{false, true} {
			b.Run(fmt.Sprintf("depth%d/transform%v", depth, transformed), func(b *testing.B) {
				app := NewUI()
				var leaf *Widget
				for i := 0; i < depth; i++ {
					w := &Widget{ID: fmt.Sprint(i), Kind: FlexKind, Bounds: Rect{W: 100, H: 40}, effects: &widgetEffects{}}
					if leaf != nil {
						w.Parent = leaf.ID
					}
					if transformed {
						w.Transform = &Transform{X: 1, Rotation: .01}
					}
					if err := app.Add(w); err != nil {
						b.Fatal(err)
					}
					leaf = w
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					app.widgetProjection(leaf, nil)
				}
			})
		}
	}
}
