package fluiduidemo

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
)

// These are ordinary Borealis controls using the shared motion policy. The
// preview supplies no private painters, clocks or animation switches.
func dynamicMicroControls(d *Demo) fluidui.Element {
	status := studioText("dynamic-micro-status", "Try a control, then turn Animations off to compare.", 11, 400, true)
	check := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true, OnChange: func(value bool) {
		status.Widget.Text = "Notes excluded"
		if value {
			status.Widget.Text = "Notes included"
		}
	}}).ID("dynamic-micro-checkbox")
	switcher := fluidui.NewSwitch(fluidui.SwitchProps{Checked: true, OnChange: func(value bool) {
		status.Widget.Text = "Preview off"
		if value {
			status.Widget.Text = "Preview on"
		}
	}}).ID("dynamic-micro-switch")
	mode := "draft"
	radio := fluidui.NewRadioGroup(fluidui.RadioGroupProps{Value: mode, Options: []fluidui.Choice{{Value: "draft", Text: "Draft"}, {Value: "final", Text: "Final"}}, OnChange: func(value string) {
		mode = value
		status.Widget.Text = "Output mode: " + value
	}}).ID("dynamic-micro-radio")
	radio.Widget.Flex.Direction, radio.Widget.Flex.Gap = fluidui.Row, 12
	for _, row := range radio.Children {
		row.Widget.Flex.NoShrink = true
	}
	name := fluidui.NewInput(fluidui.InputProps{Value: "Release notes"}).ID("dynamic-micro-input").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(144), Height: fluidui.Px(32), NoShrink: true})
	nameLabel := "Document name"
	name.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &nameLabel}
	apply := fluidui.NewButton("Apply", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: func() {
		name.Widget.Invalid = strings.TrimSpace(name.Widget.Text) == ""
		if name.Widget.Invalid {
			status.Widget.Text = "Enter a document name."
			_ = d.UI.Focus(name.Widget.ID)
			return
		}
		notes := "without notes"
		if check.Widget.Checked {
			notes = "with notes"
		}
		status.Widget.Text = fmt.Sprintf("Applied: %s · %s · %s", strings.TrimSpace(name.Widget.Text), mode, notes)
	}}).ID("dynamic-micro-apply")
	samples := fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(620), MinWidth: fluidui.Px(220), Wrap: fluidui.Wrap, Gap: 20, AlignItems: fluidui.AlignCenter},
		dynamicOption("dynamic-micro-checkbox-option", "Include notes", check),
		dynamicOption("dynamic-micro-switch-option", "Live preview", switcher), radio, name, apply).ID("dynamic-micro-samples")
	var disabled fluidui.Element
	disabled = fluidui.NewButton("Disable samples", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		samples.Widget.Disabled = !samples.Widget.Disabled
		disabled.Widget.Text = "Disable samples"
		status.Widget.Text = "Samples enabled · values preserved"
		if samples.Widget.Disabled {
			disabled.Widget.Text = "Enable samples"
			status.Widget.Text = "Samples disabled · values preserved"
			// Accessibility activation need not move focus before invoking the
			// button. Keep a newly disabled sample from retaining keyboard focus.
			for focused, ok := d.UI.Lookup(d.UI.Focused()); ok; focused, ok = d.UI.Lookup(focused.Parent) {
				if focused.ID == samples.Widget.ID {
					_ = d.UI.Focus(disabled.Widget.ID)
					break
				}
			}
		}
	}}).ID("dynamic-micro-disable")
	return dynamicSection("dynamic-micro", "Control feedback", "Shared motion for everyday controls. Focus and values change immediately.",
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 16, AlignItems: fluidui.AlignCenter}, samples, disabled).ID("dynamic-micro-row"), status)
}
