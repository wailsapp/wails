package fluidui

import (
	"image/color"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui/internal/tabshape"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Tab geometry, in logical pixels. The corner radius is deliberately generous:
// tabs read as soft, slanted shapes rather than boxes.
const (
	tabSlant        = 8.0 // steep lean: top edge inset ≈ 0.25 × tab height on each side
	tabBottomRadius = 3.0 // small curve where the slope meets the base
	tabRadius       = 4.0 // small curve where the slope meets the top
	// The active accent is a flat bar spanning the middle ~76% of the tab
	// (reference: 207 of 260 px) and ≈ 6% of its height thick.
	tabAccentThick = 2.0

	// Tab content, left to right: slant, icon, label, close button, slant.
	tabIconSize     = 16.0
	tabCloseSize    = 18.0
	tabPadX         = 8.0 // beyond the slant
	tabGap          = 8.0
	tabMinWidth     = 84.0
	tabMaxWidth     = 220.0
	tabLabelPoints  = 13
	tabOverlap      = 7.0  // neighbours interleave by this much; the active tab paints on top
	tabAddWidth     = 60.0 // the "New Tab" slot
	stripInset      = 4.0  // gap between the card edge and the strip container
	workspaceTabTop = 5.0  // a tab is drawn this far below its top
	stripRadius     = 12.0
)

// workspaceChrome is the built-in look: Australis Card frames and ghost controls
// with slanted, rounded tabs. Tab colours derive from the active Theme, so light and
// dark need no separate code path.
func workspaceChrome() *DockChrome {
	return &DockChrome{
		Frame:          func(r *Renderer, b Rect) { r.Card(b) },
		TabBar:         paintWorkspaceTabBar,
		Tab:            paintWorkspaceTab,
		Control:        paintWorkspaceControl,
		ContentPadding: 12,
		TabBarHeight:   44,
		TabOverlap:     tabOverlap,
		TabWidth:       workspaceTabWidth,
		TabAddWidth:    tabAddWidth,
		TabAddTuck:     tabSlant + tabOverlap,
		TabOverflow:    true,
		TabInset:       stripInset + 6,
		TabTop:         workspaceTabTop,
		TabCloseSize:   tabCloseSize,
		TabCloseInset:  tabSlant + tabPadX - 4,
	}
}

// workspaceTabWidth estimates the tab for a label (≈ 7 px per character at 12.5 pt).
func workspaceTabWidth(label string) float64 {
	text := float64(utf8.RuneCountInString(label)) * 7.3
	w := 2*(tabSlant+tabPadX) + tabIconSize + tabGap + text + tabGap
	return math.Max(tabMinWidth, math.Min(tabMaxWidth, w))
}

// accent is the reference blue (#0275fb light, #066eec dark).
func workspaceAccent(t Theme) color.NRGBA {
	if t.Dark {
		return RGB(0x066eec)
	}
	return RGB(0x0275fb)
}

func workspaceMix(a, b color.NRGBA, t float64) color.NRGBA {
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + .5) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A)}
}

// Surfaces derive from the theme with a faint blue tint, which lands within a
// few levels of the reference in both modes: strip, tab (active/idle), hover.
func workspaceStrip(t Theme) color.NRGBA {
	return workspaceMix(workspaceMix(t.Muted, t.Foreground, .02), workspaceAccent(t), .03)
}
func workspaceTabFill(t Theme) color.NRGBA {
	lift := .4 // light: tabs are lighter than the strip
	if t.Dark {
		lift = .02 // dark: a few levels lighter
	}
	return workspaceMix(workspaceStrip(t), color.NRGBA{255, 255, 255, 255}, lift)
}
func workspaceIdleFill(t Theme) color.NRGBA {
	return workspaceMix(workspaceStrip(t), workspaceTabFill(t), .15)
}
func workspaceHoverFill(t Theme) color.NRGBA {
	if t.Dark {
		return workspaceMix(workspaceTabFill(t), RGB(0x8fb4ff), .08)
	}
	return workspaceMix(workspaceTabFill(t), workspaceAccent(t), .10)
}

// paintWorkspaceTabBar draws the mockup's strip: a rounded, bordered container inset
// in the card, with a soft light-to-base gradient, bright top edge and a
// shadow, holding the tabs. Its floor is the card, so the content below
// reads as the container's second row.
func paintWorkspaceTabBar(r *Renderer, b Rect) {
	t := r.Theme
	white := color.NRGBA{255, 255, 255, 255}
	lift := .55
	if t.Dark {
		lift = .035
	}
	r.Fill(b, 0, t.Card)
	r.Clip(b, 0, func() {
		// Taller than the bar so only the top corners show as rounded.
		box := Rect{X: b.X + stripInset, Y: b.Y + stripInset, W: b.W - 2*stripInset, H: b.H + stripRadius}
		shadow := .07
		if t.Dark {
			shadow = .4
		}
		r.Shadow(box, stripRadius, 8, color.NRGBA{0, 0, 0, uint8(shadow * 255)})
		r.FillVerticalGradient(box, stripRadius, workspaceMix(workspaceStrip(t), white, lift), workspaceStrip(t))
		r.Border(box, stripRadius, 1, workspaceMix(t.Border, workspaceStrip(t), .25))
		r.Fill(Rect{X: box.X + stripRadius, Y: box.Y + 1, W: box.W - 2*stripRadius, H: 1}, 0, workspaceMix(workspaceStrip(t), white, math.Min(1, lift+.25)))
	})
	r.Fill(Rect{X: b.X + stripInset, Y: b.Y + b.H - 1, W: b.W - 2*stripInset, H: 1}, 0, workspaceMix(t.Border, t.Background, .2))
}

// tabOutline returns the slanted tab: generously rounded top corners and
// softly rounded bottom corners, like the reference.
func workspaceTabOutline(b Rect) (pts [][2]float64) {
	return tabshape.Outline(b.X, b.Y, b.W, b.H, tabSlant, tabBottomRadius, tabRadius)
}

// accentRect is the active tab's blue marker: a flat bar on the top edge,
// spanning from just inside one top corner to just inside the other.
func workspaceAccentRect(b Rect) Rect {
	const trim = 1.5
	return Rect{X: b.X + tabSlant + trim, Y: b.Y, W: b.W - 2*(tabSlant+trim), H: tabAccentThick}
}

// amounts reads how selected and hovered a tab is, from 0 to 1. With the
// engine's motion enabled (UI.Motion) these are animated values, so fills,
// the accent and the shadow cross-fade as selection moves; without it they are
// the plain state, 0 or 1.
func workspaceTabAmounts(s ControlState) (checked, hover float64) {
	if s.Progress != nil {
		return math.Max(0, math.Min(1, s.Progress.Checked)), math.Max(0, math.Min(1, math.Max(s.Progress.Hover, s.Progress.Pressed)))
	}
	if s.Checked {
		checked = 1
	}
	if s.Hovered || s.Pressed {
		hover = 1
	}
	return
}

func workspaceLerp(a, b, t float64) float64 { return a + (b-a)*t }

func paintWorkspaceTab(r *Renderer, w *Widget, s ControlState) bool {
	t := r.Theme
	b := Rect{X: w.Bounds.X + 1, Y: w.Bounds.Y + workspaceTabTop, W: w.Bounds.W - 2, H: w.Bounds.H - workspaceTabTop}
	shape := workspaceTabOutline(b)
	if len(shape) == 0 {
		return true
	}
	blue := workspaceAccent(t)
	checked, hover := workspaceTabAmounts(s)
	hover *= 1 - checked // the selected tab does not also look hovered
	edge := workspaceMix(workspaceMix(t.Border, t.Background, .15), workspaceMix(t.Border, blue, .45), hover)

	// Soft shadow: tabs float above the strip, and the active tab pops with a
	// deeper, wider one that grows in as it is selected.
	strength := .08
	if t.Dark {
		strength = .40
	}
	strength = workspaceLerp(strength*(1+.5*hover), strength*3, checked)
	r.Shadow(Rect{X: b.X + 3, Y: b.Y + workspaceLerp(2, 4, checked), W: b.W - 6, H: b.H - 3}, tabRadius, workspaceLerp(6, 11, checked),
		color.NRGBA{0, 0, 0, uint8(math.Min(255, strength*255))})
	// Border: the same shape inflated by a hairline, filled underneath.
	const hair = .75
	r.Polygon(workspaceTabOutline(Rect{X: b.X - hair, Y: b.Y - hair, W: b.W + 2*hair, H: b.H + 2*hair}), edge)
	// Icon, label and close mark stay dark in every state; only the fill,
	// border, accent and shadow change.
	ink := t.Foreground
	fill := workspaceMix(workspaceMix(workspaceIdleFill(t), workspaceHoverFill(t), hover), workspaceTabFill(t), checked)
	r.Polygon(shape, fill)
	if checked > 0 {
		// A straight horizontal bar along the whole top edge, out to where the
		// top meets each side; it fades in with selection and never follows the corners.
		bar := blue
		bar.A = uint8(math.Round(255 * checked))
		r.Fill(workspaceAccentRect(b), tabAccentThick/2, bar)
		inset := tabSlant + tabRadius
		light := workspaceMix(workspaceTabFill(t), color.NRGBA{255, 255, 255, 255}, .6)
		light.A = uint8(math.Round(255 * checked))
		r.Fill(Rect{X: b.X + inset, Y: b.Y + tabAccentThick, W: b.W - 2*inset, H: 1}, 0, light)
	}
	if s.Focused {
		r.Stroke(append(shape[:len(shape):len(shape)], shape[0]), 2, t.Ring)
	}
	x := b.X + tabSlant + tabPadX
	mid := b.Y + b.H/2 + 1
	if icon := w.Icons.Leading; icon.Valid() {
		_ = r.DrawIcon(Rect{X: x, Y: mid - tabIconSize/2, W: tabIconSize, H: tabIconSize}, icon, IconOptions{Color: ink})
		x += tabIconSize + tabGap
	}
	right := b.X + b.W - tabSlant - tabPadX
	if w.Flex != nil {
		right -= w.Flex.Padding.Right
	}
	if text := strings.TrimSpace(w.Text); text != "" && right > x {
		r.Text(Rect{X: x, Y: b.Y + 1, W: right - x, H: b.H - 1}, w.Text, tabLabelPoints, 400, ink, false)
	}
	return true
}

// paintWorkspaceControl draws the per-tab close button. Other dock controls keep the
// default Australis painting (returning false).
func paintWorkspaceControl(r *Renderer, w *Widget, s ControlState) bool {
	if strings.HasSuffix(w.ID, "::add") {
		// The mockup's "New Tab": a faint tab-shaped slot with a plus.
		t := r.Theme
		b := Rect{X: w.Bounds.X + 1, Y: w.Bounds.Y + workspaceTabTop, W: w.Bounds.W - 2, H: w.Bounds.H - workspaceTabTop}
		shape := workspaceTabOutline(b)
		if len(shape) == 0 {
			return true
		}
		fill := workspaceMix(workspaceStrip(t), t.Foreground, .06)
		fill.A = 190 // translucent: it tucks behind the last tab
		edge := workspaceMix(t.Border, workspaceStrip(t), .1)
		if s.Hovered || s.Pressed {
			fill, edge = workspaceHoverFill(t), workspaceMix(t.Border, workspaceAccent(t), .45)
		}
		r.Polygon(workspaceTabOutline(Rect{X: b.X - .75, Y: b.Y - .75, W: b.W + 1.5, H: b.H + 1.5}), edge)
		r.Polygon(shape, fill)
		size := 16.0
		// Center in the visible part: from where the last tab's slope crosses
		// mid-height (tuck + overlap - slant/2 from the slot's left edge) to the
		// slot's own right slope at mid-height (width - slant/2).
		visibleLeft := (tabSlant + tabOverlap) + tabOverlap - tabSlant/2
		visibleRight := w.Bounds.W - tabSlant/2
		centerX := w.Bounds.X + (visibleLeft+visibleRight)/2
		_ = r.DrawIcon(Rect{X: centerX - size/2, Y: b.Y + b.H/2 - size/2, W: size, H: size}, lucide.Plus, IconOptions{Color: t.Foreground, StrokeWidth: 2})
		return true
	}
	if strings.HasSuffix(w.ID, "::resize") {
		for i := 0; i < 3; i++ {
			r.Fill(Rect{X: w.Bounds.X + w.Bounds.W - 4 - float64(i)*4, Y: w.Bounds.Y + w.Bounds.H - 4, W: 2, H: 2}, 0, r.Theme.MutedForeground)
		}
		return true
	}
	close := strings.HasSuffix(w.ID, "::tabx")
	if !close && !w.Icons.Leading.Valid() {
		return false
	}
	// Header buttons sit quietly until reached; a tab's close mark is always ink.
	t := r.Theme
	ink := workspaceMix(t.Background, t.Foreground, .6)
	if close || s.Hovered || s.Pressed || s.Focused {
		ink = t.Foreground
	}
	if s.Hovered || s.Pressed {
		fill := workspaceMix(t.Foreground, t.Background, .88)
		if s.Pressed {
			fill = workspaceMix(t.Foreground, t.Background, .8)
		}
		radius := w.Bounds.H / 2
		if !close {
			radius = 6
		}
		r.Fill(w.Bounds, radius, fill)
	}
	if s.Focused && !close {
		r.Border(w.Bounds.Inset(1), 6, 1.5, t.Ring)
	}
	if close {
		_ = r.DrawIcon(w.Bounds.Inset(2.5), lucide.X, IconOptions{Color: ink, StrokeWidth: 2.4})
		return true
	}
	icon := w.Bounds
	icon = Rect{X: icon.X + icon.W/2 - 8, Y: icon.Y + icon.H/2 - 8, W: 16, H: 16}
	_ = r.DrawIcon(icon, w.Icons.Leading, IconOptions{Color: ink})
	return true
}
