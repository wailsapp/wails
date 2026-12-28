package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"os"
	"testing"
)

type carouselDragNativeStroke struct {
	Frame, ReleaseAfter int
	Main, Cross, Delta  float64
}

func carouselDragNativePoint(f *carouselSizingNativeFixture, main, cross float64) (float64, float64) {
	bounds, _ := f.game.UI.Bounds("carousel")
	if f.vertical {
		return bounds.X + cross, bounds.Y + main
	}
	return bounds.X + main, bounds.Y + cross
}

func carouselDragNativePointer(t *testing.T, f *carouselSizingNativeFixture, kind string, x, y float64) {
	t.Helper()
	switch kind {
	case "down":
		f.game.UI.PointerDown(x, y)
	case "move":
		f.game.UI.PointerMove(x, y)
	case "up":
		f.game.UI.PointerUp(x, y)
	default:
		t.Fatalf("unknown pointer action %q", kind)
	}
	// Mirror the adapter's invalidation for real pointer input. Ticks without
	// pointer actions use StepEffects and must wake the cached frame themselves.
	f.game.Invalidate()
	f.game.Draw(nil)
	if f.game.layoutError != nil {
		t.Fatal(f.game.layoutError)
	}
}

func runCarouselDragNativeStroke(t *testing.T, f *carouselSizingNativeFixture, stroke carouselDragNativeStroke) float64 {
	t.Helper()
	carouselMotionNativeStep(t, f, stroke.Frame)
	x, y := carouselDragNativePoint(f, stroke.Main, stroke.Cross)
	carouselDragNativePointer(t, f, "down", x, y)
	carouselMotionNativeAdvance(t, f, stroke.Frame+1, stroke.Frame+3)
	x, y = carouselDragNativePoint(f, stroke.Main+stroke.Delta*.4, stroke.Cross)
	carouselDragNativePointer(t, f, "move", x, y)
	carouselMotionNativeAdvance(t, f, stroke.Frame+4, stroke.Frame+6)
	x, y = carouselDragNativePoint(f, stroke.Main+stroke.Delta, stroke.Cross)
	carouselDragNativePointer(t, f, "move", x, y)
	carouselMotionNativeAdvance(t, f, stroke.Frame+7, stroke.Frame+stroke.ReleaseAfter)
	before := carouselMotionNativeOffset(f)
	carouselDragNativePointer(t, f, "up", x, y)
	return before
}

// Native GPU submission and CPU logical geometry are checked together; these
// tests do not read framebuffer pixels or synthesize physical desktop input.
func TestCarouselDragNativeHeldRelease(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Main: 260, Cross: 40, Delta: -110, ReleaseAfter: 30})
		state, err := f.game.UI.CarouselState("carousel")
		if err != nil || state.Index != 0 {
			t.Fatalf("held drag must expire velocity and retain nearer slide: state=%+v error=%v", state, err)
		}
		carouselMotionNativeAdvance(t, f, 31, 300)
		carouselMotionNativeCheckRest(t, f, 0, 301)
	})
}

func TestCarouselDragNativeFastReleaseAndIdle(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		changes := 0
		f.owner.OnEvent = func(e fluidui.Event) {
			if e.Type == fluidui.Change {
				changes++
			}
		}
		before := runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Main: 260, Cross: 40, Delta: -70, ReleaseAfter: 8})
		if f.owner.Carousel.Index != 1 || changes != 1 || !(before < 0 && before > -336) {
			t.Fatalf("fast release lost velocity or intermediate geometry: index=%d changes=%d offset=%g", f.owner.Carousel.Index, changes, before)
		}
		if got := carouselMotionNativeOffset(f); got != before {
			t.Fatalf("release jumped from %g to %g instead of animating", before, got)
		}
		carouselMotionNativeAdvance(t, f, 9, 300)
		carouselMotionNativeCheckRest(t, f, -336, 301)
		if changes != 1 {
			t.Fatal("settling emitted duplicate selection events")
		}
	})
}

func TestCarouselDragNativeEdgeResistance(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		for i, delta := range []float64{100, -100} {
			index := i * 4
			if err := f.game.UI.SetCarouselIndex("carousel", index); err != nil {
				t.Fatal(err)
			}
			base, frame := -float64(index)*336, i*400
			offset := runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Frame: frame, Main: 160, Cross: 40, Delta: delta, ReleaseAfter: 8})
			distance := (offset - base) * math.Copysign(1, delta)
			if distance <= 0 || distance >= math.Abs(delta) || f.owner.Carousel.Index != index {
				t.Fatalf("edge did not resist outside motion: distance=%g index=%d want=%d", distance, f.owner.Carousel.Index, index)
			}
			carouselMotionNativeAdvance(t, f, frame+9, frame+300)
			carouselMotionNativeCheckRest(t, f, base, frame+301)
		}
	})
}

func TestCarouselDragNativeButtonClickAndSwipe(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		x, y := carouselDragNativePoint(f, 160, 160)
		carouselDragNativePointer(t, f, "down", x, y)
		carouselDragNativePointer(t, f, "up", x, y)
		if len(f.clicked) != 1 || f.clicked[0] != 0 || f.owner.Carousel.Index != 0 {
			t.Fatalf("tap did not activate its retained button exactly once: clicks=%v index=%d", f.clicked, f.owner.Carousel.Index)
		}
		runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Frame: 10, Main: 160, Cross: 160, Delta: -70, ReleaseAfter: 8})
		carouselMotionNativeAdvance(t, f, 19, 300)
		if len(f.clicked) != 1 || f.owner.Carousel.Index != 1 {
			t.Fatalf("button swipe clicked or failed to navigate: clicks=%v index=%d", f.clicked, f.owner.Carousel.Index)
		}
		carouselMotionNativeCheckRest(t, f, -336, 301)
	})
}

func TestCarouselDragNativeReservedGestures(t *testing.T) {
	for _, mode := range []string{"input", "draggable", "draggable-ancestor", "custom-pointer"} {
		t.Run(mode, func(t *testing.T) {
			runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) { checkCarouselDragNativeReserved(t, f, mode) })
		})
	}
}

func checkCarouselDragNativeReserved(t *testing.T, f *carouselSizingNativeFixture, mode string) {
	t.Helper()
	prepareCarouselMotionNative(t, f)
	app := f.game.UI
	field := &fluidui.Widget{ID: "reserved", Parent: "0", Kind: fluidui.ButtonKind, Text: "editable",
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(8), Top: fluidui.Px(8), Width: fluidui.Px(120), Height: fluidui.Px(120)}}
	pointerEvents, dragStarts := 0, 0
	switch mode {
	case "input":
		field.Kind = fluidui.InputKind
	case "draggable":
		field.Draggable = true
	case "draggable-ancestor":
		f.slides[0].Draggable = true
	case "custom-pointer":
		field.OnPointer = func(fluidui.PointerEvent) bool { pointerEvents++; return true }
	}
	app.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.DragStart {
			dragStarts++
		}
	}
	if err := app.Add(field); err != nil {
		t.Fatal(err)
	}
	f.resize(t, 320, 320)
	runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Main: 100, Cross: 60, Delta: -70, ReleaseAfter: 8})
	carouselMotionNativeAdvance(t, f, 9, 30)
	if f.owner.Carousel.Index != 0 || carouselMotionNativeOffset(f) != 0 {
		t.Fatal("carousel stole an editing, draggable or custom pointer gesture")
	}
	if mode == "draggable" && dragStarts != 1 || mode == "custom-pointer" && pointerEvents < 3 {
		t.Fatalf("reserved interaction was swallowed: mode=%s dragStarts=%d pointerEvents=%d", mode, dragStarts, pointerEvents)
	}
	if mode == "input" {
		if !app.FocusWidget(field.ID) {
			t.Fatal("input lost focus after its selection gesture")
		}
		app.KeyDownWithModifiers(fluidui.KeyEnd, fluidui.Modifiers{})
		app.TextInput("!")
		if field.Text != "editable!" {
			t.Fatalf("input selection/editing stopped working: %q", field.Text)
		}
	}
}

func TestCarouselDragNativeInterruptsNavigation(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		if err := f.game.UI.CarouselNext("carousel"); err != nil {
			t.Fatal(err)
		}
		carouselMotionNativeAdvance(t, f, 1, 8)
		before := carouselMotionNativeOffset(f)
		x, y := carouselDragNativePoint(f, 260, 40)
		carouselDragNativePointer(t, f, "down", x, y)
		if carouselMotionNativeOffset(f) != before {
			t.Fatal("pressing during navigation jumped the painted position")
		}
		carouselMotionNativeAdvance(t, f, 9, 11)
		x, y = carouselDragNativePoint(f, 230, 40)
		carouselDragNativePointer(t, f, "move", x, y)
		carouselMotionNativeAdvance(t, f, 12, 14)
		x, y = carouselDragNativePoint(f, 190, 40)
		carouselDragNativePointer(t, f, "move", x, y)
		carouselMotionNativeAdvance(t, f, 15, 16)
		carouselDragNativePointer(t, f, "up", x, y)
		carouselMotionNativeAdvance(t, f, 17, 300)
		if f.owner.Carousel.Index != 2 {
			t.Fatalf("fresh forward release retained interrupted target: index=%d", f.owner.Carousel.Index)
		}
		carouselMotionNativeCheckRest(t, f, -672, 301)
	})
}

func TestCarouselDragNativeReducedMotion(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		for i, local := range []bool{false, true} {
			app := f.game.UI
			app.ReducedMotion, f.owner.Carousel.ReducedMotion = !local, local
			if err := app.SetCarouselIndex("carousel", 0); err != nil {
				t.Fatal(err)
			}
			frame := i * 30
			before := runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Frame: frame, Main: 260, Cross: 40, Delta: -70, ReleaseAfter: 8})
			if before != -70 || f.owner.Carousel.Index != 1 {
				t.Fatalf("reduced motion lost direct tracking or velocity selection: offset=%g index=%d", before, f.owner.Carousel.Index)
			}
			carouselMotionNativeCheckRest(t, f, -336, frame+9)
		}
	})
}

func TestCarouselDragNativeHeldGeometryChangeRepaints(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		prepareCarouselMotionNative(t, f)
		events := 0
		f.owner.OnEvent = func(e fluidui.Event) {
			if e.Type == fluidui.Change || e.Type == fluidui.Click {
				events++
			}
		}
		x, y := carouselDragNativePoint(f, 260, 40)
		carouselDragNativePointer(t, f, "down", x, y)
		carouselMotionNativeAdvance(t, f, 1, 3)
		x, y = carouselDragNativePoint(f, 150, 40)
		carouselDragNativePointer(t, f, "move", x, y)
		carouselMotionNativeAdvance(t, f, 4, 120)
		if carouselMotionNativeOffset(f) != -110 || carouselMotionNativeStep(t, f, 121) {
			t.Fatal("held track did not become stationary with its nonzero offset cached")
		}
		// No clock advance and no explicit Invalidate: the changed slot must
		// cancel capture, restore the snap, and repaint the previously idle GPU
		// frame through StepEffects alone.
		f.slides[0].Flex.Basis = fluidui.Percent(50)
		if !carouselMotionNativeStep(t, f, 121) || carouselMotionNativeOffset(f) != 0 {
			t.Fatal("held geometry cancellation reused a stale native frame")
		}
		carouselDragNativePointer(t, f, "up", x, y)
		if f.owner.Carousel.Index != 0 || events != 0 {
			t.Fatalf("cancelled held capture survived release: index=%d events=%d", f.owner.Carousel.Index, events)
		}
		carouselMotionNativeCheckRest(t, f, 0, 122)
	})
}

func TestCarouselDragNativeStaleRelease(t *testing.T) {
	for _, scroll := range []bool{false, true} {
		t.Run(fmt.Sprintf("ancestor-scroll-%t", scroll), func(t *testing.T) {
			runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) { checkCarouselDragNativeStale(t, f, scroll) })
		})
	}
}

func checkCarouselDragNativeStale(t *testing.T, f *carouselSizingNativeFixture, scroll bool) {
	t.Helper()
	prepareCarouselMotionNative(t, f)
	app := f.game.UI
	if scroll {
		addCarouselDragNativeScroll(t, f)
	}
	events := 0
	f.owner.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Change || e.Type == fluidui.Click {
			events++
		}
	}
	x, y := carouselDragNativePoint(f, 260, 40)
	carouselDragNativePointer(t, f, "down", x, y)
	carouselMotionNativeAdvance(t, f, 1, 3)
	x, y = carouselDragNativePoint(f, 150, 40)
	carouselDragNativePointer(t, f, "move", x, y)
	carouselMotionNativeAdvance(t, f, 4, 6)
	if carouselMotionNativeOffset(f) == 0 {
		t.Fatal("fixture failed to begin a live drag")
	}
	old := f.game.GPUFrame()
	if scroll {
		if err := app.ScrollTo("drag-scroll", 0, 20); err != nil {
			t.Fatal(err)
		}
		f.resize(t, 320, 320)
	} else {
		f.resize(t, 264, 264)
		if f.game.GPUFrame() == old {
			t.Fatal("logical resize did not replace the real GPU target")
		}
	}
	carouselDragNativePointer(t, f, "up", x, y)
	carouselMotionNativeAdvance(t, f, 7, 30)
	if events != 0 || f.owner.Carousel.Index != 0 || carouselMotionNativeOffset(f) != 0 {
		t.Fatalf("stale release survived changed geometry: events=%d index=%d offset=%g", events, f.owner.Carousel.Index, carouselMotionNativeOffset(f))
	}
	runCarouselDragNativeStroke(t, f, carouselDragNativeStroke{Frame: 40, Main: 240, Cross: 60, Delta: -70, ReleaseAfter: 8})
	carouselMotionNativeAdvance(t, f, 49, 340)
	if f.owner.Carousel.Index != 1 || events != 1 {
		t.Fatalf("fresh drag failed after cancellation: index=%d events=%d", f.owner.Carousel.Index, events)
	}
}

func addCarouselDragNativeScroll(t *testing.T, f *carouselSizingNativeFixture) {
	t.Helper()
	scroll := &fluidui.Widget{ID: "drag-scroll", Parent: "root", Kind: fluidui.ScrollAreaKind,
		Bounds: fluidui.Rect{W: 320, H: 320}, ContentHeight: 640,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := f.game.UI.Add(scroll); err != nil {
		t.Fatal(err)
	}
	f.owner.Parent, f.owner.Flex = scroll.ID, nil
	f.owner.Bounds = fluidui.Rect{W: 320, H: 320}
	f.resize(t, 320, 320)
}

type carouselDragNativeAction struct {
	carouselMotionNativeAction
	X, Y float64
}

type carouselDragNativeCase struct {
	Name, Case string
	Frames     int
	Actions    []carouselDragNativeAction
	Samples    []int
}

func TestCarouselDragNativeBrowserPaths(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native carousel drag paths")
	}
	var sizing []carouselSizingNativeCase
	var paths []carouselDragNativeCase
	var expected []carouselSizingNativeExpected
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing.json", &sizing)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-drag.json", &paths)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-drag-browser.json", &expected)
	if len(paths) != 6 || len(expected) != 228 {
		t.Fatalf("expected 6 LTR drag paths and 228 samples, got %d/%d", len(paths), len(expected))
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
		tc, ok := byCase[path.Case]
		if !ok {
			t.Fatalf("unknown sizing case %q", path.Case)
		}
		checkCarouselDragNativeDensities(t, path, tc, byState)
	}
}

func checkCarouselDragNativeDensities(t *testing.T, path carouselDragNativeCase, tc carouselSizingNativeCase, expected map[string]carouselSizingNativeExpected) {
	t.Helper()
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("%s/dark-%t/%gx", path.Name, theme.Dark, scale), func(t *testing.T) {
				f := newCarouselSizingNativeFixture(t, theme, scale, tc.Vertical)
				f.configure(t, tc)
				f.owner.Carousel.ReducedMotion = false
				f.resize(t, tc.Width, tc.Height)
				checkCarouselDragNativePath(t, f, path, expected)
			})
		}
	}
}

func checkCarouselDragNativePath(t *testing.T, f *carouselSizingNativeFixture, path carouselDragNativeCase, expected map[string]carouselSizingNativeExpected) {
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
		// The drag golden advances physics before dispatching pointer actions.
		// Navigation-only fixtures deliberately use the opposite order.
		carouselMotionNativeStep(t, f, frame)
		for _, action := range path.Actions {
			if action.Frame == frame {
				carouselDragNativeActionAt(t, f, action)
			}
		}
		if !samples[frame] {
			continue
		}
		key := fmt.Sprintf("%s/%s/%d", path.Name, theme, frame)
		want, ok := expected[key]
		if !ok {
			t.Fatalf("missing drag sample %s", key)
		}
		t.Run(fmt.Sprint(frame), func(t *testing.T) { f.checkGeometry(t, want) })
		checked++
	}
	if checked != len(path.Samples) {
		t.Fatalf("checked %d of %d drag samples", checked, len(path.Samples))
	}
	carouselMotionNativeStep(t, f, path.Frames+1)
	if len(f.clicked) != 0 {
		t.Fatalf("swipe emitted a button click: %v", f.clicked)
	}
}

func carouselDragNativeActionAt(t *testing.T, f *carouselSizingNativeFixture, action carouselDragNativeAction) {
	t.Helper()
	if action.Kind == "next" {
		carouselMotionNativeNavigate(t, f.game.UI, action.carouselMotionNativeAction)
		f.game.Invalidate()
		f.game.Draw(nil)
		return
	}
	// The browser fixture puts the viewport at (60,60). Match its local hit
	// points while retaining the native fixture's existing (48,48) padding.
	owner, _ := f.game.UI.Bounds("carousel")
	carouselDragNativePointer(t, f, action.Kind, action.X+owner.X-60, action.Y+owner.Y-60)
}
