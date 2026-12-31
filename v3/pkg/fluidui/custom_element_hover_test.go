package fluidui

import (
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
