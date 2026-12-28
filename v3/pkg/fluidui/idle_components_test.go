package fluidui

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestComponentTimersRemainConservativeWithoutPredicate(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "component", Kind: FlexKind, component: &componentHooks{step: func(*UI, *Widget) bool { return false }}}
	addWidget(t, app, w)
	if !app.HasPendingTimers() {
		t.Fatal("unknown component update must keep polling")
	}
	w.component.stepPending = func(*UI, *Widget) bool { return false }
	if app.HasPendingTimers() {
		t.Fatal("settled component kept polling")
	}
	w.component.stepPending = func(*UI, *Widget) bool { return true }
	if !app.HasPendingTimers() {
		t.Fatal("pending component was not scheduled")
	}
}

func TestMarkdownTimersObserveImageCompletion(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(fmt.Sprint(failed), func(t *testing.T) {
			app := NewUI()
			release := make(chan struct{})
			released := false
			defer func() {
				if !released {
					close(release)
				}
			}()
			view, err := app.AddMarkdownView(MarkdownViewOptions{ID: "document", Text: "![image](test.png)", Images: MarkdownImageOptions{Load: func(string) (*Bitmap, error) {
				<-release
				if failed {
					return nil, fmt.Errorf("decode failed")
				}
				return &Bitmap{}, nil
			}}})
			if err != nil {
				t.Fatal(err)
			}
			app.Viewport = Rect{W: 400, H: 300}
			view.root.Bounds = Rect{Y: 500, W: 400, H: 300}
			view.images.request("test.png")
			if !app.HasPendingTimers() {
				t.Fatal("pending image load allowed host to sleep")
			}
			close(release)
			released = true
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if err := view.WaitForImages(ctx); err != nil {
				t.Fatal(err)
			}
			if !app.HasPendingTimers() {
				t.Fatal("unconsumed completion allowed host to sleep")
			}
			if !app.Update(0) {
				t.Fatal("image completion was lost")
			}
			if app.HasPendingTimers() {
				t.Fatal("completed image kept host polling")
			}
		})
	}
}

func TestRichDocumentTimersTrackLayoutWork(t *testing.T) {
	app, editor := richTextTestEditor(t, RichTextDocument{})
	app.ReducedMotion = true
	app.StepEffects()
	if app.HasPendingTimers() {
		t.Fatal("laid-out document kept polling")
	}
	if err := editor.SetDocument(RichTextDocument{Blocks: []RichTextBlock{{Spans: []RichTextSpan{{Text: "Edited document"}}}}}); err != nil {
		t.Fatal(err)
	}
	if !app.HasPendingTimers() {
		t.Fatal("dirty document lost layout update")
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	if app.HasPendingTimers() {
		t.Fatal("document did not settle after layout")
	}
	app.SetTextScale(1.5)
	if !app.HasPendingTimers() {
		t.Fatal("text scale change lost layout update")
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	if app.HasPendingTimers() {
		t.Fatal("scaled document kept polling")
	}
	editor.root.Bounds.H += 20
	if !app.HasPendingTimers() {
		t.Fatal("viewport change lost layout update")
	}
}

func TestTerminalTimersFollowVisibleBlink(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 300}
	term, err := app.AddTerminal(TerminalOptions{ID: "terminal", OnInput: func(string) {}})
	if err != nil {
		t.Fatal(err)
	}
	term.root.Bounds = Rect{W: 300, H: 120}
	term.showCur = false
	term.cursorStyle = 1
	if app.HasPendingTimers() {
		t.Fatal("non-blinking terminal kept polling")
	}
	for _, mode := range []string{"cursor", "slow", "rapid"} {
		t.Run(mode, func(t *testing.T) {
			term.showCur = mode == "cursor"
			term.blinkSlow = mode == "slow"
			term.blinkRapid = mode == "rapid"
			term.root.Bounds.Y = 0
			if !app.HasPendingTimers() {
				t.Fatal("visible blink was not scheduled")
			}
			term.root.Bounds.Y = 500
			if app.HasPendingTimers() {
				t.Fatal("offscreen blink kept polling")
			}
			term.root.Bounds.Y = 0
			if !app.HasPendingTimers() {
				t.Fatal("revealed blink did not resume")
			}
		})
	}
}

func TestMotionTimersSettleAndRetarget(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "motion", Kind: CardKind, Bounds: Rect{W: 100, H: 40}, Motion: &MotionSpec{
		Initial: animations.NewProps().WithOpacity(0), Animate: animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.2, animations.Linear), Delay: .5,
	}}
	addWidget(t, app, w)
	if !app.HasPendingTimers() {
		t.Fatal("uninitialised motion lost first update")
	}
	for _, now := range []float64{0, .3, .6} {
		app.AnimationTime = now
		app.StepEffects()
		if !app.HasPendingTimers() {
			t.Fatalf("motion slept at %g", now)
		}
	}
	app.AnimationTime = 1
	app.StepEffects()
	if app.HasPendingTimers() {
		t.Fatal("completed motion kept polling")
	}
	w.Motion.Animate = animations.NewProps().WithOpacity(.5)
	if !app.HasPendingTimers() {
		t.Fatal("changed target lost update")
	}
	app.StepEffects()
	app.AnimationTime = 2
	app.StepEffects()
	if app.HasPendingTimers() {
		t.Fatal("retargeted motion kept polling")
	}
	w.Motion.Text = &TextMotion{From: animations.NewProps().WithOpacity(0), To: animations.NewProps().WithOpacity(1), Transition: animations.TweenTransition(.2, animations.Linear), Stagger: .1, Delay: .3}
	w.Text = "abc"
	if !app.HasPendingTimers() {
		t.Fatal("new text motion lost update")
	}
	app.StepEffects()
	app.AnimationTime = 2.4
	app.StepEffects()
	if !app.HasPendingTimers() {
		t.Fatal("staggered text motion slept early")
	}
	app.AnimationTime = 3
	app.StepEffects()
	if app.HasPendingTimers() {
		t.Fatal("completed text motion kept polling")
	}
	w.Text = "abcd"
	if !app.HasPendingTimers() {
		t.Fatal("changed text lost animation")
	}
}

func TestRepeatingMotionTimersStayActive(t *testing.T) {
	for _, text := range []bool{false, true} {
		t.Run(fmt.Sprint(text), func(t *testing.T) {
			app := NewUI()
			repeat := animations.TweenTransition(.1, animations.Linear)
			repeat.Repeat = -1
			repeat.RepeatDelay = .3
			spec := &MotionSpec{Initial: animations.NewProps().WithOpacity(0), Animate: animations.NewProps().WithOpacity(1), Transition: repeat}
			if text {
				spec.Transition = animations.SnapTransition()
				spec.Text = &TextMotion{From: spec.Initial, To: spec.Animate, Transition: repeat}
			}
			addWidget(t, app, &Widget{ID: "motion", Kind: CardKind, Text: "abc", Motion: spec})
			for _, now := range []float64{0, .2, 10} {
				app.AnimationTime = now
				app.StepEffects()
				if !app.HasPendingTimers() {
					t.Fatalf("repeat slept at %g", now)
				}
			}
			app.ReducedMotion = true
			app.StepEffects()
			if app.HasPendingTimers() {
				t.Fatal("reduced motion kept polling")
			}
			if text {
				app.ReducedMotion = false
				app.StepEffects()
				if !app.HasPendingTimers() {
					t.Fatal("repeating text motion did not resume after reduced motion")
				}
			}
		})
	}
}
