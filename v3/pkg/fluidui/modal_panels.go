package fluidui

import (
	"fmt"
	"math"
	"strings"
)

// SheetSide is the viewport edge to which a sheet attaches.
type SheetSide string

const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)

// SheetOptions controls a viewport-anchored modal panel. The default Side is
// right. Extent is an optional width (left/right) or height (top/bottom); zero
// uses shadcn's responsive side width or the horizontal sheet's content height.
// FooterID optionally names a direct FlexKind child. Its children are arranged
// vertically with an 8px gap and the footer stays 16px from the sheet's edges.
// Text and Content provide the title and description; omit them for custom
// header children. Ordinary child coordinates start inside the single border.
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}

// AlertDialogOptions configures a confirmation modal. CancelID identifies the
// enabled descendant that receives initial focus, independent of insertion order.
// Without an available cancel control, the modal itself receives focus. Buttons
// can use CloseTarget to dismiss. Outside pointer presses never dismiss it.
// FooterID optionally names a direct FlexKind child; its responsive arrangement
// matches AlertDialogFooter. Small uses shadcn's compact, centred 320px variant.
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}

// DialogOptions uses shadcn's centred, viewport-relative placement. The default
// width is capped at 512px from the 640px breakpoint and leaves 16px side margins
// below it. Height encloses the header, children and optional FooterID flex child.
// ContentID optionally names a direct flex or scroll-area child; it fills the
// space between the header and footer with 24px side padding and 16px gaps.
// A scroll area with no Height of its own takes the height of what it holds, and
// the dialog grows with it up to the window less 16px margins; past that the
// scroll area scrolls and the header and footer stay put. A dialog's Height,
// MinHeight, MaxHeight or Bounds height sets its height instead. While it is open
// a change in its content's height eases it to its new size about its centre.
// Child coordinates start inside the border, as with sheets and alert dialogs.
// ManualPosition retains the supplied Bounds and ancestor-relative coordinates.
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}

// pressDialogDefault is Enter in a single-line field of a dialog. The default is the
// footer's last primary button, as it is for a form, and a disabled one means the
// dialog is not ready. The field's own Commit may have finished with the dialog, which
// leaves nothing to press.
func (ui *UI) pressDialogDefault(field *Widget) {
	dialog := ui.topOverlay()
	if dialog == nil || !ui.descendant(field, dialog.ID) {
		return
	}
	footerID := ""
	switch {
	case dialog.Kind == DialogKind && dialog.Dialog != nil:
		footerID = dialog.Dialog.FooterID
	case dialog.Kind == AlertDialogKind && dialog.AlertDialog != nil:
		footerID = dialog.AlertDialog.FooterID
	}
	var primary *Widget
	for _, child := range ui.children(footerID) {
		if child.Kind == ButtonKind && (child.Variant == Default || child.Variant == "") && ui.visible(child) {
			primary = child
		}
	}
	if primary != nil && ui.available(primary) {
		ui.activate(primary)
	}
}

func isModalPanel(w *Widget) bool {
	return w != nil && (w.Kind == SheetKind || w.Kind == AlertDialogKind || w.Kind == DialogKind && w.Dialog != nil && !w.Dialog.ManualPosition)
}

func isModal(w *Widget) bool {
	return w != nil && (w.Kind == DialogKind || isModalPanel(w))
}

func overlayDismissesOutside(w *Widget) bool {
	stayOpen := w.Dialog != nil && w.Dialog.StayOpen || w.Sheet != nil && w.Sheet.StayOpen
	return w.Kind != AlertDialogKind && !stayOpen
}

func (ui *UI) validateModalPanel(w *Widget) error {
	if w.Kind == SheetKind {
		if w.Sheet != nil {
			switch w.Sheet.Side {
			case "", SheetRight, SheetLeft, SheetTop, SheetBottom:
			default:
				return fmt.Errorf("invalid sheet side %q", w.Sheet.Side)
			}
			if !finite(w.Sheet.Extent) || w.Sheet.Extent < 0 {
				return fmt.Errorf("sheet extent must be finite and nonnegative")
			}
			if w.Sheet.FooterID == w.ID {
				return fmt.Errorf("sheet footer must be a child")
			}
		}
		if !w.HideClose && ui.byID[w.ID+"::close"] != nil {
			return fmt.Errorf("sheet close ID already exists")
		}
	}
	if w.Kind == AlertDialogKind && w.AlertDialog != nil && (w.AlertDialog.FooterID == w.ID || w.AlertDialog.CancelID == w.ID) {
		return fmt.Errorf("alert dialog footer and cancel must be descendants")
	}
	for _, value := range []float64{w.Bounds.W, w.Bounds.H} {
		if !finite(value) || value < 0 {
			return fmt.Errorf("modal dimensions must be finite and nonnegative")
		}
	}
	return nil
}

func (ui *UI) initModalPanel(w *Widget) error {
	ui.hasFlex = true
	if w.Kind == SheetKind {
		if w.Sheet == nil {
			w.Sheet = &SheetOptions{}
		}
		if !w.HideClose {
			return ui.Add(&Widget{ID: w.ID + "::close", Parent: w.ID, Kind: dialogCloseKind, CloseTarget: w.ID, Bounds: Rect{W: 16, H: 16}})
		}
	} else if w.Kind == AlertDialogKind && w.AlertDialog == nil {
		w.AlertDialog = &AlertDialogOptions{}
	}
	return nil
}

func (ui *UI) focusModalPanel(w *Widget) bool {
	if w.Kind != AlertDialogKind {
		return false
	}
	if w.AlertDialog != nil {
		cancel := ui.byID[w.AlertDialog.CancelID]
		if cancel != nil && ui.descendant(cancel, w.ID) && ui.tabStop(cancel) {
			ui.setFocus(cancel, true)
			return true
		}
	}
	ui.setFocus(w, true)
	return true
}

func sheetSide(w *Widget) SheetSide {
	if w.Sheet == nil || w.Sheet.Side == "" {
		return SheetRight
	}
	return w.Sheet.Side
}

// modalBorderOffset is the border-box to child-content-origin translation.
func modalBorderOffset(w *Widget) (x, y float64) {
	if w.Kind == AlertDialogKind || w.Kind == DialogKind {
		return 1, 1
	}
	if w.Kind == SheetKind {
		switch sheetSide(w) {
		case SheetRight:
			return 1, 0
		case SheetBottom:
			return 0, 1
		}
	}
	return 0, 0
}

func modalInnerSize(w *Widget) (width, height float64) {
	width, height = w.Bounds.W, w.Bounds.H
	if w.Kind == AlertDialogKind || w.Kind == DialogKind {
		return max(0, width-2), max(0, height-2)
	}
	if side := sheetSide(w); side == SheetRight || side == SheetLeft {
		return max(0, width-1), height
	}
	return width, max(0, height-1)
}

// sheetContent is the scroll area a sheet sizes, when it names one.
func (ui *UI) sheetContent(w *Widget) *Widget {
	if w.Kind != SheetKind || w.Sheet == nil || w.Sheet.ContentID == "" {
		return nil
	}
	content := ui.byID[w.Sheet.ContentID]
	if content == nil || content.Parent != w.ID || content.Hidden || content.Kind != ScrollAreaKind {
		return nil
	}
	return content
}

// layoutSheetContent gives a sheet's scroll area everything between the header and
// the footer, edge to edge so that its scroll bar is at the sheet's side. What it
// holds is at least as tall as that room, and scrolls when it is taller.
func (ui *UI) layoutSheetContent(w, content, footer *Widget, footerHeight float64) {
	width, height := modalInnerSize(w)
	padding := modalPadding(w)
	top, bottom := 0., 0.
	if _, _, headerHeight := ui.modalHeader(w, width); headerHeight > 0 {
		top = 2*padding + headerHeight
	}
	if footer != nil {
		bottom = 2*padding + footerHeight
	}
	content.Bounds = Rect{0, top, width, max(0, height-top-bottom)}
	for _, child := range ui.children(content.ID) {
		if ui.skipLayout(child) || isOverlay(child) {
			continue
		}
		if flexStyle(child).Position == Absolute {
			ui.layoutRoot(child, Rect{W: content.Bounds.W, H: content.Bounds.H}, false)
			continue
		}
		_, natural := ui.intrinsic(child, width, math.Inf(1))
		child.Bounds = Rect{0, 0, width, max(natural, content.Bounds.H)}
		if isFlexContainer(child) {
			ui.layoutFlex(child)
		} else {
			ui.layoutRoot(child, child.Bounds, false)
		}
	}
}

func (ui *UI) modalFooter(w *Widget) *Widget {
	id := ""
	if w.Kind == SheetKind && w.Sheet != nil {
		id = w.Sheet.FooterID
	}
	if w.Kind == AlertDialogKind && w.AlertDialog != nil {
		id = w.AlertDialog.FooterID
	}
	if w.Kind == DialogKind && w.Dialog != nil {
		id = w.Dialog.FooterID
	}
	footer := ui.byID[id]
	if footer == nil || footer.Parent != w.ID || footer.Kind != FlexKind || footer.Hidden {
		return nil
	}
	return footer
}

// overlayTextLines wraps the text of an overlay, its whitespace collapsed, where
// the script allows. The lines keep the space they broke at, so together they are
// the collapsed text, and an offset in it can be found in them.
func overlayTextLines(text string, width float64, measure func(string) float64) []string {
	text = collapseTooltipWhitespace(text)
	if text == "" {
		return nil
	}
	return wrapMeasuredText(text, width, measure)
}

func (ui *UI) modalTextLines(text string, width, size float64, weight int) []string {
	lines := overlayTextLines(text, width, componentTextMeasurer(ui, nil, size, weight))
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}

// modalHeaderLines is modalTextLines for a modal's header, which layout and paint
// ask for several times a frame. As with other wrapped text, the lines are kept
// only while the renderer measures them, since another measurer may change what it
// answers.
func (ui *UI) modalHeaderLines(w *Widget, text string, width, size float64, weight int) []string {
	if ui.rendererText() == nil {
		return ui.modalTextLines(text, width, size, weight)
	}
	key := ui.textWrapKey(typographyWrapKey{text: text, width: width, weight: weight<<8 | int(size), ui: ui})
	return w.textWrapState().measured.lines(key, func() []string {
		return ui.modalTextLines(text, width, size, weight)
	})
}

func (ui *UI) modalHeader(w *Widget, width float64) (title, description []string, height float64) {
	size, lineHeight, padding, gap := modalHeaderMetrics(w)
	title = ui.modalHeaderLines(w, w.Text, max(0, width-2*padding), size, 600)
	description = ui.modalHeaderLines(w, w.Content, max(0, width-2*padding), 14, 400)
	height = float64(len(title))*lineHeight + float64(len(description))*20
	if len(title) > 0 && len(description) > 0 {
		height += gap
	}
	return
}

func (ui *UI) modalFooterStyle(w, footer *Widget) FlexStyle {
	style := flexStyle(footer)
	style.Direction, style.Gap, style.Justify = Column, 8, JustifyStart
	style.RowGap, style.ColumnGap = 0, 0
	style.Width, style.Height = Length{}, Length{}
	if w.Kind == AlertDialogKind || w.Kind == DialogKind {
		style.Direction = ColumnReverse
		if ui.Viewport.W >= 640 || w.AlertDialog != nil && w.AlertDialog.Small {
			style.Direction, style.Justify = Row, JustifyEnd
		}
	}
	return style
}

func (ui *UI) measureModalFooter(w, footer *Widget, width, height float64) float64 {
	if footer == nil {
		return 0
	}
	style, original := ui.modalFooterStyle(w, footer), footer.Flex
	footer.Flex = &style
	_, naturalHeight := ui.intrinsic(footer, width, height)
	if w.Kind == AlertDialogKind && w.AlertDialog.Small {
		naturalHeight, rowHeight, column := 0., 0., 0
		for _, child := range ui.children(footer.ID) {
			if child.Hidden || isOverlay(child) {
				continue
			}
			_, childHeight := ui.intrinsic(child, max(0, (width-8)/2), height)
			rowHeight = max(rowHeight, childHeight)
			column++
			if column == 2 {
				naturalHeight += rowHeight + 8
				rowHeight, column = 0, 0
			}
		}
		if column > 0 {
			naturalHeight += rowHeight + 8
		}
		footer.Flex = original
		return max(0, naturalHeight-8)
	}
	footer.Flex = original
	return naturalHeight
}

func modalPadding(w *Widget) float64 {
	if w.Kind == SheetKind {
		return 16
	}
	return 24
}

func modalPanelWidth(w *Widget, viewport Rect) float64 {
	if w.Kind == DialogKind {
		return dialogWidth(w, viewport.W)
	}
	if w.Kind == SheetKind {
		if side := sheetSide(w); side == SheetTop || side == SheetBottom {
			return viewport.W
		}
		if w.Sheet.Extent > 0 {
			return min(viewport.W, w.Sheet.Extent)
		}
		width := viewport.W * .75
		if viewport.W >= 640 {
			width = min(width, 384)
		}
		return width
	}
	if w.preferred.W > 0 {
		return min(viewport.W, w.preferred.W)
	}
	if w.AlertDialog.Small {
		return min(viewport.W, 320)
	}
	width := max(0, viewport.W-32)
	if viewport.W >= 640 {
		width = min(width, 512)
	}
	return width
}

func (ui *UI) modalContentHeight(w, footer *Widget, footerHeight, availableHeight float64) float64 {
	padding := modalPadding(w)
	innerWidth, _ := modalInnerSize(w)
	_, _, headerHeight := ui.modalHeader(w, innerWidth)
	contentEnd := padding + headerHeight
	if w.Kind == SheetKind {
		// SheetHeader is a separate padded slot and can be entirely omitted.
		contentEnd = 0
		if headerHeight > 0 {
			contentEnd = 2*padding + headerHeight
		}
	}
	for _, child := range ui.children(w.ID) {
		if child == footer || child.Hidden || child.Kind == dialogCloseKind || isOverlay(child) {
			continue
		}
		_, height := ui.intrinsic(child, innerWidth, availableHeight)
		y := child.preferred.Y
		if child == ui.sheetContent(w) {
			height, y = ui.dialogScrollContentHeight(child, innerWidth), contentEnd
		}
		if child == ui.dialogBody(w) {
			height = ui.dialogBodyHeight(child, max(0, innerWidth-2*padding), availableHeight)
			y = dialogBodyTop(headerHeight)
		}
		contentEnd = max(contentEnd, y+height)
	}
	if w.Kind == SheetKind {
		if footer != nil {
			if contentEnd > 0 {
				contentEnd += 16
			}
			contentEnd += 2*padding + footerHeight
		}
		return contentEnd
	}
	height := contentEnd + padding
	if footer != nil {
		if contentEnd > padding {
			height += 16
		}
		height += footerHeight
	}
	return height
}

// modalPanelBounds places a panel. A dialog takes its content's height up to limit.
func modalPanelBounds(w *Widget, viewport Rect, contentHeight, limit float64) Rect {
	width, height := w.Bounds.W, contentHeight
	if w.Kind == AlertDialogKind || w.Kind == DialogKind {
		height += 2
		if w.Kind == DialogKind {
			// An explicit height below wins over the limit.
			height = min(height, limit)
		}
		if w.preferred.H > 0 {
			height = w.preferred.H
		}
		if w.Kind == DialogKind {
			style := flexStyle(w)
			if value, ok := style.Height.resolve(viewport.H); ok {
				height = value
			}
			height = dimensionLimit(height, style.MinHeight, style.MaxHeight, viewport.H)
		}
		return Rect{viewport.X + (viewport.W-width)/2, viewport.Y + (viewport.H-height)/2, width, height}
	}
	side := sheetSide(w)
	if side == SheetLeft || side == SheetRight {
		height = viewport.H
	} else {
		height++
		if w.Sheet.Extent > 0 {
			height = w.Sheet.Extent
		}
		height = min(height, viewport.H)
	}
	bounds := Rect{viewport.X, viewport.Y, width, height}
	if side == SheetRight {
		bounds.X += viewport.W - width
	}
	if side == SheetBottom {
		bounds.Y += viewport.H - height
	}
	return bounds
}

func (ui *UI) layoutModalPanel(w *Widget, viewport Rect) {
	if viewport.W <= 0 || viewport.H <= 0 {
		return
	}
	w.Bounds.W = modalPanelWidth(w, viewport)
	innerWidth, _ := modalInnerSize(w)
	footer := ui.modalFooter(w)
	footerHeight := ui.measureModalFooter(w, footer, max(0, innerWidth-2*modalPadding(w)), viewport.H)
	contentHeight := ui.modalContentHeight(w, footer, footerHeight, viewport.H)
	w.Bounds = modalPanelBounds(w, viewport, contentHeight, ui.dialogHeightLimit(w, viewport, contentHeight+2))
	innerWidth, innerHeight := modalInnerSize(w)
	for _, child := range ui.children(w.ID) {
		if child == footer || child.Kind == dialogCloseKind {
			continue
		}
		if child == ui.dialogBody(w) {
			ui.layoutDialogBody(w, child, footer, footerHeight)
			continue
		}
		if child == ui.sheetContent(w) {
			ui.layoutSheetContent(w, child, footer, footerHeight)
			continue
		}
		ui.layoutRoot(child, Rect{W: innerWidth, H: innerHeight}, false)
	}
	if footer != nil {
		ui.layoutModalFooter(w, footer, footerHeight)
	}
	if close := ui.byID[w.ID+"::close"]; close != nil {
		close.Bounds = Rect{innerWidth - 32, 16, 16, 16}
	}
}

func (ui *UI) layoutModalFooter(w, footer *Widget, height float64) {
	padding := modalPadding(w)
	width, innerHeight := modalInnerSize(w)
	style, original := ui.modalFooterStyle(w, footer), footer.Flex
	footer.Flex = &style
	footer.Bounds = Rect{padding, max(padding, innerHeight-padding-height), max(0, width-2*padding), height}
	if w.Kind == AlertDialogKind && w.AlertDialog.Small {
		ui.layoutSmallAlertFooter(footer)
	} else {
		ui.layoutFlex(footer)
	}
	footer.Flex = original
}

func (ui *UI) layoutSmallAlertFooter(footer *Widget) {
	// The compact footer is a two-column CSS grid, including when it contains
	// additional controls: later controls flow onto subsequent rows.
	children := ui.children(footer.ID)
	columnWidth := max(0, (footer.Bounds.W-8)/2)
	y, rowHeight, column := 0., 0., 0
	for _, child := range children {
		if child.Hidden || isOverlay(child) {
			continue
		}
		_, height := ui.intrinsic(child, columnWidth, footer.Bounds.H)
		child.Bounds = Rect{float64(column) * (columnWidth + 8), y, columnWidth, height}
		if child.Kind == FlexKind {
			ui.layoutFlex(child)
		}
		rowHeight = max(rowHeight, height)
		column++
		if column == 2 {
			y += rowHeight + 8
			rowHeight, column = 0, 0
		}
	}
}

func (ui *UI) modalViewport(r *Renderer) Rect {
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		return ui.Viewport
	}
	return Rect{W: float64(r.width) / r.scale, H: float64(r.height) / r.scale}
}

func (ui *UI) drawModalPanel(r *Renderer, w *Widget) {
	if w.component != nil && w.component.paint != nil {
		w.component.paint(r, w, ui.worldBounds(w))
		return
	}
	if ui.presentationTransform(w).identity() {
		ui.drawScrim(r)
	}
	ui.drawModalPanelContent(r, w)
}

func (ui *UI) drawModalPanelContent(r *Renderer, w *Widget) {
	b := ui.worldBounds(w)
	if !ui.drawPanelSurface(r, w, b) {
		ui.drawPanel(r, w, b, func() { ui.paintModalPanel(r, w, b) })
	}
	ui.drawModalHeader(r, w, b)
	ui.drawTree(r, w.ID)
}

// paintModalPanel draws the backing of a modal panel, from the skin if it has one.
func (ui *UI) paintModalPanel(r *Renderer, w *Widget, b Rect) {
	if ui.skinSurface(r, &SurfacePaint{Kind: SurfaceModalPanel, Bounds: b, Owner: w.Kind, Side: sheetSide(w)}) {
		return
	}
	if w.Kind == AlertDialogKind || w.Kind == DialogKind {
		r.largeShadow(b, r.Theme.Corner(RadiusLG))
		r.box(b, r.Theme.Corner(RadiusLG), r.Theme.Background, r.Theme.Border)
		return
	}
	r.modalPanelShadow(b, 0)
	r.Fill(b, 0, r.Theme.Background)
	border := Rect{b.X, b.Y, b.W, 1}
	switch sheetSide(w) {
	case SheetLeft:
		border = Rect{b.X + b.W - 1, b.Y, 1, b.H}
	case SheetRight:
		border = Rect{b.X, b.Y, 1, b.H}
	case SheetTop:
		border.Y += b.H - 1
	}
	r.Fill(border, 0, r.Theme.Border)
}

// modalPanelShadow follows Tailwind's two shadow-lg layers in paint order.
func (r *Renderer) modalPanelShadow(b Rect, radius float64) {
	r.shadowClip(b, radius, true, func() {
		c := alpha(rgb(0), .1)
		r.shadow(Rect{b.X + 4, b.Y + 8, b.W - 8, b.H - 8}, max(0, radius-4), 6, c)
		r.shadow(Rect{b.X + 3, b.Y + 13, b.W - 6, b.H - 6}, max(0, radius-3), 15, c)
	})
}

func (ui *UI) drawModalHeader(r *Renderer, w *Widget, b Rect) {
	innerWidth, _ := modalInnerSize(w)
	x, y := modalBorderOffset(w)
	size, lineHeight, padding, gap := modalHeaderMetrics(w)
	centered := ui.Viewport.W < 640 || w.AlertDialog != nil && w.AlertDialog.Small
	if w.Kind == SheetKind {
		centered = false
	}
	x, y = b.X+x+padding, b.Y+y+padding
	title, description, _ := ui.modalHeader(w, innerWidth)
	width := max(0, innerWidth-2*padding)
	for _, line := range title {
		titleY := y
		if w.Kind == AlertDialogKind {
			// The 18px font's CSS baseline in a 28px line box is one pixel
			// above the generic font-metric centring used by Renderer.Text.
			titleY--
		}
		r.Text(Rect{x, titleY, width, lineHeight}, line, size, 600, r.Theme.Foreground, centered)
		y += lineHeight
	}
	if len(title) > 0 && len(description) > 0 {
		y += gap
	}
	for _, line := range description {
		r.Text(Rect{x, y, width, 20}, line, 14, 400, r.Theme.MutedForeground, centered)
		y += 20
	}
}
