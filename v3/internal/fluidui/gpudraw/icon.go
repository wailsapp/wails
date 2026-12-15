package gpudraw

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/vector"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

var _ fluidui.IconBackend = (*Backend)(nil)

// The cache retains GPU-rendered tiles, not CPU rasterizations. Color changes
// reuse coverage; alpha belongs in the key because separate SVG elements blend.
// Exact fractional placement is retained, avoiding snapped moving icons.
const iconCachePixels = 4 * 1024 * 1024 // 16 MiB RGBA, per backend.
const iconCacheEntries = 256

type iconKey struct {
	icon                lucide.Icon
	size, width, fx, fy float64
	alpha               uint8
}
type iconTile struct {
	key    iconKey
	image  *gpu.Image
	pixels int
}
type iconCache struct {
	hairline *gpu.Shader
	resolve  *gpu.Shader
	tiles    []iconTile
	pixels   int
}

func (c *iconCache) close() {
	if c.hairline != nil {
		c.hairline.Dispose()
		c.hairline = nil
	}
	for _, t := range c.tiles {
		t.image.Dispose()
	}
	if c.resolve != nil {
		c.resolve.Dispose()
		c.resolve = nil
	}
	c.tiles = nil
	c.pixels = 0
}

func (b *Backend) DrawIcon(bounds fluidui.Rect, icon lucide.Icon, width float64, ink color.NRGBA) {
	if b.closed || !icon.Valid() || !validRect(bounds) || !finite(width) || width <= 0 || ink.A == 0 {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpIcon, r: bounds, n: int(icon), f: [4]float64{width}, c: ink})
		defer b.recEnd()
	}
	physical := b.physical(bounds)
	size := math.Min(physical.W, physical.H)
	// Bound temporary texture dimensions as well as retained cache memory.
	if size > 4096 {
		return
	}
	x, y := math.Floor(physical.X), math.Floor(physical.Y)
	key := iconKey{icon, size, width * b.scale, physical.X - x, physical.Y - y, ink.A}
	cache := &b.icons
	var tile *gpu.Image
	for i, t := range cache.tiles {
		if t.key == key {
			tile = t.image
			// Move to the end (most recently used).
			copy(cache.tiles[i:], cache.tiles[i+1:])
			cache.tiles[len(cache.tiles)-1] = t
			break
		}
	}
	temporary := false
	if tile == nil {
		w, h := int(math.Ceil(size+key.fx)), int(math.Ceil(size+key.fy))
		tile = b.renderIconTile(key, w, h)
		pixels := w * h
		temporary = pixels > iconCachePixels
		if !temporary {
			for len(cache.tiles) > 0 && (len(cache.tiles) >= iconCacheEntries || cache.pixels+pixels > iconCachePixels) {
				b.Flush() // A queued texture quad may still reference the evicted tile.
				oldest := cache.tiles[0]
				oldest.image.Dispose()
				cache.pixels -= oldest.pixels
				cache.tiles = cache.tiles[1:]
			}
			cache.tiles = append(cache.tiles, iconTile{key, tile, pixels})
			cache.pixels += pixels
		}
	}
	w, h := float64(tile.Bounds().Dx()), float64(tile.Bounds().Dy())
	// SVG's viewport clips wide strokes; the existing shader also applies all
	// ancestor rounded clips and opacity layer compositing.
	draw := func() {
		b.drawTexture(tile, fluidui.Rect{W: w, H: h}, fluidui.Rect{X: x / b.scale, Y: y / b.scale, W: w / b.scale, H: h / b.scale}, color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: 255})
	}
	if key.fx == 0 && key.fy == 0 && size == math.Trunc(size) {
		draw()
	} else {
		b.Clip(bounds, 0, draw)
	}
	if temporary {
		b.Flush()
		tile.Dispose()
	}
}

// Supersample coverage on the GPU once per cache miss. Ebitengine's normal
// 8-sample path AA is visibly coarse at small UI icon sizes.
func (b *Backend) renderIconTile(key iconKey, w, h int) *gpu.Image {
	samples := 4
	if max(w, h) > 256 {
		samples = 1
	}
	tile := gpu.NewImage(w, h)
	if key.width <= 1 {
		for element := range key.icon.Elements() {
			if element.Filled() {
				var p vector.Path
				element.Trace(&p, float32(key.size/24), float32(key.fx), float32(key.fy))
				op := &vector.DrawPathOptions{AntiAlias: true}
				op.ColorScale.ScaleAlpha(float32(key.alpha) / 255)
				vector.FillPath(tile, &p, nil, op)
			}
			b.strokeIconHairline(tile, element, key)
		}
		return tile
	}
	high := gpu.NewImage(w*samples, h*samples)
	defer high.Dispose()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleAlpha(float32(key.alpha) / 255)
	stroke := &vector.StrokeOptions{Width: float32(key.width * float64(samples)), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
	for element := range key.icon.Elements() {
		var path vector.Path
		element.Trace(&path, float32(key.size*float64(samples)/24), float32(key.fx*float64(samples)), float32(key.fy*float64(samples)))
		if element.Filled() {
			vector.FillPath(high, &path, nil, op)
			b.shared.stats.DrawCalls++
		}
		vector.StrokePath(high, &path, stroke, op)
		b.shared.stats.DrawCalls++
	}
	if b.icons.resolve == nil {
		var err error
		b.icons.resolve, err = gpu.NewShader([]byte(iconResolveShader))
		if err != nil {
			panic(err)
		}
	}
	resolve := &gpu.DrawRectShaderOptions{Images: [4]*gpu.Image{high}, Uniforms: map[string]any{"Samples": samples}}
	resolve.GeoM.Scale(1.0/float64(samples), 1.0/float64(samples))
	tile.DrawRectShader(w*samples, h*samples, b.icons.resolve, resolve)
	b.shared.stats.DrawCalls++
	return tile
}

const iconResolveShader = `//kage:unit pixels
package main
var Samples int
func Fragment(position vec4, source vec2, color vec4) vec4 {
 n:=float(Samples)
 p:=(position.xy-imageDstOrigin())*n-vec2(n/2)+imageSrc0Origin()
 sum:=vec4(0)
 for y:=0;y<4;y++ { if y>=Samples {break};for x:=0;x<4;x++ {if x>=Samples{break};sum+=imageSrc0At(p+vec2(float(x)+0.5,float(y)+0.5))} }
 return sum/(n*n)
}
`
