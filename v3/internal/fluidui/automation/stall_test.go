package automation

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func clockedSession(t *testing.T) (*Session, *fluidui.UI, *fakeClock) {
	t.Helper()
	s, app := testSession(t)
	clock := &fakeClock{t: time.Unix(1000, 0)}
	s.now = clock.Now
	app.Add(&fluidui.Widget{ID: "check", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{X: 5, Y: 5, W: 100, H: 24}})
	app.Add(&fluidui.Widget{ID: "other", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{X: 5, Y: 60, W: 100, H: 24}})
	return s, app, clock
}

type result struct {
	reply Reply
	err   error
}

// invoke calls a tool from a goroutine of its own, as a transport does, and runs
// Update as a window does until it answers. frames false is a window that draws nothing.
func invoke(t *testing.T, s *Session, app *fluidui.UI, frames bool, method, args string) result {
	t.Helper()
	done := make(chan result, 1)
	go func() {
		reply, err := s.Invoke(context.Background(), method, json.RawMessage(args))
		done <- result{reply, err}
	}()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case r := <-done:
			return r
		case <-timeout:
			t.Fatalf("%s did not answer", method)
		case <-time.After(2 * time.Millisecond):
			if frames {
				s.Update(app)
			}
		}
	}
}

func TestStalledWindowAnswersReadsFromTheLastFrameAndFailsTheRest(t *testing.T) {
	s, app, clock := clockedSession(t)
	s.Update(app)
	clock.Advance(3200 * time.Millisecond)

	start := time.Now()
	r := invoke(t, s, app, false, "inspect", `{}`)
	if r.err != nil {
		t.Fatal(r.err)
	}
	data := r.reply.Data.(map[string]any)
	if data["stale"] != true || data["last_frame_age_ms"] != 3200.0 || len(data["widgets"].([]any)) != 2 {
		t.Fatalf("stale inspect = %v", data)
	}
	for _, method := range []string{"input", "screenshot", "set_property", "add_components"} {
		r := invoke(t, s, app, false, method, `{"events":[{"type":"click","x":1,"y":1}],"name":"x","value":1,"widgets":[]}`)
		if r.err == nil || !strings.Contains(r.err.Error(), "isn't drawing") || !strings.Contains(r.err.Error(), "3.2s") {
			t.Fatalf("%s: %v", method, r.err)
		}
	}
	if r := invoke(t, s, app, false, frameTimingTool, `{"reset":true}`); r.err == nil {
		t.Fatal("frame_timing reset answered while stalled")
	}
	r = invoke(t, s, app, false, frameTimingTool, `{}`)
	if r.err != nil || r.reply.Data.(map[string]any)["stale"] != true {
		t.Fatalf("frame_timing: %+v", r)
	}
	if time.Since(start) > time.Second {
		t.Fatal("a stalled window made the client wait")
	}
}

func TestIdleWindowThatKeepsUpdatingIsNotStalled(t *testing.T) {
	s, app, clock := clockedSession(t)
	s.Update(app)
	clock.Advance(1900 * time.Millisecond)
	r := invoke(t, s, app, true, "input", `{"events":[{"type":"click","x":10,"y":10}]}`)
	if r.err != nil || r.reply.Data.(map[string]any)["ok"] != true {
		t.Fatalf("input in a drawing window: %+v", r)
	}
	// Frames resume after a stall: the window is live again at once.
	clock.Advance(10 * time.Second)
	s.Update(app)
	if r := invoke(t, s, app, true, "inspect", `{}`); r.err != nil || r.reply.Data.(map[string]any)["stale"] != nil {
		t.Fatalf("inspect after frames resumed: %+v", r)
	}
}

func TestWindowStallingMidRequestFailsFast(t *testing.T) {
	s, app, clock := clockedSession(t)
	s.Update(app)
	done := make(chan result, 1)
	go func() {
		reply, err := s.Invoke(context.Background(), "input", json.RawMessage(`{"events":[{"type":"click","x":1,"y":1}]}`))
		done <- result{reply, err}
	}()
	for len(s.queue) == 0 {
		time.Sleep(time.Millisecond)
	}
	clock.Advance(5 * time.Second) // The window went away with the request queued.
	select {
	case r := <-done:
		if r.err == nil || !strings.Contains(r.err.Error(), "isn't drawing") {
			t.Fatalf("got %+v", r)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("request waited on a window that is not drawing")
	}
	// Frames come back: the abandoned request is dropped, and the next input runs.
	s.Update(app)
	if app.Inspect()[0].Checked || len(s.queue) != 0 {
		t.Fatal("abandoned request ran or stayed queued")
	}
	if r := invoke(t, s, app, true, "input", `{"events":[{"type":"click","x":10,"y":10}]}`); r.err != nil {
		t.Fatal(r.err)
	}
}

func TestAbandonedInputBatchDoesNotBlockTheNext(t *testing.T) {
	s, app, _ := clockedSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	r := enqueueTest(s, "input", `{"events":[{"type":"move","x":1,"y":1},{"type":"move","x":90,"y":90,"duration_ms":1000},{"type":"click","x":10,"y":10}]}`)
	r.ctx = ctx
	s.Update(app)
	if s.input == nil {
		t.Fatal("timed batch finished at once")
	}
	cancel() // What Invoke does when it gives up on a stalled window.
	s.Update(app)
	next := enqueueTest(s, "input", `{"events":[{"type":"click","x":10,"y":10}]}`)
	s.Update(app)
	awaitReply(t, next)
	if !app.Inspect()[0].Checked {
		t.Fatal("next batch did not run")
	}
}

func TestInputInspectModes(t *testing.T) {
	s, app, _ := clockedSession(t)
	call := func(args string) map[string]any {
		t.Helper()
		r := enqueueTest(s, "input", args)
		s.Update(app)
		return awaitReply(t, r).Data.(map[string]any)
	}
	ids := func(reply map[string]any) []string {
		var ids []string
		for _, w := range reply["widgets"].([]fluidui.WidgetInfo) {
			ids = append(ids, w.ID)
		}
		return ids
	}

	small := call(`{"events":[{"type":"click","x":10,"y":10}]}`)
	if small["ok"] != true || small["settled"] != true || small["focused"] != "check" || small["widgets"] != nil || small["supported_kinds"] != nil || small["viewport"] == nil {
		t.Fatalf("default reply = %v", small)
	}
	if call(`{"events":[{"type":"move","x":1,"y":1}],"inspect":"none"}`)["widgets"] != nil {
		t.Fatal("none replied with widgets")
	}
	full := call(`{"events":[{"type":"move","x":1,"y":1}],"inspect":"full"}`)
	if len(ids(full)) != 2 || full["supported_kinds"] != nil {
		t.Fatalf("full = %v", full)
	}
	// Changed measures against the full reply just given: the checkbox hit, and the one the pointer left.
	changed := call(`{"events":[{"type":"click","x":10,"y":70}],"inspect":"changed"}`)
	if got := ids(changed); len(got) != 2 {
		// Hover moved from check to other as well.
		t.Fatalf("changed = %v", got)
	}
	quiet := call(`{"events":[{"type":"move","x":10,"y":70}],"inspect":"changed"}`)
	if got := ids(quiet); len(got) != 0 {
		t.Fatalf("nothing changed, got %v", got)
	}
	bad := enqueueTest(s, "input", `{"events":[{"type":"move","x":1,"y":1}],"inspect":"lots"}`)
	s.Update(app)
	if res := <-bad.result; res.err == nil {
		t.Fatal("bad inspect mode accepted")
	}
	// The inspect tool still lists the kinds a client can add.
	r := enqueueTest(s, "inspect", `{}`)
	s.Update(app)
	if awaitReply(t, r).Data.(map[string]any)["supported_kinds"] == nil {
		t.Fatal("inspect lost supported_kinds")
	}
}

func TestInputWaitsForSmoothScrollToSettle(t *testing.T) {
	s, app, _ := clockedSession(t)
	app.Add(&fluidui.Widget{ID: "area", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 100, Y: 100, W: 200, H: 100}, ContentHeight: 800})
	r := enqueueTest(s, "input", `{"events":[{"type":"scroll","x":150,"y":150,"delta_y":120,"wheel":true}]}`)
	s.Update(app)
	assertInputPending(t, r)
	if !app.Scrolling() {
		t.Fatal("wheel did not start a smooth scroll")
	}
	for range 600 {
		app.StepScroll(1.0 / 60)
		s.Update(app)
		select {
		case result := <-r.result:
			reply := result.reply.Data.(map[string]any)
			if result.err != nil || reply["settled"] != true || app.Scrolling() {
				t.Fatalf("reply %+v err %v", reply, result.err)
			}
			for _, w := range app.Inspect() {
				if w.ID == "area" && (w.ScrollY <= 0 || w.Scrolling) {
					t.Fatalf("inspect shows area at %+v", w)
				}
			}
			return
		default:
		}
	}
	t.Fatal("batch never replied")
}

func TestInputGivesUpWaitingForScrollAfterThreeSeconds(t *testing.T) {
	s, app, clock := clockedSession(t)
	app.Add(&fluidui.Widget{ID: "area", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 100, Y: 100, W: 200, H: 100}, ContentHeight: 800})
	r := enqueueTest(s, "input", `{"events":[{"type":"scroll","x":150,"y":150,"delta_y":120,"wheel":true}]}`)
	s.Update(app) // Nothing steps the scroll, as in a stuck frame loop.
	assertInputPending(t, r)
	clock.Advance(2 * time.Second)
	s.Update(app)
	assertInputPending(t, r)
	clock.Advance(1100 * time.Millisecond)
	s.Update(app)
	reply := awaitReply(t, r).Data.(map[string]any)
	if reply["settled"] != false {
		t.Fatalf("reply = %v", reply)
	}
}

func TestStalledWindowIsRaisedWithoutAFrame(t *testing.T) {
	var windows Windows
	raised := make(chan struct{}, 1)
	window, _ := attach(t, &windows, "Covered", nil)
	window.Raise = func() { raised <- struct{}{} }
	clock := &fakeClock{t: time.Unix(1000, 0)}
	window.now = clock.Now
	window.frameStarted() // it drew once, then was covered
	clock.Advance(5 * time.Second)
	reply, err := window.Invoke(context.Background(), "raise_window", nil)
	if err != nil || !strings.Contains(reply.Data.(string), "GNOME") {
		t.Fatalf("reply %+v, %v", reply, err)
	}
	select {
	case <-raised:
	case <-time.After(2 * time.Second):
		t.Fatal("window was not raised")
	}
}

func TestClipboardIsPrivateUnlessTheEnvironmentSaysSystem(t *testing.T) {
	for value, want := range map[string]bool{"": false, "virtual": false, "system": true, "SYSTEM": true} {
		t.Setenv(ClipboardEnv, value)
		var windows Windows
		window, _ := attach(t, &windows, "Clip", nil)
		if window.RealClipboard != want {
			t.Errorf("%s=%q: RealClipboard = %v", ClipboardEnv, value, window.RealClipboard)
		}
	}
}
