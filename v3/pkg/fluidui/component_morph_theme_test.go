package fluidui

import (
	"math"
	"testing"
)

func TestMorphThemeInterpolationInheritanceAndReversal(t *testing.T) {
	app := NewUI()
	app.renderTheme = NeutralDark()
	child := idNewLabel("label", "Kept")
	parent := idNewFlex("panel", FlexStyle{Width: Px(180), Height: Px(80)}, child)
	if err := app.AddTree(parent); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 300}); err != nil {
		t.Fatal(err)
	}
	a, err := app.CaptureComponentMorph("panel")
	if err != nil {
		t.Fatal(err)
	}
	theme := NeutralLight()
	theme.Foreground = RGB(0xff8844)
	theme.Radius = 24
	parent.Widget.Theme = &theme
	parent.Widget.Flex.Width = Px(300)
	b, err := app.CaptureComponentMorph("panel")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.MorphComponent("panel", a, Transition{}); err != nil {
		t.Fatal(err)
	}
	if err := app.MorphComponent("panel", b, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .5
	app.StepEffects()
	mid := app.widgetTheme(parent.Widget, app.renderTheme)
	if mid.Foreground == theme.Foreground || mid.Foreground == app.renderTheme.Foreground || mid.Radius <= app.renderTheme.Radius || mid.Radius >= theme.Radius {
		t.Fatal("palette/radius did not interpolate", mid)
	}
	inherited := app.widgetTheme(child.Widget, mid)
	if inherited != mid {
		t.Fatal("child applied parent morph twice")
	}
	before, _ := app.Bounds("panel")
	if before.W <= 180 || before.W >= 300 {
		t.Fatal("geometry did not animate", before)
	}
	if err := app.MorphComponent("panel", a, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	if got := app.widgetTheme(parent.Widget, app.renderTheme); got != mid {
		t.Fatal("reversal jumped palette")
	}
	after, _ := app.Bounds("panel")
	if after != before {
		t.Fatal("reversal jumped bounds")
	}
	app.AnimationTime = 2
	app.StepEffects()
	if parent.Widget.Theme != nil || app.widgetTheme(child.Widget, app.renderTheme) != app.renderTheme {
		t.Fatal("inheritance not restored")
	}
	copy := b.Clone()
	copy.Parts[0].Theme.Radius = 999
	if b.Parts[0].Theme.Radius == 999 {
		t.Fatal("theme snapshot aliases")
	}
	invalid := b.Clone()
	invalid.Parts[0].Theme.Radius = math.NaN()
	if err := app.MorphComponent("panel", invalid, Transition{}); err == nil || parent.Widget.Theme != nil {
		t.Fatal("invalid palette mutated tree")
	}
}

func TestMorphCapturesUnmanagedBoundsAndKeepsLegacyThemes(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 500, H: 300}
	theme := NeutralDark()
	w := &Widget{ID: "field", Kind: InputKind, Text: "draft", Bounds: Rect{X: 10, Y: 20, W: 120, H: 32}, Theme: &theme}
	addWidget(t, app, w)
	a, err := app.CaptureComponentMorph(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	w.Bounds.W = 240
	if err := app.MorphComponent(w.ID, a, Transition{}); err != nil {
		t.Fatal(err)
	}
	if w.Bounds.W != 120 || w.Text != "draft" {
		t.Fatal("unmanaged size or value not restored")
	}
	legacy := a.Clone()
	legacy.Parts[0].Theme = nil
	legacy.Parts[0].ThemeCaptured = false
	if err := app.MorphComponent(w.ID, legacy, Transition{}); err != nil {
		t.Fatal(err)
	}
	if w.Theme == nil || *w.Theme != theme {
		t.Fatal("old snapshot cleared palette")
	}
}

func TestMorphCoordinatesDisplacedSiblingsWithoutChangingTheirTimings(t *testing.T) {
	app := NewUI()
	a := idNewButton("a", "First", ButtonProps{}).WithFlex(FlexStyle{Width: Px(100), Height: Px(32), NoShrink: true})
	b := idNewButton("b", "Second", ButtonProps{}).WithFlex(FlexStyle{Width: Px(100), Height: Px(32), NoShrink: true})
	tree := idNewFlex("row", FlexStyle{Gap: 8}, a, b)
	if err := app.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 200}); err != nil {
		t.Fatal(err)
	}
	state, err := app.CaptureComponentMorph("a")
	if err != nil {
		t.Fatal(err)
	}
	state.Parts[0].Flex.Width = Px(240)
	if err := app.MorphComponent("a", state, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	for _, at := range []float64{.1, .5, .9, 1.1} {
		app.AnimationTime = at
		app.StepEffects()
		first, _ := app.Bounds("a")
		second, _ := app.Bounds("b")
		if math.Abs(second.X-(first.X+first.W+8)) > 1e-8 {
			t.Fatal("sibling separated from morph", at, first, second)
		}
	}
	if b.Widget.LayoutTransition != nil || b.Widget.LayoutGroup != nil || b.Widget.effects.morphLayout != nil {
		t.Fatal("temporary timing leaked into configuration")
	}
}
