package automation

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// runRequest queues one operation and runs the app's updates until it has finished.
func runRequest(t *testing.T, s *Session, app *fluidui.UI, method, args string) {
	t.Helper()
	r := enqueueTest(s, method, args)
	for range 100 {
		s.Update(app)
		select {
		case result := <-r.result:
			if result.err != nil {
				t.Fatalf("%s: %v", method, result.err)
			}
			return
		default:
		}
	}
	t.Fatalf("%s did not finish", method)
}

func anyRing(v *InputVisuals) bool {
	for _, ring := range v.rings {
		if ring.active {
			return true
		}
	}
	return false
}

// TestShowInputDrawsWhatAutomationDoes: a session starts with nothing drawn over the
// app. show_input turns the feedback on, with the pointer where automation left it,
// so that a recording shows the pointer move, press and click, and turns it off again.
func TestShowInputDrawsWhatAutomationDoes(t *testing.T) {
	s, app := testSession(t)
	if s.Visuals != nil {
		t.Fatal("feedback is drawn before anyone asked for it")
	}
	runRequest(t, s, app, "input", `{"events":[{"type":"move","x":40,"y":30}]}`)
	runRequest(t, s, app, "show_input", `{"enabled":true}`)
	if s.Visuals == nil || !s.Visuals.pointer || s.Visuals.x != 40 || s.Visuals.y != 30 {
		t.Fatalf("turned on, the pointer is %+v", s.Visuals)
	}
	runRequest(t, s, app, "input", `{"events":[{"type":"click","x":90,"y":60}]}`)
	if s.Visuals.x != 90 || s.Visuals.y != 60 || !anyRing(s.Visuals) {
		t.Fatalf("a click is not shown: %+v", s.Visuals)
	}
	runRequest(t, s, app, "show_input", `{"enabled":false}`)
	if s.Visuals != nil {
		t.Fatal("feedback stays after it was turned off")
	}
}
