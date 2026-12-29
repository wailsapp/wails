package fluidui

import (
	"encoding/json"
	"math"
	"testing"
)

func sharedMorphApp(t *testing.T) (*UI, ComponentMorph, ComponentMorph) {
	t.Helper()
	left := idFlexColumn("left", idNewInput("draft", InputProps{Value: "keep editing"}).Size(130, 32)).Size(180, 160).Padding(12)
	right := idFlexColumn("right", idNewButton("save", "Save", ButtonProps{}).Size(80, 32)).Size(180, 160).Padding(20)
	left.Widget.Transform = &Transform{Rotation: -.08, ScaleX: .95, ScaleY: 1.1}
	right.Widget.Transform = &Transform{Rotation: .12, ScaleX: 1.1, ScaleY: .9}
	app := gridTestApp(t, idFlexRow("scene", left, right).Gap(50).Padding(30), 600, 300)
	a, err := app.CaptureComponentMorph("scene")
	if err != nil {
		t.Fatal(err)
	}
	b := a.Clone()
	for i := range b.Parts {
		if b.Parts[i].ID == "draft" {
			b.Parts[i].Parent = "right"
			b.Parts[i].Flex.Width = Px(150)
		}
	}
	return app, a, b
}

func assertAffineClose(t *testing.T, a, b affine) {
	t.Helper()
	for _, p := range [][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		x, y := a.point(p[0], p[1])
		u, v := b.point(p[0], p[1])
		if math.Hypot(x-u, y-v) > 1e-7 {
			t.Fatalf("corresponding corners jump: (%g,%g) != (%g,%g)", x, y, u, v)
		}
	}
}

func TestSharedMorphPreservesScreenCornersStateAndInterruptions(t *testing.T) {
	app, a, b := sharedMorphApp(t)
	w := app.byID["draft"]
	app.setFocus(w, true)
	if err := app.SetSelection(w.ID, 2, 6); err != nil {
		t.Fatal(err)
	}
	identity := w.accessibilityID
	geometry := func() affine { return unitRectMatrix(app.worldBounds(w)).then(app.widgetMatrix(w, nil)) }
	before := geometry()
	if err := app.MorphComponent("scene", b, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	assertAffineClose(t, geometry(), before)
	if w != app.byID["draft"] || w.Parent != "right" || app.focused != w.ID || w.Text != "keep editing" || w.accessibilityID != identity {
		t.Fatal("reparent replaced control state, semantic identity or focus")
	}
	app.AnimationTime = .4
	app.StepEffects()
	mid := geometry()
	x, y := mid.point(.5, .5)
	if !app.containsPoint(w, x, y) {
		t.Fatal("displayed control is not clickable during morph")
	}
	if err := app.MorphComponent("scene", a, Transition{Duration: 1, Easing: EaseLinear}); err != nil {
		t.Fatal(err)
	}
	assertAffineClose(t, geometry(), mid)
	app.AnimationTime = 2
	app.StepEffects()
	assertAffineClose(t, geometry(), before)
	if w.componentMorph != nil || app.StepEffects() {
		t.Fatal("completed morph did not become idle")
	}
}

func TestSharedMorphRejectsGraphErrorsBeforeMutationAndLoadsJSON(t *testing.T) {
	app, _, b := sharedMorphApp(t)
	for _, parent := range []string{"draft", "missing", ""} {
		bad := b.Clone()
		for i := range bad.Parts {
			if bad.Parts[i].ID == "right" {
				bad.Parts[i].Parent = parent
			}
		}
		if err := app.MorphComponent("scene", bad, Transition{}); err == nil {
			t.Fatalf("accepted invalid graph with right parent %q", parent)
		}
		if app.byID["draft"].Parent != "left" || app.byID["right"].Parent != "scene" {
			t.Fatal("invalid graph partially changed live tree")
		}
	}
	data, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var restored ComponentMorph
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	app.ReducedMotion = true
	if err := app.MorphComponent("scene", restored, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	if app.byID["draft"].Parent != "right" || app.byID["draft"].componentMorph != nil {
		t.Fatal("reduced motion did not apply structure immediately")
	}
}

func TestSharedMorphEscapesAncestorClipsAndPreservesItsOwn(t *testing.T) {
	group := idFlexColumn("group", idNewInput("field", InputProps{Value: "draft"}).Size(100, 30)).Size(110, 40)
	left := idNewScrollArea("left", ScrollAreaProps{}, idFlexColumn("left-body", group).Height(Px(180))).Size(140, 120)
	right := idNewScrollArea("right", ScrollAreaProps{}, idFlexColumn("right-body").Height(Px(180))).Size(140, 120)
	app := gridTestApp(t, idFlexRow("scene", left, right).Gap(100), 400, 200)
	w := app.byID["field"]
	before := app.screenBounds(w)
	target, err := app.CaptureComponentMorph("scene")
	if err != nil {
		t.Fatal(err)
	}
	for i := range target.Parts {
		if target.Parts[i].ID == "group" {
			target.Parts[i].Parent = "right-body"
		}
	}
	if err := app.MorphComponent("scene", target, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	x, y := before.X+before.W/2, before.Y+before.H/2
	if app.hit(x, y) != w || !app.pointVisible(w, x, y) {
		t.Fatal("destination scroll clip intercepted the live control during its move")
	}
	app.byID["group"].component = &componentHooks{clip: true}
	app.byID["group"].Bounds.W = 10
	app.byID["group"].effects.layout.step(app.byID["group"].Bounds, 0, Transition{})
	// Move the child outside its own group's clip. The journey may escape the
	// destination scroll area, but must not escape this inner component clip.
	w.Bounds.X = 1000
	w.effects.layout.step(w.Bounds, 0, Transition{})
	box := app.screenBounds(w)
	if app.pointVisible(w, box.X+box.W/2, box.Y+box.H/2) {
		t.Fatal("moving group lost its own clip")
	}
}

func TestSharedMorphMovesCompleteTabsWithoutReinitializingThem(t *testing.T) {
	app, tabs := tabsFixture(t, &TabsOptions{Value: "b"})
	if err := app.AddTree(idFlexRow("scene", idFlexColumn("left").Grow(1), idFlexColumn("right").Grow(1))); err != nil {
		t.Fatal(err)
	}
	tabs.Parent, tabs.parent = "left", app.byID["left"]
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	before := tabs.Tabs
	target, err := app.CaptureComponentMorph("scene")
	if err != nil {
		t.Fatal(err)
	}
	for i := range target.Parts {
		if target.Parts[i].ID == tabs.ID {
			target.Parts[i].Parent = "right"
		}
	}
	if err := app.MorphComponent("scene", target, Transition{Duration: .2}); err != nil {
		t.Fatal(err)
	}
	if tabs.Tabs != before || tabs.Tabs.Value != "b" || app.byID["input-b"].Text != "b" {
		t.Fatal("moving complete tabs reinitialised its controller")
	}
}
