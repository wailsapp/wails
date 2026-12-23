package fluidui

func blendMorphTheme(a, b Theme, t float64) Theme {
	out := b
	out.Background = mixColor(a.Background, b.Background, t)
	out.Foreground = mixColor(a.Foreground, b.Foreground, t)
	out.Card = mixColor(a.Card, b.Card, t)
	out.CardForeground = mixColor(a.CardForeground, b.CardForeground, t)
	out.Popover = mixColor(a.Popover, b.Popover, t)
	out.PopoverForeground = mixColor(a.PopoverForeground, b.PopoverForeground, t)
	out.Primary = mixColor(a.Primary, b.Primary, t)
	out.PrimaryForeground = mixColor(a.PrimaryForeground, b.PrimaryForeground, t)
	out.Secondary = mixColor(a.Secondary, b.Secondary, t)
	out.SecondaryForeground = mixColor(a.SecondaryForeground, b.SecondaryForeground, t)
	out.Muted = mixColor(a.Muted, b.Muted, t)
	out.MutedForeground = mixColor(a.MutedForeground, b.MutedForeground, t)
	out.Accent = mixColor(a.Accent, b.Accent, t)
	out.AccentForeground = mixColor(a.AccentForeground, b.AccentForeground, t)
	out.Destructive = mixColor(a.Destructive, b.Destructive, t)
	out.DestructiveForeground = mixColor(a.DestructiveForeground, b.DestructiveForeground, t)
	out.Border = mixColor(a.Border, b.Border, t)
	out.Input = mixColor(a.Input, b.Input, t)
	out.Ring = mixColor(a.Ring, b.Ring, t)
	out.Sidebar = mixColor(a.Sidebar, b.Sidebar, t)
	out.SidebarForeground = mixColor(a.SidebarForeground, b.SidebarForeground, t)
	out.SidebarPrimary = mixColor(a.SidebarPrimary, b.SidebarPrimary, t)
	out.SidebarPrimaryForeground = mixColor(a.SidebarPrimaryForeground, b.SidebarPrimaryForeground, t)
	out.SidebarAccent = mixColor(a.SidebarAccent, b.SidebarAccent, t)
	out.SidebarAccentForeground = mixColor(a.SidebarAccentForeground, b.SidebarAccentForeground, t)
	out.SidebarBorder = mixColor(a.SidebarBorder, b.SidebarBorder, t)
	out.SidebarRing = mixColor(a.SidebarRing, b.SidebarRing, t)
	for i := range out.Chart {
		out.Chart[i] = mixColor(a.Chart[i], b.Chart[i], t)
	}
	out.Radius = a.Radius + (b.Radius-a.Radius)*t
	if t < .5 {
		out.Dark = a.Dark
	}
	return out
}
