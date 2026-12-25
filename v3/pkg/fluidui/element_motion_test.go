package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func motionUI(t *testing.T, root Element) *UI {
	t.Helper()
	view := NewUI()
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	return view
}

// advance runs the clock as a window's host does.
func advance(t *testing.T, view *UI, seconds float64) {
	t.Helper()
	view.Flush()
	view.AnimationTime += seconds
	view.StepEffects()
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
}

func opacityOf(view *UI, id string) float64 {
	w, _ := view.Lookup(id)
	return w.effects.motion.value.Resolved().Opacity
}

func TestBindVisibleLeavesByTheExitAndComesBackByTheEntrance(t *testing.T) {
	shown := NewProperty(true)
	spec := &MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0),
		Transition: animations.TweenTransition(1, animations.Linear),
	}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec).BindVisible(shown)))
	card, _ := view.Lookup("card")
	advance(t, view, 0)
	advance(t, view, 2)
	if got := opacityOf(view, "card"); got != 1 {
		t.Fatalf("entrance ended at %v", got)
	}

	shown.Set(false)
	advance(t, view, 0)
	advance(t, view, .5)
	if card.Hidden || !card.Inert {
		t.Fatalf("mid-exit: hidden %v, inert %v", card.Hidden, card.Inert)
	}
	if got := opacityOf(view, "card"); got <= .1 || got >= .9 {
		t.Fatalf("mid-exit opacity = %v", got)
	}

	// Turning round in the middle starts from what is on screen.
	shown.Set(true)
	advance(t, view, 0)
	if got := opacityOf(view, "card"); got <= .1 || got >= .9 || card.Inert {
		t.Fatalf("after turning round: opacity %v, inert %v", got, card.Inert)
	}
	advance(t, view, 2)
	if got := opacityOf(view, "card"); got != 1 {
		t.Fatalf("turned round and ended at %v", got)
	}

	shown.Set(false)
	advance(t, view, 0)
	advance(t, view, 2)
	if !card.Hidden || card.Inert {
		t.Fatalf("after the exit: hidden %v, inert %v", card.Hidden, card.Inert)
	}
	if _, ok := view.Lookup("card"); !ok {
		t.Fatal("hiding removed the widget")
	}

	shown.Set(true)
	advance(t, view, 0)
	advance(t, view, .01)
	if got := opacityOf(view, "card"); card.Hidden || got > .1 {
		t.Fatalf("showing again: hidden %v, opacity %v", card.Hidden, got)
	}
}

func TestBindVisibleUsesAComponentTransition(t *testing.T) {
	shown := NewProperty(true)
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").
		WithComponentTransition(ComponentTransitionSpec{Effect: TransitionFade, Timing: Transition{Duration: 1}}).BindVisible(shown)))
	card, _ := view.Lookup("card")
	advance(t, view, 0)
	shown.Set(false)
	advance(t, view, 0)
	advance(t, view, .5)
	if card.Hidden || !card.Inert {
		t.Fatalf("hidden %v, inert %v: a component transition keeps its place and goes inert", card.Hidden, card.Inert)
	}
	if got := card.componentProgress(); got <= 0 || got >= 1 {
		t.Fatalf("progress = %v", got)
	}
}

func TestBindVisibleWithReducedMotionIsImmediate(t *testing.T) {
	shown := NewProperty(true)
	spec := &MotionSpec{Animate: animations.NewProps(), Exit: animations.NewProps().WithOpacity(0), Transition: animations.TweenTransition(1, animations.Linear)}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec).BindVisible(shown)))
	view.ReducedMotion = true
	advance(t, view, 0)
	shown.Set(false)
	advance(t, view, 0)
	card, _ := view.Lookup("card")
	if !card.Hidden {
		t.Fatal("reduced motion played the exit")
	}
}

func TestExitOfARepeatingSpecEnds(t *testing.T) {
	spec, ok := AnimationPresetWith("pulse", AnimationPresetOptions{Infinite: true})
	if !ok {
		t.Fatal("no preset")
	}
	spec.Exit = animations.NewProps().WithOpacity(0)
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec)))
	advance(t, view, 0)
	if err := view.RemoveAnimated("card"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		advance(t, view, .05)
	}
	if _, ok := view.Lookup("card"); ok {
		t.Fatal("the exit repeated, so the widget was never removed")
	}
}

func TestExitPresetPlaysKeyframes(t *testing.T) {
	spec := (&MotionSpec{Animate: animations.NewProps()}).ExitPreset("fadeOut", AnimationPresetOptions{Duration: 1})
	if spec == nil || len(spec.ExitKeyframes) == 0 {
		t.Fatalf("spec = %+v", spec)
	}
	if (&MotionSpec{}).ExitPreset("nothing", AnimationPresetOptions{}) != nil {
		t.Fatal("an unknown preset was accepted")
	}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec)))
	advance(t, view, 0)
	if err := view.RemoveAnimated("card"); err != nil {
		t.Fatal(err)
	}
	advance(t, view, .5)
	if got := opacityOf(view, "card"); got <= 0 || got >= 1 {
		t.Fatalf("halfway opacity = %v", got)
	}
	advance(t, view, 1)
	advance(t, view, .1)
	if _, ok := view.Lookup("card"); ok {
		t.Fatal("not removed")
	}
}

func TestExitVariantAloneIsAnExit(t *testing.T) {
	spec := &MotionSpec{
		Animate:     animations.NewProps(),
		Variants:    animations.Variants{"gone": animations.NewProps().WithOpacity(0)},
		ExitVariant: "gone",
		Transition:  animations.TweenTransition(1, animations.Linear),
	}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec)))
	advance(t, view, 0)
	if err := view.RemoveAnimated("card"); err != nil {
		t.Fatal(err)
	}
	if _, ok := view.Lookup("card"); !ok {
		t.Fatal("removed at once, with a variant to leave by")
	}
}

func TestAnimatePlaysAPresetOnAWidgetOnScreen(t *testing.T) {
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello")))
	if err := view.Animate("card", nil); err == nil {
		t.Fatal("a nil spec was accepted")
	}
	if err := view.Animate("missing", &MotionSpec{}); err == nil {
		t.Fatal("an unknown widget was accepted")
	}
	spec, _ := AnimationPresetWith("fadeIn", AnimationPresetOptions{Duration: 1})
	if err := view.Animate("card", spec); err != nil {
		t.Fatal(err)
	}
	advance(t, view, 0)
	advance(t, view, .5)
	if got := opacityOf(view, "card"); got <= 0 || got >= 1 {
		t.Fatalf("halfway opacity = %v", got)
	}
}

func TestReplayMotionPlaysTheEntranceAgain(t *testing.T) {
	spec := &MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(1, animations.Linear),
	}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec)))
	advance(t, view, 0)
	advance(t, view, 2)
	if err := view.ReplayMotion("card"); err != nil {
		t.Fatal(err)
	}
	advance(t, view, .25)
	if got := opacityOf(view, "card"); got > .1 {
		t.Fatalf("replay started at %v", got)
	}
	view.ReducedMotion = true
	if err := view.ReplayMotion("card"); err != nil {
		t.Fatal(err)
	}
	advance(t, view, 0)
	if got := opacityOf(view, "card"); got != 1 {
		t.Fatalf("with reduced motion a replay is at %v", got)
	}
}

func TestWithAnimationPresetReportsAnUnknownName(t *testing.T) {
	element := idText("card", "Hello").WithAnimationPreset("nothing")
	if element.Err() == nil {
		t.Fatal("no error")
	}
	if err := NewUI().AddTree(element); err == nil {
		t.Fatal("AddTree took it")
	}
	if idText("card", "Hello").WithAnimationPreset("fadeIn", AnimationPresetOptions{Duration: 1}).Widget.Motion == nil {
		t.Fatal("no motion")
	}
}

func TestHoverReachesADecorationAndWhatIsInIt(t *testing.T) {
	spec := &MotionSpec{Animate: animations.NewProps().WithScale(1), WhileHover: animations.NewProps().WithScale(2), Transition: animations.TweenTransition(.1, animations.Linear)}
	view := motionUI(t, idFlexColumn("root",
		idFlexColumn("card", idButton("inside", "Press").Width(Px(100)).Height(Px(30))).Width(Px(200)).Height(Px(100)).WithMotion(spec),
	))
	advance(t, view, 0)
	advance(t, view, 1)
	card, _ := view.Lookup("card")
	scale := func() float64 { return card.effects.motion.value.Resolved().ScaleX }
	view.PointerMove(150, 80) // the card, beside the button
	advance(t, view, 0)
	advance(t, view, 1)
	if scale() != 2 {
		t.Fatalf("over the card: scale %v", scale())
	}
	view.PointerMove(20, 15) // the button in it
	advance(t, view, 1)
	if scale() != 2 {
		t.Fatalf("over a child: scale %v", scale())
	}
	view.PointerMove(500, 500)
	advance(t, view, 0)
	advance(t, view, 1)
	if scale() != 1 {
		t.Fatalf("away: scale %v", scale())
	}
}

func TestOnFrameStopsWhenHiddenOrReduced(t *testing.T) {
	calls := 0
	shown := NewProperty(true)
	view := motionUI(t, idFlexColumn("root",
		idFlexColumn("page", idNewCustom("clock", func(*Renderer, Rect) {}).WithFlex(FlexStyle{Width: Px(10), Height: Px(10)}).
			OnFrame(func(float64) bool { calls++; return true })).BindVisible(shown),
	))
	step := func() bool {
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			t.Fatal(err)
		}
		return view.Update(0)
	}
	if !step() || calls != 1 {
		t.Fatalf("calls = %d", calls)
	}
	view.ReducedMotion = true
	if step(); calls != 1 {
		t.Fatalf("ran with reduced motion: %d", calls)
	}
	view.ReducedMotion = false
	shown.Set(false)
	if step(); calls != 1 {
		t.Fatalf("ran while hidden: %d", calls)
	}
}

func TestOnFrameOutsideDialogContentArea(t *testing.T) {
	run := func(scrolling bool) int {
		t.Helper()
		calls := 0
		children := []Element{
			idNewCustom("badge", func(*Renderer, Rect) {}).WithFlex(FlexStyle{
				Width:  Px(10),
				Height: Px(10),
				Margin: Edges{Top: -80},
			}).OnFrame(func(float64) bool {
				calls++
				return true
			}),
		}
		if scrolling {
			for i := range 20 {
				children = append(children, idText("row-"+string(rune('a'+i)), "Row content").WithFlex(FlexStyle{
					Height: Px(40),
				}))
			}
		}
		dialog := idDialog("dialog", children...).Title("Dialog")
		view := NewUI()
		r, err := newTestRenderer(600, 300, 1, NeutralLight())
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		view.MeasureWidget = r.MeasureWidget
		if err := view.AddTree(idButton("trigger", "Open").Trigger("dialog"), dialog); err != nil {
			t.Fatal(err)
		}
		if err := view.Layout(Rect{W: 600, H: 300}); err != nil {
			t.Fatal(err)
		}
		if err := view.OpenOverlay("dialog"); err != nil {
			t.Fatal(err)
		}
		if err := view.Layout(Rect{W: 600, H: 300}); err != nil {
			t.Fatal(err)
		}
		view.Update(0)
		return calls
	}

	if got := run(false); got != 1 {
		t.Fatalf("still dialog should run OnFrame for element outside content area: got %d calls, want 1", got)
	}
	if got := run(true); got != 0 {
		t.Fatalf("scrolling dialog should skip OnFrame for element outside content area: got %d calls, want 0", got)
	}
}

func morphStatesUI(t *testing.T, look Ref[string]) *UI {
	t.Helper()
	return motionUI(t, idFlexColumn("root",
		idText("title", "Hello").Width(Px(100)).WithSurface(SurfaceStyle{Radius: 4}).WithMorphStates(MorphStates{
			Initial: "small",
			Timing:  Transition{Duration: 1},
			States: map[string]func(*ComponentMorph){
				"small": nil,
				"large": func(m *ComponentMorph) {
					part := m.Part("title")
					part.Flex.Width = Px(300)
					part.Surface.Radius = 40
				},
			},
		}).BindMorphState(look),
	))
}

func TestMorphStatesFollowAProperty(t *testing.T) {
	look := NewProperty("small")
	view := morphStatesUI(t, look)
	advance(t, view, 0)
	if state, ok := view.MorphState("title"); !ok || state != "small" {
		t.Fatalf("state = %q, %v", state, ok)
	}
	look.Set("large")
	advance(t, view, 0)
	advance(t, view, .5)
	w, _ := view.Lookup("title")
	if view.presentationBounds(w).W <= 100 || view.presentationBounds(w).W >= 300 {
		t.Fatalf("halfway width = %v", view.presentationBounds(w).W)
	}
	advance(t, view, 2)
	if state, _ := view.MorphState("title"); state != "large" || w.Surface.Radius != 40 {
		t.Fatalf("state %q, radius %v", state, w.Surface.Radius)
	}
	look.Set("")
	advance(t, view, 0)
	advance(t, view, 2)
	if state, _ := view.MorphState("title"); state != "small" || w.Surface.Radius != 4 {
		t.Fatalf("back: state %q, radius %v", state, w.Surface.Radius)
	}
}

func TestMorphStatesRefuseWhatTheyDoNotHave(t *testing.T) {
	look := NewProperty("small")
	view := morphStatesUI(t, look)
	if err := view.MorphToState("title", "huge"); err == nil {
		t.Fatal("an unknown state was accepted")
	}
	if err := view.MorphToState("root", "large"); err == nil {
		t.Fatal("a widget with no states was accepted")
	}
	if err := view.RegisterMorphStates("root", MorphStates{Initial: "a"}); err == nil {
		t.Fatal("an initial state with no entry was accepted")
	}
}

func TestComponentMorphPart(t *testing.T) {
	view := motionUI(t, idFlexColumn("root", idText("title", "Hello").Width(Px(100))))
	target, err := view.CaptureComponentMorph("root")
	if err != nil {
		t.Fatal(err)
	}
	if target.Part("title") == nil || target.Part("missing") != nil {
		t.Fatal("Part found the wrong thing")
	}
	target.Part("title").Flex.Width = Px(200)
	w, _ := view.Lookup("title")
	if w.Flex.Width == Px(200) {
		t.Fatal("a capture shares its layout with the widget")
	}
}

func TestMotionVariantFollowsAProperty(t *testing.T) {
	variant := NewProperty("")
	spec := &MotionSpec{
		Animate:    animations.NewProps(),
		Variants:   animations.Variants{"faint": animations.NewProps().WithOpacity(.25)},
		Transition: animations.TweenTransition(.1, animations.Linear),
	}
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec).BindMotionVariant(variant)))
	advance(t, view, 0)
	variant.Set("faint")
	advance(t, view, 0)
	advance(t, view, 1)
	if got := opacityOf(view, "card"); got != .25 {
		t.Fatalf("opacity = %v", got)
	}
}

func TestReducedMotionEndsWhereAPresetEnds(t *testing.T) {
	spec, _ := AnimationPreset("fadeOut")
	view := motionUI(t, idFlexColumn("root", idText("card", "Hello").WithMotion(spec)))
	view.ReducedMotion = true
	advance(t, view, 0)
	advance(t, view, 0)
	if got := opacityOf(view, "card"); got != 0 {
		t.Fatalf("reduced motion left a fade out at %v", got)
	}
	view.ReducedMotion = false
	moving, _ := AnimationPreset("fadeOut")
	if err := view.Animate("card", moving); err != nil {
		t.Fatal(err)
	}
	advance(t, view, 0)
	advance(t, view, 5)
	advance(t, view, .1)
	if got := opacityOf(view, "card"); got != 0 {
		t.Fatalf("a fade out ended at %v", got)
	}
}

func TestMorphStatesMoveWithNoTimingOfTheirOwn(t *testing.T) {
	look := NewProperty("a")
	view := motionUI(t, idFlexColumn("root", idText("title", "Hello").Width(Px(100)).WithMorphStates(MorphStates{
		Initial: "a",
		States: map[string]func(*ComponentMorph){
			"a": nil,
			"b": func(m *ComponentMorph) { m.Part("title").Flex.Width = Px(300) },
		},
	}).BindMorphState(look)))
	view.Motion = &MotionTheme{} // a skin can have no layout timing
	advance(t, view, 0)
	look.Set("b")
	advance(t, view, 0)
	advance(t, view, .1)
	w, _ := view.Lookup("title")
	if width := view.presentationBounds(w).W; width <= 100 || width >= 300 {
		t.Fatalf("width = %v, so it did not animate", width)
	}
}

// A window with nothing else to do sleeps while what is drawn from a clock is hidden.
func TestOnFrameSleepsWhileHidden(t *testing.T) {
	for _, own := range []bool{false, true} {
		pending, shown := false, NewProperty(true)
		field := NewCustom(func(*Renderer, Rect) {}).ID("field").OnFrame(func(float64) bool { return true })
		if own { // a step of the widget's own keeps its say
			field = NewCustom(func(*Renderer, Rect) {}).ID("field")
			field.Widget.OnStep = func(*UI, *Widget) bool { return false }
			field.Widget.OnStepPending = func() bool { return pending }
			field = field.OnFrame(func(float64) bool { return true })
		}
		ui := motionUI(t, FlexColumn(FlexColumn(field).ID("page").BindVisible(shown)).ID("root"))
		show := func(on bool) {
			shown.Set(on)
			ui.Flush()
			ui.Update(0)
		}
		ui.Update(0)
		if !ui.HasPendingTimers() {
			t.Fatal("an animation on screen was not kept running")
		}
		show(false)
		if ui.HasPendingTimers() {
			t.Fatal("a hidden animation kept the window drawing")
		}
		pending = true
		if ui.HasPendingTimers() != own {
			t.Fatal("the widget's own step lost its timer")
		}
		pending = false
		show(true)
		if !ui.HasPendingTimers() {
			t.Fatal("the animation did not go on when shown again")
		}
		ui.ReducedMotion = true
		if ui.HasPendingTimers() {
			t.Fatal("reduced motion kept the window drawing")
		}
	}
}

func TestOnFramePreservesIndependentStepTimers(t *testing.T) {
	var calls []string
	e := idText("clock", "tick").
		OnFrame(func(float64) bool { calls = append(calls, "first"); return true }).
		OnFrame(func(float64) bool { calls = append(calls, "second"); return false })
	pending := false
	e.Widget.OnStep = func(*UI, *Widget) bool { calls = append(calls, "step"); return false }
	e.Widget.OnStepPending = func() bool { return pending }
	view := motionUI(t, e)
	view.Update(0)
	if !view.HasPendingTimers() || len(calls) != 3 || calls[0] != "step" || calls[1] != "first" || calls[2] != "second" {
		t.Fatalf("a quiet step stopped the clock: %v", calls)
	}
	pending, e.Widget.Hidden = true, true
	view.Update(0)
	if !view.HasPendingTimers() || len(calls) != 4 || calls[3] != "step" {
		t.Fatalf("a hidden clock stopped its independent timer: %v", calls)
	}
}

// Each callback can end what the next one runs for.
func TestOnFrameStopsWithTheCallbackThatEndsIt(t *testing.T) {
	for name, end := range map[string]func(*UI, *Widget){
		"removed":        func(ui *UI, w *Widget) { ui.Remove(w.ID) },
		"hidden":         func(_ *UI, w *Widget) { w.Hidden = true },
		"reduced motion": func(ui *UI, _ *Widget) { ui.ReducedMotion = true },
	} {
		for _, from := range []string{"step", "frame"} {
			t.Run(name+" by a "+from, func(t *testing.T) {
				var ui *UI
				var e Element
				ran := 0
				e = idText("clock", "tick")
				if from == "step" {
					e.Widget.OnStep = func(ui *UI, w *Widget) bool { end(ui, w); return false }
				} else {
					e = e.OnFrame(func(float64) bool { end(ui, e.Widget); return false })
				}
				e = e.OnFrame(func(float64) bool { ran++; return true })
				ui = motionUI(t, e)
				if ui.Update(0); ran != 0 {
					t.Fatalf("ran %d times after it", ran)
				}
			})
		}
	}
}

func TestOnFrameSleepsWhileScrolledAway(t *testing.T) {
	calls, steps, pending := 0, 0, false
	clock := idNewCustom("clock", func(*Renderer, Rect) {}).WithFlex(FlexStyle{Width: Px(20), Height: Px(20)}).
		OnFrame(func(float64) bool { calls++; return true })
	clock.Widget.OnStep = func(*UI, *Widget) bool { steps++; return false }
	clock.Widget.OnStepPending = func() bool { return pending }
	ui := motionUI(t, ScrollArea(idFlexColumn("page", clock, idFlexColumn("rest").WithFlex(FlexStyle{Direction: Column, Width: Px(20), Height: Px(3000), NoShrink: true}))).ID("scroll").WithFlex(FlexStyle{Width: Px(200), Height: Px(200)}))
	at := func(y float64) {
		t.Helper()
		if err := ui.ScrollTo("scroll", 0, y); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(ui.Viewport); err != nil {
			t.Fatal(err)
		}
		ui.Update(0)
	}
	if at(0); calls != 1 || !ui.HasPendingTimers() {
		t.Fatalf("in view: %d calls", calls)
	}
	if at(1000); calls != 1 || ui.HasPendingTimers() {
		t.Fatalf("scrolled away: %d calls, pending %v", calls, ui.HasPendingTimers())
	}
	if pending = true; !ui.HasPendingTimers() || steps != 2 {
		t.Fatalf("the independent timer stopped after %d steps", steps)
	}
	pending = false
	if at(0); calls != 2 || !ui.HasPendingTimers() {
		t.Fatalf("back in view: %d calls", calls)
	}
	// One that fades itself in from nothing has to be able to start.
	clock.Widget.Opacity = new(float64)
	if ui.Update(0); calls != 3 {
		t.Fatal("a transparent element did not run")
	}
}
