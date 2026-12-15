package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The frame scenarios of the retained-frame work (#314): what one frame costs in the cases
// it is meant to make cheaper. They print FrameStats and check nothing; run them with
//
//	FLUIDUI_NATIVE_TESTS=1 FLUIDUI_FRAME_SCENARIOS=1 go test ./stage -run FrameScenarios -v
//
// on a software device, to compare a change against the numbers before it.

const scenarioWidth, scenarioHeight, scenarioScale = 1360, 880, 2

type frameScenario struct {
	name   string
	build  func() *fluidui.UI
	step   func(g *Stage, frame int) // the change of one frame, before it is drawn
	frames int
}

func frameScenarios() []frameScenario {
	return []frameScenario{
		{name: "hover sweep (variety gallery)", frames: 240, build: func() *fluidui.UI {
			app, _ := gallery.VarietyGallery(fluidui.NeutralLight())
			return app
		}, step: func(g *Stage, frame int) {
			x := float64(20 + frame*5%(scenarioWidth-40))
			y := float64(60 + frame*3%(scenarioHeight-120))
			g.UI.PointerMove(x, y)
			g.Invalidate()
		}},
		{name: "hover sweep (fluidui workspace)", frames: 240, build: fluiduiWorkspace, step: func(g *Stage, frame int) {
			x := float64(20 + frame*5%(scenarioWidth-40))
			y := float64(60 + frame*3%(scenarioHeight-120))
			g.UI.PointerMove(x, y)
			g.Invalidate()
		}},
		{name: "idle spinner (fluidui workspace)", frames: 240, build: func() *fluidui.UI {
			app := fluiduiWorkspace()
			if err := app.Add(&fluidui.Widget{ID: "scenario-spinner", Kind: fluidui.SpinnerKind, Bounds: fluidui.Rect{X: scenarioWidth - 40, Y: 12, W: 20, H: 20}}); err != nil {
				panic(err)
			}
			return app
		}, step: func(g *Stage, frame int) {
			g.UI.Update(time.Duration(frame) * time.Second / 60)
			g.InvalidatePaint()
		}},
		{name: "wheel through 1,000 rows", frames: 240, build: scenarioRows, step: func(g *Stage, frame int) {
			dy := 40.
			if frame >= 120 {
				dy = -40
			}
			g.UI.Wheel(400, 400, 0, dy)
			g.UI.StepScroll(1.0 / 60) // (the wheel eases towards its target as the frames go)
			g.Invalidate()
		}},
		{name: "idle spinner", frames: 240, build: func() *fluidui.UI {
			app, _ := gallery.VarietyGallery(fluidui.NeutralLight())
			if err := app.Add(&fluidui.Widget{ID: "scenario-spinner", Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: scenarioWidth - 40, Y: 12, W: 20, H: 20},
				Paint: func(r *fluidui.Renderer, b fluidui.Rect) { r.Spinner(b, app.AnimationTime) }}); err != nil {
				panic(err)
			}
			return app
		}, step: func(g *Stage, frame int) {
			g.UI.AnimationTime = float64(frame) / 60
			g.InvalidatePaint()
		}},
	}
}

func fluiduiWorkspace() *fluidui.UI {
	d, err := fluiduidemo.NewWorkspace(false)
	if err != nil {
		panic(err)
	}
	return d.UI
}

func scenarioRows() *fluidui.UI {
	app := fluidui.NewUI()
	add := func(w *fluidui.Widget) {
		if err := app.Add(w); err != nil {
			panic(err)
		}
	}
	add(&fluidui.Widget{ID: "rows", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 20, Y: 20, W: 760, H: 820}})
	for i := range 1000 {
		add(&fluidui.Widget{ID: fmt.Sprintf("row-%d", i), Parent: "rows", Kind: fluidui.ButtonKind, Variant: "outline",
			Text: fmt.Sprintf("Row %04d · the quick brown fox jumps over the lazy dog", i), Bounds: fluidui.Rect{Y: float64(i) * 36, W: 720, H: 32}})
	}
	return app
}

func TestFrameScenarios(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_FRAME_SCENARIOS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_FRAME_SCENARIOS=1 to measure the frame scenarios")
	}
	for _, s := range frameScenarios() {
		t.Run(s.name, func(t *testing.T) {
			backend, err := gpudraw.New(scenarioWidth*scenarioScale, scenarioHeight*scenarioScale, scenarioScale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, scenarioWidth*scenarioScale, scenarioHeight*scenarioScale, scenarioScale, fluidui.NeutralLight(), backend)
			if err != nil {
				backend.Close()
				t.Fatal(err)
			}
			g := &Stage{UI: s.build(), Renderer: r, Width: scenarioWidth, Height: scenarioHeight, OnDemand: true,
				GPUFrame: func() *gpu.Image { return backend.Image() }, scaleState: scaleState{windowAnchored: true}}
			defer g.Close()
			g.UI.Viewport = fluidui.Rect{W: scenarioWidth, H: scenarioHeight}
			g.Draw(nil) // (the first frame: layout, glyphs and textures)
			g.ResetFrameStats()
			started := time.Now()
			for frame := range s.frames {
				s.step(g, frame)
				g.Draw(nil)
			}
			pixels := make([]byte, 4*scenarioWidth*scenarioScale*scenarioHeight*scenarioScale)
			backend.Image().ReadPixels(pixels) // (wait for the GPU, so the wall time includes it)
			wall := time.Since(started)
			st := g.FrameStats()
			full := float64(scenarioWidth * scenarioScale * scenarioHeight * scenarioScale)
			t.Logf("%-32s frames %d (full %d, partial %d, nothing %d)  draw p50 %v p95 %v max %v  repainted %.2f%% of the window per frame  wall %v/frame",
				s.name, st.Draws, st.Full, st.Partial, st.Nothing, st.DrawP50.Round(time.Microsecond), st.DrawP95.Round(time.Microsecond), st.DrawMax.Round(time.Microsecond),
				100*float64(st.RepaintedPixels)/full/float64(max(1, st.Draws)), (wall / time.Duration(s.frames)).Round(time.Microsecond))
			t.Logf("  per frame: %d entries, %d copied", g.RetainedStats().Entries/s.frames, g.RetainedStats().Copied/s.frames)
			rs := g.RetainedStats()
			t.Logf("  retained %+v; %.1f%% of the entries recorded drawing", rs, 100*float64(rs.Entries-rs.Copied)/float64(max(1, rs.Entries)))
		})
	}
}
