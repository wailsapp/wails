package nanoui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	// ButtonSize is NanoUI's default label size and padding basis in logical
	// pixels.
	ButtonSize = 14
	// ButtonFontWeight is the medium weight used by NanoUI button labels.
	ButtonFontWeight = 500
	// ButtonRadius is NanoUI's button corner radius. It is intentionally
	// smaller than the card radius so controls read as compact.
	ButtonRadius = 8
	// ButtonDisabledOpacity matches NanoUI's subdued disabled treatment.
	ButtonDisabledOpacity = 0.45
	// ButtonAnimationDuration is the eased hover, focus and press feedback
	// duration. It approximates NanoUI's frame-rate independent smoothing.
	ButtonAnimationDuration = 0.12
	// ButtonShadowBlur and ButtonShadowOffsetY describe the secondary
	// button's tactile, slightly raised edge.
	ButtonShadowBlur    = 2
	ButtonShadowOffsetY = 1
)

// ButtonVariant selects a NanoUI button treatment. The zero value is
// ButtonSecondary, matching the reference widget's default.
type ButtonVariant uint8

const (
	// ButtonSecondary is the calm default action on a light or dark surface.
	ButtonSecondary ButtonVariant = iota
	// ButtonPrimary carries the system blue accent for the main action.
	ButtonPrimary
	// ButtonGhost has no resting surface and only tints on interaction.
	ButtonGhost
	// ButtonDanger uses the system red for destructive actions.
	ButtonDanger
)

// ButtonProps configures a NanoUI button. Size and Icon mirror the reference's
// options; zero Size uses ButtonSize and an invalid Icon omits the symbol.
//
// Trigger, CloseTarget and OnClick retain FluidUI's native button behaviour.
// Label and Description supply accessibility semantics for icon-only buttons
// or when the visible title needs a longer spoken name.
type ButtonProps struct {
	Variant              ButtonVariant
	Size                 float64
	Icon                 lucide.Icon
	Disabled             bool
	Trigger, CloseTarget string
	Label, Description   string
	OnClick              func()
}

// ButtonHeight returns NanoUI's control height for a label size. The reference
// adds half the label size above and below the text line; NanoUI text uses a
// 1.4 line box, which this package also adopts.
func ButtonHeight(size float64) float64 {
	if !finitePositive(size) {
		size = ButtonSize
	}
	return math.Round(size*1.4 + size)
}

// NewButton creates a native NanoUI button. It is a retained FluidUI
// ButtonKind, so keyboard activation, focus traversal, pointer capture,
// tooltips, triggers and accessibility keep their native behaviour. Only the
// appearance is replaced with NanoUI's rounded, calm surface treatment.
func NewButton(id, text string, props ButtonProps) fluidui.Element {
	size := props.Size
	if !finitePositive(size) {
		size = ButtonSize
	}
	element := fluidui.NewButton(text, fluidui.ButtonProps{
		Disabled:    props.Disabled,
		Trigger:     props.Trigger,
		CloseTarget: props.CloseTarget,
		OnClick:     props.OnClick,
	}).ID(id)
	element.Widget.Size = size
	element.Widget.Weight = ButtonFontWeight
	element.Widget.Icons.Leading = props.Icon
	element.Widget.Transition = &fluidui.Transition{Duration: ButtonAnimationDuration, Easing: fluidui.EaseOut}
	element.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		paintButton(r, w, state, props.Variant)
		return true
	}
	element.Widget.Flex = &fluidui.FlexStyle{
		Height:   fluidui.Px(ButtonHeight(size)),
		MinWidth: fluidui.Px(0),
		NoShrink: true,
	}

	if props.Label != "" || props.Description != "" {
		options := &fluidui.AccessibilityOptions{
			Role:        fluidui.AccessibilityButton,
			Description: props.Description,
		}
		if props.Label != "" {
			label := props.Label
			options.Label = &label
		}
		element.Widget.Accessibility = options
	}
	return element
}

// buttonAppearance resolves the reference's variant colours for one animation
// frame. Hover and press are clamped progress values in [0,1].
type buttonAppearance struct {
	fill, border, ink color.NRGBA
	shadow            bool
}

func buttonAppearanceFor(theme fluidui.Theme, variant ButtonVariant, hover, press float64) buttonAppearance {
	hover, press = buttonProgress(hover), buttonProgress(press)
	switch variant {
	case ButtonPrimary, ButtonDanger:
		base := theme.Primary
		ink := theme.PrimaryForeground
		if variant == ButtonDanger {
			base, ink = theme.Destructive, theme.DestructiveForeground
		}
		fill := buttonMix(base, buttonAccentHover(theme), hover*0.6)
		fill = buttonMix(fill, color.NRGBA{A: 255}, press*0.15)
		return buttonAppearance{fill: fill, ink: ink}
	case ButtonGhost:
		fill := buttonAlpha(theme.Secondary, hover)
		fill = buttonMix(fill, theme.Border, press*0.5)
		return buttonAppearance{fill: fill, ink: theme.Foreground}
	default:
		fill := buttonMix(theme.Card, theme.Secondary, hover)
		fill = buttonMix(fill, theme.Border, press*0.5)
		return buttonAppearance{
			fill:   fill,
			border: theme.Border,
			ink:    theme.Foreground,
			shadow: true,
		}
	}
}

// buttonAccentHover is the reference's darker light-mode and lighter dark-mode
// accent used while a primary or danger button is hovered.
func buttonAccentHover(theme fluidui.Theme) color.NRGBA {
	if theme.Dark {
		return fluidui.RGB(0x409cff)
	}
	return fluidui.RGB(0x0071e3)
}

func paintButton(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState, variant ButtonVariant) {
	if r == nil || w == nil {
		return
	}
	hover, press, focus := buttonInteraction(state)
	if state.Disabled {
		hover, press, focus = 0, 0, 0
	}
	appearance := buttonAppearanceFor(r.Theme, variant, hover, press)

	b := w.Bounds
	if b.W <= 0 || b.H <= 0 {
		return
	}
	// NanoUI lowers a pressed button by half a point instead of shrinking it.
	b.Y += press * 0.5

	opacity := 1.0
	if state.Disabled {
		opacity = ButtonDisabledOpacity
	}
	r.WithOpacity(opacity, func() {
		if focus > 0 {
			r.Border(b.Inset(-3), ButtonRadius+3, 3, buttonAlpha(r.Theme.Ring, focus))
		}
		style := fluidui.SurfaceStyle{
			Radius: ButtonRadius,
			Fill:   fluidui.Paint{Color: appearance.fill},
		}
		if appearance.border.A > 0 {
			style.Border = fluidui.Paint{Color: appearance.border}
			style.BorderWidth = 1
		}
		if appearance.shadow {
			shadowAlpha := uint8(15) // 12% shadow at half strength.
			if r.Theme.Dark {
				shadowAlpha = 51 // 40% shadow at half strength.
			}
			style.Shadows = []fluidui.BoxShadow{{
				Y:     ButtonShadowOffsetY,
				Blur:  ButtonShadowBlur,
				Color: color.NRGBA{A: shadowAlpha},
			}}
		}
		_ = r.DrawSurface(b, style)
		paintButtonContent(r, b, w, appearance.ink)
	})
}

// paintButtonContent centres the optional symbol and title with NanoUI's 0.4
// em icon gap. Text is clipped by the button's layout width, which is measured
// from the same label and icon slots.
func paintButtonContent(r *fluidui.Renderer, b fluidui.Rect, w *fluidui.Widget, ink color.NRGBA) {
	size := w.Size
	if !finitePositive(size) {
		size = ButtonSize
	}
	padding := size
	content := fluidui.Rect{X: b.X + padding, Y: b.Y, W: max(0, b.W-2*padding), H: b.H}
	if content.W <= 0 {
		return
	}

	glyph := w.Icons.Leading
	hasIcon := glyph.Valid()
	textWidth, _ := r.Measure(w.Text, size, ButtonFontWeight)
	gap := size * 0.4
	total := textWidth
	if hasIcon {
		total += size
		if w.Text != "" {
			total += gap
		}
	}
	if total <= 0 {
		return
	}

	x := content.X + max(0, (content.W-total)/2)
	y := b.Y + (b.H-size)/2
	if hasIcon {
		paintIcon(r, fluidui.Rect{X: x, Y: y, W: size, H: size}, glyph, size, IconWeightMedium, ink)
		x += size
		if w.Text != "" {
			x += gap
		}
	}
	if w.Text != "" {
		label := fluidui.Rect{X: x, Y: b.Y, W: max(0, content.X+content.W-x), H: b.H}
		r.Text(label, w.Text, size, ButtonFontWeight, ink, false)
	}
}

// buttonInteraction reads the eased progress supplied by FluidUI, falling back
// to the immediate-state flags for hosts that do not run StepEffects.
func buttonInteraction(state fluidui.ControlState) (hover, press, focus float64) {
	if state.Progress != nil {
		return buttonProgress(state.Progress.Hover), buttonProgress(state.Progress.Pressed), buttonProgress(state.Progress.Focus)
	}
	if state.Hovered {
		hover = 1
	}
	if state.Pressed {
		press = 1
	}
	if state.Focused {
		focus = 1
	}
	return hover, press, focus
}

func buttonProgress(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return math.Max(0, math.Min(1, value))
}

func buttonAlpha(ink color.NRGBA, amount float64) color.NRGBA {
	ink.A = uint8(math.Round(float64(ink.A) * buttonProgress(amount)))
	return ink
}

// buttonMix linearly interpolates colours in the same way as the reference,
// including alpha. Fully transparent endpoints keep their channels so a ghost
// button's hover tint fades in over the surrounding surface.
func buttonMix(from, to color.NRGBA, amount float64) color.NRGBA {
	amount = buttonProgress(amount)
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
