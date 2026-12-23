package gallery

import (
	"reflect"
	"strings"
	"testing"
	"time"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func assertMotionStudyOrder(t *testing.T, d *MotionDemo, want ...string) {
	t.Helper()
	var got []string
	previousBottom := -1.0
	for _, w := range paintChildren(d.UI, "motion-study-list") {
		if !w.Draggable {
			continue
		}
		got = append(got, strings.TrimPrefix(w.ID, "motion-"))
		b := worldBounds(d.UI, w)
		if len(got) > 1 && b.Y < previousBottom {
			t.Fatalf("reordered cards overlap or retained old bounds: %s at %+v, previous bottom=%g", w.ID, b, previousBottom)
		}
		previousBottom = b.Y + b.H
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("study order=%v, want %v", got, want)
	}
}

func TestMotionStudyDragReordersBothDirectionsWithoutOscillation(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	d.SetPlaying(false)
	before := d.Field
	source, _ := d.UI.Bounds("motion-helix")
	last, _ := d.UI.Bounds("motion-wails")
	x, y := last.X+last.W/2, last.Y+last.H-8
	d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
	d.UI.PointerMove(x, y)
	assertMotionStudyOrder(t, d, "orbit", "wave", "wails", "helix")
	for i := 0; i < 12; i++ {
		d.UI.PointerMove(x, y)
		if err := d.Layout(Rect{W: 1360, H: 900}); err != nil {
			t.Fatal(err)
		}
		assertMotionStudyOrder(t, d, "orbit", "wave", "wails", "helix")
	}
	first, _ := d.UI.Bounds("motion-orbit")
	x, y = first.X+first.W/2, first.Y+8
	d.UI.PointerMove(x, y)
	assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
	for i := 0; i < 12; i++ {
		d.UI.PointerMove(x, y)
		assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
	}
	d.UI.PointerUp(x, y)
	if d.Field != before || d.Playing {
		t.Fatal("reordering changed the paused simulation")
	}
	// A normal click still selects the card at its current position.
	motionClick(t, d, "motion-wave")
	if d.Field.Shape != "wave" {
		t.Fatal("study selection stopped working after a reorder")
	}
}

func TestMotionStudyDropInCardGapCommitsReorder(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	before := d.Field
	source, _ := d.UI.Bounds("motion-wave")
	first, _ := d.UI.Bounds("motion-helix")
	x, y := first.X+first.W/2, first.Y+first.H+6
	d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
	d.UI.PointerMove(x, y)
	event, active := d.UI.DragState()
	if !active || !event.Accepted || event.Target != "motion-studies" {
		t.Fatalf("gap did not accept a sidebar drop: %+v", event)
	}
	assertMotionStudyOrder(t, d, "helix", "wave", "orbit", "wails")
	d.UI.PointerUp(x, y)
	assertMotionStudyOrder(t, d, "helix", "wave", "orbit", "wails")
	if _, active := d.UI.DragState(); active || byID(d.UI, "motion-wave").Opacity != nil {
		t.Fatal("gap drop retained drag capture or a faded source")
	}
	if d.Field != before {
		t.Fatal("gap drop changed the selected simulation")
	}
}

func TestMotionStudyKeyboardDragMovesRelativeToCurrentSlot(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	before := d.Field
	wave := byID(d.UI, "motion-wave")
	focusWidget(d.UI, wave, true)
	d.UI.KeyDown(KeySpace, false)
	if _, active := d.UI.DragState(); !active {
		t.Fatal("Space did not pick up the focused study")
	}
	d.UI.KeyDown(KeyDown, false)
	assertMotionStudyOrder(t, d, "helix", "orbit", "wails", "wave")
	d.UI.KeyDown(KeyDown, false)
	assertMotionStudyOrder(t, d, "helix", "orbit", "wails", "wave")
	d.UI.KeyDown(KeyUp, false)
	assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
	d.UI.KeyDown(KeyEscape, false)
	assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
	if _, active := d.UI.DragState(); active || wave.Opacity != nil {
		t.Fatal("Escape retained the keyboard drag or a faded source")
	}

	orbit := byID(d.UI, "motion-orbit")
	focusWidget(d.UI, orbit, true)
	d.UI.KeyDown(KeySpace, false)
	d.UI.KeyDown(KeyUp, false)
	assertMotionStudyOrder(t, d, "orbit", "helix", "wave", "wails")
	d.UI.KeyDown(KeyUp, false)
	assertMotionStudyOrder(t, d, "orbit", "helix", "wave", "wails")
	d.UI.KeyDown(KeyEnter, false)
	assertMotionStudyOrder(t, d, "orbit", "helix", "wave", "wails")
	if _, active := d.UI.DragState(); active || orbit.Opacity != nil {
		t.Fatal("Enter retained the keyboard drag or a faded source")
	}
	if d.UI.Focused() != orbit.ID || d.Field != before {
		t.Fatal("keyboard reordering changed focus or selected another study")
	}
}

func TestMotionStudyDragClampsGhostToVisibleSidebar(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	w := byID(d.UI, "motion-orbit")
	if w.DragBounds == nil || w.DragPaint == nil {
		t.Fatal("study does not provide a full-card preview")
	}
	b := worldBounds(d.UI, w)
	d.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	view := scrollViewport(d.UI, byID(d.UI, "motion-studies"))
	body := scrollViewport(d.UI, byID(d.UI, "motion-body"))
	for _, p := range [][2]float64{{-100, -100}, {2000, 400}, {2000, 2000}, {view.X + view.W/2, view.Y + view.H/2}} {
		d.UI.PointerMove(p[0], p[1])
		event, active := d.UI.DragState()
		if !active {
			t.Fatal("moving beyond the sidebar lost drag capture")
		}
		ghost := w.DragBounds(event)
		if ghost.W != b.W || ghost.H != b.H || ghost.X != b.X {
			t.Fatalf("ghost is not a column-aligned full card: %+v, original=%+v", ghost, b)
		}
		if ghost.X < view.X || ghost.X+ghost.W > view.X+view.W || ghost.Y < max(view.Y, body.Y) || ghost.Y+ghost.H > min(view.Y+view.H, body.Y+body.H) {
			t.Fatalf("ghost escaped the visible sidebar: ghost=%+v sidebar=%+v body=%+v", ghost, view, body)
		}
	}
	d.UI.CancelPointer()
}

func TestMotionStudyDragResizeToNarrowCancelsAndRollsBack(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	w := byID(d.UI, "motion-wave")
	source := worldBounds(d.UI, w)
	first, _ := d.UI.Bounds("motion-helix")
	d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
	d.UI.PointerMove(first.X+first.W/2, first.Y+8)
	assertMotionStudyOrder(t, d, "wave", "helix", "orbit", "wails")
	if err := d.Layout(Rect{W: 420, H: 780}); err != nil {
		t.Fatal(err)
	}
	if _, active := d.UI.DragState(); active || w.Opacity != nil {
		t.Fatal("hidden sidebar retained an active drag or faded source")
	}
	if err := d.Layout(Rect{W: 1360, H: 900}); err != nil {
		t.Fatal(err)
	}
	assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
}

func TestMotionStudyDragThroughScrolledSidebar(t *testing.T) {
	d := motionDemoFixture(t, 1360, 660)
	studies := byID(d.UI, "motion-studies")
	view := scrollViewport(d.UI, studies)
	_, extent := scrollExtent(d.UI, studies)
	d.UI.Wheel(view.X+view.W/2, view.Y+80, 0, extent)
	d.UI.StepScroll(1)
	w := byID(d.UI, "motion-wails")
	source := worldBounds(d.UI, w)
	x, y := source.X+source.W/2, source.Y+source.H/2
	if !pointVisible(d.UI, w, x, y) || studies.ScrollY <= 0 {
		t.Fatal("scrolled Wails card is not reachable")
	}
	d.UI.PointerDown(x, y)
	// Follow real pointer updates at the upper scrolling edge until the first
	// slot is visible. Advancing the drag's clock avoids wall-clock sleeps.
	y = view.Y + 2
	d.UI.PointerMove(x, y)
	for i := 0; i < 30 && studies.ScrollY > 0; i++ {
		time.Sleep(50 * time.Millisecond)
		d.UI.PointerMove(x, y)
	}
	if studies.ScrollY != 0 {
		t.Fatalf("dragging to the top did not scroll the sidebar: offset=%g", studies.ScrollY)
	}
	first, _ := d.UI.Bounds("motion-helix")
	d.UI.PointerMove(x, first.Y+8)
	d.UI.PointerUp(x, first.Y+8)
	assertMotionStudyOrder(t, d, "wails", "helix", "orbit", "wave")
	if d.Field.Shape != "helix" {
		t.Fatal("reordering a scrolled card selected it")
	}
}

func TestMotionStudyDragFirstToLastInShortWindow(t *testing.T) {
	d := motionDemoFixture(t, 1360, 660)
	before := d.Field
	studies := byID(d.UI, "motion-studies")
	view := scrollViewport(d.UI, studies)
	source, _ := d.UI.Bounds("motion-helix")
	x, y := source.X+source.W/2, view.Y+view.H-2
	d.UI.PointerDown(x, source.Y+source.H/2)
	d.UI.PointerMove(x, y)
	for i := 0; i < 40; i++ {
		if _, active := d.UI.DragState(); !active {
			t.Fatal("edge scrolling lost the study drag")
		}
		time.Sleep(50 * time.Millisecond)
		d.UI.PointerMove(x, y)
	}
	if studies.ScrollY <= 0 {
		t.Fatal("dragging at the visible bottom edge did not scroll the library")
	}
	assertMotionStudyOrder(t, d, "orbit", "wave", "wails", "helix")
	d.UI.PointerUp(x, y)
	assertMotionStudyOrder(t, d, "orbit", "wave", "wails", "helix")
	if d.Field != before {
		t.Fatal("edge-scrolled reorder changed the selected simulation")
	}
}
