package fluidui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// Theme is a complete, value-based palette. Start with a preset and customise
// its fields. Colors are unpremultiplied sRGB; alpha is preserved. Theme values
// can be copied and compared, and never share mutable maps or slices.
type Theme struct {
	Background, Foreground                   color.NRGBA
	Card, CardForeground                     color.NRGBA
	Popover, PopoverForeground               color.NRGBA
	Primary, PrimaryForeground               color.NRGBA
	Secondary, SecondaryForeground           color.NRGBA
	Muted, MutedForeground                   color.NRGBA
	Accent, AccentForeground                 color.NRGBA
	Destructive, DestructiveForeground       color.NRGBA
	Border, Input, Ring                      color.NRGBA
	Chart                                    [5]color.NRGBA
	Sidebar, SidebarForeground               color.NRGBA
	SidebarPrimary, SidebarPrimaryForeground color.NRGBA
	SidebarAccent, SidebarAccentForeground   color.NRGBA
	SidebarBorder, SidebarRing               color.NRGBA
	// Radius is the base corner radius in logical pixels (10 in shadcn presets;
	// tweakcn presets retain their own values).
	// Zero makes token-based corners square; circles and pills remain round.
	Radius float64
	Dark   bool
	// Lights are the lights a skin that draws them lights the look with, up to
	// MaxLights. A light whose Intensity is zero is off, and with every light off,
	// the zero value, the look is flat. Experimental.
	Lights [MaxLights]Light
}

// MaxLights is how many lights a theme has.
const MaxLights = 4

// Light is one soft light over the window. Raised surfaces catch it on the edge
// that faces it and cast a shadow away from it; fields sit below the surface around
// them, in shadow under the edge that faces it. Skins that do not draw light
// ignore it. Experimental.
type Light struct {
	// Intensity is how strongly it falls: 0 is off, 1 a normal light, and 2, the
	// most, a strong one.
	Intensity float64
	// Color is the light's colour. The zero value is white.
	Color color.NRGBA
	// Angle is where it stands, in degrees clockwise from straight above the
	// window's top edge: 0 above, 90 to the right, -90 to the left.
	Angle float64
	// Height is how high it stands: 1, or zero, is as high as it comes. A lower
	// light casts longer, softer shadows.
	Height float64
}

// Lit reports whether any of the theme's lights is on.
func (t Theme) Lit() bool {
	for _, light := range t.Lights {
		if light.Intensity > 0 {
			return true
		}
	}
	return false
}

// ThemeMode selects an explicit colour scheme. Applications may resolve an OS
// preference themselves and apply the corresponding theme on the UI goroutine.
type ThemeMode uint8

const (
	LightMode ThemeMode = iota
	DarkMode
)

// RGB returns an opaque colour from a 24-bit hexadecimal RGB value.
func RGB(value uint32) color.NRGBA {
	return color.NRGBA{uint8(value >> 16), uint8(value >> 8), uint8(value), 255}
}
func rgb(value uint32) color.NRGBA { return RGB(value) }

// NewTheme returns an independent copy of a built-in Australis palette. Unknown
// presets and modes are errors; custom themes are ordinary Theme values.
func NewTheme(preset ThemePreset, mode ThemeMode) (Theme, error) {
	if mode != LightMode && mode != DarkMode {
		return Theme{}, fmt.Errorf("unknown theme mode %d", mode)
	}
	pair, ok := themePresets[preset]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme preset %q", preset)
	}
	return pair[mode], nil
}

func NeutralLight() Theme { return themePresets[ThemeNeutral][LightMode] }
func NeutralDark() Theme  { return themePresets[ThemeNeutral][DarkMode] }

// Validate checks geometry before a theme is applied. All color.NRGBA values,
// including fully transparent black, are intentional values, never sentinels.
func (t Theme) Validate() error {
	if !finite(t.Radius) || t.Radius < 0 || t.Radius > 16384 {
		return fmt.Errorf("theme radius must be finite and between 0 and 16384 logical pixels")
	}
	return nil
}

// CornerRadius names the scale derived from Theme.Radius.
type CornerRadius uint8

const (
	RadiusSM CornerRadius = iota
	RadiusMD
	RadiusLG
	RadiusXL
	Radius2XL
	Radius3XL
	Radius4XL
)

// Corner derives a logical-pixel radius using shadcn's radius scale. Unknown
// sizes resolve to the base radius. Insets and focus-ring offsets stay in pixels.
func (t Theme) Corner(size CornerRadius) float64 {
	factors := [...]float64{.6, .8, 1, 1.4, 1.8, 2.2, 2.6}
	if int(size) >= len(factors) {
		return t.Radius
	}
	return t.Radius * factors[size]
}

func alpha(c color.Color, a float64) color.Color { return paintcolor.WithOpacity(c, a) }

// Selected is the fill of a chosen row, in a list, a table or a tree. Its text stays
// Foreground. Accent cannot do this job: in most palettes it is a hover wash within a
// shade of Background, so a chosen row would look like any other once the pointer
// left. This is Primary over Background, strong enough to tell from Background and
// never so strong that Foreground cannot be read on it. A Primary too pale to do
// that gives way to Foreground, which by definition stands off Background.
func (t Theme) Selected() color.NRGBA {
	const step, most = .02, .6
	tint := t.Primary
	if contrast(tint, t.Background) < 2*selectedContrast {
		tint = t.Foreground
	}
	share := .14
	if t.Dark {
		share = .24
	}
	fill := mixColor(t.Background, tint, share)
	for share < most && contrast(fill, t.Background) < selectedContrast {
		share += step
		next := mixColor(t.Background, tint, share)
		if contrast(next, t.Foreground) < selectedInkContrast {
			break
		}
		fill = next
	}
	return fill
}

const (
	// selectedContrast is how far a chosen row stands from its background, and
	// selectedInkContrast what its text keeps. The first is short of the 3:1 asked
	// of a control's edge because the row's fill is wide, and text on it is not.
	selectedContrast    = 1.3
	selectedInkContrast = 4.5
)

// contrast is the WCAG ratio between two colours.
func contrast(a, b color.Color) float64 {
	first, second := relativeLuminance(a), relativeLuminance(b)
	return (max(first, second) + .05) / (min(first, second) + .05)
}

func relativeLuminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linear := func(channel uint32) float64 {
		value := float64(channel) / 0xffff
		if value <= .04045 {
			return value / 12.92
		}
		return math.Pow((value+.055)/1.055, 2.4)
	}
	return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
}
