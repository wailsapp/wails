package fluidui

import (
	"slices"
	"testing"
	"time"
)

// hoverProbe counts the pointer entering it, and runs move from its Update once.
type hoverProbe struct {
	entered int
	move    func()
}

func (p *hoverProbe) Measure(ElementConstraints) ElementSize {
	return ElementSize{Width: 50, Height: 50}
}
func (p *hoverProbe) Layout(ElementSize)                  {}
func (p *hoverProbe) Paint(*Renderer, CustomPaintContext) {}
func (p *hoverProbe) Update(CustomElementContext, time.Duration) bool {
	if p.move == nil {
		return false
	}
	p.move()
	p.move = nil
	return true
}
func (p *hoverProbe) HandleEvent(_ CustomElementContext, e CustomElementEvent) bool {
	if e.Kind == CustomPointerEnter {
		p.entered++
	}
	return false
}

// The custom elements an update steps share one search for what is under the pointer,
// and an element's own code may move things: an element moved under a still pointer by
// another's Update is told the pointer has entered it.
func TestACustomElementMovedUnderThePointerIsEntered(t *testing.T) {
	ui := NewUI()
	mover, moved := &hoverProbe{}, &hoverProbe{}
	if err := ui.AddTree(idNewCustomElement("mover", mover, CustomElementOptions{})); err != nil {
		t.Fatal(err)
	}
	if err := ui.AddTree(idNewCustomElement("moved", moved, CustomElementOptions{})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	ui.byID["mover"].Bounds = Rect{X: 0, Y: 0, W: 50, H: 50}
	ui.byID["moved"].Bounds = Rect{X: 300, Y: 300, W: 50, H: 50}
	ui.PointerMove(100, 100)
	ui.Update(time.Second / 60)
	if moved.entered != 0 {
		t.Fatal("entered while elsewhere")
	}
	mover.move = func() { ui.byID["moved"].Bounds = Rect{X: 75, Y: 75, W: 50, H: 50} }
	ui.Update(2 * time.Second / 60)
	if moved.entered != 1 {
		t.Fatalf("entered %d times after being moved under the pointer", moved.entered)
	}
}

// motionProbe keeps the horizontal position of each pointer event it is given.
type motionProbe struct {
	quietElement
	at []float64
}

func (p *motionProbe) Measure(ElementConstraints) ElementSize {
	return ElementSize{Width: 50, Height: 50}
}
func (p *motionProbe) HandleEvent(_ CustomElementContext, e CustomElementEvent) bool {
	if e.Kind == CustomPointer {
		p.at = append(p.at, e.Pointer.X)
	}
	return true
}

// A host repeats the pointer's position after each repaint, for what moved under it. A
// custom element that heard of that as motion was repainted, so a pointer resting on one
// kept the window drawing for as long as it was there.
func TestAPointerRestingOnACustomElementLetsTheHostRest(t *testing.T) {
	ui, probe := NewUI(), &motionProbe{}
	if err := ui.AddTree(idNewCustomElement("probe", probe, CustomElementOptions{})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	bounds := &ui.byID["probe"].Bounds
	*bounds = Rect{W: 50, H: 50}
	frame := 0
	update := func() bool {
		frame++
		return ui.Update(time.Duration(frame) * time.Second / 60)
	}
	heard := func(want ...float64) {
		t.Helper()
		if !slices.Equal(probe.at, want) {
			t.Fatalf("heard of the pointer at %v, not %v", probe.at, want)
		}
		probe.at = nil
	}

	ui.PointerMove(10, 10)
	update()
	heard(10)
	for range 3 {
		ui.PointerMove(10, 10)
		if update() {
			t.Fatal("a resting pointer asks for a repaint")
		}
	}
	heard()

	ui.PointerMove(20, 10)
	update()
	heard(20)

	// The element moving under the pointer is motion to it.
	bounds.X = 5
	ui.PointerMove(20, 10)
	update()
	heard(15)

	// So is coming back to where it last hovered, after a press took it elsewhere.
	ui.PointerDown(20, 10)
	ui.PointerMove(30, 10)
	ui.PointerUp(30, 10)
	update()
	probe.at = nil
	ui.PointerMove(20, 10)
	update()
	heard(15)

	// And so is the pointer being on it again after it left, both without moving.
	for _, disabled := range []bool{true, false} {
		ui.byID["probe"].Disabled = disabled
		update()
	}
	ui.PointerMove(20, 10)
	update()
	heard(15)
}
