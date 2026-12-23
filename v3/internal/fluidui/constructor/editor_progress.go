package constructor

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	progressHeight = 2.
	progressPeriod = 1.4 // seconds for the comet to cross the bar
	progressLength = .28 // of the bar
	progressWipe   = .18 // seconds for the line to fill it, when something finishes
	progressFade   = .42 // seconds after that for it to go
	progressSlices = 16  // how many steps the comet's tail fades in
)

// progressEnd is how a command came out, which the bar says once.
type progressEnd int

const (
	progressNone progressEnd = iota // stopped, or it ended with nothing to say
	progressGood
	progressBad
)

// topProgress is the line along the foot of the top bar: a comet while something is
// being made, as the logo draws itself, then filling the bar once when it is done. It is
// painted, so it takes nothing from input, and it asks for frames only while it moves.
type topProgress struct {
	busy  bool
	since time.Time // when the comet set off
	ended time.Time // when it finished
	end   progressEnd
	from  float64 // where the comet's head was when it finished, along the bar
}

// making reports a command that is still making something: a build, a package, or a Run
// up to the moment the application is running.
func (e *Editor) making() bool {
	c := &e.console
	return c.job != nil && !(c.kind == RunJob && c.headline == "Running")
}

// madeOutcome reads how the command came out from what the Console says about it.
func (e *Editor) madeOutcome() progressEnd {
	c := &e.console
	switch {
	case c.job != nil && c.kind == RunJob:
		return progressGood // it is running
	case e.compileProblemShown(), strings.HasPrefix(c.headline, "Build failed"), strings.HasPrefix(c.headline, "Package failed"),
		c.headline == "Could not compile":
		return progressBad
	case c.banner.kind == resultBanner:
		return progressGood
	}
	return progressNone
}

// followProgress keeps the line up with the Console. It reports whether there is
// something to draw.
func (e *Editor) followProgress(now time.Time) bool {
	p := &e.progress
	changed := false
	switch busy := e.making(); {
	case busy && !p.busy:
		*p = topProgress{busy: true, since: now}
		changed = true
	case !busy && p.busy:
		p.busy, p.ended, p.end = false, now, e.madeOutcome()
		p.from = progressHead(now.Sub(p.since).Seconds())
		changed = true
	}
	return changed || p.moving(now, e.UI.ReducedMotion)
}

func (p *topProgress) moving(now time.Time, reduced bool) bool {
	if reduced {
		return false // the line is still, and changes when the Console does
	}
	return p.busy || p.end != progressNone && now.Sub(p.ended).Seconds() < progressWipe+progressFade
}

// progressHead is where the comet's head is, as a share of the bar. It runs on past the
// end by its own length, so that it leaves rather than stops.
func progressHead(seconds float64) float64 {
	k := math.Mod(seconds, progressPeriod) / progressPeriod
	return (1 - math.Pow(1-k, 2)) * (1 + progressLength)
}

func (e *Editor) paintProgress(r *fluidui.Renderer, b fluidui.Rect) {
	p := &e.progress
	line := fluidui.Rect{X: b.X, Y: b.Y + b.H - progressHeight, W: b.W, H: progressHeight}
	now := time.Now()
	ink := editorAccent()
	if e.UI.ReducedMotion {
		if p.busy {
			r.Fill(line, 0, ink)
		}
		return
	}
	switch {
	case p.busy:
		head := progressHead(now.Sub(p.since).Seconds())
		paintComet(r, line, head, ink)
	case p.end != progressNone:
		if p.end == progressBad {
			ink = e.Theme.Destructive
		}
		age := now.Sub(p.ended).Seconds()
		if age >= progressWipe+progressFade {
			return
		}
		// The line runs on from where the comet was, to fill the bar and then fade.
		k := min(age/progressWipe, 1)
		reach := p.from + (1-p.from)*(1-math.Pow(1-k, 3))
		fade := 1.
		if age > progressWipe {
			u := (age - progressWipe) / progressFade
			fade = 1 - u*u
		}
		r.WithOpacity(fade, func() {
			filled := line
			filled.W = line.W * min(reach, 1)
			r.Fill(filled, 0, ink)
		})
	}
}

// paintComet draws a head with a tail behind it, clipped to the line.
func paintComet(r *fluidui.Renderer, line fluidui.Rect, head float64, ink color.NRGBA) {
	r.Clip(line, 0, func() {
		tail := line.W * progressLength
		x := line.X + line.W*head
		step := tail / progressSlices
		for i := range progressSlices {
			alpha := math.Pow(1-float64(i)/progressSlices, 2)
			slice := ink
			slice.A = uint8(float64(ink.A) * alpha)
			r.Fill(fluidui.Rect{X: x - step*float64(i+1), Y: line.Y, W: step + .5, H: line.H}, 0, slice)
		}
	})
}
