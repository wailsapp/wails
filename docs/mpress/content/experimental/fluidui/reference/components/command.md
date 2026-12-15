---
title: "Command"
description: "A command palette is a search box over a list of actions. Typing filters the list, the arrow keys move through it, and Enter runs the chosen action."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="A command palette with a search box reading Type a command or search, and two groups of actions, File and View, each action with its keyboard shortcut" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="A command palette with a search box reading Type a command or search, and two groups of actions, File and View, each action with its keyboard shortcut" width="644" height="567">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("command-status", "Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex("command-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand("palette", fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(id string, props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions configures a searchable action list. Its generated InputKind child, ID+"::input", owns keyboard focus and supports the normal text editing and clipboard APIs. Selected is an item ID. Query and Selected can be changed with SetCommandQuery and SetCommandSelected. Filter returns a positive score for a match (higher scores sort first); nil uses cmdk's default fuzzy scorer. DisableFiltering displays every item in declaration order.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem is an action in a command menu. ID must be unique in its menu. Value defaults to Text; Keywords are additional search aliases. Group names a CommandGroup ID, or is empty for an ungrouped action. Shortcut is a visual hint, not an automatically registered global keyboard shortcut.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup supplies a heading and optional separator before a group. Groups retain declaration order without a query and are ranked by their best matching item while filtering. Separators are hidden during filtering.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection is emitted with Commit on Enter or a completed item click. Merely moving the active result or editing the query does not invoke actions.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState is emitted with Change when the query or active result changes. VisibleIDs is a copy in display order; disabled results remain visible.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand`, with any name above.
