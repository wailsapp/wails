package stage

import (
	"bytes"
	"image"
	"log"
	"math"
	"os"
)

// PartialStats counts the frames Game drew: all of the interface, or only the
// PartialSurface on the picture of the frame before.
type PartialStats struct {
	Full, Partial int
	// Why counts the full frames drawn while a PartialSurface was set, by what kept them
	// from being partial.
	Why map[string]int
	// Verified and Differed count the partial frames VerifyPartial compared to a full
	// draw, and those that differed from it.
	Verified, Differed int
}

// PartialStats returns the counts so far.
func (g *Stage) PartialStats() PartialStats { return g.partialStats }

var verifyPartial = os.Getenv("FLUIDUI_VERIFY_PARTIAL") != ""

// drawPartial draws the PartialSurface alone when the last frame's picture is still
// the renderer's and the interface has not changed since: it reports whether it
// drew the frame.
func (g *Stage) drawPartial() (bool, error) {
	if why := g.partialBlocker(); why != "" {
		if g.PartialSurface != "" {
			if g.partialStats.Why == nil {
				g.partialStats.Why = map[string]int{}
			}
			g.partialStats.Why[why]++
		}
		return false, nil
	}
	revision := g.invalidations
	if !g.UI.DrawSurface(g.Renderer, g.PartialSurface) {
		return false, nil
	}
	region, scale := g.UI.SurfaceRegion(g.Renderer, g.PartialSurface), g.Renderer.Scale()
	g.repaintPixels = uint64(math.Round(region.W*scale) * math.Round(region.H*scale))
	if g.VerifyPartial || verifyPartial {
		if err := g.verifyPartialFrame(); err != nil {
			return true, err
		}
		g.frameValid = g.layoutReady && revision == g.invalidations
		g.paintedUpdate = g.frames
		return true, nil
	}
	if err := g.submitFrame(); err != nil {
		return true, err
	}
	g.frameValid = g.layoutReady && revision == g.invalidations
	g.paintedUpdate = g.frames
	g.partialStats.Partial++
	return true, nil
}

// partialBlocker says why this frame is drawn in full (empty: it may be partial).
func (g *Stage) partialBlocker() string {
	switch {
	case g.PartialSurface == "":
		return ""
	case g.Renderer == nil || g.UI == nil:
		return "no renderer"
	case g.Automation != nil || g.Paint != nil || g.PaintPrepared != nil:
		return "a hook paints outside the tree"
	case g.fullPending:
		return "the interface changed"
	case !g.layoutReady:
		return "the layout is stale"
	case !g.partialBase:
		if g.partialWhy != "" {
			return g.partialWhy
		}
		return "no full frame to draw over"
	}
	return g.UI.SurfaceBlocker(g.Renderer, g.PartialSurface)
}

// verifyPartialFrame reads back the partial frame, draws the frame in full over it and
// reads that back too, and logs a difference inside the region the partial frame drew
// (the interface outside it may have changed without a repaint: that is not the partial
// frame's to show). The full frame is the one shown.
func (g *Stage) verifyPartialFrame() error {
	region := g.UI.SurfaceRegion(g.Renderer, g.PartialSurface)
	partial := g.readFrame()
	// (control: the same partial draw once more; if its pixels differ, the surface does not
	// paint the same pixels twice in a row, whatever is drawn around it)
	again := false
	if g.UI.DrawSurface(g.Renderer, g.PartialSurface) {
		again = true
	}
	second := g.readFrame()
	g.Renderer.Clear()
	if err := g.prepareLayout(); err != nil {
		return err
	}
	g.UI.DrawPrepared(g.Renderer)
	full := g.readFrame()
	g.partialStats.Verified++
	scale := g.Renderer.Scale()
	area := image.Rect(int(math.Round(region.X*scale)), int(math.Round(region.Y*scale)),
		int(math.Round((region.X+region.W)*scale)), int(math.Round((region.Y+region.H)*scale)))
	if x, y, n := firstDifference(partial, full, g.frameWidth(), area); n > 0 {
		g.partialStats.Differed++
		unstable := again && bytes.Equal(partial, second)
		log.Printf("partial frame %d differs from a full draw in %d bytes of its region %v, first at (%d,%d); drawn twice in a row the partial frame was the same: %v", g.DrawCount, n, area, x, y, unstable)
		i := 4 * (y*g.frameWidth() + x)
		log.Printf("  partial %v, partial again %v, full %v", partial[i:i+4], second[i:i+4], full[i:i+4])
	}
	g.partialStats.Partial++
	return g.submitFrame()
}

func (g *Stage) readFrame() []byte {
	target := g.GPUFrame()
	if target == nil {
		return nil
	}
	pixels := make([]byte, 4*target.Bounds().Dx()*target.Bounds().Dy())
	target.ReadPixels(pixels)
	return pixels
}

func (g *Stage) frameWidth() int {
	if target := g.GPUFrame(); target != nil {
		return target.Bounds().Dx()
	}
	return 1
}

// firstDifference finds where the pixels of a and b (rows of width pixels) differ within area.
func firstDifference(a, b []byte, width int, area image.Rectangle) (x, y, n int) {
	x, y = -1, -1
	for py := area.Min.Y; py < area.Max.Y; py++ {
		if rowsAlike(a, b, width, py, area) { // (most rows of a checked frame are)
			continue
		}
		for px := area.Min.X; px < area.Max.X; px++ {
			i := 4 * (py*width + px)
			if i < 0 || i+4 > len(a) || i+4 > len(b) {
				continue
			}
			for k := 0; k < 4; k++ {
				if a[i+k] != b[i+k] {
					if n == 0 {
						x, y = px, py
					}
					n++
				}
			}
		}
	}
	return
}

// partialDrawing is the state of drawing a PartialSurface on the last frame's picture.
type partialDrawing struct {
	partialWhy     string
	pointerSurface bool // the embedded surface took the pointer move of this update
	partialBase    bool // the renderer holds the picture of a full frame, which DrawSurface may paint over
	fullPending    bool // the interface changed since the last frame: draw all of it
	partialStats   PartialStats
}
