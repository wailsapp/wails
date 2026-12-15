---
title: "Message scroller"
description: "A message scroller holds any elements as a scrolling history, so a chat can mix messages, markers and Markdown replies. It keeps the reader's place when you prepend older messages and follows the newest one when you append."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="A scrolling history with a Today marker followed by alternating messages from a user and from CI, with a scroll bar at the right" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="A scrolling history with a Today marker followed by alternating messages from a user and from CI, with a scroll bar at the right" width="810" height="526">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller("history", fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("day", "Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("m1", "Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("m2", "Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("m3", "Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("m4", "Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("m5", "Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(id string, options MessageScrollerOptions) Element
```

NewMessageScroller is a conversation that keeps the reader's place as messages arrive. Options.ID is replaced by id. Use Into to reach its \*MessageScroller.

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions configures a vertical history of retained Elements. The default starts at the top. Follow starts at the latest message and follows incoming content until the reader scrolls away; reaching the tail resumes it. Gap defaults to 12 logical pixels and TailThreshold defaults to 2.

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller anchors reflow to the first visible message. Prepending history and resizing therefore preserve the reader's position instead of anchoring every reflow to the bottom. Call UI.Layout after changing content.

#### Methods

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

ScrollToMessage aligns the message's top with the viewport when possible. The request also survives an upcoming layout after append or prepend.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow enables or disables following. Enabling explicitly moves to latest; disabling leaves the current reading position unchanged.

```go
func (s *MessageScroller) State() MessageScrollerState
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller`, with any name above.
