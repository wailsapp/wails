package viewdoc

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func motionNode(t *testing.T, motion string) *Node {
	t.Helper()
	var n Node
	source := `{"id":"card","type":"card","props":{},"motion":` + motion + `,"children":[{"id":"inner","type":"text","props":{"text":"Hello"}}]}`
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	return &n
}

func TestMotionRoundTrips(t *testing.T) {
	source := `{"id":"card","type":"card","motion":{"enter":{"opacity":0,"y":24},"exitPreset":"fadeOutDown","hover":{"scale":1.04},"transition":{"duration":0.3,"ease":"easeOut"},"states":{"large":{"style":{"width":"420px"},"parts":{"inner":{"style":{"opacity":"0.5"}}}},"small":{}},"state":"small"}}`
	var n Node
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != source {
		t.Fatalf("saved as\n%s\nwant\n%s", data, source)
	}
	motion, err := n.Motion()
	if err != nil {
		t.Fatal(err)
	}
	if motion.Enter.Props["y"] != 24 || motion.Exit.Preset != "fadeOutDown" || motion.State != "small" || len(motion.States) != 2 {
		t.Fatalf("decoded %+v", motion)
	}
}

// The shape the Inspector writes, byte for byte, and with nothing added to a node that has none.
func TestMotionPhasesRoundTrip(t *testing.T) {
	source := `{"id":"card","type":"card","motion":{"enter":{"preset":"fadeInUp","duration":0.3,"delay":0},"exit":{"preset":"fadeOutDown","duration":0.2}}}`
	var n Node
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != source {
		t.Fatalf("saved as\n%s\nwant\n%s", data, source)
	}
	motion, err := n.Motion()
	if err != nil {
		t.Fatal(err)
	}
	if motion.Enter.Preset != "fadeInUp" || motion.Enter.Duration != .3 || motion.Exit.Preset != "fadeOutDown" || motion.Exit.Duration != .2 {
		t.Fatalf("decoded %+v", motion)
	}
	encoded, err := json.Marshal(motion)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"enter":{"preset":"fadeInUp","duration":0.3},"exit":{"preset":"fadeOutDown","duration":0.2}}`; string(encoded) != want {
		t.Fatalf("encoded as\n%s\nwant\n%s", encoded, want)
	}
	plain, err := json.Marshal(Node{ID: "a", Type: "text"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), "motion") {
		t.Fatalf("a node with no motion says %s", plain)
	}
	if none, err := (&Node{ID: "a", Type: "text"}).Motion(); none != nil || err != nil {
		t.Fatalf("a node with no motion gave %+v, %v", none, err)
	}
}

// A reader that knows nothing of a key inside motion must not lose it, and a phase's
// properties stay in the order a saved file has always had.
func TestMotionSurvivesAsTheFileWroteIt(t *testing.T) {
	source := `{"id":"card","type":"card","motion":{"enter":{"preset":"fadeIn"},"timeline":[{"at":1}]},"later":{"x":1}}`
	var n Node
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]json.RawMessage
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if string(back["motion"]) != `{"enter":{"preset":"fadeIn"},"timeline":[{"at":1}]}` || string(back["later"]) != `{"x":1}` {
		t.Fatalf("saved as %s", data)
	}
	phase, err := json.Marshal(MotionPhase{Props: MotionProps{"y": 24, "opacity": 0}, Duration: .2})
	if err != nil {
		t.Fatal(err)
	}
	if string(phase) != `{"duration":0.2,"opacity":0,"y":24}` {
		t.Fatalf("phase saved as %s", phase)
	}
}

func TestOlderSpellingsReadAsPhases(t *testing.T) {
	motion, err := motionNode(t, `{"preset":"fadeIn","exitPreset":"fadeOut","transition":{"duration":2}}`).Motion()
	if err != nil {
		t.Fatal(err)
	}
	if motion.Enter.Preset != "fadeIn" || motion.Exit.Preset != "fadeOut" || motion.Preset != "" || motion.ExitPreset != "" {
		t.Fatalf("decoded %+v", motion)
	}
	if issues := ValidateNode(motionNode(t, `{"preset":"fadeIn","exitPreset":"fadeOut","transition":{"duration":2}}`)); len(issues) != 0 {
		t.Fatalf("an older file is no longer good: %+v", issues)
	}
}

func TestMotionValidates(t *testing.T) {
	cases := []struct{ name, motion, property, says string }{
		{"key", `{"entr":{}}`, "motion.entr", "enter"},
		{"not an object", `3`, "motion", "object"},
		{"unknown preset", `{"enter":{"preset":"fadeInUpp"}}`, "motion.enter.preset", "did you mean fadeInUp"},
		{"unknown exit preset", `{"exit":{"preset":"fadeOutDwn"}}`, "motion.exit.preset", "did you mean fadeOutDown"},
		{"hopeless preset", `{"enter":{"preset":"xqzzyplugh"}}`, "motion.enter.preset", "wails3 edit list"},
		{"preset is a number", `{"enter":{"preset":3}}`, "motion.enter.preset", "name of a preset"},
		{"duration in words", `{"enter":{"preset":"fadeIn","duration":"fast"}}`, "motion.enter.duration", "number of seconds"},
		{"misspelt key", `{"enter":{"prest":"fadeIn"}}`, "motion.enter.prest", "did you mean preset"},
		{"misspelt number", `{"enter":{"duraton":1,"preset":"fadeIn"}}`, "motion.enter.duraton", "did you mean duration"},
		{"negative duration", `{"enter":{"preset":"fadeIn","duration":-1}}`, "motion.enter.duration", "from 0 to 60"},
		{"long delay", `{"exit":{"preset":"fadeOut","delay":61}}`, "motion.exit.delay", "from 0 to 60"},
		{"time alone", `{"enter":{"duration":1}}`, "motion.enter.duration", "add a preset to enter, such as fadeIn"},
		{"delay alone", `{"exit":{"delay":1}}`, "motion.exit.delay", "add a preset to exit, such as fadeOut"},
		{"preset and properties", `{"enter":{"preset":"fadeIn","y":3}}`, "motion.enter", "not both"},
		{"both spellings", `{"preset":"fadeIn","enter":{"preset":"zoomIn"}}`, "motion.enter.preset", "one or the other"},
		{"both exit spellings", `{"exitPreset":"fadeOut","exit":{"preset":"zoomOut"}}`, "motion.exit.preset", "one or the other"},
		{"a duration against a spring", `{"enter":{"y":3,"duration":1},"transition":{"spring":"gentle"}}`, "motion.enter.duration", "own timing"},
		{"property", `{"enter":{"opcity":0}}`, "motion.enter.opcity", "opacity"},
		{"opacity", `{"enter":{"opacity":2}}`, "motion.enter.opacity", "from 0 to 1"},
		{"preset", `{"preset":"bounceyy"}`, "motion.preset", "bounce"},
		{"preset and enter", `{"preset":"bounce","enter":{"y":3}}`, "motion.enter", "one or the other"},
		{"exit preset", `{"exitPreset":"nothing"}`, "motion.exitPreset", "no preset"},
		{"effect", `{"effect":"irs"}`, "motion.effect", "iris"},
		{"custom shader", `{"effect":"custom"}`, "motion.effect", "only available from Go"},
		{"effect and exit", `{"effect":"fade","exit":{"y":3}}`, "motion.effect", "no use for exit"},
		{"effect and exit preset", `{"effect":"fade","exit":{"preset":"fadeOut"}}`, "motion.effect", "no use for exit"},
		{"duration", `{"enter":{"y":1},"transition":{"duration":-1}}`, "motion.transition.duration", "from 0 to 60"},
		{"ease", `{"enter":{"y":1},"transition":{"ease":"easyOut"}}`, "motion.transition.ease", "easeOut"},
		{"spring", `{"enter":{"y":1},"transition":{"spring":"bouncy"}}`, "motion.transition.spring", "no spring"},
		{"spring and duration", `{"enter":{"y":1},"transition":{"spring":"gentle","duration":1}}`, "motion.transition.spring", "own timing"},
		{"ease of a state", `{"states":{"a":{}},"state":"a","transition":{"ease":"bounceOut"}}`, "motion.transition.ease", "or a spring"},
		{"no initial state", `{"states":{"a":{}}}`, "motion.state", "starts in"},
		{"unknown initial state", `{"states":{"a":{}},"state":"b"}`, "motion.state", "starts in"},
		{"state without states", `{"state":"a"}`, "motion.state", "no states"},
		{"style of a state", `{"states":{"a":{"style":{"widht":"3px"}}},"state":"a"}`, "motion.states.a.style.widht", "width"},
		{"part of a state", `{"states":{"a":{"parts":{"outer":{"style":{"opacity":"1"}}}}},"state":"a"}`, "motion.states.a.parts.outer", "inside"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			issues := ValidateNode(motionNode(t, c.motion))
			for _, issue := range issues {
				if issue.Property == c.property {
					if !strings.Contains(issue.Message, c.says) {
						t.Fatalf("%q does not say %q", issue.Message, c.says)
					}
					return
				}
			}
			t.Fatalf("no issue on %s: %+v", c.property, issues)
		})
	}
	for _, good := range []string{
		`{"preset":"fadeInUp"}`,
		`{"enter":{"preset":"fadeInUp","duration":0.3,"delay":0},"exit":{"preset":"fadeOutDown","duration":0.2}}`,
		`{"enter":{"preset":"fadeIn","delay":0.2},"exit":{"preset":"fadeOut","delay":0.1}}`,
		`{"enter":{"opacity":0,"y":24,"duration":0.2,"delay":0.1},"exit":{"opacity":0,"duration":0.1},"transition":{"ease":"backOut"}}`,
		`{"enter":{"preset":"fadeIn","duration":0.2},"hover":{"scale":1.1},"transition":{"spring":"gentle"}}`,
		`{"preset":"fadeInUp","exitPreset":"fadeOutDown","transition":{"duration":0.4,"delay":0.1}}`,
		`{"enter":{"opacity":0,"y":24},"exit":{"opacity":0},"hover":{"scale":1.04},"tap":{"scale":0.96},"focus":{"scale":1.02},"transition":{"spring":"gentle"}}`,
		`{"effect":"iris","transition":{"duration":0.5,"ease":"easeInOut"}}`,
		`{"states":{"small":{},"large":{"style":{"width":"300px","border-radius":"24px"},"parts":{"inner":{"style":{"opacity":"0.5"}}}}},"state":"small"}`,
	} {
		if issues := ValidateNode(motionNode(t, good)); len(issues) != 0 {
			t.Errorf("%s: %+v", good, issues)
		}
	}
}

func TestStateBindingNeedsStates(t *testing.T) {
	var n Node
	source := `{"id":"card","type":"card","motion":{"enter":{"y":1}},"bindings":{"state":{"source":"home.look","mode":"oneWay"}}}`
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	for _, issue := range ValidateNode(&n) {
		if issue.Property == "state" && strings.Contains(issue.Message, "motion.states") {
			return
		}
	}
	t.Fatal("not reported")
}

func TestMotionIsTheToolkitsMotion(t *testing.T) {
	motion, err := motionNode(t, `{"enter":{"opacity":0,"y":24},"exit":{"x":10},"hover":{"scale":1.5},"transition":{"duration":0.5,"ease":"backOut"}}`).Motion()
	if err != nil {
		t.Fatal(err)
	}
	spec := motion.Spec()
	if !spec.Initial.HasOpacity() || !spec.Exit.HasAny() || !spec.WhileHover.HasAny() || spec.Transition.Duration != .5 {
		t.Fatalf("spec = %+v", spec)
	}
	preset, err := motionNode(t, `{"preset":"bounce","exitPreset":"fadeOut"}`).Motion()
	if err != nil {
		t.Fatal(err)
	}
	spec = preset.Spec()
	if len(spec.Keyframes) == 0 || len(spec.ExitKeyframes) == 0 {
		t.Fatalf("preset spec = %+v", spec)
	}
	if none, _ := motionNode(t, `{"states":{"a":{}},"state":"a"}`).Motion(); none.Spec() != nil {
		t.Fatal("states alone gave a spec")
	}
}

func motionWindow(motion string) *Window {
	var root Node
	source := `{"id":"page","type":"page","children":[{"id":"card","type":"card","motion":` + motion + `,"children":[{"id":"inner","type":"text","props":{"text":"Hello"}}]}]}`
	if err := json.Unmarshal([]byte(source), &root); err != nil {
		panic(err)
	}
	return &Window{ID: "main", Width: 640, Height: 480, Root: &root}
}

func TestBuiltWidgetsMoveExceptOnTheCanvas(t *testing.T) {
	window := motionWindow(`{"enter":{"opacity":0},"effect":"iris"}`)
	card := func(options RenderOptions) *fluidui.Widget {
		t.Helper()
		widgets, _, err := BuildWidgetsWithOptions(window, "", options)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range widgets {
			if w.ID == WidgetID("card") {
				return w
			}
		}
		t.Fatal("no card")
		return nil
	}
	if live := card(RenderOptions{}); live.Motion == nil || live.ComponentTransition == nil || live.ComponentTransition.Effect != fluidui.TransitionIris {
		t.Fatalf("running: motion %v, transition %v", live.Motion, live.ComponentTransition)
	}
	if canvas := card(RenderOptions{Design: true}); canvas.Motion != nil || canvas.ComponentTransition != nil {
		t.Fatal("the canvas animates")
	}
}

func TestSetMotionKeepsWhatItDoesNotKnow(t *testing.T) {
	n := motionNode(t, `{"preset":"fadeIn","timeline":[{"at":1}]}`)
	motion, err := n.Motion()
	if err != nil {
		t.Fatal(err)
	}
	motion.Exit.Preset = "fadeOut"
	if err := n.SetMotion(motion); err != nil {
		t.Fatal(err)
	}
	if got, want := string(n.Extra[MotionKey]), `{"enter":{"preset":"fadeIn"},"exit":{"preset":"fadeOut"},"timeline":[{"at":1}]}`; got != want {
		t.Fatalf("wrote %s, want %s", got, want)
	}
	n = motionNode(t, `{"enter":{"preset":"fadeIn"}}`)
	if err := n.SetMotion(&NodeMotion{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := n.Extra[MotionKey]; ok {
		t.Fatal("an empty motion stayed")
	}
}

func TestWalkthroughPlaysEachPhaseOnce(t *testing.T) {
	steps := func(source string) []MotionStep {
		t.Helper()
		motion, err := motionNode(t, source).Motion()
		if err != nil {
			t.Fatal(err)
		}
		return motion.Walkthrough()
	}
	both := steps(`{"enter":{"preset":"fadeIn","duration":0.3,"delay":0.1},"exit":{"preset":"fadeOut","duration":0.2},"hover":{"scale":2},"transition":{"repeat":-1}}`)
	if len(both) != 2 {
		t.Fatalf("%d steps", len(both))
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(both[0].Seconds, .4) || !near(both[1].Seconds, .2) {
		t.Fatalf("it takes %v and %v", both[0].Seconds, both[1].Seconds)
	}
	if both[0].Spec.WhileHover.HasAny() || both[0].Spec.Transition.Repeat != 0 || both[0].Spec.ExitKeyframes != nil {
		t.Fatalf("the entrance brought more with it: %+v", both[0].Spec)
	}
	if len(both[1].Spec.Keyframes) == 0 || !both[1].Spec.Initial.HasAny() {
		t.Fatalf("the exit does not play by itself: %+v", both[1].Spec)
	}
	properties := steps(`{"exit":{"opacity":0,"duration":0.2,"delay":0.1}}`)
	if len(properties) != 1 || !near(properties[0].Seconds, .3) || !properties[0].Spec.Animate.HasOpacity() {
		t.Fatalf("properties: %+v", properties)
	}
	if none := steps(`{"hover":{"scale":2}}`); len(none) != 0 {
		t.Fatalf("hover alone gave %+v", none)
	}
}

// What Constructor offers first has to be what the catalogue says each one is.
func TestCommonPresetsAreWhatTheySayTheyAre(t *testing.T) {
	catalog := MotionCatalog()
	for _, c := range []struct{ common, all string }{{"commonEntrances", "entrances"}, {"commonExits", "exits"}} {
		common, all := catalog[c.common].([]string), catalog[c.all].([]string)
		if len(common) == 0 || len(common) >= len(all) {
			t.Fatalf("%s has %d of %d", c.common, len(common), len(all))
		}
		for _, name := range common {
			if !slices.Contains(all, name) {
				t.Errorf("%s has %q, which is not in %s", c.common, name, c.all)
			}
		}
	}
}

// A phase's time comes first, then the node's transition, then the preset's own.
func TestPhaseTimingComesFirst(t *testing.T) {
	spec := func(source string) *fluidui.MotionSpec {
		t.Helper()
		motion, err := motionNode(t, source).Motion()
		if err != nil {
			t.Fatal(err)
		}
		return motion.Spec()
	}
	own, _ := fluidui.AnimationPreset("fadeInUp")
	if got := spec(`{"enter":{"preset":"fadeInUp"}}`); got.Transition.Duration != own.Transition.Duration {
		t.Fatalf("own duration became %v", got.Transition.Duration)
	}
	if got := spec(`{"enter":{"preset":"fadeInUp"},"transition":{"duration":2}}`); got.Transition.Duration != 2 {
		t.Fatalf("transition gave %v", got.Transition.Duration)
	}
	got := spec(`{"enter":{"preset":"fadeInUp","duration":0.3,"delay":0.1},"exit":{"preset":"fadeOutDown","duration":0.2,"delay":0.05},"transition":{"duration":2,"delay":1,"repeat":3}}`)
	if got.Transition.Duration != .3 || got.Transition.Delay != .1 || got.Transition.Repeat != 3 {
		t.Fatalf("enter timing %+v", got.Transition)
	}
	if got.ExitTransition.Duration != .2 || got.ExitTransition.Delay != .05 || got.ExitTransition.Repeat != 0 || len(got.ExitKeyframes) == 0 {
		t.Fatalf("exit timing %+v", got.ExitTransition)
	}
	got = spec(`{"exit":{"preset":"fadeOutDown"},"transition":{"duration":2,"delay":1,"repeat":3}}`)
	if got.ExitTransition.Duration != 2 || got.ExitTransition.Delay != 0 || got.ExitTransition.Repeat != 0 {
		t.Fatalf("an exit took the wait or repeat of its node: %+v", got.ExitTransition)
	}
	got = spec(`{"enter":{"opacity":0,"duration":0.2,"delay":0.1},"exit":{"opacity":0,"duration":0.1,"delay":0.05}}`)
	if !got.Initial.HasOpacity() || got.Transition.Duration != .2 || got.Delay != .1 || got.ExitTransition.Duration != .1 || got.ExitTransition.Delay != .05 {
		t.Fatalf("properties: %+v", got)
	}
	got = spec(`{"enter":{"opacity":0,"delay":0.1},"transition":{"delay":1}}`)
	if got.Delay+got.Transition.Delay != .1 {
		t.Fatalf("a phase's delay added to the transition's: %v and %v", got.Delay, got.Transition.Delay)
	}
	got = spec(`{"enter":{"opacity":0},"transition":{"delay":1}}`)
	if got.Delay+got.Transition.Delay != 1 {
		t.Fatalf("the transition's delay went: %v and %v", got.Delay, got.Transition.Delay)
	}
	if got = spec(`{"exit":{"opacity":0}}`); !got.ExitTransition.IsZero() {
		t.Fatalf("a phase that says nothing of time took some: %+v", got.ExitTransition)
	}
}

func TestStatesAreTheNodeWithOtherStyles(t *testing.T) {
	window := motionWindow(`{"states":{"small":{},"large":{"style":{"width":"300px","border-radius":"24px"},"parts":{"inner":{"style":{"opacity":"0.5"}}}}},"state":"small","transition":{"duration":0.5}}`)
	card := window.Root.Children[0]
	states, ok, err := NodeMorphStates(card, RenderOptions{})
	if err != nil || !ok {
		t.Fatalf("%v, %v", ok, err)
	}
	if states.Initial != "small" || states.States["small"] != nil || states.States["large"] == nil || states.Timing.Duration != .5 {
		t.Fatalf("states = %+v", states)
	}
	view := fluidui.NewUI()
	view.Viewport = fluidui.Rect{W: 640, H: 480}
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{UI: view})
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.RegisterMorphStates(WidgetID("card"), states); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if err := view.MorphToState(WidgetID("card"), "large"); err != nil {
		t.Fatal(err)
	}
	view.AnimationTime = 10
	view.StepEffects()
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup(WidgetID("card"))
	if w.Surface == nil || w.Surface.Radius != 24 || w.Flex.Width != fluidui.Px(300) {
		t.Fatalf("surface %+v, width %+v", w.Surface, w.Flex.Width)
	}
	inner, _ := view.Lookup(WidgetID("inner"))
	if inner.Opacity == nil || *inner.Opacity != .5 {
		t.Fatalf("inner opacity %v", inner.Opacity)
	}
}

func TestEjectCarriesMotion(t *testing.T) {
	window := motionWindow(`{"enter":{"opacity":0,"y":24},"exitPreset":"fadeOut","hover":{"scale":1.04},"transition":{"spring":"gentle"}}`)
	source, _, err := Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`.WithMotion((&fluidui.MotionSpec{Initial: animations.NewProps().WithOpacity(0).WithY(24), Animate: animations.NewProps(), WhileHover: animations.NewProps().WithScale(1.04), Transition: animations.SpringTransition(animations.SpringGentle())}).ExitPreset("fadeOut", fluidui.AnimationPresetOptions{}))`,
		`"github.com/wailsapp/wails/v3/pkg/fluidui/animations"`,
	} {
		if !strings.Contains(string(source), want) {
			t.Fatalf("no %s in\n%s", want, source)
		}
	}
	window = motionWindow(`{"preset":"bounce","transition":{"duration":2}}`)
	source, _, err = Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `.WithAnimationPreset("bounce", fluidui.AnimationPresetOptions{Duration: 2, Delay: 0, Repeat: 0})`) {
		t.Fatalf("preset lost:\n%s", source)
	}
	window = motionWindow(`{"enter":{"preset":"fadeInUp","duration":0.3,"delay":0.1}}`)
	source, _, err = Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `.WithAnimationPreset("fadeInUp", fluidui.AnimationPresetOptions{Duration: 0.3, Delay: 0.1, Repeat: 0})`) {
		t.Fatalf("phase timing lost:\n%s", source)
	}
	window = motionWindow(`{"enter":{"opacity":0,"duration":0.4,"delay":0.1},"exit":{"preset":"fadeOutDown","duration":0.2}}`)
	source, _, err = Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `Transition: animations.TweenTransition(0.4, animations.EaseOut), Delay: 0.1}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: 0.2, Delay: 0, Repeat: 0})`) {
		t.Fatalf("phases lost:\n%s", source)
	}
	window = motionWindow(`{"exit":{"opacity":0,"delay":0.1},"transition":{"spring":"gentle"}}`)
	source, _, err = Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `ExitTransition: animations.Transition{Type: animations.SpringType, Spring: animations.SpringGentle(), Delay: 0.1}`) {
		t.Fatalf("a spring's exit lost:\n%s", source)
	}
	window = motionWindow(`{"states":{"a":{}},"state":"a"}`)
	_, notes, err := Eject(window, "home.view.json", "main", "Home", EjectTypes{})
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || !strings.Contains(notes[0].Message, "morph states") {
		t.Fatalf("notes = %+v", notes)
	}
}
