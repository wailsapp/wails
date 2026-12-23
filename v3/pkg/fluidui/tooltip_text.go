package fluidui

import (
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
)

// CSS white-space: normal collapses ASCII whitespace, not nonbreaking spaces.
func collapseTooltipWhitespace(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(ch rune) bool {
		return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
	}), " ")
}

// The pinned tooltip uses text-wrap: balance. Keep its normal line count while
// reducing the wrapping width; like Chromium, limit balancing to six lines.
// Unicode break opportunities keep nonbreaking pairs and graphemes together.
func tooltipTextLines(text string, width float64, measure func(string) float64) []string {
	if text == "" {
		return []string{}
	}
	var segments segmenter.Segmenter
	segments.Init([]rune(text))
	var words []string
	for it := segments.LineIterator(); it.Next(); {
		words = append(words, string(it.Line().Text))
	}
	measured := make(map[string]float64)
	lineWidth := func(line string) float64 {
		if w, ok := measured[line]; ok {
			return w
		}
		w := measure(line)
		measured[line] = w
		return w
	}
	wrap := func(limit float64) []string { return wrapTooltipText(words, limit, lineWidth) }
	lines := wrap(width)
	if len(lines) < 2 || len(lines) > 6 {
		return lines
	}
	low := .8 * lineWidth(tooltipTextLine(text, false)) / float64(len(lines))
	for high := width; high-low > 1; {
		middle := (low + high) / 2
		candidate := wrap(middle)
		if len(candidate) == len(lines) {
			high, lines = middle, candidate
		} else {
			low = middle
		}
	}
	return lines
}

// A discretionary hyphen is invisible inside a line and visible at a chosen
// break. Measure the same display string that will be sent to the renderer.
func tooltipTextLine(text string, broken bool) string {
	hyphen := broken && strings.HasSuffix(text, "\u00ad")
	text = strings.TrimRight(text, " ")
	text = strings.ReplaceAll(text, "\u00ad", "")
	if hyphen {
		text += "\u2010"
	}
	return text
}

func wrapTooltipText(words []string, width float64, measure func(string) float64) []string {
	var lines []string
	for start := 0; start < len(words); {
		end, line, chosen := start+1, "", ""
		for next := start; next < len(words); next++ {
			line += words[next]
			// Keep looking past a soft break whose hyphen alone does not fit:
			// continuing without that hyphen can still fit on this line.
			if next > start && measure(tooltipTextLine(line, false)) > width {
				break
			}
			visible := tooltipTextLine(line, next+1 < len(words))
			if next == start || measure(visible) <= width {
				end, chosen = next+1, visible
			}
		}
		lines = append(lines, chosen)
		start = end
	}
	return lines
}

// Keep one bounded layout per open tooltip, keyed by every measurement input.
// Reopening can remeasure; streaming labels cannot grow a global cache.
type tooltipTextKey struct {
	text, font, fontFile string
	limit, scale         float64
	renderer             *Renderer
}

type tooltipTextLayout struct {
	key      tooltipTextKey
	lines    []string
	size     Rect
	centered bool
}

func (ui *UI) tooltipMaxWidth(w *Widget) float64 {
	c := w.TooltipOptions
	if c == nil || c.MaxWidth <= 0 {
		return math.Inf(1)
	}
	width := c.MaxWidth
	if !c.DisableCollisions && ui.Viewport.W > 0 {
		width = min(width, ui.Viewport.W-2*c.CollisionPadding)
	}
	return max(24, width)
}

func (ui *UI) prepareTooltipText(r *Renderer, w *Widget) tooltipTextLayout {
	limit := ui.tooltipMaxWidth(w)
	text := w.Tooltip
	wrapping := !math.IsInf(limit, 1)
	if wrapping {
		text = collapseTooltipWhitespace(text)
	}
	key := tooltipTextKey{text: text, font: r.Font, fontFile: r.fontFile, limit: limit, scale: r.scale, renderer: r}
	if ui.tooltip.text.lines != nil && ui.tooltip.text.key == key {
		return ui.tooltip.text
	}
	measure := func(value string) float64 { width, _ := r.Measure(value, 12, 400); return width }
	naturalText := text
	if wrapping {
		naturalText = tooltipTextLine(text, false)
	}
	naturalWidth := measure(naturalText) + 24
	width := min(naturalWidth, limit)
	lines := []string{text}
	if wrapping {
		lines = tooltipTextLines(text, max(1, width-24), measure)
	}
	layout := tooltipTextLayout{
		key: key, lines: lines, size: Rect{W: width, H: 12 + 16*float64(len(lines))},
		centered: len(lines) == 1 && naturalWidth <= limit,
	}
	ui.tooltip.text = layout
	return layout
}

func (ui *UI) drawTooltipText(r *Renderer, w *Widget) {
	layout := ui.prepareTooltipText(r, w)
	ui.tooltip.size = layout.size
	bounds, side := ui.tooltipPlacement(w, layout.size)
	r.portal(func() {
		surface := SurfacePaint{Kind: SurfaceTooltip, Bounds: bounds, TooltipSide: side, Anchor: ui.screenBounds(w)}
		if ui.skinSurface(r, &surface) {
			ink := r.tooltipInk()
			if surface.Ink.A != 0 {
				ink = surface.Ink
			}
			if layout.centered {
				r.Text(Rect{bounds.X + 12, bounds.Y + 6, bounds.W - 24, bounds.H - 12}, layout.lines[0], 12, 400, ink, true)
			} else {
				for index, line := range layout.lines {
					r.Text(Rect{bounds.X + 12, bounds.Y + 6 + 16*float64(index), bounds.W - 24, 16}, line, 12, 400, ink, false)
				}
			}
			return
		}
		// The inward half of the arrow must not cover the text above it.
		r.tooltipArrow(bounds, surface.Anchor, side)
		if layout.centered {
			r.tooltipBody(bounds, layout.lines[0])
		} else {
			r.tooltipSurface(bounds, 8)
			for index, line := range layout.lines {
				r.Text(Rect{bounds.X + 12, bounds.Y + 6 + 16*float64(index), bounds.W - 24, 16}, line, 12, 400, r.tooltipInk(), false)
			}
		}
	})
}
