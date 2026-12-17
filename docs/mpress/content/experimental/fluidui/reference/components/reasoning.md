---
title: "Reasoning"
description: "A reasoning row shows what a model thought before it answered. It folds away, and while the model is still thinking it says Thinking and shimmers."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Two reasoning rows: an open Thought row with two paragraphs of Markdown, and a Thinking row that is still running" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Two reasoning rows: an open Thought row with two paragraphs of Markdown, and a Thinking row that is still running" width="796" height="249">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex("reasoning-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning("done", fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning("live", fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(id string, props ReasoningProps) Element
```

NewReasoning is a row for a model's reasoning in an agent's timeline. Closed, it is one line: a brain icon, "Thinking" while Active, with a shimmer, or "Thought" once done, then the start of the reasoning as plain muted text, cut short to fit, and a chevron. Pointer, Enter and Space open it, to show the reasoning as Markdown in the muted colour, under the label. Long reasoning scrolls beyond a bounded height, and while it is Active and open it keeps the newest text in view, unless the reader has scrolled up to read. BindOpen opens and closes it. Use Into to reach its \*Reasoning:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning("thinking-1", fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps configures a Reasoning row. Text is the model's reasoning, in Markdown. Active means the model is still thinking: the row says "Thinking" and shimmers, and says "Thought" once it is not. Open starts it open. OnOpenChange is called when the user opens or closes it.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning is a model's thinking in an agent's timeline: one quiet line that opens to show the whole of it.

#### Methods

```go
func (c *Reasoning) Active() bool
```

Active reports whether the model is still thinking.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText adds a delta to the end of the reasoning, as a model streams it.

```go
func (c *Reasoning) Open() bool
```

Open reports whether the row shows the whole reasoning.

```go
func (c *Reasoning) Root() *Widget
```

Root returns the row's collapsible widget.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive says whether the model is still thinking: "Thinking", with a shimmer, or "Thought". A row that is not active asks for no frames.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen opens or closes the row, as the user would, so OnOpenChange is called.

```go
func (c *Reasoning) SetText(text string)
```

SetText replaces the reasoning.

```go
func (c *Reasoning) Text() string
```

Text returns the reasoning, in Markdown.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning`, with any name above.
