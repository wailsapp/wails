package setupui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// themeJSON is the web wizard's palette as theme tokens: Tailwind's gray scale for
// text and surfaces, and Wails red for the accent. The web wizard's card is
// translucent over a backdrop, so the card and sidebar tokens carry its alpha.
const themeJSON = `{
  "extends": "borealis",
  "tokens": {
    "background": "#f9fafb",
    "foreground": "#111827",
    "card": "#ffffffd9",
    "cardForeground": "#111827",
    "popover": "#ffffff",
    "popoverForeground": "#111827",
    "primary": "#dc2626",
    "primaryForeground": "#ffffff",
    "secondary": "#f3f4f6",
    "secondaryForeground": "#374151",
    "muted": "#f3f4f6",
    "mutedForeground": "#6b7280",
    "accent": "#ffffff",
    "accentForeground": "#111827",
    "destructive": "#dc2626",
    "destructiveForeground": "#ffffff",
    "border": "#e5e7eb",
    "input": "#d1d5db",
    "ring": "#ef4444",
    "sidebar": "#f3f4f680",
    "sidebarForeground": "#111827",
    "sidebarBorder": "#e5e7eb",
    "radius": "8px"
  },
  "dark": {
    "background": "#0f0f0f",
    "foreground": "#ffffff",
    "card": "#0a0e16d9",
    "cardForeground": "#ffffff",
    "popover": "#1f2937",
    "popoverForeground": "#ffffff",
    "primary": "#f87171",
    "primaryForeground": "#ffffff",
    "secondary": "#1f2937",
    "secondaryForeground": "#d1d5db",
    "muted": "#11182780",
    "mutedForeground": "#9ca3af",
    "accent": "#1f2937cc",
    "accentForeground": "#ffffff",
    "destructive": "#ef4444",
    "destructiveForeground": "#ffffff",
    "border": "#ffffff1a",
    "input": "#4b5563",
    "ring": "#ef4444",
    "sidebar": "#0a0e1666",
    "sidebarForeground": "#ffffff",
    "sidebarBorder": "#ffffff1a"
  }
}`

// Theme is the wizard's look, light and dark.
func Theme() (skins.Family, error) {
	return skins.ParseTheme("wails-setup", []byte(themeJSON))
}

// rgb is a Tailwind colour.
func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// alpha is c at a Tailwind opacity such as /50.
func alpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(a*255 + 0.5)
	return c
}

// The Tailwind colours the web wizard uses.
var (
	white      = rgb(0xffffff)
	black      = rgb(0x000000)
	gray50     = rgb(0xf9fafb)
	gray100    = rgb(0xf3f4f6)
	gray200    = rgb(0xe5e7eb)
	gray300    = rgb(0xd1d5db)
	gray400    = rgb(0x9ca3af)
	gray500    = rgb(0x6b7280)
	gray600    = rgb(0x4b5563)
	gray700    = rgb(0x374151)
	gray800    = rgb(0x1f2937)
	gray900    = rgb(0x111827)
	red400     = rgb(0xf87171)
	red500     = rgb(0xef4444)
	red600     = rgb(0xdc2626)
	green500   = rgb(0x22c55e)
	green600   = rgb(0x16a34a)
	green700   = rgb(0x15803d)
	blue400    = rgb(0x60a5fa)
	blue500    = rgb(0x3b82f6)
	blue600    = rgb(0x2563eb)
	amber500   = rgb(0xf59e0b)
	orange500  = rgb(0xf97316)
	yellow400  = rgb(0xfacc15)
	purple400  = rgb(0xc084fc)
	dockerBlue = rgb(0x1d63ed)
	deepDark   = rgb(0x0a0e16)
)

// pick is the light or the dark value of a Tailwind "x dark:y" pair, for the
// theme r draws in.
func pick(r *fluidui.Renderer, light, dark color.NRGBA) color.NRGBA {
	if r.Theme.Dark {
		return dark
	}
	return light
}

// pick2 is pick for a number.
func pick2(r *fluidui.Renderer, light, dark float64) float64 {
	if r.Theme.Dark {
		return dark
	}
	return light
}
