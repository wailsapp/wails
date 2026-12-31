package gallery

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"unicode/utf8"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// recordingGPU is a GPU backend that counts what reaches it.
type recordingGPU struct {
	width, height                  int
	scale, opacity                 float64
	closed, fills, lines, polygons int
	texts, bitmaps, flushes        int
	textOpacity                    float64
	fullFills                      int
	geometryHash                   uint64
	clips                          []Rect
	layers                         []*recordingGPU
	blits                          []recordedGPUBlit
}

type recordedGPUBlit struct {
	source      *recordingGPU
	destination Rect
	generation  int
	opacity     float64
	clips       []Rect
}

func (g *recordingGPU) Close()                                     { g.closed++ }
func (g *recordingGPU) Clear(color.Color)                          {}
func (g *recordingGPU) Flush()                                     { g.flushes++ }
func (g *recordingGPU) Border(Rect, float64, float64, color.Color) {}
func (g *recordingGPU) Shadow(Rect, float64, float64, color.Color) {}
func (g *recordingGPU) Outside(_ Rect, _ float64, draw func())     { draw() }
func (g *recordingGPU) Fill(b Rect, radius float64, c color.Color) {
	g.fills++
	if b == (Rect{W: float64(g.width) / g.scale, H: float64(g.height) / g.scale}) {
		g.fullFills++
		g.geometryHash = 14695981039346656037
	}
	for _, v := range [...]float64{b.X, b.Y, b.W, b.H, radius} {
		g.geometryHash = (g.geometryHash ^ math.Float64bits(v)) * 1099511628211
	}
	r, gr, bl, a := c.RGBA()
	g.geometryHash = (g.geometryHash ^ uint64(r)<<48 ^ uint64(gr)<<32 ^ uint64(bl)<<16 ^ uint64(a)) * 1099511628211
}
func (g *recordingGPU) Clip(b Rect, _ float64, draw func()) {
	g.clips = append(g.clips, b)
	defer func() { g.clips = g.clips[:len(g.clips)-1] }()
	draw()
}
func (g *recordingGPU) Opacity(alpha float64, draw func()) {
	previous := g.opacity
	g.opacity *= alpha
	defer func() { g.opacity = previous }()
	draw()
}
func (g *recordingGPU) Portal(draw func()) {
	previous := g.clips
	g.clips = nil
	defer func() { g.clips = previous }()
	draw()
}
func (g *recordingGPU) Measure(label string, size float64, _ int) (float64, float64) {
	return float64(utf8.RuneCountInString(label)) * size * .5, size * 1.2
}
func (g *recordingGPU) Text(Rect, string, float64, int, color.Color, bool, float64) {
	g.texts++
	g.textOpacity = g.opacity
}
func (g *recordingGPU) Line([][2]float64, float64, color.Color)          { g.lines++ }
func (g *recordingGPU) Polygon([][2]float64, color.Color)                { g.polygons++ }
func (g *recordingGPU) Bitmap(*image.RGBA, Rect, Rect)                   { g.bitmaps++ }
func (g *recordingGPU) DrawIcon(Rect, lucide.Icon, float64, color.NRGBA) {}
func (g *recordingGPU) NewLayer(width, height int) (uihost.Backend[Rect], error) {
	layer := &recordingGPU{width: width, height: height, scale: g.scale, opacity: 1}
	g.layers = append(g.layers, layer)
	return layer, nil
}
func (g *recordingGPU) DrawLayer(source uihost.Backend[Rect], _, destination Rect) error {
	layer := source.(*recordingGPU)
	g.blits = append(g.blits, recordedGPUBlit{source: layer, destination: destination, generation: layer.fullFills, opacity: g.opacity, clips: slices.Clone(g.clips)})
	return nil
}

// resizingGPU is a recording backend that resizes in place.
type resizingGPU struct {
	*recordingGPU
	resizes  []image.Point
	children []*resizingGPU
}

func (g *resizingGPU) Resize(width, height int) error {
	g.resizes = append(g.resizes, image.Pt(width, height))
	g.width, g.height = width, height
	return nil
}

func (g *resizingGPU) NewLayer(width, height int) (uihost.Backend[Rect], error) {
	child := &resizingGPU{recordingGPU: &recordingGPU{width: width, height: height, scale: g.scale}}
	g.children = append(g.children, child)
	return child, nil
}

// labelGPU records the text that reaches the backend.
type labelGPU struct {
	recordingGPU
	labels []string
}

func (g *labelGPU) Text(b Rect, label string, size float64, weight int, ink color.Color, center bool, spacing float64) {
	g.recordingGPU.Text(b, label, size, weight, ink, center, spacing)
	g.labels = append(g.labels, label)
}

func gpuRoutingRenderer(t *testing.T, width, height int, scale float64, theme Theme) (*Renderer, *recordingGPU) {
	t.Helper()
	backend := &recordingGPU{width: width, height: height, scale: scale, opacity: 1}
	r, err := NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r, backend
}

func assertOnlyGPUStorage(t *testing.T, r *Renderer) {
	t.Helper()
	if !r.GPU() {
		t.Fatal("GPU painting allocated or switched to a CPU renderer")
	}
}

func layoutAt(t *testing.T, app *UI, width, height float64) {
	t.Helper()
	if err := app.Layout(Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
}

func addWidget(t *testing.T, app *UI, w *Widget) {
	t.Helper()
	if err := app.Add(w); err != nil {
		t.Fatal(err)
	}
}

func clickElement(t *testing.T, app *UI, id string) {
	t.Helper()
	bounds, ok := app.Bounds(id)
	if !ok {
		t.Fatalf("missing widget %q", id)
	}
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	app.PointerDown(x, y)
	app.PointerUp(x, y)
}

func gesture(app *UI, phase ScrollPhase, dy float64, momentum bool) {
	app.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: dy, Phase: phase, Precise: true, Momentum: momentum})
}

func settleScroll(t *testing.T, app *UI, id string) ScrollState {
	t.Helper()
	for i := 0; i < 240; i++ {
		app.StepScroll(1. / 120)
	}
	s, err := app.ScrollState(id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// activate invokes a control the way the keyboard does.
func activate(app *UI, w *Widget) {
	_ = app.Focus(w.ID)
	app.KeyDown(KeyEnter, false)
}

func allWidgets(app *UI) []*Widget {
	tree, err := app.InspectTree("")
	if err != nil {
		panic(err)
	}
	widgets := make([]*Widget, 0, len(tree))
	for _, entry := range tree {
		widgets = append(widgets, byID(app, entry.ID))
	}
	return widgets
}

func inspect(app *UI, w *Widget) ElementInspection {
	info, err := app.InspectElement(w.ID)
	if err != nil {
		panic(err)
	}
	return info
}

func available(app *UI, w *Widget) bool {
	info := inspect(app, w)
	return info.Visible && info.Enabled
}

func pointVisible(app *UI, w *Widget, x, y float64) bool {
	return inspect(app, w).VisibleBounds.Contains(x, y)
}

func scrollViewport(app *UI, w *Widget) Rect { return inspect(app, w).VisibleBounds }

func scrollExtent(app *UI, w *Widget) (float64, float64) {
	width, height := w.ContentWidth, w.ContentHeight
	for _, id := range inspect(app, w).Children {
		child := byID(app, id)
		if !child.Hidden {
			width = max(width, child.Bounds.X+child.Bounds.W)
			height = max(height, child.Bounds.Y+child.Bounds.H)
		}
	}
	return width, height
}
