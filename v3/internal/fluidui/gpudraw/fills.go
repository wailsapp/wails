package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Runs of fills.
//
// A checkerboard, a chart's bars, a swatch grid: some paints draw hundreds of fills of one
// colour one after another. Each would be an entry of its own, and recording an entry costs
// about what drawing a fill does. Consecutive fills of one colour and radius, with nothing
// drawn between them, are one entry (OpFills): their rectangles kept in Recording.rects, their
// hash the run's, their ink the union of theirs. A run is drawn again whole where any of it is.

const maxFillRun = 256

// fillRun is the entry a fill of radius and colour c joins, if any: the last entry of the
// recording, a fill or a run of the same colour and radius, recorded since the last part
// began or ended (a run does not cross parts: see reuse.go).
func (b *Backend) fillRun(radius float64, c color.Color) *Entry {
	rec := b.rec.rec
	n := int32(len(rec.Entries))
	if b.rec.run == n && n > 0 { // (the run is the last entry: the usual case, from what the recorder keeps)
		if k, ok := c.(color.NRGBA); ok && k == b.rec.runC && radius == b.rec.runR {
			if e := &rec.Entries[n-1]; e.pts[1]-e.pts[0] < maxFillRun && e.pts[1] == int32(len(rec.rects)) {
				return e
			}
		}
		return nil
	}
	if n == 0 || n-1 < b.rec.fence {
		return nil
	}
	e := &rec.Entries[n-1]
	if e.Op != OpFill || e.f[0] != radius || e.Flags != 0 || !sameColor(e.c, c) {
		return nil
	}
	// the fill becomes a run of one
	start := int32(len(rec.rects))
	rec.rects = append(rec.rects, e.r)
	e.Op, e.pts, e.r = OpFills, [2]int32{start, start + 1}, fluidui.Rect{}
	e.Hash = hrect(fillsHash(e), rec.rects[start])
	e.local = hrect(fillsHash(e), moved(rec.rects[start], b.scrollTotal()))
	b.rec.run, b.rec.runC, b.rec.runR = n, c.(color.NRGBA), radius
	return e
}

// fillOnto draws the fill and adds it to run e. Its ink is what rounded's quad covers (the
// rectangle and a pixel), within the clips, worked out rather than measured: a run is long.
func (b *Backend) fillOnto(e *Entry, r fluidui.Rect, radius float64, c color.Color) {
	rec := b.rec.rec
	rec.rects = append(rec.rects, r)
	e.pts[1]++
	e.Hash = hrect(e.Hash, r)
	if len(b.rec.scrolled) == 0 {
		e.local = e.Hash
	} else {
		e.local = hrect(e.local, moved(r, b.scrollTotal()))
	}
	b.rec.depth++
	b.inkMuted = true // (its ink is worked out below)
	p, drawn := b.rounded(r, radius, 0, c)
	b.inkMuted = false
	b.rec.depth--
	if !drawn {
		return
	}
	x0, y0, x1, y1 := p.X-1, p.Y-1, p.X+p.W+1, p.Y+p.H+1
	grow(&e.Raw, x0, y0, x1, y1)
	if n := len(b.inkStack); n > 0 { // (what measures around the run sees the fill, as quad would tell it)
		b.inkStack[n-1].addRaw(x0, y0, x1, y1)
	}
	x0, y0, x1, y1 = hi(x0, 0), hi(y0, 0), lo(x1, float64(b.width)), lo(y1, float64(b.height))
	for i := range b.clips {
		if k := &b.clips[i]; !k.outside && k.inverse == ([6]float64{}) {
			x0, y0, x1, y1 = hi(x0, k.box.X), hi(y0, k.box.Y), lo(x1, k.box.X+k.box.W), lo(y1, k.box.Y+k.box.H)
		}
	}
	if x1 > x0 && y1 > y0 {
		grow(&e.Ink, x0, y0, x1, y1)
		if n := len(b.inkStack); n > 0 {
			b.inkStack[n-1].add(x0, y0, x1, y1)
		}
	}
}

// fillsHash is the hash of a run before its rectangles.
func fillsHash(e *Entry) uint64 { return hcolor(hfloat(hmix(uint64(OpFills), 0), e.f[0]), e.c) }

func sameColor(a, b color.Color) bool {
	x, ok1 := a.(color.NRGBA)
	y, ok2 := b.(color.NRGBA)
	if ok1 && ok2 {
		return x == y
	}
	return false
}

// grow adds the rectangle to box (whole pixels: x0 y0 x1 y1), which is empty when x1 <= x0. A
// side is rounded only when it moves the box's: a value beyond a whole side rounds beyond it.
func grow(box *[4]float32, x0, y0, x1, y1 float64) {
	a, b, c, d := float32(x0), float32(y0), float32(x1), float32(y1)
	if box[2] <= box[0] {
		*box = [4]float32{floor32(a), floor32(b), ceil32(c), ceil32(d)}
		return
	}
	if a < box[0] {
		box[0] = floor32(a)
	}
	if b < box[1] {
		box[1] = floor32(b)
	}
	if c > box[2] {
		box[2] = ceil32(c)
	}
	if d > box[3] {
		box[3] = ceil32(d)
	}
}
