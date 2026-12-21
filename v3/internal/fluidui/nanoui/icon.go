package nanoui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// DefaultIconSize is NanoUI's default symbol size in logical pixels. Icons sit
// on the same 16 px rhythm as labels and controls unless a size is supplied.
const DefaultIconSize = 16

// IconWeight selects the line emphasis of a NanoUI icon. The values mirror the
// reference's SF Symbol weights (regular through bold) and are approximated for
// the Lucide line set with proportional stroke widths.
type IconWeight uint8

const (
	// IconWeightRegular is NanoUI's default icon weight.
	IconWeightRegular IconWeight = iota
	// IconWeightMedium is slightly heavier than regular.
	IconWeightMedium
	// IconWeightSemibold emphasizes an active or selected icon.
	IconWeightSemibold
	// IconWeightBold is the heaviest weight for small status marks.
	IconWeightBold
)

// IconProps configures a NanoUI icon. Size is the symbol's own square size;
// Frame optionally places it in a larger square so symbols line up in toolbars
// and beside text. Zero Size uses DefaultIconSize, and zero or invalid Frame
// keeps the element exactly as large as the symbol.
//
// Color nil inherits the active theme's foreground, so icons follow light/dark
// switches. Label optionally names a standalone icon that conveys meaning;
// without a label the icon is presentation-only, like a decorative glyph.
type IconProps struct {
	Size        float64
	Frame       float64
	Weight      IconWeight
	Color       color.Color
	Label       string
	Description string
}

// IconStrokeWidth returns the proportional Lucide stroke width (in 24-unit
// viewBox coordinates) for a NanoUI icon weight. Relative widths keep the line
// weight consistent as the symbol is resized; unknown weights use regular.
func IconStrokeWidth(weight IconWeight) float64 {
	switch weight {
	case IconWeightMedium:
		return 2
	case IconWeightSemibold:
		return 2.25
	case IconWeightBold:
		return 2.5
	default:
		return 1.75
	}
}

// NewIcon creates a non-interactive NanoUI icon leaf. It uses FluidUI's typed
// Lucide geometry and DrawIcon path, so it inherits the renderer's round caps,
// clipping and opacity. A Frame larger than Size centres the symbol in the
// square, matching NanoUI's optional icon frame.
//
// Icons are decoration by default: they do not take focus or input and are
// omitted from accessibility snapshots. Set Label when an icon stands alone as
// meaningful content; interactive icon-only controls should keep their own
// named button semantics instead.
func NewIcon(id string, glyph lucide.Icon, props IconProps) fluidui.Element {
	size := props.Size
	if !finitePositive(size) {
		size = DefaultIconSize
	}
	frame := props.Frame
	if !finitePositive(frame) {
		frame = size
	} else if frame < size {
		frame = size
	}

	ink := props.Color
	weight := props.Weight
	element := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		paintIcon(r, bounds, glyph, size, weight, ink)
	}).ID(id)
	element = element.WithFlex(fluidui.FlexStyle{
		Width:    fluidui.Px(frame),
		Height:   fluidui.Px(frame),
		NoShrink: true,
	})

	options := &fluidui.AccessibilityOptions{
		Role:        fluidui.AccessibilityPresentation,
		Description: props.Description,
	}
	if props.Label != "" {
		label := props.Label
		options.Role = fluidui.AccessibilityText
		options.Label = &label
	}
	element.Widget.Accessibility = options
	return element
}

// paintIcon centres the symbol's Size square inside the element bounds and
// draws it with the active theme colour when no explicit ink is supplied.
func paintIcon(r *fluidui.Renderer, bounds fluidui.Rect, glyph lucide.Icon, size float64, weight IconWeight, ink color.Color) {
	if r == nil || !glyph.Valid() || !finitePositive(size) || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	size = math.Min(size, math.Min(bounds.W, bounds.H))
	if !finitePositive(size) {
		return
	}
	square := fluidui.Rect{
		X: bounds.X + (bounds.W-size)/2,
		Y: bounds.Y + (bounds.H-size)/2,
		W: size,
		H: size,
	}
	_ = r.DrawIcon(square, glyph, fluidui.IconOptions{
		Color:       ink,
		StrokeWidth: IconStrokeWidth(weight),
	})
}

func finitePositive(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}
