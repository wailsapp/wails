package constructor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// lookSkin keeps Constructor's chrome in its own look while the canvas shows the
// project's. A UI has one skin, but the canvas's root carries the project's theme
// as Widget.Theme, so what is being painted can be told from the renderer: a theme
// scopes to its subtree, including what the subtree opens as overlays.
//
// Sizes have no renderer to ask, so they stay the chrome's here. The canvas is
// compiled with the project's, through RenderOptions.Skin.
type lookSkin struct {
	chrome, design fluidui.Skin
	canvas         fluidui.Theme
	// sheen lights a panel's frame from above, over the chrome's own paint.
	sheen func(*fluidui.Renderer, fluidui.Rect)
	// pictures is the skin of a template pictured on the Start screen, by its theme.
	pictures func(fluidui.Theme) (fluidui.Skin, bool)
}

func (s *lookSkin) painting(r *fluidui.Renderer) fluidui.Skin {
	if r.Theme == s.canvas {
		return s.design
	}
	if s.pictures != nil {
		if skin, ok := s.pictures(r.Theme); ok {
			return skin
		}
	}
	return s.chrome
}

func (s *lookSkin) PaintControl(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	return s.painting(r).PaintControl(r, w, state)
}

func (s *lookSkin) PaintFrame(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	return s.painting(r).PaintFrame(r, w, state)
}

func (s *lookSkin) PaintMenuSurface(r *fluidui.Renderer, bounds fluidui.Rect, submenu bool) bool {
	return s.painting(r).PaintMenuSurface(r, bounds, submenu)
}

func (s *lookSkin) PaintMenuItem(r *fluidui.Renderer, item fluidui.MenuItemPaint) bool {
	return s.painting(r).PaintMenuItem(r, item)
}

func (s *lookSkin) PaintSurface(r *fluidui.Renderer, surface *fluidui.SurfacePaint) bool {
	return s.painting(r).PaintSurface(r, surface)
}

func (s *lookSkin) PaintPart(r *fluidui.Renderer, part *fluidui.PartPaint) bool {
	return s.painting(r).PaintPart(r, part)
}

func (s *lookSkin) DockChrome() *fluidui.DockChrome {
	chrome := s.chrome.DockChrome()
	if chrome == nil || chrome.Frame == nil || s.sheen == nil {
		return chrome
	}
	lit := *chrome
	frame, sheen := chrome.Frame, s.sheen
	lit.Frame = func(r *fluidui.Renderer, b fluidui.Rect) {
		frame(r, b)
		sheen(r, b)
	}
	return &lit
}
func (s *lookSkin) Metrics() fluidui.Metrics     { return s.chrome.Metrics() }
func (s *lookSkin) Motion() *fluidui.MotionTheme { return s.chrome.Motion() }

// OwnsSelectionIndicator answers for the chrome, as the question comes with no
// renderer. On the canvas that costs at most a sliding indicator in a preview.
func (s *lookSkin) OwnsSelectionIndicator(kind fluidui.Kind) bool {
	owner, ok := s.chrome.(fluidui.SelectionIndicatorSkin)
	return ok && owner.OwnsSelectionIndicator(kind)
}

// pureLookSkin marks the paint as reusable when both looks allow it.
type pureLookSkin struct{ *lookSkin }

func (pureLookSkin) PaintsOnlyFromArguments() {}

// constructorStyle is Constructor's own look, whatever the project's is.
func constructorStyle() Style {
	family, _ := skins.Lookup(skins.Borealis)
	// A little tighter than Borealis's own corners. The light is the settings' (see
	// Settings.lighting); a project's canvas keeps its own theme's.
	family.Light.Radius, family.Dark.Radius = 6, 6
	return Style{Skin: family.Skin, Light: family.Light, Dark: family.Dark}
}

// wearChrome gives the UI the chrome's skin and the project's for the canvas.
func (e *Editor) wearChrome() {
	if e.own.Skin == nil && e.style.Skin == nil {
		e.look = nil
		e.UI.SetSkin(nil)
		return
	}
	look := &lookSkin{chrome: e.own.Skin, design: e.style.Skin, canvas: e.designTheme(), sheen: e.panelSheen, pictures: e.pictureSkin}
	if look.chrome == nil {
		look.chrome = fluidui.DefaultSkin{}
	}
	if look.design == nil {
		look.design = fluidui.DefaultSkin{}
	}
	e.look = look
	_, chromePure := look.chrome.(fluidui.PureSkin)
	_, designPure := look.design.(fluidui.PureSkin)
	if chromePure && designPure {
		e.UI.SetSkin(pureLookSkin{look})
		return
	}
	e.UI.SetSkin(look)
}

// designTheme is what the canvas draws with: the project's look, in the appearance the
// editor is in or on its way to, which is what a window following the desktop would be.
// A file that fixes its appearance keeps it there, until the toolbar asks to see the other.
func (e *Editor) designTheme() fluidui.Theme {
	dark := e.themeTarget.Dark
	if e.fileMode != "" && !e.chosen {
		dark = e.fileMode == "dark"
	}
	if dark {
		return e.style.Dark
	}
	return e.style.Light
}
