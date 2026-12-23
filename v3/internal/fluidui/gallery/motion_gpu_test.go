package gallery

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGPURendererMotionRoutesWidgetsAndDenseParticles(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 1360, 900, 1, NeutralDark())
	d := motionDemoFixture(t, 1360, 900)
	d.UI.MeasureWidget = r.MeasureWidget
	if err := d.SetShape("wails"); err != nil {
		t.Fatal(err)
	}
	d.SetPlaying(false)
	d.Paint(r)
	d.UI.Draw(r)
	r.Flush()
	assertOnlyGPUStorage(t, r)
	layer := d.sceneFrames["wails"].backend.(*recordingGPU)
	if backend.texts < 20 || backend.lines == 0 || backend.fills < 20 || backend.flushes != 1 {
		t.Fatalf("real workspace widgets did not reach GPU operations: %+v", backend)
	}
	if layer.fills < 12000 || layer.lines == 0 || layer.fullFills != 1 {
		t.Fatalf("dense flag was not drawn once on the GPU scene layer: fills=%d lines=%d scenes=%d", layer.fills, layer.lines, layer.fullFills)
	}
	if backend.bitmaps != 0 || layer.bitmaps != 0 {
		t.Fatal("live widgets or particles were replaced with CPU bitmap uploads")
	}
	if len(backend.layers) != 4 {
		t.Fatalf("expected one retained GPU texture per study, got %d", len(backend.layers))
	}
	var shared int
	for _, blit := range backend.blits {
		if blit.source == layer {
			shared++
			if blit.generation != 1 {
				t.Fatal("main canvas and preview observed different scene generations")
			}
		}
	}
	if shared != 2 {
		t.Fatalf("canvas and preview must sample the same texture twice, got %d", shared)
	}
	d.Paint(r)
	d.UI.Draw(r)
	if layer.fullFills != 1 || len(backend.layers) != 4 {
		t.Fatal("unchanged scene repainted or reallocated its GPU texture")
	}
	for _, change := range []string{"time", "camera"} {
		before := layer.geometryHash
		generation := layer.fullFills
		if change == "time" {
			d.Seek(7)
		} else {
			focusWidget(d.UI, byID(d.UI, "motion-rotation"), true)
			d.UI.KeyDown(KeyRight, false)
		}
		backend.blits = nil
		d.Paint(r)
		d.UI.Draw(r)
		if layer.fullFills != generation+1 || layer.geometryHash == before {
			t.Fatalf("%s did not redraw exactly one changed GPU scene", change)
		}
		if d.sceneFrames["wails"].backend != layer || len(backend.layers) != 4 {
			t.Fatalf("%s reallocated the retained scene texture", change)
		}
		for _, blit := range backend.blits {
			if blit.source == layer && blit.generation != generation+1 {
				t.Fatalf("%s left a preview using the old GPU scene", change)
			}
		}
	}
}

func TestGPURendererDragGhostSharesLiveTextureAndAvoidsCanvas(t *testing.T) {
	r, backend := gpuRoutingRenderer(t, 1360, 900, 1, NeutralDark())
	d := motionDemoFixture(t, 1360, 900)
	d.UI.MeasureWidget = r.MeasureWidget
	d.SetPlaying(false)
	d.Paint(r)
	d.UI.Draw(r)
	scene := d.sceneFrames["helix"].backend.(*recordingGPU)
	first, _ := d.UI.Bounds("motion-helix")
	last, _ := d.UI.Bounds("motion-wails")
	d.UI.PointerDown(first.X+first.W/2, first.Y+first.H/2)
	d.UI.PointerMove(last.X+last.W/2, last.Y+last.H-8)
	assertMotionStudyOrder(t, d, "orbit", "wave", "wails", "helix")
	canvas, _ := d.UI.Bounds("motion-canvas")
	d.UI.PointerMove(canvas.X+canvas.W/2, canvas.Y+canvas.H/2)
	event, active := d.UI.DragState()
	if !active || event.Accepted || event.Target != "" {
		t.Fatalf("canvas accepted the sidebar drag: %+v", event)
	}
	d.SetPlaying(true)
	d.Advance(0)
	if !d.Advance(.25) {
		t.Fatal("playback did not advance during drag")
	}
	backend.blits = nil
	d.Paint(r)
	d.UI.Draw(r)
	if scene.fullFills != 2 || len(backend.layers) != 4 {
		t.Fatal("dragging rerendered the scene per view or allocated new study textures")
	}
	var shared, ghosts int
	for _, blit := range backend.blits {
		if blit.source != scene {
			continue
		}
		shared++
		if blit.generation != 2 {
			t.Fatal("a drag view sampled an old scene generation")
		}
		if math.Abs(blit.opacity-.94) < 1e-9 {
			ghosts++
			if blit.destination.X+blit.destination.W > canvas.X || len(blit.clips) == 0 {
				t.Fatal("drag ghost escaped the sidebar or lost its clipping")
			}
		}
	}
	if shared != 3 || ghosts != 1 {
		t.Fatalf("canvas, mini view and translucent ghost did not reuse the live GPU texture: shared=%d ghosts=%d", shared, ghosts)
	}
	assertOnlyGPUStorage(t, r)
	d.UI.CancelPointer()
	assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
}

func TestMotionSceneRetainedResizeRepaintsPausedSceneOnce(t *testing.T) {
	g := &resizingGPU{recordingGPU: &recordingGPU{width: 800, height: 600, scale: 1}}
	r, _ := NewGPURenderer(uihost.Key{}, 800, 600, 1, NeutralDark(), g)
	defer r.Close()
	demo, err := NewMotionDemo(NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	field := MotionField{Shape: "helix", Count: 100, Time: 2, Spread: 1}
	var first *Renderer
	for i, size := range []image.Point{{320, 240}, {320, 240}, {400, 280}, {400, 280}} {
		layer, err := demo.sceneLayer(r, Rect{W: float64(size.X), H: float64(size.Y)}, field)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = layer
		}
		if layer != first || len(g.children) != 1 || g.children[0].fullFills != i/2+1 {
			t.Fatalf("scene resize replaced its layer or skipped/repeated painting at step %d", i)
		}
	}
}
