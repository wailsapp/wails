package fluidui

func distributedSpace(free float64, count int, mode FlexJustify) (float64, float64) {
	switch mode {
	case JustifyEnd:
		return free, 0
	case JustifyCenter:
		return free / 2, 0
	case SpaceBetween:
		if count > 1 && free > 0 {
			return 0, free / float64(count-1)
		}
	case SpaceAround:
		if count > 0 && free >= 0 {
			return free / float64(count*2), free / float64(count)
		}
		return free / 2, 0
	case SpaceEvenly:
		if free >= 0 {
			return free / float64(count+1), free / float64(count+1)
		}
		return free / 2, 0
	}
	return 0, 0
}
func alignment(s FlexStyle, parent FlexStyle) FlexAlign {
	align := s.AlignSelf
	if align == AlignAuto {
		align = parent.AlignItems
	}
	if align == AlignAuto {
		align = AlignStretch
	}
	return align
}
func alignOffset(free float64, align FlexAlign) float64 {
	if align == AlignEnd {
		return free
	}
	if align == AlignCenter {
		return free / 2
	}
	return 0
}

func alignLines(lines []*flexLine, available, gap float64, align FlexAlign) (float64, float64) {
	total := float64(max(0, len(lines)-1)) * gap
	for _, line := range lines {
		total += line.cross
	}
	free := available - total
	switch align {
	case AlignAuto, AlignStretch:
		if free > 0 && len(lines) > 0 {
			for _, line := range lines {
				line.cross += free / float64(len(lines))
			}
		}
		return 0, gap
	case AlignEnd:
		return free, gap
	case AlignCenter:
		return free / 2, gap
	case AlignSpaceBetween:
		offset, extra := distributedSpace(free, len(lines), SpaceBetween)
		return offset, gap + extra
	case AlignSpaceAround:
		offset, extra := distributedSpace(free, len(lines), SpaceAround)
		return offset, gap + extra
	case AlignSpaceEvenly:
		offset, extra := distributedSpace(free, len(lines), SpaceEvenly)
		return offset, gap + extra
	}
	return 0, gap
}

func (ui *UI) layoutFlex(w *Widget) {
	if w.Grid != nil {
		ui.layoutGrid(w)
		return
	}
	s := flexStyle(w)
	s.Padding = flexPadding(w, s.Padding)
	row := horizontal(s.Direction)
	inner := Rect{s.Padding.Left, s.Padding.Top, max(0, w.Bounds.W-s.Padding.Left-s.Padding.Right), max(0, w.Bounds.H-s.Padding.Top-s.Padding.Bottom)}
	main, cross := axisSize(inner.W, inner.H, row)
	gap, crossGap := flexGaps(s, row)
	lines := makeLines(ui.flexItems(w, main, cross), main, gap, s.Wrap != NoWrap)
	for _, line := range lines {
		resolveFlexible(line, main, gap)
		ui.measureCross(line, s, main, cross)
		if s.Wrap == NoWrap {
			line.cross = cross
		}
	}
	cursor, lineGap := alignLines(lines, cross, crossGap, s.AlignContent)
	for _, line := range lines {
		crossPosition := cursor
		if s.Wrap == WrapReverse {
			crossPosition = cross - cursor - line.cross
		}
		ui.placeLine(line, s, inner, main, crossPosition, gap)
		cursor += line.cross + lineGap
	}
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

func (ui *UI) measureCross(line *flexLine, parent FlexStyle, main, cross float64) {
	row := horizontal(parent.Direction)
	descent := 0.
	for _, item := range line.items {
		if !item.crossDefined {
			width, height := dimensions(item.main, cross, row)
			width, height = ui.naturalSize(item.widget, width, height)
			_, naturalCross := axisSize(width, height, row)
			if item.style.AspectRatio > 0 {
				naturalCross = item.main / mainAspectRatio(item.style, row)
			}
			_, _, _, _, low, high := styleDimensions(item.style, row)
			item.cross = dimensionLimit(naturalCross, low, high, cross)
		}
		line.cross = max(line.cross, item.cross+item.margin.crossBefore+item.margin.crossAfter)
		if row && alignment(item.style, parent) == AlignBaseline && !item.margin.autoCrossBefore && !item.margin.autoCrossAfter {
			item.baseline = ui.widgetBaseline(item.widget, item.main, item.cross)
			line.baseline = max(line.baseline, item.margin.crossBefore+item.baseline)
			descent = max(descent, item.cross-item.baseline+item.margin.crossAfter)
		}
	}
	line.cross = max(line.cross, line.baseline+descent)
}

func (ui *UI) placeLine(line *flexLine, parent FlexStyle, inner Rect, available, crossPosition, gap float64) {
	free := available - float64(max(0, len(line.items)-1))*gap
	autoCount := 0
	for _, item := range line.items {
		free -= item.main + item.margin.before + item.margin.after
		if item.margin.autoBefore {
			autoCount++
		}
		if item.margin.autoAfter {
			autoCount++
		}
	}
	autoSize := 0.
	if autoCount > 0 && free > 0 {
		autoSize = free / float64(autoCount)
		free = 0
	}
	cursor, extraGap := distributedSpace(free, len(line.items), parent.Justify)
	// Distributed alignment falls back to safe centre on overflow. Chromium
	// anchors the physical start edge, including reversed main directions.
	if free < 0 && (parent.Justify == SpaceAround || parent.Justify == SpaceEvenly) {
		cursor = 0
		if reversed(parent.Direction) {
			cursor = free
		}
	}
	row := horizontal(parent.Direction)
	for _, item := range line.items {
		margin := item.margin
		if margin.autoBefore {
			margin.before = autoSize
		}
		if margin.autoAfter {
			margin.after = autoSize
		}
		cursor += margin.before
		crossSize, crossOffset := item.cross, margin.crossBefore
		crossFree := line.cross - crossSize - margin.crossBefore - margin.crossAfter
		align := alignment(item.style, parent)
		if margin.autoCrossBefore || margin.autoCrossAfter {
			if crossFree > 0 && margin.autoCrossBefore {
				crossOffset += crossFree
				if margin.autoCrossAfter {
					crossOffset -= crossFree / 2
				}
			}
		} else if row && align == AlignBaseline {
			crossOffset = line.baseline - item.baseline
		} else if align == AlignStretch && !item.crossDefined && (!item.keepsCross || item.cross <= 0) {
			// A control with no measured size stretches rather than collapsing.
			_, _, _, _, low, high := styleDimensions(item.style, row)
			_, availableCross := axisSize(inner.W, inner.H, row)
			crossSize = dimensionLimit(line.cross-margin.crossBefore-margin.crossAfter, low, high, availableCross)
		} else {
			crossOffset += alignOffset(crossFree, align)
		}
		mainPosition := cursor
		if reversed(parent.Direction) {
			mainPosition = available - cursor - item.main
		}
		crossOffset += crossPosition
		if parent.Wrap == WrapReverse {
			crossOffset = crossPosition + line.cross - (crossOffset - crossPosition) - crossSize
		}
		x, y := dimensions(mainPosition, crossOffset, row)
		width, height := dimensions(item.main, crossSize, row)
		item.widget.Bounds = Rect{inner.X + x, inner.Y + y, width, height}
		cursor += item.main + margin.after + gap + extraGap
	}
}

func (ui *UI) placeAbsolute(w, parent *Widget) {
	s := flexStyle(w)
	width, height := ui.intrinsic(w, parent.Bounds.W, parent.Bounds.H)
	left, leftSet := s.Left.resolve(parent.Bounds.W)
	right, rightSet := s.Right.resolve(parent.Bounds.W)
	top, topSet := s.Top.resolve(parent.Bounds.H)
	bottom, bottomSet := s.Bottom.resolve(parent.Bounds.H)
	_, widthSet := s.Width.resolve(parent.Bounds.W)
	_, heightSet := s.Height.resolve(parent.Bounds.H)
	// Replaced images retain their intrinsic auto size with opposing insets;
	// unlike an ordinary box, their dimensions do not stretch between the edges.
	if w.Kind != ImageKind && leftSet && rightSet && !widthSet && (s.AspectRatio == 0 || !heightSet) {
		width = dimensionLimit(parent.Bounds.W-left-right-s.Margin.Left-s.Margin.Right, s.MinWidth, s.MaxWidth, parent.Bounds.W)
		widthSet = true
	}
	if w.Kind != ImageKind && topSet && bottomSet && !heightSet && (s.AspectRatio == 0 || !widthSet) {
		height = dimensionLimit(parent.Bounds.H-top-bottom-s.Margin.Top-s.Margin.Bottom, s.MinHeight, s.MaxHeight, parent.Bounds.H)
		heightSet = true
	}
	width, height = aspectDimensions(s, width, height, widthSet, heightSet, parent.Bounds.W, parent.Bounds.H)
	x, y := w.preferred.X, w.preferred.Y
	if leftSet {
		x = left + s.Margin.Left
	} else if rightSet {
		x = parent.Bounds.W - right - width - s.Margin.Right
	}
	if topSet {
		y = top + s.Margin.Top
	} else if bottomSet {
		y = parent.Bounds.H - bottom - height - s.Margin.Bottom
	}
	w.Bounds = Rect{x, y, width, height}
}
