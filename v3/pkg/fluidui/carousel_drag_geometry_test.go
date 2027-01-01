package fluidui

import (
	"fmt"
	"testing"
)

func carouselGeometryDrag(t *testing.T, ui *UI, active bool) (float64, float64) {
	t.Helper()
	w := ui.byID["carousel"]
	b := ui.worldBounds(w)
	x, y := b.X+200, b.Y+140
	ui.PointerDown(x, y)
	delta := 4.
	if active {
		delta = 110
	}
	if w.Carousel.Vertical {
		y -= delta
	} else {
		x -= delta
	}
	ui.AnimationTime += .05
	ui.PointerMove(x, y)
	if ui.carouselDrag == nil || ui.carouselDrag.active != active {
		t.Fatalf("gesture did not start: %+v", ui.carouselDrag)
	}
	return x, y
}

func TestCarouselDragGeometryChangesCancelBeforeRelease(t *testing.T) {
	mutations := []struct {
		name string
		edit func(*testing.T, *UI)
	}{
		{"width", func(_ *testing.T, ui *UI) { ui.byID["carousel"].Bounds.W += 100 }},
		{"height", func(_ *testing.T, ui *UI) { ui.byID["carousel"].Bounds.H += 80 }},
		{"location", func(_ *testing.T, ui *UI) { ui.byID["carousel"].Bounds.X += 40 }},
		{"orientation", func(_ *testing.T, ui *UI) {
			ui.byID["carousel"].Carousel.Vertical = !ui.byID["carousel"].Carousel.Vertical
		}},
		{"loop", func(_ *testing.T, ui *UI) { ui.byID["carousel"].Carousel.Loop = !ui.byID["carousel"].Carousel.Loop }},
		{"gap", func(_ *testing.T, ui *UI) { ui.byID["carousel"].Carousel.Gap = 24 }},
		{"hidden-slide", func(_ *testing.T, ui *UI) { ui.byID["second"].Hidden = true }},
		{"ordered-slides", func(_ *testing.T, ui *UI) {
			first, second := -1, -1
			for i, w := range ui.widgets {
				if w.ID == "second" {
					first = i
				}
				if w.ID == "third" {
					second = i
				}
			}
			ui.widgets[first], ui.widgets[second] = ui.widgets[second], ui.widgets[first]
		}},
		{"added-slide", func(t *testing.T, ui *UI) {
			addWidget(t, ui, &Widget{ID: "fourth", Parent: "carousel", Kind: FlexKind})
		}},
		{"removed-slide", func(t *testing.T, ui *UI) {
			if err := ui.Remove("third"); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, mutation := range mutations {
		for _, vertical := range []bool{false, true} {
			for _, active := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/vertical=%t/active=%t", mutation.name, vertical, active), func(t *testing.T) {
					ui := carouselFixture(t, &CarouselOptions{Vertical: vertical, Loop: vertical})
					checkCarouselGeometryCancellation(t, ui, active, mutation.edit)
				})
			}
		}
	}
}

func checkCarouselGeometryCancellation(t *testing.T, ui *UI, active bool, edit func(*testing.T, *UI)) {
	t.Helper()
	retained := ui.byID["first-label"]
	x, y := carouselGeometryDrag(t, ui, active)
	events := 0
	ui.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change {
			events++
		}
	}
	edit(t, ui)
	layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
	if ui.carouselDrag != nil {
		t.Error("layout retained gesture with obsolete geometry")
	}
	ui.PointerUp(x, y)
	if ui.byID["carousel"].Carousel.Index != 0 || events != 0 {
		t.Fatalf("stale release navigated or clicked: index=%d events=%d", ui.byID["carousel"].Carousel.Index, events)
	}
	if ui.byID["first-label"] != retained || retained.Text != "first" || ui.byID["first"].Bounds.X != 0 || ui.byID["first"].Bounds.Y != 0 {
		t.Fatal("cancellation did not restore the selected slide and retained child state")
	}
}

func TestCarouselDragGeometryChecksInputWithoutLayout(t *testing.T) {
	for _, active := range []bool{false, true} {
		ui := carouselFixture(t, nil)
		x, y := carouselGeometryDrag(t, ui, active)
		events := 0
		ui.OnEvent = func(e Event) {
			if e.Type == Click || e.Type == Change {
				events++
			}
		}
		ui.byID["carousel"].Bounds.W += 100
		ui.PointerUp(x, y)
		if ui.carouselDrag != nil || ui.byID["carousel"].Carousel.Index != 0 || events != 0 {
			t.Fatalf("stale input without layout was not consumed (active=%t): events=%d", active, events)
		}
	}
}

func TestCarouselDragGeometryUnchangedLayoutRetainsGesture(t *testing.T) {
	for _, active := range []bool{false, true} {
		ui := carouselFixture(t, nil)
		x, y := carouselGeometryDrag(t, ui, active)
		drag := ui.carouselDrag
		ui.byID["carousel"].Carousel.Gap = 16 // Same effective default gap.
		ui.byID["first-label"].Text = "edited"
		for i := 0; i < 3; i++ {
			layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
			ui.PointerMove(x, y)
			if ui.carouselDrag != drag {
				t.Fatal("unchanged geometry cancelled the gesture")
			}
		}
		clicks := 0
		ui.OnEvent = func(e Event) {
			if e.Type == Click {
				clicks++
			}
		}
		ui.PointerUp(x, y)
		wantIndex, wantClicks := 0, 1
		if active {
			wantIndex, wantClicks = 1, 0
		}
		if ui.byID["carousel"].Carousel.Index != wantIndex || clicks != wantClicks {
			t.Fatalf("valid release changed behavior: index=%d clicks=%d", ui.byID["carousel"].Carousel.Index, clicks)
		}
	}
}

func TestCarouselDragGeometryAncestorChangeAndRemoval(t *testing.T) {
	for _, edit := range []string{"parent-move", "scroll-offset", "dialog-parent-move", "popover-parent-move", "reparent", "remove-owner", "hidden-owner"} {
		t.Run(edit, func(t *testing.T) {
			ui := carouselFixture(t, nil)
			addWidget(t, ui, &Widget{ID: "parent", Kind: ScrollAreaKind, Bounds: Rect{W: 500, H: 400}})
			addWidget(t, ui, &Widget{ID: "other", Kind: ScrollAreaKind, Bounds: Rect{X: 700, W: 500, H: 400}})
			ui.byID["carousel"].Parent = "parent"
			if edit == "dialog-parent-move" || edit == "popover-parent-move" {
				kind := DialogKind
				if edit == "popover-parent-move" {
					kind = PopoverKind
				}
				addWidget(t, ui, &Widget{ID: "overlay", Parent: "parent", Kind: kind, Bounds: Rect{W: 500, H: 400}, Open: true})
				ui.byID["carousel"].Parent = "overlay"
			}
			layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
			x, y := carouselGeometryDrag(t, ui, true)
			events := 0
			ui.OnEvent = func(e Event) {
				if e.Type == Click || e.Type == Change {
					events++
				}
			}
			switch edit {
			case "parent-move", "dialog-parent-move", "popover-parent-move":
				ui.byID["parent"].Bounds.X += 40
			case "scroll-offset":
				ui.byID["parent"].ScrollY += 20
			case "reparent":
				ui.byID["carousel"].Parent = "other"
			case "remove-owner":
				if err := ui.Remove("carousel"); err != nil {
					t.Fatal(err)
				}
			case "hidden-owner":
				ui.byID["carousel"].Hidden = true
			}
			if edit != "scroll-offset" {
				layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
			}
			ui.PointerUp(x, y)
			if ui.carouselDrag != nil || events != 0 {
				t.Fatalf("stale release survived %s: events=%d", edit, events)
			}
		})
	}
}

func TestCarouselDragGeometryIgnoresPresentationAnimation(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.Motion = DefaultMotion()
	ui.StepEffects()
	ui.byID["carousel"].Bounds.X += 20
	layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
	x, y := carouselGeometryDrag(t, ui, true)
	drag := ui.carouselDrag
	ui.AnimationTime = .1
	ui.StepEffects()
	layoutAt(t, ui, ui.Viewport.W, ui.Viewport.H)
	ui.PointerMove(x, y)
	if ui.carouselDrag != drag {
		t.Fatal("presentation animation cancelled stable layout geometry")
	}
}
