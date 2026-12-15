package animations

import (
	"math"
	"os"
	"regexp"
	"testing"
)

func sourceNames(t *testing.T) []string {
	t.Helper()
	css, err := os.ReadFile("testdata/animate-4.1.1.css")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^@keyframes\s+([A-Za-z0-9_-]+)\s*\{`)
	var names []string
	for _, match := range re.FindAllStringSubmatch(string(css), -1) {
		names = append(names, match[1])
	}
	return names
}

func TestEveryAnimationPresetKeyframeIsPorted(t *testing.T) {
	want := sourceNames(t)
	if len(want) != 97 {
		t.Fatalf("source has %d keyframes, expected 97", len(want))
	}
	got := make(map[string]bool)
	for _, name := range PresetNames() {
		got[name] = true
	}
	for _, name := range want {
		if !got[name] {
			t.Fatalf("missing Animate.css preset %q", name)
		}
	}
	if PresetCount() != len(want) {
		t.Fatalf("Count = %d, want %d", PresetCount(), len(want))
	}
}

func TestPresetLookupAndCategories(t *testing.T) {
	for _, name := range []string{"bounce", ".animate__bounce", "animate__bounce"} {
		preset, ok := LookupPreset(name)
		if !ok || preset.Name != "bounce" || preset.Class() != "animate__bounce" {
			t.Fatalf("LookupPreset(%q) = %+v ok=%v", name, preset, ok)
		}
	}
	if _, ok := LookupPreset("doesNotExist"); ok {
		t.Fatal("unknown preset was found")
	}
	categories := PresetCategories()
	if len(categories) < 10 {
		t.Fatalf("categories = %v", categories)
	}
	if len(PresetsByCategory("attention")) != 12 {
		t.Fatalf("attention presets = %d", len(PresetsByCategory("attention")))
	}
}

func TestPresetTimingAndKnownFrames(t *testing.T) {
	heart, _ := LookupPreset("heartBeat")
	if heart.Duration != 1.3 || heart.Easing == nil {
		t.Fatalf("heartBeat = %+v", heart)
	}
	bounce, _ := LookupPreset("bounce")
	if bounce.Duration != 1 || len(bounce.Keyframes) < 8 {
		t.Fatalf("bounce = %+v", bounce)
	}
	foundLift := false
	for _, frame := range bounce.Keyframes {
		p := frame.Props.Resolved()
		if math.Abs(frame.At-.4) < 1e-9 && math.Abs(p.Y+30) < 1e-9 && math.Abs(p.ScaleY-1.1) < 1e-9 && p.OriginY == 1 {
			foundLift = true
		}
	}
	if !foundLift {
		t.Fatal("bounce's 40% lift/origin was not preserved")
	}
	slide, _ := LookupPreset("slideInLeft")
	first := slide.Keyframes[0].Props.Resolved()
	if first.XPercent != -100 {
		t.Fatalf("slideInLeft first X%% = %v", first.XPercent)
	}
	swing, _ := LookupPreset("swing")
	if swing.Keyframes[0].Props.Resolved().OriginY != 0 || swing.Keyframes[0].Props.Resolved().OriginX != .5 {
		t.Fatalf("swing origin = %+v", swing.Keyframes[0].Props.Resolved())
	}
	flash, _ := LookupPreset("flash")
	for _, frame := range flash.Keyframes {
		if math.Abs(frame.At-.25) < 1e-9 && frame.Props.Resolved().Opacity != 0 {
			t.Fatalf("flash 25%% opacity = %v", frame.Props.Resolved().Opacity)
		}
	}
}

func TestEveryPresetSamplesFinitely(t *testing.T) {
	for _, preset := range Presets() {
		if len(preset.Keyframes) == 0 || preset.Keyframes[0].At != 0 || preset.Keyframes[len(preset.Keyframes)-1].At != 1 {
			t.Fatalf("%s has unnormalized endpoints: %+v", preset.Name, preset.Keyframes)
		}
		animation := preset.Animation()
		duration := animation.Duration()
		if duration <= 0 {
			t.Fatalf("%s has duration %v", preset.Name, duration)
		}
		runner := NewRunner(0, NewProps(), animation)
		for _, at := range []float64{0, duration * .25, duration * .5, duration * .75, duration} {
			value, _ := runner.Step(at)
			resolved := value.Resolved()
			for label, v := range map[string]float64{
				"x": resolved.X, "y": resolved.Y,
				"x%": resolved.XPercent, "y%": resolved.YPercent,
				"scaleX": resolved.ScaleX, "scaleY": resolved.ScaleY,
				"rotate": resolved.Rotate, "opacity": resolved.Opacity,
				"originX": resolved.OriginX, "originY": resolved.OriginY,
			} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("%s at %v %s = %v", preset.Name, at, label, v)
				}
			}
		}
	}
}

func TestPresetOverrides(t *testing.T) {
	bounce, _ := LookupPreset("bounce")
	animation := bounce.AnimationWith(PresetOptions{Duration: .25, Delay: .1, Repeat: 2, Easing: Linear})
	if animation.Transition.Duration != .25 || animation.Transition.Delay != .1 || animation.Transition.Repeat != 2 || animation.Transition.Easing == nil {
		t.Fatalf("override transition = %+v", animation.Transition)
	}
}

// Every animation is one or the other or neither, and never both: a new one has to be
// seen to fall on the right side.
func TestPresetsSayWhichWayTheyGo(t *testing.T) {
	entrances, exits, others := 0, 0, 0
	for _, name := range PresetNames() {
		p, _ := LookupPreset(name)
		switch {
		case p.Entrance() && p.Exit():
			t.Fatalf("%s goes both ways", name)
		case p.Entrance():
			entrances++
		case p.Exit():
			exits++
		default:
			others++
		}
	}
	if entrances != 42 || exits != 42 || others != 13 {
		t.Fatalf("%d entrances, %d exits, %d others", entrances, exits, others)
	}
	for name, exit := range map[string]bool{"hinge": true, "rollOut": true, "flipOutX": true, "slideOutUp": true, "backOutUp": true} {
		if p, _ := LookupPreset(name); p.Exit() != exit || p.Entrance() {
			t.Fatalf("%s is the wrong way round", name)
		}
	}
	for _, name := range []string{"jackInTheBox", "rollIn", "flipInY", "lightSpeedInLeft", "slideInUp"} {
		if p, _ := LookupPreset(name); !p.Entrance() || p.Exit() {
			t.Fatalf("%s is the wrong way round", name)
		}
	}
	for _, name := range []string{"bounce", "flip", "heartBeat"} {
		if p, _ := LookupPreset(name); p.Entrance() || p.Exit() {
			t.Fatalf("%s neither enters nor leaves", name)
		}
	}
}
