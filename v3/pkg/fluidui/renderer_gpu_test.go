package fluidui

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"unicode/utf8"
)

// recordingGPU records API dispatch only. It has no native context, pixel
// buffer, or GPU driver dependency; actual GPU output is validated separately.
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
	g.geometryHash = (g.geometryHash ^ uint64(argb(c))) * 1099511628211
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
func (g *recordingGPU) Line([][2]float64, float64, color.Color) { g.lines++ }
func (g *recordingGPU) Polygon([][2]float64, color.Color)       { g.polygons++ }
func (g *recordingGPU) Bitmap(*image.RGBA, Rect, Rect)          { g.bitmaps++ }

func (g *recordingGPU) NewLayer(width, height int) (gpuBackend, error) {
	layer := &recordingGPU{width: width, height: height, scale: g.scale, opacity: 1}
	g.layers = append(g.layers, layer)
	return layer, nil
}

func (g *recordingGPU) DrawLayer(source gpuBackend, _, destination Rect) error {
	layer := source.(*recordingGPU)
	g.blits = append(g.blits, recordedGPUBlit{source: layer, destination: destination, generation: layer.fullFills, opacity: g.opacity, clips: slices.Clone(g.clips)})
	return nil
}

func gpuRoutingRenderer(t *testing.T, width, height int, scale float64, theme Theme) (*Renderer, *recordingGPU) {
	t.Helper()
	backend := &recordingGPU{width: width, height: height, scale: scale, opacity: 1}
	r, err := newGPURenderer(width, height, scale, theme, backend)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r, backend
}

func assertOnlyGPUStorage(t *testing.T, r *Renderer) {
	t.Helper()
	if !r.GPU() || r.skia != nil || r.context != 0 || r.surface != 0 || r.pangoContext != 0 {
		t.Fatal("GPU painting allocated or switched to a CPU renderer")
	}
	for _, layer := range r.layers {
		assertOnlyGPUStorage(t, layer)
	}
}

func TestGPURendererRejectsCPUFrameReadbackAndOwnsLayers(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 400, 300, 2, NeutralDark())
	layer, err := r.layer("scene", 120, 80)
	if err != nil {
		t.Fatal(err)
	}
	assertOnlyGPUStorage(t, layer)
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("GPU Renderer.Image silently allowed a CPU frame readback")
			}
		}()
		r.Image()
	}()
	r.Close()
	r.Close()
	if backend.closed != 1 || backend.layers[0].closed != 1 {
		t.Fatal("GPU frame and layer textures were not closed exactly once")
	}
}
