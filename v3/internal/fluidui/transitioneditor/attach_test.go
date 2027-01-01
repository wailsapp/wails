package transitioneditor

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"go/parser"
	"go/token"
	"image/color"
	"strings"
	"testing"
)

func attachedFixture(t *testing.T) (*Editor, *fluidui.UI, fluidui.Element, fluidui.Element) {
	t.Helper()
	app := fluidui.NewUI()
	app.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*6 + 16, 32 }
	input := fluidui.NewInput(fluidui.InputProps{Value: "keep this draft"}).ID("customer-filter")
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), NoShrink: true}, input).ID("customer-pane").WithLayoutGroup(fluidui.Transition{Duration: .24})
	card.Widget.Surface = &fluidui.SurfaceStyle{Radius: 4, Fill: fluidui.Paint{Color: color.NRGBA{R: 190, A: 255}}}
	editor := New("inspector", Options{})
	tree := fluidui.NewFlex(fluidui.FlexStyle{}, card, editor.Element().WithFlex(fluidui.FlexStyle{Width: fluidui.Px(300), NoShrink: true})).ID("user-layout")
	if err := app.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 720, H: 1400}); err != nil {
		t.Fatal(err)
	}
	if err := editor.Attach(app, card.Widget.ID); err != nil {
		t.Fatal(err)
	}
	return editor, app, card, input
}

func TestAttachReadsArbitraryLayoutAndResetRestoresInheritance(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	before := card.Widget.LayoutGroup
	if len(e.Targets()) != 2 || card.Widget.LayoutGroup != before || input.Widget.LayoutGroup != nil {
		t.Fatal("attachment mutated layout")
	}
	if _, ok := app.ComponentTransitionFor(input.Widget.ID); ok {
		t.Fatal("attachment configured an appearance effect")
	}
	if !e.SetTarget(input.Widget.ID) {
		t.Fatal("discovered child missing")
	}
	timing, _ := e.Settings(input.Widget.ID)
	if timing.Duration != .24 {
		t.Fatal("inherited timing missing", timing)
	}
	e.change(func(timing *fluidui.Transition) { timing.Duration = .5 })
	if input.Widget.LayoutGroup == nil || input.Widget.LayoutGroup.Duration != .5 || card.Widget.LayoutGroup.Duration != .24 {
		t.Fatal("timing edit changed wrong target")
	}
	code := e.Code()
	if !strings.Contains(code, `"customer-filter"`) {
		t.Fatal("export uses a demo-specific target", code)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "settings.go", "package p\nfunc configure(){\n"+code+"\n}", 0); err != nil {
		t.Fatal(code, err)
	}
	e.reset()
	if input.Widget.LayoutGroup != nil || input.Widget.Text != "keep this draft" {
		t.Fatal("reset lost inherited style or input state")
	}
	if err := e.Attach(app, ""); err != nil {
		t.Fatal(err)
	}
	for _, target := range e.Targets() {
		if target.ID == "user-layout" || strings.HasPrefix(target.ID, "inspector") {
			t.Fatal("inspector or ancestor can target itself", target.ID)
		}
	}
	e.Detach()
	e.change(func(timing *fluidui.Transition) { timing.Duration = .9 })
	if len(e.Targets()) != 0 || input.Widget.LayoutGroup != nil {
		t.Fatal("detached inspector mutated app")
	}
}

func TestRefreshTracksInsertRemoveAndReusedIDs(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(input.Widget.ID)
	if err := app.RemoveTree(input.Widget.ID); err != nil {
		t.Fatal(err)
	}
	replacement := fluidui.NewButton("Replacement", fluidui.ButtonProps{}).ID(input.Widget.ID).WithLayoutGroup(fluidui.Transition{Duration: .7})
	if err := app.AddChildTree(card.Widget.ID, replacement); err != nil {
		t.Fatal(err)
	}
	e.change(func(timing *fluidui.Transition) { timing.Duration = .8 })
	if replacement.Widget.LayoutGroup.Duration != .7 {
		t.Fatal("stale selection edited replacement without refresh")
	}
	if err := e.Refresh(); err != nil {
		t.Fatal(err)
	}
	e.change(func(timing *fluidui.Transition) { timing.Duration = .8 })
	e.reset()
	if replacement.Widget.LayoutGroup.Duration != .7 {
		t.Fatal("replacement reset used original removed widget settings")
	}
	added := fluidui.NewButton("Report", fluidui.ButtonProps{}).ID("new-report")
	if err := app.AddChildTree(card.Widget.ID, added); err != nil {
		t.Fatal(err)
	}
	if err := e.Refresh(); err != nil {
		t.Fatal(err)
	}
	if !e.SetTarget(added.Widget.ID) {
		t.Fatal("new component not discovered")
	}
	if err := app.RemoveTree(added.Widget.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Refresh(); err != nil {
		t.Fatal(err)
	}
	if e.Selected() == added.Widget.ID || e.SetTarget(added.Widget.ID) {
		t.Fatal("removed component remains selectable")
	}
	if err := app.RemoveTree(card.Widget.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Refresh(); err == nil || len(e.Targets()) != 0 {
		t.Fatal("missing root was silently retained")
	}
}

func TestAttachedEffectsChannelsReplayVisibilityAndReset(t *testing.T) {
	e, app, _, input := attachedFixture(t)
	e.SetTarget(input.Widget.ID)
	e.SetChannel(AppearanceChannel)
	e.changeComponent(func(s *fluidui.ComponentTransitionSpec) { s.Effect = fluidui.TransitionFade })
	e.change(func(t *fluidui.Transition) { t.Duration = .6 })
	spec, configured := app.ComponentTransitionFor(input.Widget.ID)
	if !configured || spec.Timing.Duration != .6 || input.Widget.LayoutGroup != nil {
		t.Fatal("appearance timing leaked into layout")
	}
	e.replay()
	if err := app.SetComponentVisible(input.Widget.ID, false); err != nil {
		t.Fatal(err)
	}
	if !input.Widget.Inert || input.Widget.Hidden {
		t.Fatal("appearance hide removed or left active control")
	}
	e.applyAnimations(false)
	if !app.ReducedMotion {
		t.Fatal("generic animation gate did not reach app")
	}
	app.ReducedMotion = false
	e.Element().Widget.OnStep(app, e.Element().Widget)
	if !e.controls["animations"].Checked {
		t.Fatal("external gate not reflected")
	}
	e.reset()
	if _, configured := app.ComponentTransitionFor(input.Widget.ID); configured {
		t.Fatal("reset did not clear originally absent configuration")
	}
	if input.Widget.Inert || input.Widget.Text != "keep this draft" {
		t.Fatal("clearing effect failed to restore live editing")
	}
}

func TestAttachedMorphCapturesArbitraryStatesAndKeepsControls(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.captureMorph(false)
	card.Widget.Flex.Width = fluidui.Px(260)
	card.Widget.Surface.Radius = 24
	card.Widget.Surface.Fill.Color = color.NRGBA{B: 190, A: 255}
	app.SnapLayout()
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	e.captureMorph(true)
	app.ReducedMotion = true
	e.previewMorph(false)
	if card.Widget.Flex.Width != fluidui.Px(180) || card.Widget.Surface.Radius != 4 {
		t.Fatal("captured A was not restored")
	}
	e.previewMorph(true)
	if card.Widget.Flex.Width != fluidui.Px(260) || card.Widget.Surface.Radius != 24 {
		t.Fatal("captured B was not restored")
	}
	retained, _ := app.Lookup(input.Widget.ID)
	if retained != input.Widget || retained.Text != "keep this draft" {
		t.Fatal("morph recreated live input")
	}
}

func TestShaderValidationDraftAndExportAreGeneric(t *testing.T) {
	e, app, _, input := attachedFixture(t)
	app.TransitionShaderValidator = func(shader *fluidui.TransitionShader) error {
		if shader.Source == "invalid" {
			return errors.New("shader syntax error")
		}
		return nil
	}
	e.SetTarget(input.Widget.ID)
	e.SetChannel(AppearanceChannel)
	e.changeComponent(func(s *fluidui.ComponentTransitionSpec) {
		s.Effect = fluidui.TransitionCustom
		s.Shader = &fluidui.TransitionShader{Name: "My mask", Source: defaultShaderSource, Parameters: [4]float32{.5, 2, 3, 4}}
	})
	e.shaderDrafts[e.selected] = "invalid"
	e.fields["shader-source"].Text = "invalid"
	e.controls["shader-apply"].OnEvent(fluidui.Event{Type: fluidui.Click})
	current, _ := app.ComponentTransitionFor(input.Widget.ID)
	if current.Shader.Source != defaultShaderSource || !strings.Contains(e.controls["status"].Text, "syntax") {
		t.Fatal("invalid shader replaced working one", e.controls["status"].Text)
	}
	e.change(func(t *fluidui.Transition) { t.Duration = .4 })
	if e.fields["shader-source"].Text != "invalid" {
		t.Fatal("timing edit discarded unapplied shader draft")
	}
	delete(e.shaderDrafts, e.selected)
	e.refresh()
	code := e.Code()
	if !strings.Contains(code, `"customer-filter"`) || !strings.Contains(code, "TransitionCustom") || !strings.Contains(code, "Parameters: [4]float32{0.5, 2, 3, 4}") {
		t.Fatal("shader export incomplete", code)
	}
	if _, err := parser.ParseExpr(code); err != nil {
		t.Fatal(code, err)
	}
	targets := e.Targets()
	for _, target := range targets {
		if target.ID == input.Widget.ID {
			target.ComponentTransition.Shader.Source = "mutated"
		}
	}
	spec, _ := e.ComponentSettings(input.Widget.ID)
	if spec.Shader.Source == "mutated" {
		t.Fatal("target snapshot exposed editor state")
	}
}

func TestFailedAttachKeepsBindingAndNewAttachDropsOldState(t *testing.T) {
	e, app, card, _ := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.captureMorph(false)
	if err := e.Attach(app, "missing-layout"); err == nil {
		t.Fatal("missing root accepted")
	}
	if e.attached.app != app || e.morphs[card.Widget.ID] == nil {
		t.Fatal("failed attachment changed current binding")
	}
	replacement := fluidui.NewUI()
	other := fluidui.NewFlex(fluidui.FlexStyle{}).ID(card.Widget.ID).WithLayoutGroup(fluidui.Transition{Duration: .8})
	if err := replacement.AddTree(other); err != nil {
		t.Fatal(err)
	}
	if err := e.Attach(replacement, other.Widget.ID); err != nil {
		t.Fatal(err)
	}
	if len(e.morphs) != 0 || e.values[other.Widget.ID].Duration != .8 {
		t.Fatal("new attachment reused old layout state")
	}
	e.change(func(timing *fluidui.Transition) { timing.Duration = .9 })
	e.reset()
	if other.Widget.LayoutGroup.Duration != .8 || card.Widget.LayoutGroup.Duration != .24 {
		t.Fatal("new attachment changed old UI or reset wrong baseline")
	}
}

func TestDiscoveredLabelsAreConciseAndKeepIDDetails(t *testing.T) {
	e, _, _, input := attachedFixture(t)
	input.Widget.Text = "  First line\nUnrelated paragraph content"
	if err := e.Refresh(); err != nil {
		t.Fatal(err)
	}
	e.SetTarget(input.Widget.ID)
	for _, option := range e.controls["target"].Options {
		if option.Value == input.Widget.ID && option.Label != "First line" {
			t.Fatal("picker includes whole input content", option.Label)
		}
	}
	if e.controls["target"].Tooltip != input.Widget.ID {
		t.Fatal("selected target ID unavailable")
	}
	label := pickerLabel(strings.Repeat("界", 80), "fallback")
	if len([]rune(label)) != 60 || !strings.HasSuffix(label, "…") {
		t.Fatal("label does not bound Unicode length")
	}
}

type shaderAmountProbe struct {
	uihost.Backend[fluidui.Rect]
	shader *fluidui.TransitionShaderEffect
}

func (p *shaderAmountProbe) Close() {}
func (p *shaderAmountProbe) Compose(_ fluidui.Rect, composition fluidui.Composition, draw func()) {
	if composition.Shader != nil {
		copy := *composition.Shader
		p.shader = &copy
	}
	draw()
}

func TestPixelateEditorAmountReachesCompositionShader(t *testing.T) {
	app := fluidui.NewUI()
	target := fluidui.NewFlex(fluidui.FlexStyle{}).ID("arbitrary-shader-target")
	if err := app.AddTree(target); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	e := New("inspector", Options{})
	if err := e.Attach(app, target.Widget.ID); err != nil {
		t.Fatal(err)
	}
	e.SetChannel(AppearanceChannel)
	e.changeComponent(func(spec *fluidui.ComponentTransitionSpec) { spec.Effect = fluidui.TransitionPixelate })
	if e.sections["distance"].Hidden || !e.sections["blur"].Hidden || e.controls["distance-label"].Text != "Block size · px" {
		t.Fatal("pixelate exposes the wrong parameter")
	}
	e.fields["distance"].Text = "37"
	e.fields["distance"].OnEvent(fluidui.Event{Type: fluidui.Commit})
	e.replay()
	app.AnimationTime = .1
	app.StepEffects()
	backend := &shaderAmountProbe{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 100, 1, fluidui.NeutralLight(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	app.DrawPrepared(renderer)
	if backend.shader == nil || backend.shader.Amount != 37 {
		t.Fatalf("edited amount never reached shader: %+v", backend.shader)
	}
	e.changeComponent(func(spec *fluidui.ComponentTransitionSpec) { spec.Effect = fluidui.TransitionRipple })
	if e.controls["distance-label"].Text != "Amplitude · px" {
		t.Fatal("ripple lacks its contextual label")
	}
}
