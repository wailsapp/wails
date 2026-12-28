package fluidui

import "testing"

func TestPartBoundsMatchesRetainedChildThroughScrollAndTransforms(t *testing.T) {
	app := NewUI()
	scroll := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{X: 10, Y: 20, W: 200, H: 100}, ContentHeight: 600, ScrollY: 30}
	owner := &Widget{ID: "owner", Parent: "scroll", Kind: FlexKind, Bounds: Rect{X: 5, Y: 40, W: 100, H: 50}}
	local := Rect{X: 2, Y: 3, W: 10, H: 12}
	part := &Widget{ID: "reference", Parent: "owner", Kind: TextKind, Bounds: local}
	for _, w := range []*Widget{scroll, owner, part} {
		addWidget(t, app, w)
	}
	app.Viewport = Rect{W: 400, H: 300}
	for _, transform := range []*Transform{nil, {X: 3, Y: 4}, {Rotation: .2, ScaleX: 1.25, ScaleY: .75, OriginX: .5, OriginY: .5}, {RotationX: .3, RotationY: -.4, Perspective: 500, OriginX: .5, OriginY: .5}} {
		scroll.Transform = transform
		for _, y := range []float64{0, 30, 90} {
			scroll.ScrollY = y
			got, ok := app.PartBounds(owner.ID, local)
			want, _ := app.Bounds(part.ID)
			if !ok || got != want {
				t.Fatalf("scroll=%g transform=%+v: part=%+v reference=%+v", y, transform, got, want)
			}
		}
	}
	owner.Parent = ""
	got, ok := app.PartBounds(owner.ID, local)
	want, _ := app.Bounds(part.ID)
	if !ok || got != want {
		t.Fatalf("raw reparent ignored: got=%+v want=%+v", got, want)
	}
	if _, ok := app.PartBounds("missing", local); ok {
		t.Fatal("absent owner returned geometry")
	}
}
