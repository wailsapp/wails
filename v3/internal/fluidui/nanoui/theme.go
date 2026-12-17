// Package nanoui provides a NanoUI-inspired native widget set for FluidUI.
//
// Its widgets deliberately live apart from the FluidUI and Nova component
// catalogues. They compose the lower-level FluidUI renderer, layout, input and
// accessibility primitives directly, and use semantic theme tokens so the
// restrained macOS-inspired surfaces remain legible in light and dark modes.
package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Radius is NanoUI's standard control and surface corner radius, in logical pixels.
const Radius = 12

// Light returns NanoUI's system light palette as an independent theme value.
func Light() fluidui.Theme {
	t := fluidui.NeutralLight()
	t.Background, t.Foreground = fluidui.RGB(0xf5f5f7), fluidui.RGB(0x1d1d1f)
	t.Card, t.CardForeground = fluidui.RGB(0xffffff), t.Foreground
	t.Popover, t.PopoverForeground = fluidui.RGB(0xffffff), t.Foreground
	t.Primary, t.PrimaryForeground = fluidui.RGB(0x0a84ff), fluidui.RGB(0xffffff)
	t.Secondary, t.SecondaryForeground = fluidui.RGB(0xececf0), t.Foreground
	t.Muted, t.MutedForeground = fluidui.RGB(0xe0e0e5), fluidui.RGB(0x6e6e73)
	t.Accent, t.AccentForeground = fluidui.RGB(0xe8f2ff), fluidui.RGB(0x0a84ff)
	t.Destructive, t.DestructiveForeground = fluidui.RGB(0xff3b30), fluidui.RGB(0xffffff)
	t.Border, t.Input, t.Ring = fluidui.RGB(0xd2d2d7), fluidui.RGB(0xd2d2d7), fluidui.RGB(0x007aff)
	t.Chart = [5]color.NRGBA{t.Primary, fluidui.RGB(0x34c759), fluidui.RGB(0xff9f0a), t.Destructive, fluidui.RGB(0x5e5ce6)}
	t.Sidebar, t.SidebarForeground = fluidui.RGB(0xffffff), t.Foreground
	t.SidebarPrimary, t.SidebarPrimaryForeground = t.Primary, t.PrimaryForeground
	t.SidebarAccent, t.SidebarAccentForeground = t.Accent, t.AccentForeground
	t.SidebarBorder, t.SidebarRing = t.Border, t.Ring
	t.Radius, t.Dark = 12, false
	return t
}

// Dark returns NanoUI's system dark palette as an independent theme value.
func Dark() fluidui.Theme {
	t := fluidui.NeutralDark()
	t.Background, t.Foreground = fluidui.RGB(0x1c1c1e), fluidui.RGB(0xf5f5f7)
	t.Card, t.CardForeground = fluidui.RGB(0x2c2c2e), t.Foreground
	t.Popover, t.PopoverForeground = fluidui.RGB(0x2c2c2e), t.Foreground
	t.Primary, t.PrimaryForeground = fluidui.RGB(0x0a84ff), fluidui.RGB(0xffffff)
	t.Secondary, t.SecondaryForeground = fluidui.RGB(0x3a3a3c), t.Foreground
	t.Muted, t.MutedForeground = fluidui.RGB(0x48484a), fluidui.RGB(0x98989d)
	t.Accent, t.AccentForeground = fluidui.RGB(0x10345e), fluidui.RGB(0x64b5ff)
	t.Destructive, t.DestructiveForeground = fluidui.RGB(0xff453a), fluidui.RGB(0xffffff)
	t.Border, t.Input, t.Ring = fluidui.RGB(0x48484a), fluidui.RGB(0x48484a), fluidui.RGB(0x0a84ff)
	t.Chart = [5]color.NRGBA{t.Primary, fluidui.RGB(0x30d158), fluidui.RGB(0xffd60a), t.Destructive, fluidui.RGB(0xbf5af2)}
	t.Sidebar, t.SidebarForeground = fluidui.RGB(0x232325), t.Foreground
	t.SidebarPrimary, t.SidebarPrimaryForeground = t.Primary, t.PrimaryForeground
	t.SidebarAccent, t.SidebarAccentForeground = t.Accent, t.AccentForeground
	t.SidebarBorder, t.SidebarRing = t.Border, t.Ring
	t.Radius, t.Dark = 12, true
	return t
}
