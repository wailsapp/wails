package fluidui

import (
	"fmt"
	"time"
)

const HoverCardKind Kind = "hover-card"

type HoverCardSide string

const (
	HoverBottom HoverCardSide = "bottom"
	HoverTop    HoverCardSide = "top"
	HoverLeft   HoverCardSide = "left"
	HoverRight  HoverCardSide = "right"
)

type HoverCardAlign string

const (
	HoverCenter HoverCardAlign = "center"
	HoverStart  HoverCardAlign = "start"
	HoverEnd    HoverCardAlign = "end"
)

// HoverCardOptions attaches a nonmodal preview to an existing widget. Nil delays
// use Radix's 700ms open and 300ms close defaults; a pointer to zero is immediate.
// Nil SideOffset is 4px. Side and Align default to bottom/center. Bounds.W defaults
// to 256px and Bounds.H is content-derived. Parent defaults to the anchor's parent,
// preserving modal ownership while the card itself escapes ancestor clipping.
// Text/Content form a selectable title/body. Arbitrary child widgets are supported
// but, like Radix HoverCard, are excluded from sequential Tab navigation.
//
// Manual is for a card a person asks for: the pointer and focus on the anchor do
// nothing, and it opens and closes through OpenHoverCard and CloseHoverCard. It stays
// nonmodal, so a press outside it and Escape still close it, and the press goes on to
// what it landed on. AlignOffset moves the card along the anchor's edge.
type HoverCardOptions struct {
	AnchorID                  string
	Side                      HoverCardSide
	Align                     HoverCardAlign
	SideOffset                *float64
	AlignOffset               float64
	OpenDelay, CloseDelay     *time.Duration
	CollisionPadding          float64
	Manual                    bool
	opening, closing          bool
	openAt, closeAt, lastTime float64
	pointerRegion             int
	anchorFocused             bool
	dismissed, pointerDown    bool
	selecting, hasSelection   bool
	selectionAnchor, caret    int
	text                      hoverCardText
}

func (ui *UI) validateHoverCard(w *Widget) error {
	if w.HoverCard == nil || w.HoverCard.AnchorID == "" || ui.byID[w.HoverCard.AnchorID] == nil {
		return fmt.Errorf("hover card requires an existing anchor")
	}
	c := w.HoverCard
	if c.AnchorID == w.ID {
		return fmt.Errorf("hover card cannot anchor to itself")
	}
	if err := validatePopupPosition(c.placement(), w.Bounds); err != nil {
		return fmt.Errorf("hover card: %w", err)
	}
	for _, delay := range []*time.Duration{c.OpenDelay, c.CloseDelay} {
		if delay != nil && *delay < 0 {
			return fmt.Errorf("hover card delays must be nonnegative")
		}
	}
	return nil
}

func (ui *UI) initHoverCard(w *Widget) {
	if w.Parent == "" {
		w.Parent = ui.byID[w.HoverCard.AnchorID].Parent
	}
	ui.hasFlex = true
	ui.layoutHoverCard(w)
}

func (ui *UI) hoverCard(id string) (*Widget, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != HoverCardKind {
		return nil, fmt.Errorf("%q is not a hover card", id)
	}
	return w, nil
}

// OpenHoverCard opens immediately without moving focus or interrupting a pointer
// gesture. Use pointer/focus events and StepHoverCards for the configured delays.
func (ui *UI) OpenHoverCard(id string) error {
	w, err := ui.hoverCard(id)
	if err != nil {
		return err
	}
	if !ui.hoverCardAvailable(w) {
		return fmt.Errorf("hover card %q is unavailable", id)
	}
	c := w.HoverCard
	c.opening, c.closing, c.dismissed = false, false, false
	ui.layoutHoverCard(w)
	if w.Open {
		return nil
	}
	// There is no Radix FocusScope around a HoverCard. Closing a pointer-focused
	// child clears its focus rather than unexpectedly focusing the trigger.
	w.returnFocus = ""
	ui.targetPresence(w, true)
	w.Open = true
	ui.overlays = append(ui.overlays, id)
	ui.emit(w, OpenChange, true)
	if w.Open && !ui.hoverCardAvailable(w) {
		return ui.CloseOverlay(id)
	}
	return nil
}

// CloseHoverCard dismisses immediately. A stationary pointer/focus does not reopen
// a dismissed preview; leaving and entering the anchor starts a fresh delay.
func (ui *UI) CloseHoverCard(id string) error {
	w, err := ui.hoverCard(id)
	if err != nil {
		return err
	}
	ui.hoverCardClosed(w)
	return ui.CloseOverlay(id)
}

func (ui *UI) hoverCardClosed(w *Widget) {
	if w.Kind != HoverCardKind || w.HoverCard == nil {
		return
	}
	c := w.HoverCard
	c.opening, c.closing, c.pointerDown, c.selecting, c.hasSelection = false, false, false, false, false
	c.selectionAnchor, c.caret, c.dismissed = 0, 0, true
}

func (ui *UI) hoverCardAvailable(w *Widget) bool {
	if w.Hidden || w.Disabled || w.HoverCard == nil {
		return false
	}
	anchor := ui.byID[w.HoverCard.AnchorID]
	if anchor == nil || !ui.available(anchor) {
		return false
	}
	return w.Parent == "" || ui.available(ui.byID[w.Parent])
}

func (ui *UI) inHoverCard(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Kind == HoverCardKind {
			return true
		}
		w = ui.parentOf(w)
	}
	return false
}

func hoverCardDelay(delay *time.Duration, fallback time.Duration) float64 {
	if delay != nil {
		return max(0, delay.Seconds())
	}
	return fallback.Seconds()
}

func (c *HoverCardOptions) requestOpen(now float64) {
	if c.Manual {
		return
	}
	c.closing = false
	if !c.dismissed && !c.opening {
		c.openAt = now + hoverCardDelay(c.OpenDelay, 700*time.Millisecond)
		c.opening = true
	}
}

func (c *HoverCardOptions) requestClose(now float64) {
	if c.Manual {
		return
	}
	c.opening = false
	if !c.hasSelection && !c.pointerDown {
		c.closeAt = now + hoverCardDelay(c.CloseDelay, 300*time.Millisecond)
		c.closing = true
	}
}

// StepHoverCards advances delayed open/close operations using AnimationTime in
// seconds. The native adapter advances this clock; headless callers set it directly.
func (ui *UI) StepHoverCards() bool {
	return ui.stepHoverCards()
}

// Report each card's transition, including cards underneath another overlay.
// Comparing only the top overlay misses their delayed close and leaves cached
// frames showing a card that no longer participates in input handling.
func (ui *UI) stepHoverCards() bool {
	now := ui.AnimationTime
	if !finite(now) || now < 0 {
		return false
	}
	changed := false
	for _, w := range ui.widgets {
		if w.Kind != HoverCardKind {
			continue
		}
		wasOpen := w.Open
		c := w.HoverCard
		if !ui.hoverCardAvailable(w) {
			c.opening, c.closing = false, false
			if w.Open {
				_ = ui.CloseHoverCard(w.ID)
			}
			changed = changed || w.Open != wasOpen
			continue
		}
		if now < c.lastTime {
			c.openAt += now - c.lastTime
			c.closeAt += now - c.lastTime
		}
		c.lastTime = now
		region := ui.hoverCardPointerRegion(w)
		if region != c.pointerRegion {
			c.dismissed = false
			if c.pointerRegion != 0 {
				c.requestClose(now)
			}
			if region != 0 {
				c.requestOpen(now)
			}
			c.pointerRegion = region
		}
		focused := ui.descendant(ui.byID[ui.focused], c.AnchorID)
		if focused != c.anchorFocused {
			c.dismissed = false
			if focused {
				c.requestOpen(now)
			} else {
				c.requestClose(now)
			}
			c.anchorFocused = focused
		}
		if c.opening && now >= c.openAt {
			_ = ui.OpenHoverCard(w.ID)
		}
		if c.closing && now >= c.closeAt {
			_ = ui.CloseHoverCard(w.ID)
		}
		changed = changed || w.Open != wasOpen
	}
	return changed
}

func (ui *UI) hoverCardPointerRegion(w *Widget) int {
	if !ui.hasPointer {
		return 0
	}
	x, y := ui.pointerX, ui.pointerY
	if top := ui.topOverlay(); top != nil && top != w && !ui.descendant(top, w.ID) && !ui.descendant(w, top.ID) && ui.containsPoint(top, x, y) {
		return 0
	}
	if w.Open && ui.containsPoint(w, x, y) {
		return 2
	}
	anchor := ui.byID[w.HoverCard.AnchorID]
	if !ui.containsPoint(anchor, x, y) || !ui.pointVisible(anchor, x, y) {
		return 0
	}
	if top := ui.topOverlay(); top != nil && top != w && !ui.descendant(anchor, top.ID) && ui.containsPoint(top, x, y) {
		return 0
	}
	return 1
}

func (ui *UI) hoverCardFocusChanged() { ui.StepHoverCards() }

func (ui *UI) hoverCardPointerMove(x, y float64) bool {
	ui.StepHoverCards()
	for _, w := range ui.widgets {
		if w.Kind == HoverCardKind && w.Open && w.HoverCard.selecting {
			w.HoverCard.caret = ui.hoverCardTextIndex(w, x, y)
			return true
		}
	}
	return false
}

func (ui *UI) hoverCardPointerDown(x, y float64) bool {
	// A HoverCard's DismissableLayer leaves outside pointer events enabled.
	// Dismiss the preview, then let the same event reach the underlying control.
	for {
		w := ui.topOverlay()
		if w == nil || w.Kind != HoverCardKind {
			return false
		}
		if !ui.containsPoint(w, x, y) {
			_ = ui.CloseHoverCard(w.ID)
			if ui.topOverlay() == w { // A callback reopened it; do not spin.
				return false
			}
			continue
		}
		c := w.HoverCard
		c.pointerDown, c.hasSelection, c.closing = true, false, false
		c.selectionAnchor, c.caret = 0, 0
		if ui.hoverCardTextContains(w, x, y) {
			c.selectionAnchor = ui.hoverCardTextIndex(w, x, y)
			c.caret, c.selecting = c.selectionAnchor, true
			return true
		}
		return false
	}
}

func (ui *UI) hoverCardPointerUp(x, y float64) bool {
	consumed := false
	for _, w := range ui.widgets {
		if w.Kind != HoverCardKind || !w.Open || !w.HoverCard.pointerDown {
			continue
		}
		c := w.HoverCard
		if c.selecting {
			c.caret = ui.hoverCardTextIndex(w, x, y)
			consumed = true
		}
		c.pointerDown, c.selecting = false, false
		c.hasSelection = c.selectionAnchor != c.caret
		for _, child := range ui.widgets {
			if ui.descendant(child, w.ID) && isTextEditor(child) && ui.SelectedText(child.ID) != "" {
				c.hasSelection = true
			}
		}
		if !c.hasSelection && ui.hoverCardPointerRegion(w) == 0 {
			c.requestClose(ui.AnimationTime)
		}
	}
	return consumed
}

func (ui *UI) cancelHoverCardPointer() {
	for _, w := range ui.widgets {
		if w.Kind == HoverCardKind {
			c := w.HoverCard
			c.opening, c.closing, c.selecting, c.pointerDown = false, false, false, false
		}
	}
}

func (ui *UI) layoutHoverCards() {
	for _, w := range ui.widgets {
		if w.Kind == HoverCardKind {
			ui.layoutHoverCard(w)
		}
	}
}

func (ui *UI) layoutHoverCard(w *Widget) {
	c := w.HoverCard
	anchor := ui.byID[c.AnchorID]
	if anchor == nil {
		return
	}
	width := w.preferred.W
	if width <= 0 {
		width = 256
	}
	w.Bounds.W = width
	ui.prepareHoverCardText(w)
	height := w.preferred.H
	if height <= 0 {
		height = c.text.height + 34
		for _, child := range ui.children(w.ID) {
			if child.Hidden || isOverlay(child) {
				continue
			}
			_, h := ui.intrinsic(child, max(0, width-2), ui.Viewport.H)
			height = max(height, child.preferred.Y+h+17)
		}
	}
	w.Bounds = hoverCardPlacement(ui.screenBounds(anchor), Rect{W: width, H: height}, ui.Viewport, c)
	for _, child := range ui.children(w.ID) {
		ui.layoutRoot(child, Rect{W: max(0, width-2), H: max(0, height-2)}, false)
	}
}

func (c *HoverCardOptions) placement() popupPosition {
	position := popupPosition{side: c.Side, align: c.Align, offset: 4, alignOffset: c.AlignOffset, padding: c.CollisionPadding, collisions: true}
	if c.SideOffset != nil {
		position.offset = *c.SideOffset
	}
	return position
}

func hoverCardPlacement(anchor, content, viewport Rect, c *HoverCardOptions) Rect {
	return popupPlacement(anchor, content, viewport, c.placement())
}

func (ui *UI) drawHoverCard(r *Renderer, w *Widget) {
	font := r.Font + "\x00" + r.fontFile
	if w.HoverCard.text.font != font || w.HoverCard.text.scale != r.scale {
		w.HoverCard.text.font, w.HoverCard.text.scale = font, r.scale
		w.HoverCard.text.lines = nil
		ui.layoutHoverCard(w)
	}
	b := ui.worldBounds(w)
	r.portal(func() {
		if !ui.drawPanelSurface(r, w, b) {
			ui.drawPanel(r, w, b, func() {
				if !ui.skinSurface(r, &SurfacePaint{Kind: SurfaceHoverCard, Bounds: b}) {
					r.mediumShadow(b, r.Theme.Corner(RadiusMD))
					r.box(b, r.Theme.Corner(RadiusMD), r.Theme.Popover, r.Theme.Border)
				}
			})
		}
		r.grayscaleText(func() {
			ui.drawHoverCardText(r, w)
			ui.drawTree(r, w.ID)
		})
	})
}
