package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTextFieldDefaultsFollowReference(t *testing.T) {
	field := NewTextField("field", TextFieldProps{Value: "Ada", Placeholder: "Name"})
	w := field.Widget
	if w == nil || w.Kind != fluidui.InputKind {
		t.Fatalf("field is not a native input: %#v", w)
	}
	if w.Text != "Ada" || w.Placeholder != "Name" {
		t.Fatalf("text = %q placeholder = %q", w.Text, w.Placeholder)
	}
	if w.Size != TextFieldFontSize {
		t.Fatalf("font size = %g, want %d", w.Size, TextFieldFontSize)
	}
	if w.Flex == nil || w.Flex.Height != fluidui.Px(TextFieldHeight) || !w.Flex.NoShrink {
		t.Fatalf("flex = %#v, want a %d px fixed-height field", w.Flex, TextFieldHeight)
	}
	if w.PaintFrame == nil {
		t.Fatal("field has no NanoUI frame painter")
	}
	if w.Transition == nil || w.Transition.Duration != TextFieldAnimationDuration ||
		w.Transition.Easing != fluidui.EaseOut {
		t.Fatalf("transition = %#v", w.Transition)
	}
	if w.Password {
		t.Fatal("zero props enabled password masking")
	}
	if w.Accessibility != nil {
		t.Fatalf("unexpected accessibility override: %#v", w.Accessibility)
	}
}

func TestTextFieldPassesNativeBehaviorAndAccessibility(t *testing.T) {
	field := NewTextField("field", TextFieldProps{
		Value:       "Draft",
		Placeholder: "Name",
		Password:    true,
		Disabled:    true,
		Invalid:     true,
		Label:       "Display name",
		Description: "Shown to workspace members",
	})
	w := field.Widget
	if !w.Password || !w.Disabled || !w.Invalid {
		t.Fatalf("native flags = password %t disabled %t invalid %t", w.Password, w.Disabled, w.Invalid)
	}
	if w.Accessibility == nil || w.Accessibility.Label == nil ||
		*w.Accessibility.Label != "Display name" ||
		w.Accessibility.Description != "Shown to workspace members" {
		t.Fatalf("accessibility = %#v", w.Accessibility)
	}

	var changes, commits []string
	view := fluidui.NewUI()
	editable := NewTextField("editable", TextFieldProps{
		OnChange: func(value string) { changes = append(changes, value) },
		OnCommit: func(value string) { commits = append(commits, value) },
	})
	if err := view.AddTree(editable); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 60}); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("editable"); err != nil {
		t.Fatal(err)
	}
	view.TextInput("Ada")
	view.KeyDown(fluidui.KeyEnter, false)
	if len(changes) != 1 || changes[0] != "Ada" {
		t.Fatalf("changes = %v, want [Ada]", changes)
	}
	if len(commits) != 1 || commits[0] != "Ada" {
		t.Fatalf("commits = %v, want [Ada]", commits)
	}
	if editable.Widget.Text != "Ada" {
		t.Fatalf("native value = %q, want Ada", editable.Widget.Text)
	}
}

func TestTextFieldDemoAndShowcaseSections(t *testing.T) {
	demoIDs := []string{
		"textfield-demo-normal", "textfield-demo-placeholder", "textfield-demo-focus",
		"textfield-demo-password", "textfield-demo-disabled", "textfield-demo-invalid",
		"textfield-demo-long", "textfield-demo-narrow",
	}
	demo := fluidui.NewUI()
	if err := demo.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := demo.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	if w, ok := demo.Lookup("nanoui-demo-text-field-title"); !ok || w.Text != "Text Field" {
		t.Fatalf("demo text field title = %#v, present=%t", w, ok)
	}
	for _, id := range demoIDs {
		w, ok := demo.Lookup(id)
		if !ok || w.Kind != fluidui.InputKind || w.PaintFrame == nil || w.Size != TextFieldFontSize {
			t.Fatalf("demo %s missing or not a NanoUI text field", id)
		}
	}

	showcaseIDs := []string{
		"nanoui-textfield-normal", "nanoui-textfield-placeholder", "nanoui-textfield-focus",
		"nanoui-textfield-password", "nanoui-textfield-disabled", "nanoui-textfield-invalid",
		"nanoui-textfield-long", "nanoui-textfield-narrow",
	}
	showcase := fluidui.NewUI()
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	if w, ok := showcase.Lookup("nanoui-textfield-title"); !ok || w.Text != "Text Field" {
		t.Fatalf("showcase text field title = %#v, present=%t", w, ok)
	}
	for _, id := range showcaseIDs {
		w, ok := showcase.Lookup(id)
		if !ok || w.Kind != fluidui.InputKind || w.PaintFrame == nil || w.Size != TextFieldFontSize {
			t.Fatalf("showcase %s missing or not a NanoUI text field", id)
		}
		if bounds, ok := showcase.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("showcase %s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
}

type textFieldRecordingGPU struct {
	recordingGPU
	borders   []recordedBorder
	shadows   []recordedShadow
	opacities []float64
}

func (g *textFieldRecordingGPU) Border(bounds fluidui.Rect, radius, width float64, ink color.Color) {
	g.borders = append(g.borders, recordedBorder{
		bounds: bounds, radius: radius, width: width,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *textFieldRecordingGPU) Shadow(bounds fluidui.Rect, radius, blur float64, ink color.Color) {
	g.shadows = append(g.shadows, recordedShadow{
		bounds: bounds, radius: radius, blur: blur,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *textFieldRecordingGPU) Opacity(value float64, draw func()) {
	g.opacities = append(g.opacities, value)
	draw()
}
