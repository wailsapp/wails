---
title: "Composer"
description: "A composer is the box a user types a message into. Enter sends, Shift+Enter starts a new line, and it can show a hint, a busy state and a disabled state. It keeps no history and starts no transport."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="A message box with the placeholder Write a reply, a hint about Enter and Shift+Enter, and a Send button, with a status line below" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="A message box with the placeholder Write a reply, a hint about Enter and Shift+Enter, and a Send button, with a status line below" width="828" height="236">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("composer-status", "Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex("composer-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer("reply", fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(id string, props ComposerProps) Element
```

NewComposer builds a composer. Generated IDs are "\<id>::input", "\<id>::submit" and "\<id>::hint". Use Into to reach its \*Composer.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps configure a multiline message composer. Value is the initial draft. Disabled disables editing and submission; Busy keeps the draft editable but disables submission and marks the submit action busy.

Enter submits, Shift+Enter inserts a newline, and OnKey can claim other keys before those defaults. OnSubmit receives the draft with surrounding whitespace removed and is not called for empty or unavailable composers. The component does not clear the draft or start any transport.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer`, with any name above.
