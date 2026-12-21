package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"testing"
)

type themeShape struct {
	bounds Rect
	radius float64
	color  color.Color
}
type themeProbe struct {
	*recordingGPU
	shapes  []themeShape
	text    map[string]color.Color
	clips   map[Rect]float64
	outside map[Rect]float64
	shadows []themeShape
}

func (p *themeProbe) Border(b Rect, radius, _ float64, ink color.Color) {
	p.shapes = append(p.shapes, themeShape{b, radius, ink})
}
func (p *themeProbe) Fill(b Rect, radius float64, ink color.Color) {
	p.shapes = append(p.shapes, themeShape{b, radius, ink})
}
func (p *themeProbe) Text(_ Rect, text string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	p.text[text] = ink
}
func (p *themeProbe) Clip(b Rect, radius float64, draw func()) {
	p.clips[b] = radius
	p.recordingGPU.Clip(b, radius, draw)
}
func (p *themeProbe) Outside(b Rect, radius float64, draw func()) {
	p.outside[b] = radius
	p.recordingGPU.Outside(b, radius, draw)
}
func (p *themeProbe) Shadow(b Rect, radius, _ float64, ink color.Color) {
	p.shadows = append(p.shadows, themeShape{b, radius, ink})
}

func themeProbeRenderer(t *testing.T, theme Theme) (*Renderer, *themeProbe) {
	t.Helper()
	probe := &themeProbe{recordingGPU: &recordingGPU{width: 1200, height: 800, scale: 1, opacity: 1}, text: map[string]color.Color{}, clips: map[Rect]float64{}, outside: map[Rect]float64{}}
	r, err := newGPURenderer(1200, 800, 1, theme, probe)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r, probe
}

func TestSemanticActionColorsAreIndependent(t *testing.T) {
	theme := NeutralLight()
	theme.Secondary, theme.SecondaryForeground = RGB(0x112233), RGB(0x445566)
	theme.Accent, theme.AccentForeground = RGB(0x778899), RGB(0x223344)
	theme.DestructiveForeground = RGB(0x556677)
	r, _ := themeProbeRenderer(t, theme)
	for _, tc := range []struct {
		variant Variant
		state   State
		bg, fg  color.Color
	}{
		{Secondary, State{}, theme.Secondary, theme.SecondaryForeground},
		{Ghost, State{Hovered: true}, theme.Accent, theme.AccentForeground},
		{Outline, State{Hovered: true}, theme.Accent, theme.AccentForeground},
		{Destructive, State{}, theme.Destructive, theme.DestructiveForeground},
	} {
		bg, fg := r.variant(tc.variant, tc.state)
		if bg != tc.bg || fg != tc.fg {
			t.Fatalf("%s uses wrong tokens: %v/%v", tc.variant, bg, fg)
		}
	}
	theme.Secondary = color.NRGBA{}
	if err := r.SetTheme(theme); err != nil {
		t.Fatal(err)
	}
	if bg, _ := r.variant(Secondary, State{}); bg != (color.NRGBA{}) {
		t.Fatal("transparent secondary token treated as absent")
	}
}

func TestSurfaceForegroundScopesAndSidebarTokens(t *testing.T) {
	theme := NeutralLight()
	theme.CardForeground = RGB(0x113355)
	theme.PopoverForeground = RGB(0x224466)
	theme.Sidebar, theme.SidebarForeground = RGB(0x101020), RGB(0xeeccaa)
	theme.SidebarPrimary, theme.SidebarPrimaryForeground = RGB(0x332211), RGB(0xaaccff)
	theme.SidebarAccent, theme.SidebarAccentForeground = RGB(0x456789), RGB(0x987654)
	r, p := themeProbeRenderer(t, theme)
	ui := NewUI()
	if err := ui.AddTree(
		idCard("card", idText("card-text", "Card text")).WithBounds(Rect{W: 220, H: 120}),
		idText("outside", "Outside").WithBounds(Rect{Y: 140, W: 200, H: 20}),
		idPopover("popup", idText("popup-text", "Popover text").WithBounds(Rect{W: 100, H: 20})).Open().WithBounds(Rect{X: 300, Y: 300, W: 200, H: 120}),
	); err != nil {
		t.Fatal(err)
	}
	sidebar, err := ui.AddSidebar(SidebarOptions{ID: "sidebar", Bounds: Rect{X: 500, W: 220, H: 400}, Items: []SidebarItem{{Value: "home", Text: "Home"}}, Active: "home", Header: []Element{idButton("sidebar-primary", "Sidebar action")}})
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{1200, 600} {
		ui.Viewport = Rect{W: width, H: 800}
		if err := ui.Layout(ui.Viewport); err != nil {
			t.Fatal(err)
		}
		if width < 768 {
			if err := sidebar.Open(); err != nil {
				t.Fatal(err)
			}
		}
		ui.DrawPrepared(r)
		r.DropdownItem(Rect{W: 200, H: 32}, SelectOption{Kind: MenuLabel, Label: "Menu section"}, State{})
		for text, want := range map[string]color.Color{"Card text": theme.CardForeground, "Outside": theme.Foreground, "Popover text": theme.PopoverForeground, "Menu section": theme.PopoverForeground, "Home": theme.SidebarAccentForeground, "Sidebar action": theme.SidebarPrimaryForeground} {
			if p.text[text] != want {
				t.Fatalf("width %g: %q ink=%v want=%v", width, text, p.text[text], want)
			}
		}
		if r.Theme != theme {
			t.Fatal("surface theme leaked into renderer")
		}
	}
}

func TestThemeRadiusReachesControlsAndRetainsGeometricCircles(t *testing.T) {
	for _, base := range []float64{0, 10, 20} {
		theme := NeutralLight()
		theme.Radius = base
		r, p := themeProbeRenderer(t, theme)
		b := Rect{W: 100, H: 36}
		r.Button(b, "Button", Default, State{})
		if len(p.shapes) == 0 || p.shapes[0].radius != base*.8 {
			t.Fatal("button ignored radius")
		}
		p.shapes = nil
		r.Card(Rect{W: 200, H: 200})
		if len(p.shapes) == 0 || math.Abs(p.shapes[len(p.shapes)-1].radius-base*1.4) > 1e-8 {
			t.Fatal("card ignored radius")
		}
		p.shapes = nil
		r.Badge(Rect{W: 80, H: 20}, "Badge", Default)
		if p.shapes[0].radius != 10 {
			t.Fatal("pill changed shape with corner radius")
		}
	}
}

func TestRendererThemeChangeRetainsLayersAndRejectsInvalidTheme(t *testing.T) {
	r, p := themeProbeRenderer(t, NeutralLight())
	layer, err := r.layer("retained", 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	next, _ := NewTheme(ThemeBlue, DarkMode)
	if err := r.SetTheme(next); err != nil {
		t.Fatal(err)
	}
	if r.gpu != p || r.layers["retained"] != layer || len(p.layers) != 1 || r.Theme != next || layer.Theme != next || p.closed != 0 {
		t.Fatal("theme change replaced resources")
	}
	bad := next
	bad.Radius = math.NaN()
	if err := r.SetTheme(bad); err == nil || r.Theme != next || layer.Theme != next {
		t.Fatal("invalid theme partly applied")
	}
}

func TestMenuThemeRadiusMatchesClippingAndHighlights(t *testing.T) {
	for _, base := range []float64{0, 10, 24} {
		for _, kind := range []Kind{SelectKind, DropdownKind, ContextMenuKind} {
			t.Run(fmt.Sprintf("%s/radius=%g", kind, base), func(t *testing.T) {
				theme := NeutralLight()
				theme.Radius = base
				r, p := themeProbeRenderer(t, theme)
				ui := NewUI()
				ui.Viewport = Rect{W: 1200, H: 800}
				w := &Widget{ID: "menu", Kind: kind, Bounds: Rect{20, 20, 180, 32}, Options: []SelectOption{{Value: "item", Label: "Item"}}}
				if kind != SelectKind {
					w.Options = append(w.Options, SelectOption{Value: "sub", Label: "Submenu", Children: []SelectOption{{Value: "child", Label: "Child"}}})
				}
				addWidget(t, ui, w)
				if kind == ContextMenuKind {
					if err := ui.OpenContextMenu(w.ID, 50, 50); err != nil {
						t.Fatal(err)
					}
				} else {
					ui.openSelect(w)
				}
				if kind != SelectKind {
					ui.openSubmenu(0, 1, true)
				}
				ui.drawSelectMenu(r)
				for depth := 0; depth <= len(ui.selectMenu.levels); depth++ {
					b := ui.menuPanelBounds(depth).Inset(1)
					if got, ok := p.clips[b]; !ok || got != max(0, base*.8-1) {
						t.Fatalf("panel %d clip radius=%g present=%v, want %g", depth, got, ok, max(0, base*.8-1))
					}
				}
				highlights := 0
				for _, shape := range p.shapes {
					if shape.color == theme.Accent {
						highlights++
						if shape.radius != base*.6 {
							t.Fatalf("highlight radius=%g, want %g", shape.radius, base*.6)
						}
					}
				}
				if highlights != len(ui.selectMenu.levels)+1 {
					t.Fatalf("highlight count=%d, want one per open panel", highlights)
				}
			})
		}
	}
}

func TestComboboxThemeRadiusMatchesBorderShadowAndClip(t *testing.T) {
	for _, base := range []float64{0, 10, 24} {
		t.Run(fmt.Sprintf("radius=%g", base), func(t *testing.T) {
			theme := NeutralDark()
			theme.Radius = base
			r, p := themeProbeRenderer(t, theme)
			ui, w := comboboxFixture(t)
			if err := ui.OpenCombobox(w.ID); err != nil {
				t.Fatal(err)
			}
			popup := ui.byID[w.ID+"::popover"]
			if !ui.drawComboboxPopup(r, popup) {
				t.Fatal("combobox popup was not drawn")
			}
			b := ui.worldBounds(popup)
			if got, ok := p.clips[b]; !ok || got != base*.8 {
				t.Fatalf("content clip radius=%g present=%v", got, ok)
			}
			if got, ok := p.outside[b.Inset(1)]; !ok || got != max(0, base*.8-1) {
				t.Fatalf("shadow mask radius=%g present=%v", got, ok)
			}
			for i, want := range []themeShape{
				{b, base * .8, theme.Popover},
				{b.Inset(-1), base*.8 + 1, alpha(theme.Foreground, .1)},
			} {
				if len(p.shapes) <= i || p.shapes[i] != want {
					t.Fatalf("popup surface/border shapes=%+v", p.shapes)
				}
			}
			if len(p.shadows) != 2 || p.shadows[0].radius != max(0, base*.8-2) || p.shadows[1].radius != max(0, base*.8-1) {
				t.Fatalf("shadow radii do not follow the surface: %+v", p.shadows)
			}
		})
	}
}
