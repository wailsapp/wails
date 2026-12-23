package fluidui

import (
	"fmt"
	"image/color"
	"testing"
)

func TestCarouselDirectionAPILookupAndValidation(t *testing.T) {
	ui := NewUI()
	outer := &Widget{ID: "rtl", Kind: FlexKind, Direction: RightToLeft}
	inner := &Widget{ID: "ltr", Kind: FlexKind, Direction: LeftToRight}
	child := &Widget{ID: "child", Kind: FlexKind, Parent: outer.ID}
	for _, w := range []*Widget{outer, inner, child} {
		addWidget(t, ui, w)
	}
	if ui.widgetDirection(child) != RightToLeft {
		t.Fatal("child did not inherit direction")
	}
	child.Parent = inner.ID // Read current retained IDs, not the old cached parent.
	if ui.widgetDirection(child) != LeftToRight {
		t.Fatal("direction used stale parent linkage")
	}
	child.Direction = RightToLeft
	if ui.widgetDirection(child) != RightToLeft {
		t.Fatal("explicit direction did not override parent")
	}
	child.Direction = ""
	child.Parent = ""
	if ui.widgetDirection(child) != LeftToRight {
		t.Fatal("root default was not LTR")
	}
	for _, direction := range []Direction{"auto", "RTL", "sideways"} {
		if err := ui.Add(&Widget{ID: "invalid", Kind: FlexKind, Direction: direction}); err == nil {
			t.Fatalf("Add accepted %q", direction)
		}
		if err := ui.Replace(child.ID, &Widget{Kind: FlexKind, Direction: direction}); err == nil {
			t.Fatalf("Replace accepted %q", direction)
		}
		if ui.byID[child.ID] != child || child.Direction != "" {
			t.Fatal("failed direction validation mutated retained tree")
		}
	}
}

func TestCarouselDirectionRTLRequiresMirroredTrack(t *testing.T) {
	ui := carouselFixture(t, nil)
	ui.byID["carousel"].Direction = RightToLeft
	_ = ui.Layout(Rect{W: 500, H: 400})
	if got := ui.byID["second"].Bounds.X; got != -316 {
		t.Fatalf("RTL next slide X=%g, want -316", got)
	}
}

func TestCarouselDirectionSizingBrowserReference(t *testing.T) {
	testCarouselSizingReference(t, "carousel-rtl-sizing")
}
func TestCarouselDirectionMotionBrowserReference(t *testing.T) {
	testCarouselMotionReference(t, "carousel-rtl-motion", false)
}
func TestCarouselDirectionDragBrowserReference(t *testing.T) {
	testCarouselMotionReference(t, "carousel-rtl-drag", true)
}

func TestCarouselDirectionControlsKeysAndPointer(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []Direction{LeftToRight, RightToLeft} {
			t.Run(fmt.Sprintf("%s/vertical=%t", direction, vertical), func(t *testing.T) {
				ui := carouselFixture(t, &CarouselOptions{Vertical: vertical, ReducedMotion: true})
				w := ui.byID["carousel"]
				w.Direction = direction
				layoutAt(t, ui, 500, 400)
				previous, next := ui.byID["carousel::previous"], ui.byID["carousel::next"]
				previousKey, nextKey := KeyLeft, KeyRight
				if vertical {
					previousKey, nextKey = KeyUp, KeyDown
					if previous.Bounds.Y != -48 || next.Bounds.Y != 196 {
						t.Fatal("vertical control positions changed with direction")
					}
				} else if direction == RightToLeft {
					previousKey, nextKey = KeyRight, KeyLeft
					if previous.Bounds.X != 316 || next.Bounds.X != -48 {
						t.Fatal("RTL controls were not mirrored")
					}
				} else if previous.Bounds.X != -48 || next.Bounds.X != 316 {
					t.Fatal("LTR controls were changed")
				}
				b := ui.worldBounds(next)
				ui.PointerDown(b.X+16, b.Y+16)
				ui.PointerUp(b.X+16, b.Y+16)
				if w.Carousel.Index != 1 {
					t.Fatal("physical Next control did not select logical next slide")
				}
				ui.FocusWidget(w.ID)
				ui.KeyDown(previousKey, false)
				if w.Carousel.Index != 0 {
					t.Fatal("visual previous key selected wrong slide")
				}
				ui.KeyDown(nextKey, false)
				if w.Carousel.Index != 1 {
					t.Fatal("visual next key selected wrong slide")
				}
				ui.KeyDown(KeyEnd, false)
				if w.Carousel.Index != 2 {
					t.Fatal("End stopped following logical slide order")
				}
				ui.KeyDown(KeyHome, false)
				x, y, dx, dy := 200., 190., -110., 0.
				if vertical {
					dx, dy = 0, -110
				} else if direction == RightToLeft {
					dx = 110
				}
				ui.PointerDown(x, y)
				ui.AnimationTime = .05
				ui.PointerMove(x+dx, y+dy)
				ui.PointerUp(x+dx, y+dy)
				if w.Carousel.Index != 1 || w.carouselMotion != nil {
					t.Fatal("visual forward drag did not select logical next slide in reduced motion")
				}
			})
		}
	}
}

type carouselArrowGPU struct {
	*recordingGPU
	paths [][][2]float64
}

func (g *carouselArrowGPU) Line(points [][2]float64, width float64, c color.Color) {
	g.paths = append(g.paths, append([][2]float64(nil), points...))
	g.recordingGPU.Line(points, width, c)
}

func TestCarouselDirectionGPUArrows(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []Direction{LeftToRight, RightToLeft} {
			ui := carouselFixture(t, &CarouselOptions{Vertical: vertical, Loop: true})
			w := ui.byID["carousel"]
			w.Direction = direction
			layoutAt(t, ui, 500, 400)
			r, backend := gpuRoutingRenderer(t, 500, 400, 1, NeutralLight())
			capture := &carouselArrowGPU{recordingGPU: backend}
			r.gpu = capture
			for _, step := range []int{-1, 1} {
				capture.paths = nil
				ui.drawCarouselButton(r, w, ui.byID[carouselControlID(w, step)], step)
				if len(capture.paths) != 2 || len(capture.paths[0]) != 3 {
					t.Fatal("arrow did not route through GPU line operations")
				}
				axis, sign := 0, float64(step)
				if vertical {
					axis = 1
				} else if direction == RightToLeft {
					sign = -sign
				}
				points := capture.paths[0]
				if (points[1][axis]-points[0][axis])*sign <= 0 {
					t.Fatalf("wrong arrow: direction=%s vertical=%t step=%d points=%v", direction, vertical, step, points)
				}
			}
			assertOnlyGPUStorage(t, r)
		}
	}
}

func carouselDirectionParent(t *testing.T, ui *UI) *Widget {
	t.Helper()
	parent := &Widget{ID: "direction-parent", Kind: ScrollAreaKind, Direction: RightToLeft, Bounds: Rect{W: 500, H: 400}}
	addWidget(t, ui, parent)
	ui.byID["carousel"].Parent = parent.ID
	layoutAt(t, ui, 500, 400)
	return parent
}

func TestCarouselDirectionInheritedFlipCancelsStaleRelease(t *testing.T) {
	for _, inherited := range []bool{false, true} {
		for _, active := range []bool{false, true} {
			for _, layout := range []bool{false, true} {
				t.Run(fmt.Sprintf("inherited=%t/active=%t/layout=%t", inherited, active, layout), func(t *testing.T) {
					ui := carouselFixture(t, nil)
					w := ui.byID["carousel"]
					changed := w
					if inherited {
						changed = carouselDirectionParent(t, ui)
					}
					changed.Direction = LeftToRight
					layoutAt(t, ui, 500, 400)
					retained := ui.byID["first-label"]
					x, y := carouselGeometryDrag(t, ui, active)
					events := 0
					ui.OnEvent = func(e Event) {
						if e.Type == Click || e.Type == Change {
							events++
						}
					}
					changed.Direction = RightToLeft
					if layout {
						layoutAt(t, ui, 500, 400)
					}
					ui.PointerUp(x, y)
					if ui.carouselDrag != nil || w.carouselMotion != nil || w.Carousel.Index != 0 || events != 0 {
						t.Fatalf("direction flip retained stale gesture: index=%d events=%d", w.Carousel.Index, events)
					}
					if ui.byID["first-label"] != retained || ui.byID["second"].Bounds.X != -316 {
						t.Fatal("direction flip did not preserve state and mirror restored geometry")
					}
				})
			}
		}
	}
}

func TestCarouselDirectionOnlyEffectiveHorizontalChangesCancel(t *testing.T) {
	for _, mode := range []string{"inherited", "override", "vertical"} {
		for _, drag := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/drag=%t", mode, drag), func(t *testing.T) {
				ui := carouselFixture(t, &CarouselOptions{Vertical: mode == "vertical"})
				parent := carouselDirectionParent(t, ui)
				w := ui.byID["carousel"]
				if mode == "override" {
					w.Direction = LeftToRight
				}
				layoutAt(t, ui, 500, 400)
				if drag {
					carouselGeometryDrag(t, ui, true)
				} else {
					_ = ui.CarouselNext(w.ID)
					stepCarouselSeconds(ui, .05)
				}
				motion, gesture, index := w.carouselMotion, ui.carouselDrag, w.Carousel.Index
				if motion == nil {
					t.Fatal("fixture did not start spring")
				}
				parent.Direction = LeftToRight
				layoutAt(t, ui, 500, 400)
				if mode == "inherited" {
					if w.carouselMotion != nil || ui.carouselDrag != nil {
						t.Fatal("effective direction flip kept old spring or gesture")
					}
				} else if w.carouselMotion != motion || ui.carouselDrag != gesture {
					t.Fatal("unaffected vertical/local override cancelled motion")
				}
				if w.Carousel.Index != index {
					t.Fatal("direction change changed logical selection")
				}
			})
		}
	}
}

func TestCarouselDirectionCancelCallbackPreservesNavigationOrRemoval(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run(fmt.Sprint(remove), func(t *testing.T) {
			ui, button := carouselDragButtonFixture(t)
			ui.PointerDown(200, 140)
			w := ui.byID["carousel"]
			cancels := 0
			button.OnPointer = func(e PointerEvent) bool {
				if e.Phase == PointerCancel {
					cancels++
					if remove {
						_ = ui.Remove(w.ID)
					} else {
						_ = ui.ScrollCarouselTo(w.ID, 1)
					}
				}
				return true
			}
			w.Direction = RightToLeft
			layoutAt(t, ui, 500, 400)
			ui.PointerUp(200, 140)
			if cancels != 1 || ui.carouselDrag != nil {
				t.Fatal("direction change did not cancel once")
			}
			if remove {
				if ui.byID[w.ID] != nil || ui.byID[ui.focused] != nil {
					t.Fatal("cancellation revived removed owner/focus")
				}
				return
			}
			if w.carouselMotion == nil || w.Carousel.Index != 1 {
				t.Fatal("direction change erased callback navigation")
			}
			before := ui.byID["first"].Bounds.X
			stepCarouselSeconds(ui, .1)
			if ui.byID["first"].Bounds.X <= before {
				t.Fatal("callback navigation did not move in the new direction")
			}
		})
	}
}

func TestCarouselDirectionFocusKeepsLogicalOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		ui := carouselFocusUI(t, carouselSizingFixture{Direction: RightToLeft, Width: 300, Height: 180, Basis: []string{"", "", ""}})
		ui.byID["carousel"].Carousel.HideControls = true
		layoutAt(t, ui, 500, 500)
		start, want := "before", []string{"0-button", "1-button", "2-button", "after"}
		if reverse {
			start, want = "after", []string{"2-button", "1-button", "0-button", "before"}
		}
		ui.FocusWidget(start)
		for _, id := range want {
			ui.KeyDown(KeyTab, reverse)
			if ui.focused != id || !ui.available(ui.byID[id]) {
				t.Fatalf("RTL sequential focus=%q want %q available", ui.focused, id)
			}
		}
		if !ui.FocusWidget("1-button") || ui.byID["carousel"].Carousel.Index != 1 || ui.byID["1"].Bounds.X != 0 {
			t.Fatal("programmatic focus did not reveal logical middle slide")
		}
	}
}
