---
title: "Status dot"
description: "A status dot is a small coloured dot that says whether something is running, healthy, failing or offline. Its Label names the state for screen readers and shows as a tooltip, since colour alone is not enough."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Four rows, each a coloured dot and a label: an amber dot for Build running, green for Tests passed, red for Deploy failed and grey for Agent offline" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Four rows, each a coloured dot and a label: an amber dot for Build running, green for Tests passed, red for Deploy failed and grey for Agent offline" width="191" height="191">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(id+"-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(id, props), fluidui.NewText(id+"-label", label, fluidui.TextProps{}))
	}
	return fluidui.NewFlex("status-dot-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(id string, props StatusDotProps) Element
```

NewStatusDot is an 8px round indicator coloured by props.Tone. It centres itself across a row, beside the text it qualifies. Use Into to reach its \*StatusDot.

	var agent *fluidui.StatusDot
	fluidui.FlexRow("agent",
		fluidui.NewStatusDot("agent-state", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("agent-name", "Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot gently in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps configures a StatusDot. Tone is its colour: ToneWarning with Pulse for an agent that is running, ToneSuccess for one that is idle, ToneDestructive for an error and ToneMuted for offline. ToneNone is muted too. Label is what the dot means, which the dot itself does not show: it is the accessible name and the tooltip. A dot with no Label is decoration.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`, with any name above.
