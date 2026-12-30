package automation

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"math"
	"strings"
	"testing"
	"time"
)

func TestTimedInputMovesRealPointerBeforeFollowingClick(t *testing.T) {
	s, app := testSession(t)
	app.Add(&fluidui.Widget{ID: "middle", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 40, W: 30, H: 30}})
	app.Add(&fluidui.Widget{ID: "target", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{X: 90, W: 30, H: 30}})
	r := enqueueTest(s, "input", `{"events":[{"type":"move","x":0,"y":10},{"type":"move","x":100,"y":10,"duration_ms":1000},{"type":"click","x":100,"y":10}]}`)
	s.Update(app)
	assertInputPending(t, r)
	app.AnimationTime = .25
	if !s.Update(app) || s.pointerX != 15.625 {
		t.Fatalf("pointer did not ease: x=%v", s.pointerX)
	}
	app.AnimationTime = .5
	s.Update(app)
	state := app.Inspect()
	if !state[0].Hovered || state[1].Checked {
		t.Fatalf("interpolated position did not reach hit testing, or click ran early: %+v", state)
	}
	assertInputPending(t, r)
	app.AnimationTime = 1
	if !s.Update(app) {
		t.Fatal("final input frame did not invalidate scene")
	}
	awaitReply(t, r)
	if !app.Inspect()[1].Checked || s.pointerX != 100 || s.input != nil {
		t.Fatal("move endpoint or following click was lost")
	}
	if s.Update(app) {
		t.Fatal("completed input kept app repainting")
	}
}

func TestTimedInputDragsAndCancellationReleasesCapture(t *testing.T) {
	s, app := testSession(t)
	slider := &fluidui.Widget{ID: "volume", Kind: fluidui.SliderKind, Bounds: fluidui.Rect{X: 10, Y: 10, W: 116, H: 20}, Min: 0, Max: 100, Step: 1}
	app.Add(slider)
	app.Add(&fluidui.Widget{ID: "later", Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{X: 150, Y: 10, W: 50, H: 24}})
	ctx, cancel := context.WithCancel(context.Background())
	r := enqueueTest(s, "input", `{"events":[{"type":"down","x":18,"y":20},{"type":"move","x":118,"y":20,"duration_ms":1000},{"type":"up","x":118,"y":20},{"type":"click","x":160,"y":20}]}`)
	r.ctx = ctx
	s.Update(app)
	app.AnimationTime = .5
	s.Update(app)
	if slider.Value != 50 || !s.pointerHeld {
		t.Fatalf("timed pointer did not drag real slider: value=%v held=%v", slider.Value, s.pointerHeld)
	}
	cancel()
	if !s.Update(app) {
		t.Fatal("cancellation failed to redraw released pointer")
	}
	if result := <-r.result; result.err != context.Canceled {
		t.Fatalf("wrong cancellation: %v", result.err)
	}
	if s.pointerHeld || s.input != nil || app.Inspect()[1].Checked {
		t.Fatal("cancellation retained capture or executed remainder")
	}
	app.PointerMove(118, 20)
	if slider.Value != 50 {
		t.Fatal("cancelled pointer still dragging")
	}
}

func TestTimedInputLeavesCaptureAndInspectServiceable(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "input", `{"events":[{"type":"move","x":0},{"type":"move","x":100,"duration_ms":1000}]}`)
	s.Update(app)
	inspect := enqueueTest(s, "inspect", `{}`)
	screenshot := enqueueTest(s, "screenshot", `{}`)
	busy := enqueueTest(s, "input", `{"events":[{"type":"move","x":999}]}`)
	app.AnimationTime = .5
	s.Update(app)
	awaitReply(t, inspect)
	if result := <-busy.result; result.err == nil || !strings.Contains(result.err.Error(), "running") {
		t.Fatalf("competing input was not rejected clearly: %v", result.err)
	}
	assertInputPending(t, r)
	if !s.NeedsFrame(time.Now()) {
		t.Fatal("capture blocked behind moving pointer")
	}
	s.Capture(image.NewRGBA(image.Rect(0, 0, 8, 8)), time.Now())
	awaitReply(t, screenshot)
	app.AnimationTime = 1
	s.Update(app)
	awaitReply(t, r)
}

func TestTimedInputReducedMotionSnapsAndFirstPositionIsImmediate(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "input", `{"events":[{"type":"move","x":10,"y":20,"duration_ms":1000}]}`)
	s.Update(app)
	awaitReply(t, r)
	if s.pointerX != 10 || s.pointerY != 20 {
		t.Fatal("first pointer position was not established")
	}
	r = enqueueTest(s, "input", `{"events":[{"type":"move","x":80,"y":90,"duration_ms":1000}]}`)
	s.Update(app)
	assertInputPending(t, r)
	app.ReducedMotion = true
	s.Update(app)
	awaitReply(t, r)
	if s.pointerX != 80 || s.pointerY != 90 {
		t.Fatal("enabling reduced motion did not snap active movement")
	}
	r = enqueueTest(s, "input", `{"events":[{"type":"move","x":100,"duration_ms":1000}]}`)
	s.Update(app)
	awaitReply(t, r)
	if s.pointerX != 100 {
		t.Fatal("new movement ignored reduced motion")
	}
}

func TestTimedInputConsecutiveMovesRemainOrdered(t *testing.T) {
	s, app := testSession(t)
	r := enqueueTest(s, "input", `{"events":[{"type":"move","x":0},{"type":"move","x":100,"duration_ms":1000},{"type":"move","x":200,"duration_ms":1000}]}`)
	s.Update(app)
	app.AnimationTime = 1
	s.Update(app)
	assertInputPending(t, r)
	if s.pointerX != 100 {
		t.Fatal("second move jumped ahead of first")
	}
	app.AnimationTime = 1.5
	s.Update(app)
	if math.Abs(s.pointerX-150) > 1e-9 {
		t.Fatalf("second move did not begin at previous endpoint: %v", s.pointerX)
	}
	app.AnimationTime = 2
	s.Update(app)
	awaitReply(t, r)
}

func TestInputDurationValidationPrecedesExecution(t *testing.T) {
	for _, event := range []string{
		`{"type":"move","duration_ms":-1}`,
		`{"type":"move","duration_ms":3001}`,
		`{"type":"click","duration_ms":1}`,
		`{"type":"key","key":"enter","duration_ms":1}`,
	} {
		if _, err := validateInput(json.RawMessage(`{"events":[` + event + `]}`)); err == nil {
			t.Fatalf("invalid duration accepted: %s", event)
		}
	}
	for count := 5; count <= 6; count++ {
		events := make([]InputEvent, count)
		for i := range events {
			events[i] = InputEvent{Type: "move", DurationMS: 3000}
		}
		raw, _ := json.Marshal(map[string]any{"events": events})
		_, err := validateInput(raw)
		if (err != nil) != (count == 6) {
			t.Fatalf("15s aggregate limit for %d events: %v", count, err)
		}
	}
}

func assertInputPending(t *testing.T, r *request) {
	t.Helper()
	select {
	case result := <-r.result:
		t.Fatalf("input replied before movement completed: %v", result.err)
	default:
	}
}

// One input call that clicks New, clicks a field and types must behave as three
// presses do: the first has reached the widgets before the next is dispatched.
func TestABatchSettlesBetweenEvents(t *testing.T) {
	s, app := testSession(t)
	app.Viewport = fluidui.Rect{W: 400, H: 300}
	type note struct{ ID, Title string }
	current := fluidui.NewProperty(note{ID: "1", Title: "Buy milk"})
	title := fluidui.FieldOf(current, func(n *note) *string { return &n.Title })
	if err := app.AddTree(fluidui.FlexColumn(
		fluidui.Button("New").ID("new").Height(fluidui.Px(30)).OnClick(func() { current.Set(note{}) }),
		fluidui.Input().ID("title").BindValue(title).Height(fluidui.Px(30)).Fluid(),
	).ID("root").Width(fluidui.Percent(100))); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	button, _ := app.Lookup("new")
	field, _ := app.Lookup("title")
	events, err := json.Marshal(map[string]any{"events": []map[string]any{
		{"type": "click", "x": button.Bounds.X + 4, "y": button.Bounds.Y + 4},
		{"type": "click", "x": field.Bounds.X + 4, "y": field.Bounds.Y + 4},
		{"type": "text", "text": "Second"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	r := enqueueTest(s, "input", string(events))
	s.Update(app)
	awaitReply(t, r)
	if got := current.Get(); got != (note{Title: "Second"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestABatchPressesWhatTheEventBeforeItShowed(t *testing.T) {
	s, app := testSession(t)
	app.Viewport = fluidui.Rect{W: 400, H: 300}
	shown, pressed := fluidui.NewProperty(false), false
	if err := app.AddTree(fluidui.FlexColumn(
		fluidui.Button("More").ID("more").Height(fluidui.Px(30)).OnClick(func() { shown.Set(true) }),
		fluidui.Button("Revealed").ID("revealed").Height(fluidui.Px(30)).BindVisible(shown).OnClick(func() { pressed = true }),
	).ID("root").Width(fluidui.Percent(100))); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	r := enqueueTest(s, "input", `{"events":[{"type":"click","x":10,"y":10},{"type":"click","x":10,"y":40}]}`)
	s.Update(app)
	awaitReply(t, r)
	if !pressed {
		t.Fatal("the second click landed on the layout before the first")
	}
}
