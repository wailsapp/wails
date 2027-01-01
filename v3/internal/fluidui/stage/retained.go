package stage

import (
	"context"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"log"
	"os"
	"runtime/trace"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Retained frames (#314): a backend that keeps the picture of the last frame (gpudraw) draws
// a frame only where it differs from that picture. It replaces drawing the PartialSurface
// alone: the surface is one of the things a frame draws, and only what changed is drawn.
//
// FLUIDUI_RETAINED=0, or Immediate, draws every frame whole. FLUIDUI_VERIFY_PARTIAL=1 (or
// VerifyPartial) checks every frame against a whole drawing of it, logs a frame that differs,
// and draws the frames whole from then on.

var retainedOff = os.Getenv("FLUIDUI_RETAINED") == "0"

type retainedBackend interface {
	Retaining() bool
	BeginFrame()
	EndFrame() gpudraw.FrameReport
	VerifyFrame() (x, y, n, steps int)
	DescribeAt(x, y int) string
	Invalidate()
}

// RetainedStats counts the frames drawn on the picture of the last one.
type RetainedStats struct {
	Whole, Partial, Unchanged int
	// Why counts the reasons whole frames gave.
	Why map[string]int
	// Verified and Differed count the frames checked against a whole drawing, and those that
	// differed from it; Steps those that differed only by a step of a channel, which frames
	// drawn alike can (see gpudraw.Backend.VerifyFrame).
	Verified, Differed, Steps int
	// Entries and Copied count the calls the frames recorded, and those of them copied from
	// the frame before instead of drawn (the rest were recorded drawing).
	Entries, Copied int
}

// RetainedStats returns the counts so far.
func (g *Stage) RetainedStats() RetainedStats { return g.retainedStats }

// retained returns the renderer's backend when it draws retained frames.
func (g *Stage) retained() retainedBackend {
	if g.Immediate || retainedOff || g.retainedBroken || g.Renderer == nil || !g.Renderer.GPU() {
		return nil
	}
	var backend retainedBackend
	_ = g.Renderer.WithGPU(uihost.Key{}, func(b uihost.Backend[fluidui.Rect]) error {
		backend, _ = b.(retainedBackend)
		return nil
	})
	if backend == nil || !backend.Retaining() { // (frames are drawn whole: PartialSurface may still draw part of one)
		return nil
	}
	return backend
}

// endRetained ends the frame that renderFrame drew on a retained backend and counts it.
func (g *Stage) endRetained(backend retainedBackend) {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.retained").End()
	}
	report := backend.EndFrame()
	g.retainedRedraw = report.Redraw
	g.repaintPixels = uint64(report.Pixels)
	g.retainedRegions = append(g.retainedRegions[:0], report.Regions...)
	s := &g.retainedStats
	s.Entries += report.Entries
	s.Copied += report.Copied
	switch {
	case report.Whole:
		s.Whole++
		if report.Why != "" {
			if s.Why == nil {
				s.Why = map[string]int{}
			}
			s.Why[report.Why]++
		}
	case len(report.Regions) > 0:
		s.Partial++
		g.retainedPartial = true
	default:
		s.Unchanged++
		g.retainedPartial = true
	}
	if g.VerifyPartial || verifyPartial {
		s.Verified++
		x, y, n, steps := backend.VerifyFrame()
		if steps > 0 && n == 0 {
			s.Steps++
		}
		if n > 0 {
			s.Differed++
			g.retainedBroken = true
			log.Printf("retained frame %d (%d regions %v) differs from a whole drawing in %d bytes, first at (%d,%d): drawing frames whole from now on; drawn there:%s",
				g.DrawCount, len(report.Regions), report.Regions, n, x, y, backend.DescribeAt(x, y))
		}
	}
}

// retainedDrawing is the state of drawing only what changed, on a backend that can (see Immediate).
type retainedDrawing struct {
	retainedBroken  bool // a retained frame differed from a whole drawing: frames are whole
	retainedStats   RetainedStats
	retainedPartial bool              // the frame being drawn was drawn on the picture of the one before
	retainedEnded   bool              // renderFrame ended its retained frame
	retainedRegions []image.Rectangle // what a retained frame drawn in part changed
	retainedRedraw  bool              // the frame is to be drawn again at once (gpudraw.FrameReport.Redraw)
	copied          image.Point       // the size of the frame submitFrame last copied
	repaintPixels   uint64            // the physical pixels the frame being drawn repainted
}
