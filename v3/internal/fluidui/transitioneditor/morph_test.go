package transitioneditor

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestMorphLoadValidatesBothEndpointsWithoutApplying(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	a, err := app.CaptureComponentMorph(card.Widget.ID)
	if err != nil {
		t.Fatal(err)
	}
	b := a.Clone()
	b.Parts[0].Flex.Width = fluidui.Px(300)
	config := MorphConfiguration{A: a, B: b, Timing: fluidui.Transition{Duration: .6}}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.LoadMorphJSON(card.Widget.ID, data); err != nil {
		t.Fatal(err)
	}
	if card.Widget.Flex.Width != a.Parts[0].Flex.Width || input.Widget.Text != "keep this draft" {
		t.Fatal("loading applied geometry or changed application state")
	}
	config.B.Parts[0].Parent = "missing"
	bad, _ := json.Marshal(config)
	if err := e.LoadMorphJSON(card.Widget.ID, bad); err == nil {
		t.Fatal("invalid second endpoint accepted")
	}
	_, saved, ok := e.MorphStates(card.Widget.ID)
	if !ok || saved.Parts[0].Parent == "missing" {
		t.Fatal("failed import replaced saved states")
	}
	e.previewMorph(true)
	if card.Widget.Flex.Width != fluidui.Px(300) {
		t.Fatal("loaded endpoint did not preview")
	}
}

func TestMorphExportsIndependentStatesAndRoundTrips(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	if _, err := e.MorphJSON(card.Widget.ID); err == nil {
		t.Fatal("uncaptured pair exported")
	}
	opacity := .8
	card.Widget.Opacity = &opacity
	card.Widget.Surface.Fill.Gradient = &fluidui.Gradient{X1: 1, Stops: []fluidui.ColorStop{{Color: color.NRGBA{R: 120, A: 255}}, {Offset: 1, Color: color.NRGBA{B: 120, A: 255}}}}
	card.Widget.Surface.Border.Gradient = &fluidui.Gradient{X1: 1, Stops: []fluidui.ColorStop{{Color: color.NRGBA{G: 120, A: 255}}, {Offset: 1, Color: color.NRGBA{G: 60, A: 255}}}}
	card.Widget.Surface.Shadows = []fluidui.BoxShadow{{Blur: 4, Color: color.NRGBA{A: 20}}}
	e.captureMorph(false)
	if _, _, ok := e.MorphStates(card.Widget.ID); ok {
		t.Fatal("partial pair reported complete")
	}
	card.Widget.Flex.Width = fluidui.Px(260)
	card.Widget.Surface.Radius = 24
	e.captureMorph(true)
	e.setSpring(true)
	a, b, ok := e.MorphStates(card.Widget.ID)
	if !ok {
		t.Fatal("captured pair missing")
	}
	for _, snapshot := range []*fluidui.ComponentMorph{&a, &b} {
		part := &snapshot.Parts[0]
		part.Flex.Width = fluidui.Px(999)
		part.Surface.Radius = 999
		part.Surface.Fill.Gradient.Stops[0].Color.R = 255
		part.Surface.Border.Gradient.Stops[0].Color.G = 255
		part.Surface.Shadows[0].Blur = 999
		*part.Opacity = .1
	}
	a, b, _ = e.MorphStates(card.Widget.ID)
	if a.Parts[0].Flex.Width != fluidui.Px(180) || b.Parts[0].Flex.Width != fluidui.Px(260) {
		t.Fatal("exported flex aliases captured states")
	}
	for _, snapshot := range []fluidui.ComponentMorph{a, b} {
		part := snapshot.Parts[0]
		if part.Surface.Radius == 999 || part.Surface.Fill.Gradient.Stops[0].Color.R != 120 || part.Surface.Border.Gradient.Stops[0].Color.G != 120 || part.Surface.Shadows[0].Blur != 4 || *part.Opacity != .8 {
			t.Fatal("exported surfaces or opacity alias captured states")
		}
	}
	data, err := e.MorphJSON(card.Widget.ID)
	if err != nil {
		t.Fatal(err)
	}
	var saved MorphConfiguration
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Timing.Spring == nil || saved.A.Root != card.Widget.ID || saved.B.Root != card.Widget.ID {
		t.Fatal("states or timing missing from JSON", string(data))
	}
	stiffness := saved.Timing.Spring.Stiffness
	saved.Timing.Spring.Stiffness++
	timing, _ := e.Settings(card.Widget.ID)
	if timing.Spring.Stiffness != stiffness {
		t.Fatal("saved spring aliases inspector settings")
	}
	app.ReducedMotion = true
	for _, state := range []fluidui.ComponentMorph{saved.A, saved.B} {
		if err := app.MorphComponent(state.Root, state, saved.Timing); err != nil {
			t.Fatal(err)
		}
		if card.Widget.Flex.Width != state.Parts[0].Flex.Width || card.Widget.Surface.Radius != state.Parts[0].Surface.Radius {
			t.Fatal("JSON endpoint did not restore layout")
		}
	}
	if input.Widget.Text != "keep this draft" {
		t.Fatal("restoring JSON altered editing state")
	}
	var copied string
	e.options.OnCopy = func(text string) error { copied = text; return nil }
	e.refresh()
	if e.controls["copy-states"].Disabled {
		t.Fatal("complete pair cannot be copied")
	}
	activate(t, app, e.id+"-copy-states")
	if copied != string(data) {
		t.Fatal("copy states did not export the captured pair")
	}
	e.Detach()
	if _, _, ok := e.MorphStates(card.Widget.ID); ok {
		t.Fatal("detached inspector retained capture ownership")
	}
}

func TestPropertyStatesCapturePreviewAndRetainEdits(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.SetPropertiesVisible(true)
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	if !app.Visible(e.id + "-capture-a") {
		t.Fatal("capture hidden on Properties page")
	}
	activate(t, app, e.id+"-capture-a")
	for _, change := range [][2]string{{"width", "280px"}, {"padding-left", "20"}, {"background", "#123456"}, {"foreground", "#ABCDEF"}, {"radius", "22"}} {
		if err := e.SetProperty(change[0], change[1]); err != nil {
			t.Fatal(err)
		}
	}
	activate(t, app, e.id+"-capture-b")
	a, b, ok := e.MorphStates(card.Widget.ID)
	if !ok || !a.Parts[0].ThemeCaptured || a.Parts[0].Theme != nil || b.Parts[0].Theme == nil || b.Parts[0].Surface.Radius != 22 {
		t.Fatal("incomplete property capture")
	}
	e.SetTarget(input.Widget.ID)
	e.SetTarget(card.Widget.ID)
	if _, _, ok := e.MorphStates(card.Widget.ID); !ok {
		t.Fatal("selection discarded states")
	}
	app.ReducedMotion = true
	e.SetChannel(AppearanceChannel)
	activate(t, app, e.id+"-morph-play")
	if card.Widget.Theme != nil || card.Widget.Flex.Width != fluidui.Px(180) || e.fields["property-width"].Text != "180px" {
		t.Fatal("preview A or property fields wrong")
	}
	activate(t, app, e.id+"-morph-play")
	if card.Widget.Theme == nil || card.Widget.Flex.Width != fluidui.Px(280) || card.Widget.Surface.Radius != 22 || input.Widget.Text != "keep this draft" {
		t.Fatal("preview B lost style or values")
	}
	e.fields["property-width"].Invalid = true
	card.Widget.Flex.Width = fluidui.Px(320)
	e.captureMorph(true)
	_, saved, _ := e.MorphStates(card.Widget.ID)
	if saved.Parts[0].Flex.Width != fluidui.Px(280) {
		t.Fatal("invalid draft overwrote saved state")
	}
}

func TestMorphDurationKeepsSelectedEasing(t *testing.T) {
	e, app, card, _ := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.SetPropertiesVisible(true)
	e.change(func(t *fluidui.Transition) { t.Duration = .7; t.Easing = fluidui.EaseLinear })
	draft(t, app, e.id+"-morph-duration", "900")
	app.KeyDown(fluidui.KeyEnter, false)
	timing, _ := e.Settings(card.Widget.ID)
	if timing.Duration != .9 || timing.Easing != fluidui.EaseLinear {
		t.Fatal("duration replaced easing", timing)
	}
}
