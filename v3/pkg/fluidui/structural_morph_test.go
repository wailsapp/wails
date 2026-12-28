package fluidui

import (
	"errors"
	"math"
	"testing"
	"time"
)

func structureTestUI(t *testing.T) *UI {
	t.Helper()
	app := NewUI()
	if err := app.AddTree(idFlexColumn("outer", idFlexColumn("scene",
		idNewInput("name", InputProps{Value: "initial"}).Height(Px(32)),
		idNewSlider("a", SliderProps{Value: 20}).Height(Px(32)), idNewSlider("b", SliderProps{Value: 80}).Height(Px(32)),
	))); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 600, H: 500}); err != nil {
		t.Fatal(err)
	}
	return app
}
func structureTarget(change func([]MorphValue, []MorphValue) error) StructuralMorph {
	return StructuralMorph{
		Tree:   idFlexColumn("scene", idFlexColumn("inspector", idNewInput("name", InputProps{}).Height(Px(32))), idNewSlider("combined", SliderProps{}).Height(Px(32))),
		Retain: []string{"name"},
		Links:  []MorphLink{{From: []string{"a", "b"}, To: []string{"combined"}, Transfer: change}},
	}
}
func TestStructuralMorphRetainsEditingIdentityAndUndo(t *testing.T) {
	app := structureTestUI(t)
	original := app.byID["name"]
	_ = app.Focus("name")
	_ = app.SetSelection("name", 0, len("initial"))
	app.TextInput("edited")
	calls := 0
	target := structureTarget(func(values []MorphValue, dst []MorphValue) error {
		dst[0].Value = (values[0].Value + values[1].Value) / 2
		return nil
	})
	target.Tree.Children = append(target.Tree.Children, idNewButton("action", "Click", ButtonProps{OnClick: func() { calls++ }}).Height(Px(32)))
	if err := app.MorphStructure("scene", target, Transition{Duration: .5}); err != nil {
		t.Fatal(err)
	}
	if app.byID["name"] != original || app.Focused() != "name" || original.Text != "edited" || original.Parent != "inspector" {
		t.Fatal("lost retained editor state")
	}
	if app.byID["scene"].Parent != "outer" || app.byID["a"] != nil || app.byID["b"] != nil || app.byID["combined"].Value != 50 {
		t.Fatal("wrong replacement or transfer")
	}
	if !app.Undo("name") || original.Text != "initial" {
		t.Fatal("retained undo history lost")
	}
	app.Update(time.Millisecond)
	app.Update(time.Second)
	b := app.screenBounds(app.byID["action"])
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if calls != 1 {
		t.Fatal("new callback lost", calls)
	}
}
func TestStructuralMorphFailureIsAtomic(t *testing.T) {
	for _, kind := range []string{"transfer", "layout", "identity", "focus", "duplicate", "retained-child"} {
		t.Run(kind, func(t *testing.T) {
			app := structureTestUI(t)
			old := app.byID["name"]
			_ = app.Focus("name")
			target := structureTarget(nil)
			switch kind {
			case "transfer":
				target.Links[0].Transfer = func([]MorphValue, []MorphValue) error { return errors.New("conversion failed") }
			case "layout":
				target.Tree.Widget.Flex.Gap = math.NaN()
			case "identity":
				target.Links[0].Transfer = func(_ []MorphValue, d []MorphValue) error { d[0].ID = "changed"; return nil }
			case "focus":
				_ = app.Focus("a")
				target.Focus = "missing"
			case "duplicate":
				target.Links = append(target.Links, target.Links[0])
			case "retained-child":
				target.Retain = append(target.Retain, "scene")
			}
			before := app.Focused()
			if err := app.MorphStructure("scene", target, Transition{Duration: .5}); err == nil {
				t.Fatal("invalid replacement accepted")
			}
			if app.byID["name"] != old || app.byID["a"] == nil || app.byID["combined"] != nil || app.Focused() != before || old.Parent != "scene" {
				t.Fatal("failed transaction changed live tree")
			}
		})
	}
}
func TestStructuralMorphSplitFocusAndReducedMotion(t *testing.T) {
	app := structureTestUI(t)
	_ = app.Focus("a")
	if err := app.MorphStructure("scene", structureTarget(nil), Transition{Duration: .5}); err != nil {
		t.Fatal(err)
	}
	if app.Focused() != "combined" {
		t.Fatal("focus did not follow combine", app.Focused())
	}
	target := StructuralMorph{Tree: idFlexColumn("scene", idNewSlider("left", SliderProps{}), idNewSlider("right", SliderProps{})), Links: []MorphLink{{From: []string{"combined"}, To: []string{"left", "right"}, Transfer: func(v []MorphValue, d []MorphValue) error {
		d[0].Value = v[0].Value
		d[1].Value = v[0].Value
		return nil
	}}}, Focus: "right"}
	app.ReducedMotion = true
	if err := app.MorphStructure("scene", target, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	if app.Focused() != "right" || sharedMorphActive(app.byID["right"]) {
		t.Fatal("split focus or reduced motion failed")
	}
}

func TestStructuralMorphEquivalentReplacementPreservesState(t *testing.T) {
	app := structureTestUI(t)
	_ = app.Focus("name")
	_ = app.SetSelection("name", 0, 7)
	app.TextInput("one")
	app.TextInput(" two")
	app.Undo("name")
	target := StructuralMorph{Tree: idFlexColumn("scene", idNewInput("renamed", InputProps{}).Height(Px(32))), Links: []MorphLink{{From: []string{"name"}, To: []string{"renamed"}, PreserveState: true}}}
	if err := app.MorphStructure("scene", target, Transition{}); err != nil {
		t.Fatal(err)
	}
	if app.Focused() != "renamed" || app.byID["renamed"].Text != "one" {
		t.Fatal("state or focus was lost")
	}
	if !app.Redo("renamed") || app.byID["renamed"].Text != "one two" {
		t.Fatal("replacement redo history was lost")
	}
	if !app.Undo("renamed") || !app.Undo("renamed") || app.byID["renamed"].Text != "initial" {
		t.Fatal("replacement undo history was lost")
	}
}

func TestStructuralMorphRetainsCompleteTabs(t *testing.T) {
	app, tabs := tabsFixture(t, nil)
	if err := app.AddTree(idFlexColumn("scene")); err != nil {
		t.Fatal(err)
	}
	tabs.Parent = "scene"
	_ = app.SetTabsValue("tabs", "b")
	if err := app.Layout(Rect{W: 600, H: 500}); err != nil {
		t.Fatal(err)
	}
	original := app.byID["input-b"]
	_ = app.Focus("input-b")
	target := StructuralMorph{Tree: idFlexColumn("scene", idFlexColumn("new-parent", Element{Widget: &Widget{ID: "tabs", Kind: TabsKind, Flex: &FlexStyle{Width: Percent(100), Height: Px(200)}}})), Retain: []string{"tabs"}}
	if err := app.MorphStructure("scene", target, Transition{Duration: .3}); err != nil {
		t.Fatal(err)
	}
	if app.byID["tabs"] != tabs || app.byID["input-b"] != original || tabs.Tabs.Value != "b" || app.Focused() != "input-b" {
		t.Fatal("compound retained control lost identity/state/focus")
	}
}

func TestStructuralMorphHiddenSourcesTransferWithoutOriginFlash(t *testing.T) {
	app := structureTestUI(t)
	app.byID["a"].Hidden = true
	app.byID["b"].Hidden = true
	if err := app.MorphStructure("scene", structureTarget(func(s, d []MorphValue) error { d[0].Value = s[0].Value + s[1].Value; return nil }), Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	if app.byID["combined"].Value != 100 || sharedMorphActive(app.byID["combined"]) {
		t.Fatal("hidden source should transfer state without animating from origin")
	}
}

func TestStructuralMorphProviderFailureAndRemovalOwnership(t *testing.T) {
	for _, shared := range []bool{false, true} {
		app := structureTestUI(t)
		original := app.byID["name"]
		provider := &testStateProvider{value: 42}
		original.StateProvider = provider
		destination := idNewInput("renamed", InputProps{}).Height(Px(32))
		destination.Widget.StateProvider = &testStateProvider{failure: errors.New("restore rejected")}
		if shared {
			destination.Widget.StateProvider = provider
		}
		target := StructuralMorph{Tree: idFlexColumn("scene", destination), Links: []MorphLink{{From: []string{"name"}, To: []string{"renamed"}, PreserveState: true}}}
		if err := app.MorphStructure("scene", target, Transition{}); err == nil {
			t.Fatal("invalid provider restore accepted")
		}
		if app.byID["name"] != original || app.byID["renamed"] != nil || provider.value != 42 {
			t.Fatal("failed restore modified source")
		}
	}
	app := structureTestUI(t)
	removed, retained := 0, 0
	_, _ = app.OnRemove("a", func() { removed++ })
	_, _ = app.OnRemove("name", func() { retained++ })
	id := app.byID["name"].accessibilityID
	if err := app.MorphStructure("scene", structureTarget(nil), Transition{}); err != nil {
		t.Fatal(err)
	}
	if removed != 1 || retained != 0 || app.byID["name"].accessibilityID != id {
		t.Fatal("removal hooks or retained accessibility identity lost")
	}
}

func TestStructuralMorphUsesHostScaleForNewWidgets(t *testing.T) {
	app := structureTestUI(t)
	_ = app.SetTextScale(2)
	target := StructuralMorph{Tree: idFlexColumn("scene", idNewInput("new", InputProps{}).Height(TextPx(32)))}
	if err := app.MorphStructure("scene", target, Transition{}); err != nil {
		t.Fatal(err)
	}
	if got := app.byID["new"].Bounds.H; got != 64 {
		t.Fatalf("replacement ignored host text scale: %g", got)
	}
}
