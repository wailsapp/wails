package fluidui

import (
	"image/color"
	"testing"
)

func TestHitTestLetsWhatItRefusesThroughToWhatIsBeneath(t *testing.T) {
	view := NewUI()
	var pressed []string
	press := func(id string) func(PointerEvent) bool {
		return func(ev PointerEvent) bool {
			if ev.Phase == PointerPress {
				pressed = append(pressed, id)
			}
			return true
		}
	}
	under := &Widget{ID: "under", Kind: CustomKind, Bounds: Rect{W: 100, H: 100}, Paint: func(*Renderer, Rect) {}, OnPointer: press("under")}
	var askedX, askedY float64
	shaped := &Widget{ID: "shaped", Kind: CustomKind, Bounds: Rect{X: 20, Y: 20, W: 60, H: 60}, Paint: func(*Renderer, Rect) {}, OnPointer: press("shaped"),
		HitTest: func(x, y float64) bool { askedX, askedY = x, y; return x < 10 }}
	if err := view.AddWidgets(under, shaped); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 200, H: 200}); err != nil {
		t.Fatal(err)
	}
	view.PointerDown(25, 30)
	view.PointerUp(25, 30)
	if askedX != 5 || askedY != 10 {
		t.Fatalf("HitTest was asked about %v,%v, not a point from the widget's corner", askedX, askedY)
	}
	view.PointerDown(60, 30)
	view.PointerUp(60, 30)
	if len(pressed) != 2 || pressed[0] != "shaped" || pressed[1] != "under" {
		t.Fatalf("pressed %v", pressed)
	}
}

func TestStrokeDashedLeavesGaps(t *testing.T) {
	r, err := NewRenderer(100, 20, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.Clear()
	r.StrokeDashed([][2]float64{{0, 10}, {100, 10}}, 4, color.NRGBA{A: 255}, []float64{10, 10}, 0)
	img := r.Image()
	on, off := img.RGBAAt(5, 10), img.RGBAAt(15, 10)
	if on == off {
		t.Fatalf("no gap: %v and %v", on, off)
	}
}
