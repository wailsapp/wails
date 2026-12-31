package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"os"
	"testing"
)

// The motion tests submit native GPU frames and inspect logical geometry and
// frame invalidation. They do not read pixels or resize a desktop window.
func prepareCarouselMotionNative(t *testing.T, f *carouselSizingNativeFixture) {
	t.Helper()
	f.game.UI.ReducedMotion, f.owner.Carousel.ReducedMotion = false, false
	for _, slide := range f.slides {
		slide.Flex.Basis = fluidui.Length{}
	}
	f.resize(t, 320, 320)
}

func carouselMotionNativeOffset(f *carouselSizingNativeFixture) float64 {
	if f.vertical {
		return f.slides[0].Bounds.Y
	}
	return f.slides[0].Bounds.X
}

func carouselMotionNativeStep(t *testing.T, f *carouselSizingNativeFixture, frame int) bool {
	t.Helper()
	g := f.game
	before := f.slides[0].Bounds
	g.frames = frame
	g.UI.AnimationTime = float64(frame) / 60
	g.stepAnimations()
	repainted := false
	g.FrameObserver = func(metrics FrameMetrics) { repainted = metrics.Repainted }
	g.Draw(nil)
	first := repainted
	if !first && f.slides[0].Bounds != before {
		t.Fatal("changed carousel geometry reused a stale native frame")
	}
	g.Draw(nil)
	if repainted {
		t.Fatal("duplicate native draw repainted without another animation update")
	}
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
	return first
}

func carouselMotionNativeAdvance(t *testing.T, f *carouselSizingNativeFixture, from, through int) {
	t.Helper()
	for frame := from; frame <= through; frame++ {
		carouselMotionNativeStep(t, f, frame)
	}
}

func carouselMotionNativeCheckRest(t *testing.T, f *carouselSizingNativeFixture, want float64, frame int) {
	t.Helper()
	if got := carouselMotionNativeOffset(f); math.Abs(got-want) > 1e-9 {
		t.Fatalf("settled track=%g, want %g", got, want)
	}
	if carouselMotionNativeStep(t, f, frame) {
		t.Fatal("settled carousel continued invalidating its native frame")
	}
}

func TestCarouselMotionNativeNavigationRetargetAndIdle(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		changes := 0
		f.owner.OnEvent = func(e fluidui.Event) {
			if e.Type == fluidui.Change {
				changes++
			}
		}
		before := f.slides[0].Bounds
		if err := f.game.UI.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		if f.owner.Carousel.Index != 1 || changes != 1 || f.slides[0].Bounds != before {
			t.Fatalf("selection must precede visible motion: index=%d changes=%d first=%+v initial=%+v", f.owner.Carousel.Index, changes, f.slides[0].Bounds, before)
		}
		for frame := 1; frame <= 6; frame++ {
			if !carouselMotionNativeStep(t, f, frame) {
				t.Fatal("active carousel motion did not invalidate the retained frame")
			}
		}
		partial := carouselMotionNativeOffset(f)
		if !(partial < 0 && partial > -336) {
			t.Fatalf("missing intermediate native geometry: %g", partial)
		}
		if err := f.game.UI.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		if carouselMotionNativeOffset(f) != partial || f.owner.Carousel.Index != 2 {
			t.Fatal("retargeting jumped the painted position or lost new selection")
		}
		carouselMotionNativeAdvance(t, f, 7, 12)
		if err := f.game.UI.CarouselPrevious("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 13, 300)
		carouselMotionNativeCheckRest(t, f, -336, 301)
		if changes != 3 || f.owner.Carousel.Index != 1 {
			t.Fatalf("animation emitted duplicate selection events: changes=%d index=%d", changes, f.owner.Carousel.Index)
		}
	})
}

func TestCarouselMotionNativeJumpAndFocusCancel(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		app := f.game.UI
		if err := app.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 1, 6)
		// Selection is already one: an equal-index explicit jump must still
		// discard the remaining trajectory and publish its final geometry.
		if err := app.SetCarouselIndex("carousel", 1); err != nil {
			t.Fatal(err)
		}
		f.game.Invalidate()
		f.game.Draw(nil)
		carouselMotionNativeCheckRest(t, f, -336, 7)
		if err := app.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 8, 13)
		if !app.FocusWidget("2-button") || carouselFocusNativeID(app) != "2-button" {
			t.Fatal("focus could not reveal the selected slide during motion")
		}
		f.game.Invalidate()
		f.game.Draw(nil)
		carouselMotionNativeAdvance(t, f, 14, 30)
		carouselMotionNativeCheckRest(t, f, -672, 31)
		if err := app.CarouselPrevious("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 32, 37)
		// A public focus request must reveal immediately even when this same
		// still-visible button already owns focus during outgoing motion.
		if carouselFocusNativeID(app) != "2-button" || !app.FocusWidget("2-button") {
			t.Fatal("same-ID focus fixture lost its still-visible focused child")
		}
		f.game.Invalidate()
		f.game.Draw(nil)
		carouselMotionNativeCheckRest(t, f, -672, 38)
	})
}

func TestCarouselMotionNativeReducedMotion(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		for i, local := range []bool{false, true} {
			app := f.game.UI
			app.ReducedMotion, f.owner.Carousel.ReducedMotion = false, false
			if err := app.SetCarouselIndex("carousel", 0); err != nil {
				t.Fatal(err)
			}
			if err := app.CarouselNext("carousel"); err != nil {
				t.Fatal(err)
			}
			start := i * 30
			carouselMotionNativeAdvance(t, f, start+1, start+6)
			app.ReducedMotion, f.owner.Carousel.ReducedMotion = !local, local
			if !carouselMotionNativeStep(t, f, start+7) {
				t.Fatal("enabling reduced motion did not paint the final snap")
			}
			carouselMotionNativeCheckRest(t, f, -336, start+8)
			if err := app.CarouselNext("carousel"); err != nil {
				t.Fatal(err)
			}
			if got := carouselMotionNativeOffset(f); got != -672 {
				t.Fatalf("reduced motion started a new trajectory: %g", got)
			}
			f.game.Invalidate()
			f.game.Draw(nil)
			carouselMotionNativeCheckRest(t, f, -672, start+9)
		}
	})
}

func TestCarouselMotionNativeRendererReplacement(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		app := f.game.UI
		field := &fluidui.Widget{ID: "retained-motion", Parent: "1", Kind: fluidui.InputKind, Text: "retained",
			Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(8), Top: fluidui.Px(8), Width: fluidui.Px(80), Height: fluidui.Px(24)}}
		if err := app.Add(field); err != nil {
			t.Fatal(err)
		}
		if err := app.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 1, 6)
		partial, old := carouselMotionNativeOffset(f), f.game.GPUFrame()
		f.scale = 3 - f.scale
		f.game.RenderScale = f.scale
		f.resize(t, 320, 320)
		if f.game.GPUFrame() == old || carouselMotionNativeOffset(f) != partial {
			t.Fatal("density-only replacement lost target replacement or logical trajectory")
		}
		carouselMotionNativeStep(t, f, 7)
		if carouselMotionNativeOffset(f) >= partial {
			t.Fatal("density-only replacement stopped logical motion")
		}
		old = f.game.GPUFrame()
		f.resize(t, 264, 264)
		if f.game.GPUFrame() == old || f.owner.Carousel.Index != 1 {
			t.Fatal("logical resize lost selected index or native target replacement")
		}
		carouselMotionNativeCheckRest(t, f, -280, 8)
		if !app.FocusWidget(field.ID) {
			t.Fatal("retained child lost focusability after motion and reallocation")
		}
		app.KeyDown(fluidui.KeyEnd, false)
		app.TextInput("!")
		if field.Text != "retained!" {
			t.Fatal("renderer replacement detached the retained input")
		}
		f.game.Invalidate()
		f.game.Draw(nil)
	})
}

type carouselMotionNativeAction struct {
	Frame, Index int
	Kind         string
}

type carouselMotionNativeCase struct {
	Name, Case string
	Frames     int
	Actions    []carouselMotionNativeAction
	Samples    []int
}

func TestCarouselMotionNativeBrowserPaths(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native carousel motion paths")
	}
	var sizing []carouselSizingNativeCase
	var paths []carouselMotionNativeCase
	var expected []carouselSizingNativeExpected
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing.json", &sizing)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-motion.json", &paths)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-motion-browser.json", &expected)
	if len(paths) != 14 || len(expected) != 672 {
		t.Fatalf("expected 14 navigation paths and 672 samples, got %d/%d", len(paths), len(expected))
	}
	byCase := make(map[string]carouselSizingNativeCase)
	for _, tc := range sizing {
		byCase[tc.Name] = tc
	}
	byState := make(map[string]carouselSizingNativeExpected)
	for _, row := range expected {
		key := fmt.Sprintf("%s/%s/%d", row.Name, row.Theme, row.Step)
		if _, exists := byState[key]; exists {
			t.Fatalf("duplicate browser sample %s", key)
		}
		byState[key] = row
	}
	for _, path := range paths {
		name := path.Case
		if name == "" {
			name = path.Name
		}
		tc, ok := byCase[name]
		if !ok {
			t.Fatalf("unknown sizing case %q", name)
		}
		checkCarouselMotionNativeDensities(t, path, tc, byState)
	}
}

func checkCarouselMotionNativeDensities(t *testing.T, path carouselMotionNativeCase, tc carouselSizingNativeCase, expected map[string]carouselSizingNativeExpected) {
	t.Helper()
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("%s/dark-%t/%gx", path.Name, theme.Dark, scale), func(t *testing.T) {
				f := newCarouselSizingNativeFixture(t, theme, scale, tc.Vertical)
				f.configure(t, tc)
				f.owner.Carousel.ReducedMotion = false
				f.resize(t, tc.Width, tc.Height)
				checkCarouselMotionNativePath(t, f, path, expected)
			})
		}
	}
}

func checkCarouselMotionNativePath(t *testing.T, f *carouselSizingNativeFixture, path carouselMotionNativeCase, expected map[string]carouselSizingNativeExpected) {
	t.Helper()
	theme := "light"
	if f.game.Renderer.Theme.Dark {
		theme = "dark"
	}
	samples := make(map[int]bool)
	for _, frame := range path.Samples {
		samples[frame] = true
	}
	checked := 0
	for frame := 0; frame <= path.Frames; frame++ {
		for _, action := range path.Actions {
			if action.Frame == frame {
				carouselMotionNativeNavigate(t, f.game.UI, action)
			}
		}
		if frame > 0 {
			carouselMotionNativeStep(t, f, frame)
		} else {
			// The frame-zero API mutation changes control availability even
			// though the track has not moved. Later animation frames must wake
			// the retained renderer through StepEffects without this help.
			f.game.Invalidate()
			f.game.Draw(nil)
		}
		if !samples[frame] {
			continue
		}
		key := fmt.Sprintf("%s/%s/%d", path.Name, theme, frame)
		want, ok := expected[key]
		if !ok {
			t.Fatalf("missing motion sample %s", key)
		}
		t.Run(fmt.Sprint(frame), func(t *testing.T) { f.checkGeometry(t, want) })
		checked++
	}
	if checked != len(path.Samples) {
		t.Fatalf("checked %d of %d motion samples", checked, len(path.Samples))
	}
}

func carouselMotionNativeNavigate(t *testing.T, app *fluidui.UI, action carouselMotionNativeAction) {
	t.Helper()
	var err error
	switch action.Kind {
	case "next":
		err = app.CarouselNext("carousel")
	case "previous":
		err = app.CarouselPrevious("carousel")
	case "scroll":
		err = app.ScrollCarouselTo("carousel", action.Index)
	case "jump":
		err = app.SetCarouselIndex("carousel", action.Index)
	default:
		t.Fatalf("unsupported navigation action %q", action.Kind)
	}
	if err != nil {
		t.Fatal(err)
	}
}
