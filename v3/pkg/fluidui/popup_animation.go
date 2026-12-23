package fluidui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// PopupAnimation selects how dropdown menus, selects and context menus enter
// and leave. The panel's open amount, from the presence timing, is mapped
// through the animations package: the panel starts from an "entered" pose
// (transparent, offset, scaled or clipped) and animates to its final place. It
// is purely visual: layout and hit testing are unchanged. Exits replay it in
// reverse, and ReducedMotion makes every style immediate.
type PopupAnimation string

const (
	// PopupSlideFade fades in, slides a few pixels away from the trigger and
	// grows slightly: shadcn's own popup entrance. It is the default.
	PopupSlideFade PopupAnimation = "slide-fade"
	// PopupFade changes opacity only.
	PopupFade PopupAnimation = "fade"
	// PopupSlideDown drops (or rises) a longer distance from the trigger while
	// fading in.
	PopupSlideDown PopupAnimation = "slide-down"
	// PopupScale grows from the edge nearest the trigger while fading in.
	PopupScale PopupAnimation = "scale"
	// PopupReveal unrolls the panel from the trigger's edge with a soft wipe.
	PopupReveal PopupAnimation = "reveal"
	// PopupNone shows and hides the panel instantly.
	PopupNone PopupAnimation = "none"
)

// PopupAnimations lists the styles in presentation order.
func PopupAnimations() []PopupAnimation {
	return []PopupAnimation{PopupSlideFade, PopupFade, PopupSlideDown, PopupScale, PopupReveal, PopupNone}
}

// Valid reports whether p is a known style (the empty value means the default).
func (p PopupAnimation) Valid() bool {
	if p == "" {
		return true
	}
	for _, known := range PopupAnimations() {
		if p == known {
			return true
		}
	}
	return false
}

// popupSide is where a panel sits relative to its anchor.
type popupSide uint8

const (
	popupBelow popupSide = iota
	popupAbove
	popupRight
	popupLeft
)

// popupStyle resolves a menu owner's style: its own setting, else the motion
// theme's, else the default.
func (ui *UI) popupStyle(w *Widget) PopupAnimation {
	if w != nil && w.PopupAnimation != "" {
		return w.PopupAnimation
	}
	if ui.Motion != nil && ui.Motion.Popup != "" {
		return ui.Motion.Popup
	}
	return PopupSlideFade
}

// popupTransition times a popup's presence; PopupNone is instant.
func (ui *UI) popupTransition(w *Widget) Transition {
	if ui.popupStyle(w) == PopupNone {
		return Transition{}
	}
	return ui.presenceTransition(w)
}

// popupSideFor places a panel relative to its owner (depth 0) or its parent
// panel (submenus).
func (ui *UI) popupSideFor(w *Widget, depth int, box Rect) popupSide {
	menu := ui.selectMenu
	if depth > 0 && menu != nil && depth <= len(menu.levels) {
		parent := ui.menuPanelBounds(depth - 1)
		if box.X < parent.X {
			return popupLeft
		}
		return popupRight
	}
	if menu != nil && menu.context {
		if box.Y+box.H <= menu.anchorY+1 {
			return popupAbove
		}
		return popupBelow
	}
	if w != nil && box.Y+box.H <= ui.worldBounds(w).Y+1 {
		return popupAbove
	}
	return popupBelow
}

// popupEnter is the pose a panel enters from, expressed as animation Props
// that interpolate to identity. towards is the unit vector pointing at the
// anchor; originX/Y (0..1) are the grow origin within the panel.
func popupEnter(style PopupAnimation, side popupSide) (start animations.Props, wipe animations.Wipe) {
	var tx, ty, ox, oy float64 // towards the anchor, and the edge nearest it
	switch side {
	case popupBelow:
		ty, ox, oy = -1, .5, 0
	case popupAbove:
		ty, ox, oy = 1, .5, 1
	case popupRight:
		tx, ox, oy = -1, 0, .15
	case popupLeft:
		tx, ox, oy = 1, 1, .15
	}
	start = animations.NewProps().WithOpacity(0).WithOrigin(ox, oy)
	wipe = animations.Wipe{Shape: animations.WipeRect, Softness: .08}
	switch style {
	case PopupFade:
	case PopupSlideDown:
		start = start.WithTranslate(tx*18, ty*18)
	case PopupScale:
		start = start.WithScale(.85)
	case PopupReveal:
		switch side {
		case popupBelow:
			wipe.Angle = 90
		case popupAbove:
			wipe.Angle = 270
		case popupRight:
			wipe.Angle = 0
		case popupLeft:
			wipe.Angle = 180
		}
		start = start.WithOpacity(.35)
	default: // PopupSlideFade
		start = start.WithTranslate(tx*8, ty*8).WithScale(.96)
	}
	return start, wipe
}

// popupPose maps a panel's open amount (0 hidden, 1 shown) to the composition
// that paints it. The interpolation runs through the animations package.
func popupPose(style PopupAnimation, side popupSide, amount float64) (opacity float64, transform Transform, wipe *animations.Wipe) {
	amount = clamp(amount, 0, 1)
	if style == PopupNone {
		return 1, Transform{}, nil
	}
	start, w := popupEnter(style, side)
	// The end pose keeps the start's grow origin, so the panel scales about the
	// trigger's edge throughout instead of the origin drifting to the centre.
	origin := start.Resolved()
	end := animations.NewProps().WithOrigin(origin.OriginX, origin.OriginY)
	p := animations.Interpolate(start, end, amount).Resolved()
	if style == PopupReveal {
		w.Progress = amount
		return p.Opacity, Transform{}, &w
	}
	// A panel at rest has the zero Transform, which the backend draws directly
	// instead of through an offscreen group.
	if p.X == 0 && p.Y == 0 && p.ScaleX == 1 && p.ScaleY == 1 {
		return p.Opacity, Transform{}, nil
	}
	return p.Opacity, Transform{X: p.X, Y: p.Y, ScaleX: p.ScaleX, ScaleY: p.ScaleY, OriginX: p.OriginX, OriginY: p.OriginY}, nil
}

// PopupPresence reports how open the menu owned by widget id is, from 0 to 1,
// including a menu that is animating closed. ok is false when no menu for id
// is showing. It lets hosts and tests observe popup animation.
func (ui *UI) PopupPresence(id string) (amount float64, ok bool) {
	if menu := ui.selectMenu; menu != nil && menu.owner == id {
		if menu.presence.initialized {
			return menu.presence.value, true
		}
		return 1, true
	}
	for _, e := range ui.menuExits {
		if e.owner == id && !e.sub {
			return e.panel.presence.value, true
		}
	}
	return 0, false
}
