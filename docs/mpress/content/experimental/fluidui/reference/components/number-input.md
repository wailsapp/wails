---
title: "Number input"
description: "A number input edits a number with the keyboard, the arrow keys or a drag on its label. It can carry a unit, keywords such as auto, a step and limits."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="Two number inputs, the first showing 240 with a px unit drop-down and the second showing 0.3 with an s suffix, above the line Width: 240px" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="Two number inputs, the first showing 240 with a px unit drop-down and the second showing 0.3 with an s suffix, above the line Width: 240px" width="392" height="214">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("width-status", "Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex("number-input-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput("width", fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput("duration", fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(id string, options NumberInputOptions) Element
```

NewNumberInput edits a number, usually with a unit. Options.ID is replaced by id. Use Into to reach its \*NumberInput.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions configures a number field with an optional unit beside it, joined into one control. Units gives a dropdown, and Suffix is the alternative for a single fixed unit. Keywords are values with no number, such as auto: they join the dropdown, and choosing one disables the number until a unit is chosen again.

Step defaults to 1 and Precision is the most decimals a value keeps, never fewer than its Step needs. Nil Min or Max leaves that end open. Value is clamped as it is typed or dragged, not as it is given, so an out-of-range value in a file still shows.

OnChange fires for every value a gesture passes through, and OnCommit once at its end, so one OnCommit is one undo step. A drag, a typed edit, an arrow press and each wheel notch are one gesture each. Escape during a drag restores the value, reported by OnChange and closed by OnCommit like any other. Typing alone fires nothing until Enter or leaving the field.

AllowEmpty lets a person clear the field, giving an Empty value, and Default is where stepping starts from when it is empty. OnText receives typed text that is not a value, such as calc(100% - 8px); returning true accepts it, and otherwise the field is marked invalid with the text left to correct.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue is what a NumberInput holds: a number and its unit, a keyword with no number, such as auto, or, with AllowEmpty, nothing. Number and Unit mean nothing when Keyword is set or Empty is true.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit is one choice of a NumberInput's unit dropdown. Value is what a NumberValue carries and what a person types after the number; Label defaults to it. Step and Precision replace the field's for this unit: a rem moves by less than a pixel does. Factor is the unit's size in any base shared across the list, such as px 1 and rem 16. Two units with a Factor convert into one another, on choosing a unit and in typed maths such as 1rem+4px. A unit without one keeps the number as it is.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit makes a Min or Max for NumberInputOptions.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput mounts a number input and returns its controller.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput`, with any name above.
