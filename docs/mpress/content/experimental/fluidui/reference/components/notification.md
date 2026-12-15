---
title: "Notification"
description: "A notification is a message card with a title, a description and a dismiss control. Its severity gives it a colour and a symbol of its own, so it does not rely on colour alone."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Three stacked notification cards: Update ready as information, Upload finished as success and Storage almost full as a warning, each with a symbol and a dismiss button" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Three stacked notification cards: Update ready as information, Upload finished as success and Storage almost full as a warning, each with a symbol and a dismiss button" width="644" height="390">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("notification-status", "Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex("notification-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification("update", fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification("uploaded", fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification("quota", fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(id string, props NotificationProps) Element
```

NewNotification is an inline notice of how something went, with a symbol for its severity and a button that dismisses it. Unlike an Alert, which stays, it can be dismissed. Dismiss hides it from layout and hit testing, and invokes OnDismiss once through normal button activation.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps is what a notification says. Severity is ToneInfo (the zero value reads as information too), ToneSuccess, ToneWarning or ToneDestructive for an error; it shows as a colour and a symbol of its own, so it does not rest on colour alone.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`, with any name above.
