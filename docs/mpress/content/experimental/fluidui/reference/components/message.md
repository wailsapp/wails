---
title: "Message"
description: "A message is one turn of a chat: an avatar, an author, a bubble with the text, a status line and small actions such as Reply. The role sets which side it sits on, and a system message is a quiet notice."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="Three messages: a user message on the right, a message from Riley on the left with a Seen status and Reply and Copy actions, and a system notice that Riley joined" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="Three messages: a user message on the right, a message from Riley on the left with a Seen status and Reply and Copy actions, and a system notice that Riley joined" width="820" height="403">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func messageExample() fluidui.Element {
	return fluidui.NewFlex("messages", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMessage("question", "Can you review my pull request?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		fluidui.NewMessage("answer", "Sure. I left two comments on the parser.", fluidui.MessageProps{
			Author: "Riley", Initials: "RK", Status: "Seen 2:14 PM",
			Actions: []fluidui.MessageAction{{Label: "Reply"}, {Label: "Copy"}},
		}),
		fluidui.NewMessage("notice", "Riley joined the thread", fluidui.MessageProps{Role: fluidui.MessageSystem}))
}
```

## API

### NewMessage

```go
func NewMessage(id, text string, props MessageProps, children ...Element) Element
```

### MessageProps

```go
type MessageProps struct {
	Role                     MessageRole
	Author, Status, Initials string
	Avatar                   *Bitmap
	Bubble                   BubbleProps
	Actions                  []MessageAction
}
```

### MessageRole

```go
type MessageRole string
```

```go
const (
	MessageAssistant MessageRole = "assistant"
	MessageUser      MessageRole = "user"
	MessageSystem    MessageRole = "system"
)
```

### MessageAction

```go
type MessageAction struct {
	Label   string
	OnClick func()
}
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage`, with any name above.
