// Package borealis is the Borealis skin: its themes, metrics, motion and paint.
// The widgets are the toolkit's own, so a skin holds no widget of its own.
package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// Neutral surfaces keep attention on the document or data. Iris identifies
// actions and selection in both modes; warm colours remain available for status.
const (
	darkBackground            = 0x24272e
	darkForeground            = 0xf0f1f4
	darkCard                  = 0x2c3038
	darkPopover               = 0x363b45
	darkSecondary             = 0x363b44
	darkMuted                 = 0x343943
	darkMutedForeground       = 0xb3b9c5
	darkAccent                = 0x3d3755
	darkAccentForeground      = 0xe2dafa
	darkBorder                = 0x505866
	darkInput                 = 0x697484
	darkRing                  = 0xb4a5ff
	darkPrimary               = 0x6655d9
	darkDestructive           = 0xef7384
	darkDestructiveForeground = 0x25181d

	lightBackground       = 0xf3f4f6
	lightForeground       = 0x23262f
	lightCard             = 0xffffff
	lightPopover          = 0xffffff
	lightSecondary        = 0xe9ebf0
	lightMuted            = 0xeef0f4
	lightMutedForeground  = 0x646b79
	lightAccent           = 0xeae5fa
	lightAccentForeground = 0x4c3b91
	lightBorder           = 0xd5d8e0
	lightInput            = 0xb5bbc8
	lightRing             = 0x7661df
	lightPrimary          = 0x5b48cc
	lightDestructive      = 0xc03d54
)

// Dark returns FluidUI's graphite palette. Values are copies; customise them
// before passing the theme to a renderer or Game.SetTheme.
func Dark() fluidui.Theme {
	t := fluidui.NeutralDark()
	t.Background = fluidui.RGB(darkBackground)
	t.Foreground = fluidui.RGB(darkForeground)
	t.Card, t.CardForeground = fluidui.RGB(darkCard), t.Foreground
	t.Popover, t.PopoverForeground = fluidui.RGB(darkPopover), t.Foreground
	t.Primary, t.PrimaryForeground = fluidui.RGB(darkPrimary), fluidui.RGB(0xffffff)
	t.Secondary, t.SecondaryForeground = fluidui.RGB(darkSecondary), t.Foreground
	t.Muted, t.MutedForeground = fluidui.RGB(darkMuted), fluidui.RGB(darkMutedForeground)
	t.Accent, t.AccentForeground = fluidui.RGB(darkAccent), fluidui.RGB(darkAccentForeground)
	t.Destructive, t.DestructiveForeground = fluidui.RGB(darkDestructive), fluidui.RGB(darkDestructiveForeground)
	t.Border, t.Input, t.Ring = fluidui.RGB(darkBorder), fluidui.RGB(darkInput), fluidui.RGB(darkRing)
	return finishTheme(t)
}

// Light returns FluidUI's porcelain palette, with the same iris action and
// selection roles as Dark and crisp white working surfaces.
func Light() fluidui.Theme {
	t := fluidui.NeutralLight()
	t.Background, t.Foreground = fluidui.RGB(lightBackground), fluidui.RGB(lightForeground)
	t.Card, t.CardForeground = fluidui.RGB(lightCard), t.Foreground
	t.Popover, t.PopoverForeground = fluidui.RGB(lightPopover), t.Foreground
	t.Primary, t.PrimaryForeground = fluidui.RGB(lightPrimary), fluidui.RGB(0xffffff)
	t.Secondary, t.SecondaryForeground = fluidui.RGB(lightSecondary), t.Foreground
	t.Muted, t.MutedForeground = fluidui.RGB(lightMuted), fluidui.RGB(lightMutedForeground)
	t.Accent, t.AccentForeground = fluidui.RGB(lightAccent), fluidui.RGB(lightAccentForeground)
	t.Destructive, t.DestructiveForeground = fluidui.RGB(lightDestructive), fluidui.RGB(0xffffff)
	t.Border, t.Input, t.Ring = fluidui.RGB(lightBorder), fluidui.RGB(lightInput), fluidui.RGB(lightRing)
	return finishTheme(t)
}

// finishTheme keeps sidebars, chart series and geometry tied to the core roles.
func finishTheme(t fluidui.Theme) fluidui.Theme {
	// The engine's medium corner is 80% of its base. Keep fallback controls
	// on the same six-pixel corner as this family's custom painters.
	t.Radius = Metrics.ControlRadius / .8
	t.Sidebar, t.SidebarForeground = Mix(t.Card, t.Background, .35), t.Foreground
	t.SidebarAccent, t.SidebarAccentForeground = t.Accent, t.AccentForeground
	t.SidebarBorder = Mix(t.Border, t.Background, .25)
	if !t.Dark {
		t.Sidebar = Mix(t.Background, t.Secondary, .45)
		t.SidebarBorder = Mix(t.Border, t.Background, .25)
	}
	if t.Dark {
		t.Chart = [5]color.NRGBA{t.Primary, fluidui.RGB(0x5bbca4), fluidui.RGB(0xd8b16b), t.Destructive, fluidui.RGB(0x7ea8dc)}
	} else {
		t.Chart = [5]color.NRGBA{t.Primary, fluidui.RGB(0x287c69), fluidui.RGB(0xa67523), t.Destructive, fluidui.RGB(0x3e72ad)}
	}
	t.SidebarPrimary, t.SidebarPrimaryForeground = t.Primary, t.PrimaryForeground
	t.SidebarRing = t.Ring
	return t
}
