---
title: "Radio group"
description: "A radio group offers several options of which exactly one is chosen. The arrow keys move between them, and individual options can be disabled."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="Four radio options, Starter (chosen), Pro, Team and a dimmed Enterprise, above the line Plan: Starter" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="Four radio options, Starter (chosen), Pro, Team and a dimmed Enterprise, above the line Plan: Starter" width="178" height="262">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("plan-status", "Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex("radio-group-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup("plan", fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(id string, props RadioGroupProps) Element
```

NewRadioGroup gives every option a radio control and a readable label. Group state and keyboard navigation use the existing radio interaction model.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice describes one value in a retained selection group.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`, with any name above.
