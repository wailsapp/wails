package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

const (
	// BadgeFontSize is NanoUI's 11-point badge label size.
	BadgeFontSize = 11
	// BadgeFontWeight is the semibold weight used by the reference badge.
	BadgeFontWeight = 600
	// BadgePaddingX and BadgePaddingY are the reference's 8 x 2 logical-pixel
	// label inset. They produce the compact pill height without a fixed size.
	BadgePaddingX = 8
	BadgePaddingY = 2
	// BadgeRadius is the reference's 10-pixel corner radius. A badge is shorter
	// than twice the radius, so the painted corners resolve to a full pill.
	BadgeRadius = 10
	// BadgeBackgroundOpacity is the reference's 15% tint of the selected colour.
	BadgeBackgroundOpacity = 0.15
)

// BadgeVariant selects which NanoUI theme token supplies the badge ink and the
// tinted background. The zero value is BadgeAccent, the reference's blue accent
// badge, which is the most common treatment.
type BadgeVariant uint8

const (
	// BadgeAccent uses the theme's system blue accent.
	BadgeAccent BadgeVariant = iota
	// BadgeSuccess uses the theme's green chart token.
	BadgeSuccess
	// BadgeWarning uses the theme's orange chart token.
	BadgeWarning
	// BadgeDanger uses the theme's destructive red.
	BadgeDanger
	// BadgeNeutral uses the muted foreground for quiet metadata.
	BadgeNeutral
)

// BadgeProps configures a badge. Variant maps NanoUI's colour parameter onto
// the theme tokens above.
//
// Label overrides the visible text for assistive technology when a badge is an
// abbreviation or a bare number; an empty Label uses the visible text.
// Description adds optional context such as what a count means. Badges are
// static labels, so they have no hover, focus, pressed or disabled state and
// never enter the keyboard focus order.
type BadgeProps struct {
	Variant     BadgeVariant
	Label       string
	Description string
}

// NewBadge creates NanoUI's compact pill badge: an 8 x 2 inset around an
// 11-point semibold label, a 10-pixel rounded background tinted to 15% of the
// variant colour, and the same colour at full strength for the text.
//
// The badge is a non-interactive flex row, so FluidUI's native layout measures
// it from the label. Its surface and text resolve against the active light or
// dark theme on every frame. The visible label is exposed as static text; an
// explicitly supplied Label or Description refines that accessible name.
func NewBadge(id, text string, props BadgeProps) fluidui.Element {
	label := fluidui.NewText(text, fluidui.TextProps{
		Size:   BadgeFontSize,
		Weight: BadgeFontWeight,
	}).ID(id + "::text")
	label.Widget.FontFamily = fluidui.SansFont
	label.Widget.Flex = &fluidui.FlexStyle{Height: fluidui.Px(BadgeFontSize * 1.4), NoShrink: true}
	label.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, _ fluidui.ControlState) bool {
		if r == nil || w == nil {
			return true
		}
		r.Text(w.Bounds, w.Text, w.Size, w.Weight, badgeInk(r.Theme, props.Variant), false)
		return true
	}
	// The badge surface carries the accessible name; the visual label must not
	// appear as a second node with the same text.
	label.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation}

	badge := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row,
		Padding: fluidui.Edges{
			Top:    BadgePaddingY,
			Right:  BadgePaddingX,
			Bottom: BadgePaddingY,
			Left:   BadgePaddingX,
		},
		AlignItems: fluidui.AlignCenter,
		NoShrink:   true,
	}, label).ID(id)
	badge.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		if r == nil || bounds.W <= 0 || bounds.H <= 0 {
			return
		}
		r.Fill(bounds, BadgeRadius, badgeTint(badgeInk(r.Theme, props.Variant)))
	}

	name := props.Label
	if name == "" {
		name = text
	}
	badge.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Role:        fluidui.AccessibilityText,
		Label:       &name,
		Description: props.Description,
	}
	return badge
}

// badgeInk resolves a variant against the active theme. Unknown variants fall
// back to the accent so zero and forward-compatible values stay deterministic.
func badgeInk(theme fluidui.Theme, variant BadgeVariant) color.NRGBA {
	switch variant {
	case BadgeSuccess:
		return theme.Chart[1]
	case BadgeWarning:
		return theme.Chart[2]
	case BadgeDanger:
		return theme.Destructive
	case BadgeNeutral:
		return theme.MutedForeground
	default:
		return theme.Primary
	}
}

// badgeTint lowers the ink alpha to the reference's 15% for the background.
func badgeTint(ink color.NRGBA) color.NRGBA {
	ink.A = uint8(math.Round(float64(ink.A) * BadgeBackgroundOpacity))
	return ink
}
