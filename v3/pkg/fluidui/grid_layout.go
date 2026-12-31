package fluidui

import (
	"math"
	"sort"
)

func gridTracks(explicit []GridTrack, implicit GridTrack, count int) []GridTrack {
	tracks := make([]GridTrack, count)
	for i := range tracks {
		tracks[i] = implicit
		if i < len(explicit) {
			tracks[i] = explicit[i]
		}
	}
	return tracks
}

type gridContribution struct {
	start, span int
	size        float64
}

func gridTrackSizes(tracks []GridTrack, contributions []gridContribution, available, gap float64, stretch bool) []float64 {
	sizes := make([]float64, len(tracks))
	for i, t := range tracks {
		sizes[i] = t.Min
		if t.Kind == GridFixed {
			sizes[i] = max(t.Min, t.Value)
		}
	}
	gridContentContributions(tracks, sizes, contributions, available, gap)
	if !finite(available) {
		gridIntrinsicFractions(tracks, sizes)
		return sizes
	}
	gridResolveFractions(tracks, sizes, available, gap)
	if stretch {
		gridStretchContent(tracks, sizes, available, gap)
	}
	return sizes
}

func gridContentContributions(tracks []GridTrack, sizes []float64, contributions []gridContribution, available, gap float64) {
	// Single-cell constraints precede spans, independent of declaration order.
	sort.SliceStable(contributions, func(i, j int) bool { return contributions[i].span < contributions[j].span })
	for _, c := range contributions {
		end := min(len(tracks), c.start+c.span)
		// Fractional tracks share the definite available space, with an explicit
		// minimum (zero by default), so long text wraps rather than widening a
		// responsive form. Content contributions size them only on an indefinite axis.
		fractional := false
		for i := c.start; i < end; i++ {
			fractional = fractional || tracks[i].Kind == GridFraction
		}
		if finite(available) && fractional {
			continue
		}
		missing := c.size - gridExtent(sizes, c.start, end-c.start, gap)
		eligible := 0
		for i := c.start; i < end; i++ {
			if tracks[i].Kind != GridFixed {
				eligible++
			}
		}
		if missing > 0 && eligible > 0 {
			for i := c.start; i < end; i++ {
				if tracks[i].Kind != GridFixed {
					sizes[i] += missing / float64(eligible)
				}
			}
		}
	}
}

func gridIntrinsicFractions(tracks []GridTrack, sizes []float64) {
	unit := 0.
	for i, t := range tracks {
		if t.Kind == GridFraction && t.Value > 0 {
			unit = max(unit, sizes[i]/t.Value)
		}
	}
	for i, t := range tracks {
		if t.Kind == GridFraction {
			sizes[i] = max(sizes[i], unit*t.Value)
		}
	}
}

func gridResolveFractions(tracks []GridTrack, sizes []float64, available, gap float64) {
	free := available - float64(max(0, len(tracks)-1))*gap
	active := make([]bool, len(tracks))
	weight := 0.
	for i, t := range tracks {
		if t.Kind == GridFraction && t.Value > 0 {
			active[i] = true
			weight += t.Value
		} else {
			free -= sizes[i]
		}
	}
	for weight > 0 {
		unit := max(0, free) / max(1, weight)
		froze := false
		for i, t := range tracks {
			if active[i] && sizes[i] > unit*t.Value {
				active[i] = false
				free -= sizes[i]
				weight -= t.Value
				froze = true
			}
		}
		if !froze {
			for i, t := range tracks {
				if active[i] {
					sizes[i] = unit * t.Value
				}
			}
			break
		}
	}
}

func gridStretchContent(tracks []GridTrack, sizes []float64, available, gap float64) {
	free := available - gridExtent(sizes, 0, len(sizes), gap)
	count := 0
	for _, t := range tracks {
		if t.Kind == GridContent {
			count++
		}
	}
	if free > 0 && count > 0 {
		for i, t := range tracks {
			if t.Kind == GridContent {
				sizes[i] += free / float64(count)
			}
		}
	}
}

func gridExtent(sizes []float64, start, span int, gap float64) float64 {
	result := float64(max(0, span-1)) * gap
	for i := start; i < start+span; i++ {
		result += sizes[i]
	}
	return result
}

// Percentages need the cell's final size. They do not contribute a circular
// percentage of the grid itself while its content-sized tracks are measured.
func gridIntrinsicLimit(value float64, size, minimum, maximum Length) float64 {
	if size.Unit == PixelLength {
		value = size.Value
	}
	if minimum.Unit != PixelLength {
		minimum = Length{}
	}
	if maximum.Unit != PixelLength {
		maximum = Length{}
	}
	return dimensionLimit(value, minimum, maximum, 0)
}

func (ui *UI) gridSizes(w *Widget, width, height float64, stretch bool) ([]gridItem, []float64, []float64) {
	items, nc, nr := ui.gridItems(w)
	s := flexStyle(w)
	gx, gy := flexGaps(s, true)
	columns := gridTracks(w.Grid.Columns, w.Grid.AutoColumn, nc)
	rows := gridTracks(w.Grid.Rows, w.Grid.AutoRow, nr)
	cs := make([]gridContribution, 0, len(items))
	for _, it := range items {
		is := flexStyle(it.w)
		x, _ := ui.naturalSize(it.w, math.Inf(1), math.Inf(1))
		x = gridIntrinsicLimit(x, is.Width, is.MinWidth, is.MaxWidth)
		cs = append(cs, gridContribution{it.column, it.columns, x + is.Margin.Left + is.Margin.Right})
	}
	xs := gridTrackSizes(columns, cs, width, gx, stretch && s.Justify == JustifyStart)
	cs = cs[:0]
	for _, it := range items {
		is := flexStyle(it.w)
		cellWidth := gridExtent(xs, it.column, it.columns, gx)
		contentWidth := max(0, cellWidth-is.Margin.Left-is.Margin.Right)
		if v, ok := is.Width.resolve(cellWidth); ok {
			contentWidth = v
		}
		_, y := ui.naturalSize(it.w, contentWidth, math.Inf(1))
		y = gridIntrinsicLimit(y, is.Height, is.MinHeight, is.MaxHeight)
		if is.AspectRatio > 0 && is.Height.Unit == AutoLength {
			y = contentWidth / is.AspectRatio
		}
		cs = append(cs, gridContribution{it.row, it.rows, y + is.Margin.Top + is.Margin.Bottom})
	}
	ys := gridTrackSizes(rows, cs, height, gy, stretch && (s.AlignContent == AlignAuto || s.AlignContent == AlignStretch))
	baselineConstraints := ui.gridBaselineContributions(w, items, xs, ys, gx)
	if len(baselineConstraints) > 0 {
		cs = append(cs, baselineConstraints...)
		ys = gridTrackSizes(rows, cs, height, gy, stretch && (s.AlignContent == AlignAuto || s.AlignContent == AlignStretch))
	}
	return items, xs, ys
}

func (ui *UI) gridBaselineContributions(w *Widget, items []gridItem, xs, ys []float64, gap float64) []gridContribution {
	s := flexStyle(w)
	ascent, descent := make([]float64, len(ys)), make([]float64, len(ys))
	for _, it := range items {
		is := flexStyle(it.w)
		if it.rows != 1 || alignment(is, s) != AlignBaseline || is.AutoMargin&(AutoTop|AutoBottom) != 0 {
			continue
		}
		before := it.w.Bounds
		ui.placeGridItem(it, Rect{W: gridExtent(xs, it.column, it.columns, gap), H: ys[it.row]}, s, w.Grid, false)
		b := ui.widgetBaseline(it.w, it.w.Bounds.W, it.w.Bounds.H)
		ascent[it.row] = max(ascent[it.row], is.Margin.Top+b)
		descent[it.row] = max(descent[it.row], it.w.Bounds.H-b+is.Margin.Bottom)
		it.w.Bounds = before
	}
	var constraints []gridContribution
	for row, a := range ascent {
		if a > 0 {
			constraints = append(constraints, gridContribution{row, 1, a + descent[row]})
		}
	}
	return constraints
}

func (ui *UI) intrinsicGrid(w *Widget, width, height float64) (float64, float64) {
	s := flexStyle(w)
	p := flexPadding(w, s.Padding)
	gx, gy := flexGaps(s, true)
	// Auto height follows its rows. A parent's stretch is applied in layout.
	rowSpace := math.Inf(1)
	if h, ok := s.Height.resolve(height); ok {
		rowSpace = max(0, h-p.Top-p.Bottom)
	}
	_, xs, ys := ui.gridSizes(w, max(0, width-p.Left-p.Right), rowSpace, false)
	return gridExtent(xs, 0, len(xs), gx) + p.Left + p.Right, gridExtent(ys, 0, len(ys), gy) + p.Top + p.Bottom
}

func gridPositions(sizes []float64, gap, offset float64) []float64 {
	positions := make([]float64, len(sizes))
	for i, size := range sizes {
		positions[i] = offset
		offset += size + gap
	}
	return positions
}

func gridAxisPosition(area, size, before, after float64, autoBefore, autoAfter bool, align FlexAlign) float64 {
	free := area - size - before - after
	if autoBefore || autoAfter {
		if free > 0 && autoBefore {
			if autoAfter {
				return before + free/2
			}
			return before + free
		}
		return before
	}
	return before + alignOffset(free, align)
}

func (ui *UI) placeGridItem(it gridItem, cell Rect, parent FlexStyle, grid *GridStyle, rtl bool) {
	w := it.w
	s := flexStyle(w)
	m := s.Margin
	if s.AutoMargin&AutoLeft != 0 {
		m.Left = 0
	}
	if s.AutoMargin&AutoRight != 0 {
		m.Right = 0
	}
	if s.AutoMargin&AutoTop != 0 {
		m.Top = 0
	}
	if s.AutoMargin&AutoBottom != 0 {
		m.Bottom = 0
	}
	xAlign := w.GridCell.JustifySelf
	if xAlign == AlignAuto {
		xAlign = grid.JustifyItems
	}
	if xAlign == AlignAuto {
		xAlign = AlignStretch
	}
	yAlign := alignment(s, parent)
	width, height := ui.intrinsic(w, cell.W, cell.H)
	if s.Width.Unit == AutoLength && xAlign == AlignStretch && s.AutoMargin&(AutoLeft|AutoRight) == 0 {
		width = dimensionLimit(cell.W-m.Left-m.Right, s.MinWidth, s.MaxWidth, cell.W)
	}
	if s.Height.Unit == AutoLength && yAlign == AlignStretch && s.AutoMargin&(AutoTop|AutoBottom) == 0 {
		height = dimensionLimit(cell.H-m.Top-m.Bottom, s.MinHeight, s.MaxHeight, cell.H)
	}
	if s.AspectRatio > 0 && s.Height.Unit == AutoLength && yAlign != AlignStretch {
		height = dimensionLimit(width/s.AspectRatio, s.MinHeight, s.MaxHeight, cell.H)
	}
	if rtl {
		if xAlign == AlignStart {
			xAlign = AlignEnd
		} else if xAlign == AlignEnd {
			xAlign = AlignStart
		}
	}
	x := gridAxisPosition(cell.W, width, m.Left, m.Right, s.AutoMargin&AutoLeft != 0, s.AutoMargin&AutoRight != 0, xAlign)
	y := gridAxisPosition(cell.H, height, m.Top, m.Bottom, s.AutoMargin&AutoTop != 0, s.AutoMargin&AutoBottom != 0, yAlign)
	w.Bounds = Rect{cell.X + x, cell.Y + y, width, height}
}

func (ui *UI) layoutGrid(w *Widget) {
	s := flexStyle(w)
	p := flexPadding(w, s.Padding)
	gx, gy := flexGaps(s, true)
	width, height := max(0, w.Bounds.W-p.Left-p.Right), max(0, w.Bounds.H-p.Top-p.Bottom)
	items, xs, ys := ui.gridSizes(w, width, height, true)
	x, extra := distributedSpace(width-gridExtent(xs, 0, len(xs), gx), len(xs), s.Justify)
	xp := gridPositions(xs, gx+extra, p.Left+x)
	yAlign := s.AlignContent
	yOffset, yExtra := alignOffset(height-gridExtent(ys, 0, len(ys), gy), yAlign), 0.
	if yAlign >= AlignSpaceBetween && yAlign <= AlignSpaceEvenly {
		yOffset, yExtra = distributedSpace(height-gridExtent(ys, 0, len(ys), gy), len(ys), SpaceBetween+FlexJustify(yAlign-AlignSpaceBetween))
	}
	yp := gridPositions(ys, gy+yExtra, p.Top+yOffset)
	rtl := ui.widgetDirection(w) == RightToLeft
	for _, it := range items {
		cell := Rect{xp[it.column], yp[it.row], gridExtent(xs, it.column, it.columns, gx+extra), gridExtent(ys, it.row, it.rows, gy+yExtra)}
		if rtl {
			cell.X = p.Left + width - (cell.X - p.Left) - cell.W
		}
		ui.placeGridItem(it, cell, s, w.Grid, rtl)
	}
	ui.alignGridBaselines(items, yp, s)
	for _, child := range ui.paintChildren(w.ID) {
		if ui.skipLayout(child) {
			continue
		}
		if flexStyle(child).Position == Absolute || isOverlay(child) {
			ui.placeAbsolute(child, w)
		}
		if isFlexContainer(child) {
			ui.layoutFlex(child)
		} else {
			ui.layoutRoot(child, Rect{}, false)
		}
	}
}

func (ui *UI) alignGridBaselines(items []gridItem, rows []float64, style FlexStyle) {
	baselines := make([]float64, len(rows))
	values := make([]float64, len(items))
	for i, it := range items {
		s := flexStyle(it.w)
		if alignment(s, style) != AlignBaseline || s.AutoMargin&(AutoTop|AutoBottom) != 0 {
			continue
		}
		values[i] = ui.widgetBaseline(it.w, it.w.Bounds.W, it.w.Bounds.H)
		baselines[it.row] = max(baselines[it.row], values[i]+s.Margin.Top)
	}
	for i, it := range items {
		s := flexStyle(it.w)
		if alignment(s, style) == AlignBaseline && s.AutoMargin&(AutoTop|AutoBottom) == 0 {
			it.w.Bounds.Y = rows[it.row] + baselines[it.row] - values[i]
		}
	}
}
