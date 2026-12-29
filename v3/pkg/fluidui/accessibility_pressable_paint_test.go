package fluidui_test

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// states picks out the wash and the focus ring a pressable widget drew over its box.
func states(ops []paintOp, b fluidui.Rect, theme fluidui.Theme) (wash, ring []paintOp) {
	at := func(c color.Color, a float64) color.NRGBA {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		n.A = uint8(float64(n.A) * a)
		return n
	}
	near := func(x, y color.NRGBA) bool {
		return x.R == y.R && x.G == y.G && x.B == y.B && max(x.A, y.A)-min(x.A, y.A) <= 1
	}
	for _, op := range ops {
		switch {
		case op.kind == "fill" && op.bounds == b && (near(op.ink, at(theme.Foreground, .05)) || near(op.ink, at(theme.Foreground, .1))):
			wash = append(wash, op)
		case op.kind == "border" && op.bounds == b.Inset(-3) && near(op.ink, at(theme.Ring, .5)):
			ring = append(ring, op)
		}
	}
	return wash, ring
}

// pressedWash says whether a wash is the stronger one drawn for a press.
func pressedWash(op paintOp, theme fluidui.Theme) bool {
	want := uint8(float64(color.NRGBAModel.Convert(theme.Foreground).(color.NRGBA).A) * .1)
	return max(op.ink.A, want)-min(op.ink.A, want) <= 1
}

// The hover wash and focus ring of a clickable container follow the corners of the
// box it paints, whoever chose them.
func TestPressableStatesFollowThePanelsCorners(t *testing.T) {
	card := func() fluidui.Element {
		return fluidui.Card(fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200).OnClick(func() {})
	}
	for _, l := range looks() {
		for name, element := range map[string]func() fluidui.Element{
			"card":   card,
			"radius": func() fluidui.Element { return card().Radius(32) },
			"surface": func() fluidui.Element {
				return fluidui.FlexRow(fluidui.Text("Hello")).ID("panel").Size(300, 80).
					Background(fluidui.Solid(scarlet)).Radius(24).OnClick(func() {})
			},
		} {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				s := onScreen(t, l, page(element()))
				s.view.ReducedMotion = true
				b := panelBounds(t, s.view, "panel")
				box, ok := boxFill(s.frame(10), b)
				if !ok {
					t.Fatal("no box painted")
				}
				want := fillRadius(box, b)
				s.view.PointerMove(b.X+5, b.Y+b.H/2)
				s.view.KeyDown(fluidui.KeyTab, false)
				wash, ring := states(s.frame(10), b, l.theme)
				if len(wash) != 1 || len(ring) != 1 {
					t.Fatalf("wash %+v, ring %+v", wash, ring)
				}
				if !near(wash[0].radius, want, .01) || !near(ring[0].radius, want+3, .01) {
					t.Fatalf("box radius %v, wash %v, ring %v", want, wash[0].radius, ring[0].radius)
				}
			})
		}
	}
}

// ShowAs draws a clickable Card or Item in the state asked for, in place of the
// state it is in.
func TestShowAsReachesPressableContainersAndItems(t *testing.T) {
	l := looks()[0]
	l.skin = nil
	for name, element := range map[string]fluidui.Element{
		"card": fluidui.Card(fluidui.Text("Hello")).ID("panel").Size(300, 200).OnClick(func() {}),
		"item": fluidui.Item("Hello").ID("panel").Size(300, 80).OnClick(func() {}),
	} {
		t.Run(name, func(t *testing.T) {
			s := onScreen(t, l, page(element))
			s.view.ReducedMotion = true
			b := panelBounds(t, s.view, "panel")
			show := func(shown *fluidui.ShownState) (wash, ring []paintOp) {
				w, _ := s.view.Lookup("panel")
				w.ShowAs = shown
				return states(s.frame(10), b, l.theme)
			}

			wash, ring := show(&fluidui.ShownState{Hovered: true, Focused: true})
			if len(wash) != 1 || len(ring) != 1 || pressedWash(wash[0], l.theme) {
				t.Fatalf("shown hovered and focused: wash %+v, ring %+v", wash, ring)
			}
			if wash, _ = show(&fluidui.ShownState{Pressed: true}); len(wash) != 1 || !pressedWash(wash[0], l.theme) {
				t.Fatalf("shown pressed: wash %+v", wash)
			}
			x, y := b.X+5, b.Y+b.H/2
			s.view.PointerMove(x, y)
			s.view.KeyDown(fluidui.KeyTab, false)
			if wash, ring = show(&fluidui.ShownState{}); len(wash)+len(ring) != 0 {
				t.Fatalf("shown at rest: wash %+v, ring %+v", wash, ring)
			}
			// A press the user holds is drawn, unless the widget is shown at rest.
			s.view.PointerDown(x, y)
			if wash, _ = show(nil); len(wash) != 1 || !pressedWash(wash[0], l.theme) {
				t.Fatalf("held down: wash %+v", wash)
			}
			if wash, ring = show(&fluidui.ShownState{}); len(wash)+len(ring) != 0 {
				t.Fatalf("held down, shown at rest: wash %+v, ring %+v", wash, ring)
			}
			s.view.PointerUp(x, y)
		})
	}
}
