package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"strconv"
)

const (
	// SegmentedHeight is NanoUI's control height: a 13 px label with 5 px of
	// vertical inset inside the inset track, rounded to whole logical pixels.
	SegmentedHeight = 28
	// SegmentedRadius is the outer track radius, matching the reference's 9 px
	// inset surface.
	SegmentedRadius = 9
	// SegmentedSegmentRadius is the selected segment's smaller 7 px radius.
	SegmentedSegmentRadius = 7
	// SegmentedTrackPadding insets the segment row from the track.
	SegmentedTrackPadding = 2
	// SegmentedGap separates adjacent segments.
	SegmentedGap = 2
	// SegmentedHorizontalPadding is the reference's 14 px label inset.
	SegmentedHorizontalPadding = 14
	// SegmentedFontSize and the weights reproduce the reference's 13 px labels:
	// regular for resting segments and semibold for the selected segment.
	SegmentedFontSize       = 13
	SegmentedWeight         = 400
	SegmentedSelectedWeight = 600
	// SegmentedAnimationDuration approximates the reference's eased selection
	// animation (speed 20). Retargeting starts from the displayed value.
	SegmentedAnimationDuration = 0.2
	// SegmentedHoverOpacity is the reference's quiet resting hover: a third of
	// the surface colour over the track for unselected segments.
	SegmentedHoverOpacity = 0.35
	// SegmentedDisabledOpacity keeps disabled controls visible and discoverable.
	SegmentedDisabledOpacity = 0.45
	// SegmentedFocusOffset and SegmentedFocusWidth draw the shared keyboard
	// focus ring outside the segment so the compact geometry stays unchanged.
	SegmentedFocusOffset = 3
	SegmentedFocusWidth  = 3
)

// SegmentedOption is one choice in a segmented control. An empty Value uses
// Text as its stable choice value.
type SegmentedOption struct {
	Value    string
	Text     string
	Disabled bool
}

// SegmentedControlProps configures a NanoUI segmented control. Value is the
// initial choice; an empty Value selects the first enabled option. OnChange
// receives the selected choice's value.
//
// Label names the group for assistive technology. Each segment's visible text
// remains its accessible name and selected state is exposed natively.
type SegmentedControlProps struct {
	Options     []SegmentedOption
	Value       string
	Disabled    bool
	OnChange    func(string)
	Label       string
	Description string
}

// NewSegmentedControl creates a NanoUI segmented control: an inset, rounded
// track with equally sized segments, a calm card-colored selection that eases
// in, a quiet hover wash and the shared keyboard focus ring. It reuses FluidUI's
// native radio group model, so Tab enters the group, arrow keys (plus Home and
// End) move and select a segment, disabled options stay skipped, and the
// selected state is reported by UI.GroupValue and the accessibility tree.
//
// The control fills the available width; give it an explicit Flex width to keep
// it compact.
func NewSegmentedControl(id string, props SegmentedControlProps) fluidui.Element {
	selected := props.Value
	if selected == "" {
		for _, option := range props.Options {
			if !option.Disabled {
				selected = segmentedValue(option, 0)
				break
			}
		}
	}
	children := make([]fluidui.Element, 0, len(props.Options))
	for index, option := range props.Options {
		value := segmentedValue(option, index)
		text := option.Text
		if text == "" {
			text = value
		}
		disabled := props.Disabled || option.Disabled
		widget := &fluidui.Widget{
			ID:       id + "::" + value,
			Kind:     fluidui.RadioKind,
			Group:    id,
			Choice:   value,
			Text:     text,
			Checked:  value == selected,
			Disabled: disabled,
			Transition: &fluidui.Transition{
				Duration: SegmentedAnimationDuration,
				Easing:   fluidui.EaseOut,
			},
			Flex: &fluidui.FlexStyle{
				Grow:     1,
				Basis:    fluidui.Px(0),
				MinWidth: fluidui.Px(0),
				NoShrink: true,
			},
		}
		widget.PaintControl = paintSegmentedSegment
		widget.OnEvent = func(event fluidui.Event) {
			if event.Type != fluidui.Change {
				return
			}
			value, ok := event.Value.(string)
			if ok && props.OnChange != nil {
				props.OnChange(value)
			}
		}
		children = append(children, fluidui.Element{Widget: widget})
	}

	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction:  fluidui.Row,
		Padding:    fluidui.AllEdges(SegmentedTrackPadding),
		Gap:        SegmentedGap,
		Width:      fluidui.Percent(100),
		Height:     fluidui.Px(SegmentedHeight),
		MinWidth:   fluidui.Px(0),
		NoShrink:   true,
		AlignItems: fluidui.AlignStretch,
	}, children...).ID(id)
	root.Widget.Disabled = props.Disabled
	root.Widget.Paint = paintSegmentedTrack
	if props.Label != "" || props.Description != "" {
		options := &fluidui.AccessibilityOptions{
			Role:        fluidui.AccessibilityGroup,
			Description: props.Description,
		}
		if props.Label != "" {
			label := props.Label
			options.Label = &label
		}
		root.Widget.Accessibility = options
	}
	return root
}

// segmentedValue normalises an option's stable choice value. Text is the
// reference's identity; the index is a last resort for an empty option.
func segmentedValue(option SegmentedOption, index int) string {
	if option.Value != "" {
		return option.Value
	}
	if option.Text != "" {
		return option.Text
	}
	return strconv.Itoa(index)
}

// paintSegmentedTrack draws the reference's inset track: a single muted,
// 9 px rounded surface without a border, so selected segments and their quiet
// shadow carry the elevation.
func paintSegmentedTrack(r *fluidui.Renderer, bounds fluidui.Rect) {
	if r == nil || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	r.Fill(bounds, SegmentedRadius, r.Theme.Muted)
}

// paintSegmentedSegment draws one segment. The selected surface fades in from
// the native checked progress, hovering adds the reference's 35% surface wash
// to an unselected segment, and the selected segment gains its 3 px lowered
// shadow. Text switches to semibold as soon as selection is retained, matching
// the reference's immediate weight change.
func paintSegmentedSegment(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	if r == nil || w == nil {
		return true
	}
	b := w.Bounds
	if b.W <= 0 || b.H <= 0 {
		return true
	}

	opacity := 1.0
	if state.Disabled {
		opacity = SegmentedDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		checked := segmentedAmount(state.Checked, state.Progress,
			func(progress *fluidui.InteractionProgress) float64 { return progress.Checked }, true)
		hover := segmentedAmount(state.Hovered, state.Progress,
			func(progress *fluidui.InteractionProgress) float64 { return progress.Hover }, !state.Disabled)
		focus := segmentedAmount(state.Focused, state.Progress,
			func(progress *fluidui.InteractionProgress) float64 { return progress.Focus }, !state.Disabled)

		// NanoUI: surface.alpha(selection + hover*0.35*(1-selection)).
		surface := segmentedClamp(checked + hover*SegmentedHoverOpacity*(1-checked))
		if surface > 0.001 {
			style := fluidui.SurfaceStyle{
				Radius: SegmentedSegmentRadius,
				Fill:   fluidui.Paint{Color: segmentedAlpha(r.Theme.Card, surface)},
			}
			if checked > 0.01 {
				shadow := 0.12
				if r.Theme.Dark {
					shadow = 0.4
				}
				style.Shadows = []fluidui.BoxShadow{{
					Y:     1,
					Blur:  3,
					Color: segmentedAlpha(color.NRGBA{A: 255}, shadow*checked),
				}}
			}
			_ = r.DrawSurface(b, style)
		}

		if focus > 0 {
			r.Border(b.Inset(-SegmentedFocusOffset), SegmentedSegmentRadius+SegmentedFocusOffset,
				SegmentedFocusWidth, segmentedAlpha(r.Theme.Ring, focus))
		}

		weight := SegmentedWeight
		if state.Checked {
			weight = SegmentedSelectedWeight
		}
		text := fluidui.Rect{
			X: b.X + SegmentedHorizontalPadding,
			Y: b.Y,
			W: max(0, b.W-2*SegmentedHorizontalPadding),
			H: b.H,
		}
		if text.W > 0 {
			r.Text(text, w.Text, SegmentedFontSize, weight, r.Theme.Foreground, true)
		}
	})
	return true
}

// segmentedAmount reads the retained interaction progress when available and
// falls back to the immediate state flags for hosts that do not run StepEffects.
func segmentedAmount(value bool, progress *fluidui.InteractionProgress, read func(*fluidui.InteractionProgress) float64, enabled bool) float64 {
	if !enabled {
		return 0
	}
	if progress != nil {
		return segmentedClamp(read(progress))
	}
	if value {
		return 1
	}
	return 0
}

func segmentedClamp(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return max(0, min(1, value))
}

// segmentedAlpha scales ink's alpha by the eased amount.
func segmentedAlpha(ink color.NRGBA, amount float64) color.NRGBA {
	ink.A = uint8(math.Round(float64(ink.A) * segmentedClamp(amount)))
	return ink
}
