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
