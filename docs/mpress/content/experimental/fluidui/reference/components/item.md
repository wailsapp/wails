---
title: "Item"
description: "An item is one row of a list: an icon, a title and a description. Use it for settings, search results and any list where each entry names something."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Two list rows: Documentation with an icon and an outline, and Release notes with no icon and no outline" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Two list rows: Documentation with an icon and an outline, and Release notes with no icon and no outline" width="644" height="263">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex("item-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("docs", "Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("notes", "Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(id, title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem`, with any name above.
