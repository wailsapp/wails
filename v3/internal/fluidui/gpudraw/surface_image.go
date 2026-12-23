package gpudraw

import (
	"image"
	"image/color"
	"math"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// paintImageBudget bounds the GPU memory the image layers of surfaces keep. What a
// frame draws stays whatever it costs; older textures go first once it is passed.
const paintImageBudget = 256 << 20

// paintImageMaxSide is the largest side uploaded when the device does not say.
const paintImageMaxSide = 4096

// paintImages holds the textures of surface images. A surface uploads the smallest
// reduction of its bitmap that is at least as large as it shows (see level), so a
// big photo in a small box costs what the box costs and does not shimmer. Reductions
// are made once and kept across frames. A collected bitmap's textures go at the next
// upload: the keys are weak, because a live reload replaces every bitmap of a view.
type paintImages struct {
	textures map[paintImageKey]*paintImage
	bytes    int
	clock    uint64
}

type paintImageKey struct {
	pixels weak.Pointer[image.RGBA]
	level  int
}

type paintImage struct {
	texture *gpu.Image
	bytes   int
	used    uint64
}

// paintImageLevel is how many times to halve an image shown at texels per physical
// pixel, leaving between one and two texels a pixel for the shader to filter. The
// less reduced axis decides, so a stretched image keeps its detail.
func paintImageLevel(width, height int, texels [2]float64, maxSide int) int {
	level := 0
	if ratio := min(texels[0], texels[1]); ratio >= 2 {
		level = int(math.Floor(math.Log2(ratio)))
	}
	if maxSide <= 0 {
		maxSide = paintImageMaxSide
	}
	for max(width>>level, height>>level) > maxSide {
		level++
	}
	return level
}

// reducedSize is the size of an image reduced level times, which is never empty.
func reducedSize(width, height, level int) (int, int) {
	return max(1, width>>level), max(1, height>>level)
}

// reducePixels averages blocks of premultiplied pixels into an image of the given
// size. Every source pixel lands in exactly one block, whatever the sizes.
func reducePixels(source *image.RGBA, width, height int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	bounds := source.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	for y := range height {
		y0, y1 := y*sh/height, (y+1)*sh/height
		row := out.Pix[y*out.Stride:]
		for x := range width {
			x0, x1 := x*sw/width, (x+1)*sw/width
			var sum [4]uint32
			for sy := y0; sy < y1; sy++ {
				line := source.Pix[sy*source.Stride+x0*4 : sy*source.Stride+x1*4]
				for i := 0; i+3 < len(line); i += 4 {
					sum[0] += uint32(line[i])
					sum[1] += uint32(line[i+1])
					sum[2] += uint32(line[i+2])
					sum[3] += uint32(line[i+3])
				}
			}
			count := uint32((y1 - y0) * (x1 - x0))
			for c := range sum {
				row[x*4+c] = uint8((sum[c] + count/2) / count)
			}
		}
	}
	return out
}

// paintImage is the texture to draw pixels with, shown at texels per physical pixel.
func (b *Backend) paintImage(pixels *image.RGBA, texels [2]float64) *gpu.Image {
	cache := &b.shared.images
	bounds := pixels.Bounds()
	level := paintImageLevel(bounds.Dx(), bounds.Dy(), texels, gpu.MaxImageSize())
	key := paintImageKey{weak.Make(pixels), level}
	cache.clock++
	if entry := cache.textures[key]; entry != nil {
		entry.used = cache.clock
		return entry.texture
	}
	source := pixels
	if level > 0 {
		width, height := reducedSize(bounds.Dx(), bounds.Dy(), level)
		source = reducePixels(pixels, width, height)
	}
	texture := gpu.NewImageFromImageWithOptions(source, &gpu.NewImageFromImageOptions{Unmanaged: true})
	size := source.Bounds().Dx() * source.Bounds().Dy()
	b.uploaded(size)
	if cache.textures == nil {
		cache.textures = map[paintImageKey]*paintImage{}
	}
	cache.textures[key] = &paintImage{texture: texture, bytes: size * 4, used: cache.clock}
	cache.bytes += size * 4
	cache.trim(paintImageBudget)
	return texture
}

// trim drops the textures of collected bitmaps, then the oldest until the cache is
// within budget. The texture just used is the newest and stays.
func (c *paintImages) trim(budget int) {
	var oldest paintImageKey
	for {
		var at uint64
		found := false
		for key, entry := range c.textures {
			if key.pixels.Value() == nil {
				c.drop(key, entry)
				continue
			}
			if entry.used != c.clock && (!found || entry.used < at) {
				oldest, at, found = key, entry.used, true
			}
		}
		if c.bytes <= budget || !found {
			return
		}
		c.drop(oldest, c.textures[oldest])
	}
}

func (c *paintImages) drop(key paintImageKey, entry *paintImage) {
	entry.texture.Deallocate()
	c.bytes -= entry.bytes
	delete(c.textures, key)
}

func (c *paintImages) close() {
	for _, entry := range c.textures {
		entry.texture.Dispose()
	}
	c.textures, c.bytes = nil, 0
}

// surfaceImage draws the image layer of a fill, inside the same rounded box as the
// layers under it. CSS sizes a background in the padding box and paints it under the
// border as well, so the tile is measured inside the border and may run beneath it.
func (b *Backend) surfaceImage(bounds, r fluidui.Rect, radius float64, style fluidui.SurfaceStyle) {
	paint := style.Fill.Image
	if paint == nil || paint.Bitmap == nil || paint.Fade >= 1 {
		return
	}
	pixels := paint.Bitmap.Pixels()
	if pixels == nil || pixels.Bounds().Empty() {
		return
	}
	tile := b.physical(paint.Tile(bounds.Inset(style.BorderWidth)))
	if !validRect(tile) {
		return
	}
	width, height := float64(pixels.Bounds().Dx()), float64(pixels.Bounds().Dy())
	texels := [2]float64{width / tile.W, height / tile.H}
	area := r.Inset(-1)
	u := b.clipUniforms()
	u["SurfaceBox"] = []float32{float32(r.X), float32(r.Y), float32(r.W), float32(r.H)}
	u["SurfaceRadius"] = float32(radius)
	u["PaintKind"] = 3
	if b.dry {
		b.shaderQuad(b.shared.surface, area, u, nil)
		return
	}
	texture := b.paintImage(pixels, texels)
	size := texture.Bounds().Size()
	texels = [2]float64{float64(size.X) / tile.W, float64(size.Y) / tile.H}
	if math.Abs(texels[0]-1) < 1e-6 && math.Abs(texels[1]-1) < 1e-6 {
		// Exact pixels stay exact: a tile on a fraction of a pixel would blur them.
		tile.X, tile.Y = math.Round(tile.X), math.Round(tile.Y)
	}
	var repeat [2]float32
	if paint.Repeat == fluidui.Repeat || paint.Repeat == fluidui.RepeatX {
		repeat[0] = 1
	}
	if paint.Repeat == fluidui.Repeat || paint.Repeat == fluidui.RepeatY {
		repeat[1] = 1
	}
	u["ImageBox"] = []float32{float32(tile.X), float32(tile.Y), float32(tile.W), float32(tile.H)}
	u["ImageSize"] = []float32{float32(size.X), float32(size.Y)}
	u["ImageTexels"] = []float32{float32(texels[0]), float32(texels[1])}
	u["ImageRepeat"] = repeat[:]
	u["ImageAlpha"] = float32(1 - paint.Fade)
	whole := fluidui.Rect{W: float64(size.X), H: float64(size.Y)}
	if b.quad(rectCorners(area), rectCorners(whole), [4]float64{}, color.NRGBA{255, 255, 255, 255}) {
		b.submitShader(b.shared.surface, u, texture)
	}
}
