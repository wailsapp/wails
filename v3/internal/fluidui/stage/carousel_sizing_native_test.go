package stage

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type carouselSizingNativeAction struct {
	Index         int
	Width, Height int
	Basis         []string
}

type carouselSizingNativeCase struct {
	Name, Align    string
	Vertical, Loop bool
	Width, Height  int
	Gap            float64
	Basis          []string
	Actions        []carouselSizingNativeAction
}

type carouselSizingNativeExpected struct {
	Name, Theme        string
	Step, Index, Count int
	Previous, Next     bool
	Visible            []struct {
		ID         string
		X, Y, W, H float64
	}
}

type carouselSizingNativeFixture struct {
	game     *Stage
	owner    *fluidui.Widget
	slides   []*fluidui.Widget
	clicked  []int
	scale    float64
	step     int
	vertical bool
}

func newCarouselSizingNativeFixture(t *testing.T, theme fluidui.Theme, scale float64, vertical bool) *carouselSizingNativeFixture {
	t.Helper()
	g, _, _ := newScaleNativeTestGame(t, 416, 276)
	g.Paint, g.RenderScale, g.Renderer.Theme = nil, scale, theme
	create := g.ResizeRendererWithScale
	g.ResizeRendererWithScale = func(width, height int, density float64) (*fluidui.Renderer, error) {
		r, err := create(width, height, density)
		if err == nil {
			r.Theme = theme
		}
		return r, err
	}
	f := &carouselSizingNativeFixture{game: g, scale: scale, vertical: vertical}
	f.owner = &fluidui.Widget{ID: "carousel", Parent: "root", Kind: fluidui.CarouselKind,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, Carousel: &fluidui.CarouselOptions{Vertical: vertical, ReducedMotion: true}}
	for _, w := range []*fluidui.Widget{
		{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(48)}},
		f.owner,
	} {
		if err := g.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *carouselSizingNativeFixture) addSlides(t *testing.T, basis []fluidui.Length) {
	t.Helper()
	for i, size := range basis {
		id := strconv.Itoa(i)
		slide := &fluidui.Widget{ID: id, Parent: "carousel", Kind: fluidui.FlexKind, Variant: fluidui.Outline,
			Flex: &fluidui.FlexStyle{Basis: size, Justify: fluidui.JustifyCenter, AlignItems: fluidui.AlignCenter}}
		button := &fluidui.Widget{ID: id + "-button", Parent: id, Kind: fluidui.ButtonKind, Text: "Slide " + id, Variant: fluidui.Outline,
			Flex: &fluidui.FlexStyle{Width: fluidui.Px(88), Height: fluidui.Px(36), NoShrink: true},
			OnEvent: func(e fluidui.Event) {
				if e.Type == fluidui.Click {
					f.clicked = append(f.clicked, i)
				}
			}}
		for _, w := range []*fluidui.Widget{slide, button} {
			if err := f.game.UI.Add(w); err != nil {
				t.Fatal(err)
			}
		}
		f.slides = append(f.slides, slide)
	}
}

func (f *carouselSizingNativeFixture) resize(t *testing.T, width, height int) {
	t.Helper()
	f.step++

	f.game.layout(width+96, height+96)
	f.game.layout(width+96, height+96)
	if f.game.layoutError != nil {
		t.Fatal(f.game.layoutError)
	}
	f.game.Invalidate()
	f.game.Draw(nil)
	want := image.Pt(int(math.Ceil(float64(width+96)*f.scale)), int(math.Ceil(float64(height+96)*f.scale)))
	if f.game.layoutError != nil || f.game.GPUFrame().Bounds().Size() != want {
		t.Fatalf("native target resize failed: bounds=%v want=%v error=%v", f.game.GPUFrame().Bounds(), want, f.game.layoutError)
	}
}

// These tests submit actual native GPU frames but inspect logical geometry and
// input only. They neither read back the framebuffer nor resize a desktop window.
func runCarouselSizingNativeAxes(t *testing.T, check func(*testing.T, *carouselSizingNativeFixture)) {
	t.Helper()
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, vertical := range []bool{false, true} {
				t.Run(fmt.Sprintf("dark-%t/%gx/vertical-%t", theme.Dark, scale, vertical), func(t *testing.T) {
					f := newCarouselSizingNativeFixture(t, theme, scale, vertical)
					f.addSlides(t, []fluidui.Length{fluidui.Percent(50), fluidui.Percent(50), fluidui.Percent(50), fluidui.Percent(50), fluidui.Percent(50)})
					check(t, f)
				})
			}
		}
	}
}

func TestCarouselSizingNativeVisibleButtons(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		width, height := 320, 180
		if f.vertical {
			width, height, f.owner.Carousel.Gap = 160, 256, 24
		}
		f.resize(t, width, height)
		if err := f.game.UI.SetCarouselIndex("carousel", 1); err != nil {
			t.Fatal(err)
		}
		f.checkNeighborButtons(t)
		f.checkClippedButtons(t)
	})
}

func (f *carouselSizingNativeFixture) checkNeighborButtons(t *testing.T) {
	t.Helper()
	app := f.game.UI
	owner, _ := app.Bounds("carousel")
	for _, index := range []int{0, 1, 2} {
		button, _ := app.Bounds(strconv.Itoa(index) + "-button")
		left, right := math.Max(owner.X, button.X), math.Min(owner.X+owner.W, button.X+button.W)
		top, bottom := math.Max(owner.Y, button.Y), math.Min(owner.Y+owner.H, button.Y+button.H)
		if right-left <= 1 || bottom-top <= 1 {
			t.Fatalf("visible neighbor %d has no clipped button area: button=%+v viewport=%+v", index, button, owner)
		}
		app.PointerDown((left+right)/2, (top+bottom)/2)
		app.PointerUp((left+right)/2, (top+bottom)/2)
		if len(f.clicked) != index+1 || f.clicked[index] != index {
			t.Fatalf("visible neighbor button %d was not clickable: %v", index, f.clicked)
		}
	}
}

func (f *carouselSizingNativeFixture) checkClippedButtons(t *testing.T) {
	t.Helper()
	app := f.game.UI
	owner, _ := app.Bounds("carousel")
	// The previous/next buttons straddle a clipping edge. Their off-viewport
	// area must not receive a click, even though the same widget is interactive.
	for _, index := range []int{0, 2} {
		button, _ := app.Bounds(strconv.Itoa(index) + "-button")
		x, y := owner.X-1, button.Y+button.H/2
		if index == 2 {
			x = owner.X + owner.W + 1
		}
		if f.vertical {
			x, y = button.X+button.W/2, owner.Y-1
			if index == 2 {
				y = owner.Y + owner.H + 1
			}
		}
		app.PointerDown(x, y)
		app.PointerUp(x, y)
		if len(f.clicked) != 3 {
			t.Fatalf("clipped part of slide %d received a click: %v", index, f.clicked)
		}
	}
}

func readCarouselSizingNativeJSON(t *testing.T, path string, dst any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		t.Fatal(err)
	}
}

func carouselSizingNativeBasis(t *testing.T, values []string) []fluidui.Length {
	t.Helper()
	out := make([]fluidui.Length, len(values))
	for i, value := range values {
		if value == "" {
			continue
		}
		number := strings.TrimSuffix(strings.TrimSuffix(value, "%"), "px")
		n, err := strconv.ParseFloat(number, 64)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = fluidui.Px(n)
		if strings.HasSuffix(value, "%") {
			out[i] = fluidui.Percent(n)
		}
	}
	return out
}

func TestCarouselSizingNativeBrowserFixtures(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native carousel sizing checks")
	}
	cases, byState := carouselSizingNativeReferences(t)
	for _, tc := range cases {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, scale := range []float64{1, 2} {
				t.Run(fmt.Sprintf("%s/dark-%t/%gx", tc.Name, theme.Dark, scale), func(t *testing.T) {
					f := newCarouselSizingNativeFixture(t, theme, scale, tc.Vertical)
					f.configure(t, tc)
					f.checkActions(t, tc, byState)
				})
			}
		}
	}
}

func carouselSizingNativeReferences(t *testing.T) ([]carouselSizingNativeCase, map[string]carouselSizingNativeExpected) {
	t.Helper()
	var cases []carouselSizingNativeCase
	var expected []carouselSizingNativeExpected
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing.json", &cases)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing-browser.json", &expected)
	if len(cases) != 14 || len(expected) != 140 {
		t.Fatalf("expected 14 scoped LTR fixtures and 140 browser states, got %d and %d", len(cases), len(expected))
	}
	byState := make(map[string]carouselSizingNativeExpected)
	for _, want := range expected {
		key := fmt.Sprintf("%s/%s/%d", want.Name, want.Theme, want.Step)
		if _, exists := byState[key]; exists {
			t.Fatalf("duplicate browser fixture %s", key)
		}
		byState[key] = want
	}
	return cases, byState
}

func (f *carouselSizingNativeFixture) configure(t *testing.T, tc carouselSizingNativeCase) {
	t.Helper()
	align, ok := map[string]fluidui.CarouselAlign{"start": fluidui.CarouselStart, "center": fluidui.CarouselCenter, "end": fluidui.CarouselEnd}[tc.Align]
	if !ok {
		t.Fatalf("invalid fixture alignment %q", tc.Align)
	}
	f.owner.Carousel.Gap, f.owner.Carousel.Loop, f.owner.Carousel.Align = tc.Gap, tc.Loop, align
	f.addSlides(t, carouselSizingNativeBasis(t, tc.Basis))
}

func (f *carouselSizingNativeFixture) checkActions(t *testing.T, tc carouselSizingNativeCase, expected map[string]carouselSizingNativeExpected) {
	t.Helper()
	theme := "light"
	if f.game.Renderer.Theme.Dark {
		theme = "dark"
	}
	width, height := tc.Width, tc.Height
	for step, action := range tc.Actions {
		if action.Width != 0 {
			width = action.Width
		}
		if action.Height != 0 {
			height = action.Height
		}
		for i, basis := range carouselSizingNativeBasis(t, action.Basis) {
			f.slides[i].Flex.Basis = basis
		}
		f.resize(t, width, height)
		if err := f.game.UI.SetCarouselIndex("carousel", action.Index); err != nil {
			t.Fatal(err)
		}
		f.game.Invalidate()
		f.game.Draw(nil)
		key := fmt.Sprintf("%s/%s/%d", tc.Name, theme, step)
		want, ok := expected[key]
		if !ok {
			t.Fatalf("missing browser state %s", key)
		}
		t.Run(fmt.Sprint(step), func(t *testing.T) { f.checkGeometry(t, want) })
	}
}

func (f *carouselSizingNativeFixture) checkGeometry(t *testing.T, want carouselSizingNativeExpected) {
	t.Helper()
	state, err := f.game.UI.CarouselState("carousel")
	if err != nil || state != (fluidui.CarouselState{Index: want.Index, Count: want.Count, CanPrevious: want.Previous, CanNext: want.Next}) {
		t.Fatalf("native navigation=%+v error=%v, browser=%+v", state, err, want)
	}
	var expectedIDs []string
	owner, _ := f.game.UI.Bounds("carousel")
	for _, slide := range want.Visible {
		expectedIDs = append(expectedIDs, slide.ID)
		bounds, ok := f.game.UI.Bounds(slide.ID)
		bounds.X -= owner.X
		bounds.Y -= owner.Y
		// The browser's CSS/Embla measurements differ by at most half a logical
		// pixel. The tolerance does not scale up with native render density.
		if !ok || math.Abs(bounds.X-slide.X) > .51 || math.Abs(bounds.Y-slide.Y) > .51 || math.Abs(bounds.W-slide.W) > .51 || math.Abs(bounds.H-slide.H) > .51 {
			t.Errorf("native slide %s=%+v, browser=%+v", slide.ID, bounds, slide)
		}
	}
	ids, err := f.game.UI.CarouselSlidesInView("carousel")
	if err != nil || !reflect.DeepEqual(ids, expectedIDs) {
		t.Fatalf("native visible slides=%v error=%v, browser=%v", ids, err, expectedIDs)
	}
}

func TestCarouselSizingNativeRetainsInputAcrossDragResize(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) { f.checkRetainedInput(t) })
}

func (f *carouselSizingNativeFixture) checkRetainedInput(t *testing.T) {
	t.Helper()
	app := f.game.UI
	field := &fluidui.Widget{ID: "retained", Parent: "1", Kind: fluidui.InputKind, Text: "edited",
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(8), Top: fluidui.Px(8), Width: fluidui.Px(80), Height: fluidui.Px(24)}}
	if err := app.Add(field); err != nil {
		t.Fatal(err)
	}
	f.resize(t, 320, 320)
	if err := app.SetCarouselIndex("carousel", 1); err != nil {
		t.Fatal(err)
	}
	f.appendRetainedInput(t, "!")
	rested, _ := app.Bounds("1")
	x, y, endX, endY := carouselResizeNativeDragPoints(t, f.game, f.vertical)
	app.PointerDown(x, y)
	app.PointerMove(endX, endY)
	f.game.Invalidate()
	f.game.Draw(nil)
	before, _ := app.Bounds("1")
	if before == rested {
		t.Fatal("fixture did not begin a variable-size carousel drag")
	}
	old := f.game.Renderer
	f.resize(t, 264, 264)
	app.PointerUp(endX, endY)
	state, err := app.CarouselState("carousel")
	if err != nil || state.Index != 1 || f.game.Renderer == old || field.Text != "edited!" {
		t.Fatalf("resize lost variable-slide selection, surface replacement or edit: state=%+v text=%q error=%v", state, field.Text, err)
	}
	// Geometry and clipping must agree after the old gesture was cancelled.
	x, y, endX, endY = carouselResizeNativeDragPoints(t, f.game, f.vertical)
	app.PointerDown(x, y)
	app.PointerMove(endX, endY)
	app.PointerUp(endX, endY)
	state, err = app.CarouselState("carousel")
	if err != nil || state.Index <= 1 {
		t.Fatalf("fresh variable-slide drag did not advance: %+v, %v", state, err)
	}
	if err := app.SetCarouselIndex("carousel", 1); err != nil {
		t.Fatal(err)
	}
	f.appendRetainedInput(t, "?")
	if field.Text != "edited!?" {
		t.Fatalf("resized input detached from retained widget: %q", field.Text)
	}
	f.game.Invalidate()
	f.game.Draw(nil)
}

func (f *carouselSizingNativeFixture) appendRetainedInput(t *testing.T, text string) {
	t.Helper()
	if !f.game.UI.FocusWidget("retained") {
		t.Fatal("retained input cannot receive focus")
	}
	f.game.UI.KeyDown(fluidui.KeyEnd, false)
	f.game.UI.TextInput(text)
}
