package borealis

import (
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestSelectionMicroanimationPaintsIntermediateStates(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, checked := range []bool{false, true} {
			checkbox := fluidui.NewCheckbox("check", fluidui.CheckboxProps{})
			checkbox.Widget.Bounds = fluidui.Rect{W: 16, H: 16}
			state := fluidui.ControlState{State: fluidui.State{Checked: checked, Progress: &fluidui.InteractionProgress{Checked: .5}}}
			g := paintActionContent(t, theme, checkbox, state)
			off, _ := SelectionColors(theme, fluidui.CheckboxKind, fluidui.ControlState{})
			if g.fills[0].ink == off || g.fills[0].ink == theme.Primary || len(g.polygonOpacities) == 0 {
				t.Fatal("checkbox skipped its intermediate fill or mark")
			}
			for _, opacity := range g.polygonOpacities {
				if opacity != .5 {
					t.Fatal("checkmark did not fade in both directions", opacity)
				}
			}
		}
		switcher := fluidui.NewSwitch("switch", fluidui.SwitchProps{})
		switcher.Widget.Bounds = fluidui.Rect{W: 34, H: 20}
		g := paintActionContent(t, theme, switcher, fluidui.ControlState{State: fluidui.State{Checked: true, Progress: &fluidui.InteractionProgress{Checked: .5}}})
		if len(g.fills) != 2 || g.fills[1].bounds.X != 9 || g.fills[1].bounds.W != 16 {
			t.Fatal("switch thumb did not travel between endpoints", g.fills)
		}
		radio := fluidui.NewCheckbox("radio", fluidui.CheckboxProps{})
		radio.Widget.Kind, radio.Widget.Bounds = fluidui.RadioKind, fluidui.Rect{W: 16, H: 16}
		g = paintActionContent(t, theme, radio, fluidui.ControlState{State: fluidui.State{Progress: &fluidui.InteractionProgress{Checked: .5}}})
		if len(g.fills) != 2 || g.fills[1].opacity != .5 || g.fills[1].bounds.W != 5 {
			t.Fatal("radio dot did not fade and settle in place", g.fills)
		}
	}
}

func TestMixedCheckboxDoesNotFlashCheckmarkWhenClearing(t *testing.T) {
	e := fluidui.NewCheckbox("mixed", fluidui.CheckboxProps{})
	e.Widget.Bounds = fluidui.Rect{W: 16, H: 16}
	for _, amount := range []float64{0, .25, .75, 1} {
		g := paintActionContent(t, Light(), e, fluidui.ControlState{State: fluidui.State{Progress: &fluidui.InteractionProgress{Checked: amount}, IndeterminateProgress: &amount}})
		if g.polygons != 0 {
			t.Fatal("clearing a mixed checkbox briefly drew a checkmark")
		}
		if amount > 0 && (len(g.fills) != 2 || g.fills[1].opacity != amount) {
			t.Fatal("mixed mark did not fade", g.fills)
		}
	}
	// Disabling during a mixed-state transition suppresses interaction progress;
	// the old dash must not remain on an already unchecked, unfilled control.
	amount := .5
	g := paintActionContent(t, Light(), e, fluidui.ControlState{State: fluidui.State{Disabled: true, IndeterminateProgress: &amount}})
	if g.polygons != 0 || len(g.fills) != 1 {
		t.Fatal("disabled unchecked control retained a stale mixed mark")
	}
}

func TestDisabledMicroanimationKeepsContentAndFrameTogether(t *testing.T) {
	amount := .5
	state := fluidui.ControlState{State: fluidui.State{Disabled: true, DisabledProgress: &amount}}
	for _, e := range []fluidui.Element{
		fluidui.NewButton("button", "Save", fluidui.ButtonProps{}),
		fluidui.NewButton("icon", "Save", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Check}, IconOnly: true}),
		fluidui.NewSelect("select", fluidui.SelectProps{Value: "a", Options: []fluidui.SelectOption{{Value: "a", Label: "Alpha"}}}),
	} {
		e.Widget.Bounds = fluidui.Rect{W: 140, H: 32}
		g := paintActionContent(t, Light(), e, state)
		for _, call := range append(g.labels, g.icons...) {
			if math.Abs(call.opacity-.725) > 1e-12 {
				t.Fatalf("%s content snapped while its frame faded: %g", e.Widget.Kind, call.opacity)
			}
		}
		for _, opacity := range g.polygonOpacities {
			if math.Abs(opacity-.725) > 1e-12 {
				t.Fatal("custom icon snapped while its action faded", opacity)
			}
		}
	}
}

func TestActionHoverAndSelectionUseSharedProgress(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, kind := range []fluidui.Kind{fluidui.ButtonKind, fluidui.ToggleKind, fluidui.TabKind} {
			e := fluidui.NewButton("action", "Action", fluidui.ButtonProps{Variant: fluidui.Outline})
			e.Widget.Kind, e.Widget.Bounds = kind, fluidui.Rect{W: 140, H: 32}
			paint := func(amount float64) *actionContentGPU {
				return paintActionContent(t, theme, e, fluidui.ControlState{State: fluidui.State{Hovered: true, Checked: true, Progress: &fluidui.InteractionProgress{Hover: amount, Checked: amount}}})
			}
			a, middle, b := paint(0), paint(.5), paint(1)
			fill := func(g *actionContentGPU) color.NRGBA {
				if len(g.fills) == 0 {
					return color.NRGBA{}
				}
				return g.fills[0].ink
			}
			if fill(middle) == fill(a) || fill(middle) == fill(b) {
				t.Fatalf("%s snaps despite shared progress", kind)
			}
		}
	}
}
