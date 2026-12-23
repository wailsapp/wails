package gpudraw

import (
	"hash/maphash"
	"image"
	"image/color"
	"math"
	"slices"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/damage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Recording the calls of a frame.
//
// A Recording is the list of what a frame asked the backend to draw: each call of a draw
// method (Fill, Text, DrawSurface, …) is an entry, and each scope (Clip, Opacity, Compose,
// WithFontFamily, …) an entry that opens it and one that ends it, with the entries of what was
// drawn inside between them. Every entry has a hash of what it draws (its arguments, and for a
// scope what it applies) and its ink: the rectangle of the target it covered, within the clips,
// measured as it was drawn (an opening and its end hold the ink of all of the scope).
//
// Replay draws a recording again, call for call. A frame recorded dry (Record with dry set)
// measures and hashes everything and submits nothing to the GPU, so that it can be compared
// with the frame before and replayed only where it differs.
//
// Only the calls made on the recording backend from outside it are entries: what a method
// draws through another of its methods (Shadow through Fill) is part of the method's entry.

// Op is what an entry draws.
type Op uint8

const (
	OpClear Op = iota + 1
	OpClearRegion
	OpFill
	OpBorder
	OpShadow
	OpLine
	OpPolygon
	OpText
	OpTextSpans
	OpTextEffect // text with a per-cluster style (textEffectCall)
	OpBitmap
	OpLayer
	OpTexture
	OpSurface
	OpGradient
	OpIcon
	OpGlass
	OpParticles
	OpVideo
	OpFills // consecutive fills of one colour and radius (fills.go)

	// scopes: the entry opens one; OpEnd ends the innermost one
	OpClip
	OpOutside
	OpClipTransformed
	OpLimit
	OpPortal
	OpOpacity
	OpCompose
	OpFontFamily
	OpTextDirection
	OpItalic
	OpScroll
	OpEnd
)

// Scope reports whether the entry opens a scope.
func (o Op) Scope() bool { return o >= OpClip && o < OpEnd }

// Entry flags.
const (
	// EntryVolatile: what the entry draws can change without its arguments changing (a texture
	// the backend does not own): it is to be drawn again whenever it is drawn.
	EntryVolatile uint8 = 1 << iota
	// EntryReads: the entry reads the target under its ink (glass blurs what is behind it).
	EntryReads
	// EntryPartial: a texture whose owner said what changed of it (DrawTextureChanged).
	EntryPartial
)

// Entry is a call of a recording.
type Entry struct {
	Op    Op
	Flags uint8
	Hash  uint64
	// Ink is the rectangle of the target (physical pixels, x0 y0 x1 y1) the entry covered;
	// empty (x1 <= x0) when it drew nothing.
	Ink [4]float32
	// End is, for an entry that opens a scope, the index of its OpEnd; for an OpEnd, the
	// index of the entry that opened it.
	End int32
	// local is Hash where the content of the scroll areas the entry is drawn in is, whatever
	// they are scrolled to (see scroll.go).
	local uint64
	// Raw is Ink before the clips: where the entry draws, clipped or not (reuse.go).
	Raw [4]float32

	r   fluidui.Rect // where (for a texture: where it is drawn; f is the part of it)
	f   [4]float64
	c   color.Color
	s   string
	n   int
	pts [2]int32 // a range of Recording.points
	x   any      // the arguments of the rarer calls (copied when the caller may change them)
}

// Recording is the list of the calls of a frame. Reuse one across frames: Record keeps its
// storage.
type Recording struct {
	Entries []Entry
	points  [][2]float64
	copies  []*gpu.Image          // the layers copied for its entries (layerRef)
	rects   []fluidui.Rect        // the rectangles of its fill runs (OpFills)
	ranges  map[string]reuseRange // its parts, by name (reuse.go)
	// Scale and Size are those of the backend it was recorded on.
	Scale float64
	Size  image.Point
}

type recorder struct {
	rec    *Recording
	depth  int        // > 0 while a recorded call draws: its own calls of other methods are not entries
	open   []int32    // the scopes open
	layers []*Backend // the layers the recording drew (see layerRef)
	fence  int32      // entries before it are not joined by what follows (fills.go)
	run    int32      // 1 + the index of the run fills join (fills.go); 0: none
	runC   color.NRGBA
	runR   float64
	dry    bool // the frame is recorded without drawing (Record); Backend.dry may be set otherwise too (Dry)
	// scrolled is the offset of the content of each scroll area (OpScroll) open, from the
	// outermost: the sum of the offsets of it and those around it (logical pixels).
	scrolled [][2]float64
}

// layerRef is an entry of a recording in progress that drew a layer. A layer can be drawn
// into after the frame drew it, later in the same frame (one layer shown in two places, drawn
// again between them): the frame then submits what it drew of the layer first (it would
// otherwise sample what the layer holds when its batch is submitted), and the entry is given a
// copy of what the layer held, so that the frame drawn again is the frame that was drawn.
type layerRef struct {
	parent *Backend
	rec    *Recording
	at     int
}

// modify is called before what the target holds changes.
func (b *Backend) modify() {
	b.gen++
	if len(b.layerRefs) == 0 || b.target == nil {
		return
	}
	for _, ref := range b.layerRefs {
		ref.parent.Flush()
	}
	size := b.target.Bounds().Size()
	copied := gpu.NewImage(size.X, size.Y)
	copied.DrawImage(b.target, &gpu.DrawImageOptions{Blend: gpu.BlendCopy})
	for _, ref := range b.layerRefs {
		if ref.at < len(ref.rec.Entries) && ref.rec.Entries[ref.at].Op == OpLayer {
			ref.rec.Entries[ref.at].x = layerCopy{copied}
		}
		ref.rec.copies = append(ref.rec.copies, copied)
	}
	b.layerRefs = b.layerRefs[:0]
}

// layerCopy is what a layer held when an entry drew it.
type layerCopy struct{ image *gpu.Image }

// Record makes the calls that follow, until StopRecording, entries of rec, which it clears.
// With dry the calls are measured and not drawn: nothing is submitted to the GPU and the
// target keeps its pixels.
func (b *Backend) Record(rec *Recording, dry bool) {
	rec.Entries, rec.points, rec.rects = rec.Entries[:0], rec.points[:0], rec.rects[:0]
	for i, c := range rec.copies {
		if i == 0 || c != rec.copies[i-1] {
			c.Dispose()
		}
	}
	rec.copies = rec.copies[:0]
	clear(rec.ranges)
	rec.Scale, rec.Size = b.scale, image.Pt(b.width, b.height)
	b.rec = recorder{rec: rec, open: b.rec.open[:0], layers: b.rec.layers[:0], scrolled: b.rec.scrolled[:0]}
	b.dry, b.rec.dry = dry, dry
}

// StopRecording ends the recording Record started.
func (b *Backend) StopRecording() {
	b.Flush()
	for _, layer := range b.rec.layers { // (what they hold now is what the frame drew)
		layer.layerRefs = layer.layerRefs[:0]
	}
	b.rec.layers = b.rec.layers[:0]
	b.rec.rec, b.dry, b.rec.dry = nil, false, false
}

// Recording reports whether calls are being recorded.
func (b *Backend) Recording() bool { return b.rec.rec != nil }

func (b *Backend) recording() bool { return b.rec.rec != nil && b.rec.depth == 0 }

// recCall starts a call that is the entry e; recEnd ends it and completes the entry.
// (the ink of a call is measured in leafInk, not on the stack: calls do not nest)
func (b *Backend) recCall(e *Entry) {
	b.rec.depth++
	b.inLeaf, b.leafInk = true, inkBox{}
	b.rec.rec.Entries = append(b.rec.rec.Entries, *e)
}

// recPoints keeps the caller's points in the recording's arena (not in Entry.x: an interface
// holding a slice is an allocation a call).
func (b *Backend) recPoints(points [][2]float64) [2]int32 {
	rec := b.rec.rec
	start := len(rec.points)
	rec.points = append(rec.points, points...)
	return [2]int32{int32(start), int32(len(rec.points))}
}

func (b *Backend) recEnd() {
	b.rec.depth--
	box := b.leafInk
	b.inLeaf = false
	if n := len(b.inkStack); n > 0 { // (what measures around it sees it)
		if box.any {
			b.inkStack[n-1].addBox(box)
		}
		if r := box.raw; r.any {
			b.inkStack[n-1].addRawBox(r)
		}
	}
	rec := b.rec.rec
	e := &rec.Entries[len(rec.Entries)-1]
	if e.Op == OpClear {
		box = inkBox{x0: 0, y0: 0, x1: float32(b.width), y1: float32(b.height), any: true}
		box.raw = box.inner()
	}
	e.Ink, e.Raw = box.rect(), box.raw.rect()
	e.Hash = rec.hash(e, [2]float64{})
	e.local = b.localHash(e)
}

// recOpen records the opening of a scope; recClose records its end. The calls made within the
// scope are entries of their own (a scope draws only through what it is given to call, and
// what it calls of the backend's methods itself is not recorded: see Opacity).
func (b *Backend) recOpen(e *Entry) {
	rec := b.rec.rec
	e.Hash = rec.hash(e, [2]float64{})
	e.local = b.localHash(e)
	b.rec.open = append(b.rec.open, int32(len(rec.Entries)))
	rec.Entries = append(rec.Entries, *e)
	b.inkStack = append(b.inkStack, inkBox{})
}

func (b *Backend) recClose() {
	box := b.inkPop()
	rec := b.rec.rec
	n := len(b.rec.open) - 1
	at := b.rec.open[n]
	b.rec.open = b.rec.open[:n]
	open := &rec.Entries[at]
	if open.Op == OpScroll {
		b.rec.scrolled = b.rec.scrolled[:len(b.rec.scrolled)-1]
	}
	if int(at) == len(rec.Entries)-1 { // (nothing was drawn in it: it draws nothing, and is left out)
		rec.Entries = rec.Entries[:at]
		return
	}
	open.Ink, open.Raw, open.End = box.rect(), box.raw.rect(), int32(len(rec.Entries))
	rec.Entries = append(rec.Entries, Entry{Op: OpEnd, Hash: hmix(open.Hash, uint64(OpEnd)), local: hmix(open.local, uint64(OpEnd)), Ink: open.Ink, Raw: open.Raw, End: at, Flags: open.Flags})
}

// inkPop ends the innermost measure, adds it to the one around it and returns it.
func (b *Backend) inkPop() inkBox {
	n := len(b.inkStack)
	box := b.inkStack[n-1]
	b.inkStack = b.inkStack[:n-1]
	if n > 1 {
		if box.any {
			b.inkStack[n-2].addBox(box)
		}
		if r := box.raw; r.any {
			b.inkStack[n-2].addRawBox(r)
		}
	}
	return box
}

func (k inkBox) rect() [4]float32 {
	if !k.any {
		return [4]float32{}
	}
	return [4]float32{floor32(k.x0), floor32(k.y0), ceil32(k.x1), ceil32(k.y1)}
}

// Replay draws the recording on the backend, which must not be recording, as its calls drew
// it. The recording must be of this backend's scale and size.
func (b *Backend) Replay(rec *Recording) {
	if b.closed || b.Recording() {
		return
	}
	b.replay(rec, 0, len(rec.Entries), nil)
}

// Dry runs draw without submitting anything to the GPU: what it draws is measured (and
// recorded, when the backend records) and not drawn. It is for measuring what drawing costs
// the CPU.
func (b *Backend) Dry(draw func()) {
	previous := b.dry
	b.dry = true
	defer func() { b.Flush(); b.dry = previous }()
	draw()
}

// replay draws entries [from, to) of rec; with keep, only those it reports true for (a scope
// is drawn when its opening is kept, and then with what is in it that is kept).
func (b *Backend) replay(rec *Recording, from, to int, keep func(int) bool) {
	for i := from; i < to; {
		e := &rec.Entries[i]
		if e.Op.Scope() {
			end := int(e.End)
			if keep == nil || keep(i) {
				inner := func() { b.replay(rec, i+1, end, keep) }
				b.replayScope(e, inner)
			}
			i = end + 1
			continue
		}
		if e.Op != OpEnd && (keep == nil || keep(i)) {
			b.replayCall(rec, e)
		}
		i++
	}
}

func (b *Backend) replayScope(e *Entry, inner func()) {
	switch e.Op {
	case OpClip:
		b.Clip(e.r, e.f[0], inner)
	case OpOutside:
		b.Outside(e.r, e.f[0], inner)
	case OpClipTransformed:
		switch matrix := e.x.(type) {
		case [6]float64:
			b.ClipTransformed(e.r, e.f[0], matrix, inner)
		case fluidui.ProjectiveMatrix:
			b.ClipProjected(e.r, e.f[0], matrix, inner)
		}
	case OpLimit:
		b.Limit(e.r, inner)
	case OpPortal:
		b.Portal(inner)
	case OpOpacity:
		b.Opacity(e.f[0], inner)
	case OpCompose:
		b.Compose(e.r, e.x.(fluidui.Composition), inner)
	case OpFontFamily:
		b.WithFontFamily(fluidui.FontFamily(e.s), inner)
	case OpTextDirection:
		b.WithTextDirection(fluidui.Direction(e.s), inner)
	case OpItalic:
		b.WithItalic(e.n != 0, inner)
	case OpScroll:
		b.ScrollContent(e.s, e.r, [2]float64{e.f[0], e.f[1]}, inner)
	}
}

func (b *Backend) replayCall(rec *Recording, e *Entry) {
	var pts [][2]float64
	if e.Op == OpLine || e.Op == OpPolygon { // (a run's range is of rects)
		pts = rec.points[e.pts[0]:e.pts[1]]
	}
	switch e.Op {
	case OpClear:
		b.Clear(e.c)
	case OpClearRegion:
		b.ClearRegion(e.r, e.c)
	case OpFill:
		b.Fill(e.r, e.f[0], e.c)
	case OpBorder:
		b.Border(e.r, e.f[0], e.f[1], e.c)
	case OpShadow:
		b.Shadow(e.r, e.f[0], e.f[1], e.c)
	case OpLine:
		b.Line(pts, e.f[0], e.c)
	case OpPolygon:
		b.Polygon(pts, e.c)
	case OpText:
		b.Text(e.r, e.s, e.f[0], e.n, e.c, e.f[2] != 0, e.f[1])
	case OpTextSpans:
		b.TextSpans(e.r, e.s, e.f[0], e.n, e.c, e.x.([]fluidui.TextSpan))
	case OpTextEffect:
		call := e.x.(*textEffectCall)
		if call.spans != nil {
			b.TextSpansWithEffect(e.r, e.s, e.f[0], e.n, e.c, call.spans, call)
		} else {
			b.TextWithEffect(e.r, e.s, e.f[0], e.n, e.c, e.f[2] != 0, e.f[1], call)
		}
	case OpBitmap:
		b.Bitmap(e.x.(*image.RGBA), e.source(), e.r)
	case OpLayer:
		if c, ok := e.x.(layerCopy); ok {
			b.drawTexture(c.image, e.source(), e.r, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		} else {
			_ = b.DrawLayer(e.x.(*Backend), e.source(), e.r)
		}
	case OpTexture:
		_ = b.DrawTexture(e.x.(textureCall).texture, e.source(), e.r)
	case OpSurface:
		b.DrawSurface(e.r, e.x.(fluidui.SurfaceStyle))
	case OpGradient:
		if e.f[2] != 0 {
			b.FillLinearGradient(e.r, e.f[0], e.f[1], e.c, e.bottom())
		} else {
			b.FillVerticalGradient(e.r, e.f[0], e.c, e.bottom())
		}
	case OpIcon:
		c, _ := e.c.(color.NRGBA)
		b.DrawIcon(e.r, lucide.Icon(e.n), e.f[0], c)
	case OpGlass:
		g := e.x.(*glassCall)
		b.DrawLiquidGlassGroup(g.regions, g.options)
	case OpParticles:
		p := e.x.(*particleCall)
		b.DrawMotionParticles(e.r, p.field, p.samples, p.order)
	case OpVideo:
		b.drawTexture(e.x.(videoCall).texture, e.source(), e.r, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	case OpFills:
		for _, r := range rec.rects[e.pts[0]:e.pts[1]] {
			b.Fill(r, e.f[0], e.c)
		}
	}
}

type glassCall struct {
	regions    []fluidui.GlassRegion
	options    fluidui.GlassOptions
	saturation float64
	frost      float64
	magnify    float64
}

type particleCall struct {
	field   fluidui.MotionField
	samples []fluidui.MotionSample // (the caller's: the batch is kept while they are the same slice)
	order   []uint32
}

var hashSeed = maphash.MakeSeed()

func hmix(h, v uint64) uint64 {
	h ^= v
	h *= 0x9E3779B97F4A7C15
	return h ^ h>>29
}

func hfloat(h uint64, v float64) uint64 { return hmix(h, math.Float64bits(v)) }

func hrect(h uint64, r fluidui.Rect) uint64 {
	return hfloat(hfloat(hfloat(hfloat(h, r.X), r.Y), r.W), r.H)
}

func hcolor(h uint64, c color.Color) uint64 {
	switch c := c.(type) {
	case nil:
		return hmix(h, 1)
	case color.NRGBA:
		return hmix(h, 1<<32|uint64(c.R)<<24|uint64(c.G)<<16|uint64(c.B)<<8|uint64(c.A))
	}
	r, g, b, a := colorFloats(c)
	return hmix(hmix(h, uint64(math.Float32bits(r))<<32|uint64(math.Float32bits(g))), uint64(math.Float32bits(b))<<32|uint64(math.Float32bits(a)))
}

func hnrgba(h uint64, c color.NRGBA) uint64 {
	return hmix(h, uint64(c.R)<<24|uint64(c.G)<<16|uint64(c.B)<<8|uint64(c.A))
}

func hstring(h uint64, s string) uint64 { return hmix(h, maphash.String(hashSeed, s)+uint64(len(s))) }

func hpaint(h uint64, p fluidui.Paint) uint64 {
	h = hnrgba(h, p.Color)
	if g := p.Gradient; g != nil {
		h = hmix(h, uint64(g.Kind)+1)
		h = hfloat(hfloat(hfloat(hfloat(h, g.X0), g.Y0), g.X1), g.Y1)
		for _, s := range g.Stops {
			h = hnrgba(hfloat(h, s.Offset), s.Color)
		}
	}
	if m := p.Image; m != nil {
		h = hmix(h, uint64(uintptr(ptrOf(m.Bitmap.Pixels()))))
		h = hstring(hmix(h, uint64(m.Repeat)+1), string(m.Fit))
		h = hfloat(hfloat(hfloat(h, m.X), m.Y), m.Fade)
	}
	return h
}

// hash is what entry e draws, as far as its arguments say, moved by d (logical pixels): with
// d the offset of the scroll areas it is drawn in, it is what the entry draws where the
// content of those areas is, whatever they are scrolled to (see scroll.go).
func (rec *Recording) hash(e *Entry, d [2]float64) uint64 {
	if e.Op == OpFills {
		h := fillsHash(e)
		for _, r := range rec.rects[e.pts[0]:e.pts[1]] {
			h = hrect(h, moved(r, d))
		}
		return h
	}
	h := hmix(uint64(e.Op), uint64(e.Flags))
	r := e.r
	if e.Op == OpClipTransformed { // (not moved: it is another entry where it is scrolled)
		h = hfloat(hfloat(h, d[0]), d[1])
	} else {
		r = moved(r, d)
	}
	h = hrect(h, r)
	h = hfloat(hfloat(h, e.f[0]), e.f[1])
	if e.f[2] != 0 || e.f[3] != 0 {
		h = hfloat(hfloat(h, e.f[2]), e.f[3])
	}
	h = hcolor(h, e.c)
	if e.s != "" {
		h = hstring(h, e.s)
	}
	h = hmix(h, uint64(e.n))
	for _, p := range rec.points[e.pts[0]:e.pts[1]] {
		h = hfloat(hfloat(h, p[0]+d[0]), p[1]+d[1])
	}
	switch x := e.x.(type) {
	case [6]float64:
		for _, v := range x {
			h = hfloat(h, v)
		}
	case fluidui.ProjectiveMatrix:
		for _, v := range x {
			h = hfloat(h, v)
		}
	case *textEffectCall:
		for _, style := range x.styles {
			t := style.transform
			h = hmix(h, uint64(style.offset)<<1|uint64(boolBit(style.styled)))
			for _, v := range [...]float64{style.opacity, t.X, t.Y, t.ScaleX, t.ScaleY, t.Rotation, t.OriginX, t.OriginY} {
				h = hfloat(h, v)
			}
		}
		for _, span := range x.spans {
			h = hnrgba(hmix(h, uint64(span.Start)<<32|uint64(uint32(span.End))), span.Color)
		}
	case fluidui.Composition:
		for _, v := range movedProjection(x.Projection, d) {
			h = hfloat(h, v)
		}
		for _, v := range movedCompositionMatrix(x.Matrix, d) {
			h = hfloat(h, v)
		}
		if x.Wipe != nil {
			w := x.Wipe
			h = hmix(h, uint64(w.Shape)+1)
			for _, v := range []float64{w.Progress, w.Angle, w.Softness, w.OriginX, w.OriginY} {
				h = hfloat(h, v)
			}
		}
		f := x.Filter.Normalize()
		for _, v := range []float64{f.Blur, f.Brightness, f.Saturation, f.Contrast, f.Grayscale, f.Sepia} {
			h = hfloat(h, v)
		}
		if s := x.Shader; s != nil {
			h = hstring(h, string(s.Effect))
			h = hfloat(hfloat(hfloat(h, s.Progress), s.Amount), s.Softness)
			if s.Shader != nil {
				h = hstring(h, s.Shader.Source)
				for _, v := range s.Shader.Parameters {
					h = hfloat(h, float64(v))
				}
			}
		}
		h = hfloat(h, x.Opacity)
		t := x.Transform
		if t.BackfaceHidden {
			h = hmix(h, 1)
		}
		for _, v := range [...]float64{t.X, t.Y, t.ScaleX, t.ScaleY, t.Rotation, t.OriginX, t.OriginY, t.SkewX, t.SkewY, t.RotationX, t.RotationY, t.Perspective, t.Z, x.Fade.Top, x.Fade.Right, x.Fade.Bottom, x.Fade.Left} {
			h = hfloat(h, v)
		}
		if x.FadeBounds != (fluidui.Rect{}) {
			h = hrect(h, moved(x.FadeBounds, d))
		}
	case []fluidui.TextSpan:
		for _, s := range x {
			h = hnrgba(hmix(h, uint64(s.Start)<<32|uint64(uint32(s.End))), s.Color)
		}
	case *image.RGBA:
		h = hmix(h, uint64(uintptr(ptrOf(x))))
	case *Backend:
		h = hmix(hmix(h, uint64(uintptr(ptrOf(x)))), x.gen)
	case textureCall: // (what the texture holds is not hashed: the flags say how it changes)
		h = hmix(h, uint64(uintptr(ptrOf(x.texture))))
	case fluidui.SurfaceStyle:
		h = hpaint(hpaint(hfloat(hfloat(h, x.Radius), x.BorderWidth), x.Fill), x.Border)
		for _, s := range x.Shadows {
			h = hfloat(hfloat(hfloat(hfloat(h, s.X), s.Y), s.Blur), s.Spread)
			h = hnrgba(h, s.Color)
			if s.Inset {
				h = hmix(h, 1)
			}
		}
	case *glassCall:
		for _, r := range x.regions {
			h = hfloat(hrect(h, moved(r.Bounds, d)), r.Radius)
		}
		o := x.options
		h = hmix(h, uint64(o.Variant))
		for _, v := range [...]float64{o.Radius, o.Thickness, o.BevelRadius, o.MergeDistance, x.saturation, x.frost, x.magnify, o.Interaction.X + d[0], o.Interaction.Y + d[1]} {
			h = hfloat(h, v)
		}
		h = hnrgba(h, o.Tint)
		if o.Saturation != nil {
			h = hmix(h, 1)
		}
		h = hmix(h, boolBit(o.ReducedTransparency)|boolBit(o.Interaction.Hovered)<<1|boolBit(o.Interaction.Pressed)<<2)
	case *particleCall:
		f := x.field
		h = hstring(h, f.Shape)
		for _, v := range [...]float64{f.Time, f.Spread, f.Twist, f.Rotation, f.Tilt} {
			h = hfloat(h, v)
		}
		h = hmix(h, uint64(f.Count)<<2|boolBit(f.Grid)<<1|boolBit(f.Trails))
		for i, s := range x.samples {
			h = hnrgba(hfloat(hfloat(h, s.X), s.Y), s.Color)
			h = hmix(h, uint64(x.order[i]))
		}
	case gradientBottom:
		h = hcolor(h, x.c)
	case videoCall:
		h = hmix(hmix(h, uint64(uintptr(ptrOf(x.texture)))), x.sequence)
	}
	return h
}

func moved(r fluidui.Rect, d [2]float64) fluidui.Rect {
	if r == (fluidui.Rect{}) {
		return r
	}
	r.X, r.Y = r.X+d[0], r.Y+d[1]
	return r
}

func ptrOf[T any](p *T) unsafe.Pointer { return unsafe.Pointer(p) }

func boolBit(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

type textureCall struct {
	texture *gpu.Image
	changed image.Rectangle // with EntryPartial: what changed of it, in its pixels
	whole   bool
}

type videoCall struct {
	texture  *gpu.Image
	sequence uint64
}

func copyGradient(g *fluidui.Gradient) *fluidui.Gradient {
	if g == nil {
		return nil
	}
	c := *g
	c.Stops = append([]fluidui.ColorStop(nil), g.Stops...)
	return &c
}

// Items is the damage summary of the recording: an item per entry, with what it draws and
// where (whole pixels). The entries drawn within a transformed composition have its box: what
// they draw lands where the transform puts it, not where they were measured.
func (rec *Recording) Items(dst []damage.Item) []damage.Item {
	dst = slices.Grow(dst[:0], len(rec.Entries))[:len(rec.Entries)]
	var within [4]float32 // the box of the transformed composition the entries are in, if any
	until := -1
	for i := range rec.Entries {
		e := &rec.Entries[i]
		if i > until {
			until = -1
		}
		box := e.Ink
		if until >= 0 {
			box = within
		} else if e.Op == OpCompose {
			if c := e.x.(fluidui.Composition); c.Transform != (fluidui.Transform{}) || c.Matrix != ([6]float64{}) || c.Projection != (fluidui.ProjectiveMatrix{}) {
				within, until = e.Ink, int(e.End)
			}
		}
		var flags uint8
		if e.Flags&EntryVolatile != 0 {
			flags |= damage.Volatile
		}
		if e.Flags&EntryReads != 0 {
			flags |= damage.Reads
		}
		// (a pixel of margin: what an antialiased edge reaches past its measure)
		it := damage.Item{Hash: e.Hash, Flags: flags}
		if box[2] > box[0] && box[3] > box[1] {
			it.Box = damage.Rect{X0: int(box[0]) - 1, Y0: int(box[1]) - 1, X1: int(box[2]) + 1, Y1: int(box[3]) + 1}
		}
		if e.Flags&EntryPartial != 0 {
			if until >= 0 { // (within a transform, what changed is somewhere in the box)
				it.Flags |= damage.Volatile
			} else {
				it.Flags |= damage.Partial
				it.Changed = rec.textureChanged(e, it.Box)
			}
		}
		dst[i] = it
	}
	return dst
}

// ReplayRegions draws the recording again within each of the regions only, on the picture the
// target holds: the entries whose items reach a region, clipped to it, the way they drew the
// whole frame. items are the recording's (Items).
func (b *Backend) ReplayRegions(rec *Recording, items []damage.Item, regions []damage.Rect) {
	if b.closed || b.Recording() || len(items) != len(rec.Entries) {
		return
	}
	b.Flush()
	whole := b.destination
	defer func() { b.Flush(); b.destination = whole }()
	for _, region := range regions {
		area := image.Rect(region.X0, region.Y0, region.X1, region.Y1).Intersect(whole.Bounds())
		if area.Empty() {
			continue
		}
		b.destination = whole.SubImage(area).(*gpu.Image)
		r := damage.Rect{X0: area.Min.X, Y0: area.Min.Y, X1: area.Max.X, Y1: area.Max.Y}
		b.replay(rec, 0, len(rec.Entries), func(i int) bool { return items[i].Box.Overlap(r) > 0 })
		b.Flush()
	}
}

// textureChanged maps what changed of the texture of entry e (its pixels) to the target, within
// the entry's box: grown by a pixel, for the filtering of a texture drawn at another scale.
func (rec *Recording) textureChanged(e *Entry, box damage.Rect) damage.Rect {
	c := e.x.(textureCall).changed
	if c.Empty() {
		return damage.Rect{}
	}
	src, dst := e.source(), e.r
	s := rec.Scale
	sx, sy := dst.W*s/src.W, dst.H*s/src.H
	r := damage.Rect{
		X0: int(math.Floor(dst.X*s+(float64(c.Min.X)-src.X)*sx)) - 1, Y0: int(math.Floor(dst.Y*s+(float64(c.Min.Y)-src.Y)*sy)) - 1,
		X1: int(math.Ceil(dst.X*s+(float64(c.Max.X)-src.X)*sx)) + 1, Y1: int(math.Ceil(dst.Y*s+(float64(c.Max.Y)-src.Y)*sy)) + 1,
	}
	r.X0, r.Y0, r.X1, r.Y1 = max(r.X0, box.X0), max(r.Y0, box.Y0), min(r.X1, box.X1), min(r.Y1, box.Y1)
	if r.Empty() {
		return damage.Rect{}
	}
	return r
}

// gradientBottom is the colour a gradient ends with, when it is not a color.NRGBA (Entry.n
// holds that).
type gradientBottom struct{ c color.Color }

func (e *Entry) bottom() color.Color {
	if x, ok := e.x.(gradientBottom); ok {
		return x.c
	}
	n := uint32(e.n)
	return color.NRGBA{R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8), A: uint8(n)}
}

// source is the part of the image a textured entry draws (f).
func (e *Entry) source() fluidui.Rect {
	return fluidui.Rect{X: e.f[0], Y: e.f[1], W: e.f[2], H: e.f[3]}
}

func floor32(v float32) float32 {
	t := float32(int32(v))
	if t > v {
		t--
	}
	return t
}

func ceil32(v float32) float32 {
	t := float32(int32(v))
	if t < v {
		t++
	}
	return t
}
