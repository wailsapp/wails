package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Paint draws the application surfaces at the current viewport. UI.Draw then
// paints the real widgets, including the animated scene. Calling it does not
// advance simulation time.
func (d *MotionDemo) Paint(r *Renderer) {
	_ = d.Layout(d.UI.Viewport)
	d.PaintPrepared(r)
}

// PaintPrepared paints application surfaces after UI.Layout has arranged the
// workspace. Native adapters can pair it with UI.DrawPrepared to avoid reflowing
// the tree again while painting. It does not advance simulation time.
func (d *MotionDemo) PaintPrepared(r *Renderer) {
	r.Theme = d.Theme
	r.Clear()
	header, _ := d.UI.Bounds("motion-header")
	r.Fill(header, 0, r.Theme.Card)
	r.Fill(Rect{header.X, header.Y + header.H - 1, header.W, 1}, 0, r.Theme.Border)
	// The transport surface follows the scroll area's clip, just like its inputs.
	body, _ := d.UI.Bounds("motion-body")
	transport, _ := d.UI.Bounds("motion-transport")
	r.Clip(body, 0, func() {
		r.Fill(transport, 12, r.Theme.Card)
		r.Border(transport, 12, 1, r.Theme.Border)
	})
}

func (d *MotionDemo) paintBrand(r *Renderer, b Rect) {
	ink := r.Theme.Primary
	// A small vector monogram, rather than an image or an icon font.
	r.Stroke([][2]float64{{b.X + 1, b.Y + 32}, {b.X + 11, b.Y + 13}, {b.X + 21, b.Y + 32}}, 2, ink)
	r.Stroke([][2]float64{{b.X + 11, b.Y + 32}, {b.X + 21, b.Y + 13}, {b.X + 31, b.Y + 32}}, 2, ink)
	r.Text(Rect{b.X + 46, b.Y + 4, 114, 36}, "forma", 25, 600, r.Theme.Foreground, false)
	if b.W > 350 {
		r.Fill(Rect{b.X + 148, b.Y + 13, 1, 22}, 0, r.Theme.Border)
		r.Text(Rect{b.X + 170, b.Y + 4, 180, 38}, "A playground for motion", 12, 400, r.Theme.MutedForeground, false)
	}
}

func (d *MotionDemo) paintHeading(r *Renderer, b Rect) {
	r.Text(Rect{b.X, b.Y, b.W, 18}, "PLAYGROUND  /  GENERATIVE STUDIES", 10, 500, r.Theme.MutedForeground, false)
	r.Text(Rect{b.X, b.Y + 21, b.W, 42}, "Find your flow.", 32, 500, r.Theme.Foreground, false)
}

func (d *MotionDemo) paintStudy(r *Renderer, b Rect, shape string, state ControlState) {
	selected := d.Field.Shape == shape
	if state.Focused {
		r.Border(b.Inset(-3), 13, 3, r.Theme.Ring)
	}
	background := r.Theme.Card
	if state.Hovered {
		background = r.Theme.Accent
	}
	r.Fill(b, 10, background)
	r.Clip(Rect{b.X + 5, b.Y + 5, b.W - 10, 83}, 7, func() {
		d.paintScene(r, Rect{b.X + 5, b.Y + 5, b.W - 10, 83}, shape, true)
	})
	r.Text(Rect{b.X + 12, b.Y + 92, b.W - 40, 24}, motionTitle(shape), 12, 500, r.Theme.Foreground, false)
	border := r.Theme.Border
	if selected {
		border = r.Theme.Primary
		r.Fill(Rect{b.X + b.W - 23, b.Y + 101, 6, 6}, 3, border)
	}
	r.Border(b, 10, 1, border)
}

func (d *MotionDemo) paintCanvas(r *Renderer, b Rect) {
	r.Clip(b, 14, func() {
		r.Fill(b, 0, rgb(0x071016))
		d.paintScene(r, motionArtBounds(b, d.Field.Shape), d.Field.Shape, false)
		white, muted := rgb(0xe7eff4), rgb(0x8ea5b8)
		index := map[string]string{"helix": "01", "orbit": "02", "wave": "03", "wails": "04"}[d.Field.Shape]
		r.Text(Rect{b.X + 24, b.Y + 22, b.W - 48, 18}, index+"  /  MOTION STUDY", 10, 500, muted, false)
		r.Text(Rect{b.X + 24, b.Y + 45, b.W - 48, 28}, motionTitle(d.Field.Shape), 20, 500, white, false)
		if b.W > 420 {
			badge := Rect{b.X + b.W - 106, b.Y + 22, 82, 26}
			r.Fill(badge, 13, color.NRGBA{R: 151, G: 225, B: 193, A: 15})
			r.Border(badge, 13, 1, color.NRGBA{R: 151, G: 225, B: 193, A: 48})
			label := "PLAYING"
			if !d.Playing {
				label = "PAUSED"
			}
			r.Fill(Rect{badge.X + 11, badge.Y + 11, 4, 4}, 2, rgb(0xa3eac8))
			r.Text(Rect{badge.X + 23, badge.Y, 56, 26}, label, 9, 500, rgb(0xa3eac8), false)
		}
		r.Text(Rect{b.X + 24, b.Y + b.H - 47, b.W - 48, 18}, "SPACE TO EXPERIMENT", 9, 500, muted, false)
		metadata := motionNumber(d.Field.Count) + " particles  ·  20-second loop"
		r.Text(Rect{b.X + 24, b.Y + b.H - 27, b.W - 48, 16}, metadata, 10, 400, white, false)
	})
	r.Border(b, 14, 1, rgb(0x293e4a))
}

func (d *MotionDemo) paintTimecode(r *Renderer, b Rect) {
	label := "PLAYHEAD"
	if !d.Playing {
		label = "FRAME INSPECTION"
	}
	if b.W > 240 {
		r.Text(b, label, 9, 500, r.Theme.MutedForeground, false)
	}
	text := fmt.Sprintf("%05.2f  /  20.00 s", d.Field.Time)
	w, _ := r.Measure(text, 12, 500)
	r.Text(Rect{b.X + b.W - w, b.Y, w, b.H}, text, 12, 500, r.Theme.Foreground, false)
}

func (d *MotionDemo) paintFooter(r *Renderer, b Rect) {
	r.Fill(b, 0, r.Theme.Card)
	r.Fill(Rect{b.X, b.Y, b.W, 1}, 0, r.Theme.Border)
	r.Fill(Rect{b.X + 24, b.Y + 16, 5, 5}, 2.5, r.Theme.Primary)
	r.Clip(Rect{b.X + 38, b.Y, b.W - 60, b.H}, 0, func() {
		r.Text(Rect{b.X + 38, b.Y, b.W - 60, b.H}, d.status, 10, 400, r.Theme.MutedForeground, false)
	})
	if b.W > 1000 {
		text := "TAB to navigate    /    ARROWS to fine-tune"
		w, _ := r.Measure(text, 10, 400)
		r.Text(Rect{b.X + b.W - w - 24, b.Y, w, b.H}, text, 10, 400, r.Theme.MutedForeground, false)
	}
}

func motionNumber(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}

// PaintViewport arranges and paints the logical viewport.
func (d *MotionDemo) PaintViewport(r *Renderer, view Rect) {
	if err := d.Layout(view); err != nil {
		panic(err)
	}
	d.PaintPrepared(r)
}
