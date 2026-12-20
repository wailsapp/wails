package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

func morphGame(t *testing.T) (*Stage, *time.Time) {
	t.Helper()
	renderer, err := testrender.New(32, 32, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	return &Stage{UI: fluidui.NewUI(), Renderer: renderer, now: func() time.Time { return now }}, &now
}

func TestMorphThemeBlendsThenSettlesOnTarget(t *testing.T) {
	game, now := morphGame(t)
	game.UI.Motion = &fluidui.MotionTheme{Theme: fluidui.Transition{Duration: .3, Easing: fluidui.EaseLinear}}
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	var frames []fluidui.Theme
	game.OnThemeFrame = func(theme fluidui.Theme) { frames = append(frames, theme) }

	if err := game.MorphTheme(dark); err != nil {
		t.Fatal(err)
	}
	if game.Renderer.Theme != light {
		t.Fatal("the theme changed before the first frame of the morph")
	}
	if game.ThemeTarget() != dark {
		t.Fatal("the target should be the theme being morphed to")
	}
	*now = now.Add(150 * time.Millisecond)
	if err := game.stepThemeMorph(); err != nil {
		t.Fatal(err)
	}
	if want := fluidui.MixTheme(light, dark, .5); game.Renderer.Theme.Background != want.Background {
		t.Fatalf("midway background = %v, want %v", game.Renderer.Theme.Background, want.Background)
	}
	if game.Renderer.Theme.Background == light.Background || game.Renderer.Theme.Background == dark.Background {
		t.Fatal("midway background should be neither theme")
	}
	if !game.morphing() {
		t.Fatal("the morph should still be running")
	}
	*now = now.Add(200 * time.Millisecond)
	if err := game.stepThemeMorph(); err != nil {
		t.Fatal(err)
	}
	if game.Renderer.Theme != dark || game.morphing() {
		t.Fatal("the morph did not finish on the target theme")
	}
	if len(frames) != 2 || frames[1] != dark {
		t.Fatalf("frames = %d, want the blend then the target", len(frames))
	}
}

func TestMorphThemeRetargetsFromDisplayedColors(t *testing.T) {
	game, now := morphGame(t)
	game.UI.Motion = &fluidui.MotionTheme{Theme: fluidui.Transition{Duration: 1, Easing: fluidui.EaseLinear}}
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	if err := game.MorphTheme(dark); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(500 * time.Millisecond)
	if err := game.stepThemeMorph(); err != nil {
		t.Fatal(err)
	}
	shown := game.Renderer.Theme
	if err := game.MorphTheme(light); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(time.Millisecond)
	if err := game.stepThemeMorph(); err != nil {
		t.Fatal(err)
	}
	if diff := int(game.Renderer.Theme.Background.R) - int(shown.Background.R); diff > 2 || diff < -2 {
		t.Fatalf("retargeting jumped from %v to %v", shown.Background, game.Renderer.Theme.Background)
	}
}

func TestMorphThemeRespectsReducedMotionAndMissingTiming(t *testing.T) {
	dark := fluidui.NeutralDark()
	for name, prepare := range map[string]func(*Stage){
		"no motion":      func(*Stage) {},
		"no duration":    func(g *Stage) { g.UI.Motion = &fluidui.MotionTheme{} },
		"reduced motion": func(g *Stage) { g.UI.Motion = fluidui.DefaultMotion(); g.UI.ReducedMotion = true },
	} {
		t.Run(name, func(t *testing.T) {
			game, _ := morphGame(t)
			prepare(game)
			if err := game.MorphTheme(dark); err != nil {
				t.Fatal(err)
			}
			if game.Renderer.Theme != dark || game.morphing() {
				t.Fatal("the theme should change immediately")
			}
		})
	}
}
