// Package gpudraw draws the native widget tree into GPU render targets. Geometry
// and cached glyph textures are submitted to Ebitengine; there is no CPU frame
// buffer, frame readback, or full-window texture upload in this backend.
package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gputarget"
	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const maxClips = 16

// MaxSurfacePixels allows the live applications' maximum 4096x2160 logical
// window at 2x density, including equally sized compositing layers. Keeping
// this bound in pixels also limits allocations at other aspect ratios.
const MaxSurfacePixels = gputarget.MaxSurfacePixels

// Stats counts submissions made by this backend and its layers. Ebitengine may
// combine submissions into fewer driver draw calls. TextureUploads counts new
// bitmap/glyph textures observed here, not internal atlas migration or uploads
// of geometry and uniforms.
type Stats struct {
	DrawCalls, Primitives, TextureUploads, TextureUploadPixels uint64
}

type resources struct {
	shape, texture, motion *gpu.Shader
	surface, composition   *gpu.Shader
	glass                  *glassShaders
	images                 paintImages
	transitions            map[string]*gpu.Shader
	stats                  Stats
	refs                   int
}

type clip struct {
	box               fluidui.Rect // Physical target coordinates.
	radius            float64
	outside           bool
	projectiveInverse fluidui.ProjectiveMatrix
	inverse           [6]float64 // Zero means identity; translation is in logical pixels.
}

// Backend owns one GPU target. Its methods, like Ebitengine drawing, must run
// on the application's drawing goroutine.
type Backend struct {
	backing             *gpu.Image
	icons               iconCache
	target, destination *gpu.Image
	width, height       int
	scale               float64
	fontFile            string
	text                *fontCache
	smoothing           fluidui.FontSmoothing
	shared              *resources
	clips               []clip
	cull                clipBounds
	limit               *clip // Limit's clip: a portal escapes the clips but this one
	inkStack            []inkBox
	readsTarget         bool
	vertices            []gpu.Vertex
	indices             []uint32
	batchImage          *gpu.Image
	batchClips          *clipUniformBuffer
	motion              *motionBatch
	glass               *glassTargets
	batchTextured       bool
	batchMixedAllowed   bool
	groups              []*gpu.Image
	groupDepth          int
	portalDepth         int
	groupScopes         []groupScope
	origin              image.Point
	bitmaps             map[*image.RGBA]*gpu.Image
	closed              bool
	rec                 recorder
	layerRefs           []layerRef // the entries of a recording in progress that drew this layer
	frames              retainedFrames
	reuse               reuseState
	inLeaf              bool // a recorded call draws: its ink goes to leafInk
	inkMuted            bool // what is drawn now was measured already
	leafInk             inkBox
	// textInks is what each text drew (its ink, from the corner of its pixel), so a frame
	// recorded without drawing measures text without shaping it again; measuringText and
	// textBox measure the text being drawn.
	textInks      map[textInkKey]inkBox
	measuringText bool
	textBox       inkBox
	dry           bool   // recording without drawing: nothing is submitted
	gen           uint64 // counts what was drawn into the target, so a recording of a draw of this layer sees it change

	// glyphCurve is the smoothing curve of the glyph quads being written, 0 for
	// none: see smoothingCurve.
	glyphCurve float32
}

// New uses embedded Inter when fontFile is empty; otherwise it reads that path.
func New(width, height int, scale float64, fontFile string) (*Backend, error) {
	return NewWithOptions(width, height, scale, Options{FontFile: fontFile, SystemFonts: true})
}

// NewWithOptions creates a GPU backend with explicit font configuration.
// The zero SystemFonts value keeps rendering independent of installed fonts.
func NewWithOptions(width, height int, scale float64, options Options) (*Backend, error) {
	if !gputarget.ValidSize(width, height) || !finite(scale) || scale <= 0 {
		return nil, fmt.Errorf("invalid GPU target dimensions or scale")
	}
	if !options.Smoothing.Valid() {
		return nil, fmt.Errorf("unknown font smoothing %d", options.Smoothing)
	}
	fonts, err := newFontCacheWithOptions(options)
	if err != nil {
		return nil, err
	}
	shape, err := gpu.NewShader([]byte(shapeShader))
	if err != nil {
		fonts.close()
		return nil, fmt.Errorf("GPU shape shader: %w", err)
	}
	texture, err := gpu.NewShader([]byte(mixedTextureShader))
	if err != nil {
		shape.Dispose()
		fonts.close()
		return nil, fmt.Errorf("GPU texture shader: %w", err)
	}
	b := newBackend(width, height, scale, options.FontFile, fonts, &resources{shape: shape, texture: texture})
	b.smoothing = options.Smoothing
	return b, nil
}

// Only shapes and textures are needed by a plain window. Compile optional
// effects on the drawing goroutine when first used, once across all layers.
func loadShader(program **gpu.Shader, source string) error {
	if *program != nil {
		return nil
	}
	shader, err := gpu.NewShader([]byte(source))
	if err != nil {
		return err
	}
	*program = shader
	return nil
}

func newBackend(width, height int, scale float64, fontFile string, fonts *fontCache, shared *resources) *Backend {
	size := gputarget.Capacity(width, height, image.Point{})
	// Keep render coordinates stable: atlas relocation rounds antialiased edges
	// differently between the original drawing and retained replay.
	backing := gpu.NewImageWithOptions(image.Rectangle{Max: size}, &gpu.NewImageOptions{Unmanaged: true})
	target := backing.SubImage(image.Rect(0, 0, width, height)).(*gpu.Image)
	shared.refs++
	return &Backend{backing: backing, target: target, destination: target, width: width, height: height, scale: scale, fontFile: fontFile, text: fonts, shared: shared}
}

// Resize changes the physical viewport, retaining fonts, shaders, uploaded
// images and geometry storage. Call it between frames and repaint afterwards;
// previously returned Image views must not be used after a resize.
func (b *Backend) Resize(width, height int) error {
	if b == nil || b.closed {
		return fmt.Errorf("resize requires an open GPU backend")
	}
	if !gputarget.ValidSize(width, height) {
		return fmt.Errorf("invalid GPU target dimensions")
	}
	if len(b.clips) != 0 || b.groupDepth != 0 || b.portalDepth != 0 {
		return fmt.Errorf("cannot resize inside a GPU drawing scope")
	}
	b.modify() // (a frame that drew this layer keeps what it drew)
	if width == b.width && height == b.height {
		return nil
	}
	size := gputarget.Capacity(width, height, b.backing.Bounds().Size())
	backing := b.backing
	if size != backing.Bounds().Size() {
		backing = gpu.NewImageWithOptions(image.Rectangle{Max: size}, &gpu.NewImageOptions{Unmanaged: true})
	}
	target := backing.SubImage(image.Rect(0, 0, width, height)).(*gpu.Image)
	if backing != b.backing {
		b.backing.Dispose()
		b.disposeGroups()
	}
	b.backing, b.target, b.destination = backing, target, target
	b.width, b.height = width, height
	b.vertices, b.indices = b.vertices[:0], b.indices[:0]
	b.batchImage = nil
	return nil
}

// Trim lets go of what frames draw in on their way to the target: opacity groups, glass and
// scrolled pictures, each up to the size of the window. A frame that needs one makes it
// again. Call it between frames, once the window has stopped changing.
func (b *Backend) Trim() {
	if b == nil || b.closed || len(b.clips) != 0 || b.groupDepth != 0 || b.portalDepth != 0 {
		return
	}
	b.disposeGroups()
	b.glass.close()
	b.glass = nil
	if f := &b.frames; f.scratch != nil {
		f.scratch.Dispose()
		f.scratch = nil
	}
}

func (b *Backend) Close() {
	if b == nil || b.closed {
		return
	}
	b.vertices, b.indices = nil, nil
	b.motion = nil
	b.glass.close()
	b.glass = nil
	b.backing.Dispose()
	b.disposeGroups()
	for _, texture := range b.bitmaps {
		texture.Dispose()
	}
	b.frames.release()
	b.shared.refs--
	b.icons.close()
	if b.shared.refs == 0 {
		b.shared.shape.Dispose()
		b.shared.texture.Dispose()
		b.shared.images.close()
		for _, program := range []*gpu.Shader{b.shared.motion, b.shared.surface, b.shared.composition} {
			if program != nil {
				program.Dispose()
			}
		}
		for _, program := range b.shared.transitions {
			program.Dispose()
		}
		b.shared.transitions = nil
		b.shared.glass.close()
		b.text.close()
	}
	b.closed = true
	b.backing, b.target, b.destination = nil, nil, nil
	b.bitmaps, b.textInks = nil, nil
	b.batchImage, b.clips = nil, nil
}

// Image returns the target. Called during a retained frame (BeginFrame), it ends retained
// frames on the backend: what the caller draws on the target is not recorded.
func (b *Backend) Image() *gpu.Image {
	if b.frames.open {
		b.frames.direct = true
	}
	b.Flush()
	return b.target
}

// DrawTexture composites a borrowed GPU image. Source is in physical pixels;
// destination is in logical pixels. Current clipping and opacity are retained.
// What the image holds is not known: a retained frame draws it again whenever it is drawn.
func (b *Backend) DrawTexture(texture *gpu.Image, source, destination fluidui.Rect) error {
	return b.drawBorrowed(texture, source, destination, textureCall{whole: true})
}

// DrawTextureChanged is DrawTexture for an image whose owner knows what changed of it since it
// was last composited: changed (in the image's pixels; empty, nothing). A retained frame draws
// only that part of it again. whole: all of it may have changed.
func (b *Backend) DrawTextureChanged(texture *gpu.Image, source, destination fluidui.Rect, changed image.Rectangle, whole bool) error {
	return b.drawBorrowed(texture, source, destination, textureCall{changed: changed, whole: whole})
}

func (b *Backend) drawBorrowed(texture *gpu.Image, source, destination fluidui.Rect, call textureCall) error {
	if b.closed || texture == nil || texture == b.target || texture == b.destination {
		return fmt.Errorf("texture composition requires distinct open GPU targets")
	}
	if !validTextureRect(source) || !validTextureRect(destination) {
		return fmt.Errorf("invalid texture rectangle")
	}
	if b.recording() {
		call.texture = texture
		flags := EntryPartial
		if call.whole {
			flags = EntryVolatile
		}
		b.recCall(&Entry{Op: OpTexture, Flags: flags, r: destination, f: [4]float64{source.X, source.Y, source.W, source.H}, x: call})
		defer b.recEnd()
	}
	b.drawTexture(texture, source, destination, color.NRGBA{255, 255, 255, 255})
	return nil
}

func validTextureRect(r fluidui.Rect) bool {
	return finite(r.X) && finite(r.Y) && finite(r.W) && finite(r.H) && r.W > 0 && r.H > 0
}
func (b *Backend) Stats() Stats { return b.shared.stats }
func (b *Backend) ResetStats()  { b.shared.stats = Stats{} }

func (b *Backend) uploaded(pixels int) {
	b.shared.stats.TextureUploads++
	b.shared.stats.TextureUploadPixels += uint64(pixels)
}

func (b *Backend) Clear(c color.Color) {
	if b.closed {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpClear, c: c})
		defer b.recEnd()
	}
	// Clear replaces the pending frame; it need not submit discarded geometry.
	b.vertices, b.indices = b.vertices[:0], b.indices[:0]
	b.batchImage = nil
	b.readsTarget = false
	if b.dry {
		return
	}
	b.modify()
	b.destination.Fill(c)
	b.shared.stats.DrawCalls++
}

func (b *Backend) NewLayer(width, height int) (uihost.Backend[fluidui.Rect], error) {
	if b.closed || !gputarget.ValidSize(width, height) {
		return nil, fmt.Errorf("invalid GPU layer dimensions")
	}
	child := newBackend(width, height, b.scale, b.fontFile, b.text, b.shared)
	child.smoothing = b.smoothing // it draws the same text
	return child, nil
}

func (b *Backend) DrawLayer(layer uihost.Backend[fluidui.Rect], source, destination fluidui.Rect) error {
	other, ok := layer.(*Backend)
	if !ok || other.closed || b.closed || other == b || other.destination == b.destination {
		return fmt.Errorf("GPU layer requires distinct open GPU targets")
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpLayer, r: destination, f: [4]float64{source.X, source.Y, source.W, source.H}, x: other})
		defer b.recEnd()
	}
	other.Flush()
	b.drawTexture(other.target, source, destination, color.NRGBA{255, 255, 255, 255})
	if b.Recording() && b.rec.depth == 1 { // (this call is an entry: see layerRef)
		other.layerRefs = append(other.layerRefs, layerRef{parent: b, rec: b.rec.rec, at: len(b.rec.rec.Entries) - 1})
		b.rec.layers = append(b.rec.layers, other)
	}
	return nil
}

func (b *Backend) Bitmap(pixels *image.RGBA, source, destination fluidui.Rect) {
	if b.closed || pixels == nil || pixels.Bounds().Empty() {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpBitmap, r: destination, f: [4]float64{source.X, source.Y, source.W, source.H}, x: pixels})
		defer b.recEnd()
	}
	texture := b.bitmaps[pixels]
	if texture == nil {
		if b.bitmaps == nil {
			b.bitmaps = make(map[*image.RGBA]*gpu.Image)
		}
		texture = gpu.NewImageFromImage(pixels)
		b.bitmaps[pixels] = texture
		b.uploaded(pixels.Bounds().Dx() * pixels.Bounds().Dy())
	}
	b.drawTexture(texture, source, destination, color.NRGBA{255, 255, 255, 255})
}

func (b *Backend) prepare(textured bool, texture *gpu.Image) {
	if len(b.vertices)+4 > 131072 {
		b.Flush()
	}
	if len(b.indices) == 0 {
		b.batchTextured, b.batchMixedAllowed, b.batchImage = false, false, nil
	}
	if !textured {
		if b.batchTextured && !b.batchMixedAllowed {
			b.Flush()
			b.batchTextured, b.batchMixedAllowed, b.batchImage = false, false, nil
		}
		return
	}
	if b.batchTextured && b.batchImage != texture {
		b.Flush()
		b.batchTextured = false
	}
	if !b.batchTextured {
		mixed := b.glyphPage(texture)
		if len(b.indices) != 0 && !mixed {
			b.Flush()
		}
		b.batchTextured, b.batchMixedAllowed, b.batchImage = true, mixed, texture
	}
}

// Owned glyph pages have a stable zero source origin. Other textures can move
// within Ebitengine's atlas, which would also shift shape-local coordinates.
func (b *Backend) glyphPage(texture *gpu.Image) bool {
	if b.text != nil {
		for _, page := range b.text.pages {
			if page.image == texture {
				return true
			}
		}
	}
	return false
}

// Flush submits the ordered batch. The indices use 32 bits so a dense particle
// flag is one batch rather than thousands of native calls or tiny GPU draws.
func (b *Backend) Flush() {
	if b.closed || len(b.indices) == 0 {
		return
	}
	if b.dry {
		b.vertices, b.indices = b.vertices[:0], b.indices[:0]
		return
	}
	shader := b.shared.shape
	if b.batchTextured {
		shader = b.shared.texture
	}
	// DrawTrianglesShader32 copies uniforms at submission. Keep the
	// scratch per backend since modifying a layer may flush its parent.
	if b.batchClips == nil {
		b.batchClips = new(clipUniformBuffer)
	}
	b.submitShader(shader, b.batchClips.fill(b), b.batchImage)
}

type clipUniformBuffer struct {
	origin              [2]float32
	boxes               [maxClips * 4]float32
	params              [maxClips * 2]float32
	rowsX, rowsY, rowsW [maxClips * 3]float32
	values              map[string]any
}

func (b *Backend) clipUniforms() map[string]any {
	// Other shaders extend the map with their own parameters.
	return new(clipUniformBuffer).fill(b)
}

func (u *clipUniformBuffer) fill(b *Backend) map[string]any {
	if u.values == nil {
		u.values = map[string]any{
			"TargetOrigin": u.origin[:], "ClipBoxes": u.boxes[:], "ClipParams": u.params[:],
			"ClipRowsX": u.rowsX[:], "ClipRowsY": u.rowsY[:], "ClipRowsW": u.rowsW[:],
		}
	} else {
		clear(u.boxes[:])
		clear(u.params[:])
		clear(u.rowsX[:])
		clear(u.rowsY[:])
		clear(u.rowsW[:])
	}
	boxes, params := &u.boxes, &u.params
	rowsX, rowsY, rowsW := &u.rowsX, &u.rowsY, &u.rowsW
	for i, c := range b.clips {
		m := c.inverse
		if m == ([6]float64{}) {
			m = [6]float64{1, 0, 0, 1, 0, 0}
		}
		rowsX[i*3], rowsX[i*3+1], rowsX[i*3+2] = float32(m[0]), float32(m[2]), float32(m[4]*b.scale)
		rowsY[i*3], rowsY[i*3+1], rowsY[i*3+2] = float32(m[1]), float32(m[3]), float32(m[5]*b.scale)
		rowsW[i*3+2] = 1
		if p := c.projectiveInverse; p != (fluidui.ProjectiveMatrix{}) {
			rowsX[i*3], rowsX[i*3+1], rowsX[i*3+2] = float32(p[0]), float32(p[1]), float32(p[2]*b.scale)
			rowsY[i*3], rowsY[i*3+1], rowsY[i*3+2] = float32(p[3]), float32(p[4]), float32(p[5]*b.scale)
			rowsW[i*3], rowsW[i*3+1], rowsW[i*3+2] = float32(p[6]/b.scale), float32(p[7]/b.scale), float32(p[8])
		}
		boxes[i*4], boxes[i*4+1] = float32(c.box.X+c.box.W/2), float32(c.box.Y+c.box.H/2)
		boxes[i*4+2], boxes[i*4+3] = float32(c.box.W/2), float32(c.box.H/2)
		params[i*2] = float32(c.radius)
		if c.outside {
			params[i*2+1] = 1
		}
	}
	// (positions in the shaders are the destination's own: a destination that is a part of an
	// image, a region drawn again, starts where its bounds do)
	origin := b.origin
	if b.destination != nil {
		origin = origin.Add(b.destination.Bounds().Min)
	}
	u.origin = [2]float32{float32(origin.X), float32(origin.Y)}
	u.values["ClipCount"] = len(b.clips)
	return u.values
}

func (b *Backend) physical(r fluidui.Rect) fluidui.Rect {
	return fluidui.Rect{X: r.X * b.scale, Y: r.Y * b.scale, W: r.W * b.scale, H: r.H * b.scale}
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func validRect(r fluidui.Rect) bool {
	return r.W > 0 && r.H > 0 && finite(r.X) && finite(r.Y) && finite(r.W) && finite(r.H) && math.Abs(r.X)+math.Abs(r.Y)+r.W+r.H < 1e8
}

func colorFloats(c color.Color) (float32, float32, float32, float32) {
	return paintcolor.Components(c)
}
