package fluidui

import "fmt"

// ElementPickOptions scopes a one-shot inspection gesture. Accept may exclude
// editor chrome. OnFinish receives the selected ID, or an empty ID on cancel.
// Picking includes disabled controls and decorations, but skips hidden/inert
// subtrees. It never activates or focuses the inspected control.
type ElementPickOptions struct {
	Root     string
	Accept   func(string) bool
	OnFinish func(string)
}

type elementPick struct {
	options ElementPickOptions
	pressed *Widget
	hover   *Widget
}

func (ui *UI) BeginElementPick(options ElementPickOptions) error {
	if options.Root != "" && ui.byID[options.Root] == nil {
		return fmt.Errorf("unknown inspection root %q", options.Root)
	}
	ui.CancelPointer()
	ui.CloseSelect()
	ui.elementPick = &elementPick{options: options}
	return nil
}

func (ui *UI) CancelElementPick() { ui.finishElementPick("") }

func (ui *UI) finishElementPick(id string) {
	p := ui.elementPick
	ui.elementPick = nil
	if p != nil && p.options.OnFinish != nil {
		p.options.OnFinish(id)
	}
}

func (ui *UI) elementPickHit(x, y float64) *Widget {
	p := ui.elementPick
	if p == nil || !ui.Viewport.Contains(x, y) || ui.selectMenu != nil {
		return nil
	}
	modal := ui.topModal()
	order := ui.paintOrder()
	for i := len(order) - 1; i >= 0; i-- {
		w := order[i]
		if modal != nil && !ui.descendant(w, modal.ID) {
			continue
		}
		if !ui.visible(w) || ui.inert(w) || !ui.pointVisible(w, x, y) || !ui.containsPoint(w, x, y) {
			continue
		}
		// An excluded foreground widget must not expose a target behind it.
		if p.options.Root != "" && !ui.descendant(w, p.options.Root) || p.options.Accept != nil && !p.options.Accept(w.ID) {
			return nil
		}
		return w
	}
	return nil
}

func (ui *UI) elementPickMove(x, y float64) bool {
	if p := ui.elementPick; p != nil {
		p.hover = ui.elementPickHit(x, y)
		return p.hover != nil || p.pressed != nil
	}
	return false
}

func (ui *UI) elementPickDown(x, y float64) bool {
	if p := ui.elementPick; p != nil {
		p.pressed = ui.elementPickHit(x, y)
		p.hover = p.pressed
		return p.pressed != nil
	}
	return false
}

func (ui *UI) elementPickUp(x, y float64) bool {
	if p := ui.elementPick; p != nil && p.pressed != nil {
		pressed := p.pressed
		p.pressed = nil
		if ui.elementPickHit(x, y) == pressed {
			ui.finishElementPick(pressed.ID)
		}
		return true
	}
	return false
}
