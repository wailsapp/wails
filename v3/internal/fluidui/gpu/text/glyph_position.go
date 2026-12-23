package text

import (
	"image"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"golang.org/x/image/math/fixed"
)

// GoTextFace returns the shaping face for this glyph, including fallback runs.
// It returns nil for other face implementations. The returned face is shared
// with the shaping cache and must not be modified by the caller.
func (g LazyGlyph) GoTextFace() *GoTextFace {
	im, ok := g.imager.(*goTextLineImager)
	if !ok {
		return nil
	}
	return im.face
}

// ImageAtX realizes a horizontal GoTextFace glyph at its final physical X
// offset. Coverage uses the nearest quarter pixel, like Skia's glyph cache;
// returned bounds include the integer translation for a 1:1 texture copy.
// The glyph's shaping metadata and ordinary Image cache entry are unchanged.
// Other face types and vertical text retain whole-pixel image translation.
func (g LazyGlyph) ImageAtX(x float64) (*gpu.Image, image.Rectangle) {
	if g.ImageBounds.Empty() || math.IsNaN(x) || math.IsInf(x, 0) {
		return nil, image.Rectangle{}
	}
	im, ok := g.imager.(*goTextLineImager)
	if !ok || !im.face.direction().isHorizontal() {
		return g.Image(), g.ImageBounds.Add(image.Pt(int(math.Round(x)), 0))
	}
	// Quantize the complete origin, including shaping offsets and the caller's
	// centering/tracking. Rounding the offset alone loses the glyph's phase.
	bounds, args, hasImage := goTextGlyphImageInfo(im.face, im.args[g.imageIndex].glyph, g.imageOriginAtX(x), 16)
	if !hasImage {
		return nil, bounds
	}
	return im.glyphImageAt(&args), bounds
}

func (g LazyGlyph) imageOriginAtX(x float64) fixed.Point26_6 {
	return fixed.Point26_6{
		X: float64ToFixed26_6(math.Floor((g.OriginX+g.OriginOffsetX+x)*4+0.5) / 4),
		Y: float64ToFixed26_6(g.OriginY + g.OriginOffsetY),
	}
}

// OutlineBoundsAtX returns the exact ImageAtX bounds without creating an image
// for an ordinary horizontal GoTextFace outline. Other glyph forms return false
// so callers can retain their normal realization path. Hinting applied outside
// this package must likewise use its own image bounds.
func (g LazyGlyph) OutlineBoundsAtX(x float64) (image.Rectangle, bool) {
	if g.ImageBounds.Empty() || math.IsNaN(x) || math.IsInf(x, 0) {
		return image.Rectangle{}, false
	}
	im, ok := g.imager.(*goTextLineImager)
	if !ok || !im.face.direction().isHorizontal() {
		return image.Rectangle{}, false
	}
	glyph := im.args[g.imageIndex].glyph
	render := glyph.render
	if render == nil {
		return image.Rectangle{}, false
	}
	render.realizeOnce.Do(render.realize)
	if render.realizedBitmap != nil || render.realizedSVG != nil || len(render.realizedCOLRV0Layers) != 0 || len(render.realizedSegments) == 0 {
		return image.Rectangle{}, false
	}
	bounds, _, hasImage := goTextGlyphImageInfo(im.face, glyph, g.imageOriginAtX(x), 16)
	return bounds, hasImage
}
