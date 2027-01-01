package fluidui

import (
	"errors"
	"image/color"
	"math"
	"testing"
)

func transitionFixture(t *testing.T) (*UI, *Widget, *Widget) {
	t.Helper()
	app := NewUI()
	input := idNewInput("field", InputProps{Value: "draft"}).WithFlex(FlexStyle{Width: Px(140), Height: Px(32)})
	root := idNewFlex("panel", FlexStyle{Width: Px(200), Height: Px(120)}, input)
	root.Widget.Surface = &SurfaceStyle{Radius: 4, Fill: Paint{Color: color.NRGBA{R: 200, A: 255}}}
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	return app, root.Widget, input.Widget
}

func TestComponentTransitionsRetainStateAndReverse(t *testing.T) {
	for _, effect := range []TransitionEffect{TransitionFade, TransitionSlide, TransitionScale, TransitionBlur, TransitionWipe, TransitionIris, TransitionDissolve, TransitionPixelate, TransitionRipple} {
		t.Run(string(effect), func(t *testing.T) {
			app, panel, input := transitionFixture(t)
			if err := app.ConfigureComponentTransition(panel.ID, ComponentTransitionSpec{Effect: effect, Timing: Transition{Duration: 1, Easing: EaseLinear}}); err != nil {
				t.Fatal(err)
			}
			if err := app.Focus(input.ID); err != nil {
				t.Fatal(err)
			}
			app.TextInput("kept ")
			text := input.Text
			if err := app.SetComponentVisible(panel.ID, false); err != nil {
				t.Fatal(err)
			}
			if !panel.Inert || app.Focused() == input.ID {
				t.Fatal("closing subtree retained focus/input")
			}
			app.AnimationTime = .3
			app.StepEffects()
			before := panel.componentProgress()
			if math.Abs(before-.7) > 1e-8 {
				t.Fatal(before)
			}
			if err := app.SetComponentVisible(panel.ID, true); err != nil {
				t.Fatal(err)
			}
			if panel.componentProgress() != before {
				t.Fatal("reversal jumped")
			}
			app.AnimationTime = .5
			app.StepEffects()
			if panel.componentProgress() <= before {
				t.Fatal("reversal did not advance")
			}
			if input.Text != text {
				t.Fatal("transition changed draft")
			}
			if err := app.Focus(input.ID); err != nil {
				t.Fatal("restored component not focusable", err)
			}
			app.ReducedMotion = true
			app.StepEffects()
			if panel.componentProgress() != 1 || app.HasPendingTimers() {
				t.Fatal("motion gate left pending frames")
			}
			app.Undo(input.ID)
			if input.Text != "draft" {
				t.Fatal("transition discarded undo")
			}
		})
	}
}

func TestComponentTransitionShaderValidationIsAtomic(t *testing.T) {
	app, panel, _ := transitionFixture(t)
	normal := ComponentTransitionSpec{Effect: TransitionFade, Timing: Transition{Duration: .2}}
	if err := app.ConfigureComponentTransition(panel.ID, normal); err != nil {
		t.Fatal(err)
	}
	custom := ComponentTransitionSpec{Effect: TransitionCustom, Shader: &TransitionShader{Source: "broken"}}
	app.TransitionShaderValidator = func(*TransitionShader) error { return errors.New("shader compiler error") }
	if app.ConfigureComponentTransition(panel.ID, custom) == nil {
		t.Fatal("invalid shader accepted")
	}
	got, _ := app.ComponentTransitionFor(panel.ID)
	if got.Effect != TransitionFade {
		t.Fatal("failed shader replaced working effect")
	}
	app.TransitionShaderValidator = func(*TransitionShader) error { return nil }
	if err := app.ConfigureComponentTransition(panel.ID, custom); err != nil {
		t.Fatal(err)
	}
	custom.Shader.Source = "mutated"
	got, _ = app.ComponentTransitionFor(panel.ID)
	if got.Shader.Source != "broken" {
		t.Fatal("shader source alias")
	}
	if err := app.ClearComponentTransition(panel.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.ComponentTransitionFor(panel.ID); ok {
		t.Fatal("clear kept effect")
	}
}

func TestMorphPreservesControlsAndInterpolatesSurface(t *testing.T) {
	app, panel, input := transitionFixture(t)
	originalTiming := &Transition{Duration: .8}
	panel.LayoutTransition = originalTiming
	a, err := app.CaptureComponentMorph(panel.ID)
	if err != nil {
		t.Fatal(err)
	}
	panel.Flex.Width = Px(420)
	panel.Flex.Height = Px(250)
	panel.Surface = &SurfaceStyle{Radius: 28, Fill: Paint{Color: color.NRGBA{B: 200, A: 255}}}
	b, err := app.CaptureComponentMorph(panel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = app.MorphComponent(panel.ID, a, Transition{}); err != nil {
		t.Fatal(err)
	}
	if err = app.Focus(input.ID); err != nil {
		t.Fatal(err)
	}
	app.TextInput("unsaved ")
	text := input.Text
	timing := Transition{Duration: 1, Easing: EaseLinear}
	if err = app.MorphComponent(panel.ID, b, timing); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .5
	app.StepEffects()
	box, _ := app.Bounds(panel.ID)
	surface := app.componentSurface(panel)
	if box.W != 310 || surface.Radius != 16 || surface.Fill.Color.R == 0 || surface.Fill.Color.B == 0 {
		t.Fatalf("not morphing: %v %+v", box, surface)
	}
	before := *surface
	if err = app.MorphComponent(panel.ID, a, timing); err != nil {
		t.Fatal(err)
	}
	after, _ := app.Bounds(panel.ID)
	if after != box || app.componentSurface(panel).Radius != before.Radius {
		t.Fatal("morph reversal jumped")
	}
	app.AnimationTime = 2
	app.StepEffects()
	if panel.LayoutTransition != originalTiming {
		t.Fatal("morph overwrote configured layout timing")
	}
	if app.Focused() != input.ID || input.Text != text || app.byID[input.ID] != input {
		t.Fatal("morph replaced editing state")
	}
	if panel.componentMorph != nil || app.HasPendingTimers() {
		t.Fatal("morph did not settle")
	}
	bad := b
	bad.Parts = append([]ComponentMorphPart(nil), b.Parts...)
	bad.Parts[1].ID = "missing"
	if app.MorphComponent(panel.ID, bad, timing) == nil {
		t.Fatal("incompatible snapshot accepted")
	}
	if panel.Flex.Width != Px(200) {
		t.Fatal("failed snapshot partially applied")
	}
}

func TestScaleEffectComposesWithExistingTransform(t *testing.T) {
	app, panel, _ := transitionFixture(t)
	base := Transform{X: 13, Y: 7, ScaleX: 1.3, ScaleY: .7, Rotation: .2, OriginX: .1, OriginY: .8}
	panel.Transform = &base
	if err := app.ConfigureComponentTransition(panel.ID, ComponentTransitionSpec{Effect: TransitionScale, Scale: .5, Timing: Transition{Duration: 1, Easing: EaseLinear}}); err != nil {
		t.Fatal(err)
	}
	if got := app.presentationTransform(panel); got != base {
		t.Fatal("settled effect changed existing transform")
	}
	app.ReplayComponentTransition(panel.ID)
	app.AnimationTime = .5
	app.StepEffects()
	bounds := app.worldBounds(panel)
	local := Transform{ScaleX: .75, ScaleY: .75, OriginX: .5, OriginY: .5}
	x, y := local.Point(bounds, 45, 60)
	wantX, wantY := base.Point(bounds, x, y)
	gotX, gotY := app.presentationTransform(panel).Point(bounds, 45, 60)
	if math.Abs(gotX-wantX) > 1e-8 || math.Abs(gotY-wantY) > 1e-8 {
		t.Fatalf("scale composition mismatch %g,%g vs %g,%g", gotX, gotY, wantX, wantY)
	}
	panel.Inert = true
	app.ReplayComponentTransition(panel.ID)
	if !panel.Inert {
		t.Fatal("replay overrode application inert state")
	}
	app.ClearComponentTransition(panel.ID)
	if !panel.Inert {
		t.Fatal("clear overrode application inert state")
	}
}

func TestMorphCaptureUsesTargetsAndPreservesNilOverrides(t *testing.T) {
	app, panel, input := transitionFixture(t)
	target, err := app.CaptureComponentMorph(panel.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range target.Parts {
		if target.Parts[i].ID == panel.ID {
			target.Parts[i].Flex.Width = Px(420)
			target.Parts[i].Surface.Radius = 30
			opacity := .4
			target.Parts[i].Opacity = &opacity
		}
	}
	if err = app.MorphComponent(panel.ID, target, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .25
	app.StepEffects()
	snapshot, err := app.CaptureComponentMorph(panel.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range snapshot.Parts {
		if part.ID == panel.ID && (part.Flex.Width != Px(420) || part.Surface.Radius != 30 || *part.Opacity != .4) {
			t.Fatal("capture mixed targets with presentation")
		}
		if part.ID == input.ID && (part.Surface != nil || part.Opacity != nil) {
			t.Fatal("capture invented overrides")
		}
	}
	if app.componentSurface(panel).Radius == 30 || app.componentOpacity(panel) == .4 {
		t.Fatal("fixture was not in motion")
	}
}

func TestMorphSettlesSpecialAndHiddenNodes(t *testing.T) {
	app := NewUI()
	content := idNewCollapsibleContent("content", idNewButton("child", "Child", ButtonProps{}))
	hidden := idNewFlex("hidden", FlexStyle{})
	hidden.Widget.Hidden = true
	presented := idNewFlex("presented", FlexStyle{})
	presented.Widget.PresentationBounds = func() Rect { return Rect{W: 80, H: 40} }
	tree := idNewFlex("root", FlexStyle{Direction: Column}, idNewCollapsible("fold", CollapsibleProps{Open: true}, content), hidden, presented)
	if err := app.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	target, err := app.CaptureComponentMorph("root")
	if err != nil {
		t.Fatal(err)
	}
	for i := range target.Parts {
		target.Parts[i].Surface = &SurfaceStyle{Radius: 10, Fill: Paint{Color: color.NRGBA{G: 180, A: 255}}}
	}
	if err := app.MorphComponent("root", target, Transition{Duration: .2}); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .1
	app.StepEffects()
	if content.Widget.componentMorph == nil || app.componentSurface(content.Widget).Radius <= 0 || app.componentSurface(content.Widget).Radius >= 10 {
		t.Fatal("collapsible morph did not advance")
	}
	app.AnimationTime = 1
	app.StepEffects()
	for _, w := range app.widgets {
		if w.componentMorph != nil {
			t.Fatalf("%s did not settle", w.ID)
		}
	}
	if app.HasPendingTimers() {
		t.Fatal("settled morph continues polling")
	}
}

func TestMorphNeedsViewportBeforeMutation(t *testing.T) {
	app := NewUI()
	root := idNewFlex("root", FlexStyle{Width: Px(100)})
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	target, err := app.CaptureComponentMorph("root")
	if err != nil {
		t.Fatal(err)
	}
	target.Parts[0].Flex.Width = Px(200)
	if app.MorphComponent("root", target, Transition{}) == nil {
		t.Fatal("unlaid viewport accepted")
	}
	if root.Widget.Flex.Width != Px(100) || root.Widget.componentMorph != nil {
		t.Fatal("failed morph changed widget")
	}
}

func TestMorphCopiesNestedSurfacesAndSnapsOnResize(t *testing.T) {
	app, panel, _ := transitionFixture(t)
	panel.Surface.Fill.Gradient = &Gradient{Kind: LinearGradient, X1: 1, Stops: []ColorStop{{Offset: 0, Color: color.NRGBA{R: 200, A: 255}}, {Offset: 1, Color: color.NRGBA{B: 200, A: 255}}}}
	panel.Surface.Shadows = []BoxShadow{{Blur: 4, Color: color.NRGBA{A: 80}}}
	target, err := app.CaptureComponentMorph(panel.ID)
	if err != nil {
		t.Fatal(err)
	}
	clone := target.Clone()
	clone.Parts[0].Surface.Fill.Gradient.Stops[0].Color.G = 90
	if target.Parts[0].Surface.Fill.Gradient.Stops[0].Color.G != 0 {
		t.Fatal("snapshot clone aliased gradient")
	}
	target.Parts[0].Surface.Shadows[0].Blur = 12
	target.Parts[0].Surface.Radius = 30
	target.Parts[0].Flex.Width = Px(400)
	if err = app.MorphComponent(panel.ID, target, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	target.Parts[0].Surface.Shadows[0].Blur = 99
	app.AnimationTime = .2
	app.StepEffects()
	if err = app.Layout(Rect{W: 700, H: 450}); err != nil {
		t.Fatal(err)
	}
	bounds, _ := app.Bounds(panel.ID)
	if bounds.W != 400 || panel.componentMorph != nil || panel.Surface.Shadows[0].Blur != 12 {
		t.Fatal("resize failed to settle or target mutated")
	}
}
