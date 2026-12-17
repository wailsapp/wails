package fluidui

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type carouselSizingAction struct {
	Index         int
	Width, Height float64
	Basis         []string
}

type carouselSizingFixture struct {
	Name, Align        string
	Direction          Direction
	Vertical, Loop     bool
	Width, Height, Gap float64
	Basis              []string
	Actions            []carouselSizingAction
}

type carouselSizingResult struct {
	Name, Theme          string
	Step, Index, Count   int
	Previous, Next, Loop bool
	Visible              []struct {
		ID         string
		X, Y, W, H float64
	}
}

func readCarouselSizing(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func carouselTestBasis(t *testing.T, value string) Length {
	t.Helper()
	if value == "" {
		return Length{}
	}
	number := strings.TrimSuffix(strings.TrimSuffix(value, "%"), "px")
	n, err := strconv.ParseFloat(number, 64)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(value, "%") {
		return Percent(n)
	}
	return Px(n)
}

func carouselSizingUI(t *testing.T, f carouselSizingFixture) *UI {
	t.Helper()
	ui := NewUI()
	align := map[string]CarouselAlign{"start": CarouselStart, "center": CarouselCenter, "end": CarouselEnd}[f.Align]
	addWidget(t, ui, &Widget{ID: "carousel", Kind: CarouselKind, Direction: f.Direction, Bounds: Rect{60, 60, f.Width, f.Height},
		Carousel: &CarouselOptions{Vertical: f.Vertical, Loop: f.Loop, Gap: f.Gap, Align: align}})
	for i, basis := range f.Basis {
		id := strconv.Itoa(i)
		addWidget(t, ui, &Widget{ID: id, Kind: FlexKind, Parent: "carousel", Variant: Outline, Flex: &FlexStyle{Basis: carouselTestBasis(t, basis), Justify: JustifyCenter, AlignItems: AlignCenter}})
		addWidget(t, ui, &Widget{ID: id + "-button", Kind: ButtonKind, Parent: id, Text: "Slide " + strconv.Itoa(i+1), Variant: Outline, Flex: &FlexStyle{Width: Px(88), Height: Px(36), NoShrink: true}})
	}
	return ui
}

func carouselSizingStep(t *testing.T, ui *UI, action carouselSizingAction) {
	t.Helper()
	w := ui.byID["carousel"]
	if action.Width != 0 {
		w.Bounds.W = action.Width
	}
	if action.Height != 0 {
		w.Bounds.H = action.Height
	}
	for i, basis := range action.Basis {
		ui.byID[strconv.Itoa(i)].Flex.Basis = carouselTestBasis(t, basis)
	}
	if err := ui.Layout(Rect{W: 760, H: 500}); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetCarouselIndex(w.ID, action.Index); err != nil {
		t.Fatal(err)
	}
}

func checkCarouselSizingResult(t *testing.T, ui *UI, want carouselSizingResult) {
	t.Helper()
	state, err := ui.CarouselState("carousel")
	if err != nil {
		t.Fatal(err)
	}
	if state != (CarouselState{want.Index, want.Count, want.Previous, want.Next}) {
		t.Fatalf("navigation: %+v; browser index=%d count=%d previous=%v next=%v", state, want.Index, want.Count, want.Previous, want.Next)
	}
	if loop := ui.carouselGeometry(ui.byID["carousel"]).loop; loop != want.Loop {
		t.Errorf("loop=%v, browser=%v", loop, want.Loop)
	}
	ids, err := ui.CarouselSlidesInView("carousel")
	if err != nil {
		t.Fatal(err)
	}
	var expected []string
	for _, slide := range want.Visible {
		expected = append(expected, slide.ID)
		b := ui.byID[slide.ID].Bounds
		// CSS flex geometry is quantised to 1/64px; Embla's measurements are
		// integer pixels. This permits only that subpixel measurement difference.
		if math.Abs(b.X-slide.X) > .51 || math.Abs(b.Y-slide.Y) > .51 || math.Abs(b.W-slide.W) > .51 || math.Abs(b.H-slide.H) > .51 {
			t.Errorf("slide %s bounds=%+v browser=%+v", slide.ID, b, slide)
		}
	}
	if !reflect.DeepEqual(ids, expected) {
		t.Errorf("visible slides=%v, browser=%v", ids, expected)
	}
}

func TestCarouselSizingBrowserReference(t *testing.T) {
	testCarouselSizingReference(t, "carousel-sizing")
}

func testCarouselSizingReference(t *testing.T, name string) {
	t.Helper()
	var fixtures []carouselSizingFixture
	var results []carouselSizingResult
	readCarouselSizing(t, "testdata/"+name+".json", &fixtures)
	readCarouselSizing(t, "testdata/"+name+"-browser.json", &results)
	checked := 0
	byState := map[string]carouselSizingResult{}
	for _, result := range results {
		key := fmt.Sprintf("%s/%s/%d", result.Name, result.Theme, result.Step)
		if _, exists := byState[key]; exists {
			t.Fatalf("duplicate browser state %s", key)
		}
		byState[key] = result
	}
	for _, fixture := range fixtures {
		for _, theme := range []string{"light", "dark"} {
			runCarouselSizingFixture(t, fixture, theme, byState)
			checked += len(fixture.Actions)
		}
	}
	if checked != len(results) {
		t.Fatalf("unmatched browser results: checked %d of %d", checked, len(results))
	}
}

func runCarouselSizingFixture(t *testing.T, fixture carouselSizingFixture, theme string, results map[string]carouselSizingResult) {
	t.Helper()
	ui := carouselSizingUI(t, fixture)
	for step, action := range fixture.Actions {
		carouselSizingStep(t, ui, action)
		key := fmt.Sprintf("%s/%s/%d", fixture.Name, theme, step)
		result, found := results[key]
		if !found {
			t.Fatalf("missing browser result %s", key)
		}
		t.Run(key, func(t *testing.T) { checkCarouselSizingResult(t, ui, result) })
	}
}

func TestCarouselVisibleNeighborsAndClippedInput(t *testing.T) {
	ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"50%", "50%", "50%", "50%", "50%"}})
	carouselSizingStep(t, ui, carouselSizingAction{Index: 1})
	for _, id := range []string{"0", "1", "2"} {
		button := ui.byID[id+"-button"]
		if !ui.available(button) || !ui.tabStop(button) {
			t.Fatalf("visible neighbour %s is unavailable", id)
		}
		clicked := false
		button.OnEvent = func(e Event) { clicked = clicked || e.Type == Click }
		b := ui.worldBounds(button)
		x, y := clamp(b.X+b.W/2, 61, 379), b.Y+b.H/2
		ui.PointerDown(x, y)
		ui.PointerUp(x, y)
		if !clicked {
			t.Errorf("visible neighbour %s swallowed a click", id)
		}
		if ui.pointVisible(button, 59, y) || ui.pointVisible(button, 381, y) {
			t.Errorf("slide %s allowed a clipped hit", id)
		}
	}
	if ui.available(ui.byID["3-button"]) || !ui.tabStop(ui.byID["3-button"]) {
		t.Fatal("offscreen slide must retain keyboard access while rejecting pointer input")
	}
	if _, err := ui.CarouselSlidesInView("missing"); err == nil {
		t.Fatal("missing carousel accepted")
	}
}

func TestCarouselVisiblePopupSurvivesNavigation(t *testing.T) {
	ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"50%", "50%", "50%", "50%", "50%"}})
	trigger := &Widget{ID: "menu", Kind: DropdownKind, Parent: "1", Bounds: Rect{W: 80, H: 32}, Options: []SelectOption{{Value: "one", Label: "One"}}}
	addWidget(t, ui, trigger)
	carouselSizingStep(t, ui, carouselSizingAction{Index: 0})
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	menu := ui.selectMenu
	_ = ui.CarouselNext("carousel")
	if ui.selectMenu != menu {
		t.Fatal("navigation dismissed a still-visible neighbour's menu")
	}
	_ = ui.SetCarouselIndex("carousel", 4)
	if ui.selectMenu != nil {
		t.Fatal("navigation retained an offscreen neighbour's menu")
	}
}

func TestCarouselSizingDragCrossesSeveralSlides(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 320, Vertical: vertical, Align: "start", Basis: []string{"25%", "25%", "25%", "25%", "25%", "25%", "25%", "25%"}})
		carouselSizingStep(t, ui, carouselSizingAction{Index: 0})
		x, y, endX, endY := 330., 75., 85., 75.
		if vertical {
			x, y, endX, endY = y, x, endY, endX
		}
		ui.PointerDown(x, y)
		ui.PointerMove(endX, endY)
		ui.PointerUp(endX, endY)
		state, _ := ui.CarouselState("carousel")
		if state.Index != 3 {
			t.Errorf("vertical=%v: long swipe selected %d, want nearest snap 3", vertical, state.Index)
		}
		ui.KeyDown(KeyEnd, false)
		state, _ = ui.CarouselState("carousel")
		if state.Index != state.Count-1 || state.CanNext {
			t.Errorf("End did not select contained last snap: %+v", state)
		}
	}
}

func TestCarouselSizingBasisShowsRetainedNeighbors(t *testing.T) {
	ui := carouselFixture(t, nil)
	for _, id := range []string{"first", "second", "third"} {
		ui.byID[id].Flex = &FlexStyle{Basis: Percent(50)}
	}
	layoutAt(t, ui, 500, 400)
	if got := ui.byID["first"].Bounds.W; got != 142 {
		t.Fatalf("half-basis slide width = %v, want 142 including the 16px slot gutter", got)
	}
	if !ui.available(ui.byID["second-label"]) {
		t.Fatal("visible neighbouring slide remained unavailable")
	}
}

func TestCarouselSizingChangedStyleCancelsDrag(t *testing.T) {
	for _, active := range []bool{false, true} {
		for _, vertical := range []bool{false, true} {
			for _, changed := range []string{"basis", "minimum", "maximum", "alignment"} {
				t.Run(fmt.Sprintf("%s/vertical=%t/active=%t", changed, vertical, active), func(t *testing.T) {
					ui := carouselFixture(t, &CarouselOptions{Vertical: vertical})
					owner, slide := ui.byID["carousel"], ui.byID["second"]
					slide.Flex = &FlexStyle{}
					x, y := carouselGeometryDrag(t, ui, active)
					switch changed {
					case "basis":
						slide.Flex.Basis = Percent(50)
					case "minimum":
						if vertical {
							slide.Flex.MinHeight = Px(400)
						} else {
							slide.Flex.MinWidth = Px(400)
						}
					case "maximum":
						if vertical {
							slide.Flex.MaxHeight = Px(100)
						} else {
							slide.Flex.MaxWidth = Px(100)
						}
					case "alignment":
						owner.Carousel.Align = CarouselStart
					}
					events := 0
					ui.OnEvent = func(e Event) {
						if e.Type == Click || e.Type == Change {
							events++
						}
					}
					// Input must detect changed style even before an explicit Layout.
					ui.PointerUp(x, y)
					if ui.carouselDrag != nil || owner.Carousel.Index != 0 || events != 0 {
						t.Fatalf("changed style retained stale gesture: index=%d events=%d", owner.Carousel.Index, events)
					}
				})
			}
		}
	}
}

func TestCarouselSizingStableStyleAndBoundsDoNotCancelDrag(t *testing.T) {
	ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Align: "start", Basis: []string{"50%", "50%", "50%", "50%"}})
	carouselSizingStep(t, ui, carouselSizingAction{})
	x, y := carouselGeometryDrag(t, ui, true)
	drag := ui.carouselDrag
	// These equivalent style values preserve the geometry, and slide Bounds
	// already contain the active swipe's offset.
	ui.byID["0"].Flex.Basis = Px(168)
	ui.byID["1"].Flex.MaxWidth = Px(200)
	for i := 0; i < 3; i++ {
		layoutAt(t, ui, 760, 500)
		ui.PointerMove(x, y)
		if ui.carouselDrag != drag {
			t.Fatal("unchanged slot sizes cancelled active drag")
		}
	}
	ui.PointerUp(x, y)
	if ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("valid narrow-slide drag did not navigate")
	}
}

func TestCarouselSizingLimitsAndValidation(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		ui := carouselFixture(t, &CarouselOptions{Vertical: vertical, Align: CarouselStart})
		style := &FlexStyle{Basis: Px(80), MinWidth: Px(120), MaxWidth: Px(150), MinHeight: Px(120), MaxHeight: Px(150)}
		ui.byID["first"].Flex = style
		layoutAt(t, ui, 500, 400)
		b := ui.byID["first"].Bounds
		extent := b.W
		if vertical {
			extent = b.H
		}
		if extent != 104 {
			t.Fatalf("minimum slot size was not applied: %+v", b)
		}
		style.Basis = Px(200)
		layoutAt(t, ui, 500, 400)
		b = ui.byID["first"].Bounds
		extent = b.W
		if vertical {
			extent = b.H
		}
		if extent != 134 {
			t.Fatalf("maximum slot size was not applied: %+v", b)
		}
	}
	ui := NewUI()
	if err := ui.Add(&Widget{ID: "bad", Kind: CarouselKind, Carousel: &CarouselOptions{Align: CarouselEnd + 1}}); err == nil {
		t.Fatal("invalid carousel alignment accepted")
	}
}

func TestCarouselSizingReflowDismissesOffscreenMenuAndFocus(t *testing.T) {
	ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Align: "start", Basis: []string{"50%", "50%", "50%", "50%"}})
	addWidget(t, ui, &Widget{ID: "menu", Kind: DropdownKind, Parent: "1", Bounds: Rect{W: 80, H: 32}, Options: []SelectOption{{Value: "one", Label: "One"}}})
	carouselSizingStep(t, ui, carouselSizingAction{})
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	ui.byID["0"].Flex.Basis = Percent(100)
	layoutAt(t, ui, 760, 500)
	if ui.selectMenu != nil || ui.focused != "carousel" {
		t.Fatalf("reflow retained offscreen interaction: menu=%v focused=%q", ui.selectMenu != nil, ui.focused)
	}
}

func TestCarouselSizingReflowCallbacksCanRemoveOrRedirect(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(fmt.Sprintf("remove=%t", remove), func(t *testing.T) {
			ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Align: "start", Basis: []string{"50%", "50%", "50%", "50%"}})
			addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{X: 500, W: 100, H: 32}})
			menu := &Widget{ID: "menu", Kind: DropdownKind, Parent: "1", Bounds: Rect{W: 80, H: 32}, Options: []SelectOption{{Value: "one", Label: "One"}}}
			addWidget(t, ui, menu)
			carouselSizingStep(t, ui, carouselSizingAction{})
			if err := ui.OpenMenu(menu.ID); err != nil {
				t.Fatal(err)
			}
			menu.OnEvent = func(e Event) {
				if e.Type != OpenChange || e.Value != false {
					return
				}
				if remove {
					if err := ui.Remove("carousel"); err != nil {
						t.Fatal(err)
					}
				}
				if !ui.FocusWidget("outside") {
					t.Fatal("close callback could not redirect focus")
				}
			}
			ui.byID["0"].Flex.Basis = Percent(100)
			layoutAt(t, ui, 760, 500)
			if ui.selectMenu != nil || ui.focused != "outside" {
				t.Fatalf("reflow replaced callback decision: menu=%v focus=%q", ui.selectMenu != nil, ui.focused)
			}
			if remove && ui.byID["carousel"] != nil {
				t.Fatal("carousel removal was undone")
			}
		})
	}
}
