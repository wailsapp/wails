package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"
)

func testSession(t *testing.T) (*Session, *fluidui.UI) {
	t.Helper()
	s, err := NewSession(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	app := fluidui.NewUI()
	if err := app.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
		t.Fatal(err)
	}
	return s, app
}

func enqueueTest(s *Session, method, args string) *request {
	r := &request{ctx: context.Background(), method: method, args: json.RawMessage(args), result: make(chan response, 1)}
	s.queue <- r
	return r
}

func awaitReply(t *testing.T, r *request) Reply {
	t.Helper()
	select {
	case result := <-r.result:
		if result.err != nil {
			t.Fatal(result.err)
		}
		return result.reply
	case <-time.After(5 * time.Second):
		t.Fatal("request did not finish")
		return Reply{}
	}
}

func TestSessionBlocksPhysicalInputOnlyWhileSyntheticInputIsActive(t *testing.T) {
	s := &Session{}
	if s.BlocksPhysicalInput() {
		t.Fatal("idle session blocked physical input")
	}
	s.pointerHeld = true
	if !s.BlocksPhysicalInput() {
		t.Fatal("held synthetic pointer did not block physical input")
	}
	s.pointerHeld = false
	s.input = &inputSequence{}
	if !s.BlocksPhysicalInput() {
		t.Fatal("active synthetic input sequence did not block physical input")
	}
}

func TestSessionSyntheticInputUsesNormalInteraction(t *testing.T) {
	s, app := testSession(t)
	clicks := 0
	app.Add(&fluidui.Widget{ID: "check", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{X: 5, Y: 5, W: 100, H: 24}, OnEvent: func(e fluidui.Event) {
		if e.Type == fluidui.Change {
			clicks++
		}
	}})
	app.Add(&fluidui.Widget{ID: "field", Kind: fluidui.InputKind, Bounds: fluidui.Rect{X: 5, Y: 40, W: 200, H: 32}})
	r := enqueueTest(s, "input", `{"events":[{"type":"click","x":10,"y":10},{"type":"click","x":15,"y":50},{"type":"text","text":"Café 😀"},{"type":"key","key":"a","control":true},{"type":"key","key":"c","control":true},{"type":"key","key":"end"},{"type":"key","key":"v","control":true}]}`)
	if !s.Update(app) {
		t.Fatal("input did not invalidate scene")
	}
	awaitReply(t, r)
	state := app.Inspect()
	if !state[0].Checked || clicks != 1 || state[1].Text != "Café 😀Café 😀" || !state[1].Focused {
		t.Fatalf("input did not reach app: %+v, changes=%d", state, clicks)
	}
	if s.clipboard.text != "Café 😀" {
		t.Fatal("virtual clipboard shortcut failed")
	}
}

func TestSessionInvalidInputBatchIsNotPartiallyApplied(t *testing.T) {
	s, app := testSession(t)
	app.Add(&fluidui.Widget{ID: "check", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{W: 100, H: 24}})
	r := enqueueTest(s, "input", `{"events":[{"type":"click","x":10,"y":10},{"type":"key","key":"a|c"}]}`)
	if s.Update(app) {
		t.Fatal("invalid batch changed scene")
	}
	if result := <-r.result; result.err == nil {
		t.Fatal("invalid batch accepted")
	}
	if app.Inspect()[0].Checked {
		t.Fatal("first event applied before validation completed")
	}
}

func TestSessionHeldPointerKeepsSelectionRepainting(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "input", `{"events":[{"type":"down","x":10,"y":10}]}`)
	s.Update(app)
	awaitReply(t, r)
	if !s.Update(app) {
		t.Fatal("held pointer stopped repaints needed by text selection autoscroll")
	}
	r = enqueueTest(s, "input", `{"events":[{"type":"up","x":10,"y":10}]}`)
	s.Update(app)
	awaitReply(t, r)
	if s.Update(app) {
		t.Fatal("released pointer keeps idle app repainting")
	}
}

func TestSessionFailedCaptureReleasesRequests(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "screenshot", `{}`)
	s.Update(app)
	s.CaptureFailed(context.DeadlineExceeded)
	if result := <-r.result; result.err != context.DeadlineExceeded {
		t.Fatalf("lost capture error: %v", result.err)
	}
	if s.NeedsFrame(time.Now()) || len(s.captureSlots) != 0 {
		t.Fatal("failed capture retained work")
	}
}

func TestSessionCancelledQueuedEditDoesNotExecute(t *testing.T) {
	s, app := testSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	r := enqueueTest(s, "add_components", `{"widgets":[{"id":"no","kind":"button"}]}`)
	r.ctx = ctx
	cancel()
	if s.Update(app) || len(app.Inspect()) != 0 {
		t.Fatal("cancelled edit executed")
	}
	if result := <-r.result; result.err != context.Canceled {
		t.Fatalf("wrong cancellation: %v", result.err)
	}
}

func TestSessionCaptureWaitsForFrameAndReturnsResource(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "screenshot", `{}`)
	s.Update(app)
	select {
	case <-r.result:
		t.Fatal("screenshot returned before frame")
	default:
	}
	if !s.NeedsFrame(time.Now()) {
		t.Fatal("frame not requested")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, 16, 12))
	pixels.Set(3, 4, color.RGBA{R: 255, A: 255})
	s.Capture(pixels, time.Now())
	reply := awaitReply(t, r)
	img, err := png.Decode(bytes.NewReader(reply.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if color.RGBAModel.Convert(img.At(3, 4)) != (color.RGBA{R: 255, A: 255}) {
		t.Fatal("screenshot pixels changed")
	}
	resource, err := s.ReadResource(context.Background(), reply.Resource.URI)
	if err != nil || !bytes.Equal(resource.Data, reply.PNG) {
		t.Fatal("resource is not screenshot", err)
	}
	if s.NeedsFrame(time.Now()) {
		t.Fatal("idle automation still reads pixels")
	}
	if _, err = s.ReadResource(context.Background(), "fluidui://captures/../../private"); err == nil {
		t.Fatal("arbitrary resource accepted")
	}
}

func TestSessionBoundedVideoAutoStops(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "start_video", `{"fps":10,"max_seconds":1}`)
	s.Update(app)
	awaitReply(t, r)
	now := time.Now()
	pixels := image.NewRGBA(image.Rect(0, 0, 32, 24))
	if !s.NeedsFrame(now) {
		t.Fatal("video did not request first frame")
	}
	s.Capture(pixels, now)
	if s.NeedsFrame(now.Add(10 * time.Millisecond)) {
		t.Fatal("video ignored FPS limit")
	}
	if s.NeedsFrame(now.Add(2 * time.Second)) {
		t.Fatal("video ignored duration limit")
	}
	r = enqueueTest(s, "stop_video", `{}`)
	s.Update(app)
	reply := awaitReply(t, r)
	resource, err := s.ReadResource(context.Background(), reply.Resource.URI)
	if err != nil || len(resource.Data) < 12 || string(resource.Data[:4]) != "RIFF" || string(resource.Data[8:12]) != "AVI " {
		t.Fatal("not a playable video container", err)
	}
}

func TestSessionScreenshotWorkIsBounded(t *testing.T) {
	s, app := testSession(t)
	for range 4 {
		enqueueTest(s, "screenshot", `{}`)
	}
	rejected := enqueueTest(s, "screenshot", `{}`)
	s.Update(app)
	if result := <-rejected.result; result.err == nil {
		t.Fatal("unbounded screenshot work accepted")
	}
	s.Capture(image.NewRGBA(image.Rect(0, 0, 8, 8)), time.Now())
}

func TestSessionCloseReleasesWaitingClient(t *testing.T) {
	s, _ := testSession(t)
	done := make(chan error, 1)
	go func() { _, err := s.Invoke(context.Background(), "inspect", nil); done <- err }()
	s.Close()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("closed call succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("closed session stranded caller")
	}
}
