package fluidui

import (
	"image/color"
	"math"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// Scrollbars of scroll areas, configured as the HTML renderer's are (asmr's ScrollbarStyle,
// copied: fluidui does not depend on asmr). ScrollbarsVisible, the zero value, is the thin thumb
// scroll areas have always drawn; ScrollbarsOverlay is macOS's: a thumb that shows while the
// area scrolls or is hovered, thicker with a track while the pointer is over it, and fades out.

// ScrollbarMode is how a scroll area draws its scrollbars.
type ScrollbarMode int

const (
	// ScrollbarsVisible is a thin thumb over the content, always shown.
	ScrollbarsVisible ScrollbarMode = iota
	// ScrollbarsOverlay is a thin thumb over the content that shows while the area scrolls
	// or is hovered and fades out when it is idle.
	ScrollbarsOverlay
)

// ScrollbarStyle configures the scrollbars of scroll areas (UI.Scrollbars, or one area's
// ScrollAreaOptions.Scrollbars). The zero value of each field is its default.
type ScrollbarStyle struct {
	Mode ScrollbarMode
	// Thickness is the thumb's thickness in logical pixels (default 7), and HoverThickness
	// its thickness while the pointer is over the bar (overlay only; default 11).
	Thickness, HoverThickness float64
	// Thumb and Track are the colours of the thumb and of the track shown behind it while the
	// bar is hovered (overlay only). Zero picks colours that suit the theme: the border colour
	// for visible bars; translucent black or white, as the page's, for overlay bars.
	Thumb, Track color.NRGBA
	// HideDelay is how long an overlay thumb stays after the last scroll or hover (default
	// 1 s; negative: it never hides), and FadeDuration how long it takes to fade (default
	// 300 ms).
	HideDelay, FadeDuration time.Duration
}

const (
	scrollbarInset      = 2
	scrollbarHideDelay  = time.Second
	scrollbarFade       = 300 * time.Millisecond
	scrollbarThickness  = 7
	scrollbarHoverThick = 11
	scrollbarMinThumb   = 18 // however little of the content shows, and however far past it
)

// scrollbarActivity is what an overlay scroll area's bars showed last: the offset they were
// drawn at, when the area last scrolled or was hovered, and the opacity they were drawn with.
type scrollbarActivity struct {
	x, y   float64
	active float64 // AnimationTime; -Inf: never
	alpha  float64
}

// scrollbarStyle is the style of the bars of scroll area w.
func (ui *UI) scrollbarStyle(w *Widget) ScrollbarStyle {
	if w.ScrollArea != nil && w.ScrollArea.Scrollbars != nil {
		return *w.ScrollArea.Scrollbars
	}
	return ui.Scrollbars
}

func (s ScrollbarStyle) thickness(hovered bool) float64 {
	t := s.Thickness
	if t <= 0 {
		t = scrollbarThickness
	}
	if !hovered || s.Mode != ScrollbarsOverlay {
		return t
	}
	if s.HoverThickness > 0 {
		return max(t, s.HoverThickness)
	}
	return max(t, scrollbarHoverThick)
}

// barWidth is the width of the band at the edge that holds a bar (and takes the pointer).
func (s ScrollbarStyle) barWidth() float64 {
	if s.Mode != ScrollbarsOverlay {
		return max(10, s.thickness(false)+3)
	}
	return s.thickness(true) + 2*scrollbarInset
}

// alphaAt is the opacity of an overlay thumb last active at time active, at time now.
func (s ScrollbarStyle) alphaAt(active, now float64) float64 {
	if s.Mode != ScrollbarsOverlay || s.HideDelay < 0 {
		return 1
	}
	if math.IsInf(active, -1) {
		return 0
	}
	delay, fade := scrollbarHideDelay.Seconds(), scrollbarFade.Seconds()
	if s.HideDelay > 0 {
		delay = s.HideDelay.Seconds()
	}
	if s.FadeDuration > 0 {
		fade = s.FadeDuration.Seconds()
	}
	since := now - active
	if since <= delay {
		return 1
	}
	return max(0, 1-(since-delay)/fade)
}

// colors are the thumb's and the track's colours in theme t.
func (s ScrollbarStyle) colors(t Theme) (thumb, track color.Color) {
	if s.Mode != ScrollbarsOverlay {
		thumb = t.Border
	} else if dark := luminance(t.Background) < .5; dark {
		thumb, track = color.NRGBA{255, 255, 255, 0x80}, color.NRGBA{255, 255, 255, 0x1e}
	} else {
		thumb, track = color.NRGBA{0, 0, 0, 0x80}, color.NRGBA{0, 0, 0, 0x14}
	}
	if s.Thumb != (color.NRGBA{}) {
		thumb = s.Thumb
	}
	if s.Track != (color.NRGBA{}) {
		track = s.Track
	}
	return thumb, track
}

func luminance(c color.Color) float64 {
	r, g, b, _ := paintcolor.StraightComponents(c)
	return .2126*float64(r) + .7152*float64(g) + .0722*float64(b)
}

// scrollbarAlpha notes what overlay area w shows now and returns the opacity of its bars: a
// scroll since they were last drawn, or the pointer over the area, makes it active.
func (ui *UI) scrollbarAlpha(w *Widget, s ScrollbarStyle) float64 {
	if s.Mode != ScrollbarsOverlay {
		return 1
	}
	o := scrollVisualOffset(w)
	a := w.scrollbar
	if a == nil {
		a = &scrollbarActivity{x: o.X, y: o.Y, active: math.Inf(-1)}
		w.scrollbar = a
	} else if a.x != o.X || a.y != o.Y {
		a.x, a.y, a.active = o.X, o.Y, ui.AnimationTime
	}
	if ui.scrollAreaHovered(w) {
		a.active = ui.AnimationTime
	}
	a.alpha = s.alphaAt(a.active, ui.AnimationTime)
	return a.alpha
}

// scrollAreaHovered reports whether the pointer is over scroll area w.
func (ui *UI) scrollAreaHovered(w *Widget) bool {
	return ui.hasPointer && ui.scrollDrag == nil && ui.worldBounds(w).Contains(ui.pointerX, ui.pointerY) ||
		ui.scrollDrag != nil && ui.scrollDrag.owner == w.ID
}

// stepScrollbars reports whether an overlay scroll area's bars would be drawn with another
// opacity than they were: the frames go on while they fade.
func (ui *UI) stepScrollbars() bool {
	changed := false
	for _, w := range ui.widgets {
		a := w.scrollbar
		if w.Kind != ScrollAreaKind || a == nil {
			continue
		}
		s := ui.scrollbarStyle(w)
		active := a.active
		if ui.scrollAreaHovered(w) {
			active = ui.AnimationTime
		}
		if o := scrollVisualOffset(w); o.X != a.x || o.Y != a.y {
			active = ui.AnimationTime
		}
		if s.alphaAt(active, ui.AnimationTime) != a.alpha {
			changed = true
		}
	}
	return changed
}
