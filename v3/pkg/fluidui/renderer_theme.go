package fluidui

import "fmt"

// SetTheme changes the palette without replacing GPU targets, fonts, shaders or
// layers. Repaint afterwards; native applications should use stage.Stage.SetTheme
// to invalidate an on-demand frame as well. Call on the rendering goroutine.
func (r *Renderer) SetTheme(theme Theme) error {
	if r == nil {
		return fmt.Errorf("theme requires a renderer")
	}
	if err := theme.Validate(); err != nil {
		return err
	}
	r.applyTheme(theme)
	return nil
}

func (r *Renderer) applyTheme(theme Theme) {
	r.Theme = theme
	for _, layer := range r.layers {
		layer.applyTheme(theme)
	}
}

// withSurface selects the foreground appropriate to the current component
// surface. A copy keeps scoped colours from leaking into sibling components.
func (r *Renderer) withSurface(surface themeSurface, draw func()) {
	if surface == defaultSurface {
		draw()
		return
	}
	previous := r.Theme
	switch surface {
	case cardSurface:
		r.Theme.Foreground = previous.CardForeground
	case popoverSurface:
		r.Theme.Foreground = previous.PopoverForeground
	case sidebarSurface:
		r.Theme.Background, r.Theme.Foreground = previous.Sidebar, previous.SidebarForeground
		r.Theme.Primary, r.Theme.PrimaryForeground = previous.SidebarPrimary, previous.SidebarPrimaryForeground
		r.Theme.Secondary, r.Theme.SecondaryForeground = previous.SidebarAccent, previous.SidebarAccentForeground
		r.Theme.Accent, r.Theme.AccentForeground = previous.SidebarAccent, previous.SidebarAccentForeground
		r.Theme.Border, r.Theme.Ring = previous.SidebarBorder, previous.SidebarRing
	case selectedRowSurface:
		r.Theme.MutedForeground = previous.Foreground
	}
	defer func() { r.Theme = previous }()
	draw()
}

type themeSurface uint8

const (
	defaultSurface themeSurface = iota
	cardSurface
	popoverSurface
	sidebarSurface
	selectedRowSurface
)

func widgetSurface(w *Widget) themeSurface {
	if w.surface != defaultSurface {
		return w.surface
	}
	switch w.Kind {
	case FlexKind, CollapsibleKind, CollapsibleContentKind:
		if w.Variant == Outline {
			return cardSurface
		}
	case PopoverKind, HoverCardKind:
		return popoverSurface
	}
	return defaultSurface
}
