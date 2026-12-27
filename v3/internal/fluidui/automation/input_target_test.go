package automation

import (
	"encoding/json"
	"strings"
	"testing"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// targetApp is an app with a "save" button and a hidden "gone" one.
func targetApp(t *testing.T) (*Session, *ui.UI, *int) {
	t.Helper()
	s, err := NewSession(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	app := ui.NewUI()
	presses := 0
	save := &ui.Widget{ID: "save", Kind: ui.ButtonKind, Text: "Save", Bounds: ui.Rect{X: 10, Y: 10, W: 80, H: 32}, OnEvent: func(e ui.Event) {
		if e.Type == ui.Click {
			presses++
		}
	}}
	if err := app.Add(save); err != nil {
		t.Fatal(err)
	}
	if err := app.Add(&ui.Widget{ID: "gone", Kind: ui.ButtonKind, Text: "Gone", Hidden: true, Bounds: ui.Rect{X: 10, Y: 60, W: 80, H: 32}}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(ui.Rect{W: 320, H: 120}); err != nil {
		t.Fatal(err)
	}
	return s, app, &presses
}

func targetInput(t *testing.T, s *Session, app *ui.UI, events string) error {
	t.Helper()
	r := enqueueTest(s, "input", `{"events":`+events+`}`)
	s.Update(app)
	for range 10 {
		select {
		case result := <-r.result:
			return result.err
		default:
			s.Update(app)
		}
	}
	t.Fatal("input did not finish")
	return nil
}

// Inspect gives each widget the point a press on it lands, and an input
// event may name its widget as target instead of x and y. The point is found
// as the event runs, so a widget that moved after it was inspected is still
// pressed where it is.
func TestInputTargetPressesTheHitPoint(t *testing.T) {
	s, app, presses := targetApp(t)
	var info ui.WidgetInfo
	for _, w := range app.Inspect() {
		if w.ID == "save" {
			info = w
		}
	}
	if info.HitPoint != (ui.Point{X: 50, Y: 26}) {
		t.Fatalf("hit_point %+v; want the centre of %+v", info.HitPoint, info.Bounds)
	}
	raw, err := json.Marshal(s.inspectTool(app))
	if err != nil || !strings.Contains(string(raw), `"hit_point":{"x":`) {
		t.Fatalf("inspect reply has no hit_point: %.300s (%v)", raw, err)
	}
	if err := targetInput(t, s, app, `[{"type":"click","target":"save"}]`); err != nil {
		t.Fatal(err)
	}
	if *presses != 1 {
		t.Fatalf("a click with target save pressed it %d times", *presses)
	}
	// Moved since it was inspected: the old point misses, the target does not.
	save, _ := app.Lookup("save")
	save.Bounds.X = 200
	if err := app.Layout(ui.Rect{W: 320, H: 120}); err != nil {
		t.Fatal(err)
	}
	if err := targetInput(t, s, app, `[{"type":"click","x":50,"y":26}]`); err != nil {
		t.Fatal(err)
	}
	if err := targetInput(t, s, app, `[{"type":"move","target":"save"},{"type":"down","target":"save"},{"type":"up","target":"save"}]`); err != nil {
		t.Fatal(err)
	}
	if *presses != 2 {
		t.Fatalf("after the button moved, presses = %d; want the target to press it once more and the old point to miss", *presses)
	}
}

// A target is checked like the rest of an event: it can't go with x and y
// or on a key event, and a missing or hidden widget stops the batch with an
// error naming it.
func TestInputTargetErrors(t *testing.T) {
	s, app, presses := targetApp(t)
	for _, c := range []struct{ events, want string }{
		{`[{"type":"click","target":"save","x":5}]`, "not both"},
		{`[{"type":"key","key":"tab","target":"save"}]`, "only supported for"},
		{`[{"type":"click","target":"nope"}]`, `no widget "nope"`},
		{`[{"type":"click","target":"gone"}]`, `"gone" is hidden`},
	} {
		err := targetInput(t, s, app, c.events)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: error %v, want %q", c.events, err, c.want)
		}
	}
	if *presses != 0 {
		t.Fatal("a refused batch pressed the button")
	}
}
