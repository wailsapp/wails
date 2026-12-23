package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// These tests queue GPU commands without initializing a device or reading pixels.
func TestGPUFrameOwnsStorageAcrossRendererResize(t *testing.T) {
	target := gpu.NewImage(333, 257)
	calls := 0
	g := &Stage{Width: 333, Height: 257, GPUFrame: func() *gpu.Image { calls++; return target }}
	defer g.Close()
	if err := g.submitFrame(); err != nil {
		t.Fatal(err)
	}
	if g.texture == target || g.texture.Bounds() != target.Bounds() || calls != 1 {
		t.Fatal("completed frame was not copied into independent GPU storage")
	}
	retained, backing := g.texture, g.frameBacking
	target.Clear()
	target.Dispose()
	g.Width, g.Height = 900, 700
	if retained.SubImage(retained.Bounds()) == nil {
		t.Fatal("renderer disposal invalidated the retained frame")
	}
	transform := g.textureTransform(333, 257)
	for _, point := range [][2]float64{{0, 0}, {120, 90}} {
		if x, y := transform.Apply(point[0], point[1]); x != point[0] || y != point[1] {
			t.Fatal("old frame stretched or moved during resize")
		}
	}
	target = nil
	if err := g.submitFrame(); err == nil {
		t.Fatal("missing replacement accepted")
	}
	if g.texture != retained || g.frameBacking != backing || g.frameSize != image.Pt(333, 257) {
		t.Fatal("failed replacement discarded the last frame")
	}
}

func TestMissingGPUFrameFailsWithoutRasterFallback(t *testing.T) {
	for name, provider := range map[string]func() *gpu.Image{
		"absent provider": nil,
		"absent target":   func() *gpu.Image { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			g := &Stage{GPUFrame: provider}
			if err := g.submitFrame(); err == nil {
				t.Fatal("missing GPU frame must fail before attempting a CPU snapshot")
			}
		})
	}
	if err := (&Stage{}).renderFrame(); err == nil {
		t.Fatal("missing GPU provider must fail before any CPU painting")
	}
}

func TestGPUFrameReplacementReusesAndReleasesBoundedStorage(t *testing.T) {
	var target *gpu.Image
	g := &Stage{GPUFrame: func() *gpu.Image { return target }}
	defer g.Close()
	var backing *gpu.Image
	for i, size := range []image.Point{{333, 257}, {350, 300}, {800, 600}, {100, 100}} {
		target = gpu.NewImage(size.X, size.Y)
		g.Width, g.Height = size.X, size.Y
		if err := g.submitFrame(); err != nil {
			t.Fatal(err)
		}
		target.Dispose()
		if g.texture.Bounds().Size() != size || g.frameSize != size {
			t.Fatal("completed frame has stale bounds")
		}
		if i == 1 && g.frameBacking != backing {
			t.Fatal("small resize reallocated retained storage")
		}
		if i > 1 && (g.frameBacking == backing || backing.SubImage(image.Rect(0, 0, 1, 1)) != nil) {
			t.Fatal("grown/shrunk storage not replaced and released")
		}
		backing = g.frameBacking
	}
	g.Close()
	g.Close()
	if g.texture != nil || g.frameBacking != nil || backing.SubImage(image.Rect(0, 0, 1, 1)) != nil {
		t.Fatal("close leaked retained frame")
	}
}

type clearOnlyGPU struct{ uihost.Backend[fluidui.Rect] }

func (clearOnlyGPU) Clear(color.Color) {}
func (clearOnlyGPU) Close()            {}

func newPaintTestGame(t *testing.T, onUpdate bool) (*Stage, *int) {
	t.Helper()
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1, 1, 1, fluidui.NeutralLight(), clearOnlyGPU{})
	if err != nil {
		t.Fatal(err)
	}
	paints := 0
	target := gpu.NewImage(1, 1)
	t.Cleanup(target.Dispose)
	g := &Stage{Width: 1, Height: 1, UI: fluidui.NewUI(), Renderer: r, PaintOnUpdate: onUpdate, GPUFrame: func() *gpu.Image { return target },
		Paint: func(*fluidui.Renderer) { paints++ }}
	t.Cleanup(g.Close)
	return g, &paints
}

func TestUpdateDrivenPaintReusesFrameAndPreservesResizeInput(t *testing.T) {
	g, paints := newPaintTestGame(t, true)
	for _, step := range []struct {
		update  int
		invalid bool
		want    int
	}{
		{1, false, 1}, {1, false, 1}, {2, false, 2}, {2, true, 3}, {3, false, 4},
	} {
		g.frames = step.update
		if step.invalid {
			g.Invalidate()
		}
		g.Draw(nil)
		if *paints != step.want || g.texture == nil || g.texture == g.GPUFrame() || g.layoutError != nil {
			t.Fatalf("step %+v: paints=%d error=%v", step, *paints, g.layoutError)
		}
	}
}

func TestDefaultPaintStillRunsBetweenUpdates(t *testing.T) {
	g, paints := newPaintTestGame(t, false)
	g.Draw(nil)
	g.Draw(nil)
	if *paints != 2 {
		t.Fatalf("default painter ran %d times, want 2", *paints)
	}
}
