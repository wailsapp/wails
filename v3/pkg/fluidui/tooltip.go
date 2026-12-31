package fluidui

import (
	"fmt"
	"time"
)

// TooltipOptions controls an attached tooltip. Defaults match Australis: top,
// centre, zero side offset, and viewport collisions enabled. The measured 10px
// arrow is added to SideOffset. Start/end follow the trigger's text direction.
// Explicit positive TooltipBounds width and height retain manual placement.
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}

// TooltipTiming configures all attached tooltips in a UI. OpenDelay defaults to
// zero (Australis). NewUI uses a 300ms SkipDelay: after a tooltip closes, hovering
// another trigger within that interval opens immediately. Zero disables skipping.
// Keyboard focus always opens immediately. Negative durations act as zero.
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}

func (c TooltipOptions) placement(direction Direction) popupPosition {
	position := popupPosition{side: c.Side, align: c.Align, offset: c.SideOffset + 10,
		alignOffset: c.AlignOffset, padding: c.CollisionPadding, collisions: !c.DisableCollisions}
	if position.side == "" {
		position.side = TooltipTop
	}
	return position.logical(direction)
}

func validateTooltip(w *Widget) error {
	if w.TooltipOptions == nil {
		return nil
	}
	if delay := w.TooltipOptions.OpenDelay; delay != nil && *delay < 0 {
		return fmt.Errorf("tooltip open delay must be nonnegative")
	}
	if !finite(w.TooltipOptions.MaxWidth) || w.TooltipOptions.MaxWidth < 0 {
		return fmt.Errorf("tooltip maximum width must be finite and nonnegative")
	}
	return validatePopupPosition(w.TooltipOptions.placement(LeftToRight), w.TooltipBounds)
}

func (ui *UI) tooltipScroll(parent *Widget) {
	// Focus reveal scrolls before its tooltip has appeared. Only dismiss an
	// already displayed tooltip, so the newly focused control can still open one.
	if owner := ui.tooltipOwner(); owner != nil && owner.ID == ui.shownTooltip && ui.descendant(owner, parent.ID) {
		ui.dismissTooltip(owner)
	}
}

func (ui *UI) dismissTooltip(owner *Widget) {
	if owner != nil && owner.ID == ui.keyboardTooltipFocus {
		ui.keyboardTooltipFocus = ""
	}
	if owner != nil && (owner.Tooltip != "" || ui.tooltipContent(owner) != nil) {
		ui.dismissedTooltip = owner.ID
		if owner.ID == ui.tooltip.owner || owner.ID == ui.tooltip.pending {
			ui.closeTooltip()
		}
	}
}

// The upstream arrow is a 10px rounded square rotated 45 degrees. Its centre
// sits 2px inside the content edge after the CSS translate/rotation transforms.

func (ui *UI) suppressTooltips() {
	ui.closeTooltip()
	ui.tooltip.skipUntil = 0
	ui.tooltipBlockedUntil = ui.AnimationTime + tooltipHoverDelay
}

func (ui *UI) tooltipsSuppressed() bool {
	if ui.selectMenu != nil || (ui.pointerPressed && !ui.tooltipPointerPressed) || !finite(ui.AnimationTime) || ui.AnimationTime < ui.tooltipBlockedUntil {
		return true
	}
	for _, area := range ui.widgets {
		if area.Kind == ScrollAreaKind && scrollMoving(area) {
			return true
		}
	}
	return false
}

const tooltipHoverDelay = .7

func (ui *UI) StepTooltips() bool { return ui.stepTooltips() }
func (ui *UI) tooltipFocusChanged() {
	w := ui.byID[ui.focused]
	if !ui.focusVisible || !ui.tooltipAvailable(w) {
		return
	}
	// Focus moved by code opens no tooltip, unless it returns to the control
	// whose tooltip the keyboard opened (one rebuilt under the focus).
	if ui.quietFocusTooltip && w.ID != ui.keyboardTooltipFocus {
		return
	}
	ui.requestTooltip(w, true)
	ui.keyboardTooltipFocus = w.ID
}
func (ui *UI) tooltipPointerUp(x, y float64) bool {
	consumed := ui.tooltipPointerPressed
	ui.tooltipPointerPressed = false
	if consumed {
		ui.pointerPressed = false
		ui.outsidePointer = false
		ui.pointerX, ui.pointerY = x, y
	}
	return consumed
}

type TooltipSide = HoverCardSide
type TooltipAlign = HoverCardAlign
