package view

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAViewMovesWithTheToolkitsMotion(t *testing.T) {
	shown := fluidui.NewProperty(true)
	b := NewBindings()
	Bind(b, "t.shown", shown)
	h := mountNodes(t, b, `{"id": "x", "type": "card",
	  "motion": {"enter": {"opacity": 0, "y": 24}, "exit": {"opacity": 0}, "hover": {"scale": 1.04}, "transition": {"duration": 0.3}},
	  "bindings": {"visible": {"source": "t.shown", "mode": "oneWay"}}}`)
	card := h.widget(viewdoc.WidgetID("x"))
	if card.Motion == nil || !card.Motion.Initial.HasAny() || !card.Motion.WhileHover.HasAny() {
		t.Fatalf("motion = %+v", card.Motion)
	}
}

func TestAStateBindingMorphsANode(t *testing.T) {
	look := fluidui.NewProperty("small")
	b := NewBindings()
	Bind(b, "t.look", look)
	h := mountNodes(t, b, `{"id": "x", "type": "card",
	  "motion": {"states": {"small": {}, "large": {"style": {"width": "300px"}}}, "state": "small", "transition": {"duration": 0.1}},
	  "bindings": {"state": {"source": "t.look", "mode": "oneWay"}}}`)
	view, id := h.native.UI, viewdoc.WidgetID("x")
	if state, ok := view.MorphState(id); !ok || state != "small" {
		t.Fatalf("state = %q, %v", state, ok)
	}
	look.Set("large")
	h.settle()
	if state, _ := view.MorphState(id); state != "large" {
		t.Fatalf("state = %q", state)
	}
	if width := h.widget(id).Flex.Width; width != fluidui.Px(300) {
		t.Fatalf("width = %+v", width)
	}
}

// fadingCard is a card whose motion is the shape Constructor writes, shown by a binding.
func fadingCard(t *testing.T, shown *fluidui.Property[bool]) *harness {
	t.Helper()
	b := NewBindings()
	Bind(b, "t.shown", shown)
	return mountNodes(t, b, `{"id": "x", "type": "card",
	  "motion": {"enter": {"preset": "fadeInUp", "duration": 0.3, "delay": 0.1}, "exit": {"preset": "fadeOutDown", "duration": 0.2}},
	  "bindings": {"visible": {"source": "t.shown", "mode": "oneWay"}}}`)
}

// at moves the window's clock, as a frame does, and reports whether anything moved.
func (h *harness) at(seconds float64) bool {
	h.t.Helper()
	h.native.UI.AnimationTime = seconds
	moved := h.native.UI.StepEffects()
	h.settle()
	return moved
}

func TestAPresetPlaysThroughTheToolkit(t *testing.T) {
	h := fadingCard(t, fluidui.NewProperty(true))
	card := h.widget(viewdoc.WidgetID("x"))
	if card.Motion == nil || len(card.Motion.Keyframes) == 0 || len(card.Motion.ExitKeyframes) == 0 {
		t.Fatalf("motion = %+v", card.Motion)
	}
	if got := card.Motion.Transition; got.Duration != .3 || got.Delay != .1 {
		t.Fatalf("enter timing %+v", got)
	}
	if got := card.Motion.ExitTransition; got.Duration != .2 {
		t.Fatalf("exit timing %+v", got)
	}
}

func TestHidingPlaysTheExitAndShowingTheEntrance(t *testing.T) {
	shown := fluidui.NewProperty(true)
	h := fadingCard(t, shown)
	card := h.widget(viewdoc.WidgetID("x"))
	h.at(1)
	h.at(5) // the entrance is over
	shown.Set(false)
	h.settle()
	if card.Hidden || !card.Inert {
		t.Fatalf("hidden %v, inert %v, as the exit starts", card.Hidden, card.Inert)
	}
	h.at(5.1)
	if card.Hidden {
		t.Fatal("hidden before the exit ended")
	}
	h.at(6)
	h.at(6.1)
	if !card.Hidden || card.Inert {
		t.Fatalf("hidden %v, inert %v, after the exit", card.Hidden, card.Inert)
	}
	h.at(7) // (the toolkit runs the entrance out of sight once, and then it stops)
	if h.at(8) {
		t.Fatal("something still moves while it is hidden")
	}
	shown.Set(true)
	h.settle()
	h.at(9)
	if card.Hidden {
		t.Fatal("not shown again")
	}
	if !h.at(9.25) {
		t.Fatal("the entrance did not play as it came back")
	}
}

func TestReducedMotionGoesStraightThere(t *testing.T) {
	shown := fluidui.NewProperty(true)
	h := fadingCard(t, shown)
	h.native.UI.ReducedMotion = true
	card := h.widget(viewdoc.WidgetID("x"))
	h.at(1)
	shown.Set(false)
	h.settle()
	if !card.Hidden {
		t.Fatal("reduced motion played the exit")
	}
	shown.Set(true)
	h.settle()
	h.at(1.01)
	if card.Hidden {
		t.Fatal("not shown again")
	}
	if h.at(1.2) {
		t.Fatal("reduced motion played the entrance")
	}
}

func TestAViewWithoutMotionHasNone(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "x", "type": "card"}`)
	if card := h.widget(viewdoc.WidgetID("x")); card.Motion != nil || card.ComponentTransition != nil {
		t.Fatalf("motion %v, transition %v", card.Motion, card.ComponentTransition)
	}
	h.at(1)
	if h.at(2) {
		t.Fatal("a still view asked for a frame")
	}
}

func TestPagesMoveWithAScene(t *testing.T) {
	page := fluidui.NewProperty("")
	b := NewBindings()
	Bind(b, "t.page", page)
	h := mountNodes(t, b, `{"id": "pages_1", "type": "pages",
	  "motion": {"scene": {"effect": "slide", "transition": {"duration": 1, "ease": "linear"}}},
	  "bindings": {"value": {"source": "t.page", "mode": "oneWay"}},
	  "children": [
	    {"id": "home", "type": "column", "name": "Home", "children": [
	      {"id": "heading_1", "type": "heading", "props": {"text": "Home"}},
	      {"id": "card_1", "type": "card", "style": {"width": "200px", "height": "80px"}}]},
	    {"id": "projects", "type": "column", "name": "Projects", "children": [
	      {"id": "heading_2", "type": "heading", "props": {"text": "Projects"}},
	      {"id": "card_2", "type": "card", "style": {"width": "500px", "height": "160px"}}]}]}`)
	view := h.native.UI
	if h.widget(viewdoc.WidgetID("home")).Hidden || !h.widget(viewdoc.WidgetID("projects")).Hidden {
		t.Fatal("the first page shows")
	}
	page.Set("Projects")
	h.settle()
	if !view.ScenePlaying(viewdoc.WidgetID("pages_1")) {
		t.Fatal("changing page should play the scene")
	}
	if h.widget(viewdoc.WidgetID("projects")).Hidden || h.widget(viewdoc.WidgetID("home")).Hidden {
		t.Fatal("both pages show while the scene plays")
	}
	if !view.ScenePlaying(viewdoc.WidgetID("pages_1")) {
		t.Fatal("no scene")
	}
	length, _ := view.SceneLength(viewdoc.WidgetID("pages_1"))
	if length != 1 {
		t.Fatalf("the file's timing: %v", length)
	}
	view.StepEffects() // the first frame starts it
	view.AnimationTime += 2
	view.StepEffects()
	h.settle()
	if view.ScenePlaying(viewdoc.WidgetID("pages_1")) || !h.widget(viewdoc.WidgetID("home")).Hidden {
		t.Fatal("the scene should end on the new page")
	}
}
