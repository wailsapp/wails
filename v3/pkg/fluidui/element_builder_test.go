package fluidui

import (
	"reflect"
	"testing"
)

func TestFluentControlsMatchPropsConstructors(t *testing.T) {
	clicked := false
	cases := []struct {
		name      string
		got, want Element
	}{
		{"button", idButton("b", "Go").Variant(Outline).Disabled().Trigger("d"),
			idButton("b", "Go").Variant(Outline).Disabled().Trigger("d")},
		{"input", idInput("i").Value("x").Placeholder("p").Invalid(true), idInput("i").Value("x").Placeholder("p").Invalid()},
		{"slider", idSlider("s").Position(3).Range(1, 9).Step(2), idSlider("s").Position(3).Step(2).Range(1, 9)},
		{"text", idText("t", "hi").FontSize(12).Weight(600), idText("t", "hi").FontSize(12).Weight(600)},
		{"checkbox", idCheckbox("c").Checked(), idCheckbox("c").Checked()},
	}
	for _, c := range cases {
		got, want := *c.got.Widget, *c.want.Widget
		got.OnEvent, want.OnEvent = nil, nil // funcs are never DeepEqual
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v want %+v", c.name, got.Text, want.Text)
		}
	}
	ui := NewUI()
	if err := ui.AddTree(idFlexRow("r", idButton("go", "Go").OnClick(func() { clicked = true }))); err != nil {
		t.Fatal(err)
	}
	ui.byID["go"].OnEvent(Event{Type: Click})
	if !clicked {
		t.Fatal("OnClick not wired")
	}
}

func TestOnChangeAndCommitCompose(t *testing.T) {
	var changed, committed string
	e := idInput("i").OnChange(func(s string) { changed = s }).OnCommit(func(s string) { committed = s })
	e.Widget.OnEvent(Event{Type: Change, Value: "a"})
	e.Widget.OnEvent(Event{Type: Commit, Value: "b"})
	if changed != "a" || committed != "b" {
		t.Fatal(changed, committed)
	}
}

func TestOpacityModifier(t *testing.T) {
	faint := idText("faint", "Faint").Opacity(.4)
	if faint.Widget.Opacity == nil || *faint.Widget.Opacity != .4 {
		t.Fatalf("Opacity = %v, want .4", faint.Widget.Opacity)
	}

	chained := idText("chained", "Chained").WithOpacity(.2).Opacity(.8)
	if chained.Widget.Opacity == nil || *chained.Widget.Opacity != .8 {
		t.Fatalf("chained Opacity = %v, want .8", chained.Widget.Opacity)
	}

	compound := idDialog("dialog").Opacity(.3).built()
	if compound.Widget.Opacity == nil || *compound.Widget.Opacity != .3 {
		t.Fatalf("compound Opacity = %v, want .3", compound.Widget.Opacity)
	}

	legacy := idText("legacy", "Legacy").WithOpacity(.6)
	if legacy.Widget.Opacity == nil || *legacy.Widget.Opacity != .6 {
		t.Fatalf("WithOpacity = %v, want .6", legacy.Widget.Opacity)
	}
}
