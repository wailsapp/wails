---
title: "Prompt input"
description: "A prompt input is the composer for a chat with an agent. It grows as the user types, can carry a footer for hints or a model picker, and while the agent works its Send button becomes Stop."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="A multi-line prompt box with the placeholder Ask the assistant to change something, a hint at the foot and a Send button, with a status line below" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="A multi-line prompt box with the placeholder Ask the assistant to change something, a hint at the foot and a Send button, with a status line below" width="828" height="237">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("prompt-status", "Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex("prompt-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput("prompt", fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("hint", "Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(id string, props PromptInputProps) Element
```

NewPromptInput is a chat composer: a framed field that grows with its text, over a row of Footer elements and a Send button, or Stop while Busy. BindValue binds the field's text as it does a Textarea's, and BindEnabled enables the whole composer. Use Into to reach its \*PromptInput:

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput("prompt", fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps configures a PromptInput, the composer of a chat with an agent. Value is the starting draft and Placeholder shows while it is empty. SubmitLabel and StopLabel name the buttons, "Send" and "Stop" by default. MinRows and MaxRows bound the field's height, 2 and 10 lines by default: it grows with what is typed, then scrolls.

Enter submits and Shift+Enter starts a new line. Submitting needs text other than white space, a composer that is not Busy or disabled, and no input method composition in progress, so Enter that confirms a composition only confirms it. On submit the field clears and OnSubmit gets the text without its surrounding white space. While Busy the Send button gives way to Stop, which calls OnStop; the draft can still be edited. OnChange is called for every change to the text, the clearing on submit included. Footer is a row of elements left of the buttons, for hints or a model picker.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput is NewPromptInput followed by AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput is a multi-line composer with Send and Stop buttons. It edits with the toolkit's textarea, so selection, clipboard, undo and input methods work as in any text field.

#### Methods

```go
func (p *PromptInput) Busy() bool
```

Busy reports whether the agent is working, so Stop shows instead of Send.

```go
func (p *PromptInput) Focus() error
```

Focus puts the keyboard in the field, with the caret after the draft unless the field already had the keyboard.

```go
func (p *PromptInput) Root() *Widget
```

Root returns the composer's frame.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy shows Stop instead of Send while the agent works, and back. Keyboard focus on the button that goes moves to Stop, or back to the field.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue replaces the draft and puts the caret at its end. OnChange is called and a bound Ref is updated.

```go
func (p *PromptInput) Submit() bool
```

Submit does what Enter does: unless the composer is Busy, disabled or empty, it clears the field and calls OnSubmit with the trimmed text. It reports whether it did.

```go
func (p *PromptInput) Value() string
```

Value returns the draft as typed, surrounding white space included.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput`, with any name above.
