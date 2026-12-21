package fluidui

import (
	"testing"
	"time"
)

func TestEmbeddedSurfaceInputOwnership(t *testing.T) {
	u := NewUI()
	var events []SurfacePointer
	var text string
	var focused bool
	var wheels, keys, clicks, removed int
	host := idNewEmbeddedSurface("html", EmbeddedSurfaceProps{
		Pointer: func(e SurfacePointer) { events = append(events, e) },
		Text:    func(s string, _ Modifiers) { text += s },
		Key:     func(k Key, _ Modifiers) bool { keys++; return k != KeyTab },
		Focus:   func(v bool) { focused = v },
		Wheel: func(x, y, dx, dy float64) bool {
			if x != 15 || y != 20 || dy != 30 {
				t.Fatalf("incorrect local wheel: %v %v %v", x, y, dy)
			}
			wheels++
			return true
		},
		Removed: func() { removed++ },
	}).WithBounds(Rect{X: 20, Y: 30, W: 120, H: 100})
	native := idButton("native", "Native").OnClick(func() { clicks++ }).WithBounds(Rect{X: 170, Y: 30, W: 100, H: 40})
	if err := u.AddTree(host, native); err != nil {
		t.Fatal(err)
	}
	u.PointerDown(35, 50)
	if !focused || u.Focused() != "html" || len(events) != 1 || events[0] != (SurfacePointer{"down", 15, 20, true}) {
		t.Fatalf("focus/local pointer: %v %v", focused, events)
	}
	u.PointerMove(300, 200)
	u.PointerUp(300, 200)
	if e := events[len(events)-1]; e.Phase != "up" || e.Down || e.X != 280 {
		t.Fatalf("lost capture: %+v", e)
	}
	u.TextInput("abc")
	u.KeyDown(KeyLeft, false)
	u.Wheel(35, 50, 0, 30)
	u.Wheel(180, 50, 0, 30)
	if text != "abc" || keys != 1 || wheels != 1 {
		t.Fatalf("input routing text=%s keys=%d wheels=%d", text, keys, wheels)
	}
	u.KeyDown(KeyTab, false)
	if focused || u.Focused() != "native" {
		t.Fatal("Tab did not leave embedded document")
	}
	u.TextInput("ignored")
	u.PointerDown(180, 50)
	u.PointerUp(180, 50)
	if clicks != 1 || text != "abc" {
		t.Fatal("native neighbour lost input ownership")
	}
	u.PointerDown(35, 50)
	u.CancelPointer()
	u.Update(time.Millisecond)
	if e := events[len(events)-1]; e.Phase != "cancel" || e.Down {
		t.Fatalf("capture cancellation: %+v", e)
	}
	if err := u.Remove("html"); err != nil {
		t.Fatal(err)
	}
	if removed != 1 || focused {
		t.Fatal("surface removal failed to blur and release")
	}
}

func TestEmbeddedSurfacePaintingBorrowsGPUAndClips(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 300, 200, 1, NeutralDark())
	defer r.Close()
	u := NewUI()
	paints := 0
	bounds := Rect{X: 20, Y: 30, W: 120, H: 100}
	e := idNewEmbeddedSurface("html", EmbeddedSurfaceProps{Paint: func(r *Renderer, b Rect) {
		paints++
		if b != bounds {
			t.Fatalf("paint bounds: %v", b)
		}
		if err := r.withGPU(func(g gpuBackend) error {
			if g != backend || len(backend.clips) == 0 || backend.clips[len(backend.clips)-1] != bounds || backend.opacity != .5 {
				t.Fatal("borrowed backend lost clipping/opacity")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}}).WithBounds(bounds).WithOpacity(.5)
	if err := u.AddTree(e); err != nil {
		t.Fatal(err)
	}
	u.Draw(r)
	if paints != 1 || backend.closed != 0 {
		t.Fatalf("paint=%d closed=%d", paints, backend.closed)
	}
	r.Close()
	if err := r.withGPU(func(gpuBackend) error { t.Fatal("borrowed closed backend"); return nil }); err == nil {
		t.Fatal("closed renderer accepted paint")
	}
}
