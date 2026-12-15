---
title: "Conversation"
description: "A conversation shows a chat history from plain turn data: who said what, with an avatar, a status, actions and the tool rows an assistant ran. It scrolls, keeps its place as messages arrive, and follows the newest one."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="A chat between a user and an assistant: two user messages and an assistant reply with a Read config.go row marked done and a Run go test row marked running" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="A chat between a user and an assistant: two user messages and an assistant reply with a Read config.go row marked done and a Run go test row marked running" width="783" height="439">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func conversationExample() fluidui.Element {
	return fluidui.NewConversation("support", fluidui.ConversationOptions{
		Label:   "Support chat",
		Follow:  true,
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(300)},
		Messages: []fluidui.ConversationMessage{
			{ID: "q1", Role: fluidui.MessageUser, Initials: "ME", Text: "Why does the config ignore my defaults?"},
			{ID: "a1", Role: fluidui.MessageAssistant, Initials: "AI", Text: "It reads the file before the defaults are applied, so an empty value wins. I'll check the loader.",
				// Activities are the tool rows an assistant turn shows under its text.
				Activities: []fluidui.ConversationActivity{
					{Label: "Read config.go", Detail: "pkg/config", Status: fluidui.ConversationActivityComplete},
					{Label: "Run go test", Detail: "./pkg/config/...", Status: fluidui.ConversationActivityRunning},
				}},
			{ID: "q2", Role: fluidui.MessageUser, Initials: "ME", Text: "Thanks, please fix it."},
		},
	})
}
```

## API

### NewConversation

```go
func NewConversation(id string, options ConversationOptions) Element
```

NewConversation is a message history: turns with their author, avatar, status and activity, which follows new messages unless the reader has scrolled away. All message data is checked before anything is built. Options.ID is replaced by id. Use Into to reach its \*Conversation.

### ConversationOptions

```go
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}
```

ConversationOptions configure a vertical conversation history. It reuses the native MessageScroller for retained scrolling, follow behavior, and anchoring. An empty Label uses "Conversation".

### ConversationMessage

```go
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}
```

ConversationMessage is application-owned turn data. It is converted into retained NewMessage primitives when the conversation mounts or appends; the component never owns a transport, history, or execution model.

Generated widget IDs are:

  - the turn: Message.ID
  - the native message: Message.ID + "::message"
  - each activity row: ConversationActivity.ID, or Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity is one optional activity or tool row attached to a message. Label is the primary line, Detail is secondary text. ID is optional; generated rows use "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation adds a conversation to the UI, as NewConversation and AddTree do.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation is a mounted conversation. Its data remains application-owned; callers pass ConversationMessage values to Append and Prepend.

#### Methods

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append adds application messages at the end of the history.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest enables following and moves to the newest message.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend adds application messages at the start of the history.

```go
func (c *Conversation) Root() *Widget
```

Root returns the retained scroller root.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage aligns a message turn with the top of the viewport.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow enables or disables automatic following of new messages.

```go
func (c *Conversation) State() MessageScrollerState
```

State reports the native scroller's current history and follow state.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation`, with any name above.
