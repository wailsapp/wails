package animations

import (
	"math"
	"testing"
)

func TestPositionParameters(t *testing.T) {
	tl := NewTimeline()
	var a, b, c, d float64
	vars := TweenVars{Duration: 1, Ease: Linear}
	tl.FromTo(0, func(p Props) { a = p.Resolved().X }, NewProps().WithX(0), NewProps().WithX(10), vars)
	tl.FromTo("<", func(p Props) { b = p.Resolved().Y }, NewProps().WithY(0), NewProps().WithY(20), TweenVars{Duration: .5, Ease: Linear})
	tl.FromTo(">", func(p Props) { c = p.Resolved().X }, NewProps().WithX(0), NewProps().WithX(5), TweenVars{Duration: .5, Ease: Linear})
	tl.Label("after")
	tl.FromTo("after+=0.25", func(p Props) { d = p.Resolved().X }, NewProps().WithX(0), NewProps().WithX(1), TweenVars{Duration: .25, Ease: Linear})
	if math.Abs(tl.Cursor()-1.5) > 1e-9 {
		t.Fatalf("cursor = %v", tl.Cursor())
	}
	tl.Seek(.5)
	if a != 5 {
		t.Fatalf("a = %v", a)
	}
	tl.Seek(1.5)
	if c < 4.9 {
		t.Fatalf("c = %v", c)
	}
	tl.Seek(1.5)
	if d < .99 {
		t.Fatalf("d = %v", d)
	}
	tl.Seek(.25)
	if b < 9.9 || b > 10.1 {
		t.Fatalf("b = %v", b)
	}
	if err := func() (err any) {
		defer func() { err = recover() }()
		tl.Add(struct{}{}, func(Props) {}, vars)
		return
	}(); err == nil {
		t.Fatal("unsupported position type did not panic")
	}
}

func TestTimelineCallbacks(t *testing.T) {
	tl := NewTimeline()
	starts, updates, completes := 0, 0, 0
	tl.FromTo(0, func(Props) {}, NewProps().WithX(0), NewProps().WithX(10), TweenVars{
		Duration: .2, Ease: Linear,
		Hooks: SequenceHooks{
			Start:    func() { starts++ },
			Update:   func(progress float64) { updates++ },
			Complete: func() { completes++ },
		},
	})
	tl.Seek(0)
	if starts != 1 {
		t.Fatalf("starts = %d", starts)
	}
	tl.Seek(.1)
	if updates == 0 {
		t.Fatal("update callback did not run")
	}
	tl.Seek(.2)
	if completes != 1 {
		t.Fatalf("completes = %d", completes)
	}
}

func TestStaggerDelays(t *testing.T) {
	start := (StaggerSpec{Each: .1}).Delays(3)
	if len(start) != 3 || start[0] != 0 || math.Abs(start[2]-.2) > 1e-9 {
		t.Fatalf("start delays = %v", start)
	}
	end := (StaggerSpec{Each: .1, From: StaggerEnd}).Delays(3)
	if math.Abs(end[0]-.2) > 1e-9 || end[2] != 0 {
		t.Fatalf("end delays = %v", end)
	}
	center := (StaggerSpec{Each: .1, From: StaggerCenter}).Delays(5)
	if math.Abs(center[2]) > 1e-9 {
		t.Fatalf("center middle delay = %v", center[2])
	}
	random1 := (StaggerSpec{Each: .1, From: StaggerRandom, Seed: 7}).Delays(6)
	random2 := (StaggerSpec{Each: .1, From: StaggerRandom, Seed: 7}).Delays(6)
	for i := range random1 {
		if random1[i] != random2[i] {
			t.Fatalf("random stagger not deterministic: %v vs %v", random1, random2)
		}
	}
	amount := (StaggerSpec{Amount: .3}).Delays(4)
	if math.Abs(amount[3]-.3) > 1e-9 {
		t.Fatalf("amount delays = %v", amount)
	}
}

func TestMotionPathAndDrawPath(t *testing.T) {
	path := MotionPath{Points: []Point{{0, 0}, {100, 0}, {100, 100}}, AutoRotate: true}
	if math.Abs(path.Length()-200) > 1e-9 {
		t.Fatalf("length = %v", path.Length())
	}
	p := path.PropsAt(.25).Resolved()
	if math.Abs(p.X-50) > 1e-9 || math.Abs(p.Y) > 1e-9 {
		t.Fatalf("quarter path = %+v", p)
	}
	p = path.PropsAt(.75).Resolved()
	if math.Abs(p.X-100) > 1e-9 || math.Abs(p.Y-50) > 1e-9 || math.Abs(p.Rotate-90) > 1e-9 {
		t.Fatalf("three-quarter path = %+v", p)
	}
	frames := path.Keyframes(11)
	if len(frames) != 11 || frames[0].At != 0 || frames[10].At != 1 {
		t.Fatalf("keyframes = %v", frames)
	}
	draw := DrawPath{Points: []Point{{0, 0}, {100, 0}}}
	seg := draw.Segment(.25)
	if len(seg) != 2 || math.Abs(seg[1].X-25) > 1e-9 {
		t.Fatalf("draw segment = %v", seg)
	}
}

func TestTypewriterAndTextTrack(t *testing.T) {
	if Typewriter("hello", 0) != "" || Typewriter("hello", .4) != "he" || Typewriter("hello", 1) != "hello" {
		t.Fatalf("typewriter samples: %q %q %q", Typewriter("hello", 0), Typewriter("hello", .4), Typewriter("hello", 1))
	}
	tl := NewTimeline()
	var text string
	tl.Text(0, func(value string) { text = value }, "hello", TweenVars{Duration: .4, Ease: Linear})
	tl.Seek(.2)
	if text != "he" && text != "hel" {
		t.Fatalf("text at .2 = %q", text)
	}
	tl.Seek(.4)
	if text != "hello" {
		t.Fatalf("text at end = %q", text)
	}
}

func TestScrollTrigger(t *testing.T) {
	trigger := ScrollTrigger{Start: 100, End: 200, Clamp: true}
	if trigger.Progress(50) != 0 || trigger.Progress(150) != .5 || trigger.Progress(250) != 1 {
		t.Fatalf("progress = %v %v %v", trigger.Progress(50), trigger.Progress(150), trigger.Progress(250))
	}
	tl := NewTimeline()
	var x float64
	tl.FromTo(0, func(p Props) { x = p.Resolved().X }, NewProps().WithX(0), NewProps().WithX(100), TweenVars{Duration: 1, Ease: Linear})
	trigger.Seek(tl, 150)
	if math.Abs(x-50) > 1e-9 {
		t.Fatalf("seeking trigger x = %v", x)
	}
}

func TestEasesAreUsable(t *testing.T) {
	for name, ease := range map[string]Easing{
		"quad": QuadOut, "expo": Easing(ExpoInOut), "circ": Easing(CircOut),
		"back": BackOut(BackOvershoot), "elastic": ElasticOut(ElasticAmplitude, ElasticPeriod), "bounce": Easing(BounceOut),
	} {
		if ease == nil || math.IsNaN(ease(.5)) {
			t.Fatalf("%s ease = %v", name, ease)
		}
	}
	if Split("a b", SplitWords) == nil {
		t.Fatal("SplitText returned nil")
	}
}
