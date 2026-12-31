package fluidui

import (
	"fmt"
	"math"
)

func (ui *UI) validateDialog(w *Widget) error {
	if !w.HideClose && ui.byID[w.ID+"::close"] != nil {
		return fmt.Errorf("dialog close ID already exists")
	}
	if !isModalPanel(w) {
		return nil
	}
	if w.Dialog.FooterID == w.ID || w.Dialog.ContentID == w.ID {
		return fmt.Errorf("dialog content and footer must be children")
	}
	if w.Dialog.ContentID != "" && w.Dialog.ContentID == w.Dialog.FooterID {
		return fmt.Errorf("dialog content and footer must be distinct")
	}
	return ui.validateModalPanel(w)
}

func (ui *UI) dialogBody(w *Widget) *Widget {
	if w.Kind != DialogKind || w.Dialog == nil {
		return nil
	}
	body := ui.byID[w.Dialog.ContentID]
	if body == nil || body.Parent != w.ID || body.Hidden || (body.Kind != FlexKind && body.Kind != ScrollAreaKind) {
		return nil
	}
	return body
}

func dialogBodyTop(headerHeight float64) float64 {
	y := 24.
	if headerHeight > 0 {
		y += headerHeight + 16
	}
	return y
}

// A dialog's margin keeps it this far inside the window when its content would make
// it taller, and its content area scrolls instead.
const dialogMargin = 16

// dialogMinContent is as far as a window squeezes a dialog's content area. A window
// too short for that and the title and footer leaves the dialog taller than itself.
const dialogMinContent = 64

// dialogHeightLimit is the tallest a dialog of the given natural height grows: the
// window less its margins, when its content area scrolls and so can give way.
func (ui *UI) dialogHeightLimit(w *Widget, viewport Rect, height float64) float64 {
	body := ui.dialogBody(w)
	if body == nil || body.Kind != ScrollAreaKind {
		return math.Inf(1)
	}
	innerWidth, _ := modalInnerSize(w)
	content := ui.dialogBodyHeight(body, max(0, innerWidth-48), viewport.H)
	return max(viewport.H-2*dialogMargin, height-content+min(content, dialogMinContent))
}

// A scroll area that a dialog sizes reaches past the content by these gutters, so a
// focus ring at the content's edge is not clipped and the scroll bar sits in the
// panel's padding rather than over the controls.
const (
	dialogScrollGutterX = 16
	dialogScrollGutterY = 4
)

// dialogFitsScroll is a ScrollArea body with no Height of its own: the dialog
// measures what it holds, gives it that height, and lets it scroll beyond that.
// Its Bounds do not set its height, as a scroll area always has some.
func dialogFitsScroll(body *Widget) bool {
	return body.Kind == ScrollAreaKind && flexStyle(body).Height.Unit == AutoLength
}

func (ui *UI) dialogBodyHeight(body *Widget, width, availableHeight float64) float64 {
	var height float64
	if dialogFitsScroll(body) {
		height = ui.dialogScrollContentHeight(body, width)
	} else {
		_, height = ui.naturalSize(body, width, availableHeight)
	}
	style := flexStyle(body)
	if value, ok := style.Height.resolve(availableHeight); ok {
		height = value
	}
	return dimensionLimit(height, style.MinHeight, style.MaxHeight, availableHeight)
}

// dialogScrollContentHeight is the height of what a fitted scroll body holds, laid
// out at the body's width with no limit on its height.
func (ui *UI) dialogScrollContentHeight(body *Widget, width float64) float64 {
	height := body.ContentHeight
	for _, child := range ui.children(body.ID) {
		if ui.skipLayout(child) || isOverlay(child) || flexStyle(child).Position == Absolute {
			continue
		}
		_, childHeight := ui.intrinsic(child, width, math.Inf(1))
		height = max(height, childHeight)
	}
	return height
}

func (ui *UI) layoutDialogBody(w, body, footer *Widget, footerHeight float64) {
	width, height := modalInnerSize(w)
	_, _, headerHeight := ui.modalHeader(w, width)
	top, bottom := dialogBodyTop(headerHeight), 24.
	if footer != nil {
		bottom += footerHeight + 16
	}
	body.Bounds = Rect{24, top, max(0, width-48), max(0, height-top-bottom)}
	switch {
	case body.Kind == FlexKind:
		ui.layoutFlex(body)
	case dialogFitsScroll(body):
		ui.layoutDialogScroll(body)
	default:
		ui.layoutRoot(body, Rect{}, false)
	}
}

// layoutDialogScroll widens a fitted scroll body by its gutters and lays its children
// out across the content width, at least as tall as the space they have, so a column
// that grows or spaces its children fills the dialog as a flex body would. When they
// are taller, the body scrolls and the header and footer stay where they are.
func (ui *UI) layoutDialogScroll(body *Widget) {
	slot := body.Bounds
	body.Bounds = Rect{slot.X - dialogScrollGutterX, slot.Y - dialogScrollGutterY, slot.W + 2*dialogScrollGutterX, slot.H + 2*dialogScrollGutterY}
	for _, child := range ui.children(body.ID) {
		if ui.skipLayout(child) || isOverlay(child) {
			continue
		}
		if flexStyle(child).Position == Absolute {
			ui.layoutRoot(child, Rect{W: body.Bounds.W, H: body.Bounds.H}, false)
			continue
		}
		_, height := ui.intrinsic(child, slot.W, math.Inf(1))
		child.Bounds = Rect{dialogScrollGutterX, dialogScrollGutterY, slot.W, max(height, slot.H)}
		if isFlexContainer(child) {
			ui.layoutFlex(child)
		} else {
			ui.layoutRoot(child, child.Bounds, false)
		}
	}
	// The gutter below the content scrolls into view with it.
	body.scrollTail = dialogScrollGutterY
}

func dialogWidth(w *Widget, viewportWidth float64) float64 {
	limit := max(0, viewportWidth-32)
	if viewportWidth >= 640 {
		limit = 512
	}
	width := viewportWidth
	if w.preferred.W > 0 {
		width = w.preferred.W
	}
	style := flexStyle(w)
	if value, ok := style.Width.resolve(viewportWidth); ok {
		width = value
	}
	if style.MaxWidth.Unit == AutoLength {
		style.MaxWidth = Px(limit)
	}
	return dimensionLimit(width, style.MinWidth, style.MaxWidth, viewportWidth)
}

func modalHeaderMetrics(w *Widget) (size, lineHeight, padding, gap float64) {
	switch w.Kind {
	case DialogKind:
		return 18, 18, 24, 8
	case SheetKind:
		return 14, 21, 16, 6
	default:
		return 18, 28, 24, 6
	}
}

// dialogScrollIdle is a dialog's content scroll area that keyboard focus passes by:
// its controls take focus, and scrolling follows them. Only when it scrolls and holds
// nothing to focus is it a stop itself, so the keys can scroll it, as a browser does.
func (ui *UI) dialogScrollIdle(w *Widget) bool {
	if !ui.dialogContentScroll(w) {
		return false
	}
	if ui.scrollLimits(w).Y <= 0 {
		return true
	}
	for _, other := range ui.widgets {
		if other != w && ui.descendant(other, w.ID) && ui.tabStop(other) {
			return true
		}
	}
	return false
}

// dialogContentScroll is the scroll area a dialog or a sheet names as its content.
func (ui *UI) dialogContentScroll(w *Widget) bool {
	if w.Kind != ScrollAreaKind {
		return false
	}
	panel := ui.parentOf(w)
	switch {
	case panel == nil:
		return false
	case panel.Kind == DialogKind:
		return panel.Dialog != nil && panel.Dialog.ContentID == w.ID
	case panel.Kind == SheetKind:
		return panel.Sheet != nil && panel.Sheet.ContentID == w.ID
	}
	return false
}

// dialogScrollStill is a dialog's content area with nothing to scroll and nothing
// scrolled. It draws and takes pointer input as the flex body it stands in for: what
// reaches past it is the panel's to clip with ClipContent, not its own. Only once the
// content outgrows it does it clip, as it has to while it scrolls.
func (ui *UI) dialogScrollStill(w *Widget) bool {
	if !ui.dialogContentScroll(w) {
		return false
	}
	limits := ui.scrollLimits(w)
	return limits.X <= 0 && limits.Y <= 0 && scrollVisualOffset(w) == (ScrollOffset{})
}
