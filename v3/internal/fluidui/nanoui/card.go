package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

const (
	// CardPadding is NanoUI's default card content inset in logical pixels.
	CardPadding = 16
	// CardShadowBlur and CardShadowOffsetY reproduce the reference card's
	// understated, slightly lowered shadow.
	CardShadowBlur    = 16
	CardShadowOffsetY = 4
)

// CardProps configures a card surface. Nil Layout gives the reference's
// vertical stack with 16 logical pixels of padding and no gap. Supplied layouts
// are used as written, so callers that need a different gap, padding or size
// should include it in Layout.
//
// Label and Description supply accessibility semantics for the grouping
// surface. Label is never inferred from card contents.
type CardProps struct {
	Layout      *fluidui.FlexStyle
	Label       string
	Description string
}

// NewCard is a native NanoUI card surface: the theme's card fill, rounded
// corners and a soft shadow. It is a non-interactive grouping container;
// focusable controls placed inside it retain their own native behaviour.
func NewCard(id string, props CardProps, children ...fluidui.Element) fluidui.Element {
	style := fluidui.FlexStyle{
		Direction: fluidui.Column,
		Padding:   fluidui.AllEdges(CardPadding),
		MinWidth:  fluidui.Px(0),
	}
	if props.Layout != nil {
		style = *props.Layout
	}
	card := fluidui.NewFlex(style, children...).ID(id)
	card.Widget.Paint, card.Widget.PaintsPanel = paintCard, true
	card.Widget.Accessibility = &fluidui.AccessibilityOptions{
		Role:        fluidui.AccessibilityGroup,
		Description: props.Description,
	}
	if props.Label != "" {
		label := props.Label
		card.Widget.Accessibility.Label = &label
	}
	return card
}

// paintCard draws the CSS-like card decoration through the shared surface
// primitive, which supports the reference's lowered shadow. The radius follows
// the active theme's base token (RadiusLG is the 1x step): NanoUI's 12-pixel
// base radius maps to 12 logical pixels.
func paintCard(r *fluidui.Renderer, bounds fluidui.Rect) {
	shadow := color.NRGBA{A: 31} // 12% black, NanoUI's light shadow.
	if r.Theme.Dark {
		shadow.A = 102 // 40% black, NanoUI's dark shadow.
	}
	_ = r.DrawSurface(bounds, fluidui.SurfaceStyle{
		Radius: r.Theme.Corner(fluidui.RadiusLG),
		Fill:   fluidui.Paint{Color: r.Theme.Card},
		Shadows: []fluidui.BoxShadow{{
			Y:     CardShadowOffsetY,
			Blur:  CardShadowBlur,
			Color: shadow,
		}},
	})
}
