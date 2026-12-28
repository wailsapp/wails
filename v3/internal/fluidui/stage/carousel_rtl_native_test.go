package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"os"
	"slices"
	"testing"
)

func TestCarouselRTLNativeControlsKeysAndSwipe(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		f.owner.Direction = fluidui.RightToLeft
		f.resize(t, 320, 320)
		if !f.vertical && f.slides[0].Bounds.X != 168 {
			t.Fatalf("RTL first half-slide must start at right edge: got=%+v wantX=168", f.slides[0].Bounds)
		}
		checkCarouselRTLNativeControls(t, f)
		app := f.game.UI
		if !app.FocusWidget("carousel") {
			t.Fatal("carousel cannot receive navigation keys")
		}
		next, previous := fluidui.KeyLeft, fluidui.KeyRight
		if f.vertical {
			next, previous = fluidui.KeyDown, fluidui.KeyUp
		}
		app.KeyDown(next, false)
		if f.owner.Carousel.Index != 1 {
			t.Fatal("directional next key did not advance")
		}
		app.KeyDown(previous, false)
		if f.owner.Carousel.Index != 0 {
			t.Fatal("directional previous key did not return")
		}
		button, _ := app.Bounds("carousel::next")
		carouselDragNativePointer(t, f, "down", button.X+16, button.Y+16)
		carouselDragNativePointer(t, f, "up", button.X+16, button.Y+16)
		if f.owner.Carousel.Index != 1 {
			t.Fatal("mirrored next control did not advance")
		}
		delta := 70.
		if f.vertical {
			delta = -70
		}
		runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Main: 160, Cross: 40, Delta: delta, ReleaseAfter: 8})
		if f.owner.Carousel.Index != 2 {
			t.Fatalf("directional forward swipe did not advance: index=%d", f.owner.Carousel.Index)
		}
	})
}

func checkCarouselRTLNativeControls(t *testing.T, f *carouselSizingNativeFixture) {
	t.Helper()
	owner, _ := f.game.UI.Bounds("carousel")
	previous, _ := f.game.UI.Bounds("carousel::previous")
	next, _ := f.game.UI.Bounds("carousel::next")
	if f.vertical {
		if previous.Y-owner.Y != -48 || next.Y-owner.Y != 336 {
			t.Fatal("vertical control placement changed under RTL")
		}
	} else if previous.X-owner.X != 336 || next.X-owner.X != -48 {
		t.Fatalf("horizontal RTL controls were not mirrored: owner=%+v previous=%+v next=%+v", owner, previous, next)
	}
}

func TestCarouselRTLNativeVisibleNeighborButton(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		f.owner.Direction = fluidui.RightToLeft
		f.resize(t, 320, 320)
		button, _ := f.game.UI.Bounds("1-button")
		x, y := button.X+button.W/2, button.Y+button.H/2
		carouselDragNativePointer(t, f, "down", x, y)
		carouselDragNativePointer(t, f, "up", x, y)
		if len(f.clicked) != 1 || f.clicked[0] != 1 {
			t.Fatalf("visible RTL neighbor button did not activate: %v", f.clicked)
		}
	})
}

func carouselRTLNativeScope(t *testing.T, f *carouselSizingNativeFixture) *fluidui.Widget {
	t.Helper()
	scope := &fluidui.Widget{ID: "direction-scope", Parent: "root", Kind: fluidui.FlexKind, Direction: fluidui.RightToLeft,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := f.game.UI.Add(scope); err != nil {
		t.Fatal(err)
	}
	f.owner.Parent, f.owner.Direction = scope.ID, ""
	f.resize(t, 320, 320)
	return scope
}

func TestCarouselRTLNativeInheritanceAndOverride(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		scope := carouselRTLNativeScope(t, f)
		if !f.vertical && f.slides[0].Bounds.X != 168 {
			t.Fatal("carousel did not inherit its ancestor's RTL direction")
		}
		f.owner.Direction = fluidui.LeftToRight
		f.resize(t, 320, 320)
		if f.slides[0].Bounds.X != 0 || f.slides[0].Bounds.Y != 0 {
			t.Fatal("local LTR override did not restore its first slide")
		}
		prepareCarouselMotionNative(t, f)
		if err := f.game.UI.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 1, 6)
		before := carouselMotionNativeOffset(f)
		scope.Direction = fluidui.LeftToRight
		carouselMotionNativeStep(t, f, 6)
		if carouselMotionNativeOffset(f) != before {
			t.Fatal("overridden ancestor direction interrupted unchanged motion")
		}
		carouselMotionNativeStep(t, f, 7)
		if got := carouselMotionNativeOffset(f); got >= before || got <= -336 {
			t.Fatal("local LTR trajectory did not continue after ancestor change")
		}
		carouselMotionNativeAdvance(t, f, 8, 300)
		carouselMotionNativeCheckRest(t, f, -336, 301)
	})
}

func TestCarouselRTLNativeDirectionChangeMotion(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		scope := carouselRTLNativeScope(t, f)
		prepareCarouselMotionNative(t, f)
		if err := f.game.UI.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 1, 6)
		before := carouselMotionNativeOffset(f)
		if math.Abs(before) == 0 || math.Abs(before) >= 336 {
			t.Fatalf("fixture did not reach intermediate motion: %g", before)
		}
		scope.Direction = fluidui.LeftToRight
		if !carouselMotionNativeStep(t, f, 7) {
			t.Fatal("direction change or continuing vertical motion failed to repaint")
		}
		if f.vertical {
			if got := carouselMotionNativeOffset(f); got >= before || got <= -336 {
				t.Fatal("direction change cancelled unchanged vertical motion")
			}
		} else {
			carouselMotionNativeCheckRest(t, f, -336, 8)
		}
		carouselMotionNativeAdvance(t, f, 9, 300)
		carouselMotionNativeCheckRest(t, f, -336, 301)
	})
}

func TestCarouselRTLNativeDirectionChangeDrag(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		scope := carouselRTLNativeScope(t, f)
		prepareCarouselMotionNative(t, f)
		x, y := carouselDragNativePoint(f, 160, 160)
		carouselDragNativePointer(t, f, "down", x, y)
		carouselMotionNativeAdvance(t, f, 1, 3)
		delta := 70.
		if f.vertical {
			delta = -70
		}
		x, y = carouselDragNativePoint(f, 160+delta, 160)
		carouselDragNativePointer(t, f, "move", x, y)
		carouselMotionNativeAdvance(t, f, 4, 6)
		if carouselMotionNativeOffset(f) == 0 {
			t.Fatal("direction-change fixture did not begin an active button swipe")
		}
		scope.Direction = fluidui.LeftToRight
		carouselMotionNativeStep(t, f, 7)
		carouselDragNativePointer(t, f, "up", x, y)
		want := 0
		if f.vertical {
			want = 1
		}
		if f.owner.Carousel.Index != want || len(f.clicked) != 0 {
			t.Fatalf("direction change mishandled held swipe: index=%d want=%d clicks=%v", f.owner.Carousel.Index, want, f.clicked)
		}
		carouselMotionNativeAdvance(t, f, 8, 300)
		carouselMotionNativeCheckRest(t, f, -float64(want)*336, 301)
	})
}

func TestCarouselRTLNativeInputClippingFocusAndResize(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) { checkCarouselRTLNativeInput(t, f) })
}

func checkCarouselRTLNativeInput(t *testing.T, f *carouselSizingNativeFixture) {
	t.Helper()
	f.owner.Direction = fluidui.RightToLeft
	prepareCarouselMotionNative(t, f)
	f.owner.Carousel.ReducedMotion = true
	app := f.game.UI
	field := &fluidui.Widget{ID: "rtl-editor", Parent: "0", Kind: fluidui.InputKind, Text: "abc",
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(304), Top: fluidui.Px(8), Width: fluidui.Px(80), Height: fluidui.Px(32)}}
	if f.vertical {
		field.Flex.Left, field.Flex.Top, field.Flex.Height = fluidui.Px(8), fluidui.Px(304), fluidui.Px(80)
	} else {
		// RTL swaps logical insets; keep this clipping fixture at physical left 304.
		field.Flex.Left, field.Flex.Right = fluidui.Length{}, fluidui.Px(304)
	}
	if err := app.Add(field); err != nil {
		t.Fatal(err)
	}
	f.resize(t, 320, 320)
	bounds, _ := app.Bounds(field.ID)
	x, y := bounds.X+40, bounds.Y+8
	if f.vertical {
		x, y = bounds.X+8, bounds.Y+40
	}
	carouselDragNativePointer(t, f, "down", x, y)
	carouselDragNativePointer(t, f, "up", x, y)
	if carouselFocusNativeID(app) == field.ID {
		t.Fatal("input overflow outside RTL carousel accepted pointer focus")
	}
	carouselDragNativePointer(t, f, "down", bounds.X+4, bounds.Y+4)
	carouselDragNativePointer(t, f, "up", bounds.X+4, bounds.Y+4)
	if carouselFocusNativeID(app) != field.ID {
		t.Fatal("visible part of clipped input rejected pointer focus")
	}
	app.KeyDown(fluidui.KeyEnd, false)
	app.KeyDown(fluidui.KeyLeft, false)
	app.TextInput("!")
	if field.Text != "ab!c" || f.owner.Carousel.Index != 0 {
		t.Fatalf("carousel direction stole text editing keys: text=%q index=%d", field.Text, f.owner.Carousel.Index)
	}
	if !app.FocusWidget("4-button") {
		t.Fatal("offscreen RTL slide failed to reveal on explicit focus")
	}
	visible, err := app.CarouselSlidesInView("carousel")
	if err != nil || f.owner.Carousel.Index != 4 || !slices.Contains(visible, "4") {
		t.Fatalf("focused RTL slide remained clipped: index=%d visible=%v err=%v", f.owner.Carousel.Index, visible, err)
	}
	old := f.game.GPUFrame()
	f.scale, f.game.RenderScale = 3-f.scale, 3-f.scale
	f.resize(t, 264, 264)
	if old == f.game.GPUFrame() || f.owner.Direction != fluidui.RightToLeft || f.owner.Carousel.Index != 4 || carouselFocusNativeID(app) != "4-button" || field.Text != "ab!c" {
		t.Fatal("native target replacement lost direction, focused snap or retained edit")
	}
}

func carouselRTLNativeSizing(t *testing.T) map[string]carouselSizingNativeCase {
	t.Helper()
	var cases []carouselSizingNativeCase
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-rtl-sizing.json", &cases)
	if len(cases) != 12 {
		t.Fatalf("expected 12 RTL sizing cases, got %d", len(cases))
	}
	byName := make(map[string]carouselSizingNativeCase)
	for _, tc := range cases {
		if _, exists := byName[tc.Name]; exists {
			t.Fatalf("duplicate RTL case %s", tc.Name)
		}
		byName[tc.Name] = tc
	}
	return byName
}

func carouselRTLNativeExpected(t *testing.T, name string, count int) map[string]carouselSizingNativeExpected {
	t.Helper()
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native RTL carousel paths")
	}
	var rows []carouselSizingNativeExpected
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-rtl-"+name+"-browser.json", &rows)
	if len(rows) != count {
		t.Fatalf("expected %d RTL %s rows, got %d", count, name, len(rows))
	}
	byState := make(map[string]carouselSizingNativeExpected)
	for _, row := range rows {
		key := fmt.Sprintf("%s/%s/%d", row.Name, row.Theme, row.Step)
		if _, exists := byState[key]; exists {
			t.Fatalf("duplicate RTL browser sample %s", key)
		}
		byState[key] = row
	}
	return byState
}

func runCarouselRTLNativeCase(t *testing.T, tc carouselSizingNativeCase, check func(*testing.T, *carouselSizingNativeFixture)) {
	t.Helper()
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("%s/dark-%t/%gx", tc.Name, theme.Dark, scale), func(t *testing.T) {
				f := newCarouselSizingNativeFixture(t, theme, scale, tc.Vertical)
				f.owner.Direction = fluidui.RightToLeft
				f.configure(t, tc)
				f.resize(t, tc.Width, tc.Height)
				check(t, f)
			})
		}
	}
}

func TestCarouselRTLNativeSizingBrowserPaths(t *testing.T) {
	expected := carouselRTLNativeExpected(t, "sizing", 120)
	for _, tc := range carouselRTLNativeSizing(t) {
		runCarouselRTLNativeCase(t, tc, func(t *testing.T, f *carouselSizingNativeFixture) { f.checkActions(t, tc, expected) })
	}
}

func TestCarouselRTLNativeMotionBrowserPaths(t *testing.T) {
	expected := carouselRTLNativeExpected(t, "motion", 288)
	var paths []carouselMotionNativeCase
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-rtl-motion.json", &paths)
	cases := carouselRTLNativeSizing(t)
	if len(paths) != 6 {
		t.Fatalf("expected 6 RTL motion paths, got %d", len(paths))
	}
	for _, path := range paths {
		tc, ok := cases[path.Name]
		if !ok {
			t.Fatalf("unknown RTL motion case %q", path.Name)
		}
		runCarouselRTLNativeCase(t, tc, func(t *testing.T, f *carouselSizingNativeFixture) {
			f.owner.Carousel.ReducedMotion = false
			checkCarouselMotionNativePath(t, f, path, expected)
		})
	}
}

func TestCarouselRTLNativeDragBrowserPaths(t *testing.T) {
	expected := carouselRTLNativeExpected(t, "drag", 38)
	var paths []carouselDragNativeCase
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-rtl-drag.json", &paths)
	cases := carouselRTLNativeSizing(t)
	if len(paths) != 1 {
		t.Fatalf("expected one RTL drag path, got %d", len(paths))
	}
	for _, path := range paths {
		tc, ok := cases[path.Case]
		if !ok {
			t.Fatalf("unknown RTL drag sizing case %q", path.Case)
		}
		runCarouselRTLNativeCase(t, tc, func(t *testing.T, f *carouselSizingNativeFixture) {
			f.owner.Carousel.ReducedMotion = false
			checkCarouselDragNativePath(t, f, path, expected)
		})
	}
}
