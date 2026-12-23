package gpudraw

import (
	"image"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/damage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Scrolling a retained frame.
//
// A scroll area that only scrolled moves the pixels of its content: a retained frame can move
// them instead of drawing them again (a blit), and draw the rows the move exposes. The content
// of a scroll area is a scope of the recording (ScrollContent, OpScroll), and every entry has a
// second hash, local: where its scroll areas' content is, whatever they are scrolled to. Between
// two frames, an entry of the content that did not change has the same local hash, and its box
// moved by the scroll.

var _ fluidui.ScrollContentBackend = (*Backend)(nil)

// ScrollContent draws the content of the scroll area id: its viewport (logical pixels), the
// content scrolled by offset (logical pixels: what draw draws is moved by -offset).
func (b *Backend) ScrollContent(id string, viewport fluidui.Rect, offset [2]float64, draw func()) {
	if b.closed || draw == nil {
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpScroll, s: id, r: viewport, f: [4]float64{offset[0], offset[1]}})
		defer b.recClose()
	}
	draw()
}

// localHash is the hash of e where the content of the scroll areas it is drawn in is (an
// OpScroll's own offset left out).
func (b *Backend) localHash(e *Entry) uint64 {
	var d [2]float64
	if n := len(b.rec.scrolled); n > 0 {
		d = b.rec.scrolled[n-1]
	}
	if e.Op == OpScroll { // (its own offset is in its hash: a scroll area scrolled is another one, but where planScrolls moves it)
		h := b.rec.rec.hash(e, d)
		b.rec.scrolled = append(b.rec.scrolled, [2]float64{d[0] + e.f[0], d[1] + e.f[1]})
		return h
	}
	if d == ([2]float64{}) {
		return e.Hash
	}
	return b.rec.rec.hash(e, d)
}

// scrollMove is a scroll area whose content a frame moves instead of drawing it.
type scrollMove struct {
	prev, cur int             // its OpScroll in the last frame's recording and in this one's
	view      image.Rectangle // the whole pixels of its viewport, which hold its content only
	ring      image.Rectangle // the pixels its viewport touches
	delta     image.Point     // how its content's pixels move
}

// planScrolls finds the scroll areas of the frame that only scrolled since the last one, by
// whole pixels, over what does not change where they move (one colour). It moves their pixels,
// adds to the plan what the moves cannot keep (the rows they expose, what is drawn over the
// viewports, the edges and corners of their clips), and makes the items of their content
// compare as they are where the content is: the diff then finds what changed in it.
func (b *Backend) planScrolls(prev, cur *Recording, prevItems, curItems []damage.Item, plan *damage.Plan, move bool) {
	f := &b.frames
	f.moves = f.moves[:0]
	if !hasScroll(cur) || !hasScroll(prev) {
		return
	}
	last := map[string]int{}
	for i := range prev.Entries {
		if prev.Entries[i].Op == OpScroll {
			last[prev.Entries[i].s] = i
		}
	}
	s := b.scale
	var chain []int // the scopes open, in cur
	for i := range cur.Entries {
		e := &cur.Entries[i]
		switch {
		case e.Op == OpEnd:
			chain = chain[:len(chain)-1]
			continue
		case e.Op != OpScroll:
			if e.Op.Scope() {
				chain = append(chain, i)
			}
			continue
		}
		chain = append(chain, i)
		j, ok := last[e.s]
		if !ok {
			continue
		}
		o := &prev.Entries[j]
		dx, dy := (o.f[0]-e.f[0])*s, (o.f[1]-e.f[1])*s
		delta := image.Pt(int(math.Round(dx)), int(math.Round(dy)))
		if o.r != e.r || delta == (image.Point{}) || math.Abs(dx-float64(delta.X)) > 1e-6 || math.Abs(dy-float64(delta.Y)) > 1e-6 {
			continue
		}
		p := e.r
		ring := image.Rect(int(math.Floor(p.X*s)), int(math.Floor(p.Y*s)), int(math.Ceil((p.X+p.W)*s)), int(math.Ceil((p.Y+p.H)*s)))
		view := image.Rect(int(math.Ceil(p.X*s)), int(math.Ceil(p.Y*s)), int(math.Floor((p.X+p.W)*s)), int(math.Floor((p.Y+p.H)*s))).Intersect(image.Rect(0, 0, b.width, b.height))
		if view.Dx() <= abs(delta.X) || view.Dy() <= abs(delta.Y) {
			continue
		}
		corner, fade, ok := scrollChain(cur, chain[:len(chain)-1], s)
		under, ok1 := b.stillUnder(cur, i, curItems, view)
		underBefore, ok2 := b.stillUnder(prev, j, prevItems, view)
		if !ok || !ok1 || !ok2 {
			continue
		}
		corner = max(corner, under, underBefore)
		f.moves = append(f.moves, scrollMove{prev: j, cur: i, view: view, ring: ring, delta: delta})
		// what the move cannot keep: the rows it exposes, the pixels its viewport only touches,
		// the corners of the clips around it and the edges where they fade
		moved := view.Add(delta).Intersect(view)
		for _, r := range subtract(view, moved) {
			plan.Add(damage.Item{Box: rect(r)})
		}
		for _, r := range subtract(ring, view) {
			plan.Add(damage.Item{Box: rect(r)})
		}
		// (what stays where it is in the viewport is drawn again there, and where the move
		// takes its pixels)
		var still []image.Rectangle
		if corner > 0 {
			for _, c := range [...]image.Point{view.Min, {view.Max.X - corner, view.Min.Y}, {view.Min.X, view.Max.Y - corner}, view.Max.Sub(image.Pt(corner, corner))} {
				still = append(still, image.Rectangle{Min: c, Max: c.Add(image.Pt(corner, corner))})
			}
		}
		if fade > 0 {
			still = append(still, subtract(view, view.Inset(fade))...)
		}
		for _, r := range still {
			plan.Add(damage.Item{Box: rect(r.Intersect(view))})
			plan.Add(damage.Item{Box: rect(r.Add(delta).Intersect(view))})
		}
	}
	for _, m := range f.moves {
		// the content compares where it is; the area's scope where it stays
		ce, pe := &cur.Entries[m.cur], &prev.Entries[m.prev]
		box := rect(m.ring)
		for k := m.cur; k <= int(ce.End); k++ {
			curItems[k].Hash = cur.Entries[k].local
		}
		for k := m.prev; k <= int(pe.End); k++ {
			prevItems[k].Hash = prev.Entries[k].local
			prevItems[k].Box = shift(prevItems[k].Box, m.delta)
			prevItems[k].Changed = damage.Rect{}
		}
		for _, k := range [...]int{m.cur, int(ce.End)} {
			curItems[k].Hash, curItems[k].Box = 0x5c011, box
		}
		for _, k := range [...]int{m.prev, int(pe.End)} {
			prevItems[k].Hash, prevItems[k].Box = 0x5c011, box
		}
		// what is drawn over the viewport stays where it is while what is under it moves (the
		// scopes around it draw nothing of their own)
		v := rect(m.view)
		for k := int(ce.End) + 1; k < len(curItems); k++ {
			if op := cur.Entries[k].Op; op.Scope() || op == OpEnd {
				continue
			}
			if over := intersect(curItems[k].Box, v); !over.Empty() {
				plan.Add(damage.Item{Box: over})
			}
		}
		for k := int(pe.End) + 1; k < len(prevItems); k++ {
			if op := prev.Entries[k].Op; op.Scope() || op == OpEnd {
				continue
			}
			if over := intersect(prevItems[k].Box, v); !over.Empty() {
				plan.Add(damage.Item{Box: over})
				plan.Add(damage.Item{Box: intersect(shift(prevItems[k].Box, m.delta), v)})
			}
		}
	}
	if !move {
		return
	}
	for _, m := range f.moves {
		b.moveRect(m.view.Add(m.delta).Intersect(m.view).Sub(m.delta), m.delta)
	}
}

func hasScroll(rec *Recording) bool {
	for i := range rec.Entries {
		if rec.Entries[i].Op == OpScroll {
			return true
		}
	}
	return false
}

// scrollChain looks at the scopes around a scroll area: the radius of the clips (whose
// corners a move cannot keep), the widest edge fading over it, and whether its content can
// move at all (not in a transformed composition or clip).
func scrollChain(rec *Recording, chain []int, scale float64) (corner, fade int, ok bool) {
	for _, k := range chain {
		e := &rec.Entries[k]
		switch e.Op {
		case OpClip, OpOutside:
			corner = max(corner, int(math.Ceil(e.f[0]*scale))+2)
		case OpClipTransformed:
			return 0, 0, false
		case OpCompose:
			c := e.x.(fluidui.Composition)
			if c.Transform != (fluidui.Transform{}) || c.Matrix != ([6]float64{}) || c.Projection != (fluidui.ProjectiveMatrix{}) {
				return 0, 0, false
			}
			w := max(c.Fade.Top, c.Fade.Right, c.Fade.Bottom, c.Fade.Left)
			fade = max(fade, int(math.Ceil(w*scale))+1)
		}
	}
	return corner, fade, true
}

// stillUnder reports whether what is drawn before the scroll area at index at, where its
// viewport is, is the same wherever in the viewport (one colour over all of it, or nothing):
// moving what is in the viewport then keeps it. Rounded corners are allowed in the corners of
// the viewport: corner is how much of them is to be drawn again.
func (b *Backend) stillUnder(rec *Recording, at int, items []damage.Item, view image.Rectangle) (corner int, ok bool) {
	v := rect(view)
	s := b.scale
	within := func(r fluidui.Rect, inset float64) bool { // (the viewport is within r inset)
		x0, y0, x1, y1 := (r.X+inset)*s, (r.Y+inset)*s, (r.X+r.W-inset)*s, (r.Y+r.H-inset)*s
		return x0 <= float64(view.Min.X) && y0 <= float64(view.Min.Y) && x1 >= float64(view.Max.X) && y1 >= float64(view.Max.Y)
	}
	round := func(radius float64) int { return int(math.Ceil(radius*s)) + 2 }
	for k := 0; k < at; k++ {
		e := &rec.Entries[k]
		if e.Op.Scope() || e.Op == OpEnd || items[k].Box.Overlap(v) == 0 {
			continue
		}
		switch e.Op {
		case OpClear:
			continue
		case OpClearRegion:
			if within(e.r, 0) {
				continue
			}
		case OpFill:
			if within(e.r, 0) {
				corner = max(corner, round(e.f[0]))
				continue
			}
		case OpBorder: // (a ring: what is inside it is drawn by nothing)
			if within(e.r, e.f[1]) {
				corner = max(corner, round(e.f[0]+e.f[1]))
				continue
			}
		case OpSurface:
			st := e.x.(fluidui.SurfaceStyle)
			plain := st.Fill.Gradient == nil && st.Fill.Image == nil && st.Border.Gradient == nil
			for _, sh := range st.Shadows {
				plain = plain && !sh.Inset && st.Fill.Color.A == 255
			}
			if plain && within(e.r, st.BorderWidth) {
				corner = max(corner, round(max(st.Radius, st.BorderWidth)))
				continue
			}
		}
		return 0, false
	}
	return corner, true
}

// moveRect moves the pixels of src of the target by delta.
func (b *Backend) moveRect(src image.Rectangle, delta image.Point) {
	if src.Empty() {
		return
	}
	b.Flush()
	f := &b.frames
	if f.scratch == nil || f.scratch.Bounds().Dx() < src.Dx() || f.scratch.Bounds().Dy() < src.Dy() {
		if f.scratch != nil {
			f.scratch.Dispose()
		}
		f.scratch = gpu.NewImage(src.Dx(), src.Dy())
	}
	part := f.scratch.SubImage(image.Rect(0, 0, src.Dx(), src.Dy())).(*gpu.Image)
	// (a part of an image drawn is drawn from its corner)
	part.DrawImage(b.target.SubImage(src).(*gpu.Image), &gpu.DrawImageOptions{Blend: gpu.BlendCopy})
	op := &gpu.DrawImageOptions{Blend: gpu.BlendCopy}
	op.GeoM.Translate(float64(src.Min.X+delta.X), float64(src.Min.Y+delta.Y))
	b.target.DrawImage(part, op)
	b.modify()
	b.shared.stats.DrawCalls += 2
}

// subtract is the parts of r outside of q (q within r), as up to four rectangles.
func subtract(r, q image.Rectangle) []image.Rectangle {
	q = q.Intersect(r)
	if q.Empty() {
		return []image.Rectangle{r}
	}
	var out []image.Rectangle
	for _, p := range [...]image.Rectangle{
		{r.Min, image.Pt(r.Max.X, q.Min.Y)}, {image.Pt(r.Min.X, q.Max.Y), r.Max},
		{image.Pt(r.Min.X, q.Min.Y), image.Pt(q.Min.X, q.Max.Y)}, {image.Pt(q.Max.X, q.Min.Y), image.Pt(r.Max.X, q.Max.Y)},
	} {
		if !p.Empty() {
			out = append(out, p)
		}
	}
	return out
}

func rect(r image.Rectangle) damage.Rect {
	return damage.Rect{X0: r.Min.X, Y0: r.Min.Y, X1: r.Max.X, Y1: r.Max.Y}
}

func shift(r damage.Rect, d image.Point) damage.Rect {
	if r.Empty() {
		return r
	}
	return damage.Rect{X0: r.X0 + d.X, Y0: r.Y0 + d.Y, X1: r.X1 + d.X, Y1: r.Y1 + d.Y}
}

func intersect(r, q damage.Rect) damage.Rect {
	o := damage.Rect{X0: max(r.X0, q.X0), Y0: max(r.Y0, q.Y0), X1: min(r.X1, q.X1), Y1: min(r.Y1, q.Y1)}
	if o.Empty() {
		return damage.Rect{}
	}
	return o
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
