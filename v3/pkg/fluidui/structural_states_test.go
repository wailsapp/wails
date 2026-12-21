package fluidui

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func registerTestStructures(t *testing.T, app *UI, changed func(string)) {
	t.Helper()
	if err := app.RegisterStructuralStates("scene", StructuralStates{
		Initial: "individual",
		Build: map[string]func(string) (StructuralMorph, error){
			"individual": func(string) (StructuralMorph, error) {
				return StructuralMorph{Tree: idFlexColumn("scene", idNewInput("name", InputProps{}), idNewSlider("a", SliderProps{Value: 20}), idNewSlider("b", SliderProps{Value: 80})), Retain: []string{"name"}, Links: []MorphLink{{From: []string{"combined"}, To: []string{"a", "b"}}}}, nil
			},
			"combined": func(string) (StructuralMorph, error) {
				return structureTarget(func(from, to []MorphValue) error { to[0].Value = (from[0].Value + from[1].Value) / 2; return nil }), nil
			},
			"failed": func(string) (StructuralMorph, error) { return StructuralMorph{}, errors.New("unavailable") },
		}, OnChange: changed,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestStructuralStatesRoundTripKeepsOwnerEditingAndCallbacks(t *testing.T) {
	app := structureTestUI(t)
	root, input := app.byID["scene"], app.byID["name"]
	var changed []string
	registerTestStructures(t, app, func(name string) { changed = append(changed, name) })
	removed := 0
	_, _ = app.OnRemove("scene", func() { removed++ })
	a, _ := app.CaptureComponentMorph("scene")
	_ = app.Focus("name")
	_ = app.SetSelection("name", 0, len(input.Text))
	app.TextInput("saved live draft")
	if err := app.MorphStructuralState("scene", "combined", Transition{Duration: .3}); err != nil {
		t.Fatal(err)
	}
	app.byID["scene"].Flex.Padding = AllEdges(14)
	app.byID["combined"].Surface = &SurfaceStyle{Radius: 13}
	b, _ := app.CaptureComponentMorph("scene")
	if len(a.Parts) == len(b.Parts) && a.Parts[2].ID == b.Parts[2].ID {
		t.Fatal("fixture needs different control trees")
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var loaded ComponentMorph
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []ComponentMorph{a, loaded, a} {
		if err := app.ValidateComponentMorph("scene", endpoint, Transition{Duration: .3}); err != nil {
			t.Fatal(err)
		}
		if err := app.MorphComponent("scene", endpoint, Transition{Duration: .3}); err != nil {
			t.Fatal(err)
		}
		if app.byID["scene"] != root || app.byID["name"] != input || input.Text != "saved live draft" || app.Focused() != "name" {
			t.Fatal("saved state lost live component identity, focus or values")
		}
		if endpoint.StructuralState == "combined" && (app.byID["combined"].Surface.Radius != 13 || root.Flex.Padding != AllEdges(14)) {
			t.Fatal("captured appearance was replaced by factory defaults")
		}
	}
	if removed != 0 || len(changed) != 4 {
		t.Fatal("wrong lifecycle notification", removed, changed)
	}
	if !app.Undo("name") || input.Text != "initial" {
		t.Fatal("retained editor lost undo")
	}
	if err := app.RemoveTree("scene"); err != nil {
		t.Fatal(err)
	}
	if removed != 1 || app.structuralStates["scene"] != nil {
		t.Fatal("removed registration survived")
	}
}

func TestStructuralSnapshotInvalidPropertiesAndNamesAreAtomic(t *testing.T) {
	app := structureTestUI(t)
	calls := 0
	registerTestStructures(t, app, func(string) { calls++ })
	_ = app.MorphStructuralState("scene", "combined", Transition{})
	b, _ := app.CaptureComponentMorph("scene")
	_ = app.MorphStructuralState("scene", "individual", Transition{})
	input, root, a := app.byID["name"], app.byID["scene"], app.byID["a"]
	for _, mode := range []string{"name", "builder", "properties", "kind", "parent", "timing"} {
		target := b.Clone()
		timing := Transition{Duration: .2}
		switch mode {
		case "name":
			target.StructuralState = "unknown"
		case "builder":
			target.StructuralState = "failed"
		case "properties":
			target.Parts[0].Flex.Gap = math.NaN()
		case "kind":
			target.Parts[1].Kind = ButtonKind
		case "parent":
			target.Parts[1].Parent = "missing"
		case "timing":
			timing.Duration = -1
		}
		if app.ValidateComponentMorph("scene", target, timing) == nil || app.MorphComponent("scene", target, timing) == nil {
			t.Fatal("accepted invalid", mode)
		}
		if app.byID["scene"] != root || app.byID["name"] != input || app.byID["a"] != a || calls != 2 {
			t.Fatal("failed prepare mutated live state", mode)
		}
		snapshot, _ := app.CaptureComponentMorph("scene")
		if snapshot.StructuralState != "individual" {
			t.Fatal("failed operation changed current state")
		}
	}
	if err := app.MorphStructure("scene", structureTarget(nil), Transition{}); err != nil {
		t.Fatal(err)
	}
	if app.MorphComponent("scene", b, Transition{}) == nil {
		t.Fatal("ordinary replacement inherited named state registration")
	}
}

func TestStructuralStatesCanLoadIntoFreshRegisteredApplication(t *testing.T) {
	app := structureTestUI(t)
	registerTestStructures(t, app, nil)
	_ = app.MorphStructuralState("scene", "combined", Transition{})
	snapshot, _ := app.CaptureComponentMorph("scene")
	data, _ := json.Marshal(snapshot)
	fresh := structureTestUI(t)
	registerTestStructures(t, fresh, nil)
	var target ComponentMorph
	_ = json.Unmarshal(data, &target)
	fresh.ReducedMotion = true
	if err := fresh.MorphComponent("scene", target, Transition{Duration: .3}); err != nil {
		t.Fatal(err)
	}
	if fresh.byID["combined"] == nil || fresh.byID["a"] != nil {
		t.Fatal("fresh app did not rebuild named state")
	}
	for _, w := range fresh.widgets {
		if w.componentMorph != nil {
			t.Fatal("reduced motion left an active morph", w.ID)
		}
	}
}

func TestStructuralValidationDoesNotAdvanceLiveMorphs(t *testing.T) {
	app := structureTestUI(t)
	registerTestStructures(t, app, nil)
	if err := app.MorphStructuralState("scene", "combined", Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	root := app.byID["scene"]
	input := app.byID["name"]
	if err := app.Focus("combined"); err != nil {
		t.Fatal(err)
	}
	beforeRoot, beforeInput := root.componentMorph.progress, input.componentMorph.progress
	app.AnimationTime = .25
	target, err := app.registeredStructure("scene").states.Build["individual"]("combined")
	if err != nil {
		t.Fatal(err)
	}
	target.Focus = "does-not-exist"
	if err := app.validateStructuralMorph("scene", target, Transition{Duration: 1}); err == nil {
		t.Fatal("invalid focus accepted")
	}
	if root.componentMorph.progress != beforeRoot || input.componentMorph.progress != beforeInput {
		t.Fatal("validation advanced the live animation")
	}
}
