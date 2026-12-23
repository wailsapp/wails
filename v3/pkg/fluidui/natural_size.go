package fluidui

import "math"

// What a scrolling area asks for when a window takes its size from its content. It
// can hold as much as it likes, so what it holds is only a guide: it fits what is there,
// up to a limit so that a thousand rows do not ask for a thousand rows of height, and an
// empty one is still somewhere for rows to appear.
const (
	naturalScrollWidth     = 300
	naturalScrollEmpty     = 120
	naturalScrollMaxHeight = 400
)

// contentSize is the size the widgets ask for, for a window that takes its size from
// them. A width or height of zero is free, and the other one holds still: give a width
// to learn the height its text wraps to. Zero in the result means that axis has no
// natural size, such as a page of nothing but Grow.
//
// Inside that, sizes follow from what is there. Percentages have nothing to be a
// percentage of, so they ask for their content. Grow has no space to share, so a growing
// child asks for its content too. A scrolling area asks for what it holds, up to 400
// pixels high, or 120 with nothing in it, and a list counts its rows.
//
// It takes a laid-out UI, because a list learns its row height from layout.
func (ui *UI) contentSize(width, height float64) (float64, float64) {
	available := func(given float64) float64 {
		if given > 0 {
			return given
		}
		return math.Inf(1)
	}
	natural := ElementSize{}
	ui.withChildIndex(func() {
		previousCache, previousScratch := ui.flexMeasureCache, ui.flexScratch
		var scratch flexItemScratch
		ui.flexMeasureCache = make(map[flexMeasureKey]ElementSize)
		ui.flexScratch = &scratch
		ui.sizingContent = true
		defer func() {
			ui.sizingContent = false
			scratch.release()
			ui.flexScratch, ui.flexMeasureCache = previousScratch, previousCache
		}()
		for _, root := range ui.children("") {
			if !ui.inContentSize(root) {
				continue
			}
			style := flexStyle(root)
			x, y := ui.intrinsicStyle(root, available(width), available(height), &style)
			natural.Width, natural.Height = max(natural.Width, x), max(natural.Height, y)
		}
	})
	return natural.Width, natural.Height
}

// inContentSize leaves out what floats above the page, and takes no room in it.
func (ui *UI) inContentSize(root *Widget) bool {
	if ui.skipLayout(root) || isOverlay(root) || isModalPanel(root) || anchoredPopover(root) {
		return false
	}
	return root.Kind != HoverCardKind && root.Kind != tooltipContentKind && flexStyle(root).Position != Absolute
}

// naturalScroll is what a scroll area asks for while sizing a window.
func (ui *UI) naturalScroll(w *Widget, width, height float64) (float64, float64) {
	inset := 2 * scrollInset(w)
	content := ElementSize{}
	if w.component != nil && w.component.scrollContent != nil {
		content.Height = w.component.scrollContent()
	} else {
		inner := math.Inf(1)
		if finite(width) {
			inner = max(0, width-inset)
		}
		for _, child := range ui.paintChildren(w.ID) {
			if ui.skipLayout(child) || flexStyle(child).Position == Absolute || isOverlay(child) {
				continue
			}
			x, y := ui.intrinsic(child, inner, math.Inf(1))
			content.Width, content.Height = max(content.Width, x), max(content.Height, y)
		}
	}
	naturalWidth := content.Width
	if naturalWidth <= 0 {
		naturalWidth = naturalScrollWidth
	}
	naturalHeight := min(content.Height, naturalScrollMaxHeight)
	if naturalHeight <= 0 {
		naturalHeight = naturalScrollEmpty
	}
	return naturalWidth + inset, naturalHeight + inset
}
