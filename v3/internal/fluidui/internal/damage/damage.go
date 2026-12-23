// Package damage works out what of a retained picture to paint again: given a summary of
// what the last frame drew (a hash and an ink rectangle per draw, in drawing order) and one of
// what the next frame draws, the rectangles whose pixels can differ.
//
// It is the planner of asmr's PaintDamage (asmr/damage.go: diffLists, regions), over plain
// items instead of a document's display list, which fluidui cannot depend on. A pixel is a
// function of the draws that cover it, in order: repainting a rectangle with every draw that
// reaches it, on a cleared rectangle, gives the pixels a whole frame would.
package damage

import "slices"

// Rect is a rectangle of the picture in pixels: [X0, X1) x [Y0, Y1).
type Rect struct{ X0, Y0, X1, Y1 int }

func (r Rect) Empty() bool { return r.X1 <= r.X0 || r.Y1 <= r.Y0 }
func (r Rect) Area() int {
	if r.Empty() {
		return 0
	}
	return (r.X1 - r.X0) * (r.Y1 - r.Y0)
}

func (r Rect) join(q Rect) Rect {
	return Rect{min(r.X0, q.X0), min(r.Y0, q.Y0), max(r.X1, q.X1), max(r.Y1, q.Y1)}
}

// Overlap is the area r and q share.
func (r Rect) Overlap(q Rect) int {
	w, h := min(r.X1, q.X1)-max(r.X0, q.X0), min(r.Y1, q.Y1)-max(r.Y0, q.Y0)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

func (r Rect) has(q Rect) bool { return r.X0 <= q.X0 && r.Y0 <= q.Y0 && r.X1 >= q.X1 && r.Y1 >= q.Y1 }

// waste is the area that joining r and q would paint that neither covers.
func (r Rect) waste(q Rect) int { return r.join(q).Area() - (r.Area() + q.Area() - r.Overlap(q)) }

// Item flags.
const (
	// Whole: the extent of the draw is not known; anywhere in the picture.
	Whole uint8 = 1 << iota
	// Reads: the draw reads the picture in its box (a blur of what is behind it), so a
	// repaint that reaches into the box repaints all of it.
	Reads
	// Volatile: the draw can change without its hash changing; it is damage in every frame.
	Volatile
	// Partial: the draw can change without its hash changing, and Changed says where it did
	// (a texture another renderer draws, which knows its own damage): Changed is damage in the
	// frame, and nothing else of it is.
	Partial
)

// Item is what one draw of a frame was: what it draws, and where.
type Item struct {
	Hash    uint64
	Box     Rect
	Flags   uint8
	Changed Rect // with Partial: what changed of it since the frame before
}

// Plan collects the damage of a frame.
type Plan struct {
	W, H  int // the picture
	Rects []Rect
	// filters are the boxes of the items that read the picture
	filters []Rect
	whole   bool
	// Why says what made the plan a whole repaint.
	Why string
}

// Reset starts a plan for a picture of w x h.
func (p *Plan) Reset(w, h int) {
	p.W, p.H, p.Rects, p.filters, p.whole, p.Why = w, h, p.Rects[:0], p.filters[:0], false, ""
}

// All makes the plan a repaint of everything.
func (p *Plan) All(why string) {
	if !p.whole {
		p.whole, p.Why = true, why
	}
}

// Whole reports whether the plan is to repaint everything.
func (p *Plan) Whole() bool { return p.whole }

// Add adds the box of an item to the damage.
func (p *Plan) Add(it Item) {
	if p.whole {
		return
	}
	if it.Flags&Whole != 0 {
		p.All("a draw of unknown extent changed")
		return
	}
	r := Rect{max(it.Box.X0, 0), max(it.Box.Y0, 0), min(it.Box.X1, p.W), min(it.Box.Y1, p.H)}
	if !r.Empty() {
		p.Rects = append(p.Rects, r)
	}
}

// Diff adds to the plan the boxes of the items that were added, removed or changed between
// the old frame and the new one, in both, and of the new frame's volatile items; the boxes of
// the new frame's items that read the picture are kept for Regions. It reports whether
// anything differs.
func (p *Plan) Diff(old, now []Item) bool {
	differ := false
	for _, it := range now {
		if it.Flags&Reads != 0 && it.Flags&Whole == 0 {
			p.filters = append(p.filters, it.Box)
		}
		if it.Flags&Volatile != 0 && !it.Box.Empty() {
			p.Add(it)
			differ = true
		}
		if it.Flags&Partial != 0 && !it.Changed.Empty() {
			p.Add(Item{Box: it.Changed})
			differ = true
		}
	}
	pre := 0
	for pre < len(old) && pre < len(now) && old[pre].Hash == now[pre].Hash && old[pre].Box == now[pre].Box {
		pre++
	}
	if pre == len(old) && pre == len(now) {
		return differ
	}
	so, sn := len(old), len(now)
	for so > pre && sn > pre && old[so-1].Hash == now[sn-1].Hash && old[so-1].Box == now[sn-1].Box {
		so--
		sn--
	}
	same := func(i, j int) bool { return old[i].Hash == now[j].Hash && old[i].Box == now[j].Box }
	i, j := pre, pre
	const window = 48
	for (i < so || j < sn) && !p.whole {
		if i < so && j < sn && same(i, j) {
			i++
			j++
			continue
		}
		// resynchronise: an old item deleted, or a new one inserted
		found := false
		for k := 1; k <= window && !found; k++ {
			if i+k < so && j < sn && same(i+k, j) {
				for ; k > 0; k-- {
					p.Add(old[i])
					i++
				}
				found = true
			} else if j+k < sn && i < so && same(i, j+k) {
				for ; k > 0; k-- {
					p.Add(now[j])
					j++
				}
				found = true
			}
		}
		if found {
			continue
		}
		// changed in place, or nothing in sight matches
		if i < so {
			p.Add(old[i])
			i++
		}
		if j < sn {
			p.Add(now[j])
			j++
		}
	}
	return true
}

// MaxRegions bounds the passes over a frame's draws that a repaint makes.
const MaxRegions = 12

// Regions turns the damage into the rectangles to repaint: rectangles are joined when the join
// wastes little, at most MaxRegions remain, and a region that reaches into the box of an item
// that reads the picture holds all of it. It reports false when everything is to be
// repainted: the plan says so, or the regions would cover much of the picture.
func (p *Plan) Regions() ([]Rect, bool) {
	if p.whole {
		return nil, false
	}
	out := p.Rects
	slices.SortFunc(out, func(a, b Rect) int {
		if a.Y0 != b.Y0 {
			return a.Y0 - b.Y0
		}
		return a.X0 - b.X0
	})
	// a first pass, linear: join each rectangle with a neighbour in the order of the rows when
	// that wastes little (the many boxes of a block of text)
	const window = 24
	near := func(a, b Rect) bool {
		w := a.waste(b)
		return w <= 1024 || w*4 <= a.Area()+b.Area()-a.Overlap(b)
	}
	merged := out[:0]
	for _, r := range out {
		joined := false
		for k := len(merged) - 1; k >= 0 && k >= len(merged)-window; k-- {
			if merged[k].has(r) || near(merged[k], r) {
				merged[k] = merged[k].join(r)
				joined = true
				break
			}
		}
		if !joined {
			merged = append(merged, r)
		}
	}
	out = merged
	// then the best pairs, until none is worth it and not more than MaxRegions remain
	for {
		best, bi, bj := -1, 0, 0
		for i := range out {
			for j := i + 1; j < len(out); j++ {
				w := out[i].waste(out[j])
				if out[i].has(out[j]) || out[j].has(out[i]) {
					w = 0
				}
				if best < 0 || w < best {
					best, bi, bj = w, i, j
				}
			}
		}
		if best < 0 || best > 1024 && len(out) <= MaxRegions && best*4 > out[bi].Area()+out[bj].Area()-out[bi].Overlap(out[bj]) {
			break
		}
		out[bi] = out[bi].join(out[bj])
		out = slices.Delete(out, bj, bj+1)
	}
	// a region that reaches into the box of an item that reads the picture holds all of it
	// (the repaint clips the item to the region, which would make it see an edge where there
	// is none), which may bring in another one, and so on
	for len(p.filters) > 0 && len(out) > 0 {
		changed := false
		for _, f := range p.filters {
			for k := range out {
				if r := &out[k]; r.Overlap(f) > 0 && !r.has(f) {
					*r = r.join(f)
					changed = true
				}
			}
		}
		if !changed {
			break
		}
		for i := 0; i < len(out); i++ { // (the joins may have made some overlap or contain others)
			for j := i + 1; j < len(out); j++ {
				if out[i].has(out[j]) || out[j].has(out[i]) || out[i].Overlap(out[j]) > 0 && out[i].waste(out[j]) <= 1024 {
					out[i] = out[i].join(out[j])
					out = slices.Delete(out, j, j+1)
					j = i
				}
			}
		}
	}
	for k := range out { // (the joins of filter boxes may reach out of the picture)
		r := &out[k]
		r.X0, r.Y0, r.X1, r.Y1 = max(r.X0, 0), max(r.Y0, 0), min(r.X1, p.W), min(r.Y1, p.H)
	}
	// each region is a pass over the draws, and a pass costs the draws that touch it more than
	// the pixels it covers: when the regions hold much of the picture, one pass over all of it
	// is cheaper. One region is never dearer than all of the picture, until it is nearly all.
	area := 0
	for _, r := range out {
		area += r.Area()
	}
	if len(out) > 1 && area*20 > p.W*p.H*9 || area*10 > p.W*p.H*9 {
		p.All("the damage covers much of the picture")
		return nil, false
	}
	p.Rects = out
	return out, true
}
