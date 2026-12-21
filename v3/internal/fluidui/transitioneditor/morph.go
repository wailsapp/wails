package transitioneditor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type morphPair struct {
	a, b                fluidui.ComponentMorph
	haveA, haveB, nextB bool
}

// MorphConfiguration stores both captured endpoints and their layout timing.
// Applications own persistence and can restore either endpoint with MorphComponent.
type MorphConfiguration struct {
	A      fluidui.ComponentMorph `json:"a"`
	B      fluidui.ComponentMorph `json:"b"`
	Timing fluidui.Transition     `json:"timing"`
}

// MorphStates returns independent copies of a complete captured pair.
func (e *Editor) MorphStates(id string) (a, b fluidui.ComponentMorph, ok bool) {
	pair := e.morphs[id]
	if pair == nil || !pair.haveA || !pair.haveB {
		return a, b, false
	}
	return pair.a.Clone(), pair.b.Clone(), true
}

// MorphJSON exports both states and their current layout timing as JSON.
// Unlike Code, this includes the captured component geometry and surfaces.
func (e *Editor) MorphJSON(id string) ([]byte, error) {
	a, b, ok := e.MorphStates(id)
	if !ok {
		return nil, fmt.Errorf("component %q needs both morph states captured", id)
	}
	timing, ok := e.morphTiming(id)
	if !ok {
		return nil, fmt.Errorf("component %q is no longer inspected", id)
	}
	return json.MarshalIndent(MorphConfiguration{A: a, B: b, Timing: timing}, "", "  ")
}

// LoadMorphJSON restores an exported A/B pair without starting a preview.
// Both endpoints are checked against the attached live component before either
// saved state or timing changes. Application values remain untouched.
func (e *Editor) LoadMorphJSON(id string, data []byte) error {
	if _, err := e.attachedWidget(id); err != nil {
		return err
	}
	var saved MorphConfiguration
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}
	for _, endpoint := range []fluidui.ComponentMorph{saved.A, saved.B} {
		if err := e.attached.app.ValidateComponentMorph(id, endpoint, saved.Timing); err != nil {
			return err
		}
	}
	if err := e.applyTiming(id, saved.Timing); err != nil {
		return err
	}
	e.morphs[id] = &morphPair{a: saved.A.Clone(), b: saved.B.Clone(), haveA: true, haveB: true, nextB: true}
	e.values[id] = clone(saved.Timing)
	e.refresh()
	return nil
}

func (e *Editor) morphControls() fluidui.Element {
	action := func(key, label string, fn func()) fluidui.Element {
		button := fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: fn}).ID(e.id + "-" + key).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(32)})
		e.controls[key] = button.Widget
		return button
	}
	copyStates := fluidui.NewButton("Copy states", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
		data, err := e.MorphJSON(e.selected)
		if err == nil {
			err = e.copyText(string(data))
		}
		if err != nil {
			e.fail(err)
			return
		}
		e.controls["status"].Text = "Copied morph states and timing as JSON."
	}}).ID(e.id + "-copy-states").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true})
	e.controls["copy-states"] = copyStates.Widget
	play := action("morph-play", "Preview", func() {
		if pair := e.morphs[e.selected]; pair != nil {
			e.previewMorph(pair.nextB)
		}
	})
	play.Widget.Tooltip = "Animate between the saved states; each click reverses direction."
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, NoShrink: true},
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 6},
			fluidui.Text("A / B states").ID(e.id+"-morph-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}), copyStates).ID(e.id+"-morph-header"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6}, action("capture-a", "Save A", func() { e.captureMorph(false) }), action("capture-b", "Save B", func() { e.captureMorph(true) })).ID(e.id+"-morph-capture"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6}, action("morph-a", "To A", func() { e.previewMorph(false) }), play, action("morph-b", "To B", func() { e.previewMorph(true) })).ID(e.id+"-morph-preview"),
		e.valueNumber("morph-duration", "Morph · ms", 50, 3000, 50, func() float64 { timing, _ := e.morphTiming(e.selected); return timing.Duration * 1000 }, func(ms float64) {
			timing, _ := e.morphTiming(e.selected)
			timing.Duration = ms / 1000
			if err := e.applyTiming(e.selected, timing); err != nil {
				e.fail(err)
				return
			}
			e.values[e.selected] = timing
			e.refresh()
			if e.options.OnChange != nil {
				e.options.OnChange(e.selected, clone(timing))
			}
		})).ID(e.id + "-morph")
	e.sections["morph"] = root.Widget
	return root
}

func (e *Editor) captureMorph(second bool) {
	for key, field := range e.fields {
		if strings.HasPrefix(key, "property-") && field.Invalid {
			e.controls["status"].Text = "Fix invalid properties before saving a state."
			return
		}
	}
	if _, err := e.attachedWidget(e.selected); err != nil {
		e.fail(err)
		return
	}
	snapshot, err := e.attached.app.CaptureComponentMorph(e.selected)
	if err != nil {
		e.fail(err)
		return
	}
	pair := e.morphs[e.selected]
	if pair == nil {
		pair = &morphPair{}
		e.morphs[e.selected] = pair
	}
	if second {
		pair.b, pair.haveB, pair.nextB = snapshot, true, false
	} else {
		pair.a, pair.haveA, pair.nextB = snapshot, true, true
	}
	e.refresh()
	label := "A"
	if second {
		label = "B"
	}
	e.controls["status"].Text = "Saved " + label + ". Edit properties, save the other state, then Preview."
}

func (e *Editor) previewMorph(second bool) {
	if _, err := e.attachedWidget(e.selected); err != nil {
		e.fail(err)
		return
	}
	pair := e.morphs[e.selected]
	if pair == nil || (!second && !pair.haveA) || (second && !pair.haveB) {
		return
	}
	target := pair.a
	if second {
		target = pair.b
	}
	timing, _ := e.morphTiming(e.selected)
	if err := e.attached.app.MorphComponent(e.selected, target, timing); err != nil {
		e.fail(err)
		return
	}
	pair.nextB = !second
	if target.StructuralState != "" {
		if err := e.Refresh(); err != nil {
			e.fail(err)
			return
		}
	} else {
		e.refreshProperties()
	}
	label := "A"
	if second {
		label = "B"
	}
	e.controls["status"].Text = "Previewing " + label + " · saved states unchanged"
}

func (e *Editor) canReplay() bool {
	if e.channel == AppearanceChannel {
		return e.attached != nil || e.options.OnReplay != nil
	}
	if e.options.OnReplay != nil {
		return true
	}
	pair := e.morphs[e.selected]
	return e.attached != nil && pair != nil && pair.haveA && pair.haveB
}

func (e *Editor) refreshMorph(valid bool) {
	e.sections["morph"].Hidden = e.attached == nil || (e.inspectionView != "properties" && e.inspectionView != "transitions")
	pair := e.morphs[e.selected]
	e.controls["capture-a"].Text, e.controls["capture-b"].Text = "Save A", "Save B"
	if pair != nil && pair.haveA {
		e.controls["capture-a"].Text = "Update A ✓"
	}
	if pair != nil && pair.haveB {
		e.controls["capture-b"].Text = "Update B ✓"
	}
	e.controls["morph-play"].Disabled = !valid || pair == nil || !pair.haveA || !pair.haveB
	timing, _ := e.morphTiming(e.selected)
	e.controls["morph-duration"].Disabled = !valid || timing.Spring != nil
	e.fields["morph-duration"].Tooltip = "Preview duration. A configured spring is edited under Transitions."
	e.controls["capture-a"].Disabled = !valid || e.attached == nil
	e.controls["capture-b"].Disabled = !valid || e.attached == nil
	e.controls["morph-a"].Disabled = !valid || pair == nil || !pair.haveA
	e.controls["morph-b"].Disabled = !valid || pair == nil || !pair.haveB
	e.controls["copy-states"].Disabled = !valid || pair == nil || !pair.haveA || !pair.haveB || !e.canCopy()
}

// An unconfigured layout should still produce a visible preview. Explicit
// timings and springs remain shared with the Transitions page.
func (e *Editor) morphTiming(id string) (fluidui.Transition, bool) {
	timing, ok := e.Settings(id)
	if timing.Duration == 0 && timing.Spring == nil {
		timing = fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut}
	}
	return timing, ok
}
