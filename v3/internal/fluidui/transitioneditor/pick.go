package transitioneditor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (e *Editor) pickControls() fluidui.Element {
	pick := fluidui.NewButton("Pick element", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		if e.picking {
			e.CancelPicking()
		} else if err := e.BeginPicking(); err != nil {
			e.fail(err)
		}
	}}).ID(e.id + "-pick").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(32)})
	parent := fluidui.NewButton("Parent", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		if e.attached != nil {
			if w, ok := e.attached.app.Lookup(e.selected); ok {
				e.SetTarget(w.Parent)
			}
		}
	}}).ID(e.id + "-parent").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	parent.Widget.Tooltip = "Select the containing element"
	e.controls["pick"], e.controls["parent"] = pick.Widget, parent.Widget
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, NoShrink: true}, pick, parent).ID(e.id + "-picking")
}

// BeginPicking selects the next clicked element without activating it.
// Escape or CancelPicking leaves the previous selection intact.
func (e *Editor) BeginPicking() error {
	if e.attached == nil {
		return fmt.Errorf("attach a layout before picking an element")
	}
	if err := e.Refresh(); err != nil {
		return err
	}
	err := e.attached.app.BeginElementPick(fluidui.ElementPickOptions{Root: e.attached.root,
		Accept: func(id string) bool { _, ok := e.values[id]; return ok },
		OnFinish: func(id string) {
			e.picking = false
			e.refreshPickControls()
			if id != "" {
				e.SetTarget(id)
				e.controls["status"].Text = "Selected " + id
			} else {
				e.controls["status"].Text = "Selection unchanged."
			}
		},
	})
	if err != nil {
		return err
	}
	e.picking = true
	e.refreshPickControls()
	e.controls["status"].Text = "Click an element · Escape to cancel"
	return nil
}

func (e *Editor) CancelPicking() {
	if e.picking && e.attached != nil {
		e.attached.app.CancelElementPick()
	}
}

func (e *Editor) refreshPickControls() {
	e.controls["pick"].Disabled = e.attached == nil
	e.controls["pick"].Text = "Pick element"
	if e.picking {
		e.controls["pick"].Text = "Cancel picking"
	}
	e.controls["parent"].Disabled = true
	if e.attached != nil {
		if w, ok := e.attached.app.Lookup(e.selected); ok {
			_, selectable := e.values[w.Parent]
			e.controls["parent"].Disabled = !selectable
		}
	}
}
