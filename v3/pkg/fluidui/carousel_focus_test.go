package fluidui

import (
	"fmt"
	"reflect"
	"testing"
)

type carouselFocusResult struct {
	carouselSizingResult
	Reverse bool
	Focused string
}

func carouselFocusUI(t *testing.T, fixture carouselSizingFixture) *UI {
	t.Helper()
	ui := carouselSizingUI(t, fixture)
	before := &Widget{ID: "before", Kind: ButtonKind, Text: "Before", Bounds: Rect{12, 400, 88, 36}}
	addWidget(t, ui, before)
	ui.widgets = append([]*Widget{before}, ui.widgets[:len(ui.widgets)-1]...)
	addWidget(t, ui, &Widget{ID: "after", Kind: ButtonKind, Text: "After", Bounds: Rect{112, 400, 88, 36}})
	carouselSizingStep(t, ui, carouselSizingAction{})
	return ui
}

func TestCarouselFocusBrowserReference(t *testing.T) {
	var fixtures []carouselSizingFixture
	var results []carouselFocusResult
	readCarouselSizing(t, "testdata/carousel-sizing.json", &fixtures)
	readCarouselSizing(t, "testdata/carousel-focus-browser.json", &results)
	paths := map[string][]carouselFocusResult{}
	for _, result := range results {
		key := fmt.Sprintf("%s/%s/%t", result.Name, result.Theme, result.Reverse)
		paths[key] = append(paths[key], result)
	}
	for _, fixture := range fixtures {
		for _, theme := range []string{"light", "dark"} {
			for _, reverse := range []bool{false, true} {
				key := fmt.Sprintf("%s/%s/%t", fixture.Name, theme, reverse)
				t.Run(key, func(t *testing.T) { checkCarouselFocusPath(t, fixture, reverse, paths[key]) })
				delete(paths, key)
			}
		}
	}
	if len(paths) != 0 {
		t.Fatalf("unmatched browser paths: %v", paths)
	}
}

func checkCarouselFocusPath(t *testing.T, fixture carouselSizingFixture, reverse bool, results []carouselFocusResult) {
	t.Helper()
	if len(results) == 0 {
		t.Fatal("missing browser focus path")
	}
	ui := carouselFocusUI(t, fixture)
	start, end := "before", "after"
	if reverse {
		start, end = end, start
	}
	if !ui.FocusWidget(start) {
		t.Fatal("requested focus was rejected")
	}
	for step, want := range results {
		if want.Step != step {
			t.Fatalf("out-of-order state: step %d, want %d", want.Step, step)
		}
		ui.KeyDown(KeyTab, reverse)
		t.Run(fmt.Sprint(step), func(t *testing.T) {
			if ui.focused != want.Focused {
				t.Fatalf("focus=%s, browser=%s", ui.focused, want.Focused)
			}
			checkCarouselSizingResult(t, ui, want.carouselSizingResult)
		})
	}
	if ui.focused != end {
		t.Fatalf("incomplete browser focus path, ended at %s", ui.focused)
	}
}

func TestCarouselFocusNestedScrollAndResize(t *testing.T) {
	ui := carouselFixture(t, nil)
	scroll := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 450, H: 200}, ContentHeight: 900}
	addWidget(t, ui, scroll)
	outer := ui.byID["carousel"]
	outer.Parent, outer.Bounds.Y = scroll.ID, 450
	addWidget(t, ui, &Widget{ID: "inner", Parent: "second", Kind: CarouselKind, Bounds: Rect{20, 20, 220, 120}})
	for _, id := range []string{"inner-first", "inner-last"} {
		addWidget(t, ui, &Widget{ID: id, Parent: "inner", Kind: FlexKind})
		addWidget(t, ui, &Widget{ID: id + "-input", Parent: id, Kind: InputKind, Text: "retained", Bounds: Rect{10, 10, 80, 36}})
	}
	if err := ui.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	var changed []string
	ui.OnEvent = func(e Event) {
		if e.Type != Change {
			return
		}
		changed = append(changed, e.ID)
		if outer.Carousel.Index != 1 || ui.byID["inner"].Carousel.Index != 1 || ui.focused != "inner-last-input" {
			t.Fatal("callback observed partially revealed nested focus")
		}
	}
	if !ui.FocusWidget("inner-last-input") {
		t.Fatal("requested focus was rejected")
	}
	if !reflect.DeepEqual(changed, []string{"carousel", "inner"}) {
		t.Fatalf("changes=%v", changed)
	}
	b, _ := ui.Bounds("inner-last-input")
	if scroll.ScrollX != 0 || scroll.ScrollY <= 0 || b.Y < 0 || b.Y+b.H > scroll.Bounds.H {
		t.Fatalf("focused bounds=%+v scroll=%+v", b, scroll)
	}
	oldScroll := scroll.ScrollY
	outer.Bounds.W = 350
	if err := ui.Layout(Rect{W: 600, H: 450}); err != nil {
		t.Fatal(err)
	}
	if scroll.ScrollY != oldScroll || len(changed) != 2 || outer.Carousel.Index != 1 || ui.byID["inner"].Carousel.Index != 1 {
		t.Fatal("resize moved focus, scroll or selected snap")
	}
}

func TestCarouselFocusAvailabilityAndRovingGroup(t *testing.T) {
	ui := carouselFixture(t, nil)
	for i, parent := range []string{"first", "second", "third"} {
		addWidget(t, ui, &Widget{ID: fmt.Sprint("radio", i), Parent: parent, Kind: RadioKind, Group: "slides", Choice: parent, Checked: i == 0, Bounds: Rect{W: 16, H: 16}})
	}
	if !ui.FocusWidget("radio0") {
		t.Fatal("requested focus was rejected")
	}
	ui.KeyDown(KeyRight, false)
	if ui.focused != "radio1" || !ui.byID["radio1"].Checked || ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("roving group did not reveal its offscreen member")
	}
	ui.byID["third"].Hidden = true
	if ui.FocusWidget("radio2") || ui.tabStop(ui.byID["radio2"]) {
		t.Fatal("hidden slide accepted focus")
	}
	ui.byID["first"].Disabled = true
	if ui.FocusWidget("radio0") || ui.tabStop(ui.byID["radio0"]) {
		t.Fatal("disabled slide accepted focus")
	}
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{W: 250, H: 150}})
	addWidget(t, ui, &Widget{ID: "inside", Parent: "dialog", Kind: ButtonKind, Bounds: Rect{W: 80, H: 36}})
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if ui.FocusWidget("radio1") || ui.tabStop(ui.byID["radio1"]) {
		t.Fatal("carousel escaped modal focus exclusion")
	}
}

func TestCarouselFocusCallbacksCanRedirectOrRemove(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(fmt.Sprint(remove), func(t *testing.T) {
			ui := carouselFocusUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"", "", ""}})
			var changes []int
			ui.byID["carousel"].OnEvent = func(e Event) {
				if e.Type == Change {
					changes = append(changes, e.Value.(CarouselState).Index)
				}
			}
			ui.byID["2-button"].OnEvent = func(e Event) {
				if e.Type != Focus {
					return
				}
				if remove {
					if err := ui.Remove("carousel"); err != nil {
						t.Fatal(err)
					}
					return
				}
				if !ui.FocusWidget("0-button") {
					t.Fatal("requested focus was rejected")
				}
			}
			if ui.FocusWidget("2-button") {
				t.Fatal("focus reported success for a callback-replaced target")
			}
			if remove {
				if len(changes) != 0 || ui.focused != "" {
					t.Fatalf("removed carousel: changes=%v focus=%s", changes, ui.focused)
				}
			} else if !reflect.DeepEqual(changes, []int{0}) || ui.focused != "0-button" {
				t.Fatalf("redirect: changes=%v focus=%s", changes, ui.focused)
			}
		})
	}
}

func TestCarouselFocusWidgetRevealsOffscreen(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 320, Vertical: vertical, Basis: []string{"", "", ""}})
		carouselSizingStep(t, ui, carouselSizingAction{})
		if !ui.FocusWidget("2-button") {
			t.Fatalf("offscreen slide rejected programmatic focus (vertical=%t)", vertical)
		}
		if ui.focused != "2-button" || ui.byID["carousel"].Carousel.Index != 2 || !ui.available(ui.byID["2-button"]) {
			t.Fatal("focus did not reveal the requested slide")
		}
	}
}

func TestCarouselFocusExplicitRootRemainsOutsideTabOrder(t *testing.T) {
	ui := carouselFixture(t, nil)
	if ui.tabStop(ui.byID["carousel"]) || !ui.FocusWidget("carousel") {
		t.Fatal("carousel root must permit explicit focus without a sequential Tab stop")
	}
	ui.KeyDown(KeyRight, false)
	if ui.byID["carousel"].Carousel.Index != 1 {
		t.Fatal("explicit root focus lost arrow navigation")
	}
}

func TestCarouselFocusPopoverBoundary(t *testing.T) {
	ui := carouselFocusUI(t, carouselSizingFixture{Width: 320, Height: 180, Align: "start", Basis: []string{"50%", "50%", "50%", "50%"}})
	popup := &Widget{ID: "popup", Kind: PopoverKind, Parent: "1", Bounds: Rect{W: 260, H: 160}}
	addWidget(t, ui, popup)
	addWidget(t, ui, &Widget{ID: "inner", Kind: CarouselKind, Parent: popup.ID, Bounds: Rect{W: 200, H: 120}})
	for _, id := range []string{"inner-first", "inner-last"} {
		addWidget(t, ui, &Widget{ID: id, Kind: FlexKind, Parent: "inner"})
		addWidget(t, ui, &Widget{ID: id + "-button", Kind: ButtonKind, Parent: id, Bounds: Rect{W: 80, H: 32}})
	}
	layoutAt(t, ui, 760, 500)
	if err := ui.OpenOverlay(popup.ID); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget("inner-last-button") {
		t.Fatal("popover carousel rejected focus")
	}
	if !popup.Open || ui.byID["inner"].Carousel.Index != 1 || ui.byID["carousel"].Carousel.Index != 0 {
		t.Fatal("focus reveal crossed the popover boundary")
	}
	if !ui.FocusWidget("after") || popup.Open {
		t.Fatal("carousel reveal changed existing non-modal outside-focus behaviour")
	}
}

func TestCarouselFocusRejectsUnavailableAncestors(t *testing.T) {
	for _, blocked := range []string{"hidden", "disabled", "inert", "collapsed"} {
		t.Run(blocked, func(t *testing.T) {
			ui := carouselSizingUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"", "", ""}})
			carouselSizingStep(t, ui, carouselSizingAction{})
			addWidget(t, ui, &Widget{ID: "container", Kind: FlexKind})
			ui.byID["2-button"].Parent = "container"
			ui.byID["container"].Parent = "2"
			switch blocked {
			case "hidden":
				ui.byID["container"].Hidden = true
			case "disabled":
				ui.byID["container"].Disabled = true
			case "inert":
				ui.byID["container"].Inert = true
			case "collapsed":
				addWidget(t, ui, &Widget{ID: "collapsible", Kind: CollapsibleKind, Parent: "2"})
				addWidget(t, ui, &Widget{ID: "content", Kind: CollapsibleContentKind, Parent: "collapsible"})
				ui.byID["container"].Parent = "content"
			}
			if ui.FocusWidget("2-button") || ui.tabStop(ui.byID["2-button"]) || ui.byID["carousel"].Carousel.Index != 0 {
				t.Fatal("unavailable ancestor allowed offscreen focus reveal")
			}
		})
	}
}

func TestCarouselFocusBlurCallbackCanRedirectOrRemove(t *testing.T) {
	for _, remove := range []bool{false, true} {
		ui := carouselFocusUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"", "", ""}})
		if !ui.FocusWidget("before") {
			t.Fatal("initial focus failed")
		}
		focused := false
		ui.byID["2-button"].OnEvent = func(e Event) { focused = focused || e.Type == Focus }
		ui.byID["before"].OnEvent = func(e Event) {
			if e.Type != Blur {
				return
			}
			if remove {
				if err := ui.Remove("carousel"); err != nil {
					t.Fatal(err)
				}
			} else if !ui.FocusWidget("after") {
				t.Fatal("blur callback could not redirect focus")
			}
		}
		if ui.FocusWidget("2-button") || focused {
			t.Fatal("stale target received focus after blur callback")
		}
		if remove && ui.focused != "" || !remove && ui.focused != "after" {
			t.Fatal("callback focus choice was overwritten")
		}
	}
}

func TestCarouselFocusRedirectDuringNavigationDoesNotPublishStaleChange(t *testing.T) {
	ui := carouselFocusUI(t, carouselSizingFixture{Width: 320, Height: 180, Basis: []string{"", "", ""}})
	menu := &Widget{ID: "menu", Kind: DropdownKind, Parent: "0", Bounds: Rect{W: 80, H: 32}, Options: []SelectOption{{Value: "one", Label: "One"}}}
	addWidget(t, ui, menu)
	if err := ui.OpenMenu(menu.ID); err != nil {
		t.Fatal(err)
	}
	var changes []int
	ui.byID["carousel"].OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value.(CarouselState).Index)
		}
	}
	menu.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false && !ui.FocusWidget("0-button") {
			t.Fatal("close callback could not redirect")
		}
	}
	if err := ui.SetCarouselIndex("carousel", 2); err != nil {
		t.Fatal(err)
	}
	if ui.focused != "0-button" || !reflect.DeepEqual(changes, []int{0}) {
		t.Fatalf("stale navigation notification: focus=%s changes=%v", ui.focused, changes)
	}
}

func TestCarouselFocusRovingTargetBecomesUnavailableInChangeCallback(t *testing.T) {
	for _, restriction := range []string{"disabled", "hidden", "inert"} {
		for _, parent := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/parent=%t", restriction, parent), func(t *testing.T) {
				ui := carouselFixture(t, nil)
				first := &Widget{ID: "radio0", Kind: RadioKind, Parent: "first", Group: "slides", Checked: true, Bounds: Rect{W: 16, H: 16}}
				next := &Widget{ID: "radio1", Kind: RadioKind, Parent: "second", Group: "slides", Bounds: Rect{W: 16, H: 16}}
				addWidget(t, ui, first)
				addWidget(t, ui, next)
				if !ui.FocusWidget(first.ID) {
					t.Fatal("initial radio focus failed")
				}
				selectionChanges := 0
				next.OnEvent = func(e Event) {
					if e.Type == Change {
						selectionChanges++
					}
				}
				ui.byID["carousel"].OnEvent = func(e Event) {
					if e.Type != Change {
						return
					}
					target := next
					if parent {
						target = ui.byID[next.Parent]
					}
					switch restriction {
					case "disabled":
						target.Disabled = true
					case "hidden":
						target.Hidden = true
					case "inert":
						target.Inert = true
					}
				}
				ui.KeyDown(KeyRight, false)
				if !first.Checked || next.Checked || selectionChanges != 0 {
					t.Fatalf("unavailable radio was selected: first=%t next=%t changes=%d", first.Checked, next.Checked, selectionChanges)
				}
			})
		}
	}
}
