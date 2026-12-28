package gallery

import (
	"fmt"
	"math"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func motionDemoFixture(t *testing.T, width, height float64) *MotionDemo {
	t.Helper()
	d, err := NewMotionDemo(NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Layout(Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	return d
}

func motionClick(t *testing.T, d *MotionDemo, id string) {
	t.Helper()
	w := byID(d.UI, id)
	b, ok := d.UI.Bounds(id)
	x, y := b.X+b.W/2, b.Y+b.H/2
	if !ok || !available(d.UI, w) || !pointVisible(d.UI, w, x, y) {
		t.Fatalf("%s is not reachable at %+v", id, b)
	}
	d.UI.PointerDown(x, y)
	d.UI.PointerUp(x, y)
}

func TestMotionDemoTransportPauseSeekResume(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	if d.Advance(10) || !d.Advance(10.5) || d.Field.Time != 2.5 {
		t.Fatalf("initial playback clock: %v", d.Field.Time)
	}
	motionClick(t, d, "motion-play")
	if d.Playing || byID(d.UI, "motion-play").Text != "Play" {
		t.Fatal("Pause button did not pause playback")
	}
	if d.Advance(35) || d.Field.Time != 2.5 {
		t.Fatal("paused clock changed the visible frame")
	}
	seek, _ := d.UI.Bounds("motion-seek")
	d.UI.PointerDown(seek.X+seek.W*.7, seek.Y+seek.H/2)
	d.UI.PointerUp(seek.X+seek.W*.7, seek.Y+seek.H/2)
	at := d.Field.Time
	if d.Playing || at <= 10 || at >= 18 || at != byID(d.UI, "motion-seek").Value {
		t.Fatalf("timeline failed to scrub to a paused exact frame: playing=%v time=%v", d.Playing, at)
	}
	if d.Advance(50) || d.Field.Time != at {
		t.Fatal("scrubbed frame changed while paused")
	}
	motionClick(t, d, "motion-play")
	if !d.Playing || !d.Advance(50.25) || math.Abs(d.Field.Time-(at+.25)) > 1e-9 {
		t.Fatalf("resuming jumped after paused elapsed time: %v -> %v", at, d.Field.Time)
	}
	motionClick(t, d, "motion-rewind")
	if d.Field.Time != 0 || !d.Playing || byID(d.UI, "motion-seek").Value != 0 {
		t.Fatal("Restart failed to rewind while preserving playback")
	}
}

func TestMotionDemoClockValidationAndLoop(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	d.Seek(19.75)
	d.Speed = 2
	d.Advance(100)
	if !d.Advance(100.5) || d.Field.Time != .75 {
		t.Fatalf("speed-adjusted loop time=%v", d.Field.Time)
	}
	for _, invalid := range []float64{99, -1, math.NaN(), math.Inf(1)} {
		if d.Advance(invalid) || d.Field.Time != .75 {
			t.Fatalf("invalid or backwards clock %v mutated playback", invalid)
		}
	}
	if !d.Advance(100.75) || d.Field.Time != 1.25 {
		t.Fatal("invalid clock sample changed the next elapsed delta")
	}
	d.Seek(math.NaN())
	if d.Field.Time != 1.25 {
		t.Fatal("non-finite seek changed playback")
	}
	d.Seek(-100)
	if d.Field.Time != 0 {
		t.Fatal("negative seek did not clamp to start")
	}
	d.Seek(100)
	if d.Field.Time != 20 {
		t.Fatal("seek beyond duration did not clamp to end")
	}
}

func TestMotionDemoSlidersChangeSimulation(t *testing.T) {
	for _, id := range []string{"spread", "twist", "density", "rotation", "tilt", "speed"} {
		t.Run(id, func(t *testing.T) {
			d := motionDemoFixture(t, 1360, 900)
			before := d.Field
			w := byID(d.UI, "motion-"+id)
			focusWidget(d.UI, w, true)
			d.UI.KeyDown(KeyEnd, false)
			if w.Value != w.Max {
				t.Fatal("End failed to set the slider to its maximum")
			}
			var actual float64
			switch id {
			case "spread":
				actual = d.Field.Spread
			case "twist":
				actual = d.Field.Twist
			case "density":
				actual = float64(d.Field.Count)
			case "rotation":
				actual = d.Field.Rotation * 180 / math.Pi
			case "tilt":
				actual = d.Field.Tilt * 180 / math.Pi
			case "speed":
				actual = d.Speed
			}
			if math.Abs(actual-w.Value) > 1e-9 {
				t.Fatalf("slider value=%v differs from simulation value=%v", w.Value, actual)
			}
			if id == "speed" {
				d.Advance(0)
				d.Advance(.5)
				if math.Abs(d.Field.Time-(before.Time+.5*d.Speed)) > 1e-9 {
					t.Fatal("speed control did not change simulation playback")
				}
			} else {
				if before == d.Field {
					t.Fatal("parameter control did not alter rendered particle geometry")
				}
			}
		})
	}
}

func TestMotionDemoThemeAndResetPreserveStudyAndPlayhead(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	if err := d.SetShape("wails"); err != nil {
		t.Fatal(err)
	}
	assertMotionWhiteLogo(t, d.Field)
	d.Seek(7)
	d.SetPlaying(false)
	d.Advance(0)
	paused := d.Field
	if d.Advance(5) || paused != d.Field {
		t.Fatal("paused logo particles continued to move")
	}
	for _, id := range []string{"spread", "twist", "density", "rotation", "tilt", "speed"} {
		focusWidget(d.UI, byID(d.UI, "motion-"+id), true)
		d.UI.KeyDown(KeyEnd, false)
	}
	for _, id := range []string{"grid", "trails"} {
		focusWidget(d.UI, byID(d.UI, "motion-"+id), true)
		d.UI.KeyDown(KeySpace, false)
	}
	if d.Field.Grid || d.Field.Trails {
		t.Fatal("display switches did not change the scene")
	}
	before := d.Field
	motionClick(t, d, "motion-theme")
	if d.Theme.Dark || d.Field != before || byID(d.UI, "motion-theme").Text != "Dark mode" {
		t.Fatal("theme toggle changed the scene or failed to update its label")
	}
	assertMotionWhiteLogo(t, d.Field)
	motionClick(t, d, "motion-theme")
	if !d.Theme.Dark || d.Field != before || byID(d.UI, "motion-theme").Text != "Light mode" {
		t.Fatal("dark theme restoration failed")
	}
	assertMotionWhiteLogo(t, d.Field)
	focusWidget(d.UI, byID(d.UI, "motion-reset"), true)
	motionClick(t, d, "motion-reset")
	want := MotionField{Shape: "wails", Time: 7, Spread: 1, Twist: 1, Count: 12000, Grid: true, Trails: true}
	if d.Field != want || d.Speed != 1 || d.Playing {
		t.Fatalf("reset failed to preserve study, time and transport: field=%+v speed=%v playing=%v", d.Field, d.Speed, d.Playing)
	}
	if byID(d.UI, "motion-shape").Choice != "wails" || byID(d.UI, "motion-seek").Value != 7 || !byID(d.UI, "motion-grid").Checked || !byID(d.UI, "motion-trails").Checked {
		t.Fatal("reset left stale control values")
	}
	assertMotionWhiteLogo(t, d.Field)
	light, err := NewMotionDemo(NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if byID(light.UI, "motion-theme").Text != "Dark mode" {
		t.Fatal("initial light theme offers the wrong theme action")
	}
}

func TestMotionDemoDensityFollowsStudyWithoutResettingEdits(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	density := byID(d.UI, "motion-density")
	if d.Field.Count != 1800 || density.Value != 1800 || density.Min != 300 || density.Max != 3000 || density.Step != 100 {
		t.Fatal("initial sculpture density is outside its intended range")
	}
	motionClick(t, d, "motion-wails")
	if d.Field.Count != 12000 || density.Value != 12000 || density.Min != 3000 || density.Max != 16000 || density.Step != 1000 {
		t.Fatalf("logo selection did not expose its denser particle range: field=%d slider=%g [%g,%g] step=%g", d.Field.Count, density.Value, density.Min, density.Max, density.Step)
	}
	focusWidget(d.UI, density, true)
	d.UI.KeyDown(KeyHome, false)
	d.UI.KeyDown(KeyRight, false)
	if d.Field.Count != 4000 || density.Value != 4000 {
		t.Fatal("logo density did not adjust by 1000 from its minimum")
	}
	motionClick(t, d, "motion-wails")
	if d.Field.Count != 4000 || density.Value != 4000 {
		t.Fatal("selecting the current logo discarded the edited density")
	}
	focusWidget(d.UI, density, true)
	d.UI.KeyDown(KeyEnd, false)
	if d.Field.Count != 16000 {
		t.Fatal("maximum logo density was truncated before rendering")
	}
	motionClick(t, d, "motion-orbit")
	if d.Field.Count != 1800 || density.Value != 1800 || density.Min != 300 || density.Max != 3000 || density.Step != 100 {
		t.Fatal("leaving the dense logo retained an excessive sculpture density")
	}
	motionClick(t, d, "motion-wails")
	focusWidget(d.UI, density, true)
	d.UI.KeyDown(KeyHome, false)
	motionClick(t, d, "motion-wails")
	if d.Field.Count != 3000 {
		t.Fatal("selecting the current logo reset its minimum density")
	}
	motionClick(t, d, "motion-wave")
	if d.Field.Count != 3000 || density.Value != 3000 {
		t.Fatal("leaving the logo discarded a density supported by the next study")
	}
}

func TestMotionDemoStudySelectionByPointerKeyboardAndNarrowSelect(t *testing.T) {
	d := motionDemoFixture(t, 1360, 900)
	motionClick(t, d, "motion-orbit")
	if d.Field.Shape != "orbit" {
		t.Fatal("clicking a study did not select it")
	}
	focusWidget(d.UI, byID(d.UI, "motion-wave"), true)
	d.UI.KeyDown(KeyEnter, false)
	if d.Field.Shape != "wave" {
		t.Fatal("Enter failed to select focused study")
	}
	motionClick(t, d, "motion-wails")
	if d.Field.Shape != "wails" {
		t.Fatal("clicking the logo card failed to select Wails")
	}
	motionClick(t, d, "motion-orbit")
	focusWidget(d.UI, byID(d.UI, "motion-wails"), true)
	d.UI.KeyDown(KeyEnter, false)
	if d.Field.Shape != "wails" {
		t.Fatal("Enter failed to select the logo card")
	}
	if err := d.Layout(Rect{W: 360, H: 780}); err != nil {
		t.Fatal(err)
	}
	shape := byID(d.UI, "motion-shape")
	if shape.Hidden || !byID(d.UI, "motion-studies").Hidden {
		t.Fatal("narrow layout failed to expose the compact study selector")
	}
	focusWidget(d.UI, shape, true)
	d.UI.KeyDown(KeySpace, false)
	if !d.UI.SelectOpen("motion-shape") {
		t.Fatal("narrow study selector did not open")
	}
	d.UI.KeyDown(KeyHome, false)
	d.UI.KeyDown(KeyEnter, false)
	if d.Field.Shape != "helix" || shape.Choice != "helix" || d.UI.SelectOpen("motion-shape") {
		t.Fatal("narrow selector did not commit the study")
	}
	d.UI.KeyDown(KeySpace, false)
	d.UI.KeyDown(KeyEnd, false)
	d.UI.KeyDown(KeyEnter, false)
	if d.Field.Shape != "wails" || shape.Choice != "wails" || d.UI.SelectOpen("motion-shape") {
		t.Fatal("narrow selector did not expose and select the fourth study")
	}
	before := d.Field
	if err := d.SetShape("missing"); err == nil || d.Field != before {
		t.Fatal("unknown study was accepted or changed the scene")
	}
}

func TestMotionDemoStudyDragDropAndCancellationRestoreOpacity(t *testing.T) {
	for _, finish := range []string{"drop", "escape", "focus loss", "canvas"} {
		t.Run(finish, func(t *testing.T) {
			d := motionDemoFixture(t, 1360, 900)
			d.Seek(8.25)
			d.Field.Spread = 1.23
			before, playing, speed := d.Field, d.Playing, d.Speed
			w := byID(d.UI, "motion-wails")
			source, _ := d.UI.Bounds(w.ID)
			target, _ := d.UI.Bounds("motion-helix")
			x, y := target.X+target.W/2, target.Y+8
			d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
			d.UI.PointerMove(x, y)
			drag, active := d.UI.DragState()
			if !active || !drag.Accepted || drag.Data != "wails" || w.Opacity == nil || *w.Opacity >= 1 {
				t.Fatalf("study did not start a translucent sidebar drag: %+v opacity=%v", drag, w.Opacity)
			}
			assertMotionStudyOrder(t, d, "wails", "helix", "orbit", "wave")
			switch finish {
			case "escape":
				d.UI.KeyDown(KeyEscape, false)
			case "focus loss":
				d.UI.CancelPointer()
			case "canvas":
				canvas, _ := d.UI.Bounds("motion-canvas")
				x, y = canvas.X+canvas.W/2, canvas.Y+canvas.H/2
				d.UI.PointerMove(x, y)
				if drag, active := d.UI.DragState(); !active || drag.Accepted || drag.Target != "" {
					t.Fatalf("main canvas accepted a sidebar drag: %+v", drag)
				}
			}
			d.UI.PointerUp(x, y)
			if _, active := d.UI.DragState(); active || w.Opacity != nil {
				t.Fatal("ending a drag retained capture or source transparency")
			}
			if finish == "drop" {
				assertMotionStudyOrder(t, d, "wails", "helix", "orbit", "wave")
			} else {
				assertMotionStudyOrder(t, d, "helix", "orbit", "wave", "wails")
			}
			if d.Field != before || d.Playing != playing || d.Speed != speed {
				t.Fatalf("reordering changed the selected study or transport: %+v", d.Field)
			}
		})
	}
}

func assertMotionWhiteLogo(t *testing.T, field MotionField) {
	t.Helper()
	if field.Shape != "wails" {
		t.Fatalf("logo study is showing %s", field.Shape)
	}
}

func TestMotionDemoFourthStudyReachableByScrollingShortWindow(t *testing.T) {
	d := motionDemoFixture(t, 1360, 660)
	studies := byID(d.UI, "motion-studies")
	view := scrollViewport(d.UI, studies)
	_, extent := scrollExtent(d.UI, studies)
	if extent <= view.H {
		t.Fatal("fourth study has no scrollable library space in a short window")
	}
	d.UI.Wheel(view.X+view.W/2, view.Y+80, 0, extent)
	d.UI.StepScroll(1)
	if studies.ScrollY == 0 {
		t.Fatal("wheel failed to scroll the study cards")
	}
	motionClick(t, d, "motion-wails")
	if d.Field.Shape != "wails" {
		t.Fatal("scrolled logo card did not select Wails")
	}
}

func TestMotionDemoResponsiveWorkspaceAndNarrowInspector(t *testing.T) {
	for _, width := range []float64{360, 420, 1000, 1360} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			d := motionDemoFixture(t, width, 780)
			for _, w := range allWidgets(d.UI) {
				if !available(d.UI, w) {
					continue
				}
				b := worldBounds(d.UI, w)
				if !finite(b.X) || !finite(b.Y) || !finite(b.W) || !finite(b.H) || b.W < 0 || b.H < 0 || b.X < -1e-8 || b.X+b.W > width+1e-8 {
					t.Fatalf("%s overflows viewport horizontally: %+v at width=%v", w.ID, b, width)
				}
			}
			canvas, _ := d.UI.Bounds("motion-canvas")
			if canvas.W < 240 || canvas.H < 240 {
				t.Fatalf("responsive layout collapsed the canvas: %+v", canvas)
			}
			if width >= 1050 {
				return
			}
			body := byID(d.UI, "motion-body")
			view := scrollViewport(d.UI, body)
			_, extent := scrollExtent(d.UI, body)
			if extent <= view.H {
				t.Fatal("stacked workspace is not vertically scrollable")
			}
			d.UI.Wheel(view.X+view.W/2, view.Y+view.H/2, 0, extent)
			d.UI.StepScroll(1)
			if body.ScrollY == 0 {
				t.Fatal("wheel failed to scroll to the inspector")
			}
			motionClick(t, d, "motion-grid")
			if d.Field.Grid {
				t.Fatal("scrolled inspector switch failed to change the scene")
			}
			focusWidget(d.UI, byID(d.UI, "motion-spread"), true)
			spread, _ := d.UI.Bounds("motion-spread")
			if !pointVisible(d.UI, byID(d.UI, "motion-spread"), spread.X+spread.W/2, spread.Y+spread.H/2) {
				t.Fatal("keyboard focus failed to reveal an inspector slider")
			}
			d.UI.KeyDown(KeyEnd, false)
			if d.Field.Spread != byID(d.UI, "motion-spread").Max {
				t.Fatal("focused inspector slider failed to change the scene")
			}
		})
	}
}
