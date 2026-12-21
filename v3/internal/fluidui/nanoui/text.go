package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

// TextMinimumContrast is the minimum WCAG 2.1 contrast ratio NanoUI uses for
// readable body text against the theme's background and card surfaces.
const TextMinimumContrast = 4.5

// TextVariant selects one step in NanoUI's system type scale. The zero value is
// the body style, so a text element with no options remains a quiet paragraph.
type TextVariant uint8

const (
	// TextBody is NanoUI's default running text.
	TextBody TextVariant = iota
	// TextCaption is the quietest supporting label.
	TextCaption
	// TextFootnote is supporting text below a control or value.
	TextFootnote
	// TextLabel emphasizes the name of a nearby value or control.
	TextLabel
	// TextHeadline introduces a small group.
	TextHeadline
	// TextTitle names a surface or section.
	TextTitle
	// TextLargeTitle is reserved for a window or page heading.
	TextLargeTitle
)

// TextTone selects a semantic text colour from the active theme.
type TextTone uint8

const (
	// TextToneDefault uses the theme foreground for primary reading text.
	TextToneDefault TextTone = iota
	// TextToneMuted uses the theme's muted foreground for supporting text.
	TextToneMuted
	// TextTonePrimary uses the system accent for an emphasized value or link.
	TextTonePrimary
	// TextToneDestructive uses the theme's destructive colour for warnings.
	TextToneDestructive
)

// TextProps configures a NanoUI text element. Variant and Tone carry the
// default treatment. Size and Weight are optional escape hatches for existing
// layouts; zero keeps the variant's system value.
type TextProps struct {
	Variant TextVariant
	Tone    TextTone
	Size    float64
	Weight  int
}

// TextMetrics returns the system size and weight for a variant. Unknown
// variants resolve to TextBody so the zero value and forward-compatible values
// both remain readable.
func TextMetrics(variant TextVariant) (size float64, weight int) {
	switch variant {
	case TextCaption:
		return 11, 400
	case TextFootnote:
		return 12, 400
	case TextLabel:
		return 13, 500
	case TextHeadline:
		return 17, 600
	case TextTitle:
		return 20, 600
	case TextLargeTitle:
		return 28, 700
	default:
		return 13, 400
	}
}

// NewText creates a NanoUI text leaf using the system sans face, the variant's
// size and weight, and a semantic theme tone. Text is exposed to accessibility
// as static text with its contents as the name; layout remains owned by the
// hosting flex container.
func NewText(id, value string, props TextProps) fluidui.Element {
	size, weight := TextMetrics(props.Variant)
	if validTextSize(props.Size) {
		size = props.Size
	}
	if props.Weight > 0 {
		weight = props.Weight
	}
	element := fluidui.NewText(value, fluidui.TextProps{Size: size, Weight: weight}).ID(id)
	element.Widget.FontFamily = fluidui.SansFont
	element.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.Px(size * 1.4), NoShrink: true}
	element.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		if r == nil || w == nil {
			return true
		}
		r.Text(w.Bounds, w.Text, w.Size, w.Weight, textInk(r.Theme, props.Tone), false)
		return true
	}
	return element
}

func validTextSize(size float64) bool {
	return size > 0 && !math.IsNaN(size) && !math.IsInf(size, 0)
}

// textInk resolves a tone against the active theme. Accent and destructive
// colours are darkened or lightened towards the foreground when needed so small
// text keeps at least TextMinimumContrast on both the background and card
// tokens, including after a light/dark theme switch.
func textInk(theme fluidui.Theme, tone TextTone) color.NRGBA {
	var ink color.NRGBA
	switch tone {
	case TextToneMuted:
		ink = theme.MutedForeground
	case TextTonePrimary:
		ink = theme.Primary
	case TextToneDestructive:
		ink = theme.Destructive
	default:
		ink = theme.Foreground
	}
	return readableTextInk(theme, ink)
}

func readableTextInk(theme fluidui.Theme, ink color.NRGBA) color.NRGBA {
	if textContrastOK(theme, ink) {
		return ink
	}
	const steps = 16
	for step := 1; step <= steps; step++ {
		candidate := mixInk(ink, theme.Foreground, float64(step)/steps)
		if textContrastOK(theme, candidate) {
			return candidate
		}
	}
	return theme.Foreground
}

func textContrastOK(theme fluidui.Theme, ink color.NRGBA) bool {
	return contrastRatio(ink, theme.Background) >= TextMinimumContrast &&
		contrastRatio(ink, theme.Card) >= TextMinimumContrast
}

func mixInk(from, to color.NRGBA, amount float64) color.NRGBA {
	amount = math.Max(0, math.Min(1, amount))
	channel := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*amount))
	}
	return color.NRGBA{
		R: channel(from.R, to.R),
		G: channel(from.G, to.G),
		B: channel(from.B, to.B),
		A: channel(from.A, to.A),
	}
}

func contrastRatio(a, b color.NRGBA) float64 {
	high, low := relativeLuminance(a), relativeLuminance(b)
	if high < low {
		high, low = low, high
	}
	return (high + .05) / (low + .05)
}

func relativeLuminance(c color.NRGBA) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .03928 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*channel(c.R) + .7152*channel(c.G) + .0722*channel(c.B)
}
