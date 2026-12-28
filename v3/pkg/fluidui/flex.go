package fluidui

import (
	"context"
	"fmt"
	"math"
	"runtime/trace"
)

// Length's zero value is auto. Percent uses values such as Percent(50), not .5.
type Length struct {
	Value float64
	Unit  LengthUnit
}
type LengthUnit uint8

const (
	AutoLength LengthUnit = iota
	PixelLength
	PercentLength
	// TextPixelLength follows the UI accessibility text scale.
	TextPixelLength
)

// TextPx is a logical size multiplied by UI.TextScale during flex layout.
// Use it for text-bearing control heights; Px keeps an intentional fixed size.
func TextPx(value float64) Length { return Length{value, TextPixelLength} }

func Px(value float64) Length      { return Length{value, PixelLength} }
func Percent(value float64) Length { return Length{value, PercentLength} }

type FlexDirection uint8

const (
	Row FlexDirection = iota
	Column
	RowReverse
	ColumnReverse
)

type FlexWrap uint8

const (
	NoWrap FlexWrap = iota
	Wrap
	WrapReverse
)

type FlexJustify uint8

const (
	JustifyStart FlexJustify = iota
	JustifyEnd
	JustifyCenter
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

type FlexAlign uint8

const (
	AlignAuto FlexAlign = iota
	AlignStretch
	AlignStart
	AlignEnd
	AlignCenter
	AlignSpaceBetween
	AlignSpaceAround
	AlignSpaceEvenly
	AlignBaseline
)

type FlexPosition uint8

const (
	InFlow FlexPosition = iota
	Absolute
)

type Edges struct{ Top, Right, Bottom, Left float64 }

func AllEdges(value float64) Edges { return Edges{value, value, value, value} }

type AutoMargins uint8

const (
	AutoTop AutoMargins = 1 << iota
	AutoRight
	AutoBottom
	AutoLeft
)

// FlexStyle supplies both container properties and item properties. FlexKind
// arranges its children; other widget kinds use only item properties. Width and
// Height are border-box lengths. Auto minimum dimensions are zero. Shrink's zero
// value means 1; NoShrink explicitly disables shrinking. No external engine,
// Rust, Cgo or additional native library is used by layout.
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}

func (l Length) resolve(available float64) (float64, bool) {
	switch l.Unit {
	case PixelLength, TextPixelLength:
		return l.Value, true
	case PercentLength:
		if finite(available) {
			return available * l.Value / 100, true
		}
	}
	return 0, false
}

// flexStyle is the style layout uses for w: its own, adjusted for its kind,
// parent, direction and text size.
func flexStyle(w *Widget) FlexStyle {
	var style FlexStyle
	flexStyleInto(w, &style)
	return style
}

// flexStyleInto is flexStyle written over style. FlexStyle is large, so the walk
// over every child builds it where it will be kept rather than copying it there.
func flexStyleInto(w *Widget, style *FlexStyle) {
	if w.Flex != nil {
		*style = *w.Flex
	} else {
		*style = FlexStyle{}
	}
	if (w.Kind == CollapsibleKind || w.Kind == CollapsibleContentKind) && w.Flex == nil {
		style.Direction = Column
	}
	if style.AspectRatio == 0 && w.Kind == ImageKind {
		width, height := w.Image.Size()
		if width > 0 && height > 0 {
			style.AspectRatio = float64(width) / float64(height)
		}
	}
	inputGroupFlexStyle(w, style)
	buttonGroupFlexStyle(w, style)
	tabsFlexStyle(w, style)
	directionFlexStyle(w, style)
	scaleFlexTextLengths(w, style)
}

// absolutelyPositioned reports flexStyle(w).Position == Absolute without building
// the style: nothing that adjusts a style changes its position.
func absolutelyPositioned(w *Widget) bool     { return w.Flex != nil && w.Flex.Position == Absolute }
func horizontal(direction FlexDirection) bool { return direction == Row || direction == RowReverse }
func reversed(direction FlexDirection) bool {
	return direction == RowReverse || direction == ColumnReverse
}
func axisSize(width, height float64, row bool) (float64, float64) {
	if row {
		return width, height
	}
	return height, width
}
func dimensions(main, cross float64, row bool) (float64, float64) { return axisSize(main, cross, row) }
func styleDimensions(s *FlexStyle, row bool) (Length, Length, Length, Length, Length, Length) {
	if row {
		return s.Width, s.Height, s.MinWidth, s.MaxWidth, s.MinHeight, s.MaxHeight
	}
	return s.Height, s.Width, s.MinHeight, s.MaxHeight, s.MinWidth, s.MaxWidth
}
func dimensionLimit(value float64, minimum, maximum Length, available float64) float64 {
	low, _ := minimum.resolve(available)
	high := math.Inf(1)
	if resolved, ok := maximum.resolve(available); ok {
		high = resolved
	}
	return max(low, min(max(0, value), high))
}
func flexPadding(w *Widget, padding Edges) Edges {
	if w.Variant == Outline || w.Kind == InputGroupKind {
		padding.Top++
		padding.Right++
		padding.Bottom++
		padding.Left++
	}
	return padding
}
func flexGaps(s FlexStyle, row bool) (float64, float64) {
	x, y := s.ColumnGap, s.RowGap
	if x == 0 {
		x = s.Gap
	}
	if y == 0 {
		y = s.Gap
	}
	return axisSize(x, y, row)
}
func validateFlex(s *FlexStyle) error {
	if s == nil {
		return nil
	}
	if !finite(s.AspectRatio) || s.AspectRatio < 0 {
		return fmt.Errorf("flex aspect ratio must be finite and nonnegative")
	}
	if s.Direction > ColumnReverse || s.Wrap > WrapReverse || s.Justify > SpaceEvenly || !validItemAlign(s.AlignItems) || !validItemAlign(s.AlignSelf) || s.AlignContent > AlignSpaceEvenly || s.Position > Absolute || s.AutoMargin > 15 {
		return fmt.Errorf("invalid flex enum")
	}
	for _, v := range []float64{s.Gap, s.RowGap, s.ColumnGap, s.Grow, s.Shrink, s.Padding.Top, s.Padding.Right, s.Padding.Bottom, s.Padding.Left} {
		if !finite(v) || v < 0 {
			return fmt.Errorf("flex factors, gaps and padding must be finite and nonnegative")
		}
	}
	for _, v := range []float64{s.Margin.Top, s.Margin.Right, s.Margin.Bottom, s.Margin.Left} {
		if !finite(v) {
			return fmt.Errorf("flex margins must be finite")
		}
	}
	for _, l := range []Length{s.Width, s.Height, s.Basis, s.MinWidth, s.MinHeight, s.MaxWidth, s.MaxHeight} {
		if l.Unit > TextPixelLength || !finite(l.Value) || l.Value < 0 {
			return fmt.Errorf("invalid flex dimension")
		}
	}
	for _, l := range []Length{s.Top, s.Right, s.Bottom, s.Left} {
		if l.Unit > TextPixelLength || !finite(l.Value) {
			return fmt.Errorf("invalid flex inset")
		}
	}
	return nil
}

// Layout computes managed bounds before drawing or handling input. Existing
// absolute-positioned widgets remain unchanged. Flex roots fill the viewport by
// default; a flex root inside a scroll area has an intrinsic content height.
// Other top-level widgets with explicit Flex dimensions or size constraints
// resolve them against the viewport; automatic dimensions use preferred sizes,
// and absolute ones take their offsets from the same insets as a flex child.
// Call Layout again after changing styles, text, visibility or viewport size.
func (ui *UI) Layout(viewport Rect) error {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.layout").End()
	}
	wasInLayout, wasLayoutSnap := ui.inLayout, ui.layoutSnap
	outerViewport := ui.Viewport
	ui.inLayout = true
	ui.layoutSnap = viewport != ui.effectsViewport
	defer func() {
		ui.inLayout, ui.layoutSnap = wasInLayout, wasLayoutSnap
		if wasInLayout {
			ui.Viewport = outerViewport
		}
	}()
	ui.prepareInputGroups()
	ui.prepareButtonGroups()
	ui.preparePaginations()
	for _, v := range []float64{viewport.X, viewport.Y, viewport.W, viewport.H} {
		if !finite(v) {
			return fmt.Errorf("layout viewport must be finite")
		}
	}
	if viewport.W <= 0 || viewport.H <= 0 {
		return fmt.Errorf("layout viewport must have positive dimensions")
	}
	for _, w := range ui.widgets {
		if err := validateGrid(w); err != nil {
			return err
		}
		if err := validateFlex(w.Flex); err != nil {
			return fmt.Errorf("%s: %w", w.ID, err)
		}
		if w.Kind == ResizableKind {
			if err := ui.validateResizableLayout(w); err != nil {
				return err
			}
		}
	}
	oldMenuBounds := Rect{}
	if ui.selectMenu != nil {
		oldMenuBounds = ui.selectBounds(ui.byID[ui.selectMenu.owner])
	}
	ui.Viewport = viewport
	ui.componentLayout(false)
	var anchors []resizeScrollAnchor
	ui.withChildIndex(func() {
		if ui.layoutSnap {
			anchors = ui.captureResizeScrollAnchors()
		}
		previousCache, previousScratch := ui.flexMeasureCache, ui.flexScratch
		var scratch flexItemScratch
		ui.flexMeasureCache = flexMeasureCaches.Get().(map[flexMeasureKey]ElementSize)
		ui.flexScratch = &scratch
		defer func() {
			scratch.release()
			releaseFlexMeasureCache(ui.flexMeasureCache)
			ui.flexScratch, ui.flexMeasureCache = previousScratch, previousCache
		}()
		for _, w := range ui.children("") {
			ui.layoutRoot(w, viewport, true)
		}
	})
	for _, w := range ui.widgets {
		if w.Kind == ScrollAreaKind {
			ui.clampScroll(w)
		}
		if w.Kind == DialogKind && !isModalPanel(w) && !w.HideClose {
			if close := ui.byID[w.ID+"::close"]; close != nil {
				close.Bounds.X = w.Bounds.W - 34
			}
		}
	}
	// Reflow preserves the user's scroll position. Revealing keyboard focus
	// belongs to focus navigation, not repeated layout or window resizing.
	if ui.selectMenu != nil && oldMenuBounds != ui.selectBounds(ui.byID[ui.selectMenu.owner]) {
		ui.revealSelectOption()
	}
	ui.layoutDatePickers()
	ui.layoutCommands()
	ui.layoutComboboxes()
	ui.layoutHoverCards()
	ui.layoutPopovers()
	ui.componentLayout(true)
	ui.restoreResizeScrollAnchors(anchors)
	ui.stepLayoutEffects()
	ui.effectsViewport = viewport
	ui.reconcileCarouselLayout()
	ui.publishWindowDrag()
	return nil
}

func (ui *UI) layoutRoot(w *Widget, available Rect, fill bool) {
	if ui.skipLayout(w) || anchoredPopover(w) || w.Kind == tooltipContentKind {
		return
	}
	if w.Kind == HoverCardKind {
		ui.layoutHoverCard(w)
		return
	}
	if isModalPanel(w) {
		ui.layoutModalPanel(w, ui.Viewport)
		return
	}
	// A top-level leaf or non-flex container can opt into viewport sizing too.
	// Descendants keep the allocation supplied by their owning container.
	if w.Parent == "" && explicitFlexSize(w.Flex) && !isFlexContainer(w) && w.custom == nil {
		if w.Flex.Position == Absolute {
			ui.placeAbsolute(w, &Widget{Bounds: Rect{W: available.W, H: available.H}})
			w.Bounds.X += available.X
			w.Bounds.Y += available.Y
		} else {
			width, height := ui.intrinsic(w, available.W, available.H)
			w.Bounds = Rect{available.X + w.preferred.X, available.Y + w.preferred.Y, width, height}
		}
	}
	if w.Kind == ResizableKind {
		ui.layoutResizable(w)
		return
	}
	if w.Kind == CalendarKind {
		ui.positionCalendarNavigation(w)
		return
	}
	if w.Kind == CarouselKind {
		ui.layoutCarousel(w)
		return
	}
	if isFlexContainer(w) {
		width, height := ui.intrinsic(w, available.W, available.H)
		s := flexStyle(w)
		if fill && w.Kind != ButtonGroupKind && w.Kind != InputGroupKind {
			if s.Width.Unit == AutoLength {
				width = available.W
			}
			if s.Height.Unit == AutoLength {
				height = available.H
			}
		}
		width = dimensionLimit(width, s.MinWidth, s.MaxWidth, available.W)
		height = dimensionLimit(height, s.MinHeight, s.MaxHeight, available.H)
		w.Bounds = Rect{available.X + w.preferred.X, available.Y + w.preferred.Y, width, height}
		ui.layoutFlex(w)
		return
	}
	ui.layoutCustomRoot(w, available)
	view := Rect{W: w.Bounds.W, H: w.Bounds.H}
	if w.Kind == ScrollAreaKind {
		view.W -= 2 * scrollInset(w)
		view.H -= 2 * scrollInset(w)
	}
	for _, child := range ui.children(w.ID) {
		ui.layoutRoot(child, view, false)
	}
}

func explicitFlexSize(s *FlexStyle) bool {
	return s != nil && (s.Width.Unit != AutoLength || s.Height.Unit != AutoLength ||
		s.MinWidth.Unit != AutoLength || s.MaxWidth.Unit != AutoLength ||
		s.MinHeight.Unit != AutoLength || s.MaxHeight.Unit != AutoLength || s.AspectRatio != 0)
}

func (ui *UI) paintChildren(parent string) []*Widget {
	return ui.orderPaintChildren(parent, ui.children(parent))
}
