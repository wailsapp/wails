---
title: "Checkbox"
description: "A checkbox is an on or off choice. It can also be indeterminate, for a parent whose children are only partly chosen."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="Three labelled checkboxes: Accept the terms and conditions unchecked, Send me product news checked, and Select all with a dash for indeterminate, above a dimmed Continue button" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="Three labelled checkboxes: Accept the terms and conditions unchecked, Send me product news checked, and Select all with a dash for indeterminate, above a dimmed Continue button" width="371" height="240">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("continue", "Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex("checkbox-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex("terms-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("terms", fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}),
			fluidui.NewLabel("terms-label", "Accept the terms and conditions").For("terms")),
		fluidui.NewFlex("news-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("news", fluidui.CheckboxProps{Checked: true}),
			fluidui.NewLabel("news-label", "Send me product news").For("news")),
		fluidui.NewFlex("some-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox("some", fluidui.CheckboxProps{Indeterminate: true}),
			fluidui.NewLabel("some-label", "Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(id string, props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox`, with any name above.
