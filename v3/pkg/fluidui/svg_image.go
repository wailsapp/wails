package fluidui

import (
	"image/color"
	"math"
)

// svgPlayback is how far an image's animation has played. It starts when the UI first
// steps the image with a clock running, and moves on with UI.AnimationTime, never by more
// than svgLongestStep at once: a window reaches the screen some way after its first
// frame, and a clock that ran on through that would start the animation part way in.
type svgPlayback struct {
	bitmap  *Bitmap // what it is playing
	started bool
	clock   float64
	last    float64
}

const svgLongestStep = .1

// svgInkFor is currentColor: the theme's foreground.
func svgInkFor(r *Renderer) color.NRGBA {
	return color.NRGBAModel.Convert(r.Theme.Foreground).(color.NRGBA)
}

// stepSVG moves an image's animation on to UI.AnimationTime, and reports whether it
// has a new frame to show.
func (ui *UI) stepSVG(w *Widget) bool {
	if w.Image == nil || w.Image.svg == nil {
		return false
	}
	p := &w.svgPlay
	if p.bitmap != w.Image {
		*p = svgPlayback{bitmap: w.Image}
	}
	if ui.ReducedMotion || ui.AnimationTime <= 0 || !finite(ui.AnimationTime) {
		return false
	}
	s, err := w.Image.svg.scene(false)
	if err != nil || s.end <= 0 {
		return false
	}
	if !p.started {
		p.started, p.last = true, ui.AnimationTime
		return true
	}
	if p.clock >= s.end {
		return false
	}
	p.clock += min(max(0, ui.AnimationTime-p.last), svgLongestStep)
	p.last = ui.AnimationTime
	return true
}

// svgTime is how far in an image's animation is. With motion reduced, or with no
// clock (as when drawing a single picture), it is at its end.
func (ui *UI) svgTime(w *Widget) float64 {
	p := w.svgPlay
	if ui.ReducedMotion || ui.AnimationTime <= 0 || !finite(ui.AnimationTime) || p.bitmap != w.Image {
		return math.Inf(1)
	}
	return p.clock
}

// svgPlaying reports whether an image's animation still has frames to show.
func (ui *UI) svgPlaying(w *Widget) bool {
	if w.Image == nil || w.Image.svg == nil || ui.ReducedMotion || ui.AnimationTime <= 0 {
		return false
	}
	s, err := w.Image.svg.scene(false)
	if err != nil || s.end <= 0 {
		return false
	}
	p := w.svgPlay
	return p.bitmap != w.Image || !p.started || p.clock < s.end
}

func (ui *UI) paintSVGImage(r *Renderer, w *Widget, b Rect) error {
	width, height := w.Image.Size()
	_, destination, err := bitmapRects(b, width, height, w.ImageFit)
	if err != nil {
		return err
	}
	// What is painted is a copy of the widget: the clock lives on the widget itself.
	owner := w
	if real := ui.byID[w.ID]; real != nil {
		owner = real
	}
	t := ui.svgTime(owner)
	r.clip(b, math.Max(0, w.ImageRadius), func() {
		err = w.Image.svg.paint(r, destination, t, ui.ReducedMotion, svgInkFor(r))
	})
	return err
}
