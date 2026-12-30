// australis-showcase is a macOS-style documentation app for the base Australis
// components: a collapsible Finder-style sidebar, one demo per item, and for
// each demo an interactive preview with its Go source one tab away.
package main

import (
	"fmt"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	sidebarID = "sidebar"
	scrollID  = "content-scroll"
)

type showcaseApp struct {
	ui      *fluidui.UI
	sidebar *fluidui.SourceList
	title   *fluidui.Widget
	pages   map[string]*fluidui.Widget
	demos   map[string]demo
	current string
	dark    bool
	// onTheme is set by the host to restyle the renderer.
	onTheme func(dark bool)
}

// newApp builds the whole UI. It touches no GPU, so it runs under go test.
func newApp() (*showcaseApp, error) {
	a := &showcaseApp{ui: fluidui.NewUI(), pages: map[string]*fluidui.Widget{}, demos: map[string]demo{}}

	var sections []fluidui.SourceListSection
	var pages []fluidui.Element
	for _, s := range catalog {
		section := fluidui.SourceListSection{Title: s.Title}
		for _, d := range s.Demos {
			src, err := sourceOf(d.Build)
			if err != nil {
				return nil, err
			}
			if d.Mount != nil { // the Code tab shows everything that builds the demo
				mount, err := sourceOf(d.Mount)
				if err != nil {
					return nil, err
				}
				src += "\n\n" + mount
			}
			page := fluidui.Showcase(a.ui, "page-"+d.ID, fluidui.ShowcaseProps{Title: d.Title, Description: d.Description, Demo: d.Build(), Source: src})
			page.Widget.Hidden = true
			a.pages[d.ID], a.demos[d.ID] = page.Widget, d
			pages = append(pages, page)
			section.Items = append(section.Items, fluidui.SourceListItem{ID: d.ID, Title: d.Title, Icon: d.Icon})
		}
		sections = append(sections, section)
	}

	first := catalog[0].Demos[0].ID
	sidebar, err := fluidui.NewSourceList(sidebarID, fluidui.SourceListProps{Sections: sections, Selected: first, OnSelect: a.show})
	if err != nil {
		return nil, err
	}
	a.sidebar = sidebar

	a.title = fluidui.NewText("", fluidui.TextProps{Size: 15, Weight: 600}).ID("toolbar-title").WithFlex(fluidui.FlexStyle{Grow: 1}).Widget
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Gap: 8, Height: fluidui.Px(52), Width: fluidui.Percent(100), NoShrink: true,
		Padding: fluidui.Edges{Left: 12, Right: 16}},
		fluidui.SourceListToggle(sidebar).ID("sidebar-toggle"),
		fluidui.Element{Widget: a.title},
		a.themeButton()).ID("toolbar")
	toolbar.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 0, r.Theme.Background)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 1}, 0, r.Theme.Border)
	}

	stack := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.AllEdges(32), Gap: 0}, pages...).ID("pages")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, stack).ID(scrollID).WithFlex(fluidui.FlexStyle{Grow: 1, Width: fluidui.Percent(100), MinHeight: fluidui.Px(0)})
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Height: fluidui.Percent(100), MinWidth: fluidui.Px(0)}, toolbar, scroll).ID("content")
	root := fluidui.SourceListLayout(sidebar, content).ID("app")
	if err := a.ui.AddTree(root); err != nil {
		return nil, err
	}
	for _, s := range catalog {
		for _, d := range s.Demos {
			if d.Mount == nil {
				continue
			}
			if err := d.Mount(a.ui, d.ID+"-host"); err != nil {
				return nil, fmt.Errorf("%s: %w", d.ID, err)
			}
		}
	}
	a.show(first)
	return a, nil
}

// show opens a demo on the right.
func (a *showcaseApp) show(id string) {
	d, ok := a.demos[id]
	if !ok {
		return
	}
	for pid, page := range a.pages {
		page.Hidden = pid != id
	}
	a.current = id
	a.title.Text = d.Title
	_ = a.ui.ScrollTo(scrollID, 0, 0)
}

// onKey handles window shortcuts: ⌘B toggles the sidebar.
func (a *showcaseApp) onKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyB && mods.Meta {
		a.sidebar.Toggle()
		return true
	}
	return false
}

func (a *showcaseApp) String() string { return fmt.Sprintf("showcase(%s)", a.current) }

// themeButton switches between light and dark: a ghost icon button, as in a
// macOS toolbar.
func (a *showcaseApp) themeButton() fluidui.Element {
	b := fluidui.NewButton("", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { a.setDark(!a.dark) }}).ID("theme-toggle").
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(34), Height: fluidui.Px(30), NoShrink: true})
	b.Widget.Tooltip = "Toggle dark mode"
	b.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		t := r.Theme
		ink := t.MutedForeground
		if s.Hovered || s.Pressed || s.Focused {
			r.Fill(w.Bounds, 6, color.NRGBA(tint(t, .92)))
			ink = t.Foreground
		}
		icon := lucide.Moon
		if t.Dark {
			icon = lucide.Sun
		}
		_ = r.DrawIcon(w.Bounds.Inset(6), icon, fluidui.IconOptions{Color: ink, StrokeWidth: 1.75})
		return true
	}
	return b
}

func (a *showcaseApp) setDark(on bool) {
	a.dark = on
	if a.onTheme != nil {
		a.onTheme(on)
	}
}

// tint mixes the theme's foreground into its background.
func tint(t fluidui.Theme, amount float64) color.NRGBA {
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*amount + .5) }
	return color.NRGBA{mix(t.Foreground.R, t.Background.R), mix(t.Foreground.G, t.Background.G), mix(t.Foreground.B, t.Background.B), mix(t.Foreground.A, t.Background.A)}
}
