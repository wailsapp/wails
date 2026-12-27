---
title: "Native select"
description: "A native select is a drop-down that takes a plain list of options and behaves like a platform select. It is a menu drawn on the GPU with the rest of the window, not by the operating system."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="A drop-down box with the placeholder Choose a language and a chevron, above the line Pick a language" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="A drop-down box with the placeholder Choose a language and a chevron, above the line Pick a language" width="420" height="147">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps exposes platform-style select semantics through the native GPU menu. It is not an operating-system-owned popup or an HTML select.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect`, with any name above.
