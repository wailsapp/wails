package fluidui

import (
	"fmt"
	"math"
)

// ScrollBehavior selects how discrete wheel, keyboard and programmatic targets
// move. Precise gestures always track their logical pixel deltas directly.
type ScrollBehavior uint8

const (
	ScrollSmooth ScrollBehavior = iota
	ScrollInstant
)

// ScrollElasticity controls resistance outside a scroll area's content bounds.
type ScrollElasticity uint8

const (
	ScrollElasticAutomatic ScrollElasticity = iota
	ScrollElasticNone
	ScrollElasticAllowed
)

// ScrollAreaOptions configures ScrollAreaKind. Nil selects smooth motion and
// automatic elasticity. Instant also removes spring/easing animation for reduced
// motion; direct pulls and explicit refresh holds remain available.
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}

// ScrollPhase marks a physical gesture. ScrollDelta is for wheel devices which
// lack phases; a short idle period ends their sequence. End and Cancel can carry
// zero deltas. Momentum must be flagged so its tail cannot trigger refresh.
type ScrollPhase uint8

const (
	ScrollDelta ScrollPhase = iota
	ScrollBegin
	ScrollUpdate
	ScrollEnd
	ScrollCancel
)

type ScrollInput struct {
	X, Y, DeltaX, DeltaY float64
	Phase                ScrollPhase
	Precise, Momentum    bool
	// Modifiers are the keys held. A pan and zoom surface takes Control or Meta to mean
	// zoom, which is also how Windows reports a touchpad's pinch.
	Modifiers Modifiers
}

// PullState accompanies Pull and Refresh events. Progress saturates at one;
// Distance is the visible downward displacement at the top edge. Refresh fires
// once when an armed user gesture ends, and stays held until FinishRefresh.
type PullState struct {
	Distance, Progress float64
	Armed, Refreshing  bool
}

// ScrollState separates bounded content offsets from temporary visual motion.
// Negative Overscroll.Y moves children down at the top edge. Bounds and hit
// testing include it. Velocity is the bounded scroll animation's pixels/second.
type ScrollState struct {
	Offset, Overscroll, Velocity ScrollOffset
	Pull                         PullState
	Active                       bool
}

type scrollAxis struct {
	target, velocity                    float64
	over, overVelocity, overTarget, raw float64
}

type scrollMotion struct {
	x, y                                  scrollAxis
	touching, momentumBlocked, refreshing bool
	idle                                  float64
	published                             PullState
	visual                                ScrollOffset
}

type scrollGesture struct {
	owner    string
	target   *Widget
	x, y     float64
	control  *scrollControl
	unphased bool
	idle     float64
	blocked  bool
	// The axis it keeps to, once it has travelled far enough to say.
	travelX, travelY    float64
	latched, horizontal bool
}

const (
	scrollWheelIdle = .14
	// scrollAxisSlop is how far a gesture travels before its axis is latched, so that the
	// first sample's jitter does not decide a whole swipe.
	scrollAxisSlop = 4.
)

// keepAxis reduces a delta to one axis. Until the gesture has latched that is whichever
// is larger in this sample, a tie being vertical, as in AppKit's predominant axis filter.
// AppKit goes on deciding sample by sample; here the gesture's first few points decide
// it until the gesture ends, and momentum belongs to the gesture. A wheel is the exception:
// one turn wholly along the other axis is Shift pressed or released, not drift.
func (g *scrollGesture) keepAxis(in ScrollInput) ScrollInput {
	if g.latched && g.unphased && (g.horizontal && in.DeltaX == 0 && in.DeltaY != 0 || !g.horizontal && in.DeltaY == 0 && in.DeltaX != 0) {
		g.horizontal = !g.horizontal
	}
	horizontal := g.horizontal
	if !g.latched {
		g.travelX += math.Abs(in.DeltaX)
		g.travelY += math.Abs(in.DeltaY)
		horizontal = math.Abs(in.DeltaX) > math.Abs(in.DeltaY)
		if max(g.travelX, g.travelY) >= scrollAxisSlop {
			g.latched, g.horizontal = true, g.travelX > g.travelY
			horizontal = g.horizontal
		}
	}
	if horizontal {
		in.DeltaY = 0
	} else {
		in.DeltaX = 0
	}
	return in
}

type scrollControl struct {
	widget       *Widget
	menu         *selectMenu
	menuDepth    int
	menuTriggers []int
	popup        *Widget
}

func scrollOptions(w *Widget) ScrollAreaOptions {
	if w.ScrollArea != nil {
		return *w.ScrollArea
	}
	return ScrollAreaOptions{}
}

func refreshThreshold(w *Widget) float64 {
	if v := scrollOptions(w).RefreshThreshold; v > 0 {
		return v
	}
	return 64
}
func refreshHold(w *Widget) float64 {
	if v := scrollOptions(w).RefreshHold; v > 0 {
		return v
	}
	return math.Min(48, refreshThreshold(w)*.75)
}

func validateScrollOptions(w *Widget) error {
	if w.ScrollArea != nil && (!finite(w.ScrollArea.FadeWidth) || w.ScrollArea.FadeWidth < 0 || w.ScrollArea.FadeWidth > 1e4) {
		return fmt.Errorf("invalid scroll fade width")
	}
	o := scrollOptions(w)
	if o.Behavior > ScrollInstant || o.HorizontalElasticity > ScrollElasticAllowed || o.VerticalElasticity > ScrollElasticAllowed {
		return fmt.Errorf("invalid scroll behaviour or elasticity")
	}
	if !finite(o.RefreshThreshold) || !finite(o.RefreshHold) || o.RefreshThreshold < 0 || o.RefreshHold < 0 {
		return fmt.Errorf("refresh threshold and hold must be finite and nonnegative")
	}
	if o.PullToRefresh && o.VerticalElasticity == ScrollElasticNone {
		return fmt.Errorf("pull-to-refresh requires vertical elasticity")
	}
	return nil
}

func (w *Widget) scrollAnimation() *scrollMotion {
	if w.scrollMotion == nil {
		w.scrollMotion = &scrollMotion{x: scrollAxis{target: w.ScrollX}, y: scrollAxis{target: w.ScrollY}, visual: ScrollOffset{w.ScrollX, w.ScrollY}}
	}
	return w.scrollMotion
}

func (ui *UI) scrollLimits(w *Widget) ScrollOffset {
	width, height := ui.scrollExtent(w)
	view := ui.scrollViewport(w)
	return ScrollOffset{math.Max(0, width-view.W), math.Max(0, height-view.H)}
}

func scrollElastic(w *Widget, horizontal bool, limits ScrollOffset) bool {
	o := scrollOptions(w)
	mode, automatic := o.VerticalElasticity, limits.Y > 0 || limits.X == 0 || o.PullToRefresh
	if horizontal {
		mode, automatic = o.HorizontalElasticity, limits.X > 0
	}
	return mode == ScrollElasticAllowed || (mode == ScrollElasticAutomatic && automatic)
}

func rubberLimit(w *Widget, viewport float64) float64 {
	return math.Max(refreshThreshold(w)*2, math.Max(160, math.Min(240, viewport/2)))
}
func rubberDistance(raw, limit float64) float64 {
	if raw == 0 {
		return 0
	}
	return math.Copysign(limit/(1+limit/(math.Abs(raw)*.55)), raw)
}
func rubberRaw(over, limit float64) float64 {
	distance := math.Min(math.Abs(over), limit*.99)
	return math.Copysign(distance*limit/(.55*(limit-distance)), over)
}

// Analytical critically damped spring: identical results at 30/60/120Hz for a
// fixed target, with no Euler integration instability after an interrupted frame.
func scrollSpring(value, velocity, target, elapsed float64) (float64, float64) {
	const omega = 24.
	d := value - target
	j := velocity + omega*d
	decay := math.Exp(-omega * elapsed)
	value, velocity = target+(d+j*elapsed)*decay, (velocity-omega*j*elapsed)*decay
	if math.Abs(value-target) < .015 && math.Abs(velocity) < .1 {
		return target, 0
	}
	return value, velocity
}

func scrollPull(w *Widget) PullState {
	m := w.scrollMotion
	if m == nil || !scrollOptions(w).PullToRefresh {
		return PullState{}
	}
	distance := math.Max(0, -m.y.over)
	return PullState{Distance: distance, Progress: math.Min(1, distance/refreshThreshold(w)), Armed: m.touching && !m.refreshing && distance >= refreshThreshold(w), Refreshing: m.refreshing}
}

func (ui *UI) ScrollState(id string) (ScrollState, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != ScrollAreaKind {
		return ScrollState{}, fmt.Errorf("unknown scroll area %q", id)
	}
	s := ScrollState{Offset: ScrollOffset{w.ScrollX, w.ScrollY}, Pull: scrollPull(w)}
	if m := w.scrollMotion; m != nil {
		s.Overscroll = ScrollOffset{m.x.over, m.y.over}
		s.Velocity = ScrollOffset{m.x.velocity, m.y.velocity}
		s.Active = scrollMoving(w)
	}
	return s, nil
}

func scrollMoving(w *Widget) bool {
	m := w.scrollMotion
	return m != nil && (m.refreshing || m.touching || m.x.target != w.ScrollX || m.y.target != w.ScrollY || m.x.over != m.x.overTarget || m.y.over != m.y.overTarget || m.x.overVelocity != 0 || m.y.overVelocity != 0 || m.x.velocity != 0 || m.y.velocity != 0)
}

func scrollVisualOffset(w *Widget) ScrollOffset {
	p := ScrollOffset{w.ScrollX, w.ScrollY}
	if m := w.scrollMotion; m != nil {
		p.X += m.x.over
		p.Y += m.y.over
	}
	return p
}

func (ui *UI) publishScroll(w *Widget, previous ScrollOffset) {
	m := w.scrollMotion
	visual := scrollVisualOffset(w)
	if previous != (ScrollOffset{w.ScrollX, w.ScrollY}) || (m != nil && m.visual != visual) {
		ui.tooltipScroll(w)
		if m != nil {
			m.visual = visual
		}
		ui.layoutDatePickers()
		ui.layoutComboboxes()
		ui.layoutHoverCards()
		ui.layoutPopovers()
	}
	if previous != (ScrollOffset{w.ScrollX, w.ScrollY}) {
		ui.scrollChanged = true
		ui.emit(w, Scroll, ScrollOffset{w.ScrollX, w.ScrollY})
	}
	if m := w.scrollMotion; m != nil {
		pull := scrollPull(w)
		if pull != m.published {
			m.published = pull
			ui.emit(w, Pull, pull)
		}
	}
}
