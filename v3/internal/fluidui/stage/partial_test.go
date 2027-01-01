package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// partialGPU is a backend that only counts, and measures ink like gpudraw: enough for Game to
// decide on a partial frame.
type partialGPU struct {
	width, height int
	boxes         []fluidui.Rect
	has           []bool
	cleared       int
	fills         int
}

func (g *partialGPU) Close()                                             {}
func (g *partialGPU) Clear(color.Color)                                  {}
func (g *partialGPU) Border(fluidui.Rect, float64, float64, color.Color) {}
func (g *partialGPU) Shadow(fluidui.Rect, float64, float64, color.Color) {}
func (g *partialGPU) Clip(_ fluidui.Rect, _ float64, draw func())        { draw() }
func (g *partialGPU) Opacity(_ float64, draw func())                     { draw() }
func (g *partialGPU) Outside(_ fluidui.Rect, _ float64, draw func())     { draw() }
func (g *partialGPU) Portal(draw func())                                 { draw() }
func (g *partialGPU) Measure(s string, size float64, _ int) (float64, float64) {
	return float64(len(s)) * size / 2, size * 1.2
}
func (g *partialGPU) Text(fluidui.Rect, string, float64, int, color.Color, bool, float64) {}
func (g *partialGPU) Line([][2]float64, float64, color.Color)                             {}
func (g *partialGPU) Polygon([][2]float64, color.Color)                                   {}
func (g *partialGPU) Bitmap(*image.RGBA, fluidui.Rect, fluidui.Rect)                      {}
func (g *partialGPU) NewLayer(int, int) (uihost.Backend[fluidui.Rect], error) {
	return &partialGPU{}, nil
}
func (g *partialGPU) DrawLayer(uihost.Backend[fluidui.Rect], fluidui.Rect, fluidui.Rect) error {
	return nil
}
func (g *partialGPU) Flush() {}

func (g *partialGPU) Fill(b fluidui.Rect, _ float64, _ color.Color) {
	g.fills++
	if n := len(g.boxes) - 1; n >= 0 {
		if g.has[n] {
			x0, y0 := min(g.boxes[n].X, b.X), min(g.boxes[n].Y, b.Y)
			g.boxes[n] = fluidui.Rect{X: x0, Y: y0, W: max(g.boxes[n].X+g.boxes[n].W, b.X+b.W) - x0, H: max(g.boxes[n].Y+g.boxes[n].H, b.Y+b.H) - y0}
		} else {
			g.boxes[n], g.has[n] = b, true
		}
	}
}

func (g *partialGPU) InkBegin() {
	g.boxes, g.has = append(g.boxes, fluidui.Rect{}), append(g.has, false)
}
func (g *partialGPU) InkEnd() fluidui.Rect {
	n := len(g.boxes) - 1
	box, has := g.boxes[n], g.has[n]
	g.boxes, g.has = g.boxes[:n], g.has[:n]
	if !has {
		return fluidui.Rect{}
	}
	if n > 0 {
		g.Fill(box, 0, nil)
		g.fills--
	}
	return box
}
func (g *partialGPU) Limit(_ fluidui.Rect, draw func())     { draw() }
func (g *partialGPU) ClearRegion(fluidui.Rect, color.Color) { g.cleared++ }
func (g *partialGPU) ReadsTarget() bool                     { return false }

func newPartialGame(t *testing.T) (*Stage, *partialGPU, *int) {
	t.Helper()
	fake := &partialGPU{width: 300, height: 200}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 200, 1, fluidui.NeutralLight(), fake)
	if err != nil {
		t.Fatal(err)
	}
	pageChanged := 0
	app := fluidui.NewUI()
	page := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Paint:  func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, color.NRGBA{R: 255, A: 255}) },
		Update: func() bool { pageChanged++; return pageChanged%2 == 0 },
	}).ID("page").WithBounds(fluidui.Rect{X: 0, Y: 30, W: 200, H: 170})
	head := fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, color.NRGBA{G: 255, A: 255}) }).ID("head").WithBounds(fluidui.Rect{W: 300, H: 30})
	if err := app.AddTree(head, page); err != nil {
		t.Fatal(err)
	}
	target := gpu.NewImage(300, 200)
	t.Cleanup(target.Dispose)
	g := &Stage{Width: 300, Height: 200, UI: app, Renderer: r, OnDemand: true, PartialSurface: "page", GPUFrame: func() *gpu.Image { return target }}
	t.Cleanup(g.Close)
	app.Viewport = fluidui.Rect{W: 300, H: 200}
	return g, fake, &pageChanged
}

func (g *Stage) drawFrame(t *testing.T) {
	t.Helper()
	if err := g.renderFrame(); err != nil {
		t.Fatal(err)
	}
}

func TestPartialFramesDrawTheSurfaceOnlyAfterAFullFrame(t *testing.T) {
	g, fake, _ := newPartialGame(t)
	g.Invalidate()
	g.drawFrame(t)
	if s := g.PartialStats(); s.Full != 1 || s.Partial != 0 {
		t.Fatalf("first frame: %+v", s)
	}
	for i := 0; i < 3; i++ {
		g.InvalidatePaint()
		g.drawFrame(t)
	}
	if s := g.PartialStats(); s.Full != 1 || s.Partial != 3 || fake.cleared != 3 {
		t.Fatalf("a page-only invalidation should draw the page alone: %+v, regions cleared %d", s, fake.cleared)
	}
	if !g.frameValid {
		t.Fatal("a partial frame left the frame invalid")
	}
	g.Invalidate()
	g.drawFrame(t)
	if s := g.PartialStats(); s.Full != 2 || s.Partial != 3 {
		t.Fatalf("an interface change must draw it all: %+v", s)
	}
	g.InvalidatePaint()
	g.drawFrame(t)
	if s := g.PartialStats(); s.Partial != 4 {
		t.Fatalf("a full frame did not make the next one partial: %+v", s)
	}
}

func TestPartialFramesNeedTheHostsWord(t *testing.T) {
	for name, set := range map[string]func(*Stage){
		"no surface named":    func(g *Stage) { g.PartialSurface = "" },
		"not on demand":       func(g *Stage) { g.OnDemand = false },
		"a Paint hook":        func(g *Stage) { g.Paint = func(*fluidui.Renderer) {} },
		"a PaintPrepared":     func(g *Stage) { g.PaintPrepared = func(*fluidui.Renderer) {} },
		"a named widget gone": func(g *Stage) { g.PartialSurface = "missing" },
	} {
		t.Run(name, func(t *testing.T) {
			g, _, _ := newPartialGame(t)
			set(g)
			g.Invalidate()
			g.drawFrame(t)
			g.InvalidatePaint()
			g.drawFrame(t)
			if s := g.PartialStats(); s.Partial != 0 {
				t.Fatalf("drew a partial frame: %+v", s)
			}
		})
	}
}

func TestPartialFramesAreRefusedWhenTheInterfaceMovedUnderThem(t *testing.T) {
	g, _, _ := newPartialGame(t)
	g.Invalidate()
	g.drawFrame(t)
	// anything that invalidates the frame by other means than InvalidatePaint is the interface
	for name, change := range map[string]func(){
		"pointer on a native widget": func() { g.frameValid, g.fullPending = false, true },
		"layout":                     func() { g.layoutReady = false; g.InvalidatePaint() },
		"a widget moved":             func() { w, _ := g.UI.Lookup("page"); w.Bounds.X++; g.InvalidatePaint() },
	} {
		before := g.PartialStats().Partial
		change()
		g.drawFrame(t)
		if g.PartialStats().Partial != before {
			t.Errorf("%s: drew a partial frame", name)
		}
		g.InvalidatePaint() // (the full frame made a picture to draw over again)
		g.drawFrame(t)
		if g.PartialStats().Partial != before+1 {
			t.Errorf("%s: the frame after a full one was not partial: %+v", name, g.PartialStats())
		}
	}
}

func TestSurfaceOnlyUpdatesInvalidateOnlyPaint(t *testing.T) {
	g, _, changed := newPartialGame(t)
	g.Invalidate()
	g.drawFrame(t)
	g.fullPending = false
	*changed = 1 // (its next Update reports a change)
	g.animationStart = time.Now().Add(-time.Second)
	g.updateComponents()
	if g.fullPending || g.frameValid {
		t.Fatalf("a page's own change: fullPending=%v frameValid=%v", g.fullPending, g.frameValid)
	}
	g.PartialSurface = ""
	*changed = 1
	g.updateComponents()
	if !g.fullPending {
		t.Fatal("without a PartialSurface the change must invalidate the interface")
	}
}

func TestInputTheSurfaceTookDoesNotInvalidateTheInterface(t *testing.T) {
	g, _, _ := newPartialGame(t)
	g.Invalidate()
	g.drawFrame(t)
	g.pointerKnown, g.pointerInside = true, true
	for name, c := range map[string]struct {
		surface, changed bool
		wantFull         bool
	}{
		"the page took the move":                     {surface: true, wantFull: false},
		"the move reached the interface":             {surface: false, wantFull: true},
		"the page took the move, a key changed more": {surface: true, changed: true, wantFull: true},
	} {
		g.fullPending, g.frameValid = false, true
		g.pointerSurface = c.surface
		g.noteInput(120, 90, false, c.changed) // (the pointer moved from where it was)
		if g.fullPending != c.wantFull {
			t.Errorf("%s: fullPending %v, want %v", name, g.fullPending, c.wantFull)
		}
		if g.frameValid {
			t.Errorf("%s: the frame was left valid", name)
		}
		g.pointerX, g.pointerY = 0, 0
	}
	g.PartialSurface = ""
	g.fullPending, g.frameValid, g.pointerSurface = false, true, true
	g.noteInput(130, 90, false, false)
	if !g.fullPending {
		t.Error("without a PartialSurface a move must invalidate the interface")
	}
}
