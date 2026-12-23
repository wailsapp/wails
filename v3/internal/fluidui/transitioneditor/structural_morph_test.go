package transitioneditor

import (
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestEditorCapturesLoadsAndPreviewsDifferentControlTrees(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	root := card.Widget.ID
	if err := app.RegisterStructuralStates(root, fluidui.StructuralStates{
		Initial: "single",
		Build: map[string]func(string) (fluidui.StructuralMorph, error){
			"single": func(string) (fluidui.StructuralMorph, error) {
				return fluidui.StructuralMorph{Tree: fluidui.FlexColumn(fluidui.NewInput(fluidui.InputProps{}).ID(input.Widget.ID)).ID(root).Width(fluidui.Px(180)), Retain: []string{input.Widget.ID}}, nil
			},
			"expanded": func(string) (fluidui.StructuralMorph, error) {
				return fluidui.StructuralMorph{Tree: fluidui.FlexColumn(fluidui.NewInput(fluidui.InputProps{}).ID(input.Widget.ID), fluidui.NewCheckbox(fluidui.CheckboxProps{}).ID("extra-choice")).ID(root).Width(fluidui.Px(270)), Retain: []string{input.Widget.ID}}, nil
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	e.SetTarget(root)
	e.captureMorph(false)
	if err := app.MorphStructuralState(root, "expanded", fluidui.Transition{}); err != nil {
		t.Fatal(err)
	}
	card.Widget.Surface = &fluidui.SurfaceStyle{Radius: 17}
	e.captureMorph(true)
	data, err := e.MorphJSON(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.LoadMorphJSON(root, data); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.Lookup("extra-choice"); !ok {
		t.Fatal("import applied an endpoint")
	}
	for _, second := range []bool{false, true, false} {
		e.previewMorph(second)
		_, exists := app.Lookup("extra-choice")
		if exists != second {
			t.Fatalf("preview %t did not change structure: %s", second, e.controls["status"].Text)
		}
		if _, _, ok := e.MorphStates(root); !ok {
			t.Fatal("refresh discarded captured pair")
		}
		found := false
		for _, target := range e.Targets() {
			if target.ID == "extra-choice" {
				found = true
			}
		}
		if found != second {
			t.Fatal("inspector hierarchy was not refreshed")
		}
		if input.Widget.Text != "keep this draft" {
			t.Fatal("preview reset editing state")
		}
		if second && card.Widget.Surface.Radius != 17 {
			t.Fatal("preview lost edited appearance")
		}
	}
	var invalid MorphConfiguration
	if err := json.Unmarshal(data, &invalid); err != nil {
		t.Fatal(err)
	}
	invalid.B.StructuralState = "not-registered"
	bad, _ := json.Marshal(invalid)
	if err := e.LoadMorphJSON(root, bad); err == nil {
		t.Fatal("import accepted unknown structure")
	}
	_, b, ok := e.MorphStates(root)
	if !ok || b.StructuralState != "expanded" {
		t.Fatal("failed import damaged the saved pair")
	}
}
