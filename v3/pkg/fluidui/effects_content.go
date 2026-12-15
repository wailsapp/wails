package fluidui

import (
	"fmt"
	"math"
)

// LoadingOptions replaces content with a skeleton while Active, then fades the
// loaded content in. Shimmer runs only while visible and motion is permitted.
// Radius is in logical pixels; Period defaults to 1.4 seconds.
type LoadingOptions struct {
	Active         bool
	Radius, Period float64
}

func validateWidgetEffects(w *Widget) error {
	if w.ComponentTransition != nil {
		if err := validateComponentTransition(*w.ComponentTransition); err != nil {
			return err
		}
	}
	if w.Transform != nil {
		if err := validateComposition(Composition{Opacity: 1, Transform: *w.Transform}); err != nil {
			return err
		}
	}
	if err := validateTransition(w.TransformTransition); err != nil {
		return err
	}
	if err := validateTransition(w.LayoutTransition); err != nil {
		return err
	}
	if err := validateTransition(w.LayoutGroup); err != nil {
		return err
	}
	if err := validateTransition(w.Presence); err != nil {
		return err
	}
	if err := validateTransition(w.Transition); err != nil {
		return err
	}
	if err := validateSurface(w.Surface); err != nil {
		return err
	}
	if o := w.Loading; o != nil {
		if !finite(o.Radius) || o.Radius < 0 || o.Radius > 1e4 || !finite(o.Period) || o.Period < 0 || o.Period > 60 {
			return fmt.Errorf("invalid loading radius or period")
		}
	}
	return nil
}

func (r *Renderer) Shimmer(bounds Rect, radius, phase float64) {
	if !finite(phase) {
		phase = 0
	}
	x := math.Mod(phase, 1)*3 - 1
	base := r.Theme.Muted
	highlight := mixColor(base, r.Theme.Foreground, .08)
	g := Gradient{X0: x, Y0: 0, X1: x + 1, Y1: .2, Stops: []ColorStop{{Offset: 0, Color: base}, {Offset: .35, Color: base}, {Offset: .5, Color: highlight}, {Offset: .65, Color: base}, {Offset: 1, Color: base}}}
	_ = r.DrawSurface(bounds, SurfaceStyle{Radius: radius, Fill: Paint{Gradient: &g}})
}

func (ui *UI) drawLoading(r *Renderer, w *Widget, draw func()) {
	if w.Loading == nil {
		draw()
		return
	}
	amount := boolFloat(w.Loading.Active)
	if w.effects != nil {
		amount = w.effects.loading.value
	}
	if amount < 1 {
		draw()
	}
	if amount <= 0 {
		return
	}
	box := ui.worldBounds(w)
	_ = r.WithComposition(box, Composition{Opacity: amount}, func() {
		if ui.ReducedMotion {
			r.Skeleton(box, w.Loading.Radius)
			return
		}
		period := w.Loading.Period
		if !finite(period) || period <= 0 {
			period = 1.4
		}
		r.Shimmer(box, w.Loading.Radius, ui.AnimationTime/period)
	})
}

func (ui *UI) drawScrollContent(r *Renderer, w *Widget) {
	view := ui.scrollViewport(w)
	offset := ui.scrollDrawnOffset(w)
	draw := func() {
		r.clip(view, max(0, r.Theme.Corner(RadiusMD)-scrollInset(w)), func() {
			r.scrollContent(w.ID, view, offset, func() {
				r.browserComposited(func() {
					if r.scale > 1 {
						r.grayscaleText(func() { ui.drawTree(r, w.ID) })
					} else {
						ui.drawTree(r, w.ID)
					}
				})
			})
		})
	}
	width := scrollOptions(w).FadeWidth
	if width <= 0 {
		draw()
		return
	}
	limits := ui.scrollLimits(w)
	fade := FadeEdges{
		Top: min(width, max(0, w.ScrollY)), Bottom: min(width, max(0, limits.Y-w.ScrollY)),
		Left: min(width, max(0, w.ScrollX)), Right: min(width, max(0, limits.X-w.ScrollX)),
	}
	_ = r.WithComposition(view, Composition{Opacity: 1, Fade: fade}, draw)
}
