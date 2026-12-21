package fluidui

import (
	"testing"
	"time"
)

func TestToastQueueAgesOnlyAfterPromotion(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster", MaxVisible: 1})
	if err != nil {
		t.Fatal(err)
	}
	var dismissed []string
	for _, id := range []string{"first", "second", "third"} {
		_, err := toaster.Add(ToastOptions{ID: id, Title: id, Duration: time.Second, OnDismiss: func() { dismissed = append(dismissed, id) }})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	ui.Update(2 * time.Second)
	state := toaster.State()
	if len(state) != 2 || state[0].ID != "second" || !state[0].Visible || state[0].Remaining != time.Second || state[1].Visible {
		t.Fatalf("queued timers aged during promotion: %+v", state)
	}
	ui.Update(2500 * time.Millisecond)
	if toaster.State()[0].Remaining != 500*time.Millisecond {
		t.Fatal("promoted timer did not age normally")
	}
	ui.Update(3 * time.Second)
	if len(toaster.State()) != 1 || toaster.State()[0].Remaining != time.Second {
		t.Fatal("second promotion consumed queued lifetime")
	}
	if len(dismissed) != 2 || dismissed[0] != "first" || dismissed[1] != "second" {
		t.Fatalf("dismiss callbacks=%v", dismissed)
	}
}

func TestToastHoverFocusUpdateActionAndExternalRemoval(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddTree(idButton("outside", "Outside").WithBounds(Rect{20, 20, 100, 36})); err != nil {
		t.Fatal(err)
	}
	oldAction, newAction, dismissed := 0, 0, 0
	id, err := toaster.Add(ToastOptions{Title: "Saved", Duration: time.Second, ActionLabel: "Undo", OnAction: func() { oldAction++ }, OnDismiss: func() { dismissed++ }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds(id)
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	ui.Update(2 * time.Second)
	if toaster.State()[0].Remaining != time.Second {
		t.Fatal("hover did not pause timeout")
	}
	ui.PointerMove(1, 1)
	if err := ui.Focus(id + "::action"); err != nil {
		t.Fatal(err)
	}
	ui.Update(4 * time.Second)
	if toaster.State()[0].Remaining != time.Second {
		t.Fatal("keyboard focus did not pause timeout")
	}
	if err := toaster.Update(id, ToastOptions{Description: "Updated", Duration: 3 * time.Second, ActionLabel: "Retry", OnAction: func() { newAction++ }, OnDismiss: func() { dismissed++ }}); err != nil {
		t.Fatal(err)
	}
	if !ui.byID[id+"::title"].Hidden || ui.byID[id+"::description"].Text != "Updated" || ui.byID[id+"::action"].Text != "Retry" {
		t.Fatal("update did not update retained widgets")
	}
	ui.KeyDown(KeyEnter, false)
	if oldAction != 0 || newAction != 1 || dismissed != 1 || len(toaster.State()) != 0 {
		t.Fatalf("action lifecycle old=%d new=%d dismissed=%d", oldAction, newAction, dismissed)
	}
	id, err = toaster.Add(ToastOptions{ID: "external", Title: "External removal", OnDismiss: func() {
		dismissed++
		_, addErr := toaster.Add(ToastOptions{Title: "Callback notification", Persistent: true})
		if addErr != nil {
			t.Error(addErr)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove(id); err != nil {
		t.Fatal(err)
	}
	if dismissed != 2 || len(toaster.State()) != 1 || toaster.State()[0].Title != "Callback notification" {
		t.Fatal("external removal failed to reconcile toast state or callback")
	}
	if err := ui.Remove(toaster.Root().ID); err != nil {
		t.Fatal(err)
	}
	if len(toaster.State()) != 0 {
		t.Fatal("removing toaster retained queued entries")
	}
	if _, err := toaster.Add(ToastOptions{Title: "Stale controller"}); err == nil {
		t.Fatal("removed toaster accepted new entries")
	}
}

func TestToastUpdatingFocusedActionAndTimerFromCallback(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster", MaxVisible: 2})
	if err != nil {
		t.Fatal(err)
	}
	_, err = toaster.Add(ToastOptions{ID: "first", Title: "First", Duration: time.Second, OnDismiss: func() {
		if err := toaster.Update("second", ToastOptions{Title: "Updated from callback", Duration: time.Second}); err != nil {
			t.Error(err)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = toaster.Add(ToastOptions{ID: "second", Title: "Second", Duration: time.Second, ActionLabel: "Act", OnAction: func() {}})
	if err != nil {
		t.Fatal(err)
	}
	ui.Update(2 * time.Second)
	state := toaster.State()
	if len(state) != 1 || state[0].ID != "second" || state[0].Remaining != time.Second {
		t.Fatalf("callback timer reset was overwritten by stale elapsed time: %+v", state)
	}
	if err := toaster.Update("second", ToastOptions{Title: "Action", ActionLabel: "Act", OnAction: func() {}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("second::action"); err != nil {
		t.Fatal(err)
	}
	if err := toaster.Update("second", ToastOptions{Title: "Action removed"}); err != nil {
		t.Fatal(err)
	}
	if ui.Focused() != "second::close" {
		t.Fatal("update left focus on a hidden action")
	}
}

func TestToastNarrowViewportAndValidation(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	for _, options := range []ToastOptions{{}, {Title: "Bad duration", Duration: -1}, {Title: "Bad action", ActionLabel: "Missing callback"}} {
		if _, err := toaster.Add(options); err == nil {
			t.Fatal("invalid toast accepted")
		}
	}
	id, err := toaster.Add(ToastOptions{Title: "Narrow", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{20, 30, 110, 400}); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds(id)
	if b.X < 20 || b.X+b.W > 130 {
		t.Fatalf("toast exceeds viewport: %+v", b)
	}
	ui.Update(time.Hour)
	if len(toaster.State()) != 1 {
		t.Fatal("persistent toast timed out")
	}
}

// A toaster wants frames only while a toast's time runs out. One with nothing to time
// kept every window with toasts drawing at the display's rate, forever.
func TestAToasterIsIdleWithNothingToTime(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	if ui.HasPendingTimers() {
		t.Skip("the test window has timers of its own")
	}
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if ui.HasPendingTimers() {
		t.Fatal("an empty toaster keeps the window awake")
	}
	ui.Update(100 * time.Second) // a long idle stretch, with no steps
	if _, err := toaster.Add(ToastOptions{ID: "saved", Title: "Saved", Duration: time.Second}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if !ui.HasPendingTimers() {
		t.Fatal("a toast counting down needs frames")
	}
	ui.Update(100*time.Second + 500*time.Millisecond)
	if state := toaster.State(); len(state) != 1 || state[0].Remaining != 500*time.Millisecond {
		t.Fatalf("the idle stretch before the toast came out of its time: %+v", state)
	}
	ui.Update(102 * time.Second)
	if len(toaster.State()) != 0 || ui.HasPendingTimers() {
		t.Fatalf("after its time the toast goes, and the window can sleep: %+v", toaster.State())
	}
	if _, err := toaster.Add(ToastOptions{ID: "stays", Title: "Stays", Persistent: true}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if ui.HasPendingTimers() {
		t.Fatal("a persistent toast has no time to run out")
	}
}
