---
title: "Button"
description: "A button runs an action when it is pressed with the pointer, Enter or Space. It comes in six variants, can carry icons, and can be only an icon."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Seven buttons: Default, Secondary, Outline, Ghost, Destructive, a Link drawn as coloured text and a dimmed Disabled one, then a row of buttons with icons, and a line saying how many times one was pressed" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Seven buttons: Default, Secondary, Outline, Ghost, Destructive, a Link drawn as coloured text and a dimmed Disabled one, then a row of buttons with icons, and a line saying how many times one was pressed" width="772" height="270">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("button-status", "Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex("buttons", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex("variants", fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("default", "Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("secondary", "Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("outline", "Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("ghost", "Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("destructive", "Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("link", "Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("disabled", "Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex("with-icons", fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("download", "Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("next", "Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("add", "Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(id, text string, props ButtonProps) Element
```

NewButton is a button labelled text that runs props.OnClick when it is pressed with the pointer, Enter or Space. With IconOnly, text is its tooltip and the name a screen reader says.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps configures an action. Trigger opens an overlay or toggles a collapsible; CloseTarget dismisses an overlay. OnClick runs after activation.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`, with any name above.
