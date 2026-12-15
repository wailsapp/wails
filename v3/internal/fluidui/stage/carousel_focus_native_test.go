package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"slices"
	"strconv"
	"testing"
)

type carouselFocusNativeExpected struct {
	carouselSizingNativeExpected
	Reverse bool
	Focused string
}

func carouselFocusNativeID(app *fluidui.UI) string {
	for _, widget := range app.Inspect() {
		if widget.Focused {
			return widget.ID
		}
	}
	return ""
}

// Exercise native layout and input with real GPU surfaces, without framebuffer
// readback or pretending that the test moved a physical desktop window.
func TestCarouselFocusNativeTabRevealsSlides(t *testing.T) {
	runCarouselSizingNativeAxes(t, func(t *testing.T, f *carouselSizingNativeFixture) {
		f.resize(t, 320, 320)
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("reverse-%t", reverse), func(t *testing.T) {
				first, direction := 0, 1
				if reverse {
					first, direction = len(f.slides)-1, -1
				}
				if !f.game.UI.FocusWidget(strconv.Itoa(first) + "-button") {
					t.Fatal("could not focus first slide in traversal")
				}
				for i := 0; i < len(f.slides); i++ {
					if i > 0 {
						f.game.UI.KeyDown(fluidui.KeyTab, reverse)
					}
					assertCarouselNativeSlideFocus(t, f, first+i*direction)
				}
			})
		}
	})
}

func assertCarouselNativeSlideFocus(t *testing.T, f *carouselSizingNativeFixture, index int) {
	t.Helper()
	id := strconv.Itoa(index)
	state, err := f.game.UI.CarouselState("carousel")
	visible, viewError := f.game.UI.CarouselSlidesInView("carousel")
	if focused := carouselFocusNativeID(f.game.UI); focused != id+"-button" || err != nil || state.Index != index || viewError != nil || !slices.Contains(visible, id) {
		t.Fatalf("Tab did not reveal slide %d: focus=%q state=%+v visible=%v errors=%v/%v", index, focused, state, visible, err, viewError)
	}
	f.game.Invalidate()
	f.game.Draw(nil)
	if f.game.layoutError != nil {
		t.Fatal(f.game.layoutError)
	}
}

func TestCarouselFocusNativeBrowserPaths(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native carousel focus paths")
	}
	cases, paths, count := carouselFocusNativeReferences(t)
	checked := 0
	for _, tc := range cases {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, scale := range []float64{1, 2} {
				for _, reverse := range []bool{false, true} {
					key := fmt.Sprintf("%s/dark-%t/reverse-%t", tc.Name, theme.Dark, reverse)
					t.Run(fmt.Sprintf("%s/%gx", key, scale), func(t *testing.T) {
						f := newCarouselFocusNativeFixture(t, theme, scale, tc)
						checkCarouselNativeFocusPath(t, f, paths[key], reverse)
					})
					checked += len(paths[key])
				}
			}
		}
	}
	if checked != count*2 {
		t.Fatalf("checked %d focus states, want %d at two densities", checked, count*2)
	}
}

func carouselFocusNativeReferences(t *testing.T) ([]carouselSizingNativeCase, map[string][]carouselFocusNativeExpected, int) {
	t.Helper()
	var cases []carouselSizingNativeCase
	var expected []carouselFocusNativeExpected
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-sizing.json", &cases)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/carousel-focus-browser.json", &expected)
	if len(cases) != 14 || len(expected) != 368 {
		t.Fatalf("expected 14 LTR cases and 368 focus states, got %d/%d", len(cases), len(expected))
	}
	paths := make(map[string][]carouselFocusNativeExpected)
	for _, row := range expected {
		key := fmt.Sprintf("%s/dark-%t/reverse-%t", row.Name, row.Theme == "dark", row.Reverse)
		paths[key] = append(paths[key], row)
	}
	return cases, paths, len(expected)
}

func newCarouselFocusNativeFixture(t *testing.T, theme fluidui.Theme, scale float64, tc carouselSizingNativeCase) *carouselSizingNativeFixture {
	t.Helper()
	f := newCarouselSizingNativeFixture(t, theme, scale, tc.Vertical)
	// Rebuild only the fresh fixture's UI so the before sentinel precedes the
	// carousel in insertion order, matching the browser's logical DOM order.
	f.game.UI = fluidui.NewUI()
	for _, w := range []*fluidui.Widget{
		{ID: "before", Kind: fluidui.ButtonKind, Text: "Before", Bounds: fluidui.Rect{X: 8, Y: float64(tc.Height) + 60, W: 88, H: 32}},
		{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(48)}},
		f.owner,
	} {
		if err := f.game.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	f.configure(t, tc)
	if err := f.game.UI.Add(&fluidui.Widget{ID: "after", Kind: fluidui.ButtonKind, Text: "After", Bounds: fluidui.Rect{X: 108, Y: float64(tc.Height) + 60, W: 88, H: 32}}); err != nil {
		t.Fatal(err)
	}
	f.resize(t, tc.Width, tc.Height)
	return f
}

func checkCarouselNativeFocusPath(t *testing.T, f *carouselSizingNativeFixture, path []carouselFocusNativeExpected, reverse bool) {
	t.Helper()
	if len(path) == 0 {
		t.Fatal("missing native focus reference path")
	}
	start, end := "before", "after"
	if reverse {
		start, end = end, start
	}
	if !f.game.UI.FocusWidget(start) {
		t.Fatalf("could not focus %s sentinel", start)
	}
	for step, want := range path {
		if want.Step != step {
			t.Fatalf("unordered focus fixture: step=%d, want=%d", want.Step, step)
		}
		f.game.UI.KeyDown(fluidui.KeyTab, reverse)
		f.game.Invalidate()
		f.game.Draw(nil)
		t.Run(fmt.Sprint(step), func(t *testing.T) {
			if got := carouselFocusNativeID(f.game.UI); got != want.Focused {
				t.Fatalf("native focus=%q, browser=%q", got, want.Focused)
			}
			f.checkGeometry(t, want.carouselSizingNativeExpected)
		})
	}
	if got := carouselFocusNativeID(f.game.UI); got != end || f.game.layoutError != nil {
		t.Fatalf("focus path ended at %q, want %q; render error=%v", got, end, f.game.layoutError)
	}
}

func TestCarouselFocusNativeNestedScrollAndResize(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, vertical := range []bool{false, true} {
				t.Run(fmt.Sprintf("dark-%t/%gx/vertical-%t", theme.Dark, scale, vertical), func(t *testing.T) {
					f := newCarouselSizingNativeFixture(t, theme, scale, vertical)
					checkCarouselNativeNestedFocus(t, f)
				})
			}
		}
	}
}

func carouselNativeNestedFocusWidgets(t *testing.T, f *carouselSizingNativeFixture) (*fluidui.Widget, *fluidui.Widget) {
	t.Helper()
	app := f.game.UI
	scroll := &fluidui.Widget{ID: "scroll", Parent: "root", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 400, H: 200}, ContentHeight: 900,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := app.Add(scroll); err != nil {
		t.Fatal(err)
	}
	f.owner.Parent = "scroll"
	// A ScrollArea's direct carousel uses content-relative Bounds; its parent
	// is not a Flex container that would resolve a Flex item's dimensions.
	f.owner.Flex = nil
	f.owner.Bounds = fluidui.Rect{X: 20, Y: 440, W: 320, H: 180}
	f.addSlides(t, []fluidui.Length{{}, {}, {}})
	field := &fluidui.Widget{ID: "nested-input", Parent: "inner-last", Kind: fluidui.InputKind, Text: "retained",
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(8), Top: fluidui.Px(8), Width: fluidui.Px(80), Height: fluidui.Px(32)}}
	for _, w := range []*fluidui.Widget{
		{ID: "inner", Parent: "1", Kind: fluidui.CarouselKind, Carousel: &fluidui.CarouselOptions{Vertical: f.vertical, ReducedMotion: true},
			Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(12), Top: fluidui.Px(12), Width: fluidui.Px(220), Height: fluidui.Px(120)}},
		{ID: "inner-first", Parent: "inner", Kind: fluidui.FlexKind},
		{ID: "inner-last", Parent: "inner", Kind: fluidui.FlexKind},
		field,
	} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	f.resize(t, 400, 200)
	return scroll, field
}

func checkCarouselNativeNestedFocus(t *testing.T, f *carouselSizingNativeFixture) {
	t.Helper()
	scroll, field := carouselNativeNestedFocusWidgets(t, f)
	app := f.game.UI
	var changes []string
	app.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Change && (e.ID == "carousel" || e.ID == "inner") {
			changes = append(changes, e.ID)
		}
	}
	if !app.FocusWidget(field.ID) {
		outer, _ := app.CarouselState("carousel")
		inner, _ := app.CarouselState("inner")
		bounds, _ := app.Bounds(field.ID)
		t.Fatalf("explicit nested focus rejected: focused=%q outer=%+v inner=%+v input=%+v changes=%v", carouselFocusNativeID(app), outer, inner, bounds, changes)
	}
	assertCarouselNativeNestedSelection(t, app, field.ID)
	bounds, _ := app.Bounds(field.ID)
	viewport, _ := app.Bounds(scroll.ID)
	if scroll.ScrollX != 0 || scroll.ScrollY <= 0 || bounds.Y < viewport.Y || bounds.Y+bounds.H > viewport.Y+viewport.H || len(changes) != 2 {
		t.Fatalf("nested focus did not scroll into view: input=%+v viewport=%+v offset=%g changes=%v", bounds, viewport, scroll.ScrollY, changes)
	}
	app.KeyDown(fluidui.KeyEnd, false)
	app.TextInput("!")
	old, offset := f.game.Renderer, scroll.ScrollY
	f.owner.Bounds.W = 380
	f.resize(t, 460, 240)
	assertCarouselNativeNestedSelection(t, app, field.ID)
	if old == f.game.Renderer || scroll.ScrollY != offset || len(changes) != 2 || field.Text != "retained!" {
		t.Fatalf("resize lost nested focus state: offset=%g want=%g text=%q changes=%v", scroll.ScrollY, offset, field.Text, changes)
	}
	app.TextInput("?")
	if field.Text != "retained!?" {
		t.Fatalf("resized nested input stopped accepting edits: %q", field.Text)
	}
	f.game.Invalidate()
	f.game.Draw(nil)
	if f.game.layoutError != nil {
		t.Fatal(f.game.layoutError)
	}
}

func assertCarouselNativeNestedSelection(t *testing.T, app *fluidui.UI, inputID string) {
	t.Helper()
	for _, id := range []string{"carousel", "inner"} {
		state, err := app.CarouselState(id)
		if err != nil || state.Index != 1 || carouselFocusNativeID(app) != inputID {
			t.Fatalf("nested focus not retained: carousel=%s state=%+v focus=%q error=%v", id, state, carouselFocusNativeID(app), err)
		}
	}
}
