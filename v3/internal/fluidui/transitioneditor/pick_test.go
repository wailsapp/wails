package transitioneditor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestPickSelectsAndEditsOnlyClickedElement(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	if err := e.BeginPicking(); err != nil {
		t.Fatal(err)
	}
	b, _ := app.Bounds(input.Widget.ID)
	app.PointerMove(b.X+10, b.Y+10)
	app.PointerDown(b.X+10, b.Y+10)
	app.PointerUp(b.X+10, b.Y+10)
	if e.Selected() != input.Widget.ID || e.picking || input.Widget.Text != "keep this draft" {
		t.Fatal("did not select retained input safely")
	}
	e.change(func(timing *fluidui.Transition) { timing.Duration = .7 })
	if input.Widget.LayoutGroup == nil || input.Widget.LayoutGroup.Duration != .7 || card.Widget.LayoutGroup.Duration != .24 {
		t.Fatal("edit applied to wrong target")
	}
	if err := app.Focus(e.id + "-parent"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyEnter, false)
	if e.Selected() != card.Widget.ID {
		t.Fatal("parent navigation failed")
	}
	if err := e.BeginPicking(); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyEscape, false)
	if e.picking || e.Selected() != card.Widget.ID {
		t.Fatal("cancel changed selection")
	}
	if err := e.BeginPicking(); err != nil {
		t.Fatal(err)
	}
	e.Detach()
	if e.picking || !e.controls["pick"].Disabled {
		t.Fatal("detach left picker armed")
	}
}
