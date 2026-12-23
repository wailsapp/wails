package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

// themeMorph is a theme change in progress.
type themeMorph struct {
	from, to fluidui.Theme
	started  time.Time
	timing   fluidui.Transition
}

// SetTheme applies a complete theme and invalidates the retained frame. Widget
// values, focus, scrolling and native GPU resources are preserved. Like widget
// mutations, call it on the UI goroutine (for example, from an event callback).
func (g *Stage) SetTheme(theme fluidui.Theme) error {
	if g == nil || g.Renderer == nil {
		return fmt.Errorf("theme requires a game renderer")
	}
	if err := theme.Validate(); err != nil {
		return err
	}
	if g.Preferences != nil {
		g.Preferences.overrideTheme(theme)
	}
	return g.showTheme(theme)
}

// showTheme ends any morph and displays theme at once.
func (g *Stage) showTheme(theme fluidui.Theme) error {
	g.morph = nil
	if g.Renderer.Theme == theme {
		return nil
	}
	if err := g.Renderer.SetTheme(theme); err != nil {
		return err
	}
	g.themeFrame(theme)
	g.Invalidate()
	return nil
}

// MorphTheme blends the displayed colors into theme using the UI's Motion.Theme
// timing, and is otherwise the same as SetTheme. A second call retargets from the
// colors on screen. Reduced motion, or no timing, changes the theme immediately.
func (g *Stage) MorphTheme(theme fluidui.Theme) error {
	if g == nil || g.Renderer == nil {
		return fmt.Errorf("theme requires a game renderer")
	}
	if err := theme.Validate(); err != nil {
		return err
	}
	if g.Preferences != nil {
		g.Preferences.overrideTheme(theme)
	}
	return g.blendTheme(theme)
}

func (g *Stage) blendTheme(theme fluidui.Theme) error {
	if g.ThemeTarget() == theme {
		return nil
	}
	timing := fluidui.Transition{}
	if g.UI != nil && g.UI.Motion != nil && !g.UI.ReducedMotion {
		timing = g.UI.Motion.Theme
	}
	if timing.Duration <= 0 {
		return g.showTheme(theme)
	}
	g.morph = &themeMorph{from: g.Renderer.Theme, to: theme, started: g.clock(), timing: timing}
	return nil
}

// ThemeTarget is the theme on screen, or the one being morphed to.
func (g *Stage) ThemeTarget() fluidui.Theme {
	if g.morph != nil {
		return g.morph.to
	}
	return g.Renderer.Theme
}

func (g *Stage) morphing() bool { return g.morph != nil }

// stepThemeMorph paints the next blend. The reduced-motion check is repeated
// because the preference can change part way through.
func (g *Stage) stepThemeMorph() error {
	if g.morph == nil {
		return nil
	}
	if g.UI != nil && g.UI.ReducedMotion {
		return g.showTheme(g.morph.to)
	}
	progress, done := g.morph.timing.Progress(g.clock().Sub(g.morph.started).Seconds())
	if done {
		return g.showTheme(g.morph.to)
	}
	mixed := fluidui.MixTheme(g.morph.from, g.morph.to, progress)
	if err := g.Renderer.SetTheme(mixed); err != nil {
		g.morph = nil
		return err
	}
	g.themeFrame(mixed)
	g.Invalidate()
	return nil
}

func (g *Stage) themeFrame(theme fluidui.Theme) {
	if g.OnThemeFrame != nil {
		g.OnThemeFrame(theme)
	}
}

func (g *Stage) clock() time.Time {
	if g.now != nil {
		return g.now()
	}
	return time.Now()
}
