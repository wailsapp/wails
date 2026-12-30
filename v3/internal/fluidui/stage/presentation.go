package stage

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// DrawDirectlyToScreen opts GPU-backed games out of Ebitengine's additional
// logical-size offscreen allocation. Layout still defines logical input coordinates.
func (g *Stage) DrawDirectlyToScreen() bool { return true }

// PaintDue reports whether the next Draw paints anything. Where it does not, and nothing
// else has disturbed the window, its last frame is still the right one to show.
func (g *Stage) PaintDue() bool { return g.needsRasterize() || g.Automation != nil }

func (g *Stage) DrawFinalScreen(screen gpu.FinalScreen, offscreen *gpu.Image, geoM gpu.GeoM) {
	if g.touchSync.busy {
		return
	}
	g.touchSync.busy = true
	defer g.leaveTouchOperation()
	g.drawTexture(screen, geoM)
	g.noteTouchDisplay()
}

// Page is the colour under everything a frame draws.
func (g *Stage) Page() color.NRGBA { return g.Renderer.Theme.Background }

func (g *Stage) drawTexture(screen gpu.FinalScreen, geoM gpu.GeoM) {
	screen.Fill(g.Renderer.Theme.Background)
	if g.texture == nil {
		return
	}
	bounds := g.texture.Bounds()
	options := g.presentationOptions(bounds.Dx(), bounds.Dy(), geoM)
	width, height := float64(bounds.Dx()), float64(bounds.Dy())
	if g.frameScale > 0 {
		width = math.Min(width, float64(g.frameSize.X)*g.frameScale)
		height = math.Min(height, float64(g.frameSize.Y)*g.frameScale)
	}
	if width == float64(bounds.Dx()) && height == float64(bounds.Dy()) {
		screen.DrawImage(g.texture, &options)
		return
	}
	// A ceil-sized backing image can contain painted padding beyond the
	// logical viewport. Keep fractional source pixels, but clip their geometry
	// before the final transform rather than rounding to an integer SubImage.
	var vertices [4]gpu.Vertex
	for i, point := range [4][2]float64{{0, 0}, {width, 0}, {0, height}, {width, height}} {
		x, y := options.GeoM.Apply(point[0], point[1])
		vertices[i] = gpu.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX:   float32(point[0] + float64(bounds.Min.X)),
			SrcY:   float32(point[1] + float64(bounds.Min.Y)),
			ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1,
		}
	}
	screen.DrawTriangles(vertices[:], []uint16{0, 1, 2, 1, 3, 2}, g.texture,
		&gpu.DrawTrianglesOptions{Filter: options.Filter})
}

func (g *Stage) presentationOptions(pixelWidth, pixelHeight int, geoM gpu.GeoM) gpu.DrawImageOptions {
	options := gpu.DrawImageOptions{GeoM: g.textureTransform(pixelWidth, pixelHeight)}
	options.GeoM.Concat(geoM)
	// Match Ebitengine's final-screen policy after combining both transforms.
	// A 2x target on a 2x display is already a one-to-one physical pixel copy.
	x, y := options.GeoM.Element(0, 0), options.GeoM.Element(1, 1)
	switch {
	case !gpu.IsScreenFilterEnabled() || math.Floor(x) == x && math.Floor(y) == y:
		options.Filter = gpu.FilterNearest
	case x < 1 || y < 1:
		options.Filter = gpu.FilterLinear
	default:
		options.Filter = gpu.FilterPixelated
	}
	return options
}
