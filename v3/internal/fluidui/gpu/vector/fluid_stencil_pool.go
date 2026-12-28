package vector

import (
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// maxStencilPoolPixels is how many pixels of stencil images the pool keeps. A batch that needs one more
// image past it frees the idle images first, those it does not hold; the images the batch holds are
// never freed, so one batch can take the pool beyond it.
const maxStencilPoolPixels = 1 << 26

// stencilPool holds the stencil images of atlas.setPaths, one set for each size.
//
// A stencil is sized by the shape drawn into it, not by what was drawn before, and stands alone in its
// texture with the shape at its origin. Where a stencil is rasterized decides how its vertices round to
// the rasterizer's sub-pixel grid, and a sample that lies within that of a curved edge (a round cap, a
// round join) falls on either side of the edge for one rounding and the other. An image that grew to the
// largest shape drawn so far, and that the texture atlas put wherever it had room, made the same path
// cover a different sample once other paths had been drawn.
type stencilPool struct {
	images map[image.Point][]*gpu.Image
	held   map[image.Point]int // how many images of a size the current batch holds
	pixels int
	limit  int // pixels to keep; maxStencilPoolPixels if zero
}

// stencilSize is the size of the image that holds a stencil of size s: the next of a ladder of sizes
// (see roundUpAtlasSize), so that shapes of about one size share an image.
func stencilSize(s image.Point, maxSize int) image.Point {
	return image.Pt(min(maxSize, roundUpAtlasSize(s.X)), min(maxSize, roundUpAtlasSize(s.Y)))
}

// beginBatch starts a batch, which holds nothing yet. A pool that an earlier batch took past its limit
// is freed then, since none of it is held.
func (p *stencilPool) beginBatch() {
	clear(p.held)
	if p.pixels > p.budget() {
		p.evict()
	}
}

// take returns an image of the given size that the batch does not hold yet, with the part of it that
// the stencil of size used will cover cleared.
func (p *stencilPool) take(size, used image.Point) *gpu.Image {
	if p.images == nil {
		p.images = map[image.Point][]*gpu.Image{}
		p.held = map[image.Point]int{}
	}
	n := p.held[size]
	if n < len(p.images[size]) {
		p.held[size] = n + 1
		img := p.images[size][n]
		sub := img.RecyclableSubImage(image.Rectangle{Max: used})
		sub.Clear()
		sub.Recycle()
		return img
	}
	if p.pixels+size.X*size.Y > p.budget() {
		p.evict()
	}
	p.held[size] = n + 1
	img := gpu.NewImageWithOptions(image.Rectangle{Max: size}, &gpu.NewImageOptions{Unmanaged: true})
	p.images[size] = append(p.images[size], img)
	p.pixels += size.X * size.Y
	return img
}

func (p *stencilPool) budget() int {
	if p.limit > 0 {
		return p.limit
	}
	return maxStencilPoolPixels
}

// evict frees the images the current batch does not hold. What they held belongs to paths already
// drawn, and an image of the same size made later draws the same.
func (p *stencilPool) evict() {
	for size, images := range p.images {
		keep := p.held[size]
		for _, img := range images[keep:] {
			img.Deallocate()
			p.pixels -= size.X * size.Y
		}
		if keep == 0 {
			delete(p.images, size)
			continue
		}
		p.images[size] = images[:keep:keep]
	}
}
