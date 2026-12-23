package nanoui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// HeadingLevel selects one step in NanoUI's compact heading hierarchy.
// Levels follow the usual document outline: HeadingLevel1 is the largest
// display step and HeadingLevel6 the smallest.
type HeadingLevel uint8

const (
	HeadingLevel1 HeadingLevel = iota + 1
	HeadingLevel2
	HeadingLevel3
	HeadingLevel4
	HeadingLevel5
	HeadingLevel6
)

// DefaultHeadingLevel keeps the zero HeadingProps useful without producing a
// display-sized heading by accident.
const DefaultHeadingLevel = HeadingLevel2

// HeadingMetrics is the compact type ramp for one heading level. LineHeight is
// the fixed line box used by layout, so headings keep a consistent baseline
// even when their size changes. Weight stays semibold or bolder throughout the
// hierarchy.
type HeadingMetrics struct {
	Size       float64
	LineHeight float64
	Weight     int
}

// headingScale keeps NanoUI's hierarchy compact: consecutive levels step down
// by a few pixels, and each line box has room for the face without opening a
// large vertical gap between sections.
var headingScale = [...]HeadingMetrics{
	HeadingLevel1: {Size: 28, LineHeight: 34, Weight: 700},
	HeadingLevel2: {Size: 22, LineHeight: 28, Weight: 700},
	HeadingLevel3: {Size: 18, LineHeight: 24, Weight: 600},
	HeadingLevel4: {Size: 16, LineHeight: 22, Weight: 600},
	HeadingLevel5: {Size: 14, LineHeight: 20, Weight: 600},
	HeadingLevel6: {Size: 13, LineHeight: 18, Weight: 600},
}

// HeadingStyle returns the metrics for a level. An unset or unknown level falls
// back to DefaultHeadingLevel, keeping HeadingProps{} deterministic.
func HeadingStyle(level HeadingLevel) HeadingMetrics {
	if level < HeadingLevel1 || level > HeadingLevel6 {
		level = DefaultHeadingLevel
	}
	return headingScale[level]
}

// HeadingProps configures a heading. The zero value selects
// DefaultHeadingLevel.
type HeadingProps struct {
	Level HeadingLevel
}

// NewHeading creates a single-line native heading at the requested level. It
// uses the compact NanoUI type ramp and the active theme's foreground token, so
// contrast follows the surrounding light or dark palette. Callers that need
// wrapping should use fluidui.NewTypography instead; headings intentionally keep a
// fixed line box for stable vertical rhythm.
func NewHeading(id, text string, props HeadingProps) fluidui.Element {
	metrics := HeadingStyle(props.Level)
	e := fluidui.NewText(text, fluidui.TextProps{Size: metrics.Size, Weight: metrics.Weight}).ID(id)
	e = e.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(metrics.LineHeight), NoShrink: true})
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		ink := r.Theme.Foreground
		if state.Disabled {
			ink = r.Theme.MutedForeground
		}
		r.Text(w.Bounds, w.Text, w.Size, w.Weight, ink, false)
		return true
	}
	return e
}
