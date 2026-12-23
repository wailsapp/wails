package automation

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestInputVisualsFollowDispatchedPointerAndKeepClickAnchored(t *testing.T) {
	var v InputVisuals
	v.Observe(InputEvent{Type: "down", X: 30, Y: 50}, 1)
	if !v.pressed || v.pointerScale(1) >= 1 {
		t.Fatal("mouse down must visibly press the pointer")
	}
	v.Observe(InputEvent{Type: "move", X: 80, Y: 90}, 1.1)
	if v.x != 80 || v.y != 90 || !v.pressed {
		t.Fatal("visual cursor does not exactly follow dispatched drag coordinates")
	}
	if v.rings[0].x != 30 || v.rings[0].y != 50 {
		t.Fatal("moving the pointer moved the original click ring")
	}
	v.Observe(InputEvent{Type: "up", X: 80, Y: 90}, 1.2)
	if v.pressed || v.pointerScale(1.2) >= v.pointerScale(1.3) || v.pointerScale(1.5) != 1 {
		t.Fatal("mouse release does not settle back to its normal scale")
	}
}

func TestInputVisualsInvalidateFinalFadeAndThenSleep(t *testing.T) {
	var v InputVisuals
	if v.Step(0, false) {
		t.Fatal("unused visualiser should remain idle")
	}
	v.Observe(InputEvent{Type: "move", X: 8, Y: 10}, 0)
	if !v.Step(0, false) || v.Step(.5, false) {
		t.Fatal("a pointer should paint once as it moves, then rest")
	}
	if !v.Step(2.1, false) || !v.Step(2.5, false) || v.Step(3, false) {
		t.Fatal("cursor fade must invalidate through its erase frame, then stop")
	}
	v.Observe(InputEvent{Type: "key", Key: "enter"}, 4)
	if !v.Step(4, false) || !v.Step(4.08, false) || !v.Step(4.2, false) || v.Step(4.3, false) {
		t.Fatal("keycaps must settle after their short entrance")
	}
	if !v.Step(5.3, false) || !v.Step(5.9, false) || v.Step(6, false) {
		t.Fatal("keycap fade must repaint its erase frame and become idle")
	}
}

func TestInputVisualsReducedMotionKeepsFeedbackWithoutAnimation(t *testing.T) {
	v := NewInputVisuals()
	v.Observe(InputEvent{Type: "click", X: 50, Y: 70}, 10)
	v.Observe(InputEvent{Type: "key", Key: "tab", Shift: true}, 10)
	f := v.frame(10, true)
	if f.cursorScale != 1 || f.keyboard.rows[2].drop != 0 || f.keyboard.rows[2].opacity != .5 || f.rings[0] == 0 {
		t.Fatal("reduced motion removed feedback or retained animated geometry")
	}
	if !v.Step(10, true) || v.Step(10.1, true) {
		t.Fatal("reduced-motion feedback must hold still")
	}
	if !v.Step(10.3, true) || v.Step(10.4, true) {
		t.Fatal("static click ring must erase once")
	}
	if !v.Step(20, true) || v.Step(21, true) {
		t.Fatal("all feedback must erase and settle")
	}
}

func TestInputVisualsBoundStateAndResetHeldPointer(t *testing.T) {
	var v InputVisuals
	for i := 0; i < 1000; i++ {
		v.Observe(InputEvent{Type: "click", X: float64(i)}, float64(i)/100)
	}
	if len(v.rings) != 8 || v.ringNext < 0 || v.ringNext >= 8 {
		t.Fatal("click history must remain bounded")
	}
	v.Observe(InputEvent{Type: "down"}, 11)
	v.Step(12, true)
	if v.Step(30, true) || v.frame(30, true).cursorAlpha != 1 {
		t.Fatal("reduced-motion held pointer must remain visible without repainting")
	}
	v.Observe(InputEvent{Type: "reset"}, 31)
	if !v.Step(31, false) || v.pointer || v.pressed || len(v.keyboard.active.caps) != 0 || v.Step(32, false) {
		t.Fatal("reset must clear the held pointer and erase feedback once")
	}
}

// Embedding the unimplemented interface makes any unexpected CPU bitmap or
// layer fallback panic. Only the intended GPU vector/surface calls are supplied.
type visualsGPU struct {
	uihost.Backend[fluidui.Rect]
	polygons [][][2]float64
	inks     []color.NRGBA
	styles   []fluidui.SurfaceStyle
	borders  []fluidui.Rect
	texts    []string
	surfaces []fluidui.Rect
}

func (g *visualsGPU) Close()                                  {}
func (g *visualsGPU) Fill(fluidui.Rect, float64, color.Color) {}
func (g *visualsGPU) Border(b fluidui.Rect, _, _ float64, _ color.Color) {
	g.borders = append(g.borders, b)
}
func (g *visualsGPU) Polygon(p [][2]float64, ink color.Color) {
	g.polygons = append(g.polygons, append([][2]float64(nil), p...))
	g.inks = append(g.inks, color.NRGBAModel.Convert(ink).(color.NRGBA))
}
func (g *visualsGPU) Text(_ fluidui.Rect, s string, _ float64, _ int, _ color.Color, _ bool, _ float64) {
	g.texts = append(g.texts, s)
}
func (g *visualsGPU) Compose(_ fluidui.Rect, _ fluidui.Composition, draw func()) { draw() }
func (g *visualsGPU) DrawSurface(b fluidui.Rect, style fluidui.SurfaceStyle) bool {
	g.surfaces = append(g.surfaces, b)
	g.styles = append(g.styles, style)
	return true
}

func TestInputVisualsDrawGPUFeedbackInsideSmallViewport(t *testing.T) {
	gpu := &visualsGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 400, 300, 1, fluidui.NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	v := NewInputVisuals()
	v.Observe(InputEvent{Type: "click", X: 40, Y: 50}, 0)
	v.Observe(InputEvent{Type: "key", Key: "page-down", Control: true, Alt: true, Shift: true, Meta: true}, 0)
	viewport := fluidui.Rect{X: 10, Y: 20, W: 180, H: 200}
	v.Draw(r, viewport, .1, false)
	if len(gpu.polygons) != 3 || len(gpu.texts) != 5 || len(gpu.surfaces) != 5 || len(gpu.borders) != 1 {
		t.Fatalf("missing GPU cursor, click ring, or chord: polygons=%d texts=%d surfaces=%d borders=%d", len(gpu.polygons), len(gpu.texts), len(gpu.surfaces), len(gpu.borders))
	}
	for _, b := range gpu.surfaces[1:] {
		if b.X < viewport.X || b.X+b.W > viewport.X+viewport.W || b.Y < viewport.Y || b.Y+b.H > viewport.Y+viewport.H {
			t.Fatalf("keycap escaped small viewport: %+v", b)
		}
	}
	if gpu.polygons[1][0] != ([2]float64{40, 50}) {
		t.Fatal("cursor hotspot must align with actual dispatched coordinates")
	}
	gpu.polygons, gpu.texts, gpu.surfaces, gpu.borders = nil, nil, nil, nil
	v.Draw(r, viewport, 3, false)
	if len(gpu.polygons)+len(gpu.texts)+len(gpu.surfaces)+len(gpu.borders) != 0 {
		t.Fatal("expired feedback still draws")
	}
}
