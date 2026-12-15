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
		{"button", Button("b", "Go").Variant(Outline).Disabled().Trigger("d"),
			Button("b", "Go").Variant(Outline).Disabled().Trigger("d")},
		{"input", Input("i").Value("x").Placeholder("p").Invalid(true), Input("i").Value("x").Placeholder("p").Invalid()},
		{"slider", Slider("s").Position(3).Range(1, 9).Step(2), Slider("s").Position(3).Step(2).Range(1, 9)},
		{"text", Text("t", "hi").FontSize(12).Weight(600), Text("t", "hi").FontSize(12).Weight(600)},
		{"checkbox", Checkbox("c").Checked(), Checkbox("c").Checked()},
	}
	for _, c := range cases {
		got, want := *c.got.Widget, *c.want.Widget
		got.OnEvent, want.OnEvent = nil, nil // funcs are never DeepEqual
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v want %+v", c.name, got.Text, want.Text)
		}
	}
	ui := NewUI()
	if err := ui.AddTree(FlexRow("r", Button("go", "Go").OnClick(func() { clicked = true }))); err != nil {
		t.Fatal(err)
	}
	ui.byID["go"].OnEvent(Event{Type: Click})
	if !clicked {
		t.Fatal("OnClick not wired")
	}
}

func TestOnChangeAndCommitCompose(t *testing.T) {
	var changed, committed string
	e := Input("i").OnChange(func(s string) { changed = s }).OnCommit(func(s string) { committed = s })
	e.Widget.OnEvent(Event{Type: Change, Value: "a"})
	e.Widget.OnEvent(Event{Type: Commit, Value: "b"})
	if changed != "a" || committed != "b" {
		t.Fatal(changed, committed)
	}
}
