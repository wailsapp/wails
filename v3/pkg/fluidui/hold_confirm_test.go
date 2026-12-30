package fluidui

import (
	"math"
	"testing"
	"time"
)

func holdCenter(t *testing.T, view *UI, id string) (float64, float64) {
	t.Helper()
	b, ok := view.Bounds(id)
	if !ok {
		t.Fatal(id)
	}
	return b.X + b.W/2, b.Y + b.H/2
}

func TestHoldToConfirmPointerProgressAndExactlyOnce(t *testing.T) {
	confirms, cancels := 0, 0
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Delete", HoldToConfirmProps{
		Duration:  500 * time.Millisecond,
		OnConfirm: func() { confirms++ },
		OnCancel:  func() { cancels++ },
	}).Into(&hold)
	view := testUI(t, holdElement)
	x, y := holdCenter(t, view, "hold")
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	if !hold.Holding() {
		t.Fatal("pointer press did not start hold")
	}
	view.Update(200 * time.Millisecond)
	if math.Abs(hold.Progress()-.4) > .01 {
		t.Fatalf("progress=%v", hold.Progress())
	}
	if !hold.Root().Accessibility.Busy {
		t.Fatal("hold is not exposed as busy")
	}
	view.Update(500 * time.Millisecond)
	if confirms != 1 || hold.Progress() != 1 || hold.Holding() {
		t.Fatalf("confirm=%d progress=%v holding=%v", confirms, hold.Progress(), hold.Holding())
	}
	view.Update(5 * time.Second)
	if confirms != 1 || cancels != 0 {
		t.Fatalf("repeat update confirmed again: confirm=%d cancel=%d", confirms, cancels)
	}
	view.PointerUp(x, y)
	if hold.Progress() != 0 || hold.Holding() {
		t.Fatal("release did not reset completed hold")
	}
	if hold.Root().Accessibility.Busy {
		t.Fatal("completed hold remains busy after release")
	}
}

func TestHoldToConfirmPointerLeaveAndReleaseCancel(t *testing.T) {
	confirms, cancels := 0, 0
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Delete", HoldToConfirmProps{
		Duration:  time.Second,
		OnConfirm: func() { confirms++ },
		OnCancel:  func() { cancels++ },
	}).Into(&hold)
	view := testUI(t, holdElement)
	x, y := holdCenter(t, view, "hold")
	b, _ := view.Bounds("hold")

	view.PointerMove(x, y)
	view.PointerDown(x, y)
	view.Update(600 * time.Millisecond)
	view.PointerMove(b.X+b.W+20, y)
	if hold.Holding() || hold.Progress() != 0 || cancels != 1 {
		t.Fatalf("leave did not cancel: holding=%v progress=%v cancel=%d", hold.Holding(), hold.Progress(), cancels)
	}
	view.Update(2 * time.Second)
	if confirms != 0 {
		t.Fatal("leaving the button still confirmed")
	}
	view.PointerUp(b.X+b.W+20, y)

	view.PointerDown(x, y)
	view.Update(2500 * time.Millisecond)
	view.PointerUp(x, y)
	if confirms != 0 || cancels != 2 || hold.Progress() != 0 {
		t.Fatalf("early release: confirm=%d cancel=%d progress=%v", confirms, cancels, hold.Progress())
	}
}

func TestHoldToConfirmKeyboardUsesSameDurationAndCancelsOnRelease(t *testing.T) {
	confirms, cancels := 0, 0
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Publish", HoldToConfirmProps{
		Duration:  500 * time.Millisecond,
		OnConfirm: func() { confirms++ },
		OnCancel:  func() { cancels++ },
	}).Into(&hold)
	view := testUI(t, holdElement, idButton("other", "Other"))
	if err := view.Focus("hold"); err != nil {
		t.Fatal(err)
	}

	if err := view.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	view.Update(300 * time.Millisecond)
	if !hold.Holding() || math.Abs(hold.Progress()-.6) > .01 {
		t.Fatalf("keyboard progress: holding=%v progress=%v", hold.Holding(), hold.Progress())
	}
	if !view.KeyUpWithModifiers(KeyEnter, Modifiers{}) {
		t.Fatal("matching key release was not consumed")
	}
	if hold.Holding() || hold.Progress() != 0 || cancels != 1 || confirms != 0 {
		t.Fatalf("early key release: holding=%v progress=%v cancel=%d confirm=%d", hold.Holding(), hold.Progress(), cancels, confirms)
	}

	if err := view.KeyDownWithModifiers(KeySpace, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	view.Update(800 * time.Millisecond)
	if confirms != 1 || hold.Progress() != 1 {
		t.Fatalf("keyboard completion: confirm=%d progress=%v", confirms, hold.Progress())
	}
	// A host that repeats the held key must not start a second hold.
	if err := view.KeyDownWithModifiers(KeySpace, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if confirms != 1 || hold.Holding() {
		t.Fatalf("repeated key-down restarted the action: confirm=%d holding=%v", confirms, hold.Holding())
	}
	view.KeyUpWithModifiers(KeySpace, Modifiers{})
	view.Update(2 * time.Second)
	if confirms != 1 || cancels != 1 {
		t.Fatalf("keyboard release after completion repeated action: confirm=%d cancel=%d", confirms, cancels)
	}

	if err := view.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if !hold.Holding() {
		t.Fatal("second hold did not start")
	}
	if err := view.Focus("other"); err != nil {
		t.Fatal(err)
	}
	if hold.Holding() || cancels != 2 {
		t.Fatalf("focus loss did not cancel: holding=%v cancel=%d", hold.Holding(), cancels)
	}
	if view.KeyUpWithModifiers(KeyEnter, Modifiers{}) {
		t.Fatal("release after focus loss was still consumed")
	}
}

func TestHoldToConfirmPaintsProgressAndCancelFeedback(t *testing.T) {
	renderer, err := newTestRenderer(400, 700, 1, NeutralDark())
	if err != nil {
		t.Skip(err)
	}
	defer renderer.Close()
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Delete", HoldToConfirmProps{Duration: 500 * time.Millisecond}).Into(&hold)
	view := testUI(t, holdElement)
	view.Draw(renderer)
	x, y := holdCenter(t, view, "hold")
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	view.Update(300 * time.Millisecond)
	view.Draw(renderer)
	view.PointerUp(x, y)
	view.Draw(renderer)
}

func TestHoldToConfirmHiddenAncestorCancels(t *testing.T) {
	confirms, cancels := 0, 0
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Delete", HoldToConfirmProps{
		Duration:  500 * time.Millisecond,
		OnConfirm: func() { confirms++ },
		OnCancel:  func() { cancels++ },
	}).Into(&hold)
	view := testUI(t, holdElement)
	x, y := holdCenter(t, view, "hold")
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	view.Update(250 * time.Millisecond)
	hold.Root().Hidden = true
	if !view.Update(300*time.Millisecond) || hold.Holding() || cancels != 1 {
		t.Fatalf("hiding did not cancel: holding=%v cancel=%d", hold.Holding(), cancels)
	}
	hold.Root().Hidden = false
	view.Update(2 * time.Second)
	if confirms != 0 {
		t.Fatal("hidden hold completed after becoming visible again")
	}
	view.PointerUp(x, y)
}

func TestHoldToConfirmDisabledReducedMotionAndAccessibility(t *testing.T) {
	confirms, cancels := 0, 0
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold", "Delete", HoldToConfirmProps{
		Duration:  500 * time.Millisecond,
		Disabled:  true,
		OnConfirm: func() { confirms++ },
		OnCancel:  func() { cancels++ },
	}).Into(&hold)
	view := testUI(t, holdElement)
	w := hold.Root()
	if w.Accessibility.Role != AccessibilityButton || w.Accessibility.Description == "" {
		t.Fatalf("accessibility=%+v", w.Accessibility)
	}
	if err := view.Focus("hold"); err == nil {
		t.Fatal("disabled hold is focusable")
	}
	x, y := holdCenter(t, view, "hold")
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	view.Update(time.Second)
	if hold.Holding() || confirms != 0 {
		t.Fatal("disabled hold started")
	}
	view.PointerUp(x, y)

	w.Disabled = false
	view.ReducedMotion = true
	view.PointerDown(x, y)
	view.Update(2 * time.Second) // 1.0s held
	if hold.Progress() != 1 || confirms != 1 {
		t.Fatalf("reduced motion changed the hold requirement: progress=%v confirm=%d", hold.Progress(), confirms)
	}
	view.PointerUp(x, y)

	view.ReducedMotion = false
	view.PointerDown(x, y)
	view.Update(2150 * time.Millisecond) // 0.15s held
	if got := hold.displayProgress(); math.Abs(got-.3) > .001 {
		t.Fatalf("continuous progress=%v", got)
	}
	view.ReducedMotion = true
	view.Update(2150 * time.Millisecond)
	if got := hold.displayProgress(); math.Abs(got-.25) > .001 {
		t.Fatalf("reduced-motion progress was not quantised: %v", got)
	}
	w.Disabled = true
	changed := view.Update(2300 * time.Millisecond)
	if !changed || cancels != 1 || hold.Holding() || hold.Progress() != 0 {
		t.Fatalf("disable did not cancel: update=%v cancel=%d holding=%v", changed, cancels, hold.Holding())
	}
}

func TestHoldToConfirmOnlySchedulesItsActiveSemanticTimers(t *testing.T) {
	var hold *HoldToConfirm
	holdElement := idNewHoldToConfirm("hold-idle", "Confirm", HoldToConfirmProps{Duration: 500 * time.Millisecond}).Into(&hold)
	view := testUI(t, holdElement)
	if view.HasPendingTimers() {
		t.Fatal("idle hold control keeps host awake")
	}
	x, y := holdCenter(t, view, "hold-idle")
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	if !view.HasPendingTimers() {
		t.Fatal("active hold lost semantic timer")
	}
	view.ReducedMotion = true
	view.Update(250 * time.Millisecond)
	if hold.Progress() != .5 {
		t.Fatal("reduced motion changed hold duration", hold.Progress())
	}
	view.PointerUp(x, y)
	if !hold.Root().OnStepPending() {
		t.Fatal("cancel feedback lost timer")
	}
	view.Update(time.Second)
	if hold.Root().OnStepPending() || view.HasPendingTimers() {
		t.Fatal("cancel feedback never releases idle scheduling")
	}
}
