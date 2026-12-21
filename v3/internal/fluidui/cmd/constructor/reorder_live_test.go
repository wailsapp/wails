package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// softwareRendering is a machine where one inspection, at hundreds of milliseconds, can
// outlast the motion: what happens in between cannot be sampled from here.
func softwareRendering() bool { return os.Getenv("WAILS_FLUIDUI_SOFTWARE") != "" }

// tooSlowToSee is a machine where one inspection took longer than a third of the spring,
// so three places on the way cannot be sampled from here even when they were drawn.
func tooSlowToSee(t *testing.T, elapsed time.Duration, samples int) bool {
	t.Helper()
	if samples == 0 || elapsed/time.Duration(samples) <= 100*time.Millisecond {
		return false
	}
	t.Logf("an inspection takes %v here, too long to see the places on the way", elapsed/time.Duration(samples))
	return true
}

func reorderProject(t *testing.T) string {
	t.Helper()
	card := func(id string, width, height int) map[string]any {
		return map[string]any{"id": id, "type": "button", "props": map[string]any{"text": id},
			"style": map[string]any{"width": fmt.Sprint(width, "px"), "height": fmt.Sprint(height, "px")}}
	}
	line := func(id, kind string, children ...map[string]any) map[string]any {
		return map[string]any{"id": id, "type": kind, "style": map[string]any{"gap": "12px"}, "children": children}
	}
	grid := line("g", "grid", card("g0", 90, 50), card("g1", 90, 50), card("g2", 90, 50), card("g3", 90, 50))
	grid["props"] = map[string]any{"columns": 2}
	grid["style"] = map[string]any{"gap": "12px", "width": "220px"}
	wrapped := line("w", "row", card("w0", 150, 44), card("w1", 150, 44), card("w2", 150, 44), card("w3", 150, 44))
	wrapped["style"] = map[string]any{"gap": "12px", "flex-wrap": "wrap", "width": "400px"}
	holder := map[string]any{"id": "box", "type": "card", "props": map[string]any{"title": "box"},
		"style": map[string]any{"width": "240px", "height": "60px"}}
	data, err := json.Marshal(map[string]any{
		"version": 1, "requires": []string{"wails.native-views/1"}, "name": "Reorder", "theme": map[string]any{"mode": "light"},
		"windows": []any{map[string]any{"id": "main", "name": "main", "title": "Reorder", "width": 760, "height": 760,
			"root": map[string]any{"id": "page", "type": "page", "style": map[string]any{"gap": "20px", "padding": "20px"}, "children": []any{
				line("r", "row", card("small", 80, 60), card("large", 300, 60), card("mid", 140, 60)),
				line("bottom", "row", line("c", "column", card("c0", 180, 40), card("c1", 180, 70), card("c2", 180, 40)), grid),
				wrapped,
				line("t", "row", card("t0", 90, 60), holder, card("t1", 90, 60)),
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "views")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "reorder.view.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

type reorderDrag struct {
	app  *constructorLive
	x, y float64
}

func (a *constructorLive) pick(id string) *reorderDrag {
	a.t.Helper()
	b := a.widget(a.inspect(), "design-hit:"+id).Bounds
	d := &reorderDrag{app: a, x: b.X + b.W/2, y: b.Y + b.H/2}
	a.input(automation.InputEvent{Type: "move", X: d.x, Y: d.y}, automation.InputEvent{Type: "down", X: d.x, Y: d.y})
	return d
}

// to goes there a few pixels at a time, as a hand does, so each step is a real event.
func (d *reorderDrag) to(x, y float64) {
	d.app.t.Helper()
	const steps = 12
	var events []automation.InputEvent
	for i := 1; i <= steps; i++ {
		k := float64(i) / steps
		events = append(events, automation.InputEvent{Type: "move", X: d.x + (x-d.x)*k, Y: d.y + (y-d.y)*k})
	}
	d.app.input(events...)
	d.x, d.y = x, y
	time.Sleep(60 * time.Millisecond)
}

func (d *reorderDrag) release() {
	d.app.t.Helper()
	d.app.input(automation.InputEvent{Type: "up", X: d.x, Y: d.y})
}

// at waits for the design to stop moving and returns it.
func (a *constructorLive) at() []fluidui.WidgetInfo {
	a.t.Helper()
	var last map[string]fluidui.Rect
	for range 80 {
		state := a.inspect()
		now := map[string]fluidui.Rect{}
		for _, w := range state {
			if len(w.ID) > 7 && w.ID[:7] == "design:" {
				now[w.ID] = w.Bounds
			}
		}
		if last != nil && len(now) == len(last) {
			same := true
			for id, b := range now {
				same = same && last[id] == b
			}
			if same {
				return state
			}
		}
		last = now
		time.Sleep(40 * time.Millisecond)
	}
	a.t.Fatal("the design never stopped moving")
	return nil
}

// across lists ids by where they are, reading left to right.
func across(t *testing.T, state []fluidui.WidgetInfo, ids ...string) []string {
	t.Helper()
	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, func(a, b string) int {
		ax, bx := findConstructorWidget(state, "design:"+a).Bounds, findConstructorWidget(state, "design:"+b).Bounds
		switch {
		case ax.Y+ax.H <= bx.Y:
			return -1
		case bx.Y+bx.H <= ax.Y:
			return 1
		case ax.X < bx.X:
			return -1
		}
		return 1
	})
	return sorted
}

func canUndo(t *testing.T, state []fluidui.WidgetInfo) bool {
	t.Helper()
	return !findConstructorWidget(state, "editor:undo").Disabled
}

func expectOrder(t *testing.T, step string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s: order is %v, want %v", step, got, want)
	}
}

// TestLiveReorderWhileDragging is the request: the hovered component gets out of the way
// before anything is dropped, and the document does not hear of it until then.
func TestLiveReorderWhileDragging(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	row := []string{"small", "large", "mid"}
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:large").ID != "" })
	if canUndo(t, state) {
		t.Fatal("there is something to undo before anything has happened")
	}
	expectOrder(t, "at first", across(t, state, row...), row...)

	// A small control over a large one, which is the case that flickers if anything does.
	large := app.widget(state, "design-hit:large").Bounds
	drag := app.pick("small")
	drag.to(drag.x+6, drag.y)
	drag.to(large.X+large.W*.1, drag.y)
	expectOrder(t, "10% in", across(t, app.at(), row...), row...)
	drag.to(large.X+large.W*.32, drag.y)
	state = app.at()
	expectOrder(t, "32% in", across(t, state, row...), "large", "small", "mid")
	if canUndo(t, state) {
		t.Fatal("the document changed before the drop")
	}
	app.screenshot("reorder-held.png")
	drag.to(drag.x+40, drag.y)
	expectOrder(t, "further the same way", across(t, app.at(), row...), "large", "small", "mid")
	drag.release()
	state = app.at()
	expectOrder(t, "dropped", across(t, state, row...), "large", "small", "mid")
	if !canUndo(t, state) {
		t.Fatal("the drop left nothing to undo")
	}

	// One step: a single Undo puts it all back, and there is then nothing left.
	app.click(app.widget(state, "editor:undo"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !canUndo(t, s) })
	expectOrder(t, "undone", across(t, app.at(), row...), row...)

	// Escape leaves no trace.
	state = app.at()
	large = app.widget(state, "design-hit:large").Bounds
	drag = app.pick("small")
	drag.to(drag.x+6, drag.y)
	drag.to(large.X+large.W*.4, drag.y)
	expectOrder(t, "held for Escape", across(t, app.at(), row...), "large", "small", "mid")
	app.key("escape")
	state = app.at()
	expectOrder(t, "after Escape", across(t, state, row...), row...)
	if canUndo(t, state) {
		t.Fatal("Escape left something to undo")
	}
	drag.release()

	// So does letting go outside the layout, once the layout has closed up again.
	state = app.at()
	large = app.widget(state, "design-hit:large").Bounds
	bench := app.widget(state, "palette:row").Bounds
	drag = app.pick("small")
	drag.to(drag.x+6, drag.y)
	drag.to(large.X+large.W*.4, drag.y)
	expectOrder(t, "held for the outside", across(t, app.at(), row...), "large", "small", "mid")
	drag.to(bench.X, bench.Y)
	expectOrder(t, "outside", across(t, app.at(), row...), row...)
	drag.release()
	state = app.at()
	expectOrder(t, "dropped outside", across(t, state, row...), row...)
	if canUndo(t, state) {
		t.Fatal("a drop outside left something to undo")
	}
}

func TestLiveReorderColumnGridAndWrap(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:g3").ID != "" })

	// Down a column of different heights.
	column := []string{"c0", "c1", "c2"}
	c1 := app.widget(state, "design-hit:c1").Bounds
	drag := app.pick("c0")
	drag.to(drag.x, drag.y+5)
	drag.to(drag.x, c1.Y+c1.H*.4)
	expectOrder(t, "column", across(t, app.at(), column...), "c1", "c0", "c2")
	drag.release()
	expectOrder(t, "column dropped", across(t, app.at(), column...), "c1", "c0", "c2")

	// From the first row of a grid into the second: rows that are not in the document.
	state = app.at()
	cells := []string{"g0", "g1", "g2", "g3"}
	g2 := app.widget(state, "design-hit:g2").Bounds
	drag = app.pick("g0")
	drag.to(drag.x, drag.y+5)
	drag.to(g2.X+g2.W/2, g2.Y+g2.H*.4)
	state = app.at()
	expectOrder(t, "grid held", across(t, state, cells...), "g1", "g2", "g0", "g3")
	app.screenshot("reorder-grid.png")
	drag.release()
	expectOrder(t, "grid dropped", across(t, app.at(), cells...), "g1", "g2", "g0", "g3")

	// Along a row that wraps, onto its next line.
	state = app.at()
	wrapped := []string{"w0", "w1", "w2", "w3"}
	w2 := app.widget(state, "design-hit:w2").Bounds
	if w2.Y == app.widget(state, "design-hit:w0").Bounds.Y {
		t.Fatalf("the row did not wrap: %+v", w2)
	}
	drag = app.pick("w0")
	drag.to(drag.x, drag.y+5)
	drag.to(w2.X+w2.W/2, w2.Y+w2.H*.4)
	expectOrder(t, "wrap held", across(t, app.at(), wrapped...), "w1", "w2", "w0", "w3")
	drag.release()
	expectOrder(t, "wrap dropped", across(t, app.at(), wrapped...), "w1", "w2", "w0", "w3")

	// Out of its layout and into another keeps working, as one step.
	state = app.at()
	column = []string{"c1", "c0", "c2"}
	large := app.widget(state, "design-hit:large").Bounds
	drag = app.pick("small")
	drag.to(drag.x+6, drag.y)
	c0 := app.widget(state, "design-hit:c0").Bounds
	drag.to(c0.X+c0.W/2, c0.Y+c0.H-3)
	drag.release()
	state = app.at()
	expectOrder(t, "into the column", across(t, state, "c1", "c0", "small", "c2"), "c1", "c0", "small", "c2")
	if got := findConstructorWidget(state, "design:large").Bounds; got.X >= large.X {
		t.Fatalf("the row kept the gap: large is at %v, was %v", got.X, large.X)
	}
}

// TestLiveReorderZoomedAndPanned moves the design under the pointer first: the items are
// where they are on screen, whatever the canvas has done to them.
func TestLiveReorderZoomedAndPanned(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:large").ID != "" })
	large := app.widget(state, "design-hit:large").Bounds
	px, py := large.X+large.W/2, large.Y+large.H/2
	app.input(automation.InputEvent{Type: "move", X: px, Y: py}, automation.InputEvent{Type: "scroll", X: px, Y: py, DeltaY: -120, Wheel: true})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design-hit:large").Bounds.W > large.W*1.1
	})
	app.at()
	app.input(automation.InputEvent{Type: "scroll", X: px, Y: py, DeltaX: -30, DeltaY: -20})
	state = app.at()
	row := []string{"small", "large", "mid"}
	grown := app.widget(state, "design-hit:large").Bounds
	if grown.W <= large.W*1.1 {
		t.Fatalf("the design did not grow: %v to %v", large.W, grown.W)
	}
	t.Logf("large went from %.0f wide to %.0f, at %.0f,%.0f", large.W, grown.W, grown.X, grown.Y)
	drag := app.pick("small")
	drag.to(drag.x+6, drag.y)
	drag.to(grown.X+grown.W*.1, drag.y)
	expectOrder(t, "10% in, zoomed", across(t, app.at(), row...), row...)
	drag.to(grown.X+grown.W*.32, drag.y)
	expectOrder(t, "32% in, zoomed", across(t, app.at(), row...), "large", "small", "mid")
	drag.release()
	expectOrder(t, "dropped, zoomed", across(t, app.at(), row...), "large", "small", "mid")
}

// TestLiveReorderPassesThroughWhatHolds: the middle of a card is for dropping into, so it
// has to stay still long enough to be used, and carrying on past it still swaps.
func TestLiveReorderPassesThroughWhatHolds(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:box").ID != "" })
	row := []string{"t0", "box", "t1"}
	box := app.widget(state, "design-hit:box").Bounds

	drag := app.pick("t0")
	drag.to(drag.x+6, drag.y)
	drag.to(box.X+box.W/2, box.Y+box.H/2)
	expectOrder(t, "in the middle", across(t, app.at(), row...), row...)
	drag.to(box.X+box.W*.85, box.Y+box.H/2)
	expectOrder(t, "nearly through", across(t, app.at(), row...), "box", "t0", "t1")
	app.key("escape")
	expectOrder(t, "after Escape", across(t, app.at(), row...), row...)
	drag.release()

	state = app.at()
	box = app.widget(state, "design-hit:box").Bounds
	drag = app.pick("t0")
	drag.to(drag.x+6, drag.y)
	drag.to(box.X+box.W/2, box.Y+box.H/2)
	app.at()
	drag.release()
	state = app.at()
	inside, holder := findConstructorWidget(state, "design:t0").Bounds, findConstructorWidget(state, "design:box").Bounds
	if inside.X < holder.X || inside.X+inside.W > holder.X+holder.W {
		t.Fatalf("t0 at %+v did not go into the card at %+v", inside, holder)
	}
}

// presented samples where a control is showing until it has been still for a while.
func (a *constructorLive) presented(id string, limit time.Duration) []float64 {
	a.t.Helper()
	var samples []float64
	still := 0
	for start := time.Now(); time.Since(start) < limit && still < 6; {
		x := findConstructorWidget(a.inspect(), id).Bounds.X
		if len(samples) > 0 && x == samples[len(samples)-1] {
			still++
		} else {
			still = 0
		}
		samples = append(samples, x)
	}
	return samples
}

// TestLiveReorderMoves records the swap, and reverses one part way through. With
// FLUIDUI_EXPECT_REDUCED_MOTION set it checks the other thing: that there is no travel.
func TestLiveReorderMoves(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:large").ID != "" })
	app.at()
	app.call("start_video", map[string]any{"fps": 30, "max_seconds": 10})
	large := app.widget(state, "design:large").Bounds
	home := app.widget(state, "design:small").Bounds.X
	drag := app.pick("small")
	drag.to(drag.x+6, drag.y)
	drag.to(large.X+large.W*.2, drag.y)
	// One event over the line and watch at once: a path of many events outlasts the
	// spring on a software renderer, and there would be nothing left to see.
	drag.x = large.X + large.W*.32
	app.call("frame_timing", map[string]any{"reset": true})
	app.input(automation.InputEvent{Type: "move", X: drag.x, Y: drag.y})
	crossed := time.Now()
	samples := app.presented("design:large", 2*time.Second)
	t.Logf("large moved through %v, in %v", samples, time.Since(crossed))
	// Each sample is an inspection, on some systems slower than the spring: the frames
	// the window drew meanwhile say whether the motion itself was smooth.
	timing, _ := json.Marshal(app.call("frame_timing", nil).Content)
	t.Logf("frames while it moved: %s", timing)
	between := 0
	for _, x := range samples {
		if x > home+.5 && x < large.X-.5 {
			between++
		}
	}
	if os.Getenv("FLUIDUI_EXPECT_REDUCED_MOTION") != "" {
		if between != 0 {
			t.Fatalf("with reduced motion it showed %d places on the way: %v", between, samples)
		}
	} else if between < 3 && !softwareRendering() && !tooSlowToSee(t, time.Since(crossed), len(samples)) {
		t.Fatalf("it jumped: %v", samples)
	}

	// Back the other way, and turned round again before it lands.
	state = app.at()
	again := app.widget(state, "design:large").Bounds
	drag.to(large.X-30, drag.y)
	var turned []float64
	turning := time.Now()
	for range 3 {
		turned = append(turned, findConstructorWidget(app.inspect(), "design:large").Bounds.X)
	}
	inspected := len(turned)
	drag.to(again.X+again.W*.5+80, drag.y)
	turned = append(turned, app.presented("design:large", 2*time.Second)...)
	t.Logf("interrupted, it went through %v", turned)
	if os.Getenv("FLUIDUI_EXPECT_REDUCED_MOTION") == "" && !softwareRendering() && !tooSlowToSee(t, time.Since(turning), len(turned)) {
		// The step from the last inspection to the first presented frame spans the second
		// drag.to and its round trip, not one frame, so the card rightly moves a long way in
		// it. A snap there instead shows as a first presented frame already at rest.
		if len(turned) > inspected && math.Abs(turned[inspected]-turned[len(turned)-1]) < .5 {
			t.Fatalf("it was already at rest when first presented after turning: %v", turned)
		}
		for i := 1; i < len(turned); i++ {
			if i == inspected {
				continue
			}
			if step := math.Abs(turned[i] - turned[i-1]); step > (large.X-home)*.7 {
				t.Fatalf("it teleported %v between samples: %v", step, turned)
			}
		}
	}
	drag.release()
	app.at()
	app.screenshot("reorder-moves.png")
	app.saveVideo()
}

// TestLiveReorderColumnAndGridMotion: a column moves on one axis and a grid's cell changes
// row, so neither is the row TestLiveReorderMoves watches. With
// FLUIDUI_EXPECT_REDUCED_MOTION set, neither may show a place on the way.
func TestLiveReorderColumnAndGridMotion(t *testing.T) {
	app := launchProject(t, reorderProject(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:g3").ID != "" })
	reduced := os.Getenv("FLUIDUI_EXPECT_REDUCED_MOTION") != ""
	watch := func(name, dragged, moving string, target fluidui.Rect, along func(fluidui.Rect) float64) {
		t.Helper()
		from := along(app.widget(app.at(), "design:"+moving).Bounds)
		drag := app.pick(dragged)
		drag.to(drag.x, drag.y+5)
		drag.to(target.X+target.W/2, target.Y+target.H*.2)
		drag.y = target.Y + target.H*.4
		app.input(automation.InputEvent{Type: "move", X: drag.x, Y: drag.y})
		var samples []float64
		still, sampling := 0, time.Now()
		for start := time.Now(); time.Since(start) < 2*time.Second && still < 6; {
			at := along(findConstructorWidget(app.inspect(), "design:"+moving).Bounds)
			if len(samples) > 0 && at == samples[len(samples)-1] {
				still++
			} else {
				still = 0
			}
			samples = append(samples, at)
		}
		to := samples[len(samples)-1]
		if math.Abs(to-from) < 1 {
			t.Fatalf("%s: it did not move: %v", name, samples)
		}
		between := 0
		for _, at := range samples {
			if math.Abs(at-from) > .5 && math.Abs(at-to) > .5 {
				between++
			}
		}
		t.Logf("%s: %d places on the way from %.1f to %.1f", name, between, from, to)
		if reduced && between != 0 {
			t.Fatalf("%s with reduced motion showed %d places on the way: %v", name, between, samples)
		}
		if !reduced && between < 3 && !softwareRendering() && !tooSlowToSee(t, time.Since(sampling), len(samples)) {
			t.Fatalf("%s jumped: %v", name, samples)
		}
		drag.release()
		app.at()
	}
	watch("column", "c0", "c1", app.widget(state, "design-hit:c1").Bounds, func(b fluidui.Rect) float64 { return b.Y })
	watch("grid", "g0", "g2", app.widget(app.at(), "design-hit:g2").Bounds, func(b fluidui.Rect) float64 { return b.Y })
}
