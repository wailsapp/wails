---
title: "Toggle"
description: "A toggle is a button that stays pressed until it is pressed again. It suits an on or off choice such as bold text, and reports each change."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Three outlined toggle buttons in a row, Bold, Italic (pressed) and an icon-only Underline, above a line saying Bold is off" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Three outlined toggle buttons in a row, Bold, Italic (pressed) and an icon-only Underline, above a line saying Bold is off" width="368" height="137">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("toggle-status", "Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex("toggle-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex("toggles", fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("bold", "Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("italic", "Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("underline", "Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(id, text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

### Variant

```go
type Variant string
```

Variant selects a control's appearance. Its zero value is equivalent to Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots composes Lucide icons before and after a component's text. It is the preferred way to put an icon in a component: the icons are typed lucide.Icon values checked when the code compiles. Element.Icon(name) does the same from a string name, and NewIcon makes an icon that stands on its own. The component owns size, spacing, state colours and disabled opacity. For a control that shows only its icon, set IconOnly on ButtonProps or ToggleProps. Options overrides the icons' colour or stroke, not the label's appearance. Typed icons require the GPU IconBackend, just like Renderer.DrawIcon.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle`, with any name above.
