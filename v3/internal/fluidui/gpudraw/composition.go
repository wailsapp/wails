package gpudraw

import (
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Keep small groups cached between effects. A megapixel of RGBA already
// costs 4 MiB, and nested opacity effects need a separate target per depth.
const largeGroupPixels = 1 << 20

type groupScope struct {
	origin image.Point
	peak   image.Point // largest width and height needed at this depth this frame
}

func (b *Backend) disposeGroups() {
	for _, target := range b.groups {
		if target != nil {
			target.Dispose()
		}
	}
	b.groups, b.groupScopes = nil, nil
}

// A retained recording contains drawing commands, not the temporary pixels
// used to composite them. Once replay finishes, drop large targets that the
// current frame no longer needs. Keep room for small size changes during a
// transition, including groups measured but not repainted this frame.
func (b *Backend) trimGroups() {
	for depth, target := range b.groups {
		if target == nil {
			continue
		}
		size, peak := target.Bounds().Size(), b.groupScopes[depth].peak
		if pixels := size.X * size.Y; pixels >= largeGroupPixels && pixels > 4*peak.X*peak.Y {
			target.Dispose()
			b.groups[depth] = nil
		}
	}
}

// Compose keeps captures bounded to the supplied region. Targets are reused at
// each nesting depth in 64-pixel buckets; translation does not reallocate them.
func (b *Backend) Compose(bounds fluidui.Rect, options fluidui.Composition, draw func()) {
	if b.closed || draw == nil || options.Opacity <= 0 || !validRect(bounds) || options.Transform.BackfaceCulled() {
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpCompose, r: bounds, x: options})
		defer b.recClose()
	}
	b.compose(bounds, options, draw)
}

func (b *Backend) compose(bounds fluidui.Rect, options fluidui.Composition, draw func()) {
	if options.Opacity >= 1 && options.Transform == (fluidui.Transform{}) && options.Matrix == ([6]float64{}) && options.Projection == (fluidui.ProjectiveMatrix{}) && options.Fade == (fluidui.FadeEdges{}) && options.Wipe == nil && options.Filter.Identity() && options.Shader == nil {
		draw()
		return
	}
	// A group that is scaled up is drawn at the scale it shows at, so its text and
	// edges stay sharp instead of being a stretched bitmap.
	scale := b.scale
	k := b.supersample(bounds, options)
	b.scale = scale * k
	r := b.physical(bounds)
	b.scale = scale
	area := image.Rect(int(math.Floor(r.X)), int(math.Floor(r.Y)), int(math.Ceil(r.X+r.W)), int(math.Ceil(r.Y+r.H)))
	if int64(area.Dx())*int64(area.Dy()) > MaxSurfacePixels || area.Dx() > 16384 || area.Dy() > 16384 {
		return
	}
	b.Flush()
	depth := b.groupDepth
	if depth == len(b.groups) {
		b.groups = append(b.groups, nil)
		b.groupScopes = append(b.groupScopes, groupScope{})
	}
	growGlassTarget(&b.groups[depth], area.Dx(), area.Dy())
	previous, origin, clips := b.destination, b.origin, b.clips
	b.destination, b.origin, b.clips = b.groups[depth].SubImage(image.Rect(0, 0, area.Dx(), area.Dy())).(*gpu.Image), area.Min, nil
	scope := &b.groupScopes[depth]
	scope.origin = area.Min
	scope.peak = image.Pt(max(scope.peak.X, area.Dx()), max(scope.peak.Y, area.Dy()))
	if !b.dry {
		b.destination.Clear()
		b.shared.stats.DrawCalls++
	}
	b.groupDepth++
	b.scale = scale * k
	defer func() {
		b.Flush()
		group := b.destination
		b.destination, b.origin, b.clips = previous, origin, clips
		b.scale = scale
		b.groupDepth--
		// A group that only fades draws back nothing where what it holds drew nothing: the
		// ink of those draws, measured as they were made, is its ink, and not the area.
		muted := b.inkMuted
		if onlyFades(options) {
			b.inkMuted = true
			b.fadeGroup(group, area, options.Opacity)
		} else {
			b.compositeGroup(group, area, bounds, options, k)
		}
		b.inkMuted = muted
	}()
	draw()
}

// Opacity leaves every pixel at its original integer position. Copy the
// completed group with the texture shader, keeping the opacity in float32
// through the blend. The full transition shader is expensive to compile.
func (b *Backend) fadeGroup(group *gpu.Image, area image.Rectangle, opacity float64) {
	dst := fluidui.Rect{X: float64(area.Min.X), Y: float64(area.Min.Y), W: float64(area.Dx()), H: float64(area.Dy())}
	src := fluidui.Rect{W: dst.W, H: dst.H}
	// The group was flushed before restoring the destination. A negative
	// texture mode selects an exact texel without glyph smoothing.
	if !b.quad(rectCorners(dst), rectCorners(src), [4]float64{-2}, color.White) {
		return
	}
	alpha := float32(opacity)
	for i := range b.vertices {
		v := &b.vertices[i]
		v.ColorR, v.ColorG, v.ColorB, v.ColorA = alpha, alpha, alpha, alpha
	}
	b.submitShader(b.shared.texture, b.batchUniforms(), group)
}

// onlyFades reports whether a composition changes nothing but opacity: its pixels stay
// where they were drawn, and none spread.
func onlyFades(o fluidui.Composition) bool {
	return o.Transform == (fluidui.Transform{}) && o.Matrix == ([6]float64{}) && o.Projection == (fluidui.ProjectiveMatrix{}) &&
		o.Fade == (fluidui.FadeEdges{}) && o.Wipe == nil && o.Filter.Identity() && o.Shader == nil
}

// supersamplePixels bounds a supersampled group's surface, which stays allocated.
const supersamplePixels = 16 << 20

// supersample is how many times finer than the backend's scale a group is drawn: the
// largest factor its affine transform enlarges by, rounded up to a quarter octave so a
// continuous zoom draws text at a handful of sizes and not a new one every frame, for
// a plain move-and-scale group, up to 4 and within the surface limits. A small or
// passing enlargement (a hover, an overshoot) and other compositions are drawn at 1.
func (b *Backend) supersample(bounds fluidui.Rect, o fluidui.Composition) float64 {
	t := o.Transform
	if t.UsesProjection() || o.Projection != (fluidui.ProjectiveMatrix{}) || o.Fade != (fluidui.FadeEdges{}) || o.Wipe != nil || !o.Filter.Identity() || o.Shader != nil {
		return 1
	}
	sx, sy := t.ScaleX, t.ScaleY
	if sx == 0 {
		sx = 1
	}
	if sy == 0 {
		sy = 1
	}
	k := max(math.Abs(sx), math.Abs(sy))
	if m := o.Matrix; m != ([6]float64{}) {
		k *= max(math.Hypot(m[0], m[1]), math.Hypot(m[2], m[3]))
	}
	if !finite(k) || k <= 1.1 {
		return 1
	}
	k = min(math.Pow(2, math.Ceil(math.Log2(k)*4-1e-9)/4), 4)
	r := b.physical(bounds)
	if pixels := r.W * r.H; pixels > 0 {
		k = min(k, math.Sqrt(float64(min(MaxSurfacePixels, supersamplePixels))/pixels))
	}
	k = min(k, 16384/max(1, r.W), 16384/max(1, r.H))
	return max(1, k)
}

func (b *Backend) compositeGroup(group *gpu.Image, area image.Rectangle, bounds fluidui.Rect, options fluidui.Composition, k float64) {
	u := b.clipUniforms()
	program, err := b.transitionUniforms(u, options.Shader)
	if err != nil {
		return
	}
	fade := options.FadeBounds
	if fade == (fluidui.Rect{}) {
		fade = bounds
	}
	fade = b.physical(fade)
	u["FadeBox"] = []float32{float32(fade.X), float32(fade.Y), float32(fade.W), float32(fade.H)}
	f := options.Fade
	u["FadeWidths"] = []float32{float32(f.Top * b.scale), float32(f.Right * b.scale), float32(f.Bottom * b.scale), float32(f.Left * b.scale)}
	u["CaptureOrigin"] = []float32{float32(area.Min.X), float32(area.Min.Y)}
	u["GroupAlpha"] = float32(options.Opacity)
	u["WipeShape"] = float32(-1)
	u["WipeProgress"] = float32(0)
	u["WipeSoftness"] = float32(0)
	u["WipeAngle"] = float32(0)
	u["WipeDiagonal"] = float32(math.Hypot(bounds.W, bounds.H) * b.scale)
	u["WipeBox"] = []float32{float32(bounds.X * b.scale), float32(bounds.Y * b.scale), float32(bounds.W * b.scale), float32(bounds.H * b.scale)}
	u["WipeOrigin"] = []float32{float32((bounds.X + bounds.W/2) * b.scale), float32((bounds.Y + bounds.H/2) * b.scale), 0, 0}
	filter := options.Filter.Normalize()
	u["FilterParams"] = []float32{float32(filter.Blur * b.scale), float32(filter.Brightness), float32(filter.Saturation), float32(filter.Contrast)}
	u["FilterMisc"] = []float32{float32(filter.Grayscale), float32(filter.Sepia), 0, 0}
	if options.Wipe != nil {
		w := options.Wipe.Normalized()
		u["WipeShape"] = float32(w.Shape)
		u["WipeProgress"] = float32(w.Progress)
		u["WipeSoftness"] = float32(w.Softness)
		u["WipeAngle"] = float32(w.Angle * math.Pi / 180)
		u["WipeOrigin"] = []float32{
			float32((bounds.X + bounds.W*w.OriginX) * b.scale),
			float32((bounds.Y + bounds.H*w.OriginY) * b.scale), 0, 0,
		}
	}
	source := fluidui.Rect{W: float64(area.Dx()), H: float64(area.Dy())}
	destination := rectCorners(fluidui.Rect{X: float64(area.Min.X), Y: float64(area.Min.Y), W: source.W, H: source.H})
	if options.Transform.UsesProjection() || options.Projection != (fluidui.ProjectiveMatrix{}) {
		mapping := options.Transform.ProjectiveMatrix(bounds)
		if m := options.Matrix; m != ([6]float64{}) {
			mapping = mapping.Then(fluidui.ProjectiveMatrix{m[0], m[2], m[4], m[1], m[3], m[5], 0, 0, 1})
		}
		mapping = mapping.Then(options.Projection)
		inverse, ok := mapping.Inverse()
		if !ok {
			return
		}
		capture := fluidui.Rect{X: float64(area.Min.X) / b.scale, Y: float64(area.Min.Y) / b.scale, W: source.W / b.scale, H: source.H / b.scale}
		box := mapping.Bounds(capture)
		view := b.destination.Bounds()
		x0, y0 := max(box.X*b.scale, float64(b.origin.X)), max(box.Y*b.scale, float64(b.origin.Y))
		x1, y1 := min((box.X+box.W)*b.scale, float64(b.origin.X+view.Dx())), min((box.Y+box.H)*b.scale, float64(b.origin.Y+view.Dy()))
		if x1 <= x0 || y1 <= y0 {
			return
		}
		u["ProjectiveEnabled"] = float32(1)
		u["ProjectiveRowsX"] = []float32{float32(inverse[0]), float32(inverse[1]), float32(inverse[2] * b.scale)}
		u["ProjectiveRowsY"] = []float32{float32(inverse[3]), float32(inverse[4]), float32(inverse[5] * b.scale)}
		u["ProjectiveRowsW"] = []float32{float32(inverse[6] / b.scale), float32(inverse[7] / b.scale), float32(inverse[8])}
		u["CaptureExtent"] = []float32{float32(source.W), float32(source.H)}
		if b.quad(rectCorners(fluidui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}), rectCorners(source), [4]float64{}, color.NRGBA{255, 255, 255, 255}) {
			b.submitShader(program, u, group)
		}
		return
	}
	for i, p := range destination {
		x, y := options.Transform.Point(bounds, p[0]/(b.scale*k), p[1]/(b.scale*k))
		if m := options.Matrix; m != ([6]float64{}) {
			x, y = m[0]*x+m[2]*y+m[4], m[1]*x+m[3]*y+m[5]
		}
		destination[i] = [2]float64{x * b.scale, y * b.scale}
	}
	if b.quad(destination, rectCorners(source), [4]float64{}, color.NRGBA{255, 255, 255, 255}) {
		b.submitShader(program, u, group)
	}
}

func (b *Backend) submitShader(shader *gpu.Shader, uniforms map[string]any, source *gpu.Image) {
	if b.dry {
		b.vertices, b.indices = b.vertices[:0], b.indices[:0]
		return
	}
	b.modify()
	for i := range b.vertices {
		b.vertices[i].DstX -= float32(b.origin.X)
		b.vertices[i].DstY -= float32(b.origin.Y)
	}
	op := &gpu.DrawTrianglesShaderOptions{Uniforms: uniforms}
	op.Images[0] = source
	b.destination.DrawTrianglesShader32(b.vertices, b.indices, shader, op)
	b.shared.stats.DrawCalls++
	b.vertices, b.indices = b.vertices[:0], b.indices[:0]
}

// Translate a recorded affine mapping together with its drawing coordinates.
func movedCompositionMatrix(m [6]float64, d [2]float64) [6]float64 {
	if m != ([6]float64{}) {
		m[4] += d[0] - m[0]*d[0] - m[2]*d[1]
		m[5] += d[1] - m[1]*d[0] - m[3]*d[1]
	}
	return m
}

func movedProjection(m fluidui.ProjectiveMatrix, d [2]float64) fluidui.ProjectiveMatrix {
	if m == (fluidui.ProjectiveMatrix{}) {
		return m
	}
	return (fluidui.ProjectiveMatrix{1, 0, -d[0], 0, 1, -d[1], 0, 0, 1}).Then(m).Then(fluidui.ProjectiveMatrix{1, 0, d[0], 0, 1, d[1], 0, 0, 1})
}
