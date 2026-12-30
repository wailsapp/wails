package fluidui

import (
	"testing"
	"time"
)

type quietElement struct{}

func (quietElement) Measure(ElementConstraints) ElementSize { return ElementSize{} }
func (quietElement) Layout(ElementSize)                     {}
func (quietElement) Paint(*Renderer, CustomPaintContext)    {}

type polledElement struct{ quietElement }

func (polledElement) Update(CustomElementContext, time.Duration) bool { return false }

func TestCustomElementsOnlyKeepAHostAwakeForTheirOwnUpdate(t *testing.T) {
	for _, test := range []struct {
		name    string
		element CustomElement
		pending bool
	}{
		{"with no Update", quietElement{}, false},
		{"with an Update", polledElement{}, true},
	} {
		ui := NewUI()
		if err := ui.AddTree(idNewCustomElement("element", test.element, CustomElementOptions{})); err != nil {
			t.Fatal(err)
		}
		if got := ui.HasPendingTimers(); got != test.pending {
			t.Errorf("%s: pending %v", test.name, got)
		}
		// Something an element was asked to do is still to be done.
		ui.byID["element"].custom.dirty = true
		if !ui.HasPendingTimers() {
			t.Errorf("%s: an invalidated element is left waiting", test.name)
		}
	}
}
