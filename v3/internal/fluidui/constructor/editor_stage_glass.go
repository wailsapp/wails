package constructor

import (
	"math"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The stage bar's highlight is one pane of glass that travels between the tabs, over their
// names, so they bend as it passes. Its two edges are separate springs, the leading one the
// quicker: it stretches as it sets off and gathers itself as it arrives.
const (
	stageGlass = "editor:stage-glass"

	stagePillLead    = 300. // the edge going first
	stagePillTrail   = 170. // the edge following
	stagePillDamp    = 1.45 // of what would stop it dead, less, so that it wobbles to rest
	stagePillSwell   = .28  // how much taller it is at speed: it lifts off the bar as a drop
	stagePillStep    = 1. / 240
	stagePillLongest = 1. / 20
)

// stagePill is where the highlight is.
type stagePill struct {
	left, right, leftSpeed, rightSpeed float64

	heading stage
	moving  bool
	last    time.Time
}

func (e *Editor) stagePillGoal() (fluidui.Rect, bool) {
	w := e.widgets[stageID(e.stage)]
	if w == nil || w.Hidden || w.Bounds.W <= 0 {
		return fluidui.Rect{}, false
	}
	return w.Bounds, true
}

// tickStagePill moves the highlight, and reports whether it did. Layout moves it at once:
// only a change of stage is a journey.
func (e *Editor) tickStagePill(now time.Time) bool {
	goal, ok := e.stagePillGoal()
	if !ok {
		e.pill = stagePill{}
		return false
	}
	p := &e.pill
	if p.heading == "" || e.UI.ReducedMotion {
		*p = stagePill{left: goal.X, right: goal.X + goal.W, heading: e.stage}
		return false
	}
	if p.heading != e.stage {
		p.heading, p.moving, p.last = e.stage, true, now
	}
	if !p.moving {
		p.left, p.right = goal.X, goal.X+goal.W
		return false
	}
	leftEdge, rightEdge := stagePillLead, stagePillTrail
	if goal.X > p.left {
		leftEdge, rightEdge = stagePillTrail, stagePillLead
	}
	elapsed := min(now.Sub(p.last).Seconds(), stagePillLongest)
	p.last = now
	for ; elapsed > 0; elapsed -= stagePillStep {
		spring(&p.left, &p.leftSpeed, goal.X, leftEdge)
		spring(&p.right, &p.rightSpeed, goal.X+goal.W, rightEdge)
	}
	if math.Abs(p.left-goal.X)+math.Abs(p.right-goal.X-goal.W) < .1 && math.Abs(p.leftSpeed)+math.Abs(p.rightSpeed) < 4 {
		*p = stagePill{left: goal.X, right: goal.X + goal.W, heading: e.stage}
	}
	return true
}

func spring(at, speed *float64, goal, stiffness float64) {
	*speed += (stiffness*(goal-*at) - stagePillDamp*math.Sqrt(stiffness)**speed) * stagePillStep
	*at += *speed * stagePillStep
}

// stagePillBounds is the highlight now, which swells with speed.
func (e *Editor) stagePillBounds() (fluidui.Rect, float64) {
	goal, ok := e.stagePillGoal()
	if !ok || e.pill.right <= e.pill.left {
		return goal, 0
	}
	haste := min(1, (math.Abs(e.pill.leftSpeed)+math.Abs(e.pill.rightSpeed))/900)
	height := goal.H * (1 + stagePillSwell*haste)
	return fluidui.Rect{X: e.pill.left, Y: goal.Y + (goal.H-height)/2, W: e.pill.right - e.pill.left, H: height}, haste
}

// stageCovered is how much of a tab the highlight is over, for the tab's ink to follow.
func (e *Editor) stageCovered(b fluidui.Rect) float64 {
	pill, _ := e.stagePillBounds()
	if b.W <= 0 {
		return 0
	}
	return max(0, min(b.X+b.W, pill.X+pill.W)-max(b.X, pill.X)) / b.W
}

// paintStagePill is the highlight for a renderer with no glass, under the names.
func (e *Editor) paintStagePill(r *fluidui.Renderer) {
	if r.GlassAvailable() {
		return
	}
	pill, _ := e.stagePillBounds()
	corner := r.Theme.Corner(fluidui.RadiusMD)
	e.sheen(r, pill, corner, r.Theme.Card, .06)
	r.Border(pill, corner, 1, mixInk(r.Theme.Ring, r.Theme.Border, .5))
}

// paintStageGlass comes after the tabs, because glass bends what was painted before it.
func (e *Editor) paintStageGlass(r *fluidui.Renderer, _ fluidui.Rect) {
	if e.start != nil || !r.GlassAvailable() || !e.stagesAvailable() {
		return
	}
	pill, haste := e.stagePillBounds()
	if pill.W <= 0 {
		return
	}
	tint := withAlpha(r.Theme.Card, 56)
	if r.Theme.Dark {
		tint = withAlpha(r.Theme.Foreground, 22)
	}
	// At rest it is a calm pane with a lit edge. Moving, the same squircle is a drop, thick
	// enough to bend the names at its rim and enlarge those inside it. The rim is no wider
	// than the corner, whose curve it follows: wider, and it creases along the diagonals.
	saturation, frost, magnify := 1.15, .0, .16*haste
	corner := r.Theme.Corner(fluidui.RadiusMD)
	radius := corner * (1 + .9*haste)
	bevel := min(radius, 3+8*haste)
	way := 1.
	if e.pill.leftSpeed < 0 {
		way = -1
	}
	r.LiquidGlass(pill, fluidui.GlassOptions{Variant: fluidui.GlassClear, Radius: radius, Thickness: 1.5 + 6.5*haste, BevelRadius: bevel, Tint: tint, Saturation: &saturation, Frost: &frost, Magnify: &magnify,
		Interaction: fluidui.GlassInteraction{X: way * haste, Y: -.4, Hovered: true}})
	if e.branded() {
		r.Border(pill, radius, 1, faint(walesViolet, .55)) // a quiet edge of the brand's violet
	}
}
