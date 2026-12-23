package fluidui

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

type carouselMotionAction struct {
	Frame, Index int
	Kind         string
	X, Y         float64
}
type carouselMotionFixture struct {
	Name, Case string
	Frames     int
	Actions    []carouselMotionAction
	Samples    []int
}
type carouselMotionResult struct {
	carouselSizingResult
	Offset float64
}

func carouselMotionActionForTest(t *testing.T, ui *UI, action carouselMotionAction) {
	t.Helper()
	var err error
	switch action.Kind {
	case "next":
		err = ui.CarouselNext("carousel")
	case "previous":
		err = ui.CarouselPrevious("carousel")
	case "scroll":
		err = ui.ScrollCarouselTo("carousel", action.Index)
	case "jump":
		err = ui.SetCarouselIndex("carousel", action.Index)
	case "down":
		ui.PointerDown(action.X, action.Y)
	case "move":
		ui.PointerMove(action.X, action.Y)
	case "up":
		ui.PointerUp(action.X, action.Y)
	default:
		t.Fatalf("unknown motion action %q", action.Kind)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestCarouselMotionBrowserReference(t *testing.T) {
	testCarouselMotionReference(t, "carousel-motion", false)
}

func TestCarouselDragBrowserReference(t *testing.T) {
	testCarouselMotionReference(t, "carousel-drag", true)
}

func testCarouselMotionReference(t *testing.T, name string, pointerFirst bool) {
	t.Helper()
	var sizing []carouselSizingFixture
	var fixtures []carouselMotionFixture
	var results []carouselMotionResult
	sizingName := "carousel-sizing"
	if strings.HasPrefix(name, "carousel-rtl-") {
		sizingName = "carousel-rtl-sizing"
	}
	readCarouselSizing(t, "testdata/"+sizingName+".json", &sizing)
	readCarouselSizing(t, "testdata/"+name+".json", &fixtures)
	readCarouselSizing(t, "testdata/"+name+"-browser.json", &results)
	byName := map[string]carouselSizingFixture{}
	for _, f := range sizing {
		byName[f.Name] = f
	}
	byState := map[string]carouselMotionResult{}
	for _, r := range results {
		key := fmt.Sprintf("%s/%s/%d", r.Name, r.Theme, r.Step)
		if _, exists := byState[key]; exists {
			t.Fatalf("duplicate state %s", key)
		}
		byState[key] = r
	}
	for _, f := range fixtures {
		name := f.Case
		if name == "" {
			name = f.Name
		}
		for _, theme := range []string{"light", "dark"} {
			t.Run(f.Name+"/"+theme, func(t *testing.T) { checkCarouselMotionPath(t, f, byName[name], theme, byState, pointerFirst) })
		}
	}
	if len(byState) != 0 {
		t.Fatalf("%d unmatched states", len(byState))
	}
}

func checkCarouselMotionPath(t *testing.T, f carouselMotionFixture, sizing carouselSizingFixture, theme string, results map[string]carouselMotionResult, pointerFirst bool) {
	t.Helper()
	if sizing.Name == "" {
		t.Fatal("missing sizing fixture")
	}
	ui := carouselSizingUI(t, sizing)
	carouselSizingStep(t, ui, carouselSizingAction{})
	w := ui.byID["carousel"]
	w.Carousel.ReducedMotion = false
	samples := map[int]bool{}
	for _, frame := range f.Samples {
		samples[frame] = true
	}
	for frame := 0; frame <= f.Frames; frame++ {
		stepCarouselMotionFixture(t, ui, frame, f.Actions, pointerFirst)
		if !samples[frame] {
			continue
		}
		key := fmt.Sprintf("%s/%s/%d", f.Name, theme, frame)
		want, ok := results[key]
		if !ok {
			t.Fatalf("missing state %s", key)
		}
		delete(results, key)
		t.Run(fmt.Sprint(frame), func(t *testing.T) {
			checkCarouselSizingResult(t, ui, want.carouselSizingResult)
			if offset := ui.carouselOffset(w, ui.carouselGeometry(w)); math.Abs(offset-want.Offset) > .0011 {
				if m := w.carouselMotion; m != nil {
					t.Logf("location=%g target=%g velocity=%g duration=%g dragging=%v", m.location, m.target, m.velocity, m.duration, ui.carouselDrag != nil)
				}
				t.Fatalf("track offset=%g browser=%g", offset, want.Offset)
			}
		})
	}
}

func stepCarouselMotionFixture(t *testing.T, ui *UI, frame int, actions []carouselMotionAction, pointerFirst bool) {
	t.Helper()
	if pointerFirst {
		ui.AnimationTime = float64(frame) / 60
		ui.StepEffects()
	}
	for _, action := range actions {
		if action.Frame == frame {
			carouselMotionActionForTest(t, ui, action)
		}
	}
	if frame > 0 && !pointerFirst {
		ui.AnimationTime = float64(frame) / 60
		ui.StepEffects()
	}
}
