---
title: "Select"
description: "A select shows the chosen option in a button and lists the options in a popup. It supports groups, icons and keyboard search."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="A select showing Banana with its popup open under it, listing Apple, Banana (ticked), Cherry and Grape" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="A select showing Banana with its popup open under it, listing Apple, Banana (ticked), Cherry and Grape" width="436" height="312">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	// Shortcut is shown at the item's end, "Ctrl+N" or "⌘⇧S"; while the menu is
	// open, pressing it chooses the item (menu_shortcut.go).
	Shortcut string
	Inset    bool
	// Detail is muted secondary text after the label, such as the
	// expression a preset writes (menu_detail.go). Filtering and walkthrough
	// paths read Label only.
	Detail string
}
```

SelectOption separates the value delivered to Go from its displayed label.

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect opens an enabled select's list. PopupBounds can override its default placement below the trigger; options are displayed in 32px rows.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect`, with any name above.
