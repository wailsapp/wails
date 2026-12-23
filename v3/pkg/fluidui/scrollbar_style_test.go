package fluidui

import (
	"image/color"
	"math"
	"testing"
	"time"
)

func scrollbarFixture(t *testing.T, style ScrollbarStyle) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Scrollbars = style
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{X: 10, Y: 10, W: 200, H: 100}, ContentHeight: 600}
	if err := ui.Add(area); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return ui, area
}

func TestVisibleScrollbarsKeepTheirGeometry(t *testing.T) {
	ui, area := scrollbarFixture(t, ScrollbarStyle{})
	bar, thumb, ok := ui.scrollBar(area, false)
	if !ok {
		t.Fatal("no bar")
	}
	if bar.W != 10 || thumb.X != bar.X+2 || thumb.W != 7 {
		t.Fatalf("bar %+v thumb %+v", bar, thumb)
	}
	if a := ui.scrollbarAlpha(area, ui.scrollbarStyle(area)); a != 1 {
		t.Fatalf("a visible bar has opacity %g", a)
	}
}

func TestOverlayScrollbarsShowWhileScrolledAndFade(t *testing.T) {
	ui, area := scrollbarFixture(t, ScrollbarStyle{Mode: ScrollbarsOverlay})
	style := ui.scrollbarStyle(area)
	if a := ui.scrollbarAlpha(area, style); a != 0 {
		t.Fatalf("an idle overlay bar has opacity %g before any scroll", a)
	}
	ui.Update(time.Second)
	if err := ui.ScrollTo(area.ID, 0, 120); err != nil {
		t.Fatal(err)
	}
	if a := ui.scrollbarAlpha(area, style); a != 1 {
		t.Fatalf("a scrolled overlay bar has opacity %g", a)
	}
	ui.Update(time.Second + 1100*time.Millisecond) // (past the delay: fading)
	if !ui.stepScrollbars() {
		t.Fatal("a fading bar does not ask for frames")
	}
	if a := ui.scrollbarAlpha(area, style); a <= 0 || a >= 1 {
		t.Fatalf("a fading bar has opacity %g", a)
	}
	ui.Update(time.Second + 1500*time.Millisecond)
	if a := ui.scrollbarAlpha(area, style); a != 0 {
		t.Fatalf("a faded bar has opacity %g", a)
	}
	if ui.stepScrollbars() {
		t.Fatal("a faded bar asks for frames")
	}
	// the pointer over the area shows it again, and over the bar thickens it
	ui.PointerMove(100, 50)
	if a := ui.scrollbarAlpha(area, style); a != 1 {
		t.Fatalf("a hovered bar has opacity %g", a)
	}
	bar, thumb, _ := ui.scrollBar(area, false)
	if thumb.W != 7 {
		t.Fatalf("thumb %+v away from the bar", thumb)
	}
	ui.PointerMove(bar.X+bar.W/2, bar.Y+bar.H/2)
	if _, thumb, _ = ui.scrollBar(area, false); thumb.W != 11 || thumb.X+thumb.W != bar.X+bar.W-scrollbarInset {
		t.Fatalf("thumb %+v over the bar %+v", thumb, bar)
	}
}

func TestOverlayScrollbarsSuitTheTheme(t *testing.T) {
	style := ScrollbarStyle{Mode: ScrollbarsOverlay}
	if thumb, _ := style.colors(NeutralDark()); thumb != (color.NRGBA{255, 255, 255, 0x80}) {
		t.Fatalf("dark thumb %v", thumb)
	}
	if thumb, track := style.colors(NeutralLight()); thumb != (color.NRGBA{0, 0, 0, 0x80}) || track != (color.NRGBA{0, 0, 0, 0x14}) {
		t.Fatalf("light thumb %v track %v", thumb, track)
	}
	style.Thumb = color.NRGBA{1, 2, 3, 4}
	if thumb, _ := style.colors(NeutralLight()); thumb != style.Thumb {
		t.Fatalf("thumb %v", thumb)
	}
	if never := (ScrollbarStyle{Mode: ScrollbarsOverlay, HideDelay: -1}); never.alphaAt(0, 100) != 1 {
		t.Fatal("a bar that never hides hid")
	}
}

// roomyFixture has a thumb well above the minimum, with room to shrink.
func roomyFixture(t *testing.T, style ScrollbarStyle) (*UI, *Widget) {
	t.Helper()
	ui, area := scrollbarFixture(t, style)
	area.ContentHeight = 300
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return ui, area
}

// scrollPast drags the area past an end with a trackpad and holds it there.
func scrollPast(t *testing.T, ui *UI, area *Widget, x, y, dx, dy float64) {
	t.Helper()
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollBegin, Precise: true})
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy, Phase: ScrollUpdate, Precise: true})
	state, err := ui.ScrollState(area.ID)
	if err != nil {
		t.Fatal(err)
	}
	if state.Overscroll == (ScrollOffset{}) {
		t.Fatalf("the area did not stretch: %+v", state)
	}
}

func TestThumbShrinksAgainstTheEndItReachedWhileStretched(t *testing.T) {
	for _, mode := range []ScrollbarMode{ScrollbarsVisible, ScrollbarsOverlay} {
		ui, area := roomyFixture(t, ScrollbarStyle{Mode: mode})
		bar, rest, _ := ui.scrollBar(area, false)

		// At the top: the thumb keeps its top and gives up its bottom.
		scrollPast(t, ui, area, 50, 50, 0, -80)
		over := -area.scrollMotion.y.over
		_, thumb, ok := ui.scrollBar(area, false)
		if !ok || thumb.Y != rest.Y {
			t.Fatalf("mode %d: the thumb left the top: %+v, was %+v", mode, thumb, rest)
		}
		want := (100 - over) / 300 * (bar.H - 2)
		if want <= scrollbarMinThumb {
			t.Fatalf("the test wants a thumb above the minimum, not %g", want)
		}
		if math.Abs(thumb.H-want) > 1e-9 || thumb.H >= rest.H {
			t.Fatalf("mode %d: thumb %g tall, want (visible-overhang)/total of the track: %g", mode, thumb.H, want)
		}
		ui.HandleScroll(ScrollInput{Phase: ScrollCancel})

		// At the bottom: the other way about.
		if err := ui.ScrollTo(area.ID, 0, 200); err != nil {
			t.Fatal(err)
		}
		_, end, _ := ui.scrollBar(area, false)
		scrollPast(t, ui, area, 50, 50, 0, 80)
		_, thumb, _ = ui.scrollBar(area, false)
		if thumb.H >= end.H || math.Abs(thumb.Y+thumb.H-(end.Y+end.H)) > 1e-9 {
			t.Fatalf("mode %d: the thumb left the bottom: %+v, was %+v", mode, thumb, end)
		}
	}
}

func TestThumbStaysVisibleHoweverFarItIsStretched(t *testing.T) {
	ui, area := roomyFixture(t, ScrollbarStyle{})
	scrollPast(t, ui, area, 50, 50, 0, -1e7) // (the band is stiff: this is as far as it goes)
	_, thumb, ok := ui.scrollBar(area, false)
	if !ok || thumb.H != scrollbarMinThumb {
		t.Fatalf("a band stretched past the viewport leaves a thumb of %+v", thumb)
	}
}

func TestThumbGrowsBackAsTheStretchSpringsBack(t *testing.T) {
	ui, area := roomyFixture(t, ScrollbarStyle{})
	_, rest, _ := ui.scrollBar(area, false)
	scrollPast(t, ui, area, 50, 50, 0, -80)
	_, stretched, _ := ui.scrollBar(area, false)
	ui.HandleScroll(ScrollInput{X: 50, Y: 50, Phase: ScrollEnd, Precise: true})
	ui.StepScroll(.05)
	_, part, _ := ui.scrollBar(area, false)
	if part.H <= stretched.H || part.H >= rest.H {
		t.Fatalf("thumb %g on the way back from %g to %g", part.H, stretched.H, rest.H)
	}
	for range 60 {
		ui.StepScroll(1. / 60)
	}
	if _, thumb, _ := ui.scrollBar(area, false); thumb != rest {
		t.Fatalf("the spring left the thumb at %+v, was %+v", thumb, rest)
	}
}

func TestStretchLeavesTheOtherAxisBarAlone(t *testing.T) {
	ui, area := scrollbarFixture(t, ScrollbarStyle{})
	area.ContentWidth = 800
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	_, rest, _ := ui.scrollBar(area, true)
	scrollPast(t, ui, area, 50, 50, 0, -80)
	if _, thumb, _ := ui.scrollBar(area, true); thumb != rest {
		t.Fatalf("a vertical stretch moved the horizontal thumb: %+v, was %+v", thumb, rest)
	}
}

type thumbSkin struct {
	DefaultSkin
	bounds Rect
}

func (s *thumbSkin) PaintPart(_ *Renderer, part *PartPaint) bool {
	if part.Kind == PartScrollThumb && part.Vertical {
		s.bounds = part.Bounds
	}
	return false
}

// What a skin is handed is the shrunk thumb. pkg/fluidui/skins looks at the paint of each.
func TestSkinIsOfferedTheShrunkThumb(t *testing.T) {
	skin := &thumbSkin{}
	ui, area := roomyFixture(t, ScrollbarStyle{})
	ui.SetSkin(skin)
	_, rest, _ := ui.scrollBar(area, false)
	scrollPast(t, ui, area, 50, 50, 0, -80)
	r, err := newTestRenderer(400, 300, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
	if _, thumb, _ := ui.scrollBar(area, false); skin.bounds != thumb || skin.bounds.H >= rest.H {
		t.Fatalf("the skin was offered %+v, the bar has %+v, at rest %+v", skin.bounds, thumb, rest)
	}
}

// A press on the bar leaves the band, so a drag measures the thumb at rest.
func TestDraggingAStretchedThumbStartsFromTheEnd(t *testing.T) {
	ui, area := roomyFixture(t, ScrollbarStyle{})
	ui.Viewport = Rect{W: 400, H: 300}
	bar, thumb, _ := ui.scrollBar(area, false)
	x := bar.X + bar.W/2
	scrollPast(t, ui, area, 50, 50, 0, -80)
	ui.PointerDown(x, thumb.Y+2)
	if state, _ := ui.ScrollState(area.ID); state.Overscroll != (ScrollOffset{}) {
		t.Fatalf("a press on the bar left the area stretched: %+v", state)
	}
	if _, after, _ := ui.scrollBar(area, false); after != thumb {
		t.Fatalf("thumb %+v, was %+v", after, thumb)
	}
	ui.PointerUp(x, thumb.Y+2)
}
