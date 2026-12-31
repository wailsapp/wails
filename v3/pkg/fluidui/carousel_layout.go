package fluidui

import (
	"fmt"
	"math"
)

// CarouselAlign controls a slide's position at its snap point. At either end,
// non-looping carousels contain the content so there is no empty end gutter.
type CarouselAlign uint8

const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)

// Geometry follows the pinned Embla v8.6.0 slot and contained-snap rules (MIT);
// see assets/embla-LICENSE.txt.
type carouselGeometry struct {
	slides                               []*Widget
	starts, measuredStarts, sizes, snaps []float64
	gap, view, length                    float64
	loop, rtl                            bool
	wrap                                 []carouselWrap
	trimStart                            int
}

type carouselWrap struct {
	index int
	end   bool
	bound float64
}

func (ui *UI) carouselRTL(w *Widget) bool {
	return !w.Carousel.Vertical && ui.widgetDirection(w) == RightToLeft
}

func carouselExtent(w *Widget) float64 {
	if w.Carousel.Vertical {
		return w.Bounds.H
	}
	return w.Bounds.W
}

// The slot includes its trailing gap. Read style inputs, never slide.Bounds,
// because layout and dragging write those bounds on every frame.
func carouselSlotSize(w, slide *Widget) float64 {
	gap := carouselGap(w)
	view := max(0, carouselExtent(w)) + gap
	style := flexStyle(slide)
	size, explicit := style.Basis.resolve(view)
	if !explicit {
		size = view
	}
	_, _, minimum, maximum, _, _ := styleDimensions(&style, !w.Carousel.Vertical)
	return max(gap, dimensionLimit(size, minimum, maximum, view))
}

func (ui *UI) carouselGeometry(w *Widget) carouselGeometry {
	g := carouselGeometry{slides: ui.carouselSlides(w), gap: carouselGap(w), rtl: ui.carouselRTL(w)}
	// shadcn's negative track margin cancels each item's leading gutter. Basis
	// describes the entire slot, including that gutter, rather than its content.
	g.view = max(0, carouselExtent(w)) + g.gap
	position := 0.
	for _, slide := range g.slides {
		size := carouselSlotSize(w, slide)
		g.starts = append(g.starts, position)
		g.sizes = append(g.sizes, size)
		// Embla measures offsetLeft/offsetWidth (integer CSS pixels), even when
		// the painted flex item retains fractional geometry.
		alignment := (math.Round(g.view) - math.Round(size)) / 2
		switch w.Carousel.Align {
		case CarouselStart:
			alignment = 0
		case CarouselEnd:
			alignment *= 2
		}
		start := math.Round(position)
		if g.rtl {
			// Embla measures the right edge as offsetLeft + offsetWidth,
			// rounding each term separately from fractional painted bounds.
			start = math.Abs(math.Round(g.view) - (math.Floor(g.view-position-size+.5) + math.Round(size)))
		}

		g.measuredStarts = append(g.measuredStarts, start)
		g.snaps = append(g.snaps, -start+alignment)
		g.length = start + math.Round(size)
		position += size
	}
	if len(g.slides) == 0 {
		return g
	}
	if w.Carousel.Loop && len(g.slides) > 1 {
		g.prepareLoop()
	}
	if !g.loop {
		g.containSnaps()
	}
	return g
}

func (g *carouselGeometry) containSnaps() {
	view := math.Round(g.view)
	if g.length <= view+2 {
		g.snaps = []float64{0}
		return
	}
	end := view - g.length
	for i, snap := range g.snaps {
		snap = clamp(snap, end, 0)
		switch {
		case i == 0:
			snap = 0
		case i == len(g.snaps)-1 || math.Abs(snap-end) <= 1:
			snap = end
		case math.Abs(snap) <= 1:
			snap = 0
		}
		g.snaps[i] = snap
	}
	first, last := 0, len(g.snaps)-1
	for first < last && g.snaps[first+1] == g.snaps[0] {
		first++
	}
	for last > first && g.snaps[last-1] == g.snaps[len(g.snaps)-1] {
		last--
	}
	g.snaps = g.snaps[first : last+1]
	g.trimStart = first
}

func (g *carouselGeometry) prepareLoop() {
	spans := make([]float64, len(g.sizes))
	var occupied float64
	for i, size := range g.sizes {
		span := math.Round(size)
		switch {
		case i == 0:
			span += g.measuredStarts[0]
		case i+1 < len(g.sizes):
			span = g.measuredStarts[i+1] - g.measuredStarts[i]
		}
		spans[i] = span
		occupied += span
	}
	// Rounded edge gaps are part of loop coverage. Their sum can differ from
	// the track's end-to-end length, when slot extents are fractional.
	g.loop = g.addWraps(false, spans, occupied) && g.addWraps(true, spans, occupied)
	if !g.loop {
		g.wrap = nil
	}
}

func (g *carouselGeometry) addWraps(end bool, spans []float64, occupied float64) bool {
	view := math.Round(g.view)
	remaining := g.snaps[0]
	if end {
		remaining = view - g.snaps[0] - 1
	}
	for step := 0; step < len(g.slides) && remaining > 0; step++ {
		i := len(g.slides) - 1 - step
		if end {
			i = step
		}
		span := spans[i]
		// A physical slide cannot occupy both ends simultaneously. Fall back
		// to contained scrolling if wrapping would expose a hole.
		if occupied-span < view-.1 {
			return false
		}
		bound := -g.measuredStarts[i] - math.Round(g.sizes[i]) + .5 + g.length
		if end {
			bound = -g.measuredStarts[i] + view - .5 - g.length
		}
		g.wrap = append(g.wrap, carouselWrap{i, end, bound})
		remaining -= span
	}
	return true
}

func (g carouselGeometry) offset(index int, drag float64) float64 {
	if len(g.snaps) == 0 {
		return 0
	}
	index = carouselIndex(index, len(g.snaps), g.loop)
	offset := g.snaps[index] + drag
	if g.loop {
		start := g.snaps[0]
		if offset > start {
			offset -= math.Ceil((offset-start)/g.length) * g.length
		}
		if offset < start-g.length {
			offset += math.Ceil((start-g.length-offset)/g.length) * g.length
		}
	}
	return offset
}

func (g carouselGeometry) positions(offset float64) []float64 {
	positions := make([]float64, len(g.starts))
	for i, start := range g.starts {
		positions[i] = start + offset
	}
	for _, wrap := range g.wrap {
		if wrap.end && offset <= wrap.bound {
			positions[wrap.index] += g.length
		} else if !wrap.end && offset > wrap.bound {
			positions[wrap.index] -= g.length
		}
	}
	return positions
}

// A long swipe can cross several narrow slots. Existing release thresholds
// still decide whether a gesture navigates; this only chooses its nearest snap.
func (g carouselGeometry) nearest(index int, drag float64) int {
	position := g.offset(index, drag)
	nearest, distance := index, math.Inf(1)
	for i, snap := range g.snaps {
		d := math.Abs(snap - position)
		if g.loop {
			d = min(d, math.Abs(snap-position+g.length), math.Abs(snap-position-g.length))
		}
		if d < distance {
			nearest, distance = i, d
		}
	}
	return nearest
}

func carouselSlideVisible(carousel, slide *Widget) bool {
	b := slide.Bounds
	return !slide.Hidden && b.W > 0 && b.H > 0 && b.X < carousel.Bounds.W && b.X+b.W > 0 && b.Y < carousel.Bounds.H && b.Y+b.H > 0
}

// CarouselSlidesInView returns the IDs of slides with visible content, in child
// order. A loop may place the last slide before the first on screen. Call Layout
// after changing bounds or slide styles before querying visibility.
func (ui *UI) CarouselSlidesInView(id string) ([]string, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != CarouselKind {
		return nil, fmt.Errorf("%q is not a carousel", id)
	}
	var ids []string
	for _, slide := range ui.carouselSlides(w) {
		if carouselSlideVisible(w, slide) {
			ids = append(ids, slide.ID)
		}
	}
	return ids, nil
}
