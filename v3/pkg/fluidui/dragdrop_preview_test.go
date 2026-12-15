//go:build linux || darwin || windows

package fluidui

import (
	"bytes"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"
)

func TestDragBoundsPreservesFullCardAndPainterClip(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui := NewUI()
		half := .5
		bounds := Rect{32, 8, 120, 104}
		event := DragEvent{Source: "card", X: 160, Y: 8, DataType: "card"}
		painted := false
		addWidget(t, ui, &Widget{
			ID: "card", Kind: CustomKind, Bounds: Rect{0, 0, 120, 104}, DragOpacity: &half,
			DragBounds: func(got DragEvent) Rect {
				if got.Source != event.Source || got.X != event.X || got.Y != event.Y || got.DataType != event.DataType {
					t.Fatalf("bounds callback received %+v, want %+v", got, event)
				}
				return bounds
			},
			DragPaint: func(r *Renderer, b Rect) {
				painted = true
				if b != bounds {
					t.Fatalf("painter bounds = %+v, want %+v", b, bounds)
				}
				// A sortable sidebar can impose a stricter viewport boundary,
				// even when its full-size preview extends beyond that boundary.
				r.clip(Rect{0, 0, 110, 128}, 0, func() {
					r.Fill(b.Inset(-20), 0, color.NRGBA{R: 255, A: 255})
					r.Fill(b, 0, color.NRGBA{B: 255, A: 255})
				})
			},
		})
		ui.drag = &dragSession{active: true, event: event}
		ui.drawDrag(r)
		if !painted {
			t.Fatal("custom preview was not painted")
		}
		// The bottom of the card survives the preview clip, and overlapping
		// primitives receive opacity as one group.
		wantOpacityPixel(t, r, 60, 96, color.RGBA{128, 128, 255, 255})
		wantOpacityPixel(t, r, 27, 96, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 20, 96, color.RGBA{255, 128, 128, 255})
		wantOpacityPixel(t, r, 130, 96, color.RGBA{255, 255, 255, 255})
	})
}

func TestDragBoundsRejectsInvalidGeometry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bounds Rect
	}{
		{"zero-width", Rect{20, 20, 0, 80}},
		{"zero-height", Rect{20, 20, 80, 0}},
		{"negative-width", Rect{20, 20, -1, 80}},
		{"negative-height", Rect{20, 20, 80, -1}},
		{"nan-x", Rect{math.NaN(), 20, 80, 80}},
		{"nan-y", Rect{20, math.NaN(), 80, 80}},
		{"nan-width", Rect{20, 20, math.NaN(), 80}},
		{"nan-height", Rect{20, 20, 80, math.NaN()}},
		{"infinite-x", Rect{math.Inf(1), 20, 80, 80}},
		{"infinite-y", Rect{20, math.Inf(-1), 80, 80}},
		{"infinite-width", Rect{20, 20, math.Inf(1), 80}},
		{"infinite-height", Rect{20, 20, 80, math.Inf(1)}},
		{"overflow-right", Rect{math.MaxFloat64, 20, math.MaxFloat64, 80}},
		{"overflow-bottom", Rect{20, math.MaxFloat64, 80, math.MaxFloat64}},
		{"native-coordinate-overflow", Rect{math.MaxFloat32 * 2, 20, 80, 80}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opacityBackends(t, func(t *testing.T, r *Renderer) {
				ui := NewUI()
				before := r.Image()
				addWidget(t, ui, &Widget{
					ID: "card", Kind: CustomKind, Bounds: Rect{0, 0, 120, 104},
					DragBounds: func(DragEvent) Rect { return tc.bounds },
					DragPaint: func(*Renderer, Rect) {
						t.Error("invalid preview reached the painter")
					},
				})
				ui.drag = &dragSession{active: true, event: DragEvent{Source: "card", X: 20, Y: 20}}
				ui.drawDrag(r)
				if !bytes.Equal(before.Pix, r.Image().Pix) {
					t.Fatal("invalid preview changed the image")
				}
			})
		})
	}
}

func TestDragBoundsNilPreservesDefaultPreview(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		for _, tc := range []struct {
			name  string
			width float64
			want  float64
		}{
			{"minimum", 40, 100}, {"source-width", 160, 160}, {"maximum", 300, 240},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r.Clear()
				ui := NewUI()
				addWidget(t, ui, &Widget{ID: "card", Kind: CustomKind, Text: "Study", Bounds: Rect{0, 0, tc.width, 104}})
				ui.drag = &dragSession{active: true, event: DragEvent{Source: "card", X: 8, Y: 12}}
				ui.drawDrag(r)
				got := r.Image()
				r.Clear()
				bounds := Rect{20, 24, tc.want, 36}
				r.clip(bounds.Inset(-8), 0, func() {
					r.WithOpacity(.65, func() {
						r.Button(bounds, "Study", Outline, State{})
					})
				})
				if !bytes.Equal(got.Pix, r.Image().Pix) {
					t.Fatal("default label preview changed")
				}
			})
		}
	})
}

func constrainedDragFixture(t *testing.T) (*UI, *[]Event) {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "body", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 224, 100}, ContentHeight: 400})
	addWidget(t, ui, &Widget{ID: "sidebar", Parent: "body", Kind: ScrollAreaKind, Bounds: Rect{8, 8, 100, 200}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "card", Parent: "sidebar", Kind: LabelKind, Bounds: Rect{4, 4, 70, 24}, Draggable: true, DragType: "card", DragWithin: "sidebar"})
	addWidget(t, ui, &Widget{ID: "inside", Parent: "sidebar", Kind: CustomKind, Bounds: Rect{4, 70, 70, 24}, DropTypes: []string{"card"}})
	addWidget(t, ui, &Widget{ID: "outside", Parent: "body", Kind: CustomKind, Bounds: Rect{130, 12, 80, 36}, DropTypes: []string{"card"}})
	// This unrelated target overlaps the sidebar and would win hit testing
	// without subtree confinement.
	addWidget(t, ui, &Widget{ID: "overlap", Parent: "body", Kind: CustomKind, Bounds: Rect{20, 72, 40, 24}, DropTypes: []string{"card"}})
	var events []Event
	ui.OnEvent = func(event Event) { events = append(events, event) }
	return ui, &events
}

func TestDragWithinRejectsOutsideTargetsAndPreservesPointer(t *testing.T) {
	ui, events := constrainedDragFixture(t)
	ui.PointerDown(20, 20)
	ui.PointerMove(30, 85)
	if state, active := ui.DragState(); !active || state.Target != "inside" {
		t.Fatalf("sidebar target was not selected over an unrelated overlapping target: %+v", state)
	}
	ui.PointerMove(30, 150)
	if state, _ := ui.DragState(); state.Target != "" || state.X != 30 || state.Y != 150 {
		t.Fatalf("clipped sidebar area accepted a target or changed pointer coordinates: %+v", state)
	}
	ui.PointerUp(150, 20)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("release outside the sidebar delivered a drop")
	}
	last := (*events)[len(*events)-1].Value.(DragEvent)
	if last.Dropped || last.Accepted || last.X != 150 || last.Y != 20 {
		t.Fatalf("outside release result = %+v", last)
	}
}

func TestDragWithinLimitsKeyboardTargets(t *testing.T) {
	ui, events := constrainedDragFixture(t)
	ui.setFocus(ui.byID["card"], false)
	ui.KeyDown(KeySpace, false)
	for range 3 {
		ui.KeyDown(KeyRight, false)
		if state, active := ui.DragState(); !active || state.Target != "inside" {
			t.Fatalf("keyboard drag escaped its container: %+v", state)
		}
	}
	ui.KeyDown(KeyEnter, false)
	if !slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("keyboard drag could not drop inside its container")
	}
}

func TestDragNextTargetChoosesDirectionAndRejectsInvalidTargets(t *testing.T) {
	ui, _ := constrainedDragFixture(t)
	addWidget(t, ui, &Widget{ID: "previous", Parent: "sidebar", Kind: CustomKind, Bounds: Rect{4, 35, 70, 24}, DropTypes: []string{"card"}})
	choice := "inside"
	var directions []bool
	ui.byID["card"].DragNextTarget = func(reverse bool) string {
		directions = append(directions, reverse)
		if reverse {
			return "previous"
		}
		return choice
	}
	ui.setFocus(ui.byID["card"], false)
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyRight, false)
	if state, _ := ui.DragState(); state.Target != "inside" {
		t.Fatalf("custom forward target = %q", state.Target)
	}
	for _, invalid := range []string{"", "outside", "missing", "card"} {
		choice = invalid
		ui.KeyDown(KeyRight, false)
		if state, _ := ui.DragState(); state.Target != "inside" {
			t.Fatalf("invalid custom target %q replaced current target: %+v", invalid, state)
		}
	}
	ui.KeyDown(KeyLeft, false)
	if state, _ := ui.DragState(); state.Target != "previous" {
		t.Fatalf("custom reverse target = %q", state.Target)
	}
	if !slices.Equal(directions, []bool{false, false, false, false, false, true}) {
		t.Fatalf("custom navigation directions = %v", directions)
	}
	ui.byID["card"].DragNextTarget = func(bool) string {
		ui.CancelDrag()
		return "inside"
	}
	ui.KeyDown(KeyRight, false)
	if _, active := ui.DragState(); active {
		t.Fatal("custom target callback cancellation was lost")
	}
}

func TestDragWithinAutoScrollUsesVisibleEdgeAndStaysInside(t *testing.T) {
	ui, _ := constrainedDragFixture(t)
	body, sidebar := ui.byID["body"], ui.byID["sidebar"]
	ui.PointerDown(20, 20)
	ui.PointerMove(30, 40)
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if sidebar.ScrollY <= 0 || body.ScrollY != 0 {
		t.Fatalf("visible bottom edge scrolled sidebar/body by %g/%g", sidebar.ScrollY, body.ScrollY)
	}
	previous := sidebar.ScrollY
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(220, 98)
	if sidebar.ScrollY != previous || body.ScrollY != 0 {
		t.Fatal("pointer over the main content scrolled a restricted drag")
	}
	if err := ui.ScrollTo(sidebar.ID, 0, 500); err != nil {
		t.Fatal(err)
	}
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if body.ScrollY != 0 {
		t.Fatal("sidebar at its scroll limit passed edge scrolling to the body")
	}
	ui.byID["card"].DragWithin = ""
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if body.ScrollY <= 0 {
		t.Fatal("unrestricted drag no longer scrolls an ancestor at its edge")
	}
}

func TestDragWithinClipsGhostAndHighlightToVisibleContainer(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		ui, _ := constrainedDragFixture(t)
		one := 1.
		source := ui.byID["card"]
		source.DragOpacity = &one
		source.DragBounds = func(DragEvent) Rect { return Rect{0, 0, 200, 128} }
		source.DragPaint = func(r *Renderer, b Rect) { r.Fill(b, 0, color.NRGBA{B: 255, A: 255}) }
		event := DragEvent{Source: "card", Target: "inside", Accepted: true, X: 30, Y: 85}
		ui.drag = &dragSession{active: true, event: event}
		ui.drawDrag(r)
		wantOpacityPixel(t, r, 30, 85, color.RGBA{0, 0, 255, 255})
		wantOpacityPixel(t, r, 30, 110, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 130, 85, color.RGBA{255, 255, 255, 255})
		// Keyboard dragging has only a highlight; deliberately oversize its
		// target to verify confinement independently of the ghost.
		r.Clear()
		ui.drag.keyboard = true
		ui.byID["inside"].Bounds = Rect{0, 0, 180, 120}
		ui.drawDrag(r)
		if got := r.Image().RGBAAt(30, 85); got.R == 255 && got.G == 255 && got.B == 255 {
			t.Fatal("visible drop highlight disappeared")
		}
		wantOpacityPixel(t, r, 30, 110, color.RGBA{255, 255, 255, 255})
		wantOpacityPixel(t, r, 130, 85, color.RGBA{255, 255, 255, 255})
	})
}

func TestDragWithinMissingOrHiddenContainerSuppressesDrag(t *testing.T) {
	for _, missing := range []bool{false, true} {
		opacityBackends(t, func(t *testing.T, r *Renderer) {
			ui, _ := constrainedDragFixture(t)
			if missing {
				ui.byID["card"].DragWithin = "missing"
			} else {
				ui.byID["sidebar"].Hidden = true
			}
			ui.byID["card"].DragPaint = func(*Renderer, Rect) { t.Error("unavailable container painted a ghost") }
			event := DragEvent{Source: "card", Target: "inside", DataType: "card", Accepted: true, X: 30, Y: 85}
			ui.drag = &dragSession{active: true, event: event}
			before := r.Image()
			ui.drawDrag(r)
			if !bytes.Equal(before.Pix, r.Image().Pix) || ui.dropTarget(event) != nil || ui.acceptsDrop(ui.byID["inside"], event) {
				t.Fatal("unavailable drag container allowed painting or a drop")
			}
		})
	}
}
