---
title: "Combobox"
description: "A combobox is a text input with a list of suggestions that narrows as the user types. It suits long lists, and can clear its choice."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="A combobox with the placeholder Search a framework and its list open under it, showing Wails, Gio, Ebitengine and Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="A combobox with the placeholder Search a framework and its list open under it, showing Wails, Gio, Ebitengine and Fyne" width="487" height="315">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("framework-status", "Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex("combobox-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox("framework", fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(id string, props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions configures an editable, single-selection combobox. Selected is a committed Value, whereas Query is the editable label. The generated ID+"::input" supports normal text selection, editing history and clipboard. Use the setters after Add instead of assigning Selected or Query directly.

Filtering preserves option order and uses case-insensitive substring matches against labels and Keywords. Filter can provide locale-aware matching or a different policy; this default does not reproduce Intl.Collator locale rules. MaxHeight limits the scrollable list (348 logical pixels by default). AutoHighlight selects the first enabled result while typing; otherwise only arrow keys and pointer motion highlight results. Navigation loops by default.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption is a single choice. Value must be nonempty and unique; Text defaults to Value. Disabled choices remain visible but cannot be selected.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection is an immutable snapshot of the committed choice. Both fields are empty after clearing; highlighted results are not selections.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox opens the anchored list while keyboard focus stays in its input.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox`, with any name above.
