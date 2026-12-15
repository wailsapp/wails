package borealis

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Skin returns FluidUI's look as a skin. Install it with UI.SetSkin to restyle
// plain ui.* widgets and docking workspaces without calling fluidui.New*. The
// constructors remain for FluidUI's sizing and extra widgets.
func Skin() fluidui.Skin { return skin{} }

type skin struct{ fluidui.DefaultSkin }

// PaintsOnlyFromArguments: FluidUI paints from the widget, its state and the renderer alone
// (fluidui.PureSkin), so what it draws can be copied from the last frame.
func (skin) PaintsOnlyFromArguments() {}

// Borealis paints selection in each tab; the built-in moving indicator would
// add a second highlight beneath globally skinned tabs.
func (skin) OwnsSelectionIndicator(kind fluidui.Kind) bool {
	return kind == fluidui.TabKind || kind == fluidui.ToggleGroupKind
}

func init() {
	// (they paint from the widget, its state and the renderer alone)
	fluidui.RegisterPurePainter(uihost.Key{}, PaintControl)
	fluidui.RegisterPurePainter(uihost.Key{}, paintSelection)
	fluidui.RegisterPurePainter(uihost.Key{}, paintLabel)
	fluidui.RegisterPurePainter(uihost.Key{}, PaintWorkspaceTab)
	fluidui.RegisterPurePainter(uihost.Key{}, paintWorkspaceControl)
	fluidui.RegisterPurePaint(uihost.Key{}, paintWorkspaceFrame)
	fluidui.RegisterPurePaint(uihost.Key{}, paintWorkspaceBar)
}

func (skin) PaintControl(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	switch w.Kind {
	case fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.RadioKind:
		return paintSelection(r, w, s)
	case fluidui.TabKind:
		return paintTab(r, w, s)
	}
	return PaintControl(r, w, s)
}

// DrawsLight says Borealis draws Theme.Lights.
func (skin) DrawsLight() bool { return true }

func (skin) PaintFrame(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	return PaintFrame(r, w, s)
}

func (skin) DockChrome() *fluidui.DockChrome { return WorkspaceChrome() }

func (skin) Metrics() fluidui.Metrics { return Metrics }

// Motion supplies quiet state feedback without moving ordinary layouts or
// animating their entrance.
func (skin) Motion() *fluidui.MotionTheme {
	return &fluidui.MotionTheme{
		Control:   fluidui.Transition{Duration: .12, Easing: fluidui.EaseOut},
		Selection: fluidui.Transition{Duration: .16, Easing: fluidui.EaseOut},
		// A change of light or dark is a quick fade that slows as it lands: long enough to
		// follow, short enough not to wait for.
		Theme: fluidui.Transition{Duration: .25, Easing: fluidui.EaseOut},
	}
}
