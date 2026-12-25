package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"os"
)

// Reusing what the last frame drew.
//
// A retained frame is recorded whole, but most of it is what the frame before drew: the
// renderer names the parts it draws (a widget and what it holds) with a key of everything
// that part's drawing depends on (fluidui.ReuseBackend). When the last frame drew a part with
// the same key, in the same clips and fonts, its entries are copied into this frame's
// recording instead of being drawn again; when only the scroll areas around it scrolled, they
// are copied moved by the scroll, their ink measured again within the clips around them.
//
// A part is not copied when it holds what the backend cannot know is unchanged (a layer, a
// borrowed texture, video, particles, glass), nor moved when it holds a portal, a composition
// or a transformed clip, when a move is not exact in floating point (scales that are not a
// power of two), or by a fraction of a logical pixel.

var _ fluidui.ReuseBackend = (*Backend)(nil)

// reuseRange is a part of a recording: its entries [from, to), the key and the context it was
// drawn with, and the scroll it was drawn at.
type reuseRange struct {
	from, to          int32
	key, ctx          uint64
	scroll            [2]float64
	reusable, movable bool
}

type reuseOpen struct {
	id      string
	key     uint64
	ctx     uint64
	from    int32
	scroll  [2]float64
	skip    bool
	checked int32 // in check mode: where the copy that would have been made starts (-1: none)
}

// ReuseStats counts the entries frames copied instead of drawing.
type ReuseStats struct {
	Copied, Moved, Recorded int // entries
	Parts                   int // parts copied
	// Checked and Mismatched count, in check mode (ReuseCheck), the parts that would have been
	// copied and were drawn again to compare, and those whose drawing differed from the copy.
	Checked, Mismatched int
	MismatchIDs         []string
	MismatchWhy         []string // what differed first, for each
}

// ReuseCheck makes the backend draw every part it could copy and compare the drawing with
// the copy (ReuseStats.Mismatched): a test of the keys the renderer gives. FLUIDUI_REUSE_CHECK=1
// sets it.
var reuseCheckEnv = os.Getenv("FLUIDUI_REUSE_CHECK") != ""

// ReuseStats returns the counts so far.
func (b *Backend) ReuseStats() ReuseStats { return b.reuse.stats }

// ResetReuseStats starts counting again.
func (b *Backend) ResetReuseStats() { b.reuse.stats = ReuseStats{} }

type reuseState struct {
	open    []reuseOpen
	stats   ReuseStats
	check   bool
	scratch Recording // in check mode: the copy compared with the drawing
}

// SetReuseCheck turns check mode on or off.
func (b *Backend) SetReuseCheck(on bool) { b.reuse.check = on }

func (b *Backend) checking() bool { return b.reuse.check || reuseCheckEnv }

// scrollTotal is the offset of the scroll content being drawn (the sum of the scroll areas
// open).
func (b *Backend) scrollTotal() [2]float64 {
	if n := len(b.rec.scrolled); n > 0 {
		return b.rec.scrolled[n-1]
	}
	return [2]float64{}
}

// reuseContext is a hash of what the entries drawn now depend on besides their arguments: the
// clips, the limit, portals and groups open, the font state and the scale.
func (b *Backend) reuseContext() uint64 {
	h := hmix(uint64(b.portalDepth)<<32|uint64(b.groupDepth), uint64(b.origin.X)<<32|uint64(uint32(b.origin.Y)))
	h = hfloat(h, b.scale)
	for _, c := range b.clips {
		h = hrect(hfloat(h, c.radius), c.box)
		h = hmix(h, boolBit(c.outside))
		for _, v := range c.inverse {
			h = hfloat(h, v)
		}
	}
	if b.limit != nil {
		h = hrect(hmix(h, 7), b.limit.box)
	}
	if t := b.text; t != nil {
		h = hstring(hstring(h, string(t.family)), string(t.direction))
		h = hmix(h, boolBit(t.italic))
	}
	return h
}

// Reusing reports whether parts are recorded for the next frame to copy: within a retained
// frame (BeginFrame).
func (b *Backend) Reusing() bool { return b.frames.open && b.recording() }

// BeginReusable starts a part named id with key (zero: not reusable).
func (b *Backend) BeginReusable(id string, key uint64) {
	if !b.recording() || key == 0 {
		b.reuse.open = append(b.reuse.open, reuseOpen{skip: true})
		return
	}
	b.rec.fence, b.rec.run = int32(len(b.rec.rec.Entries)), 0
	o := reuseOpen{id: id, key: key, ctx: b.reuseContext(), from: int32(len(b.rec.rec.Entries)), scroll: b.scrollTotal(), checked: -1}
	if b.checking() {
		if r, d, ok := b.reusableRange(id, key, o.ctx); ok {
			o.checked = int32(len(b.reuse.scratch.Entries))
			if !b.copyRange(&b.reuse.scratch, r, d, false) {
				o.checked = -1
			}
		}
	}
	b.reuse.open = append(b.reuse.open, o)
}

// EndReusable ends the part BeginReusable started.
func (b *Backend) EndReusable() {
	n := len(b.reuse.open) - 1
	if n < 0 {
		return
	}
	o := b.reuse.open[n]
	b.reuse.open = b.reuse.open[:n]
	if o.skip || b.rec.rec == nil {
		return
	}
	rec := b.rec.rec
	to := int32(len(rec.Entries))
	b.rec.fence, b.rec.run = to, 0
	reusable, movable := classify(rec.Entries[o.from:to])
	if rec.ranges == nil {
		rec.ranges = map[string]reuseRange{}
	}
	rec.ranges[o.id] = reuseRange{from: o.from, to: to, key: o.key, ctx: o.ctx, scroll: o.scroll, reusable: reusable, movable: movable}
	if o.checked >= 0 {
		b.reuse.stats.Checked++
		if why := sameEntries(rec, o.from, to, &b.reuse.scratch, o.checked); why != "" {
			b.reuse.stats.Mismatched++
			b.reuse.stats.MismatchIDs = append(b.reuse.stats.MismatchIDs, o.id)
			b.reuse.stats.MismatchWhy = append(b.reuse.stats.MismatchWhy, why)
		}
		b.reuse.scratch.Entries, b.reuse.scratch.points, b.reuse.scratch.rects = b.reuse.scratch.Entries[:o.checked], b.reuse.scratch.points[:0], b.reuse.scratch.rects[:0]
	}
}

// ReuseDraw draws the part id as the last frame drew it, when it drew it with key in the same
// context, and reports whether it did. In check mode it does not (the part is drawn, and
// compared with the copy: see BeginReusable).
func (b *Backend) ReuseDraw(id string, key uint64) bool {
	if key == 0 || !b.recording() || b.checking() {
		return false
	}
	ctx := b.reuseContext()
	r, d, ok := b.reusableRange(id, key, ctx)
	if !ok {
		return false
	}
	rec := b.rec.rec
	from := int32(len(rec.Entries))
	if !b.copyRange(rec, r, d, true) {
		return false
	}
	to := int32(len(rec.Entries))
	b.rec.fence, b.rec.run = to, 0
	if rec.ranges == nil {
		rec.ranges = map[string]reuseRange{}
	}
	rec.ranges[id] = reuseRange{from: from, to: to, key: key, ctx: ctx, scroll: b.scrollTotal(), reusable: true, movable: r.movable}
	b.reuse.stats.Parts++
	if d != ([2]float64{}) {
		b.reuse.stats.Moved += int(to - from)
	}
	b.reuse.stats.Copied += int(to - from)
	b.frames.copied += int(to - from)
	if !b.rec.dry { // (a frame drawn as it is recorded draws what it copies)
		b.rec.depth++
		b.replay(rec, int(from), int(to), nil)
		b.rec.depth--
	}
	return true
}

// reusableRange finds the part id of the last frame, drawn with key in context ctx, and how
// much its entries are to be moved (logical pixels).
func (b *Backend) reusableRange(id string, key, ctx uint64) (reuseRange, [2]float64, bool) {
	f := &b.frames
	if !f.open || !f.valid || f.prev.Scale != b.scale || f.prev.Size != f.cur.Size {
		return reuseRange{}, [2]float64{}, false
	}
	r, ok := f.prev.ranges[id]
	if !ok || r.key != key || r.ctx != ctx || !r.reusable {
		return reuseRange{}, [2]float64{}, false
	}
	now := b.scrollTotal()
	d := [2]float64{r.scroll[0] - now[0], r.scroll[1] - now[1]}
	// (moves by whole logical pixels only: widgets round some of what they draw to logical
	// pixels, a text's baseline, a switch's thumb, which a move by a fraction of one does not
	// move as much)
	if d != ([2]float64{}) && (!r.movable || !exactScale(b.scale) || d[0] != math.Trunc(d[0]) || d[1] != math.Trunc(d[1])) {
		return reuseRange{}, [2]float64{}, false
	}
	return r, d, true
}

// exactScale reports whether moving by whole device pixels is exact in floating point: the
// scale is a power of two.
func exactScale(s float64) bool {
	frac, _ := math.Frexp(s)
	return frac == .5
}

// classify reports whether entries can be copied, and moved.
func classify(entries []Entry) (reusable, movable bool) {
	reusable, movable = true, true
	for i := range entries {
		switch e := &entries[i]; e.Op {
		case OpLayer, OpTexture, OpVideo, OpParticles, OpGlass, OpClear:
			return false, false
		case OpPortal, OpCompose, OpOpacity, OpClipTransformed, OpLimit, OpClearRegion:
			movable = false
		}
	}
	return reusable, movable
}

// copyRange copies the entries of part r of the last frame into rec, moved by d (logical
// pixels); with measure, their ink counts as drawn now. It reports false, having copied
// nothing, when the ink of a text it moves is not known where it moves to.
func (b *Backend) copyRange(rec *Recording, r reuseRange, d [2]float64, measure bool) bool {
	prev := &b.frames.prev
	base := int32(len(rec.Entries)) - r.from
	moved := d != ([2]float64{})
	var texts []inkBox // (moved: the raw ink of each text, where it moves to)
	if moved {
		if !exactMove(prev, r) {
			return false
		}
		var ok bool
		if texts, ok = b.movedTextInks(prev, r, d); !ok {
			return false
		}
	}
	dx, dy := float32(d[0]*b.scale), float32(d[1]*b.scale)
	// the clips around the part (they are the same as when it was drawn: the context is), and
	// those within it as the copy goes
	var clips [][4]float32
	if moved {
		for _, c := range b.clips {
			if !c.outside && c.inverse == ([6]float64{}) {
				clips = append(clips, [4]float32{float32(c.box.X), float32(c.box.Y), float32(c.box.X + c.box.W), float32(c.box.Y + c.box.H)})
			}
		}
	}
	var open []int // the clip scopes within the part, by index in clips
	for i := r.from; i < r.to; i++ {
		e := prev.Entries[i]
		e.End += base
		if e.Op == OpFills {
			start := len(rec.rects)
			for _, x := range prev.rects[e.pts[0]:e.pts[1]] {
				x.X, x.Y = x.X+d[0], x.Y+d[1]
				rec.rects = append(rec.rects, x)
			}
			e.pts = [2]int32{int32(start), int32(len(rec.rects))}
		} else if pts := prev.points[e.pts[0]:e.pts[1]]; len(pts) > 0 {
			start := len(rec.points)
			for _, p := range pts {
				rec.points = append(rec.points, [2]float64{p[0] + d[0], p[1] + d[1]})
			}
			e.pts = [2]int32{int32(start), int32(len(rec.points))}
		}
		if moved {
			moveEntry(&e, d)
			e.Hash = rec.hash(&e, [2]float64{})
			e.Raw = movedBox(e.Raw, dx, dy)
			if e.Op == OpText || e.Op == OpTextSpans {
				e.Raw, texts = texts[0].inner().rect(), texts[1:]
			}
			ink := e.Raw
			for _, c := range clips {
				ink = clipBox(ink, c)
			}
			e.Ink = clipBox(ink, [4]float32{0, 0, float32(b.width), float32(b.height)})
			if e.Op == OpPolygon &&
				prev.Entries[i].Ink[2] <= prev.Entries[i].Ink[0] && e.Ink[2] > e.Ink[0] &&
				len(triangulate(rec.points[e.pts[0]:e.pts[1]])) == 0 {
				// Excluded polygons keep conservative raw fringe bounds without
				// tessellation. Validate a path when a move first reveals it so
				// invalid geometry retains its original empty ink.
				e.Raw, e.Ink = [4]float32{}, [4]float32{}
			}
			switch {
			case e.Op == OpClip || e.Op == OpLimit:
				p := b.physical(e.r)
				clips = append(clips, [4]float32{float32(p.X), float32(p.Y), float32(p.X + p.W), float32(p.Y + p.H)})
				open = append(open, len(clips)-1)
			case e.Op == OpEnd && (prev.Entries[e.End-base].Op == OpClip || prev.Entries[e.End-base].Op == OpLimit):
				clips = clips[:open[len(open)-1]]
				open = open[:len(open)-1]
			}
		}
		rec.Entries = append(rec.Entries, e)
		if measure && len(b.inkStack) != 0 && e.Ink[2] > e.Ink[0] {
			top := &b.inkStack[len(b.inkStack)-1]
			top.add(float64(e.Ink[0]), float64(e.Ink[1]), float64(e.Ink[2]), float64(e.Ink[3]))
			top.addRaw(float64(e.Raw[0]), float64(e.Raw[1]), float64(e.Raw[2]), float64(e.Raw[3]))
		}
	}
	if moved { // (a scope's ink is what was drawn within it, as a drawing measures it)
		first := int32(len(rec.Entries)) - (r.to - r.from)
		for i := int32(len(rec.Entries)) - 1; i >= first; i-- {
			e := &rec.Entries[i]
			if !e.Op.Scope() {
				continue
			}
			var ink, raw inkBox
			for k := i + 1; k < e.End; k++ {
				if in := rec.Entries[k]; in.Ink[2] > in.Ink[0] {
					ink.add(float64(in.Ink[0]), float64(in.Ink[1]), float64(in.Ink[2]), float64(in.Ink[3]))
				}
				if in := rec.Entries[k]; in.Raw[2] > in.Raw[0] {
					raw.add(float64(in.Raw[0]), float64(in.Raw[1]), float64(in.Raw[2]), float64(in.Raw[3]))
				}
			}
			e.Ink, e.Raw = ink.rect(), raw.rect()
			end := &rec.Entries[e.End]
			end.Ink, end.Raw = e.Ink, e.Raw
			end.Hash = hmix(e.Hash, uint64(OpEnd))
		}
	}
	return true
}

// moveEntry moves what entry e draws by d (logical pixels), as hash moves it.
func moveEntry(e *Entry, d [2]float64) {
	e.r = moved(e.r, d)
	switch x := e.x.(type) {
	case fluidui.Composition:
		x.FadeBounds = moved(x.FadeBounds, d)
		x.Matrix = movedCompositionMatrix(x.Matrix, d)
		x.Projection = movedProjection(x.Projection, d)
		e.x = x
	}
}

func movedBox(b [4]float32, dx, dy float32) [4]float32 {
	if b[2] <= b[0] {
		return b
	}
	return [4]float32{b[0] + dx, b[1] + dy, b[2] + dx, b[3] + dy}
}

// clipBox is the part of box b within c, on whole pixels (empty: zero).
func clipBox(b, c [4]float32) [4]float32 {
	if b[2] <= b[0] {
		return [4]float32{}
	}
	o := [4]float32{max(b[0], c[0]), max(b[1], c[1]), min(b[2], c[2]), min(b[3], c[3])}
	if o[2] <= o[0] || o[3] <= o[1] {
		return [4]float32{}
	}
	return [4]float32{float32(math.Floor(float64(o[0]))), float32(math.Floor(float64(o[1]))), float32(math.Ceil(float64(o[2]))), float32(math.Ceil(float64(o[3])))}
}

// sameEntries says how the entries [from, to) of a differ from those of b from at (empty:
// they do not).
func sameEntries(a *Recording, from, to int32, b *Recording, at int32) string {
	if n := len(b.Entries) - int(at); n != int(to-from) {
		return fmt.Sprintf("%d entries drawn, %d copied", to-from, n)
	}
	for i := from; i < to; i++ {
		x, y := &a.Entries[i], &b.Entries[at+i-from]
		switch {
		case x.Op != y.Op:
			return fmt.Sprintf("#%d drawn %s, copied %s", i-from, x.Op, y.Op)
		case x.Hash != y.Hash:
			return fmt.Sprintf("#%d %s: drawn r %v f %v s %q, copied r %v f %v s %q", i-from, x.Op, x.r, x.f, x.s, y.r, y.f, y.s)
		case x.Ink != y.Ink:
			return fmt.Sprintf("#%d %s: drawn ink %v raw %v, copied ink %v raw %v", i-from, x.Op, x.Ink, x.Raw, y.Ink, y.Raw)
		case (x.Op.Scope() || x.Op == OpEnd) && x.End-from != y.End-at:
			return fmt.Sprintf("#%d %s: ends differ", i-from, x.Op)
		}
	}
	return ""
}

// movedTextInks is the raw ink of each text of part r moved by d, from the inks texts drew
// (textInks): a text's baseline is rounded to logical pixels, so moving it by a fraction of
// one does not move its ink as much. It reports false when one is not known.
func (b *Backend) movedTextInks(prev *Recording, r reuseRange, d [2]float64) ([]inkBox, bool) {
	var out []inkBox
	type fontState struct {
		family    fluidui.FontFamily
		direction fluidui.Direction
		italic    bool
	}
	var state fontState
	if b.text != nil {
		state = fontState{b.text.family, b.text.direction, b.text.italic}
	}
	var stack []fontState
	for i := r.from; i < r.to; i++ {
		e := &prev.Entries[i]
		switch e.Op {
		case OpFontFamily, OpTextDirection, OpItalic:
			stack = append(stack, state)
			switch e.Op {
			case OpFontFamily:
				state.family = fluidui.FontFamily(e.s)
			case OpTextDirection:
				state.direction = fluidui.Direction(e.s)
			default:
				state.italic = e.n != 0
			}
		case OpEnd:
			if op := prev.Entries[e.End].Op; op == OpFontFamily || op == OpTextDirection || op == OpItalic {
				state, stack = stack[len(stack)-1], stack[:len(stack)-1]
			}
		case OpText, OpTextSpans:
			bounds := moved(e.r, d)
			ox, oy := math.Floor(bounds.X*b.scale), math.Floor(bounds.Y*b.scale)
			key := textInkKey{label: e.s, size: e.f[0], tracking: e.f[1], w: bounds.W, h: bounds.H, fx: bounds.X*b.scale - ox, fy: bounds.Y*b.scale - oy,
				lx: bounds.X - math.Floor(bounds.X), ly: bounds.Y - math.Floor(bounds.Y),
				weight: e.n, center: e.f[2] != 0, italic: state.italic, family: state.family, direction: state.direction}
			if e.Op == OpTextSpans {
				key.tracking, key.center = 0, false
			}
			key.normalizeWidth()
			box, ok := b.textInks[key]
			if !ok {
				return nil, false
			}
			if box.any { // (placed as the drawing places it: see drawText)
				box.x0, box.y0 = float32(float64(box.x0)+ox), float32(float64(box.y0)+oy)
				box.x1, box.y1 = float32(float64(box.x1)+ox), float32(float64(box.y1)+oy)
			}
			out = append(out, box)
		}
	}
	return out, true
}

// exactMove reports whether moving part r by whole logical pixels gives, bit for bit, what
// drawing it there gives: every position it moves is a multiple of 1/256 (then the sums that
// put it there are exact either way). Layout that leaves positions on decimals (238.9) is
// drawn again instead.
func exactMove(prev *Recording, r reuseRange) bool {
	exact := func(v float64) bool { v *= 256; return v == math.Trunc(v) && math.Abs(v) < 1<<50 }
	for i := r.from; i < r.to; i++ {
		e := &prev.Entries[i]
		if box := e.r; !exact(box.X) || !exact(box.Y) {
			return false
		}
		if e.Op == OpFills {
			for _, x := range prev.rects[e.pts[0]:e.pts[1]] {
				if !exact(x.X) || !exact(x.Y) {
					return false
				}
			}
			continue
		}
		for _, p := range prev.points[e.pts[0]:e.pts[1]] {
			if !exact(p[0]) || !exact(p[1]) {
				return false
			}
		}
		if c, ok := e.x.(fluidui.Composition); ok && (!exact(c.FadeBounds.X) || !exact(c.FadeBounds.Y)) {
			return false
		}
	}
	return true
}
