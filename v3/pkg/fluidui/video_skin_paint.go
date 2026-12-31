package fluidui

import (
	"image/color"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

var videoWhite = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

func paintVideoControl(r *Renderer, w *Widget, s ControlState) bool {
	b := w.Bounds
	r.controlFocus(b, 10, s.State, videoWhite, func() {
		if s.Hovered || s.Pressed || s.Checked {
			a := uint8(28)
			if s.Pressed || s.Checked {
				a = 48
			}
			r.Fill(b, 10, color.NRGBA{R: 255, G: 255, B: 255, A: a})
		}
		if strings.HasSuffix(w.ID, ":large") {
			r.Fill(b, 32, color.NRGBA{R: 20, G: 22, B: 28, A: 210})
			r.Border(b, 32, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 50})
		}
		if w.Icons.Leading.Valid() {
			r.DrawIcon(Rect{b.X + (b.W-22)/2, b.Y + (b.H-22)/2, 22, 22}, w.Icons.Leading, IconOptions{Color: videoWhite})
		} else {
			r.Text(b, w.Text, 12, 500, videoWhite, true)
		}
	})
	return true
}
func (v *Video) paintSkinSlider(r *Renderer, w *Widget, s ControlState) bool {
	b := w.Bounds
	r.controlFocus(b, 8, s.State, videoWhite, func() {
		track := Rect{X: b.X + 8, Y: b.Y + (b.H-4)/2, W: max(0, b.W-16), H: 4}
		r.Fill(track, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 60})
		progress := unitFraction((w.Value - w.Min) / (w.Max - w.Min))
		filled := track
		filled.W *= progress
		r.Fill(filled, 2, videoWhite)
		if strings.HasSuffix(w.ID, ":timeline") && v.state.Duration > 0 {
			for _, chapter := range v.options.Chapters {
				f := float64(chapter.Start) / float64(v.state.Duration)
				if f > 0 && f < 1 {
					r.Fill(Rect{X: track.X + f*track.W - 1, Y: track.Y - 1, W: 2, H: 6}, 0, color.NRGBA{A: 210})
				}
			}
		}
		radius := 4.
		if s.Hovered || s.Focused || s.Pressed {
			radius = 6
		}
		r.Fill(Rect{X: track.X + track.W*progress - radius, Y: track.Y + 2 - radius, W: radius * 2, H: radius * 2}, radius, videoWhite)
	})
	return true
}
func (v *Video) paintSkinOverlay(r *Renderer, b Rect) {
	if v.options.Skin != VideoSkinFloating || v.options.Controls == 0 {
		return
	}
	if v.skinVisible {
		r.FillVerticalGradient(Rect{X: b.X, Y: b.Y + b.H - min(150, b.H), W: b.W, H: min(150, b.H)}, 0, color.NRGBA{}, color.NRGBA{A: 155})
		if v.options.Title != "" {
			r.FillVerticalGradient(Rect{X: b.X, Y: b.Y, W: b.W, H: min(90, b.H)}, 0, color.NRGBA{A: 140}, color.NRGBA{})
			r.Text(Rect{X: b.X + 24, Y: b.Y + 12, W: max(0, b.W-48), H: 36}, v.options.Title, 18, 600, videoWhite, false)
		}
	}
	if v.state.Status == media.Buffering && v.frame.Pixels != nil {
		r.Fill(Rect{X: b.X + b.W/2 - 66, Y: b.Y + b.H/2 - 20, W: 132, H: 40}, 12, color.NRGBA{A: 210})
		r.Text(Rect{X: b.X + b.W/2 - 66, Y: b.Y + b.H/2 - 20, W: 132, H: 40}, "Buffering…", 14, 500, videoWhite, true)
	}
	if v.captionText != "" {
		size := max(14, min(22, b.W/32))
		// A caption is painted every frame it shows, so it is wrapped only when
		// something that changes its lines does.
		key := typographyWrapKey{text: v.captionText, width: max(40, b.W-64), size: size, scale: r.scale * r.TextScale(), renderer: r, font: r.Font + "\x00" + r.fontFile}
		lines := v.captionWrap.lines(key, func() []string {
			return videoCaptionLines(r, key.text, key.width, size)
		})
		lineHeight := size * 1.45
		bottom := b.Y + b.H - 24
		if v.skinVisible {
			bottom -= 76
		}
		lines = videoCaptionFit(lines, bottom-b.Y, lineHeight)
		for i, line := range lines {
			width, _ := r.Measure(line, size, 500)
			box := Rect{X: b.X + (b.W-min(width+20, b.W-24))/2, Y: bottom - float64(len(lines)-i)*lineHeight, W: min(width+20, b.W-24), H: lineHeight}
			r.Fill(box, 4, color.NRGBA{A: 220})
			r.Text(box, line, size, 500, videoWhite, true)
		}
	}
	if v.ui == nil || !v.skinVisible || v.state.Duration <= 0 {
		return
	}
	w := v.controls["timeline"]
	if w == nil || w.Hidden || (!v.scrubbing && v.ui.hover != w.ID) {
		return
	}
	track := v.ui.worldBounds(w)
	f := v.scrubValue
	if !v.scrubbing {
		f = min(1, max(0, (v.ui.pointerX-track.X-8)/max(1, track.W-16)))
	}
	label := videoTime(time.Duration(f * float64(v.state.Duration)))
	for _, c := range v.options.Chapters {
		if time.Duration(f*float64(v.state.Duration)) >= c.Start && time.Duration(f*float64(v.state.Duration)) < c.End {
			label += " · " + c.Text
			break
		}
	}
	width, _ := r.Measure(label, 12, 500)
	width = min(width+24, b.W-24)
	box := Rect{X: min(b.X+b.W-width-12, max(b.X+12, track.X+f*track.W-width/2)), Y: track.Y - 44, W: width, H: 32}
	r.Fill(box, 8, color.NRGBA{R: 20, G: 22, B: 28, A: 245})
	r.Text(box, label, 12, 500, videoWhite, true)
}
func videoCaptionLines(r *Renderer, text string, width, size float64) []string {
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		measure := func(line string) float64 { w, _ := r.Measure(line, size, 500); return w }
		for _, line := range overlayTextLines(paragraph, width, measure) {
			lines = append(lines, strings.TrimRight(line, " "))
		}
	}
	return lines
}

// videoCaptionFit returns the lines that fit in room above the caption's bottom
// edge. A picture too short for three lines still shows three, and any lines
// that do not fit are taken from the start, so the newest cue stays readable.
func videoCaptionFit(lines []string, room, lineHeight float64) []string {
	most := max(3, int(room/lineHeight))
	return lines[max(0, len(lines)-most):]
}
