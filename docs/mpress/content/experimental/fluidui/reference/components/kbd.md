---
title: "Keyboard key"
description: "Kbd draws a key cap, so help text and menus can show a shortcut as the keys a person presses. Use one Kbd for each key."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="Two lines of text each followed by key caps: Save with Ctrl and S, and Command palette with the command, shift and P keys" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="Two lines of text each followed by key caps: Save with Ctrl and S, and Command palette with the command, shift and P keys" width="308" height="118">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex("kbd-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex("save", fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("save-label", "Save", fluidui.TextProps{}),
			fluidui.NewKbd("ctrl", "Ctrl"), fluidui.NewKbd("s", "S")),
		fluidui.NewFlex("palette", fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("palette-label", "Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("cmd", "⌘"), fluidui.NewKbd("shift", "⇧"), fluidui.NewKbd("p", "P")))
}
```

## API

### NewKbd

```go
func NewKbd(id, text string) Element
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd`, with any name above.
