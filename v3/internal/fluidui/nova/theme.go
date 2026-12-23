// Package nova provides the dark Nova widget set on FluidUI's native controls.
package nova

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Semantic badge variants supplement the engine's action variants.
const (
	Success fluidui.Variant = "success"
	Warning fluidui.Variant = "warning"
	Info    fluidui.Variant = "info"
)

// Dark returns an independent copy of Nova's palette.
func Dark() fluidui.Theme {
	t := fluidui.NeutralDark()
	t.Background, t.Foreground = fluidui.RGB(0x0b1019), fluidui.RGB(0xecf0ff)
	t.Card, t.CardForeground = fluidui.RGB(0x191f2a), t.Foreground
	t.Popover, t.PopoverForeground = fluidui.RGB(0x181e29), t.Foreground
	t.Primary, t.PrimaryForeground = fluidui.RGB(0x2265ff), fluidui.RGB(0xffffff)
	t.Secondary, t.SecondaryForeground = fluidui.RGB(0x252d3c), t.Foreground
	t.Muted, t.MutedForeground = fluidui.RGB(0x222937), fluidui.RGB(0xa5b2cc)
	t.Accent, t.AccentForeground = fluidui.RGB(0x1d3c79), fluidui.RGB(0x85c1ff)
	t.Destructive, t.DestructiveForeground = fluidui.RGB(0xff4d5c), fluidui.RGB(0xff929b)
	t.Border, t.Input, t.Ring = fluidui.RGB(0x323c4d), fluidui.RGB(0x3b465a), fluidui.RGB(0x4193ff)
	t.Radius, t.Dark = 8, true
	t.Sidebar, t.SidebarForeground = fluidui.RGB(0x0e141e), t.Foreground
	t.SidebarPrimary, t.SidebarPrimaryForeground = t.Primary, t.PrimaryForeground
	t.SidebarAccent, t.SidebarAccentForeground = fluidui.RGB(0x142c54), t.AccentForeground
	t.SidebarBorder, t.SidebarRing = t.Border, t.Ring
	t.Chart = [5]color.NRGBA{t.Primary, fluidui.RGB(0x16c67a), fluidui.RGB(0xf2b23e), t.Destructive, fluidui.RGB(0x9274ff)}
	return t
}
