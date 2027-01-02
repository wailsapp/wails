package fluidui

import "math"

type axisMargins struct {
	before, after, crossBefore, crossAfter                 float64
	autoBefore, autoAfter, autoCrossBefore, autoCrossAfter bool
}

func flexMargins(s *FlexStyle, row, reverse, crossReverse bool) axisMargins {
	m := axisMargins{before: s.Margin.Left, after: s.Margin.Right, crossBefore: s.Margin.Top, crossAfter: s.Margin.Bottom, autoBefore: s.AutoMargin&AutoLeft != 0, autoAfter: s.AutoMargin&AutoRight != 0, autoCrossBefore: s.AutoMargin&AutoTop != 0, autoCrossAfter: s.AutoMargin&AutoBottom != 0}
	if !row {
		m = axisMargins{before: s.Margin.Top, after: s.Margin.Bottom, crossBefore: s.Margin.Left, crossAfter: s.Margin.Right, autoBefore: s.AutoMargin&AutoTop != 0, autoAfter: s.AutoMargin&AutoBottom != 0, autoCrossBefore: s.AutoMargin&AutoLeft != 0, autoCrossAfter: s.AutoMargin&AutoRight != 0}
	}
	if reverse {
		m.before, m.after = m.after, m.before
		m.autoBefore, m.autoAfter = m.autoAfter, m.autoBefore
	}
	if crossReverse {
		m.crossBefore, m.crossAfter = m.crossAfter, m.crossBefore
		m.autoCrossBefore, m.autoCrossAfter = m.autoCrossAfter, m.autoCrossBefore
	}
	if m.autoBefore {
		m.before = 0
	}
	if m.autoAfter {
		m.after = 0
	}
	if m.autoCrossBefore {
		m.crossBefore = 0
	}
	if m.autoCrossAfter {
		m.crossAfter = 0
	}
	return m
}

type flexItem struct {
	widget            *Widget
	style             FlexStyle
	margin            axisMargins
	base, main, cross float64
	min, max          float64
	crossDefined      bool
	keepsCross        bool
	frozen            bool
	violation         float64
	baseline          float64
}
type flexLine struct {
	items    []*flexItem
	cross    float64
	baseline float64
}

func (ui *UI) intrinsic(w *Widget, availableWidth, availableHeight float64) (float64, float64) {
	s := flexStyle(w)
	return ui.intrinsicStyle(w, availableWidth, availableHeight, &s)
}

// intrinsicStyle consumes the snapshot taken immediately before measurement.
// Callers must not carry this style across a callback or another child query.
func (ui *UI) intrinsicStyle(w *Widget, availableWidth, availableHeight float64, s *FlexStyle) (float64, float64) {
	return ui.intrinsicInset(w, availableWidth, availableHeight, 0, s)
}

// intrinsicInset is intrinsicStyle for an item whose margins take across from the
// width it is offered. What wraps is measured at the width it will have: that less
// its margins, within its own minimum and maximum width.
func (ui *UI) intrinsicInset(w *Widget, availableWidth, availableHeight, across float64, s *FlexStyle) (float64, float64) {
	width, widthSet := s.Width.resolve(availableWidth)
	height, heightSet := s.Height.resolve(availableHeight)
	measureWidth, measureHeight := availableWidth, availableHeight
	if widthSet {
		measureWidth = dimensionLimit(width, s.MinWidth, s.MaxWidth, availableWidth)
	} else if finite(availableWidth) {
		measureWidth = dimensionLimit(availableWidth-across, s.MinWidth, s.MaxWidth, availableWidth)
	}
	if heightSet {
		measureHeight = height
	}
	naturalWidth, naturalHeight := ui.naturalSize(w, measureWidth, measureHeight)
	if !widthSet {
		width = naturalWidth
	}
	if !heightSet {
		height = naturalHeight
	}
	return aspectDimensions(s, width, height, widthSet, heightSet, availableWidth, availableHeight)
}

// aspectDimensions applies min/max constraints before transferring a definite
// dimension through the ratio. With both dimensions automatic, intrinsic width
// drives height, and height constraints can transfer back to the automatic width.
func aspectDimensions(s *FlexStyle, width, height float64, widthSet, heightSet bool, availableWidth, availableHeight float64) (float64, float64) {
	width = dimensionLimit(width, s.MinWidth, s.MaxWidth, availableWidth)
	height = dimensionLimit(height, s.MinHeight, s.MaxHeight, availableHeight)
	if s.AspectRatio == 0 || widthSet && heightSet {
		return width, height
	}
	if heightSet {
		width = dimensionLimit(height*s.AspectRatio, s.MinWidth, s.MaxWidth, availableWidth)
	} else {
		if !widthSet {
			transferred := dimensionLimit(width/s.AspectRatio, s.MinHeight, s.MaxHeight, availableHeight) * s.AspectRatio
			width = dimensionLimit(transferred, s.MinWidth, s.MaxWidth, availableWidth)
		}
		height = dimensionLimit(width/s.AspectRatio, s.MinHeight, s.MaxHeight, availableHeight)
	}
	return width, height
}

func mainAspectRatio(s *FlexStyle, row bool) float64 {
	if row {
		return s.AspectRatio
	}
	return 1 / s.AspectRatio
}

// naturalSize measures within the supplied allocation without resolving the
// widget's own width/height again. Flexing can change a definite width, and the
// resulting wrapped height must use that final width.
func (ui *UI) naturalSize(w *Widget, width, height float64) (float64, float64) {
	if ui.sizingContent && w.Kind == ScrollAreaKind {
		return ui.naturalScroll(w, width, height)
	}
	if w.component != nil && w.component.measure != nil {
		return w.component.measure(ui, w, width, height)
	}
	if isFlexContainer(w) {
		return ui.measuredFlex(w, width, height)
	}
	naturalWidth, naturalHeight := w.preferred.W, w.preferred.H
	if w.Kind == TextKind && ui.MeasureWidget != nil && (naturalWidth <= 0 || naturalHeight <= 0) {
		// A Text wraps at the width it is offered, or at the width of a box it was given.
		if naturalWidth > 0 {
			width = naturalWidth
		}
		x, y := ui.naturalText(w, width)
		if naturalWidth <= 0 {
			naturalWidth = x
		}
		if naturalHeight <= 0 {
			naturalHeight = y
		}
		return naturalWidth, naturalHeight
	}
	if w.Kind == ImageKind && ui.MeasureWidget == nil {
		width, height := w.Image.Size()
		if naturalWidth <= 0 {
			naturalWidth = float64(width)
		}
		if naturalHeight <= 0 {
			naturalHeight = float64(height)
		}
	}
	if naturalWidth <= 0 || naturalHeight <= 0 {
		// A skin knows its control sizes without a text measurer.
		x, y := 0., 0.
		if ui.MeasureWidget != nil {
			x, y = ui.MeasureWidget(w)
		}
		x, y = ui.skinMeasure(w, x, y)
		// A Text has no children to carry its padding into the size, and it draws inside it.
		if w.Kind == TextKind && w.Flex != nil {
			pad := flexPadding(w, w.Flex.Padding)
			x, y = x+pad.Left+pad.Right, y+pad.Top+pad.Bottom
		}
		if naturalWidth <= 0 {
			naturalWidth = x
		}
		if naturalHeight <= 0 {
			naturalHeight = y
		}
	}
	return naturalWidth, naturalHeight
}

func (ui *UI) intrinsicFlex(w *Widget, width, height float64) (float64, float64) {
	if w.Grid != nil {
		return ui.intrinsicGrid(w, width, height)
	}
	s := flexStyle(w)
	s.Padding = flexPadding(w, s.Padding)
	row := horizontal(s.Direction)
	innerWidth, innerHeight := max(0, width-s.Padding.Left-s.Padding.Right), max(0, height-s.Padding.Top-s.Padding.Bottom)
	main, cross := axisSize(innerWidth, innerHeight, row)
	gap, crossGap := flexGaps(s, row)
	items := ui.flexItems(w, main, cross)
	lines := makeLines(items, main, gap, s.Wrap != NoWrap)
	naturalMain, naturalCross := 0., 0.
	for _, line := range lines {
		lineMain := 0.
		for i, item := range line.items {
			lineMain += item.main + item.margin.before + item.margin.after
			if i > 0 {
				lineMain += gap
			}
		}
		naturalMain = max(naturalMain, lineMain)
		resolveFlexible(line, main, gap)
		ui.measureCross(line, &s, main, cross)
		naturalCross += line.cross
	}
	if len(lines) > 1 {
		naturalCross += float64(len(lines)-1) * crossGap
	}
	x, y := dimensions(naturalMain, naturalCross, row)
	return x + s.Padding.Left + s.Padding.Right, y + s.Padding.Top + s.Padding.Bottom
}

func (ui *UI) flexItems(w *Widget, main, cross float64) []*flexItem {
	s := flexStyle(w)
	row := horizontal(s.Direction)
	width, height := dimensions(main, cross, row)
	children := ui.flexChildren(w.ID)
	items := ui.flexItemList(len(children))
	for _, child := range children {
		if ui.skipLayout(child) || absolutelyPositioned(child) || isOverlay(child) {
			continue
		}
		// The item is taken before the child is measured, which takes more.
		item := ui.nextFlexItem()
		item.widget = child
		itemStyle := &item.style
		flexStyleInto(child, itemStyle)
		// Accordion Bounds describe its trigger; expanded content paints below
		// it. Reserve that content in flex flow without stretching the trigger.
		// A composite accordion (NewAccordion) has real child content below the
		// trigger and sets no Content, so it reserves nothing here.
		if child.Kind == AccordionKind && child.Checked && child.Content != "" {
			itemStyle.Margin.Bottom += 64
		}
		margin := flexMargins(itemStyle, row, reversed(s.Direction), s.Wrap == WrapReverse)
		mainLength, crossLength, minLength, maxLength, minCross, maxCross := styleDimensions(itemStyle, row)
		mainSize, mainDefined := mainLength.resolve(main)
		crossSize, crossDefined := crossLength.resolve(cross)
		basis, basisDefined := itemStyle.Basis.resolve(main)
		if ui.sizingContent && itemStyle.Grow > 0 {
			// There is no space to share out, so it asks for what it holds.
			basisDefined, mainDefined = false, mainDefined && mainSize > 0
		}
		control := controlFlexOf(child.Kind)
		control.applyDefaults(itemStyle, row, mainDefined || basisDefined)
		naturalMain, naturalCross := mainSize, crossSize
		// Definite container sizes discard intrinsic contributions. Its children
		// are still measured when layoutFlex places them at their final allocation.
		definiteContainer := isFlexContainer(child) && (child.component == nil || child.component.measure == nil) && crossDefined && (mainDefined || basisDefined)
		if !definiteContainer {
			across := 0.
			if !row {
				across = margin.crossBefore + margin.crossAfter
			}
			naturalWidth, naturalHeight := ui.intrinsicInset(child, width, height, across, itemStyle)
			naturalMain, naturalCross = axisSize(naturalWidth, naturalHeight, row)
		}
		low, _ := minLength.resolve(main)
		high := math.Inf(1)
		if value, ok := maxLength.resolve(main); ok {
			high = max(low, value)
		}
		base := naturalMain
		// In a single flex line, stretching supplies a definite cross size before
		// the automatic flex basis is measured. This matters for a responsive image
		// in a column: its allocated width determines its initial height.
		if itemStyle.AspectRatio > 0 && !mainDefined && !crossDefined && s.Wrap == NoWrap && finite(cross) && alignment(itemStyle, &s) == AlignStretch && !margin.autoCrossBefore && !margin.autoCrossAfter {
			stretched := dimensionLimit(max(0, cross-margin.crossBefore-margin.crossAfter), minCross, maxCross, cross)
			base = stretched * mainAspectRatio(itemStyle, row)
		}
		if mainDefined {
			base = mainSize
		}
		if basisDefined {
			base = basis
		}
		// Every other field of a new item is still zero.
		item.margin, item.base, item.main = margin, max(0, base), clamp(base, low, high)
		item.cross = dimensionLimit(naturalCross, minCross, maxCross, cross)
		item.min, item.max = low, high
		item.crossDefined, item.keepsCross = crossDefined, control.keepsCross(row, itemStyle)
		items = append(items, item)
	}
	return items
}

func makeLines(items []*flexItem, available, gap float64, wrap bool) []*flexLine {
	if len(items) == 0 {
		return nil
	}
	if !wrap {
		// One allocation for both the line and the list holding it.
		single := &struct {
			list [1]*flexLine
			line flexLine
		}{line: flexLine{items: items}}
		single.list[0] = &single.line
		return single.list[:]
	}
	// Each line occupies a contiguous run. Limit capacity to keep adjacent
	// lines independent if a caller appends to a line.
	var lines []*flexLine
	start := 0
	used := 0.
	for i, item := range items {
		outer := item.main + item.margin.before + item.margin.after
		if i > start && used+gap+outer > available+1e-9 {
			lines = append(lines, &flexLine{items: items[start:i:i]})
			start = i
			used = 0
		}
		if i > start {
			used += gap
		}
		used += outer
	}
	return append(lines, &flexLine{items: items[start:]})
}

func shrinkFactor(item *flexItem) float64 {
	if item.style.NoShrink {
		return 0
	}
	if item.style.Shrink == 0 {
		return 1
	}
	return item.style.Shrink
}
func flexFactor(item *flexItem, growing bool) float64 {
	if growing {
		return item.style.Grow
	}
	return shrinkFactor(item)
}
func freeSpace(line *flexLine, available, gap float64) float64 {
	free := available - float64(max(0, len(line.items)-1))*gap
	for _, item := range line.items {
		free -= item.margin.before + item.margin.after
		if item.frozen {
			free -= item.main
		} else {
			free -= item.base
		}
	}
	return free
}

// resolveFlexible follows the iterative freeze algorithm: distribute from the
// original bases, clamp violations, then redistribute among unfrozen items.
// Shrink weights are scaled by base size, while partial grow factors may leave
// free space for justify-content. See CSS Flexbox section 9.7.
func resolveFlexible(line *flexLine, available, gap float64) {
	// Intrinsic sizing has no finite free space to distribute. Keep each
	// item's hypothetical size until the parent supplies a definite allocation.
	if !finite(available) {
		return
	}
	hypothetical := float64(max(0, len(line.items)-1)) * gap
	for _, item := range line.items {
		hypothetical += item.main + item.margin.before + item.margin.after
	}
	growing := hypothetical < available
	for _, item := range line.items {
		item.frozen = flexFactor(item, growing) == 0 || (growing && item.base > item.main) || (!growing && item.base < item.main)
	}
	initialFree := freeSpace(line, available, gap)
	for iteration := 0; iteration <= len(line.items); iteration++ {
		factors, weights := 0., 0.
		for _, item := range line.items {
			if !item.frozen {
				factor := flexFactor(item, growing)
				factors += factor
				if growing {
					weights += factor
				} else {
					weights += factor * item.base
				}
			}
		}
		if factors == 0 || weights == 0 {
			return
		}
		free := freeSpace(line, available, gap)
		if factors < 1 && math.Abs(initialFree*factors) < math.Abs(free) {
			free = initialFree * factors
		}
		totalViolation := 0.
		for _, item := range line.items {
			if item.frozen {
				continue
			}
			weight := flexFactor(item, growing)
			if !growing {
				weight *= item.base
			}
			target := item.base + free*weight/weights
			item.main = clamp(target, item.min, item.max)
			item.violation = item.main - target
			totalViolation += item.violation
		}
		if math.Abs(totalViolation) < 1e-8 {
			for _, item := range line.items {
				item.frozen = true
			}
			return
		}
		for _, item := range line.items {
			if (totalViolation > 0 && item.violation > 0) || (totalViolation < 0 && item.violation < 0) {
				item.frozen = true
			}
		}
	}
}
