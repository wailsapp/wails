package gpudraw

import (
	"fmt"
	"image"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const maxGlassRegions = 8

type glassShaders struct{ downsample, blur, material *gpu.Shader }

type glassTargets struct{ snapshot, ping, pong *gpu.Image }

func newGlassShaders() (*glassShaders, error) {
	g := &glassShaders{}
	for _, entry := range []struct {
		name, source string
		target       **gpu.Shader
	}{{"downsample", glassDownsampleShader, &g.downsample}, {"blur", glassBlurShader, &g.blur}, {"material", glassMaterialShader, &g.material}} {
		shader, err := gpu.NewShader([]byte(entry.source))
		if err != nil {
			g.close()
			return nil, fmt.Errorf("GPU glass %s shader: %w", entry.name, err)
		}
		*entry.target = shader
	}
	return g, nil
}

func (g *glassShaders) close() {
	if g == nil {
		return
	}
	for _, shader := range []*gpu.Shader{g.downsample, g.blur, g.material} {
		if shader != nil {
			shader.Dispose()
		}
	}
}

func (g *glassTargets) close() {
	if g == nil {
		return
	}
	for _, target := range []*gpu.Image{g.snapshot, g.ping, g.pong} {
		if target != nil {
			target.Dispose()
		}
	}
}

// Retain one bounded scratch set per target, growing in tiles rather than
// reallocating when a container animates by a few pixels. Sequential materials
// safely reuse it: Ebitengine preserves source pixels at each submission.
func growGlassTarget(target **gpu.Image, width, height int) {
	if *target != nil {
		old := (*target).Bounds().Size()
		if old.X >= width && old.Y >= height {
			return
		}
		width, height = max(width, old.X), max(height, old.Y)
		(*target).Dispose()
	}
	*target = newTarget((width+63)/64*64, (height+63)/64*64)
}

// newTarget makes a scratch image to draw into. A large one on an atlas can keep the
// entire page alive after the effect ends if even one small neighbour is still in use, and
// the page doubles in size to fit it.
func newTarget(width, height int) *gpu.Image {
	return gpu.NewImageWithOptions(image.Rect(0, 0, width, height), &gpu.NewImageOptions{Unmanaged: width*height >= largeGroupPixels})
}

func glassOptics(options fluidui.GlassOptions) (thickness, bevel float64) {
	thickness, bevel = options.Thickness, options.BevelRadius
	if !finite(thickness) || thickness <= 0 {
		thickness = 11
	}
	if !finite(bevel) || bevel <= 0 {
		bevel = 9
	}
	return max(.5, min(thickness, 64)), max(.5, min(bevel, 64))
}

func (b *Backend) glassArea(regions []fluidui.GlassRegion, options fluidui.GlassOptions) (image.Rectangle, bool) {
	merge := options.MergeDistance
	if len(regions) == 0 || len(regions) > maxGlassRegions || !finite(merge) || merge < 0 || merge > 1e8 {
		return image.Rectangle{}, false
	}
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, region := range regions {
		if !validRect(region.Bounds) || !finite(region.Radius) || region.Radius < 0 {
			return image.Rectangle{}, false
		}
		r := b.physical(region.Bounds)
		left, top = min(left, r.X), min(top, r.Y)
		right, bottom = max(right, r.X+r.W), max(bottom, r.Y+r.H)
	}
	// Gaussian support, refracted edge samples and the outside shadow all need
	// pixels beyond the silhouette. Smooth union can extend it by k/4 per join.
	thickness, _ := glassOptics(options)
	// The shadow moves by 3*thickness/11 and falls off over 4*thickness/11.
	// Six falloff widths leave less than half a colour byte at the crop edge.
	pad := (max(48, 27*thickness/11) + merge*float64(len(regions)-1)/4) * b.scale
	// Anchor the reduced-resolution grid to the target, including when a
	// moving material's capture reaches a viewport edge. Otherwise clamping the
	// crop shifts the blur phase and makes an integer translation shimmer.
	grid := max(1, math.Ceil(2*b.scale))
	area := image.Rect(int(math.Floor((left-pad)/grid)*grid), int(math.Floor((top-pad)/grid)*grid), int(math.Ceil((right+pad)/grid)*grid), int(math.Ceil((bottom+pad)/grid)*grid))
	return area.Intersect(image.Rect(0, 0, b.width, b.height)), true
}

// captureGlassBackdrop resolves the unattenuated active group stack. Each
// group's alpha is applied once by Opacity when that group is restored. Reading
// only destination here would see transparent black behind a glass descendant.
func (b *Backend) captureGlassBackdrop(area image.Rectangle) {
	b.glass.snapshot.Clear()
	b.captureGlassLayer(b.target, image.Point{}, area)
	for depth := 0; depth < b.groupDepth; depth++ {
		b.captureGlassLayer(b.groups[depth], b.groupScopes[depth].origin, area)
	}
}

func (b *Backend) captureGlassLayer(source *gpu.Image, origin image.Point, area image.Rectangle) {
	part := area.Sub(origin).Intersect(source.Bounds())
	if part.Empty() {
		return
	}
	op := &gpu.DrawImageOptions{}
	op.GeoM.Translate(float64(part.Min.X+origin.X-area.Min.X), float64(part.Min.Y+origin.Y-area.Min.Y))
	b.glass.snapshot.DrawImage(source.SubImage(part).(*gpu.Image), op)
	b.shared.stats.DrawCalls++
}

func (b *Backend) glassPass(target *gpu.Image, bounds fluidui.Rect, shader *gpu.Shader, options *gpu.DrawTrianglesShaderOptions) {
	var vertices [4]gpu.Vertex
	if target == b.destination {
		bounds.X -= float64(b.origin.X)
		bounds.Y -= float64(b.origin.Y)
	}
	for index, p := range rectCorners(bounds) {
		vertices[index] = gpu.Vertex{DstX: float32(p[0]), DstY: float32(p[1]), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
	}
	target.DrawTrianglesShader32(vertices[:], []uint32{0, 1, 2, 1, 3, 2}, shader, options)
	b.shared.stats.DrawCalls++
}

func (b *Backend) blurGlassBackdrop(area image.Rectangle, clear bool) (float64, int, int) {
	factor := max(1, math.Ceil(2*b.scale))
	width, height := int(math.Ceil(float64(area.Dx())/factor)), int(math.Ceil(float64(area.Dy())/factor))
	growGlassTarget(&b.glass.ping, width, height)
	growGlassTarget(&b.glass.pong, width, height)
	size := []float32{float32(area.Dx()), float32(area.Dy())}
	bounds := fluidui.Rect{W: float64(width), H: float64(height)}
	b.glassPass(b.glass.ping, bounds, b.shared.glass.downsample, &gpu.DrawTrianglesShaderOptions{
		Blend: gpu.BlendCopy, Images: [4]*gpu.Image{b.glass.snapshot},
		Uniforms: map[string]any{"SampleSize": size, "Downsample": float32(factor)},
	})
	sigma := 7.0
	if clear {
		sigma = 4.5
	}
	step := float32(sigma * b.scale / (1.7 * factor))
	size = []float32{float32(width), float32(height)}
	for _, pass := range []struct {
		source, target *gpu.Image
		direction      []float32
	}{{b.glass.ping, b.glass.pong, []float32{step, 0}}, {b.glass.pong, b.glass.ping, []float32{0, step}}} {
		b.glassPass(pass.target, bounds, b.shared.glass.blur, &gpu.DrawTrianglesShaderOptions{
			Blend: gpu.BlendCopy, Images: [4]*gpu.Image{pass.source},
			Uniforms: map[string]any{"SampleSize": size, "BlurDirection": pass.direction},
		})
	}
	return factor, width, height
}

func (b *Backend) glassUniforms(regions []fluidui.GlassRegion, options fluidui.GlassOptions) map[string]any {
	var boxes [maxGlassRegions * 4]float32
	var radii [maxGlassRegions]float32
	for i, region := range regions {
		r := b.physical(region.Bounds)
		boxes[i*4], boxes[i*4+1], boxes[i*4+2], boxes[i*4+3] = float32(r.X+r.W/2), float32(r.Y+r.H/2), float32(r.W/2), float32(r.H/2)
		radii[i] = float32(min(region.Radius*b.scale, min(r.W, r.H)/2))
	}
	hover, press := float32(0), float32(0)
	if options.Interaction.Hovered {
		hover = 1
	}
	if options.Interaction.Pressed {
		press = 1
	}
	saturation := 1.5
	if options.Variant == fluidui.GlassClear {
		saturation = 1.3
	}
	if options.Saturation != nil && finite(*options.Saturation) {
		saturation = max(0, min(*options.Saturation, 3))
	}
	u := b.clipUniforms()
	u["GlassSaturation"] = float32(saturation)
	thickness, bevel := glassOptics(options)
	u["GlassOptics"] = []float32{float32(thickness), float32(bevel)}
	u["GlassCount"], u["GlassBoxes"], u["GlassRadii"] = len(regions), boxes[:], radii[:]
	u["GlassMerge"], u["GlassScale"] = float32(options.MergeDistance*b.scale), float32(b.scale)
	u["GlassClear"] = options.Variant == fluidui.GlassClear
	frost := .88
	if options.Variant == fluidui.GlassClear {
		frost = .85
	}
	if options.Frost != nil && finite(*options.Frost) {
		frost = max(0, min(*options.Frost, 1))
	}
	u["GlassFrost"] = float32(frost)
	magnify := .06
	if options.Variant == fluidui.GlassClear {
		magnify = .08
	}
	optical, _ := glassOptics(options)
	magnify *= optical / 11
	if options.Magnify != nil && finite(*options.Magnify) {
		magnify = max(0, min(*options.Magnify, 1))
	}
	u["GlassMagnify"] = float32(magnify)
	u["GlassTint"] = []float32{float32(options.Tint.R) / 255, float32(options.Tint.G) / 255, float32(options.Tint.B) / 255, float32(options.Tint.A) / 255}
	u["GlassInteraction"] = []float32{float32(options.Interaction.X), float32(options.Interaction.Y), hover, press}
	return u
}

func (b *Backend) DrawLiquidGlass(bounds fluidui.Rect, options fluidui.GlassOptions) bool {
	return b.DrawLiquidGlassGroup([]fluidui.GlassRegion{{Bounds: bounds, Radius: options.Radius}}, options)
}

// DrawLiquidGlassGroup draws one optical surface using GPU-only backdrop copy,
// downsampling, separable blur and a refractive rounded-distance-field shader.
// Children painted later stay sharp; previous glass is included in the snapshot.
func (b *Backend) DrawLiquidGlassGroup(regions []fluidui.GlassRegion, options fluidui.GlassOptions) bool {
	if b.closed || options.ReducedTransparency || !finite(options.Interaction.X) || !finite(options.Interaction.Y) {
		return false
	}
	if b.shared.glass == nil {
		shaders, err := newGlassShaders()
		if err != nil {
			return false
		}
		b.shared.glass = shaders
	}
	if b.recording() {
		call := &glassCall{regions: append([]fluidui.GlassRegion(nil), regions...), options: options}
		if options.Saturation != nil {
			call.saturation = *options.Saturation
			call.options.Saturation = &call.saturation
		}
		if options.Frost != nil {
			call.frost = *options.Frost
			call.options.Frost = &call.frost
		}
		if options.Magnify != nil {
			call.magnify = *options.Magnify
			call.options.Magnify = &call.magnify
		}
		b.recCall(&Entry{Op: OpGlass, Flags: EntryReads, x: call})
		defer b.recEnd()
	}
	area, ok := b.glassArea(regions, options)
	if !ok || area.Empty() {
		return ok
	}
	b.Flush()
	b.readsTarget = true // (it blurs what is behind it)
	b.ink(float64(area.Min.X), float64(area.Min.Y), float64(area.Max.X), float64(area.Max.Y))
	if b.dry {
		return true
	}
	b.modify()
	if b.glass == nil {
		b.glass = &glassTargets{}
	}
	growGlassTarget(&b.glass.snapshot, area.Dx(), area.Dy())
	b.captureGlassBackdrop(area)
	factor, blurWidth, blurHeight := b.blurGlassBackdrop(area, options.Variant == fluidui.GlassClear)
	u := b.glassUniforms(regions, options)
	u["Snapshot"] = []float32{float32(area.Min.X), float32(area.Min.Y), float32(area.Dx()), float32(area.Dy())}
	u["BlurSize"] = []float32{float32(blurWidth), float32(blurHeight)}
	u["Downsample"] = float32(factor)
	b.glassPass(b.destination, fluidui.Rect{X: float64(area.Min.X), Y: float64(area.Min.Y), W: float64(area.Dx()), H: float64(area.Dy())}, b.shared.glass.material,
		&gpu.DrawTrianglesShaderOptions{Images: [4]*gpu.Image{b.glass.snapshot, b.glass.ping}, Uniforms: u})
	b.shared.stats.Primitives++
	return true
}
