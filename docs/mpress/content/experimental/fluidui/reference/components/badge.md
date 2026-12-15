---
title: "Badge"
description: "A badge is a small pill that labels something with a word or two, such as a status or a count. Its variant sets the look, and a tone colours it by meaning."
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="A row of four badges, Default, Secondary, Outline and Destructive, over a row of three toned badges: Shipped in green, In review in amber and Beta in purple" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="A row of four badges, Default, Secondary, Outline and Destructive, over a row of three toned badges: Shipped in green, In review in amber and Beta in purple" width="485" height="134">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex("badge-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex("variants", fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("default", "Default", fluidui.Default),
			fluidui.NewBadge("secondary", "Secondary", fluidui.Secondary),
			fluidui.NewBadge("outline", "Outline", fluidui.Outline),
			fluidui.NewBadge("destructive", "Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex("tones", fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("shipped", "Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("review", "In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("beta", "Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(id, text string, variant Variant) Element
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

### Tone

```go
type Tone string
```

Tone is a named colour for a component, independent of its Variant: a Success badge, a Warning alert, a Purple toggle, Muted text. Each tone has a light and a dark value, picked from the active theme. Use Element.Color for a colour of your own.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive is the theme's destructive colour, the one a Destructive button has, in each skin, light and dark: for an error state, such as a failed task's StatusDot. Tones does not list it, as Variant Destructive already gives a control that look.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted is the theme's quieter text colour, in each skin, light and dark. It is for text and typography, and has no accent to give a control.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone recolours an element with a named accent: Badge, Button, Toggle, ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text and Typography honour it.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`, with any name above.
