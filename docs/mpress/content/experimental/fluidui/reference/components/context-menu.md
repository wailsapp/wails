---
title: "Context menu"
description: "A context menu opens where the user right-clicks, or on Shift+F10 from the keyboard, with actions for the thing under the pointer. It takes the same options as a dropdown menu."
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="A file row named Quarterly report.pdf with an open menu beside it listing Open, Rename, a separator and Move to trash in red" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="A file row named Quarterly report.pdf with an open menu beside it listing Open, Rename, a separator and Move to trash in red" width="639" height="260">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("context-status", "Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu("file", fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("report", "Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex("context-menu-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}
```

## API

### NewContextMenu

```go
func NewContextMenu(id string, props ContextMenuProps, children ...Element) Element
```

### ContextMenuProps

```go
type ContextMenuProps = DropdownMenuProps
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
	Shortcut     string
	Inset        bool
}
```

SelectOption separates the value delivered to Go from its displayed label.

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu opens at a viewport point, in logical pixels. The menu prefers the right of that point and flips/shifts to remain inside the viewport.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu`, with any name above.
