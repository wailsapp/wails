package fluidui

import "testing"

func TestPendingNativeTimers(t *testing.T) {
	ui := NewUI()
	if ui.HasPendingTimers() {
		t.Fatal("empty UI has timers")
	}
	ui.tooltip.pending = "anchor"
	if !ui.HasPendingTimers() {
		t.Fatal("lost delayed tooltip")
	}
	ui.tooltip.pending = ""
	w := &Widget{ID: "custom", Kind: ButtonKind, OnStep: func(*UI, *Widget) bool { return false }}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	if !ui.HasPendingTimers() {
		t.Fatal("custom update hook must keep polling")
	}
	w.OnStep = nil
	if ui.HasPendingTimers() {
		t.Fatal("settled button has timers")
	}
}

func TestCarouselTimersRunOnlyDuringMotion(t *testing.T) {
	ui := carouselFixture(t, nil)
	if ui.HasPendingTimers() {
		t.Fatal("a stationary carousel has no autoplay timer")
	}
	if err := ui.CarouselNext("carousel"); err != nil {
		t.Fatal(err)
	}
	if !ui.HasPendingTimers() {
		t.Fatal("carousel motion was not scheduled")
	}
	for frame := 1; frame <= 300; frame++ {
		stepCarouselSeconds(ui, float64(frame)/60)
	}
	if ui.HasPendingTimers() {
		t.Fatal("a settled carousel kept polling")
	}
	_ = ui.CarouselPrevious("carousel")
	ui.ReducedMotion = true
	ui.StepEffects()
	if ui.HasPendingTimers() || ui.byID["first"].Bounds.X != 0 {
		t.Fatal("reduced-motion carousel did not snap and stop polling")
	}
}

func TestClockTimersFollowVisibleMotionPolicy(t *testing.T) {
	for _, kind := range []Kind{SpinnerKind, ButtonKind, InputOTPKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			ui.Viewport = Rect{W: 240, H: 100}
			w := &Widget{ID: "clock", Kind: kind, Bounds: Rect{W: 200, H: 36}}
			if kind == ButtonKind {
				w.Loading = &LoadingOptions{Active: true}
			}
			if kind == InputOTPKind {
				w.InputOTP = &InputOTPOptions{}
			}
			addWidget(t, ui, w)
			if kind == InputOTPKind {
				ui.setFocus(w, true)
			}
			ui.StepEffects()
			if !ui.HasPendingTimers() {
				t.Fatal("visible clock animation was not scheduled")
			}
			ui.ReducedMotion = true
			ui.StepEffects()
			if ui.HasPendingTimers() {
				t.Fatal("frozen reduced-motion decoration kept polling")
			}
			ui.ReducedMotion = false
			w.Bounds.Y = 200
			ui.StepEffects()
			if ui.HasPendingTimers() {
				t.Fatal("offscreen clock decoration kept polling")
			}
			w.Bounds.Y = 0
			zero := 0.
			w.Opacity = &zero
			if ui.HasPendingTimers() {
				t.Fatal("transparent clock decoration kept polling")
			}
			w.Opacity = nil
			if kind == InputOTPKind {
				_ = ui.SetInputOTPValue(w.ID, "123456")
				if ui.HasPendingTimers() {
					t.Fatal("filled OTP kept polling an invisible caret")
				}
			}
		})
	}
}

func TestForeignSurfaceUpdatesRemainScheduled(t *testing.T) {
	app := NewUI()
	surface := idNewEmbeddedSurface("foreign", EmbeddedSurfaceProps{Update: func() bool { return false }})
	if err := app.AddTree(surface); err != nil {
		t.Fatal(err)
	}
	if !app.HasPendingSurfaceUpdates() {
		t.Fatal("unknown foreign update callback allowed host to sleep")
	}
	surface.Widget.Hidden = true
	if app.HasPendingSurfaceUpdates() {
		t.Fatal("hidden foreign renderer kept host active")
	}
	passive := NewUI()
	if err := passive.AddTree(idNewEmbeddedSurface("passive", EmbeddedSurfaceProps{})); err != nil {
		t.Fatal(err)
	}
	if passive.HasPendingSurfaceUpdates() {
		t.Fatal("passive native browser bounds kept host polling")
	}
}
